package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	AppName    = "edo"
	ConfigFile = "config.yaml"
)

type TrackedFile struct {
	SourcePath string `yaml:"source_path"`
	RepoPath   string `yaml:"repo_path"`
	IsTemplate bool   `yaml:"is_template"`
}

type TemplateValues map[string]string

type Config struct {
	TrackedFiles   []TrackedFile  `yaml:"tracked_files"`
	TemplateValues TemplateValues `yaml:"template_values"`
}

// EdoDir returns the path to ~/.edo
func EdoDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		panic("cannot determine home directory: " + err.Error())
	}
	return filepath.Join(home, ".edo")
}

// ConfigPath returns the path to ~/.edo/config.yaml
func ConfigPath() string {
	return filepath.Join(EdoDir(), ConfigFile)
}

// TrackedDir returns the path to ~/.edo/tracked/
func TrackedDir() string {
	return filepath.Join(EdoDir(), "tracked")
}

// TemplatesDir returns the path to ~/.edo/templates/
func TemplatesDir() string {
	return filepath.Join(EdoDir(), "templates")
}

// Load reads the config from ~/.edo/config.yaml
func Load() (*Config, error) {
	cfg := &Config{
		TrackedFiles:   []TrackedFile{},
		TemplateValues: TemplateValues{},
	}

	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	if cfg.TrackedFiles == nil {
		cfg.TrackedFiles = []TrackedFile{}
	}
	if cfg.TemplateValues == nil {
		cfg.TemplateValues = TemplateValues{}
	}

	return cfg, nil
}

// Save writes the config to ~/.edo/config.yaml
func Save(cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(ConfigPath(), data, 0644)
}

// SourceToRepoPath converts an absolute file path to a relative path inside the repo.
func SourceToRepoPath(absPath string) string {
	cleaned := filepath.Clean(absPath)

	if runtime.GOOS == "windows" {
		cleaned = strings.Replace(cleaned, ":", "", 1)
	} else {
		cleaned = strings.TrimPrefix(cleaned, string(filepath.Separator))
	}

	cleaned = filepath.ToSlash(cleaned)
	return "tracked/" + cleaned
}

// RepoToSourcePath converts a repo-relative path back to the absolute system path.
func RepoToSourcePath(repoPath string) string {
	rel := strings.TrimPrefix(repoPath, "tracked/")

	if runtime.GOOS == "windows" {
		parts := strings.SplitN(rel, "/", 2)
		if len(parts) == 2 {
			return parts[0] + ":\\" + filepath.FromSlash(parts[1])
		}
		return parts[0] + ":\\"
	}

	return "/" + filepath.FromSlash(rel)
}

// IsTracked checks if a source path is already tracked
func (c *Config) IsTracked(sourcePath string) bool {
	for _, f := range c.TrackedFiles {
		if f.SourcePath == sourcePath {
			return true
		}
	}
	return false
}

// AddTrackedFile adds a file to the tracked list
func (c *Config) AddTrackedFile(sourcePath, repoPath string, isTemplate bool) {
	c.TrackedFiles = append(c.TrackedFiles, TrackedFile{
		SourcePath: sourcePath,
		RepoPath:   repoPath,
		IsTemplate: isTemplate,
	})
}

// RemoveTrackedFile removes a file from the tracked list
func (c *Config) RemoveTrackedFile(sourcePath string) {
	filtered := make([]TrackedFile, 0, len(c.TrackedFiles))
	for _, f := range c.TrackedFiles {
		if f.SourcePath != sourcePath {
			filtered = append(filtered, f)
		}
	}
	c.TrackedFiles = filtered
}
