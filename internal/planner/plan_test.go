package planner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewPlan(t *testing.T) {
	actions := []Action{
		{Type: ActionMove, SourcePath: "/a/b.txt", DestPath: "/c/b.txt"},
		{Type: ActionSuggestDelete, SourcePath: "/a/old.zip", DestPath: "/ToDelete/old.zip"},
		{Type: ActionSkipVCS, SourcePath: "/a/project/"},
		{Type: ActionCreateDir, DestPath: "/c/"},
	}

	plan := NewPlan("/a", actions)

	if plan.RootPath != "/a" {
		t.Errorf("expected root path /a, got %s", plan.RootPath)
	}
	if len(plan.Actions) != 4 {
		t.Errorf("expected 4 actions, got %d", len(plan.Actions))
	}
}

func TestPlanSummary(t *testing.T) {
	plan := &Plan{
		Actions: []Action{
			{Type: ActionMove},
			{Type: ActionMove},
			{Type: ActionSuggestDelete},
			{Type: ActionSkipVCS},
			{Type: ActionCreateDir},
		},
	}

	moves, deletes, skips, dirs := plan.Summary()
	if moves != 2 {
		t.Errorf("expected 2 moves, got %d", moves)
	}
	if deletes != 1 {
		t.Errorf("expected 1 delete, got %d", deletes)
	}
	if skips != 1 {
		t.Errorf("expected 1 skip, got %d", skips)
	}
	if dirs != 1 {
		t.Errorf("expected 1 dir, got %d", dirs)
	}
}

func TestPlanSaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	planPath := filepath.Join(tmpDir, "test-plan.json")

	plan := NewPlan("/test", []Action{
		{Type: ActionMove, SourcePath: "/a/file.txt", DestPath: "/b/file.txt", Reason: "test"},
	})

	if err := plan.Save(planPath); err != nil {
		t.Fatalf("saving plan: %v", err)
	}

	loaded, err := LoadPlan(planPath)
	if err != nil {
		t.Fatalf("loading plan: %v", err)
	}

	if loaded.ID != plan.ID {
		t.Errorf("expected ID %s, got %s", plan.ID, loaded.ID)
	}
	if len(loaded.Actions) != 1 {
		t.Errorf("expected 1 action, got %d", len(loaded.Actions))
	}
	if loaded.Actions[0].SourcePath != "/a/file.txt" {
		t.Errorf("expected source path /a/file.txt, got %s", loaded.Actions[0].SourcePath)
	}
}

func TestLoadPlanNotFound(t *testing.T) {
	_, err := LoadPlan("/nonexistent/path.json")
	if err == nil {
		t.Error("expected error for nonexistent plan")
	}
}

func TestDirsToCreate(t *testing.T) {
	plan := &Plan{
		Actions: []Action{
			{Type: ActionCreateDir, DestPath: "/a/b/"},
			{Type: ActionCreateDir, DestPath: "/c/d/"},
			{Type: ActionCreateDir, DestPath: "/a/b/"}, // duplicate
			{Type: ActionMove, SourcePath: "/x", DestPath: "/y"},
		},
	}

	dirs := plan.DirsToCreate()
	if len(dirs) != 2 {
		t.Errorf("expected 2 unique dirs, got %d", len(dirs))
	}
}

func TestLoadPlanInvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	planPath := filepath.Join(tmpDir, "bad.json")
	os.WriteFile(planPath, []byte("not json"), 0o644)

	_, err := LoadPlan(planPath)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}
