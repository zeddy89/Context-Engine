package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/zeddy89/context-engine/internal/runner"
)

var (
	initDescription string
	initStack       string
	initTimeout     time.Duration
)

var initCmd = &cobra.Command{
	Use:   "init [path]",
	Short: "Initialize project with Claude Code",
	Long: `Run an initialization session to create feature_list.json, app_spec.md, and init.sh.

Claude Code will analyze your project description and generate:
- feature_list.json: A comprehensive list of features to implement
- specs/app_spec.md: Technical specifications for the project
- init.sh: Initialization script with dependencies and setup

Examples:
  ce init                                    # Init current directory
  ce init ./my-project                       # Init specific directory
  ce init -D "REST API for user management"  # Provide description
  ce init --stack go -D "CLI tool"           # Specify stack`,
	Args: cobra.MaximumNArgs(1),
	RunE: runInit,
}

func init() {
	initCmd.Flags().StringVarP(&initDescription, "description", "D", "", "project description (required)")
	initCmd.Flags().StringVarP(&initStack, "stack", "s", "", "tech stack (go, rust, python, node, etc.)")
	initCmd.Flags().DurationVar(&initTimeout, "timeout", 30*time.Minute, "session timeout")
}

func runInit(cmd *cobra.Command, args []string) error {
	return runInitWithIO(cmd, args, os.Stdin, os.Stdout)
}

// runInitWithIO allows injection of io.Reader and io.Writer for testing
func runInitWithIO(cmd *cobra.Command, args []string, stdin io.Reader, stdout io.Writer) error {
	projectPath := "."
	if len(args) > 0 {
		projectPath = expandPath(args[0])
	}

	// Get absolute path
	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}
	projectPath = absPath

	// Get project name from directory
	projectName := filepath.Base(projectPath)

	// Get model from config
	model := viper.GetString("model")
	if model == "" {
		model = "sonnet"
	}

	// Get description - required for init
	description := initDescription
	if description == "" {
		// Check if there's a .ce/project.yaml with a description
		description = loadProjectDescription(projectPath)
	}

	if description == "" {
		// Interactive prompt for description
		var err error
		description, err = promptWithIO("Project description", stdin, stdout)
		if err != nil {
			return fmt.Errorf("failed to get description: %w", err)
		}
		if description == "" {
			return fmt.Errorf("project description is required")
		}
	}

	// Get stack
	stack := initStack
	if stack == "" {
		stack = loadProjectStack(projectPath)
	}
	if stack == "" {
		stack = "custom"
	}

	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))
	fmt.Fprintln(stdout, Green("  Context Engine - Project Initialization"))
	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))

	fmt.Fprintf(stdout, "\n%s Starting init session\n", Cyan("→"))
	fmt.Fprintf(stdout, "  Project: %s\n", projectName)
	fmt.Fprintf(stdout, "  Path: %s\n", projectPath)
	fmt.Fprintf(stdout, "  Stack: %s\n", stack)
	fmt.Fprintf(stdout, "  Model: %s\n", model)
	fmt.Fprintf(stdout, "  Timeout: %s\n", initTimeout)
	fmt.Fprintln(stdout)

	fmt.Fprintf(stdout, "%s Description:\n", Blue("📝"))
	fmt.Fprintf(stdout, "  %s\n\n", description)

	fmt.Fprintf(stdout, "%s Running Claude Code...\n", Blue("⟳"))
	fmt.Fprintf(stdout, "  This may take several minutes.\n\n")

	// Configure init session
	cfg := runner.InitConfig{
		ProjectName: projectName,
		ProjectPath: projectPath,
		Language:    stack,
		Description: description,
		Model:       model,
		Timeout:     initTimeout,
		Stdout:      stdout,
		Stderr:      os.Stderr,
	}

	// Run the init session
	ctx := context.Background()
	session := runner.NewInitSession()
	result := session.Run(ctx, cfg)

	fmt.Fprintln(stdout)

	if !result.Success {
		fmt.Fprintf(stdout, "%s Init session failed\n", Red("✗"))
		if result.Error != nil {
			fmt.Fprintf(stdout, "  Error: %v\n", result.Error)
		}
		return result.Error
	}

	// Report results
	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))
	fmt.Fprintf(stdout, "%s Init session complete!\n", Green("✓"))
	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))

	fmt.Fprintf(stdout, "\n%s Duration: %s\n", Cyan("⏱"), result.Duration.Round(time.Second))
	fmt.Fprintf(stdout, "%s Files created: %d/3\n\n", Cyan("📁"), result.FilesCreated())

	// Show status of each file
	if result.FeatureListCreated {
		fmt.Fprintf(stdout, "  %s feature_list.json\n", Green("✓"))
	} else {
		fmt.Fprintf(stdout, "  %s feature_list.json\n", Red("✗"))
	}
	if result.AppSpecCreated {
		fmt.Fprintf(stdout, "  %s specs/app_spec.md\n", Green("✓"))
	} else {
		fmt.Fprintf(stdout, "  %s specs/app_spec.md\n", Yellow("○"))
	}
	if result.InitScriptCreated {
		fmt.Fprintf(stdout, "  %s init.sh\n", Green("✓"))
	} else {
		fmt.Fprintf(stdout, "  %s init.sh\n", Yellow("○"))
	}

	fmt.Fprintln(stdout)
	fmt.Fprintf(stdout, "Next steps:\n")
	if result.InitScriptCreated {
		fmt.Fprintf(stdout, "  1. Review and run: ./init.sh\n")
		fmt.Fprintf(stdout, "  2. Start building: ce loop\n")
	} else {
		fmt.Fprintf(stdout, "  1. Review feature_list.json\n")
		fmt.Fprintf(stdout, "  2. Start building: ce loop\n")
	}
	fmt.Fprintln(stdout)

	return nil
}

// loadProjectDescription attempts to load the project description from .ce/project.yaml
func loadProjectDescription(projectPath string) string {
	ceFile := filepath.Join(projectPath, ".ce", "project.yaml")
	data, err := os.ReadFile(ceFile)
	if err != nil {
		return ""
	}

	// Simple YAML parsing for description field
	for _, line := range splitLines(string(data)) {
		if len(line) > 12 && line[:12] == "description:" {
			return trimSpace(line[12:])
		}
	}
	return ""
}

// loadProjectStack attempts to load the project stack from .ce/project.yaml
func loadProjectStack(projectPath string) string {
	ceFile := filepath.Join(projectPath, ".ce", "project.yaml")
	data, err := os.ReadFile(ceFile)
	if err != nil {
		return ""
	}

	// Simple YAML parsing for stack field
	for _, line := range splitLines(string(data)) {
		if len(line) > 6 && line[:6] == "stack:" {
			return trimSpace(line[6:])
		}
	}
	return ""
}

// splitLines splits a string by newlines
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

// trimSpace removes leading and trailing whitespace
func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}
