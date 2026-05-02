package docker

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type ExtraFolder struct {
	HostFolderPath   string `yaml:"hostFolderPath"`
	TargetFolderPath string `yaml:"targetFolderPath"`
}

type Settings struct {
	DockerImage  string        `yaml:"docker-image"`
	Command      string        `yaml:"command"`
	ExtraFolders []ExtraFolder `yaml:"extra-folders"`
}

// ApplyDefaults fills empty fields with hard-coded defaults.
func (s *Settings) ApplyDefaults() {
	if s.DockerImage == "" {
		s.DockerImage = "gigiozzz/coco-claude:latest"
	}
	if s.Command == "" {
		s.Command = "claude"
	}
}

// LoadSettings reads .coco-settings.yaml from workDir first, then $HOME/.coco/.
// Returns zero-value Settings if no file is found or parseable.
func LoadSettings(workDir string) Settings {
	home, _ := os.UserHomeDir()
	candidates := []string{
		filepath.Join(workDir, ".coco-settings.yaml"),
		filepath.Join(home, ".coco", ".coco-settings.yaml"),
	}
	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var s Settings
		if err := yaml.Unmarshal(data, &s); err == nil {
			return s
		}
	}
	return Settings{}
}
