package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	sshPort  int
	hostname string
)

var connectCmd = &cobra.Command{
	Use:   "connect <host>",
	Short: "Establish a connection to a target server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]

		fmt.Println(target, sshPort, DebugMode)
		return fmt.Errorf("connect command is under refactoring for v0.2")
	},
}

func init() {
	connectCmd.Flags().IntVarP(&sshPort, "ssh-port", "P", 22, "SSH Connection Port")

	rootCmd.AddCommand(connectCmd)
}
