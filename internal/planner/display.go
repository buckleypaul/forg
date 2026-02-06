package planner

import (
	"fmt"
	"strings"
)

// DisplayPlan prints the plan to the terminal.
func DisplayPlan(plan *Plan) {
	moves, deletes, skips, dirs := plan.Summary()
	total := moves + deletes + skips

	fmt.Println()
	fmt.Printf("forg scan results — %d files analyzed\n", total)
	fmt.Println(strings.Repeat("─", 50))
	fmt.Println()

	// Show CREATE DIR actions first
	for _, a := range plan.Actions {
		if a.Type == ActionCreateDir {
			fmt.Printf("  CREATE DIR  %s\n", a.DestPath)
			fmt.Println()
		}
	}

	// Show MOVE actions
	for _, a := range plan.Actions {
		if a.Type == ActionMove {
			fmt.Printf("  MOVE  %s\n", a.SourcePath)
			fmt.Printf("    →  %s\n", a.DestPath)
			if a.Reason != "" {
				fmt.Printf("       (%s)\n", a.Reason)
			}
			fmt.Println()
		}
	}

	// Show SUGGEST DELETE actions
	for _, a := range plan.Actions {
		if a.Type == ActionSuggestDelete {
			fmt.Printf("  SUGGEST DELETE  %s\n", a.SourcePath)
			fmt.Printf("    →  %s\n", a.DestPath)
			if a.Reason != "" {
				fmt.Printf("       (%s)\n", a.Reason)
			}
			fmt.Println()
		}
	}

	// Show SKIP actions
	for _, a := range plan.Actions {
		if a.Type == ActionSkipVCS {
			fmt.Printf("  SKIP (in git repo)  %s\n", a.SourcePath)
			fmt.Println()
		}
	}

	fmt.Println(strings.Repeat("─", 50))
	fmt.Printf("%d files: %d moves, %d delete suggestions, %d skipped\n", total, moves, deletes, skips)
	if dirs > 0 {
		fmt.Printf("%d directories to create\n", dirs)
	}
	fmt.Println()
	fmt.Println("Run 'forg apply' to execute this plan.")
}
