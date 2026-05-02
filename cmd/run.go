package cmd

import (
	"os"

	"github.com/cubbit/coco/internal/docker"
	"github.com/cubbit/coco/internal/tui"
	"github.com/spf13/cobra"
)

var (
	flagDockerImage      string
	flagDirectory        string
	flagContainerCommand string
	flagDryRun           bool
	flagAutoMount        bool
	flagOpenCode         bool
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Pick folders and launch Claude in Docker",
	RunE:  runMain,
}

func init() {
	workDir, _ := os.Getwd()
	s := docker.LoadSettings(workDir)
	s.ApplyDefaults()

	runCmd.Flags().StringVar(&flagDockerImage, "docker-image", s.DockerImage, "Docker image to use")
	runCmd.Flags().StringVarP(&flagDirectory, "directory", "d", "", "Working directory (default: cwd)")
	runCmd.Flags().StringVar(&flagContainerCommand, "command", s.Command, "Command to run inside the container")
	runCmd.Flags().BoolVar(&flagDryRun, "dry-run", false, "Print docker command without executing")
	runCmd.Flags().BoolVar(&flagAutoMount, "automount", false, "Auto-select and launch all top-level eligible folders")
	runCmd.Flags().BoolVar(&flagOpenCode, "opencode", false, "Launch opencode directly in the working directory (no Docker)")
}

func runMain(cmd *cobra.Command, args []string) error {
	workDir, err := resolveWorkDir(flagDirectory)
	if err != nil {
		return err
	}

	return tui.RunApp(workDir, flagDockerImage, flagContainerCommand, flagDryRun, flagAutoMount, flagOpenCode)
}

func resolveWorkDir(dir string) (string, error) {
	if dir != "" {
		return dir, nil
	}
	return os.Getwd()
}
