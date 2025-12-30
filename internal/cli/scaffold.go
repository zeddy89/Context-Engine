package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/zeddy89/context-engine/internal/scaffold"
)

var (
	scaffoldForce bool
)

var scaffoldCmd = &cobra.Command{
	Use:   "scaffold [path]",
	Short: "Add agentic layer to existing project",
	Long: `Add agentic layer structure to an existing project.

Creates:
  - .claude/commands/  (slash commands)
  - .claude/skills/    (skill templates)
  - specs/             (planning artifacts)
  - ai-docs/           (documentation cache)

If files already exist, prompts before overwriting unless --force is specified.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runScaffold,
}

func init() {
	scaffoldCmd.Flags().BoolVarP(&scaffoldForce, "force", "f", false, "overwrite existing files without prompting")
}

func runScaffold(cmd *cobra.Command, args []string) error {
	return runScaffoldWithIO(cmd, args, os.Stdin, cmd.OutOrStdout())
}

// runScaffoldWithIO allows injection of io.Reader and io.Writer for testing
func runScaffoldWithIO(cmd *cobra.Command, args []string, stdin io.Reader, stdout io.Writer) error {
	projectPath := "."
	if len(args) > 0 {
		projectPath = expandPath(args[0])
	}

	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))
	fmt.Fprintln(stdout, Green("  Context Engine - Scaffold Agentic Layer"))
	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))

	fmt.Fprintf(stdout, "\n%s Project: %s\n", Cyan("→"), projectPath)

	// Check if directory exists
	info, err := os.Stat(projectPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("project path does not exist: %s", projectPath)
		}
		return fmt.Errorf("cannot access project path: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("project path is not a directory: %s", projectPath)
	}

	// Check if scaffold already exists
	existingFiles := checkExistingScaffold(projectPath)
	force := scaffoldForce

	if len(existingFiles) > 0 && !force {
		fmt.Fprintf(stdout, "\n%s Existing files detected:\n", Yellow("⚠"))
		for _, f := range existingFiles {
			fmt.Fprintf(stdout, "  - %s\n", f)
		}
		fmt.Fprintln(stdout)

		overwrite, err := confirmWithIO("Overwrite existing files?", stdin, stdout)
		if err != nil {
			return fmt.Errorf("failed to read user input: %w", err)
		}

		if !overwrite {
			fmt.Fprintf(stdout, "\n%s Scaffold cancelled (existing files preserved)\n", Cyan("→"))
			return nil
		}
		force = true
	}

	// Create the scaffold
	fmt.Fprintf(stdout, "\n%s Creating scaffold...\n", Blue("⟳"))

	opts := scaffold.ScaffoldOptions{
		ProjectPath: projectPath,
		Force:       force,
		Verbose:     debug,
	}

	if err := scaffold.Create(opts); err != nil {
		return fmt.Errorf("failed to create scaffold: %w", err)
	}

	// Display what was created
	fmt.Fprintf(stdout, "%s Created .claude/commands/\n", Green("✓"))
	fmt.Fprintf(stdout, "%s Created .claude/skills/\n", Green("✓"))
	fmt.Fprintf(stdout, "%s Created specs/\n", Green("✓"))
	fmt.Fprintf(stdout, "%s Created ai-docs/\n", Green("✓"))

	// List what was installed
	commands, _ := scaffold.ListCommands(projectPath)
	skills, _ := scaffold.ListSkills(projectPath)

	if len(commands) > 0 {
		fmt.Fprintf(stdout, "\n%s Installed commands:\n", Cyan("→"))
		for _, cmd := range commands {
			fmt.Fprintf(stdout, "  - /%s\n", cmd[:len(cmd)-3]) // Remove .md extension
		}
	}

	if len(skills) > 0 {
		fmt.Fprintf(stdout, "\n%s Installed skills:\n", Cyan("→"))
		for _, skill := range skills {
			fmt.Fprintf(stdout, "  - %s\n", skill[:len(skill)-3]) // Remove .md extension
		}
	}

	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))
	fmt.Fprintf(stdout, "%s Scaffold created successfully!\n", Green("✓"))
	fmt.Fprintln(stdout, Green("═══════════════════════════════════════════════════════════"))

	return nil
}

// checkExistingScaffold returns a list of existing scaffold files/directories
func checkExistingScaffold(projectPath string) []string {
	var existing []string

	// Check .claude directory
	if scaffold.IsSetup(projectPath) {
		existing = append(existing, ".claude/")
	}

	// Check project-level directories
	for _, dir := range scaffold.DefaultProjectDirs() {
		dirPath := projectPath + "/" + dir
		if _, err := os.Stat(dirPath); err == nil {
			existing = append(existing, dir+"/")
		}
	}

	return existing
}
