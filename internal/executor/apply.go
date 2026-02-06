package executor

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/paulbuckley/forg/internal/history"
	"github.com/paulbuckley/forg/internal/planner"
)

// ApplyResult holds the outcome of applying a plan.
type ApplyResult struct {
	MovesApplied   int
	DirsCreated    int
	Skipped        int
	ConflictSkips  int
	VCSSkips       int
	OperationID    string
}

// Apply executes a plan, prompting the user for conflicts.
func Apply(plan *planner.Plan) (*ApplyResult, error) {
	result := &ApplyResult{}
	op := &history.Operation{
		ID:        plan.ID,
		Timestamp: time.Now(),
	}

	// Validate files still exist
	for _, action := range plan.Actions {
		if action.Type == planner.ActionMove || action.Type == planner.ActionSuggestDelete {
			if _, err := os.Stat(action.SourcePath); os.IsNotExist(err) {
				fmt.Printf("Warning: %s no longer exists, skipping\n", action.SourcePath)
			}
		}
	}

	// Create needed directories first
	for _, dir := range plan.DirsToCreate() {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("creating directory %s: %w", dir, err)
		}
		op.DirsCreated = append(op.DirsCreated, dir)
		result.DirsCreated++
		fmt.Printf("Created directory: %s\n", dir)
	}

	// Execute moves
	reader := bufio.NewReader(os.Stdin)
	for _, action := range plan.Actions {
		switch action.Type {
		case planner.ActionSkipVCS:
			result.VCSSkips++
			result.Skipped++
			continue

		case planner.ActionCreateDir:
			// Already handled above
			continue

		case planner.ActionMove, planner.ActionSuggestDelete:
			if _, err := os.Stat(action.SourcePath); os.IsNotExist(err) {
				result.Skipped++
				continue
			}

			destPath := action.DestPath

			// Check for conflict
			if _, err := os.Stat(destPath); err == nil {
				fmt.Printf("\nConflict: %s already exists at destination\n", filepath.Base(destPath))
				fmt.Print("  [s]kip / [r]ename / [o]verwrite: ")
				input, _ := reader.ReadString('\n')
				input = strings.TrimSpace(strings.ToLower(input))

				switch input {
				case "s", "skip":
					result.ConflictSkips++
					result.Skipped++
					continue
				case "r", "rename":
					destPath = generateUniqueName(destPath)
					fmt.Printf("  Renamed to: %s\n", filepath.Base(destPath))
				case "o", "overwrite":
					// Proceed with overwrite
				default:
					fmt.Println("  Skipping (unrecognized input)")
					result.ConflictSkips++
					result.Skipped++
					continue
				}
			}

			// Ensure destination directory exists
			destDir := filepath.Dir(destPath)
			if err := os.MkdirAll(destDir, 0o755); err != nil {
				fmt.Printf("Error creating dir %s: %v, skipping\n", destDir, err)
				result.Skipped++
				continue
			}

			// Execute move
			if err := os.Rename(action.SourcePath, destPath); err != nil {
				fmt.Printf("Error moving %s: %v, skipping\n", action.SourcePath, err)
				result.Skipped++
				continue
			}

			op.Moves = append(op.Moves, history.Move{
				From: action.SourcePath,
				To:   destPath,
			})
			result.MovesApplied++
		}
	}

	// Save operation to history
	if err := op.Save(); err != nil {
		return nil, fmt.Errorf("saving operation history: %w", err)
	}
	result.OperationID = op.ID

	return result, nil
}

// DisplayResult prints the apply result.
func DisplayResult(r *ApplyResult) {
	fmt.Println()
	fmt.Printf("Applied: %d moves, %d dirs created\n", r.MovesApplied, r.DirsCreated)
	if r.Skipped > 0 {
		fmt.Printf("Skipped: %d (conflicts: %d, VCS: %d)\n", r.Skipped, r.ConflictSkips, r.VCSSkips)
	}
	fmt.Printf("Operation ID: %s\n", r.OperationID)
	fmt.Printf("Run 'forg undo %s' to reverse.\n", r.OperationID)
}

func generateUniqueName(path string) string {
	dir := filepath.Dir(path)
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(filepath.Base(path), ext)

	for i := 1; ; i++ {
		newName := fmt.Sprintf("%s_%d%s", base, i, ext)
		newPath := filepath.Join(dir, newName)
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath
		}
	}
}
