package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHarnessSetup(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "harness-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Run setup
	opts := SetupOptions{
		ProjectPath: tmpDir,
		Force:       false,
		Verbose:     false,
	}

	err = Setup(opts)
	if err != nil {
		t.Fatalf("Setup() error = %v", err)
	}

	// Verify .agent directory was created
	agentPath := filepath.Join(tmpDir, AgentDir)
	if _, err := os.Stat(agentPath); os.IsNotExist(err) {
		t.Errorf("Setup() did not create %s directory", AgentDir)
	}

	// Verify harness is detected as set up
	if !IsSetup(tmpDir) {
		t.Error("IsSetup() returned false after Setup()")
	}

	// Verify validation passes
	if err := Validate(tmpDir); err != nil {
		t.Errorf("Validate() error = %v", err)
	}
}

func TestDirectoryStructure(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "harness-structure-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Run setup
	opts := SetupOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}

	if err := Setup(opts); err != nil {
		t.Fatalf("Setup() error = %v", err)
	}

	// Check all required directories exist
	requiredDirs := []string{
		AgentDir,
		filepath.Join(AgentDir, MemoryDir),
		filepath.Join(AgentDir, HooksDir),
		filepath.Join(AgentDir, ContextDir),
		filepath.Join(AgentDir, SubagentsDir),
		filepath.Join(AgentDir, SkillsDir),
		filepath.Join(AgentDir, "working-context"),
	}

	for _, dir := range requiredDirs {
		dirPath := filepath.Join(tmpDir, dir)
		info, err := os.Stat(dirPath)
		if os.IsNotExist(err) {
			t.Errorf("Required directory not created: %s", dir)
			continue
		}
		if !info.IsDir() {
			t.Errorf("Expected directory but got file: %s", dir)
		}
	}
}

func TestFileContents(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "harness-contents-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Run setup
	opts := SetupOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}

	if err := Setup(opts); err != nil {
		t.Fatalf("Setup() error = %v", err)
	}

	// Test cases for file contents
	tests := []struct {
		name        string
		path        string
		contains    string
		isExec      bool // Should be executable
	}{
		{
			name:     "compile-context.sh exists and has shebang",
			path:     filepath.Join(AgentDir, HooksDir, "compile-context.sh"),
			contains: "#!/bin/bash",
			isExec:   true,
		},
		{
			name:     "log-event.sh exists and has shebang",
			path:     filepath.Join(AgentDir, HooksDir, "log-event.sh"),
			contains: "#!/bin/bash",
			isExec:   true,
		},
		{
			name:     "memory-manager.sh exists",
			path:     filepath.Join(AgentDir, HooksDir, "memory-manager.sh"),
			contains: "#!/bin/bash",
			isExec:   true,
		},
		{
			name:     "artifact-manager.sh exists",
			path:     filepath.Join(AgentDir, HooksDir, "artifact-manager.sh"),
			contains: "#!/bin/bash",
			isExec:   true,
		},
		{
			name:     "explorer.json exists",
			path:     filepath.Join(AgentDir, SubagentsDir, "explorer.json"),
			contains: "explorer",
			isExec:   false,
		},
		{
			name:     "implementer.json exists",
			path:     filepath.Join(AgentDir, SubagentsDir, "implementer.json"),
			contains: "implementer",
			isExec:   false,
		},
		{
			name:     "feature-builder.md exists",
			path:     filepath.Join(AgentDir, SkillsDir, "feature-builder.md"),
			contains: "Feature Builder",
			isExec:   false,
		},
		{
			name:     "code-reviewer.md exists",
			path:     filepath.Join(AgentDir, SkillsDir, "code-reviewer.md"),
			contains: "Code Reviewer",
			isExec:   false,
		},
		{
			name:     "commands.sh exists and is executable",
			path:     filepath.Join(AgentDir, "commands.sh"),
			contains: "#!/bin/bash",
			isExec:   true,
		},
		{
			name:     "CLAUDE.md created in project root",
			path:     "CLAUDE.md",
			contains: "Context Engineering",
			isExec:   false,
		},
		{
			name:     "project_constraints.md exists",
			path:     filepath.Join(AgentDir, MemoryDir, "project_constraints.md"),
			contains: "Project Constraints",
			isExec:   false,
		},
		{
			name:     "decisions.md exists",
			path:     filepath.Join(AgentDir, MemoryDir, "decisions.md"),
			contains: "Decisions Log",
			isExec:   false,
		},
		{
			name:     "learnings.md exists",
			path:     filepath.Join(AgentDir, MemoryDir, "learnings.md"),
			contains: "Learnings",
			isExec:   false,
		},
		{
			name:     "recall_failures.md exists",
			path:     filepath.Join(AgentDir, MemoryDir, "recall_failures.md"),
			contains: "Recall Failures",
			isExec:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fullPath := filepath.Join(tmpDir, tt.path)

			// Check file exists
			info, err := os.Stat(fullPath)
			if os.IsNotExist(err) {
				t.Errorf("File not found: %s", tt.path)
				return
			}
			if err != nil {
				t.Errorf("Error checking file %s: %v", tt.path, err)
				return
			}

			// Check content
			content, err := os.ReadFile(fullPath)
			if err != nil {
				t.Errorf("Failed to read %s: %v", tt.path, err)
				return
			}

			if !strings.Contains(string(content), tt.contains) {
				t.Errorf("File %s does not contain expected string %q", tt.path, tt.contains)
			}

			// Check executable status on Unix
			if tt.isExec {
				mode := info.Mode()
				if mode&0111 == 0 {
					t.Errorf("File %s should be executable but has mode %v", tt.path, mode)
				}
			}
		})
	}
}

