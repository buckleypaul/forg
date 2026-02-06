package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the forg configuration.
type Config struct {
	LLM      LLMConfig      `yaml:"llm"`
	Scan     ScanConfig     `yaml:"scan"`
	Exclude  []string       `yaml:"exclude"`
	MoveOnly []string       `yaml:"move_only"`
	Organize OrganizeConfig `yaml:"organize"`
	History  HistoryConfig  `yaml:"history"`
}

type LLMConfig struct {
	Provider string `yaml:"provider"`
	Model    string `yaml:"model"`
}

type ScanConfig struct {
	AnalysisTier string `yaml:"analysis_tier"`
	MaxDepth     int    `yaml:"max_depth"`
	BatchSize    int    `yaml:"batch_size"`
}

type OrganizeConfig struct {
	ToDeleteDir string `yaml:"to_delete_dir"`
}

type HistoryConfig struct {
	MaxEntries int    `yaml:"max_entries"`
	Path       string `yaml:"path"`
}

// DefaultConfig returns a new Config with default values.
func DefaultConfig() *Config {
	return &Config{
		LLM: LLMConfig{
			Provider: "claude",
			Model:    "claude-sonnet-4-5-20250929",
		},
		Scan: ScanConfig{
			AnalysisTier: "tiered",
			MaxDepth:     10,
			BatchSize:    200,
		},
		Exclude: []string{
			"~/Library",
			"~/Applications",
			"~/.config",
			"~/.claude",
			"~/.*",
		},
		MoveOnly: []string{},
		Organize: OrganizeConfig{
			ToDeleteDir: "~/ToDelete",
		},
		History: HistoryConfig{
			MaxEntries: 500,
			Path:       "~/.config/forg/history/",
		},
	}
}

// ConfigDir returns the forg configuration directory path.
func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "forg")
}

// ConfigPath returns the path to the config file.
func ConfigPath() string {
	return filepath.Join(ConfigDir(), "config.yaml")
}

// UserPromptPath returns the path to the user prompt file.
func UserPromptPath() string {
	return filepath.Join(ConfigDir(), "user-prompt.md")
}

// LastPlanPath returns the path to the last plan file.
func LastPlanPath() string {
	return filepath.Join(ConfigDir(), ".last-plan.json")
}

// HistoryDir returns the path to the history directory.
func HistoryDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "forg", "history")
}

// Load reads the config from disk.
func Load() (*Config, error) {
	path := ConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("config not found — run 'forg init' first")
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}
	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}
	return cfg, nil
}

// Save writes the config to disk.
func (c *Config) Save() error {
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}
	if err := os.WriteFile(ConfigPath(), data, 0o644); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	return nil
}

// Exists returns true if the config file exists.
func Exists() bool {
	_, err := os.Stat(ConfigPath())
	return err == nil
}

// ExpandPath expands ~ to the user's home directory.
func ExpandPath(path string) string {
	if len(path) == 0 {
		return path
	}
	if path[0] == '~' {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[1:])
	}
	return path
}
