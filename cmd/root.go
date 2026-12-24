package cmd

import (
	"fmt"
	"os"
	"strconv"
	"tsukiue/internal/buildinfo"

	"github.com/spf13/cobra"
)

var Version = "v0.1.0-dev"

// 编译期通过 -ldflags "-X myapp/cmd.debugBuild=true" 注入默认值
var debugBuild string
var DebugMode, _ = strconv.ParseBool(debugBuild)

var rootCmd = &cobra.Command{
	Use:     "tsukiue",
	Version: fmt.Sprintf("%s (%s)", buildinfo.Version, buildinfo.Codename),
	Short:   "Manage your SSH, simplified, powerful, everything is under control.",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if DebugMode {
			fmt.Println("[DEBUG] Debug logging has been enabled")
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&DebugMode, "debug", DebugMode, "Enable debug mode")
	rootCmd.Flags().BoolP("version", "v", false, "Tsukiue version")
}
