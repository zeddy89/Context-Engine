package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/zeddy89/context-engine/internal/scaffold"
)

func TestScaffoldExisting(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-existing-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// First, scaffold the project to create existing files
	opts := scaffold.ScaffoldOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}
	if err := scaffold.Create(opts); err != nil {
		t.Fatalf("Initial scaffold failed: %v", err)
	}

	// Verify scaffold exists
	if !scaffold.IsSetup(tmpDir) {
		t.Fatal("Scaffold not detected after creation")
	}

	// Now run ce scaffold command with "y" input to confirm overwrite
	var stdout bytes.Buffer
	stdin := strings.NewReader("y\n")

	cmd := &cobra.Command{}
	scaffoldForce = false // Reset force flag

	err = runScaffoldWithIO(cmd, []string{tmpDir}, stdin, &stdout)
	if err != nil {
		t.Fatalf("runScaffoldWithIO() error = %v", err)
	}

	output := stdout.String()

	// Should detect existing files and ask for confirmation
	if !strings.Contains(output, "Existing files detected") {
		t.Errorf("Output should contain 'Existing files detected':\n%s", output)
	}

	// Should show .claude/ as existing
	if !strings.Contains(output, ".claude/") {
		t.Errorf("Output should show .claude/ as existing:\n%s", output)
	}

	// Should complete successfully
	if !strings.Contains(output, "Scaffold created successfully") {
		t.Errorf("Output should contain 'Scaffold created successfully':\n%s", output)
	}

	// Verify scaffold still exists and is valid
	if err := scaffold.Validate(tmpDir); err != nil {
		t.Errorf("Scaffold validation failed after re-scaffold: %v", err)
	}
}

func TestScaffoldNoOverwrite(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-nooverwrite-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// First, scaffold the project to create existing files
	opts := scaffold.ScaffoldOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}
	if err := scaffold.Create(opts); err != nil {
		t.Fatalf("Initial scaffold failed: %v", err)
	}

	// Modify a command file to verify it's not overwritten
	customContent := "# Custom Command Content\n\nThis should NOT be overwritten.\n"
	cmdPath := filepath.Join(tmpDir, ".claude", "commands", "implement.md")
	if err := os.WriteFile(cmdPath, []byte(customContent), 0644); err != nil {
		t.Fatalf("Failed to write custom content: %v", err)
	}

	// Run ce scaffold command with "n" input to decline overwrite
	var stdout bytes.Buffer
	stdin := strings.NewReader("n\n")

	cmd := &cobra.Command{}
	scaffoldForce = false // Reset force flag

	err = runScaffoldWithIO(cmd, []string{tmpDir}, stdin, &stdout)
	if err != nil {
		t.Fatalf("runScaffoldWithIO() error = %v", err)
	}

	output := stdout.String()

	// Should detect existing files
	if !strings.Contains(output, "Existing files detected") {
		t.Errorf("Output should contain 'Existing files detected':\n%s", output)
	}

	// Should show cancellation message
	if !strings.Contains(output, "Scaffold cancelled") {
		t.Errorf("Output should contain 'Scaffold cancelled':\n%s", output)
	}

	// Verify custom content was preserved
	content, err := os.ReadFile(cmdPath)
	if err != nil {
		t.Fatalf("Failed to read command file: %v", err)
	}

	if string(content) != customContent {
		t.Errorf("Custom content was overwritten despite declining:\ngot: %s\nwant: %s", string(content), customContent)
	}
}

func TestScaffoldForceFlag(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-force-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// First, scaffold the project
	opts := scaffold.ScaffoldOptions{
		ProjectPath: tmpDir,
		Force:       false,
	}
	if err := scaffold.Create(opts); err != nil {
		t.Fatalf("Initial scaffold failed: %v", err)
	}

	// Modify a command file
	customContent := "# Custom Command\n\nWill be overwritten.\n"
	cmdPath := filepath.Join(tmpDir, ".claude", "commands", "implement.md")
	if err := os.WriteFile(cmdPath, []byte(customContent), 0644); err != nil {
		t.Fatalf("Failed to write custom content: %v", err)
	}

	// Run with --force flag (no user input needed)
	var stdout bytes.Buffer
	stdin := strings.NewReader("") // No input since force is set

	cmd := &cobra.Command{}
	scaffoldForce = true // Set force flag

	err = runScaffoldWithIO(cmd, []string{tmpDir}, stdin, &stdout)
	if err != nil {
		t.Fatalf("runScaffoldWithIO() with force error = %v", err)
	}

	output := stdout.String()

	// Should NOT ask for confirmation
	if strings.Contains(output, "Existing files detected") {
		t.Errorf("Output should NOT contain 'Existing files detected' when force is set:\n%s", output)
	}

	// Should complete successfully
	if !strings.Contains(output, "Scaffold created successfully") {
		t.Errorf("Output should contain 'Scaffold created successfully':\n%s", output)
	}

	// Verify content was overwritten
	content, err := os.ReadFile(cmdPath)
	if err != nil {
		t.Fatalf("Failed to read command file: %v", err)
	}

	if string(content) == customContent {
		t.Error("Custom content should have been overwritten with force=true")
	}

	// Reset force flag
	scaffoldForce = false
}

