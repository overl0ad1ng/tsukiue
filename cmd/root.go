package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"
	"tsukiue/internal/buildinfo"

	"charm.land/fang/v2"
	"github.com/charmbracelet/log"
	"github.com/spf13/cobra"
)

// 编译期通过 -ldflags "-X myapp/cmd.debugBuild=true" 注入默认值
var debugBuild string
var DebugMode, _ = strconv.ParseBool(debugBuild)

var rootCmd = &cobra.Command{
	Use:     "tsukiue",
	Version: fmt.Sprintf("%s (%s)", buildinfo.Version, buildinfo.Codename),
	Short:   "Manage your SSH, simplified, powerful, everything is under control.",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		initLogger()
	},
}

func initLogger() {
	log.SetOutput(os.Stderr)
	log.SetTimeFormat(time.TimeOnly)

	if DebugMode {
		log.SetLevel(log.DebugLevel)
		log.SetReportCaller(true)
		log.Debug("Debug mode enabled")
	} else {
		log.SetLevel(log.InfoLevel)
		log.SetReportCaller(false)
	}
}

func Execute() {
	if err := fang.Execute(context.Background(), rootCmd, fang.WithVersion(rootCmd.Version)); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&DebugMode, "debug", DebugMode, "Enable debug mode")
	rootCmd.Flags().BoolP("version", "v", false, "Tsukiue version")
}
