package docker

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config holds the parameters needed to launch the Docker container.
type Config struct {
	Image   string
	Name    string
	Command string // command to run inside the container; defaults to "claude"
	WorkDir string
	Folders []string
}

// BuildArgs returns the docker run argument list for the given config.
func BuildArgs(cfg Config) []string {
	home, _ := os.UserHomeDir()

	args := []string{"run", "--rm", "-it"}
	if cfg.Name != "" {
		args = append(args, "--name", cfg.Name)
		args = append(args, "--hostname", cfg.Name)
	}
	args = append(args, "-e", "TERM=xterm-256color")

	settings := LoadSettings(cfg.WorkDir)
	if len(settings.ExtraFolders) > 0 {
		for _, ef := range settings.ExtraFolders {
			args = append(args, "-v", fmt.Sprintf("%s:%s", ef.HostFolderPath, ef.TargetFolderPath))
		}
	} else {
		claudeDir := filepath.Join(home, ".claude")
		if _, err := os.Stat(claudeDir); err == nil {
			args = append(args, "-v", fmt.Sprintf("%s:/home/agent/.claude", claudeDir))
		}
		claudeConfigDir := filepath.Join(home, ".config", "claude")
		if _, err := os.Stat(claudeConfigDir); err == nil {
			args = append(args, "-v", fmt.Sprintf("%s:/home/agent/.config/claude", claudeConfigDir))
		}
	}

	for _, folder := range cfg.Folders {
		target := folderTarget(cfg.WorkDir, folder)
		args = append(args, "-v", fmt.Sprintf("%s:/workspace/%s", folder, target))
	}

	args = append(args, "-w", "/workspace", cfg.Image, cfg.Command)

	return args
}

// folderTarget returns the container path suffix for a selected folder.
// Relative path from workDir is preserved so that e.g. workDir/pippo/pluto
// mounts at /workspace/pippo/pluto instead of /workspace/pluto.
func folderTarget(workDir, folder string) string {
	if workDir != "" {
		rel, err := filepath.Rel(workDir, folder)
		if err == nil && !strings.HasPrefix(rel, "..") {
			return rel
		}
	}
	return filepath.Base(folder)
}

// DryRunCommand returns the full docker command as a display string.
func DryRunCommand(cfg Config) string {
	return "docker " + strings.Join(BuildArgs(cfg), " ")
}
