// Package memory provides functionality for reading and writing to the
// .agent/memory/ files: project_constraints.md, decisions.md, learnings.md, recall_failures.md
package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// File represents a known memory file type
type File string

const (
	// ProjectConstraints is the project_constraints.md file
	ProjectConstraints File = "project_constraints.md"
	// Decisions is the decisions.md file
	Decisions File = "decisions.md"
	// Learnings is the learnings.md file
	Learnings File = "learnings.md"
	// RecallFailures is the recall_failures.md file
	RecallFailures File = "recall_failures.md"
)

// ValidFiles returns all valid memory file types
func ValidFiles() []File {
	return []File{
		ProjectConstraints,
		Decisions,
		Learnings,
		RecallFailures,
	}
}

// IsValidFile checks if a file name is a valid memory file
func IsValidFile(filename string) bool {
	for _, f := range ValidFiles() {
		if string(f) == filename {
			return true
		}
	}
	return false
}

// Manager handles memory file operations
type Manager struct {
	// memoryDir is the path to the .agent/memory/ directory
	memoryDir string
}

// NewManager creates a new memory manager for the given project path
func NewManager(projectPath string) *Manager {
	return &Manager{
		memoryDir: filepath.Join(projectPath, ".agent", "memory"),
	}
}

// MemoryDir returns the memory directory path
func (m *Manager) MemoryDir() string {
	return m.memoryDir
}

// FilePath returns the full path to a memory file
func (m *Manager) FilePath(file File) string {
	return filepath.Join(m.memoryDir, string(file))
}

// Read reads the contents of a memory file
func (m *Manager) Read(file File) (string, error) {
	path := m.FilePath(file)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("memory file not found: %s", file)
		}
		return "", fmt.Errorf("failed to read %s: %w", file, err)
	}
	return string(data), nil
}

// Write writes content to a memory file, overwriting any existing content
func (m *Manager) Write(file File, content string) error {
	path := m.FilePath(file)

	// Ensure the memory directory exists
	if err := os.MkdirAll(m.memoryDir, 0755); err != nil {
		return fmt.Errorf("failed to create memory directory: %w", err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", file, err)
	}
	return nil
}

// Append appends content to a memory file with a newline separator
func (m *Manager) Append(file File, content string) error {
	path := m.FilePath(file)

	// Ensure the memory directory exists
	if err := os.MkdirAll(m.memoryDir, 0755); err != nil {
		return fmt.Errorf("failed to create memory directory: %w", err)
	}

	// Open file for appending, create if it doesn't exist
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open %s for append: %w", file, err)
	}
	defer f.Close()

	// Ensure content ends with newline
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}

	if _, err := f.WriteString(content); err != nil {
		return fmt.Errorf("failed to append to %s: %w", file, err)
	}
	return nil
}

// AppendWithTimestamp appends content with a timestamp prefix
func (m *Manager) AppendWithTimestamp(file File, content string) error {
	timestamp := time.Now().Format(time.RFC3339)
	entry := fmt.Sprintf("[%s] %s", timestamp, content)
	return m.Append(file, entry)
}

// Exists checks if a memory file exists
func (m *Manager) Exists(file File) bool {
	path := m.FilePath(file)
	_, err := os.Stat(path)
	return err == nil
}

// Clear clears the contents of a memory file (writes empty string)
func (m *Manager) Clear(file File) error {
	return m.Write(file, "")
}

// ReadAll reads all memory files and returns a map of file -> content
func (m *Manager) ReadAll() (map[File]string, error) {
	result := make(map[File]string)
	for _, file := range ValidFiles() {
		content, err := m.Read(file)
		if err != nil {
			// Skip files that don't exist
			if strings.Contains(err.Error(), "not found") {
				continue
			}
			return nil, err
		}
		result[file] = content
	}
	return result, nil
}

// LogSuccess logs a success entry to the learnings file
func (m *Manager) LogSuccess(featureID, message string) error {
	entry := fmt.Sprintf("SUCCESS: %s - %s", featureID, message)
	return m.AppendWithTimestamp(Learnings, entry)
}

// LogFailure logs a failure entry to the recall_failures file
func (m *Manager) LogFailure(featureID, message string) error {
	entry := fmt.Sprintf("FAILURE: %s - %s", featureID, message)
	return m.AppendWithTimestamp(RecallFailures, entry)
}

// LogDecision logs a decision to the decisions file
func (m *Manager) LogDecision(decision string) error {
	return m.AppendWithTimestamp(Decisions, decision)
}

// AddConstraint adds a constraint to the project constraints file
func (m *Manager) AddConstraint(constraint string) error {
	return m.Append(ProjectConstraints, fmt.Sprintf("- %s", constraint))
}
