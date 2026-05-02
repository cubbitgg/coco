package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	Version   = "dev"
	Commit    = "none"
	GoVersion = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version, commit, and Go version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("coco %s (commit: %s, go: %s)\n", Version, Commit, GoVersion)
	},
}
