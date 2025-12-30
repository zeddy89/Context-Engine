// Package scaffold provides functionality for creating the agentic scaffold
// structure including .claude/commands/, .claude/skills/, specs/, and ai-docs/.
package scaffold

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/zeddy89/context-engine/internal/templates"
)

// ClaudeDir is the name of the Claude directory
const ClaudeDir = ".claude"

// Subdirectories within .claude/
const (
	CommandsDir = "commands"
	SkillsDir   = "skills"
)

// Project-level directories
const (
	SpecsDir  = "specs"
	AIDocsDir = "ai-docs"
)

// ScaffoldOptions configures the scaffold creation
type ScaffoldOptions struct {
	// ProjectPath is the root directory of the project
	ProjectPath string
	// Force overwrites existing files
	Force bool
	// Verbose enables verbose output
	Verbose bool
}

// DefaultClaudeDirs returns the list of directories to create in .claude/
func DefaultClaudeDirs() []string {
	return []string{
		CommandsDir,
		SkillsDir,
	}
}

// DefaultProjectDirs returns the list of project-level directories to create
func DefaultProjectDirs() []string {
	return []string{
		SpecsDir,
		AIDocsDir,
	}
}

// Create creates the agentic scaffold structure and populates it from embedded templates.
// It creates the following structure:
//
//	.claude/
//	├── commands/
//	│   ├── implement.md
//	│   ├── status.md
//	│   ├── test.md
//	│   └── review.md
//	└── skills/
//	    ├── debug.md
//	    ├── refactor.md
//	    └── architect.md
//	specs/
//	│   └── README.md
//	ai-docs/
//	    └── README.md
func Create(opts ScaffoldOptions) error {
	if opts.ProjectPath == "" {
		opts.ProjectPath = "."
	}

	// Create .claude directory and subdirectories
	claudePath := filepath.Join(opts.ProjectPath, ClaudeDir)
	if err := os.MkdirAll(claudePath, 0755); err != nil {
		return fmt.Errorf("failed to create %s: %w", ClaudeDir, err)
	}

	for _, dir := range DefaultClaudeDirs() {
		dirPath := filepath.Join(claudePath, dir)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return fmt.Errorf("failed to create %s/%s: %w", ClaudeDir, dir, err)
		}
	}

	// Create project-level directories
	for _, dir := range DefaultProjectDirs() {
		dirPath := filepath.Join(opts.ProjectPath, dir)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return fmt.Errorf("failed to create %s: %w", dir, err)
		}
	}

	// Copy claude commands
	if err := copyClaudeCommands(claudePath, opts); err != nil {
		return fmt.Errorf("failed to copy commands: %w", err)
	}

	// Copy claude skills
	if err := copyClaudeSkills(claudePath, opts); err != nil {
		return fmt.Errorf("failed to copy skills: %w", err)
	}

	// Create README files for specs and ai-docs
	if err := createSpecsReadme(filepath.Join(opts.ProjectPath, SpecsDir), opts); err != nil {
		return fmt.Errorf("failed to create specs README: %w", err)
	}

	if err := createAIDocsReadme(filepath.Join(opts.ProjectPath, AIDocsDir), opts); err != nil {
		return fmt.Errorf("failed to create ai-docs README: %w", err)
	}

	return nil
}

// copyClaudeCommands copies command templates to .claude/commands/
func copyClaudeCommands(claudePath string, opts ScaffoldOptions) error {
	files, err := templates.ListCategory(templates.CategoryClaudeCommands)
	if err != nil {
		return err
	}

	destDir := filepath.Join(claudePath, CommandsDir)

	for _, file := range files {
		data, err := templates.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read template %s: %w", file, err)
		}

		// Extract just the filename from the template path
		filename := filepath.Base(file)
		destPath := filepath.Join(destDir, filename)

		// Skip if file exists and force is not set
		if !opts.Force && fileExists(destPath) {
			continue
		}

		if err := os.WriteFile(destPath, data, 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", filename, err)
		}
	}

	return nil
}

