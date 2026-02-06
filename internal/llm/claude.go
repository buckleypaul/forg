package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"github.com/paulbuckley/forg/internal/planner"
)

// ClaudeClient implements the Client interface using Claude.
type ClaudeClient struct {
	client *anthropic.Client
	model  string
}

// NewClaudeClient creates a new Claude client.
// It looks for the API key in this order:
// 1. ANTHROPIC_API_KEY environment variable
// 2. ~/.claude/ credentials
func NewClaudeClient(model string) (*ClaudeClient, error) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		// Try reading from ~/.claude/ credentials
		key, err := readClaudeCredentials()
		if err != nil {
			return nil, fmt.Errorf("no API key found: set ANTHROPIC_API_KEY or run 'claude' to authenticate\n%w", err)
		}
		apiKey = key
	}

	client := anthropic.NewClient(
		option.WithAPIKey(apiKey),
	)

	return &ClaudeClient{
		client: &client,
		model:  model,
	}, nil
}

func readClaudeCredentials() (string, error) {
	home, _ := os.UserHomeDir()
	credPath := filepath.Join(home, ".claude", "credentials.json")
	data, err := os.ReadFile(credPath)
	if err != nil {
		return "", fmt.Errorf("reading claude credentials: %w", err)
	}
	var creds map[string]any
	if err := json.Unmarshal(data, &creds); err != nil {
		return "", fmt.Errorf("parsing claude credentials: %w", err)
	}
	if key, ok := creds["apiKey"].(string); ok && key != "" {
		return key, nil
	}
	return "", fmt.Errorf("no API key in claude credentials")
}

// AnalyzeFiles sends file information to Claude for categorization.
func (c *ClaudeClient) AnalyzeFiles(userPrompt, filesText, tier string) ([]planner.Action, []string, error) {
	systemPrompt := buildAnalysisSystemPrompt(userPrompt, tier)

	message, err := c.client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 4096,
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(
				fmt.Sprintf("Please analyze these files and propose organization actions:\n\n%s", filesText),
			)),
		},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("calling Claude API: %w", err)
	}

	// Extract text from response
	var responseText string
	for _, block := range message.Content {
		if block.Type == "text" {
			responseText += block.Text
		}
	}

	return parseAnalysisResponse(responseText)
}

// GenerateUserPrompt creates a user-prompt.md from wizard answers.
func (c *ClaudeClient) GenerateUserPrompt(answers map[string]string) (string, error) {
	prompt := `You are helping set up a file organization tool called forg. Based on the user's answers below, generate a well-structured markdown document that describes their file organization preferences. This document will be used as context for future file organization decisions.

The document should include:
1. An "About Me" section summarizing who they are and what they do
2. An "Organization Rules" section with specific, actionable rules for where files should go
3. A "Things to Leave Alone" section listing directories that should not be modified

User's answers:
`
	for key, value := range answers {
		prompt += fmt.Sprintf("- %s: %s\n", key, value)
	}

	message, err := c.client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 2048,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return "", fmt.Errorf("calling Claude API: %w", err)
	}

	var responseText string
	for _, block := range message.Content {
		if block.Type == "text" {
			responseText += block.Text
		}
	}
	return responseText, nil
}

func buildAnalysisSystemPrompt(userPrompt, tier string) string {
	tierInstruction := ""
	switch tier {
	case "metadata":
		tierInstruction = `You are analyzing files based on their metadata only (name, extension, size, date, parent directory).
If you are uncertain about where a file should go (less than 70% confidence), include the file path in the "needs_peek" array so it can be analyzed with content inspection.`
	case "peek":
		tierInstruction = `You are analyzing files with their first ~1KB of content visible.
If you still cannot determine where a file should go, include the file path in the "needs_full" array for complete content analysis.`
	case "full":
		tierInstruction = "You are analyzing files with their full content available. Make your best determination for each file."
	}

	return fmt.Sprintf(`You are forg, an AI file organizer. Your job is to analyze files and suggest where they should be moved based on the user's organization preferences.

%s

## User's Organization Preferences

%s

## Response Format

You MUST respond with a valid JSON object and nothing else. Do not wrap it in markdown code fences. The JSON must have this structure:

{
  "actions": [
    {
      "type": "MOVE",
      "source_path": "/full/path/to/file",
      "dest_path": "/full/path/to/destination/file",
      "reason": "brief explanation"
    },
    {
      "type": "SUGGEST_DELETE",
      "source_path": "/full/path/to/file",
      "dest_path": "/full/path/to/ToDelete/file",
      "reason": "brief explanation"
    }
  ],
  "needs_peek": ["/path/to/uncertain/file"],
  "needs_full": ["/path/to/very/uncertain/file"],
  "dirs_to_create": ["/new/directory/path"]
}

Rules:
- type must be "MOVE" or "SUGGEST_DELETE"
- dest_path must be the full destination path including the filename
- If a file is already well-organized, do not include it in actions
- Include "dirs_to_create" for any new directories that would need to be created
- needs_peek and needs_full are only relevant for metadata and peek tiers respectively
- Never suggest moving files into version-controlled directories
- Always preserve filenames unless there's a clear reason to rename`, tierInstruction, userPrompt)
}

type analysisResponse struct {
	Actions      []jsonAction `json:"actions"`
	NeedsPeek    []string     `json:"needs_peek"`
	NeedsFull    []string     `json:"needs_full"`
	DirsToCreate []string     `json:"dirs_to_create"`
}

type jsonAction struct {
	Type       string `json:"type"`
	SourcePath string `json:"source_path"`
	DestPath   string `json:"dest_path"`
	Reason     string `json:"reason"`
}

func parseAnalysisResponse(text string) ([]planner.Action, []string, error) {
	// Try to find JSON in the response (strip any markdown fences)
	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)

	var resp analysisResponse
	if err := json.Unmarshal([]byte(text), &resp); err != nil {
		return nil, nil, fmt.Errorf("parsing LLM response: %w\nResponse was: %s", err, text[:min(len(text), 500)])
	}

	var actions []planner.Action

	// Add dir creation actions
	for _, dir := range resp.DirsToCreate {
		actions = append(actions, planner.Action{
			Type:     planner.ActionCreateDir,
			DestPath: dir,
		})
	}

	// Add file actions
	for _, a := range resp.Actions {
		actionType := planner.ActionMove
		if a.Type == "SUGGEST_DELETE" {
			actionType = planner.ActionSuggestDelete
		}
		actions = append(actions, planner.Action{
			Type:       actionType,
			SourcePath: a.SourcePath,
			DestPath:   a.DestPath,
			Reason:     a.Reason,
		})
	}

	// Determine which files need deeper analysis
	var needsMore []string
	needsMore = append(needsMore, resp.NeedsPeek...)
	needsMore = append(needsMore, resp.NeedsFull...)

	return actions, needsMore, nil
}
