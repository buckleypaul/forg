package executor

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/paulbuckley/forg/internal/history"
)

// UndoResult holds the outcome of an undo operation.
type UndoResult struct {
	MovesReversed int
	DirsRemoved   int
	Errors        int
}

// Undo reverses a previous apply operation.
func Undo(op *history.Operation) (*UndoResult, error) {
	result := &UndoResult{}

	// Reverse moves in reverse order
	for i := len(op.Moves) - 1; i >= 0; i-- {
		move := op.Moves[i]

		// Check the file exists at destination
		if _, err := os.Stat(move.To); os.IsNotExist(err) {
			fmt.Printf("Warning: %s not found at destination, skipping\n", move.To)
			result.Errors++
			continue
		}

		// Ensure source directory still exists
		srcDir := filepath.Dir(move.From)
		if err := os.MkdirAll(srcDir, 0o755); err != nil {
			fmt.Printf("Error recreating source dir: %v, skipping\n", err)
			result.Errors++
			continue
		}

		// Move back
		if err := os.Rename(move.To, move.From); err != nil {
			fmt.Printf("Error reversing move %s → %s: %v\n", move.To, move.From, err)
			result.Errors++
			continue
		}

		fmt.Printf("Restored: %s\n", move.From)
		result.MovesReversed++
	}

	// Remove created directories (if empty)
	for i := len(op.DirsCreated) - 1; i >= 0; i-- {
		dir := op.DirsCreated[i]
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		if len(entries) == 0 {
			if err := os.Remove(dir); err == nil {
				result.DirsRemoved++
				fmt.Printf("Removed empty dir: %s\n", dir)
			}
		}
	}

	return result, nil
}

// DisplayUndoResult prints the undo result.
func DisplayUndoResult(r *UndoResult) {
	fmt.Println()
	fmt.Printf("Undo complete: %d moves reversed, %d empty dirs removed\n", r.MovesReversed, r.DirsRemoved)
	if r.Errors > 0 {
		fmt.Printf("Errors: %d (some files could not be restored)\n", r.Errors)
	}
}
