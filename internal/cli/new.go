package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/zeddy89/context-engine/internal/git"
	"github.com/zeddy89/context-engine/internal/harness"
	"github.com/zeddy89/context-engine/internal/mcp"
	"github.com/zeddy89/context-engine/internal/scaffold"
)

// NewProjectConfig holds all configuration for creating a new project
type NewProjectConfig struct {
	Name        string
	Path        string
	Stack       string
	Description string
	Model       string
	Scaffold    bool
	MCPPreset   string
	WithQA      bool
}

// Available stacks for project creation
var availableStacks = []string{
	"go",
	"rust",
	"python",
	"node",
	"fullstack",
	"custom",
}

var (
	newName        string
	newDescription string
	newStack       string
	scaffoldAgentic bool
	mcpPreset       string
	withQA          bool
)

var newCmd = &cobra.Command{
	Use:   "new [path]",
	Short: "Create a new project",
	Long: `Create a new project with Context Engine harness.

If path is provided, creates project at that location.
Otherwise, prompts for project details interactively.

Examples:
  ce new                     # Interactive mode
  ce new ./my-project        # Create at path with interactive prompts
  ce new ./my-project --name "My Project" --stack go  # Non-interactive`,
	Args: cobra.MaximumNArgs(1),
	RunE: runNew,
}

func init() {
	newCmd.Flags().StringVarP(&newName, "name", "n", "", "project name")
	newCmd.Flags().StringVarP(&newDescription, "description", "D", "", "project description")
	newCmd.Flags().StringVarP(&newStack, "stack", "s", "", "tech stack (go, rust, python, node, fullstack, custom)")
	newCmd.Flags().BoolVar(&scaffoldAgentic, "scaffold", false, "add agentic layer (skills, commands)")
	newCmd.Flags().StringVar(&mcpPreset, "mcp-preset", "", "MCP preset (web, fullstack, data, devops, rust, python, node, docs)")
	newCmd.Flags().BoolVar(&withQA, "with-qa", false, "generate E2E QA features")
}

func runNew(cmd *cobra.Command, args []string) error {
	return runNewWithIO(cmd, args, os.Stdin, os.Stdout)
}

// runNewWithIO allows injection of io.Reader and io.Writer for testing
func runNewWithIO(cmd *cobra.Command, args []string, stdin io.Reader, stdout io.Writer) error {
	config := NewProjectConfig{
		Name:        newName,
		Description: newDescription,
		Stack:       newStack,
		Model:       viper.GetString("model"),
		Scaffold:    scaffoldAgentic,
		MCPPreset:   mcpPreset,
		WithQA:      withQA,
	}

	// Get path from args if provided
	if len(args) > 0 {
		config.Path = expandPath(args[0])
	}

	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))
	fmt.Fprintln(stdout, Green("  Context Engine - New Project"))
	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))

	// If not all required fields are provided, run interactive mode
	if config.Name == "" || config.Path == "" || config.Stack == "" {
		var err error
		config, err = runInteractiveNew(config, stdin, stdout)
		if err != nil {
			return fmt.Errorf("interactive setup failed: %w", err)
		}
	}

	// Create the project
	return createProject(config, stdout)
}

