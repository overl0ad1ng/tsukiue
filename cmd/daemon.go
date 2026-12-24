package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"tsukiue/internal/daemon"

	"github.com/charmbracelet/log"
	"github.com/gofrs/flock"
	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Starting background daemon",
	// RunE: func(cmd *cobra.Command, args []string) error {
	// 	return fmt.Errorf("daemon command is under refactoring for v0.2")
	// },
}

var attachDaemonWhenRunning bool

var daemonStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the background daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		log.Debug("Starting daemon...")
		executable, err := os.Executable()

		if err != nil {
			log.Error("Failed to obtain the executable file path", err)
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
			log.Error("Failed to run daemon", err)
			return fmt.Errorf("failed to run daemon serve: %w", err)
		}

		processId := processCmd.Process.Pid

		log.Debug(
			"Daemon process spawned",
			"pid", processId,
		)

		err = processCmd.Process.Release()

		if err := processCmd.Process.Release(); err != nil {
			log.Warn(
				"Failed to release daemon process handle",
				"error", err,
			)
		}

		log.Debug("Daemon process handle released")

		log.Info("Daemon running successfully!")

		return nil
	},
}

var daemonStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the background daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		log.Debug("Stopping daemon...")
		// TODO: 通过 IPC 或 PID 文件停止进程
		return nil
	},
}

var daemonStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check the running status of background daemons",
	RunE: func(cmd *cobra.Command, args []string) error {
		log.Debug("Checking daemon status...")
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

var daemonServeCmd = &cobra.Command{
	Use:    "serve",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) (runErr error) {
		userDir, err := os.UserCacheDir()

		if err != nil {
			log.Error("Failed to get user cache dir")
			return fmt.Errorf("failed to get user cache dir: %w", err)
		}

		log.Debug("User cache dir", "dir", userDir)

		lockPath := filepath.Join(userDir, "tsukiue", "daemon.lock")

		if err := os.MkdirAll(filepath.Dir(lockPath), 0700); err != nil {
			log.Error("failed to create lock file dir", "err", err)
			return fmt.Errorf("create lock dir: %w", err)
		}

		log.Debug("Lock file path", "path", lockPath)

		fileLock := flock.New(lockPath)

		log.Debug("A new flock instance created")

		locked, err := fileLock.TryLock()

		if err != nil {
			log.Error("Failed to get file lock", "err", err)
			return fmt.Errorf("failed to acquire daemon lock: %w", err)
		}

		if !locked {
			log.Debug("Daemon lock is already held", "locked", locked, "err", err)
			log.Info("Daemon is already running\n")
			log.Info("You can use:\n\ttsukiue daemon attach\tto attach the daemon\n\ttsukiue daemon status\tto check the daemon status\n\ttsukiue daemon stop  \tto stop the background daemon")
			return nil
		}

		defer func() {
			log.Debug("Unlocking flock...")

			err := fileLock.Unlock()
			if err != nil {
				log.Error("Failed to unlock daemon file lock", "err", err)
				runErr = errors.Join(
					runErr,
					fmt.Errorf("failed to unlock daemon.lock: %w", err),
				)
				return
			}

			log.Debug("flock Unlocked")
		}()

		ctx, stop := signal.NotifyContext(
			cmd.Context(),
			os.Interrupt,
			syscall.SIGTERM,
		)

		log.Info("Daemon started", "pid", os.Getpid())

		defer stop()

		<-ctx.Done()

		log.Info("Daemon shutting down")

		return nil
	},
}

func init() {
	daemonStartCmd.Flags().BoolVarP(&attachDaemonWhenRunning, "attach", "a", false, "Attach directly when running a daemon process")

	daemonCmd.AddCommand(daemonStartCmd)
	daemonCmd.AddCommand(daemonStopCmd)
	daemonCmd.AddCommand(daemonStatusCmd)
	daemonCmd.AddCommand(daemonAttachCmd)
	daemonCmd.AddCommand(daemonServeCmd)

	rootCmd.AddCommand(daemonCmd)
}
