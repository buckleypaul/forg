package analyzer

import (
	"fmt"

	"github.com/paulbuckley/forg/internal/llm"
	"github.com/paulbuckley/forg/internal/planner"
	"github.com/paulbuckley/forg/internal/scanner"
)

// Analyzer handles the tiered analysis of files using the LLM.
type Analyzer struct {
	client     llm.Client
	userPrompt string
	batchSize  int
	tier       string
}

// New creates a new Analyzer.
func New(client llm.Client, userPrompt string, batchSize int, tier string) *Analyzer {
	return &Analyzer{
		client:     client,
		userPrompt: userPrompt,
		batchSize:  batchSize,
		tier:       tier,
	}
}

// Analyze processes files through the tiered analysis pipeline.
func (a *Analyzer) Analyze(files []scanner.FileInfo) ([]planner.Action, error) {
	if len(files) == 0 {
		return nil, nil
	}

	// Batch files
	batches := batchFiles(files, a.batchSize)
	var allActions []planner.Action

	for i, batch := range batches {
		fmt.Printf("Analyzing batch %d/%d (%d files)...\n", i+1, len(batches), len(batch))

		actions, err := a.analyzeBatch(batch)
		if err != nil {
			return nil, fmt.Errorf("analyzing batch %d: %w", i+1, err)
		}
		allActions = append(allActions, actions...)
	}

	return allActions, nil
}

func (a *Analyzer) analyzeBatch(files []scanner.FileInfo) ([]planner.Action, error) {
	metadata := BatchToMetadata(files)
	filesText := FormatFilesForPrompt(metadata)

	// For tiered analysis, start with metadata only
	actions, needsPeek, err := a.client.AnalyzeFiles(a.userPrompt, filesText, "metadata")
	if err != nil {
		return nil, err
	}

	if a.tier == "metadata" || len(needsPeek) == 0 {
		return actions, nil
	}

	// Tier 2: Peek at uncertain files
	var peekFiles []scanner.FileInfo
	peekSet := make(map[string]bool)
	for _, path := range needsPeek {
		peekSet[path] = true
	}
	for i := range files {
		if peekSet[files[i].Path] && !files[i].IsBinary {
			if err := PeekFile(&files[i]); err != nil {
				continue
			}
			peekFiles = append(peekFiles, files[i])
		}
	}

	if len(peekFiles) > 0 {
		peekText := formatFilesWithContent(peekFiles, false)
		peekActions, needsFull, err := a.client.AnalyzeFiles(a.userPrompt, peekText, "peek")
		if err != nil {
			return nil, err
		}

		// Replace actions for peeked files
		actions = mergeActions(actions, peekActions, peekSet)

		if a.tier == "peek" || len(needsFull) == 0 {
			return actions, nil
		}

		// Tier 3: Full content for remaining uncertain files
		fullSet := make(map[string]bool)
		for _, path := range needsFull {
			fullSet[path] = true
		}
		var fullFiles []scanner.FileInfo
		for i := range files {
			if fullSet[files[i].Path] && !files[i].IsBinary {
				if err := ReadFullFile(&files[i]); err != nil {
					continue
				}
				fullFiles = append(fullFiles, files[i])
			}
		}

		if len(fullFiles) > 0 {
			fullText := formatFilesWithContent(fullFiles, true)
			fullActions, _, err := a.client.AnalyzeFiles(a.userPrompt, fullText, "full")
			if err != nil {
				return nil, err
			}
			actions = mergeActions(actions, fullActions, fullSet)
		}
	}

	return actions, nil
}

func formatFilesWithContent(files []scanner.FileInfo, full bool) string {
	var result string
	for _, f := range files {
		content := f.PeekContent
		if full && f.FullContent != "" {
			content = f.FullContent
		}
		result += fmt.Sprintf("--- File: %s (%s, %s) ---\n%s\n\n",
			f.Path, f.Extension, humanizeSize(f.Size), content)
	}
	return result
}

func mergeActions(existing, updated []planner.Action, updateSet map[string]bool) []planner.Action {
	var result []planner.Action
	for _, a := range existing {
		if !updateSet[a.SourcePath] {
			result = append(result, a)
		}
	}
	result = append(result, updated...)
	return result
}

func batchFiles(files []scanner.FileInfo, batchSize int) [][]scanner.FileInfo {
	var batches [][]scanner.FileInfo
	for i := 0; i < len(files); i += batchSize {
		end := i + batchSize
		if end > len(files) {
			end = len(files)
		}
		batches = append(batches, files[i:end])
	}
	return batches
}
