package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScaffoldCreation(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Run scaffold creation
	opts := ScaffoldOptions{
		ProjectPath: tmpDir,
		Force:       false,
		Verbose:     false,
	}

	err = Create(opts)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	// Verify .claude directory was created
	claudePath := filepath.Join(tmpDir, ClaudeDir)
	if _, err := os.Stat(claudePath); os.IsNotExist(err) {
		t.Errorf("Create() did not create %s directory", ClaudeDir)
	}

	// Verify scaffold is detected as set up
	if !IsSetup(tmpDir) {
		t.Error("IsSetup() returned false after Create()")
	}

	// Verify validation passes
	if err := Validate(tmpDir); err != nil {
		t.Errorf("Validate() error = %v", err)
	}
}

func TestSkillsCreated(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-skills-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Run scaffold creation
	opts := ScaffoldOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}

	if err := Create(opts); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	// Check skills directory exists
	skillsPath := filepath.Join(tmpDir, ClaudeDir, SkillsDir)
	if _, err := os.Stat(skillsPath); os.IsNotExist(err) {
		t.Fatalf("Skills directory not created: %s", skillsPath)
	}

	// List skills and verify
	skills, err := ListSkills(tmpDir)
	if err != nil {
		t.Fatalf("ListSkills() error = %v", err)
	}

	if len(skills) == 0 {
		t.Error("No skills created")
	}

	// Check for expected skill files
	expectedSkills := []string{"debug.md", "refactor.md", "architect.md"}
	for _, expected := range expectedSkills {
		found := false
		for _, skill := range skills {
			if skill == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected skill %s not found", expected)
		}
	}

	// Verify skill content
	for _, skill := range expectedSkills {
		skillPath := filepath.Join(skillsPath, skill)
		content, err := os.ReadFile(skillPath)
		if err != nil {
			t.Errorf("Failed to read skill %s: %v", skill, err)
			continue
		}
		if len(content) == 0 {
			t.Errorf("Skill %s is empty", skill)
		}
		if !strings.Contains(string(content), "## Description") {
			t.Errorf("Skill %s missing Description section", skill)
		}
	}
}

func TestCommandsCreated(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-commands-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Run scaffold creation
	opts := ScaffoldOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}

	if err := Create(opts); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	// Check commands directory exists
	commandsPath := filepath.Join(tmpDir, ClaudeDir, CommandsDir)
	if _, err := os.Stat(commandsPath); os.IsNotExist(err) {
		t.Fatalf("Commands directory not created: %s", commandsPath)
	}

	// List commands and verify
	commands, err := ListCommands(tmpDir)
	if err != nil {
		t.Fatalf("ListCommands() error = %v", err)
	}

	if len(commands) == 0 {
		t.Error("No commands created")
	}

	// Check for expected command files
	expectedCommands := []string{"implement.md", "status.md", "test.md", "review.md"}
	for _, expected := range expectedCommands {
		found := false
		for _, cmd := range commands {
			if cmd == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected command %s not found", expected)
		}
	}

	// Verify command content
	for _, cmd := range expectedCommands {
		cmdPath := filepath.Join(commandsPath, cmd)
		content, err := os.ReadFile(cmdPath)
		if err != nil {
			t.Errorf("Failed to read command %s: %v", cmd, err)
			continue
		}
		if len(content) == 0 {
			t.Errorf("Command %s is empty", cmd)
		}
		if !strings.Contains(string(content), "## Usage") {
			t.Errorf("Command %s missing Usage section", cmd)
		}
	}
}

func TestDirectoryStructure(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-structure-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Run scaffold creation
	opts := ScaffoldOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}

	if err := Create(opts); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	// Check all required directories exist
	requiredDirs := []string{
		ClaudeDir,
		filepath.Join(ClaudeDir, CommandsDir),
		filepath.Join(ClaudeDir, SkillsDir),
		SpecsDir,
		AIDocsDir,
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

	// Check README files exist
	readmeFiles := []string{
		filepath.Join(SpecsDir, "README.md"),
		filepath.Join(AIDocsDir, "README.md"),
	}

	for _, readme := range readmeFiles {
		readmePath := filepath.Join(tmpDir, readme)
		if _, err := os.Stat(readmePath); os.IsNotExist(err) {
			t.Errorf("README not created: %s", readme)
		}
	}
}

func TestScaffoldIdempotent(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-idempotent-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	opts := ScaffoldOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}

	// Run scaffold creation twice
	if err := Create(opts); err != nil {
		t.Fatalf("First Create() error = %v", err)
	}
	if err := Create(opts); err != nil {
		t.Fatalf("Second Create() error = %v", err)
	}

	// Validation should still pass
	if err := Validate(tmpDir); err != nil {
		t.Errorf("Validate() after double create error = %v", err)
	}
}