// runInteractiveNew prompts for missing project configuration
func runInteractiveNew(config NewProjectConfig, stdin io.Reader, stdout io.Writer) (NewProjectConfig, error) {
	var err error

	// Prompt for name if not provided
	if config.Name == "" {
		config.Name, err = promptWithIO("Project name", stdin, stdout)
		if err != nil {
			return config, err
		}
	}

	// Prompt for path if not provided
	if config.Path == "" {
		defaultPath := "./" + sanitizeName(config.Name)
		pathPrompt := fmt.Sprintf("Project path [%s]", defaultPath)
		config.Path, err = promptWithIO(pathPrompt, stdin, stdout)
		if err != nil {
			return config, err
		}
		if config.Path == "" {
			config.Path = defaultPath
		}
		config.Path = expandPath(config.Path)
	}

	// Prompt for stack if not provided
	if config.Stack == "" {
		idx, err := selectWithIO("Tech stack", availableStacks, stdin, stdout)
		if err != nil {
			return config, err
		}
		config.Stack = availableStacks[idx]
	}

	// Prompt for description if not provided
	if config.Description == "" {
		config.Description, err = promptWithIO("Project description (optional)", stdin, stdout)
		if err != nil {
			return config, err
		}
	}

	// Ask about scaffold
	if !config.Scaffold {
		config.Scaffold, err = confirmWithIO("Add agentic scaffold (commands, skills)?", stdin, stdout)
		if err != nil {
			return config, err
		}
	}

	// Ask about MCP preset
	if config.MCPPreset == "" {
		useMCP, err := confirmWithIO("Setup MCP servers?", stdin, stdout)
		if err != nil {
			return config, err
		}
		if useMCP {
			presets := mcp.ListPresets()
			idx, err := selectWithIO("MCP preset", presets, stdin, stdout)
			if err != nil {
				return config, err
			}
			config.MCPPreset = presets[idx]
		}
	}

	return config, nil
}

// createProject creates the project with the given configuration
func createProject(config NewProjectConfig, stdout io.Writer) error {
	fmt.Fprintln(stdout)
	fmt.Fprintf(stdout, "%s Creating project: %s\n", Cyan("→"), config.Name)
	fmt.Fprintf(stdout, "  Path: %s\n", config.Path)
	fmt.Fprintf(stdout, "  Stack: %s\n", config.Stack)
	fmt.Fprintf(stdout, "  Model: %s\n", config.Model)
	if config.Description != "" {
		fmt.Fprintf(stdout, "  Description: %s\n", config.Description)
	}
	fmt.Fprintln(stdout)

	// Step 1: Create directory
	fmt.Fprintf(stdout, "%s Creating directory...\n", Blue("⟳"))
	if err := os.MkdirAll(config.Path, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	fmt.Fprintf(stdout, "%s Directory created\n", Green("✓"))

	// Step 2: Initialize git
	fmt.Fprintf(stdout, "%s Initializing git...\n", Blue("⟳"))
	g := git.New(config.Path)
	if !g.IsRepo() {
		if err := g.Init(); err != nil {
			return fmt.Errorf("failed to initialize git: %w", err)
		}
	}
	fmt.Fprintf(stdout, "%s Git initialized\n", Green("✓"))

	// Step 3: Setup harness
	fmt.Fprintf(stdout, "%s Setting up harness...\n", Blue("⟳"))
	harnessOpts := harness.SetupOptions{
		ProjectPath: config.Path,
		Force:       false,
		Verbose:     debug,
	}
	if err := harness.Setup(harnessOpts); err != nil {
		return fmt.Errorf("failed to setup harness: %w", err)
	}
	fmt.Fprintf(stdout, "%s Harness setup complete\n", Green("✓"))

	// Step 4: Optionally add scaffold
	if config.Scaffold {
		fmt.Fprintf(stdout, "%s Adding agentic scaffold...\n", Blue("⟳"))
		scaffoldOpts := scaffold.ScaffoldOptions{
			ProjectPath: config.Path,
			Force:       false,
			Verbose:     debug,
		}
		if err := scaffold.Create(scaffoldOpts); err != nil {
			return fmt.Errorf("failed to create scaffold: %w", err)
		}
		fmt.Fprintf(stdout, "%s Scaffold created\n", Green("✓"))
	}

	// Step 5: Setup MCP if preset specified
	if config.MCPPreset != "" {
		fmt.Fprintf(stdout, "%s Setting up MCP servers (%s)...\n", Blue("⟳"), config.MCPPreset)
		mcpOpts := mcp.SetupOptions{
			Scope:       "local",
			ProjectPath: config.Path,
		}
		results, err := mcp.SetupPreset(context.Background(), config.MCPPreset, mcpOpts)
		if err != nil {
			fmt.Fprintf(stdout, "%s MCP setup warning: %v\n", Yellow("⚠"), err)
		} else {
			summary := mcp.SummarizeResults(results)
			fmt.Fprintf(stdout, "%s MCP servers: %d/%d configured\n", Green("✓"), summary.Succeeded, summary.Total)
		}
	}

	// Step 6: Create project metadata file
	if err := createProjectMetadata(config); err != nil {
		fmt.Fprintf(stdout, "%s Warning: could not create project metadata: %v\n", Yellow("⚠"), err)
	}

	// Initial commit
	fmt.Fprintf(stdout, "%s Creating initial commit...\n", Blue("⟳"))
	if err := g.Add("."); err != nil {
		fmt.Fprintf(stdout, "%s Warning: could not stage files: %v\n", Yellow("⚠"), err)
	} else {
		if err := g.Commit("Initial commit: Context Engine project setup"); err != nil {
			fmt.Fprintf(stdout, "%s Warning: could not create initial commit: %v\n", Yellow("⚠"), err)
		} else {
			fmt.Fprintf(stdout, "%s Initial commit created\n", Green("✓"))
		}
	}

	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))
	fmt.Fprintf(stdout, "%s Project created successfully!\n", Green("✓"))
	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))
	fmt.Fprintln(stdout)
	fmt.Fprintf(stdout, "Next steps:\n")
	fmt.Fprintf(stdout, "  cd %s\n", config.Path)
	fmt.Fprintf(stdout, "  ce loop --init\n")
	fmt.Fprintln(stdout)

	return nil
}

