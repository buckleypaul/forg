package llm

import (
	"testing"

	"github.com/paulbuckley/forg/internal/planner"
)

func TestParseAnalysisResponse(t *testing.T) {
	response := `{
  "actions": [
    {
      "type": "MOVE",
      "source_path": "/Users/test/Downloads/report.pdf",
      "dest_path": "/Users/test/Documents/Work/Reports/report.pdf",
      "reason": "work-related PDF"
    },
    {
      "type": "SUGGEST_DELETE",
      "source_path": "/Users/test/Downloads/installer.dmg",
      "dest_path": "/Users/test/ToDelete/installer.dmg",
      "reason": "installer file"
    }
  ],
  "needs_peek": ["/Users/test/Downloads/mystery.txt"],
  "needs_full": [],
  "dirs_to_create": ["/Users/test/Documents/Work/Reports/"]
}`

	actions, needsMore, err := parseAnalysisResponse(response)
	if err != nil {
		t.Fatalf("parsing: %v", err)
	}

	// Should have 3 actions: 1 dir creation + 1 move + 1 suggest delete
	if len(actions) != 3 {
		t.Errorf("expected 3 actions, got %d", len(actions))
	}

	// First action should be dir creation
	if actions[0].Type != planner.ActionCreateDir {
		t.Errorf("expected first action to be CREATE_DIR, got %s", actions[0].Type)
	}

	// Second should be move
	if actions[1].Type != planner.ActionMove {
		t.Errorf("expected second action to be MOVE, got %s", actions[1].Type)
	}
	if actions[1].SourcePath != "/Users/test/Downloads/report.pdf" {
		t.Errorf("unexpected source path: %s", actions[1].SourcePath)
	}

	// Third should be suggest delete
	if actions[2].Type != planner.ActionSuggestDelete {
		t.Errorf("expected third action to be SUGGEST_DELETE, got %s", actions[2].Type)
	}

	// Should have 1 file needing more analysis
	if len(needsMore) != 1 {
		t.Errorf("expected 1 needs_more, got %d", len(needsMore))
	}
}

func TestParseAnalysisResponseWithCodeFences(t *testing.T) {
	response := "```json\n{\"actions\": [], \"needs_peek\": [], \"needs_full\": [], \"dirs_to_create\": []}\n```"

	actions, _, err := parseAnalysisResponse(response)
	if err != nil {
		t.Fatalf("parsing with code fences: %v", err)
	}
	if len(actions) != 0 {
		t.Errorf("expected 0 actions, got %d", len(actions))
	}
}

func TestParseAnalysisResponseInvalid(t *testing.T) {
	_, _, err := parseAnalysisResponse("not json at all")
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestBuildAnalysisSystemPrompt(t *testing.T) {
	prompt := buildAnalysisSystemPrompt("Keep things tidy", "metadata")
	if prompt == "" {
		t.Error("expected non-empty prompt")
	}
}
