// Package harness provides functionality for setting up the .agent/ directory
// structure and populating it from embedded templates.
package harness

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/zeddy89/context-engine/internal/templates"
)

// AgentDir is the name of the agent directory
const AgentDir = ".agent"

// Subdirectories within .agent/
const (
	MemoryDir    = "memory"
	HooksDir     = "hooks"
	ContextDir   = "context"
	SubagentsDir = "subagents"
	SkillsDir    = "skills"
)

// DefaultDirs returns the list of directories to create in .agent/
func DefaultDirs() []string {
	return []string{
		MemoryDir,
		HooksDir,
		ContextDir,
		SubagentsDir,
		SkillsDir,
	}
}

// SetupOptions configures the harness setup
type SetupOptions struct {
	// ProjectPath is the root directory of the project
	ProjectPath string
	// Force overwrites existing files
	Force bool
	// Verbose enables verbose output
	Verbose bool
}

// Setup creates the .agent/ directory structure and populates it from embedded templates.
// It creates the following structure:
//
//	.agent/
//	├── memory/
//	├── hooks/
//	│   ├── compile-context.sh
//	│   ├── log-event.sh
//	│   ├── memory-manager.sh
//	│   └── artifact-manager.sh
//	├── context/
//	├── subagents/
//	│   ├── explorer.json
//	│   └── implementer.json
//	└── skills/
//	    ├── feature-builder.md
//	    └── code-reviewer.md
func Setup(opts SetupOptions) error {
	if opts.ProjectPath == "" {
		opts.ProjectPath = "."
	}

	agentPath := filepath.Join(opts.ProjectPath, AgentDir)

	// Create the .agent directory
	if err := os.MkdirAll(agentPath, 0755); err != nil {
		return fmt.Errorf("failed to create %s: %w", AgentDir, err)
	}

	// Create subdirectories
	for _, dir := range DefaultDirs() {
		dirPath := filepath.Join(agentPath, dir)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return fmt.Errorf("failed to create %s/%s: %w", AgentDir, dir, err)
		}
	}

	// Copy hooks
	if err := copyTemplateCategory(agentPath, templates.CategoryHooks, opts); err != nil {
		return fmt.Errorf("failed to copy hooks: %w", err)
	}

	// Copy subagents
	if err := copyTemplateCategory(agentPath, templates.CategorySubagents, opts); err != nil {
		return fmt.Errorf("failed to copy subagents: %w", err)
	}

	// Copy skills
	if err := copyTemplateCategory(agentPath, templates.CategorySkills, opts); err != nil {
		return fmt.Errorf("failed to copy skills: %w", err)
	}

	// Copy CLAUDE.md to project root if it doesn't exist (or force is set)
	claudeMDPath := filepath.Join(opts.ProjectPath, "CLAUDE.md")
	if opts.Force || !fileExists(claudeMDPath) {
		data, err := templates.ReadFile("CLAUDE.md")
		if err != nil {
			return fmt.Errorf("failed to read CLAUDE.md template: %w", err)
		}
		if err := os.WriteFile(claudeMDPath, data, 0644); err != nil {
			return fmt.Errorf("failed to write CLAUDE.md: %w", err)
		}
	}

	// Create empty memory files
	if err := createMemoryFiles(filepath.Join(agentPath, MemoryDir)); err != nil {
		return fmt.Errorf("failed to create memory files: %w", err)
	}

	// Create working-context directory
	workingContextPath := filepath.Join(agentPath, "working-context")
	if err := os.MkdirAll(workingContextPath, 0755); err != nil {
		return fmt.Errorf("failed to create working-context: %w", err)
	}

	// Create commands.sh in .agent/
	if err := createCommandsScript(agentPath); err != nil {
		return fmt.Errorf("failed to create commands.sh: %w", err)
	}

	return nil
}

