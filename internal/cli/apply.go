package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/paulbuckley/forg/internal/config"
	"github.com/paulbuckley/forg/internal/executor"
	"github.com/paulbuckley/forg/internal/planner"
)

var applyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Execute the most recent scan plan",
	Long:  "Applies the reorganization plan from the last 'forg scan' command. Prompts for conflict resolution.",
	RunE:  runApply,
}

func runApply(cmd *cobra.Command, args []string) error {
	// Load last plan
	plan, err := planner.LoadPlan(config.LastPlanPath())
	if err != nil {
		return err
	}

	moves, deletes, skips, _ := plan.Summary()
	total := moves + deletes + skips

	fmt.Printf("Applying plan: %d actions (%d moves, %d delete suggestions, %d skips)\n", total, moves, deletes, skips)
	fmt.Println()

	// Apply plan
	result, err := executor.Apply(plan)
	if err != nil {
		return fmt.Errorf("applying plan: %w", err)
	}

	executor.DisplayResult(result)
	return nil
}
