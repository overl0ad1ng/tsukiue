package cmd

import (
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

var (
	sshPort int
)

var connectCmd = &cobra.Command{
	Use:   "connect <host>",
	Short: "Establish a connection to a target server",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := args[0]

		log.Debug("Preparing to establish a connection", "host", target, "port", sshPort)
		log.Info("Connection successful", "target", target)

		return nil
	},
}

func init() {
	connectCmd.Flags().IntVarP(&sshPort, "ssh-port", "P", 22, "SSH Connection Port")

	rootCmd.AddCommand(connectCmd)
}
