package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/paulbuckley/forg/internal/config"
	"github.com/paulbuckley/forg/internal/history"
	"github.com/paulbuckley/forg/internal/planner"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current config, excluded dirs, last scan summary",
	Long:  "Displays the current forg configuration, exclusion list, and a summary of the last scan.",
	RunE:  runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
	if !config.Exists() {
		fmt.Println("forg is not configured. Run 'forg init' to get started.")
		return nil
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	fmt.Println("forg status")
	fmt.Println(strings.Repeat("─", 40))

	// Config
	fmt.Printf("\nLLM Provider: %s (%s)\n", cfg.LLM.Provider, cfg.LLM.Model)
	fmt.Printf("Analysis Tier: %s\n", cfg.Scan.AnalysisTier)
	fmt.Printf("Max Depth: %d\n", cfg.Scan.MaxDepth)
	fmt.Printf("Batch Size: %d\n", cfg.Scan.BatchSize)
	fmt.Printf("Delete Dir: %s\n", cfg.Organize.ToDeleteDir)

	// Exclusions
	fmt.Printf("\nExcluded directories:\n")
	for _, dir := range cfg.Exclude {
		fmt.Printf("  - %s\n", dir)
	}

	// User prompt
	if _, err := os.Stat(config.UserPromptPath()); err == nil {
		fmt.Printf("\nUser prompt: %s\n", config.UserPromptPath())
	} else {
		fmt.Println("\nUser prompt: not configured")
	}

	// Last plan
	if plan, err := planner.LoadPlan(config.LastPlanPath()); err == nil {
		moves, deletes, skips, dirs := plan.Summary()
		fmt.Printf("\nLast scan: %s\n", plan.Timestamp.Format("2006-01-02 15:04:05"))
		fmt.Printf("  Path: %s\n", plan.RootPath)
		fmt.Printf("  %d moves, %d delete suggestions, %d skipped, %d dirs to create\n",
			moves, deletes, skips, dirs)
	} else {
		fmt.Println("\nLast scan: none")
	}

	// History count
	ops, _ := history.ListOperations()
	fmt.Printf("\nHistory: %d operations\n", len(ops))

	return nil
}
