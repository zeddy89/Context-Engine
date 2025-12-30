package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadProjectDescription(t *testing.T) {
	tmpDir := t.TempDir()
	ceDir := filepath.Join(tmpDir, ".ce")
	if err := os.MkdirAll(ceDir, 0755); err != nil {
		t.Fatalf("failed to create .ce dir: %v", err)
	}

	// Write project.yaml with description
	projectYAML := `name: test-project
stack: go
description: A test project description
`
	if err := os.WriteFile(filepath.Join(ceDir, "project.yaml"), []byte(projectYAML), 0644); err != nil {
		t.Fatalf("failed to write project.yaml: %v", err)
	}

	desc := loadProjectDescription(tmpDir)
	expected := "A test project description"
	if desc != expected {
		t.Errorf("expected %q, got %q", expected, desc)
	}
}

func TestLoadProjectDescriptionMissing(t *testing.T) {
	tmpDir := t.TempDir()

	desc := loadProjectDescription(tmpDir)
	if desc != "" {
		t.Errorf("expected empty string for missing file, got %q", desc)
	}
}

func TestLoadProjectStack(t *testing.T) {
	tmpDir := t.TempDir()
	ceDir := filepath.Join(tmpDir, ".ce")
	if err := os.MkdirAll(ceDir, 0755); err != nil {
		t.Fatalf("failed to create .ce dir: %v", err)
	}

	// Write project.yaml with stack
	projectYAML := `name: test-project
stack: rust
description: A test project
`
	if err := os.WriteFile(filepath.Join(ceDir, "project.yaml"), []byte(projectYAML), 0644); err != nil {
		t.Fatalf("failed to write project.yaml: %v", err)
	}

	stack := loadProjectStack(tmpDir)
	expected := "rust"
	if stack != expected {
		t.Errorf("expected %q, got %q", expected, stack)
	}
}

func TestLoadProjectStackMissing(t *testing.T) {
	tmpDir := t.TempDir()

	stack := loadProjectStack(tmpDir)
	if stack != "" {
		t.Errorf("expected empty string for missing file, got %q", stack)
	}
}

func TestSplitLines(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{
			input:    "line1\nline2\nline3",
			expected: []string{"line1", "line2", "line3"},
		},
		{
			input:    "single line",
			expected: []string{"single line"},
		},
		{
			input:    "",
			expected: nil,
		},
		{
			input:    "line1\n",
			expected: []string{"line1"}, // trailing newline doesn't create empty line
		},
	}

	for _, tt := range tests {
		result := splitLines(tt.input)
		if len(result) != len(tt.expected) {
			t.Errorf("splitLines(%q): expected %d lines, got %d", tt.input, len(tt.expected), len(result))
			continue
		}
		for i, line := range result {
			if line != tt.expected[i] {
				t.Errorf("splitLines(%q)[%d]: expected %q, got %q", tt.input, i, tt.expected[i], line)
			}
		}
	}
}

func TestTrimSpace(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  hello  ", "hello"},
		{"\tworld\t", "world"},
		{"no spaces", "no spaces"},
		{"", ""},
		{"   ", ""},
		{" test\r", "test"},
	}

	for _, tt := range tests {
		result := trimSpace(tt.input)
		if result != tt.expected {
			t.Errorf("trimSpace(%q): expected %q, got %q", tt.input, tt.expected, result)
		}
	}
}

func TestInitCmdFlags(t *testing.T) {
	// Verify flags are registered
	if initCmd.Flags().Lookup("description") == nil {
		t.Error("expected --description flag")
	}
	if initCmd.Flags().Lookup("stack") == nil {
		t.Error("expected --stack flag")
	}
	if initCmd.Flags().Lookup("timeout") == nil {
		t.Error("expected --timeout flag")
	}
}

func TestInitCmdUsage(t *testing.T) {
	usage := initCmd.UsageString()
	if !strings.Contains(usage, "init [path]") {
		t.Error("expected usage to contain 'init [path]'")
	}
}

func TestInitCmdShortDescription(t *testing.T) {
	if initCmd.Short == "" {
		t.Error("expected non-empty short description")
	}
}

func TestInitCmdLongDescription(t *testing.T) {
	if initCmd.Long == "" {
		t.Error("expected non-empty long description")
	}
	if !strings.Contains(initCmd.Long, "feature_list.json") {
		t.Error("expected long description to mention feature_list.json")
	}
	if !strings.Contains(initCmd.Long, "app_spec.md") {
		t.Error("expected long description to mention app_spec.md")
	}
	if !strings.Contains(initCmd.Long, "init.sh") {
		t.Error("expected long description to mention init.sh")
	}
}

func TestRunInitWithIONoDescription(t *testing.T) {
	// Save and restore global flags
	oldDesc := initDescription
	oldStack := initStack
	defer func() {
		initDescription = oldDesc
		initStack = oldStack
	}()

	initDescription = ""
	initStack = "go"

	tmpDir := t.TempDir()

	// Simulate empty input (user presses enter without typing)
	stdin := bytes.NewReader([]byte("\n"))
	var stdout bytes.Buffer

	err := runInitWithIO(initCmd, []string{tmpDir}, stdin, &stdout)

	if err == nil {
		t.Error("expected error for missing description")
	}
	if !strings.Contains(err.Error(), "description") {
		t.Errorf("expected error about description, got: %v", err)
	}
}

func TestRunInitWithIOWithDescription(t *testing.T) {
	// This test verifies the command runs but will fail because claude isn't installed.
	// We just want to verify it gets past the validation stage.

	// Save and restore global flags
	oldDesc := initDescription
	oldStack := initStack
	defer func() {
		initDescription = oldDesc
		initStack = oldStack
	}()

	initDescription = "Test project description"
	initStack = "go"

	tmpDir := t.TempDir()

	stdin := bytes.NewReader([]byte{})
	var stdout bytes.Buffer

	// This will fail because claude isn't installed, but it should at least print the header
	_ = runInitWithIO(initCmd, []string{tmpDir}, stdin, &stdout)

	output := stdout.String()
	if !strings.Contains(output, "Context Engine") {
		t.Error("expected output to contain 'Context Engine'")
	}
	if !strings.Contains(output, "Project Initialization") {
		t.Error("expected output to contain 'Project Initialization'")
	}
}

func TestInitCmdArgsMax(t *testing.T) {
	// Verify command accepts at most 1 argument
	if initCmd.Args == nil {
		t.Error("expected Args to be set")
	}

	// The command should fail with too many args
	err := initCmd.Args(initCmd, []string{"arg1", "arg2"})
	if err == nil {
		t.Error("expected error for too many arguments")
	}
}
