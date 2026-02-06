package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/paulbuckley/forg/internal/config"
	"github.com/paulbuckley/forg/internal/llm"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Interactive wizard to set up forg",
	Long:  "Asks about your workflow and generates a personalized configuration and organization prompt.",
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	fmt.Println()
	fmt.Println("Welcome to forg! Let's set up your file organization preferences.")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	answers := make(map[string]string)

	// Question 1: What do you do?
	fmt.Print("? What do you do for work/hobbies?\n  > ")
	work, _ := reader.ReadString('\n')
	answers["work"] = strings.TrimSpace(work)

	// Question 2: Code projects location
	fmt.Print("\n? Where do you keep your code projects? (e.g. ~/Projects)\n  > ")
	projects, _ := reader.ReadString('\n')
	answers["projects_dir"] = strings.TrimSpace(projects)

	// Question 3: Document organization
	fmt.Println("\n? How do you like your documents organized?")
	fmt.Println("  (1) By topic (finance, health, work, personal)")
	fmt.Println("  (2) By year")
	fmt.Println("  (3) By topic, then year")
	fmt.Print("  > ")
	docOrg, _ := reader.ReadString('\n')
	docOrg = strings.TrimSpace(docOrg)
	switch docOrg {
	case "1":
		answers["doc_organization"] = "by topic (finance, health, work, personal)"
	case "2":
		answers["doc_organization"] = "by year"
	case "3":
		answers["doc_organization"] = "by topic, then year"
	default:
		answers["doc_organization"] = docOrg
	}

	// Question 4: Directories to leave alone
	fmt.Print("\n? Any directories forg should never touch? (comma-separated)\n  > ")
	exclude, _ := reader.ReadString('\n')
	answers["exclude"] = strings.TrimSpace(exclude)

	// Question 5: Delete staging dir
	fmt.Print("\n? Where should forg suggest putting files you might want to delete? (default: ~/ToDelete)\n  > ")
	deleteDir, _ := reader.ReadString('\n')
	deleteDir = strings.TrimSpace(deleteDir)
	if deleteDir == "" {
		deleteDir = "~/ToDelete"
	}
	answers["delete_dir"] = deleteDir

	fmt.Println("\nGenerating your personalization prompt...")

	// Create config
	cfg := config.DefaultConfig()
	cfg.Organize.ToDeleteDir = answers["delete_dir"]

	// Add user-specified exclusions
	if answers["exclude"] != "" {
		for _, dir := range strings.Split(answers["exclude"], ",") {
			dir = strings.TrimSpace(dir)
			if dir != "" {
				cfg.Exclude = append(cfg.Exclude, dir)
			}
		}
	}

	// Save config
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	// Generate user-prompt.md using Claude
	client, err := llm.NewClaudeClient(cfg.LLM.Model)
	if err != nil {
		// If no API key, create a basic prompt from the answers
		fmt.Printf("Note: Could not connect to Claude (%v)\n", err)
		fmt.Println("Creating a basic user prompt from your answers...")
		prompt := generateBasicPrompt(answers)
		if err := os.WriteFile(config.UserPromptPath(), []byte(prompt), 0o644); err != nil {
			return fmt.Errorf("writing user prompt: %w", err)
		}
	} else {
		prompt, err := client.GenerateUserPrompt(answers)
		if err != nil {
			// Fall back to basic prompt
			fmt.Printf("Note: Claude API error (%v)\n", err)
			fmt.Println("Creating a basic user prompt from your answers...")
			prompt = generateBasicPrompt(answers)
		}
		if err := os.WriteFile(config.UserPromptPath(), []byte(prompt), 0o644); err != nil {
			return fmt.Errorf("writing user prompt: %w", err)
		}
	}

	fmt.Printf("✓ Created %s\n", config.ConfigPath())
	fmt.Printf("✓ Created %s\n", config.UserPromptPath())
	fmt.Println()
	fmt.Printf("You can edit %s anytime to refine how forg organizes.\n", config.UserPromptPath())
	fmt.Println("Run 'forg scan ~/Downloads' to try it out!")

	return nil
}

func generateBasicPrompt(answers map[string]string) string {
	var sb strings.Builder
	sb.WriteString("# File Organization Preferences\n\n")
	sb.WriteString("## About Me\n")
	sb.WriteString(fmt.Sprintf("I %s.\n\n", answers["work"]))
	sb.WriteString("## Organization Rules\n")
	if answers["projects_dir"] != "" {
		sb.WriteString(fmt.Sprintf("- Keep all code projects under %s/\n", answers["projects_dir"]))
	}
	sb.WriteString(fmt.Sprintf("- Documents organized %s in ~/Documents/\n", answers["doc_organization"]))
	sb.WriteString(fmt.Sprintf("- Files to delete should go to %s\n", answers["delete_dir"]))
	sb.WriteString("- Keep Desktop clean — anything older than 7 days should be proposed for reorganization\n")
	sb.WriteString("- Screenshots and screen recordings go in ~/Media/Screenshots/\n\n")
	sb.WriteString("## Things to Leave Alone\n")
	if answers["exclude"] != "" {
		for _, dir := range strings.Split(answers["exclude"], ",") {
			dir = strings.TrimSpace(dir)
			if dir != "" {
				sb.WriteString(fmt.Sprintf("- %s\n", dir))
			}
		}
	}
	return sb.String()
}
