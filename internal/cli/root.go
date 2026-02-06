package cli

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "forg",
	Short: "forg — AI-powered file organizer",
	Long: `forg uses AI (Claude) to intelligently organize files within your home directory.
It analyzes file metadata and content, generates a reorganization plan, and
executes moves only after your explicit approval.

forg never deletes files. All operations are logged and fully reversible.`,
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(scanCmd)
	rootCmd.AddCommand(applyCmd)
	rootCmd.AddCommand(undoCmd)
	rootCmd.AddCommand(historyCmd)
	rootCmd.AddCommand(statusCmd)
}
