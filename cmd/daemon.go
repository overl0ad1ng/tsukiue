package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"syscall"
	"tsukiue/internal/buildinfo"
	"tsukiue/internal/daemon"
	"tsukiue/internal/format"
	"tsukiue/internal/ipc"
	"tsukiue/internal/ui"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Starting background daemon",
	// RunE: func(cmd *cobra.Command, args []string) error {
	// 	return fmt.Errorf("daemon command is under refactoring for v0.2")
	// },
}

var (
	attachDaemonWhenRunning bool
	statusOutputJSON        bool
)

var daemonStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the background daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		held, err := daemon.IsLocked()
		if err != nil {
			log.Error("Failed to check daemon lock", "err", err)
			return fmt.Errorf("failed to check daemon lock: %w", err)
		}

		// 如果 daemon 已经存在 退出
		if held {
			log.Debug("Daemon lock is already held, attempting handshake...")
			if err := daemon.WaitReady(cmd.Context()); err != nil {
				log.Error("Failed to handshake with existing daemon", "err", err)
				return fmt.Errorf("daemon lock is held, but handshake failed: %w", err)
			}

			log.Info("Daemon is already running")
			log.Info("You can use:\n\ttsukiue daemon attach\tto attach the daemon\n\ttsukiue daemon status\tto check the daemon status\n\ttsukiue daemon stop  \tto stop the background daemon")
			return nil
		}

		log.Debug("Starting daemon...")
		executable, err := os.Executable()

		if err != nil {
			log.Error("Failed to obtain the executable file path", "err", err)
			return fmt.Errorf("failed to obtain the executable file path: %w", err)
		}

		log.Debug(
			"Resolved executable path",
			"executable", executable,
		)

		processCmd := exec.Command(executable, "daemon", "serve")

		daemon.ConfigureProcess(processCmd)

		err = processCmd.Start()

		if err != nil {
			log.Error("Failed to run daemon", "err", err)
			return fmt.Errorf("failed to run daemon serve: %w", err)
		}

		processId := processCmd.Process.Pid

		log.Debug(
			"Daemon process spawned",
			"pid", processId,
		)

		// 等待新启动的 daemon 完成 IPC handshake 就绪
		log.Debug("Waiting for daemon to become ready...")
		if readyErr := daemon.WaitReady(cmd.Context()); readyErr != nil {
			log.Error("Failed to handshake with newly started daemon", "err", readyErr)
			err := fmt.Errorf("daemon handshake failed: %w", readyErr)

			killErr := processCmd.Process.Kill()
			if killErr != nil && !errors.Is(killErr, os.ErrProcessDone) {
				log.Error("Failed to kill the daemon", "err", killErr)
				return errors.Join(err, fmt.Errorf("failed to kill the daemon: %w", killErr))
			}

			var exitErr *exec.ExitError
			if waitErr := processCmd.Wait(); waitErr != nil && !errors.As(waitErr, &exitErr) {
				log.Error("Failed to wait for killed daemon process", "err", waitErr)
				return errors.Join(err, fmt.Errorf("failed to wait for daemon exit: %w", waitErr))
			}

			return err
		}

		if err := processCmd.Process.Release(); err != nil {
			log.Warn(
				"Failed to release daemon process handle",
				"error", err,
			)
		} else {
			log.Debug("Daemon process handle released")
		}

		log.Info("Daemon running successfully!")

		return nil
	},
}

var daemonStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the background daemon",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		held, err := daemon.IsLocked()
		if err != nil {
			log.Error("Failed to check daemon lock", "err", err)
			return fmt.Errorf("failed to check daemon lock: %w", err)
		}

		if !held {
			log.Info("Daemon is not running")
			return nil
		}

		log.Debug("Stopping daemon...")
		if err := ipc.Call(cmd.Context(), "daemon.stop", nil, nil); err != nil {
			log.Error("Failed to stop daemon", "err", err)
			return fmt.Errorf("failed to stop daemon: %w", err)
		}

		log.Debug("Waiting for daemon to stop...")
		if err := daemon.WaitStopped(cmd.Context()); err != nil {
			log.Error("Failed to wait for daemon to stop", "err", err)
			return fmt.Errorf("failed to wait for daemon to stop: %w", err)
		}

		log.Info("Daemon stopped successfully")
		return nil
	},
}

var daemonStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check the running status of background daemons",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		held, err := daemon.IsLocked()
		if err != nil {
			log.Error("Failed to check daemon lock", "err", err)
			return fmt.Errorf("failed to check daemon lock: %w", err)
		}

		var status *daemon.DaemonStatus
		if held {
			log.Debug("Checking daemon status...")

			var s daemon.DaemonStatus
			if err := ipc.Call(cmd.Context(), "daemon.status", nil, &s); err != nil {
				log.Error("Failed to get daemon status", "err", err)
				return fmt.Errorf("failed to get daemon status: %w", err)
			}

			status = &s
			log.Debug("Daemon Status", "status", *status)
		} else {
			log.Debug("Daemon is not running")
		}

		if statusOutputJSON {
			if status == nil {
				return errors.New("daemon is not running")
			}

			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			if err := enc.Encode(status); err != nil {
				return fmt.Errorf("failed to encode daemon status: %w", err)
			}

			return nil
		}

		// TODO: 输出格式化的 Daemon Status
		fmt.Printf("Tsukiue %s %s\n", buildinfo.Version, buildinfo.Codename)
		fmt.Printf("\nDaemon\n")
		if status == nil {
			fmt.Println(lipgloss.JoinHorizontal(
				lipgloss.Left,
				ui.LabelStyle.Render("Status"),
				ui.ErrorStyle.Render("Stopped"),
			))
			fmt.Println(lipgloss.JoinHorizontal(
				lipgloss.Left,
				ui.LabelStyle.Render("IPC"),
				ui.ErrorStyle.Render("Disconnect"),
			))

			return nil
		} else {
			fmt.Println(lipgloss.JoinHorizontal(
				lipgloss.Left,
				ui.LabelStyle.Render("Status"),
				ui.SuccessStyle.Render("Running"),
			))
			fmt.Println(lipgloss.JoinHorizontal(
				lipgloss.Left,
				ui.LabelStyle.Render("PID"),
				strconv.Itoa(status.PID),
			))
			fmt.Println(lipgloss.JoinHorizontal(
				lipgloss.Left,
				ui.LabelStyle.Render("Uptime"),
				format.Uptime(status.Uptime),
			))
			fmt.Println(lipgloss.JoinHorizontal(
				lipgloss.Left,
				ui.LabelStyle.Render("IPC"),
				ui.SuccessStyle.Render("Connected"),
			))
		}

		return nil
	},
}

var daemonAttachCmd = &cobra.Command{
	Use:   "attach",
	Short: "attach the started daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		log.Debug("Attaching daemon...")
		return nil
	},
}

var daemonPingCmd = &cobra.Command{
	Use:   "ping",
	Short: "Ping the background daemon",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		log.Debug("Pinging daemon...")

		if err := ipc.Ping(cmd.Context()); err != nil {
			log.Error("Failed to ping daemon", "err", err)
			return fmt.Errorf("failed to ping daemon: %w", err)
		}

		log.Info("pong")
		return nil
	},
}

var daemonServeCmd = &cobra.Command{
	Use:    "serve",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) (runErr error) {
		lock, locked, err := daemon.TryLock()
		if err != nil {
			return err
		}

		if !locked {
			log.Info("Daemon is already running\n")
			log.Info("You can use:\n\ttsukiue daemon attach\tto attach the daemon\n\ttsukiue daemon status\tto check the daemon status\n\ttsukiue daemon stop  \tto stop the background daemon")
			return nil
		}

		defer func() {
			if err := lock.Unlock(); err != nil {
				runErr = errors.Join(runErr, err)
			}
		}()

		signalCtx, stop := signal.NotifyContext(
			cmd.Context(),
			os.Interrupt,
			syscall.SIGTERM,
		)
		defer stop()

		daemonCtx, cancel := context.WithCancel(signalCtx)
		defer cancel()

		d := daemon.New(cancel)
		router, err := d.NewRouter()
		if err != nil {
			return fmt.Errorf("failed to initialize daemon router: %w", err)
		}

		listener, err := ipc.Listen()
		if err != nil {
			return fmt.Errorf("failed to initialize IPC listener: %w", err)
		}

		log.Info("Daemon started", "pid", os.Getpid())

		return ipc.Serve(daemonCtx, listener, router)
	},
}

func init() {
	daemonStartCmd.Flags().BoolVarP(&attachDaemonWhenRunning, "attach", "a", false, "Attach directly when running a daemon process")
	daemonStatusCmd.Flags().BoolVar(&statusOutputJSON, "json", false, "Output daemon status as JSON")

	daemonCmd.AddCommand(daemonStartCmd)
	daemonCmd.AddCommand(daemonStopCmd)
	daemonCmd.AddCommand(daemonStatusCmd)
	daemonCmd.AddCommand(daemonAttachCmd)
	daemonCmd.AddCommand(daemonPingCmd)
	daemonCmd.AddCommand(daemonServeCmd)

	rootCmd.AddCommand(daemonCmd)
}