// copyClaudeSkills copies skill templates to .claude/skills/
func copyClaudeSkills(claudePath string, opts ScaffoldOptions) error {
	files, err := templates.ListCategory(templates.CategoryClaudeSkills)
	if err != nil {
		return err
	}

	destDir := filepath.Join(claudePath, SkillsDir)

	for _, file := range files {
		data, err := templates.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read template %s: %w", file, err)
		}

		// Extract just the filename from the template path
		filename := filepath.Base(file)
		destPath := filepath.Join(destDir, filename)

		// Skip if file exists and force is not set
		if !opts.Force && fileExists(destPath) {
			continue
		}

		if err := os.WriteFile(destPath, data, 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", filename, err)
		}
	}

	return nil
}

// createSpecsReadme creates a README.md in the specs directory
func createSpecsReadme(specsPath string, opts ScaffoldOptions) error {
	readmePath := filepath.Join(specsPath, "README.md")
	if !opts.Force && fileExists(readmePath) {
		return nil
	}

	content := `# Specifications

This directory contains project specifications and requirements documents.

## Contents

Add your specification files here:

- Feature specifications
- API contracts
- Data models
- Integration requirements

## Format

Specifications should be written in Markdown for easy reading and AI processing.
`
	return os.WriteFile(readmePath, []byte(content), 0644)
}

// createAIDocsReadme creates a README.md in the ai-docs directory
func createAIDocsReadme(aiDocsPath string, opts ScaffoldOptions) error {
	readmePath := filepath.Join(aiDocsPath, "README.md")
	if !opts.Force && fileExists(readmePath) {
		return nil
	}

	content := `# AI Documentation

This directory contains documentation specifically formatted for AI consumption.

## Purpose

Store documents that help AI assistants understand:

- Project architecture
- Coding conventions
- Domain knowledge
- Common patterns

## Tips

- Use clear, structured Markdown
- Include examples where helpful
- Keep documents focused and concise
- Update as the project evolves
`
	return os.WriteFile(readmePath, []byte(content), 0644)
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// IsSetup checks if the scaffold is already set up in the given directory
func IsSetup(projectPath string) bool {
	claudePath := filepath.Join(projectPath, ClaudeDir)
	return fileExists(claudePath)
}

// GetClaudePath returns the full path to the .claude directory
func GetClaudePath(projectPath string) string {
	return filepath.Join(projectPath, ClaudeDir)
}

// Validate checks if the scaffold structure is complete
func Validate(projectPath string) error {
	claudePath := filepath.Join(projectPath, ClaudeDir)

	if !fileExists(claudePath) {
		return fmt.Errorf("%s directory not found", ClaudeDir)
	}

	// Check for required .claude subdirectories
	for _, dir := range DefaultClaudeDirs() {
		dirPath := filepath.Join(claudePath, dir)
		if !fileExists(dirPath) {
			return fmt.Errorf("required directory missing: %s/%s", ClaudeDir, dir)
		}
	}

	// Check for project-level directories
	for _, dir := range DefaultProjectDirs() {
		dirPath := filepath.Join(projectPath, dir)
		if !fileExists(dirPath) {
			return fmt.Errorf("required directory missing: %s", dir)
		}
	}

	// Check for at least one command file
	commandsPath := filepath.Join(claudePath, CommandsDir)
	commands, err := os.ReadDir(commandsPath)
	if err != nil {
		return fmt.Errorf("failed to read commands directory: %w", err)
	}
	if len(commands) == 0 {
		return fmt.Errorf("no command files found in %s/%s", ClaudeDir, CommandsDir)
	}

	// Check for at least one skill file
	skillsPath := filepath.Join(claudePath, SkillsDir)
	skills, err := os.ReadDir(skillsPath)
	if err != nil {
		return fmt.Errorf("failed to read skills directory: %w", err)
	}
	if len(skills) == 0 {
		return fmt.Errorf("no skill files found in %s/%s", ClaudeDir, SkillsDir)
	}

	return nil
}

// ListCommands returns all command files in the scaffold
func ListCommands(projectPath string) ([]string, error) {
	commandsPath := filepath.Join(projectPath, ClaudeDir, CommandsDir)
	entries, err := os.ReadDir(commandsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var commands []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".md" {
			commands = append(commands, entry.Name())
		}
	}
	return commands, nil
}

// ListSkills returns all skill files in the scaffold
func ListSkills(projectPath string) ([]string, error) {
	skillsPath := filepath.Join(projectPath, ClaudeDir, SkillsDir)
	entries, err := os.ReadDir(skillsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var skills []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".md" {
			skills = append(skills, entry.Name())
		}
	}
	return skills, nil
}

// Ensure fs.FileMode is used (for linter)
var _ fs.FileMode
