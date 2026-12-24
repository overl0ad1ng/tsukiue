package cmd

import (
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

var daemonForeground bool

var daemonStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the background daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		log.Info("Starting daemon...", "foreground", daemonForeground)
		// TODO: 调用 internal/daemon 的启动逻辑
		return nil
	},
}

var daemonStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the background daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		log.Info("Sending a stop signal to daemon...")
		// TODO: 通过 IPC 或 PID 文件停止进程
		return nil
	},
}

var daemonStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check the running status of background daemons",
	RunE: func(cmd *cobra.Command, args []string) error {
		log.Info("Check daemon status...")
		return nil
	},
}

func init() {
	daemonStartCmd.Flags().BoolVarP(&daemonForeground, "foreground", "f", false, "Run in the foreground instead of moving to the background")

	daemonCmd.AddCommand(daemonStartCmd)
	daemonCmd.AddCommand(daemonStopCmd)
	daemonCmd.AddCommand(daemonStatusCmd)

	rootCmd.AddCommand(daemonCmd)
}