func TestScaffoldNewProject(t *testing.T) {
	// Create a temporary empty directory for testing
	tmpDir, err := os.MkdirTemp("", "scaffold-new-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Run scaffold on empty project (no confirmation needed)
	var stdout bytes.Buffer
	stdin := strings.NewReader("")

	cmd := &cobra.Command{}
	scaffoldForce = false

	err = runScaffoldWithIO(cmd, []string{tmpDir}, stdin, &stdout)
	if err != nil {
		t.Fatalf("runScaffoldWithIO() error = %v", err)
	}

	output := stdout.String()

	// Should NOT ask for confirmation (no existing files)
	if strings.Contains(output, "Existing files detected") {
		t.Errorf("Output should NOT contain 'Existing files detected' for new project:\n%s", output)
	}

	// Should complete successfully
	if !strings.Contains(output, "Scaffold created successfully") {
		t.Errorf("Output should contain 'Scaffold created successfully':\n%s", output)
	}

	// Verify scaffold was created
	if !scaffold.IsSetup(tmpDir) {
		t.Error("Scaffold not created")
	}

	// Validate the scaffold
	if err := scaffold.Validate(tmpDir); err != nil {
		t.Errorf("Scaffold validation failed: %v", err)
	}
}

func TestScaffoldNonExistentPath(t *testing.T) {
	var stdout bytes.Buffer
	stdin := strings.NewReader("")

	cmd := &cobra.Command{}
	scaffoldForce = false

	err := runScaffoldWithIO(cmd, []string{"/non/existent/path"}, stdin, &stdout)
	if err == nil {
		t.Error("Expected error for non-existent path")
	}

	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("Error should mention path does not exist: %v", err)
	}
}

func TestScaffoldFilePath(t *testing.T) {
	// Create a temporary file (not directory)
	tmpFile, err := os.CreateTemp("", "scaffold-file-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	var stdout bytes.Buffer
	stdin := strings.NewReader("")

	cmd := &cobra.Command{}
	scaffoldForce = false

	err = runScaffoldWithIO(cmd, []string{tmpFile.Name()}, stdin, &stdout)
	if err == nil {
		t.Error("Expected error when path is a file, not directory")
	}

	if !strings.Contains(err.Error(), "not a directory") {
		t.Errorf("Error should mention path is not a directory: %v", err)
	}
}

func TestCheckExistingScaffold(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "check-existing-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Initially should find nothing
	existing := checkExistingScaffold(tmpDir)
	if len(existing) != 0 {
		t.Errorf("Expected no existing files, got: %v", existing)
	}

	// Create .claude directory
	claudePath := filepath.Join(tmpDir, ".claude")
	if err := os.MkdirAll(claudePath, 0755); err != nil {
		t.Fatalf("Failed to create .claude: %v", err)
	}

	// Should now detect .claude/
	existing = checkExistingScaffold(tmpDir)
	if len(existing) != 1 {
		t.Errorf("Expected 1 existing item, got: %v", existing)
	}
	if existing[0] != ".claude/" {
		t.Errorf("Expected .claude/, got: %s", existing[0])
	}

	// Create specs directory
	specsPath := filepath.Join(tmpDir, "specs")
	if err := os.MkdirAll(specsPath, 0755); err != nil {
		t.Fatalf("Failed to create specs: %v", err)
	}

	// Should now detect both
	existing = checkExistingScaffold(tmpDir)
	if len(existing) != 2 {
		t.Errorf("Expected 2 existing items, got: %v", existing)
	}
}