// copyTemplateCategory copies all files from a template category to the agent directory
func copyTemplateCategory(agentPath, category string, opts SetupOptions) error {
	files, err := templates.ListCategory(category)
	if err != nil {
		return err
	}

	for _, file := range files {
		data, err := templates.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read template %s: %w", file, err)
		}

		destPath := filepath.Join(agentPath, file)

		// Skip if file exists and force is not set
		if !opts.Force && fileExists(destPath) {
			continue
		}

		// Ensure parent directory exists
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return fmt.Errorf("failed to create directory for %s: %w", file, err)
		}

		// Determine file permissions
		perm := fs.FileMode(0644)
		if filepath.Ext(file) == ".sh" {
			perm = 0755 // Make shell scripts executable
		}

		if err := os.WriteFile(destPath, data, perm); err != nil {
			return fmt.Errorf("failed to write %s: %w", file, err)
		}
	}

	return nil
}

// createMemoryFiles creates the default memory files
func createMemoryFiles(memoryPath string) error {
	memoryFiles := map[string]string{
		"project_constraints.md": "# Project Constraints\n\nAdd project-specific constraints here.\n",
		"decisions.md":           "# Decisions Log\n\nDocument important decisions here.\n",
		"learnings.md":           "# Learnings\n\nCapture learnings and insights here.\n",
		"recall_failures.md":     "# Recall Failures\n\nLog failures to avoid repeating them.\n",
	}

	for filename, content := range memoryFiles {
		filePath := filepath.Join(memoryPath, filename)
		if fileExists(filePath) {
			continue // Don't overwrite existing memory files
		}
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write %s: %w", filename, err)
		}
	}

	return nil
}

// createCommandsScript creates the commands.sh helper script
func createCommandsScript(agentPath string) error {
	commandsPath := filepath.Join(agentPath, "commands.sh")
	if fileExists(commandsPath) {
		return nil // Don't overwrite existing commands.sh
	}

	script := `#!/bin/bash
# Agent commands helper script

set -e

AGENT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MEMORY_DIR="$AGENT_DIR/memory"

case "$1" in
    success)
        FEATURE_ID="$2"
        MESSAGE="$3"
        echo "[$(date -Iseconds)] SUCCESS: $FEATURE_ID - $MESSAGE" >> "$MEMORY_DIR/learnings.md"
        ;;
    failure)
        FEATURE_ID="$2"
        MESSAGE="$3"
        echo "[$(date -Iseconds)] FAILURE: $FEATURE_ID - $MESSAGE" >> "$MEMORY_DIR/recall_failures.md"
        ;;
    recall)
        case "$2" in
            failures)
                cat "$MEMORY_DIR/recall_failures.md" 2>/dev/null || echo "No failures recorded"
                ;;
            learnings)
                cat "$MEMORY_DIR/learnings.md" 2>/dev/null || echo "No learnings recorded"
                ;;
            *)
                echo "Usage: $0 recall [failures|learnings]"
                exit 1
                ;;
        esac
        ;;
    *)
        echo "Usage: $0 {success|failure|recall} [args...]"
        exit 1
        ;;
esac
`
	return os.WriteFile(commandsPath, []byte(script), 0755)
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// IsSetup checks if the harness is already set up in the given directory
func IsSetup(projectPath string) bool {
	agentPath := filepath.Join(projectPath, AgentDir)
	return fileExists(agentPath)
}

// GetAgentPath returns the full path to the .agent directory
func GetAgentPath(projectPath string) string {
	return filepath.Join(projectPath, AgentDir)
}

// Validate checks if the harness structure is complete
func Validate(projectPath string) error {
	agentPath := filepath.Join(projectPath, AgentDir)

	if !fileExists(agentPath) {
		return fmt.Errorf("%s directory not found", AgentDir)
	}

	// Check for required directories
	for _, dir := range DefaultDirs() {
		dirPath := filepath.Join(agentPath, dir)
		if !fileExists(dirPath) {
			return fmt.Errorf("required directory missing: %s/%s", AgentDir, dir)
		}
	}

	// Check for required hook files
	requiredHooks := []string{"compile-context.sh", "log-event.sh", "memory-manager.sh", "artifact-manager.sh"}
	for _, hook := range requiredHooks {
		hookPath := filepath.Join(agentPath, HooksDir, hook)
		if !fileExists(hookPath) {
			return fmt.Errorf("required hook missing: %s/%s/%s", AgentDir, HooksDir, hook)
		}
	}

	return nil
}
