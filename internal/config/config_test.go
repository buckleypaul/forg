package config

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.LLM.Provider != "claude" {
		t.Errorf("expected provider 'claude', got %q", cfg.LLM.Provider)
	}
	if cfg.Scan.MaxDepth != 10 {
		t.Errorf("expected max_depth 10, got %d", cfg.Scan.MaxDepth)
	}
	if cfg.Scan.BatchSize != 200 {
		t.Errorf("expected batch_size 200, got %d", cfg.Scan.BatchSize)
	}
	if len(cfg.Exclude) == 0 {
		t.Error("expected default exclusions")
	}
}

func TestExpandPath(t *testing.T) {
	home, _ := os.UserHomeDir()

	tests := []struct {
		input    string
		expected string
	}{
		{"~/Downloads", filepath.Join(home, "Downloads")},
		{"~/", home},
		{"/absolute/path", "/absolute/path"},
		{"relative/path", "relative/path"},
		{"", ""},
	}

	for _, tt := range tests {
		result := ExpandPath(tt.input)
		if result != tt.expected {
			t.Errorf("ExpandPath(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestConfigRoundTrip(t *testing.T) {
	cfg := DefaultConfig()
	cfg.LLM.Model = "test-model"
	cfg.Scan.BatchSize = 42

	data, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshaling: %v", err)
	}

	var loaded Config
	if err := yaml.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("unmarshaling: %v", err)
	}

	if loaded.LLM.Model != "test-model" {
		t.Errorf("expected model 'test-model', got %q", loaded.LLM.Model)
	}
	if loaded.Scan.BatchSize != 42 {
		t.Errorf("expected batch_size 42, got %d", loaded.Scan.BatchSize)
	}
}
