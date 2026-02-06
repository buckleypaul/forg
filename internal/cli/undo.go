package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/paulbuckley/forg/internal/executor"
	"github.com/paulbuckley/forg/internal/history"
)

var undoCmd = &cobra.Command{
	Use:   "undo [operation-id]",
	Short: "Reverse a previous apply operation",
	Long:  "Undoes a previous apply operation. If no operation ID is given, reverses the most recent one.",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runUndo,
}

func runUndo(cmd *cobra.Command, args []string) error {
	var op *history.Operation
	var err error

	if len(args) > 0 {
		op, err = history.LoadOperation(args[0])
	} else {
		op, err = history.LatestOperation()
	}
	if err != nil {
		return err
	}

	fmt.Printf("Undoing operation %s (%d moves to reverse)...\n", op.ID, len(op.Moves))
	fmt.Println()

	result, err := executor.Undo(op)
	if err != nil {
		return fmt.Errorf("undoing operation: %w", err)
	}

	executor.DisplayUndoResult(result)
	return nil
}
