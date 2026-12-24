package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Starting background daemon (WIP)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return fmt.Errorf("daemon command is under refactoring for v0.2")
	},
}

func init() {
	rootCmd.AddCommand(daemonCmd)
}
