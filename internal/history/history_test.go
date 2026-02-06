package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestOperationSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	histDir := filepath.Join(tmpDir, "history")
	os.MkdirAll(histDir, 0o755)

	op := &Operation{
		ID:        "forg-test-001",
		Timestamp: time.Now(),
		Moves: []Move{
			{From: "/a/file.txt", To: "/b/file.txt"},
			{From: "/c/doc.pdf", To: "/d/doc.pdf"},
		},
		DirsCreated: []string{"/b/", "/d/"},
	}

	// Marshal and save
	data, err := yaml.Marshal(op)
	if err != nil {
		t.Fatalf("marshaling: %v", err)
	}
	savePath := filepath.Join(histDir, op.ID+".yaml")
	if err := os.WriteFile(savePath, data, 0o644); err != nil {
		t.Fatalf("writing: %v", err)
	}

	// Load it back
	loadedData, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatalf("reading: %v", err)
	}
	var loaded Operation
	if err := yaml.Unmarshal(loadedData, &loaded); err != nil {
		t.Fatalf("unmarshaling: %v", err)
	}

	if loaded.ID != op.ID {
		t.Errorf("expected ID %s, got %s", op.ID, loaded.ID)
	}
	if len(loaded.Moves) != 2 {
		t.Errorf("expected 2 moves, got %d", len(loaded.Moves))
	}
	if len(loaded.DirsCreated) != 2 {
		t.Errorf("expected 2 dirs, got %d", len(loaded.DirsCreated))
	}
}

func TestFormatOperation(t *testing.T) {
	op := &Operation{
		ID:        "forg-test-002",
		Timestamp: time.Date(2026, 2, 6, 14, 30, 0, 0, time.UTC),
		Moves: []Move{
			{From: "/a", To: "/b"},
		},
		DirsCreated: []string{"/c"},
	}

	result := FormatOperation(op)
	if result == "" {
		t.Error("expected non-empty format output")
	}
}
