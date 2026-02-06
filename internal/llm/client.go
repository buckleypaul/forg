package llm

import (
	"github.com/paulbuckley/forg/internal/planner"
)

// Client is the interface for LLM providers.
type Client interface {
	// AnalyzeFiles sends file information to the LLM and returns proposed actions.
	// tier indicates the analysis depth: "metadata", "peek", or "full".
	// Returns actions, a list of file paths needing deeper analysis, and any error.
	AnalyzeFiles(userPrompt, filesText, tier string) ([]planner.Action, []string, error)

	// GenerateUserPrompt creates a user-prompt.md from wizard answers.
	GenerateUserPrompt(answers map[string]string) (string, error)
}