// createProjectMetadata creates a .ce/project.yaml file with project info
func createProjectMetadata(config NewProjectConfig) error {
	ceDir := filepath.Join(config.Path, ".ce")
	if err := os.MkdirAll(ceDir, 0755); err != nil {
		return err
	}

	content := fmt.Sprintf(`# Context Engine Project Configuration
name: %s
stack: %s
model: %s
`, config.Name, config.Stack, config.Model)

	if config.Description != "" {
		content += fmt.Sprintf("description: %s\n", config.Description)
	}

	return os.WriteFile(filepath.Join(ceDir, "project.yaml"), []byte(content), 0644)
}

// Helper functions

// expandPath expands ~ to home directory and makes path absolute
func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			path = filepath.Join(home, path[2:])
		}
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return absPath
}

// sanitizeName converts a project name to a valid directory name
func sanitizeName(name string) string {
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, "_", "-")
	return name
}

// promptWithIO prompts for input using provided reader/writer
func promptWithIO(question string, r io.Reader, w io.Writer) (string, error) {
	fmt.Fprintf(w, "%s %s: ", Cyan("?"), question)
	var answer string
	_, err := fmt.Fscanln(r, &answer)
	if err != nil && err.Error() != "unexpected newline" {
		// Allow empty input
		if err == io.EOF {
			return "", err
		}
	}
	return strings.TrimSpace(answer), nil
}

// confirmWithIO asks a yes/no question using provided reader/writer
func confirmWithIO(question string, r io.Reader, w io.Writer) (bool, error) {
	fmt.Fprintf(w, "%s %s [y/N]: ", Cyan("?"), question)
	var answer string
	_, err := fmt.Fscanln(r, &answer)
	if err != nil && err.Error() != "unexpected newline" {
		if err == io.EOF {
			return false, err
		}
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes", nil
}

// selectWithIO presents options and returns the selected index
func selectWithIO(question string, options []string, r io.Reader, w io.Writer) (int, error) {
	fmt.Fprintf(w, "%s %s\n", Cyan("?"), question)
	for i, opt := range options {
		fmt.Fprintf(w, "  %s %s\n", Yellow(fmt.Sprintf("[%d]", i+1)), opt)
	}
	fmt.Fprint(w, "Enter selection: ")

	var selection int
	_, err := fmt.Fscanln(r, &selection)
	if err != nil {
		return -1, fmt.Errorf("invalid selection: %w", err)
	}

	if selection < 1 || selection > len(options) {
		return -1, fmt.Errorf("selection out of range: %d", selection)
	}

	return selection - 1, nil
}
