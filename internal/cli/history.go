package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/paulbuckley/forg/internal/history"
)

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Show log of past operations",
	Long:  "Displays a list of all past forg apply operations.",
	RunE:  runHistory,
}

func runHistory(cmd *cobra.Command, args []string) error {
	ops, err := history.ListOperations()
	if err != nil {
		return err
	}

	if len(ops) == 0 {
		fmt.Println("No operations in history.")
		return nil
	}

	fmt.Printf("forg history — %d operations\n\n", len(ops))

	for _, op := range ops {
		fmt.Printf("  %s  %s  %d moves",
			op.ID,
			op.Timestamp.Format("2006-01-02 15:04:05"),
			len(op.Moves),
		)
		if len(op.DirsCreated) > 0 {
			fmt.Printf(", %d dirs created", len(op.DirsCreated))
		}
		fmt.Println()
	}

	fmt.Println()
	fmt.Println("Run 'forg undo <operation-id>' to reverse an operation.")
	return nil
}