func TestScaffoldDoesNotOverwrite(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-nooverwrite-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create the scaffold first
	opts := ScaffoldOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}

	if err := Create(opts); err != nil {
		t.Fatalf("First Create() error = %v", err)
	}

	// Modify a command file
	customContent := "# Custom Command\n\nThis should not be overwritten.\n"
	cmdPath := filepath.Join(tmpDir, ClaudeDir, CommandsDir, "implement.md")
	if err := os.WriteFile(cmdPath, []byte(customContent), 0644); err != nil {
		t.Fatalf("Failed to write custom content: %v", err)
	}

	// Run scaffold again without force
	if err := Create(opts); err != nil {
		t.Fatalf("Second Create() error = %v", err)
	}

	// Check that command was not overwritten
	content, err := os.ReadFile(cmdPath)
	if err != nil {
		t.Fatalf("Failed to read command: %v", err)
	}

	if string(content) != customContent {
		t.Errorf("Command was overwritten without Force=true")
	}
}

func TestScaffoldForceOverwrite(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-force-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create the scaffold first
	opts := ScaffoldOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}

	if err := Create(opts); err != nil {
		t.Fatalf("First Create() error = %v", err)
	}

	// Modify a skill file
	customContent := "# Custom Skill\n\nThis should be overwritten.\n"
	skillPath := filepath.Join(tmpDir, ClaudeDir, SkillsDir, "debug.md")
	if err := os.WriteFile(skillPath, []byte(customContent), 0644); err != nil {
		t.Fatalf("Failed to write custom content: %v", err)
	}

	// Run scaffold with force
	opts.Force = true
	if err := Create(opts); err != nil {
		t.Fatalf("Second Create() error = %v", err)
	}

	// Check that skill was overwritten
	content, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatalf("Failed to read skill: %v", err)
	}

	if string(content) == customContent {
		t.Errorf("Skill was not overwritten with Force=true")
	}

	// Should contain template content
	if !strings.Contains(string(content), "Debug Skill") {
		t.Errorf("Skill does not contain expected template content")
	}
}

func TestValidateFailsOnMissingDir(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-validate-test-*")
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

func TestGetClaudePath(t *testing.T) {
	path := GetClaudePath("/my/project")
	expected := filepath.Join("/my/project", ClaudeDir)
	if path != expected {
		t.Errorf("GetClaudePath() = %s, want %s", path, expected)
	}
}

func TestDefaultClaudeDirs(t *testing.T) {
	dirs := DefaultClaudeDirs()
	if len(dirs) < 2 {
		t.Errorf("DefaultClaudeDirs() returned %d dirs, want at least 2", len(dirs))
	}

	// Check for expected directories
	expected := map[string]bool{
		CommandsDir: false,
		SkillsDir:   false,
	}

	for _, dir := range dirs {
		if _, ok := expected[dir]; ok {
			expected[dir] = true
		}
	}

	for dir, found := range expected {
		if !found {
			t.Errorf("DefaultClaudeDirs() missing expected directory: %s", dir)
		}
	}
}

func TestDefaultProjectDirs(t *testing.T) {
	dirs := DefaultProjectDirs()
	if len(dirs) < 2 {
		t.Errorf("DefaultProjectDirs() returned %d dirs, want at least 2", len(dirs))
	}

	// Check for expected directories
	expected := map[string]bool{
		SpecsDir:  false,
		AIDocsDir: false,
	}

	for _, dir := range dirs {
		if _, ok := expected[dir]; ok {
			expected[dir] = true
		}
	}

	for dir, found := range expected {
		if !found {
			t.Errorf("DefaultProjectDirs() missing expected directory: %s", dir)
		}
	}
}

func TestListCommandsEmpty(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-list-empty-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// List commands on empty directory should return nil, nil
	commands, err := ListCommands(tmpDir)
	if err != nil {
		t.Errorf("ListCommands() on empty dir error = %v", err)
	}
	if commands != nil && len(commands) != 0 {
		t.Errorf("ListCommands() on empty dir = %v, want nil or empty", commands)
	}
}

func TestListSkillsEmpty(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-list-empty-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// List skills on empty directory should return nil, nil
	skills, err := ListSkills(tmpDir)
	if err != nil {
		t.Errorf("ListSkills() on empty dir error = %v", err)
	}
	if skills != nil && len(skills) != 0 {
		t.Errorf("ListSkills() on empty dir = %v, want nil or empty", skills)
	}
}
