package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/paulbuckley/forg/internal/analyzer"
	"github.com/paulbuckley/forg/internal/config"
	"github.com/paulbuckley/forg/internal/llm"
	"github.com/paulbuckley/forg/internal/planner"
	"github.com/paulbuckley/forg/internal/scanner"
)

var scanCmd = &cobra.Command{
	Use:   "scan <path>",
	Short: "Scan a directory and produce an organization plan",
	Long:  "Analyzes files in the given directory using AI and produces a reorganization plan.",
	Args:  cobra.ExactArgs(1),
	RunE:  runScan,
}

func runScan(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Expand the path
	scanPath := config.ExpandPath(args[0])

	// Read user prompt
	userPrompt, err := os.ReadFile(config.UserPromptPath())
	if err != nil {
		return fmt.Errorf("reading user prompt: %w — run 'forg init' first", err)
	}

	fmt.Printf("Scanning %s...\n", scanPath)

	// Scan directory
	scanResult, err := scanner.ScanDir(scanPath, scanner.ScanOptions{
		MaxDepth:     cfg.Scan.MaxDepth,
		ExcludeGlobs: cfg.Exclude,
	})
	if err != nil {
		return fmt.Errorf("scanning: %w", err)
	}

	fmt.Printf("Found %d files, %d VCS directories\n", len(scanResult.Files), len(scanResult.VCSDirs))

	if len(scanResult.Files) == 0 {
		fmt.Println("No files to organize.")
		return nil
	}

	// Create LLM client
	client, err := llm.NewClaudeClient(cfg.LLM.Model)
	if err != nil {
		return fmt.Errorf("creating LLM client: %w", err)
	}

	// Analyze files
	a := analyzer.New(client, string(userPrompt), cfg.Scan.BatchSize, cfg.Scan.AnalysisTier)
	actions, err := a.Analyze(scanResult.Files)
	if err != nil {
		return fmt.Errorf("analyzing files: %w", err)
	}

	// Add VCS skip actions
	for _, vcsDir := range scanResult.VCSDirs {
		actions = append(actions, planner.Action{
			Type:       planner.ActionSkipVCS,
			SourcePath: vcsDir,
			Reason:     "version controlled directory",
		})
	}

	// Create plan
	plan := planner.NewPlan(scanPath, actions)

	// Display plan
	planner.DisplayPlan(plan)

	// Save plan
	if err := plan.Save(config.LastPlanPath()); err != nil {
		return fmt.Errorf("saving plan: %w", err)
	}

	return nil
}