func TestSetupIdempotent(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "harness-idempotent-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	opts := SetupOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}

	// Run setup twice
	if err := Setup(opts); err != nil {
		t.Fatalf("First Setup() error = %v", err)
	}
	if err := Setup(opts); err != nil {
		t.Fatalf("Second Setup() error = %v", err)
	}

	// Validation should still pass
	if err := Validate(tmpDir); err != nil {
		t.Errorf("Validate() after double setup error = %v", err)
	}
}

func TestSetupDoesNotOverwrite(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "harness-nooverwrite-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create existing CLAUDE.md with custom content
	existingContent := "# Custom CLAUDE.md\n\nThis should not be overwritten.\n"
	claudeMDPath := filepath.Join(tmpDir, "CLAUDE.md")
	if err := os.WriteFile(claudeMDPath, []byte(existingContent), 0644); err != nil {
		t.Fatalf("Failed to write existing CLAUDE.md: %v", err)
	}

	// Run setup without force
	opts := SetupOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}

	if err := Setup(opts); err != nil {
		t.Fatalf("Setup() error = %v", err)
	}

	// Check that CLAUDE.md was not overwritten
	content, err := os.ReadFile(claudeMDPath)
	if err != nil {
		t.Fatalf("Failed to read CLAUDE.md: %v", err)
	}

	if string(content) != existingContent {
		t.Errorf("CLAUDE.md was overwritten without Force=true")
	}
}

func TestSetupForceOverwrite(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "harness-force-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create existing CLAUDE.md with custom content
	existingContent := "# Custom CLAUDE.md\n\nThis should be overwritten.\n"
	claudeMDPath := filepath.Join(tmpDir, "CLAUDE.md")
	if err := os.WriteFile(claudeMDPath, []byte(existingContent), 0644); err != nil {
		t.Fatalf("Failed to write existing CLAUDE.md: %v", err)
	}

	// Run setup with force
	opts := SetupOptions{
		ProjectPath: tmpDir,
		Force:       true,
	}

	if err := Setup(opts); err != nil {
		t.Fatalf("Setup() error = %v", err)
	}

	// Check that CLAUDE.md was overwritten
	content, err := os.ReadFile(claudeMDPath)
	if err != nil {
		t.Fatalf("Failed to read CLAUDE.md: %v", err)
	}

	if string(content) == existingContent {
		t.Errorf("CLAUDE.md was not overwritten with Force=true")
	}

	// Should contain template content
	if !strings.Contains(string(content), "Context Engineering") {
		t.Errorf("CLAUDE.md does not contain expected template content")
	}
}

func TestValidateFailsOnMissingDir(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "harness-validate-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Validate on empty directory should fail
	err = Validate(tmpDir)
	if err == nil {
		t.Error("Validate() should fail on empty directory")
	}
}

func TestGetAgentPath(t *testing.T) {
	path := GetAgentPath("/my/project")
	expected := filepath.Join("/my/project", AgentDir)
	if path != expected {
		t.Errorf("GetAgentPath() = %s, want %s", path, expected)
	}
}

func TestDefaultDirs(t *testing.T) {
	dirs := DefaultDirs()
	if len(dirs) < 4 {
		t.Errorf("DefaultDirs() returned %d dirs, want at least 4", len(dirs))
	}

	// Check for expected directories
	expected := map[string]bool{
		MemoryDir:    false,
		HooksDir:     false,
		ContextDir:   false,
		SubagentsDir: false,
	}

	for _, dir := range dirs {
		if _, ok := expected[dir]; ok {
			expected[dir] = true
		}
	}

	for dir, found := range expected {
		if !found {
			t.Errorf("DefaultDirs() missing expected directory: %s", dir)
		}
	}
}
