package cmd

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "coco",
	Short: "coco — multi-folder Claude agent launcher",
	Long:  `coco picks project folders, mounts them, and launches a Claude agent in Docker.`,
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.RunE = runCmd.RunE
}
