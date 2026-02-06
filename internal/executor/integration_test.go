package executor

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/paulbuckley/forg/internal/history"
	"github.com/paulbuckley/forg/internal/planner"
)

func TestApplyAndUndo(t *testing.T) {
	home, _ := os.UserHomeDir()

	// Create a temp directory under home (required by forg)
	tmpDir, err := os.MkdirTemp(home, "forg-integ-*")
	if err != nil {
		t.Fatalf("creating temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	srcDir := filepath.Join(tmpDir, "source")
	destDir := filepath.Join(tmpDir, "dest")
	os.MkdirAll(srcDir, 0o755)

	// Create test files
	file1 := filepath.Join(srcDir, "file1.txt")
	file2 := filepath.Join(srcDir, "file2.txt")
	os.WriteFile(file1, []byte("content1"), 0o644)
	os.WriteFile(file2, []byte("content2"), 0o644)

	// Create a plan
	plan := &planner.Plan{
		ID:        "forg-test-integ",
		Timestamp: time.Now(),
		RootPath:  srcDir,
		Actions: []planner.Action{
			{
				Type:     planner.ActionCreateDir,
				DestPath: destDir,
			},
			{
				Type:       planner.ActionMove,
				SourcePath: file1,
				DestPath:   filepath.Join(destDir, "file1.txt"),
			},
			{
				Type:       planner.ActionMove,
				SourcePath: file2,
				DestPath:   filepath.Join(destDir, "file2.txt"),
			},
		},
	}

	// Apply
	result, err := Apply(plan)
	if err != nil {
		t.Fatalf("applying plan: %v", err)
	}

	if result.MovesApplied != 2 {
		t.Errorf("expected 2 moves applied, got %d", result.MovesApplied)
	}

	// Verify files moved
	if _, err := os.Stat(file1); !os.IsNotExist(err) {
		t.Error("expected source file1 to be gone")
	}
	if _, err := os.Stat(filepath.Join(destDir, "file1.txt")); err != nil {
		t.Error("expected dest file1 to exist")
	}

	// Load the saved operation and undo
	op := &history.Operation{
		ID:        plan.ID,
		Timestamp: time.Now(),
		Moves: []history.Move{
			{From: file1, To: filepath.Join(destDir, "file1.txt")},
			{From: file2, To: filepath.Join(destDir, "file2.txt")},
		},
		DirsCreated: []string{destDir},
	}

	undoResult, err := Undo(op)
	if err != nil {
		t.Fatalf("undoing: %v", err)
	}

	if undoResult.MovesReversed != 2 {
		t.Errorf("expected 2 moves reversed, got %d", undoResult.MovesReversed)
	}

	// Verify files restored
	if _, err := os.Stat(file1); err != nil {
		t.Error("expected source file1 to be restored")
	}
	if _, err := os.Stat(file2); err != nil {
		t.Error("expected source file2 to be restored")
	}
}
