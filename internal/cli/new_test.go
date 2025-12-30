package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestNewInteractive tests the interactive project creation flow
func TestNewInteractive(t *testing.T) {
	// Create a temporary directory for test projects
	tmpDir := t.TempDir()

	tests := []struct {
		name        string
		input       string // Simulated stdin input
		wantErr     bool
		checkPath   string // Path to check exists after creation
	}{
		{
			name: "full interactive flow",
			// Input: name, path, stack (1=go), description, scaffold (n), mcp (n)
			input:     "TestProject\n" + filepath.Join(tmpDir, "test-project") + "\n1\nTestDescription\nn\nn\n",
			wantErr:   false,
			checkPath: filepath.Join(tmpDir, "test-project"),
		},
		{
			name: "interactive with scaffold",
			// Input: name, path, stack (2=rust), description (empty), scaffold (y), mcp (n)
			input:     "RustProject\n" + filepath.Join(tmpDir, "rust-project") + "\n2\nRustDescription\ny\nn\n",
			wantErr:   false,
			checkPath: filepath.Join(tmpDir, "rust-project"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset global flags
			newName = ""
			newDescription = ""
			newStack = ""
			scaffoldAgentic = false
			mcpPreset = ""
			withQA = false

			stdin := strings.NewReader(tt.input)
			stdout := new(bytes.Buffer)

			cmd := &cobra.Command{}
			err := runNewWithIO(cmd, []string{}, stdin, stdout)

			if (err != nil) != tt.wantErr {
				t.Errorf("runNewWithIO() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.checkPath != "" {
				// Verify project directory was created
				if _, err := os.Stat(tt.checkPath); os.IsNotExist(err) {
					t.Errorf("expected project directory %s to exist", tt.checkPath)
				}

				// Verify .agent directory was created
				agentPath := filepath.Join(tt.checkPath, ".agent")
				if _, err := os.Stat(agentPath); os.IsNotExist(err) {
					t.Errorf("expected .agent directory to exist")
				}

				// Verify git was initialized
				gitPath := filepath.Join(tt.checkPath, ".git")
				if _, err := os.Stat(gitPath); os.IsNotExist(err) {
					t.Errorf("expected .git directory to exist")
				}

				// Verify .ce/project.yaml was created
				projectYaml := filepath.Join(tt.checkPath, ".ce", "project.yaml")
				if _, err := os.Stat(projectYaml); os.IsNotExist(err) {
					t.Errorf("expected .ce/project.yaml to exist")
				}
			}
		})
	}
}

// TestNewWithFlags tests non-interactive project creation using flags
func TestNewWithFlags(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name        string
		path        string
		flagName    string
		flagStack   string
		flagDesc    string
		scaffold    bool
		wantErr     bool
		checkExists []string // Paths that should exist after creation
	}{
		{
			name:      "basic creation with flags",
			path:      filepath.Join(tmpDir, "flag-project"),
			flagName:  "FlagProject",
			flagStack: "go",
			flagDesc:  "A test project",
			scaffold:  false,
			wantErr:   false,
			checkExists: []string{
				".agent",
				".git",
				".ce/project.yaml",
			},
		},
		{
			name:      "creation with scaffold",
			path:      filepath.Join(tmpDir, "scaffold-project"),
			flagName:  "ScaffoldProject",
			flagStack: "python",
			flagDesc:  "Python with scaffold",
			scaffold:  true,
			wantErr:   false,
			checkExists: []string{
				".agent",
				".git",
				".ce/project.yaml",
				".claude", // scaffold creates this
			},
		},
		{
			name:      "node project",
			path:      filepath.Join(tmpDir, "node-project"),
			flagName:  "NodeProject",
			flagStack: "node",
			flagDesc:  "",
			scaffold:  false,
			wantErr:   false,
			checkExists: []string{
				".agent",
				".git",
				".ce/project.yaml",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set global flags
			newName = tt.flagName
			newDescription = tt.flagDesc
			newStack = tt.flagStack
			scaffoldAgentic = tt.scaffold
			mcpPreset = ""
			withQA = false

			stdin := strings.NewReader("")
			stdout := new(bytes.Buffer)

			cmd := &cobra.Command{}
			err := runNewWithIO(cmd, []string{tt.path}, stdin, stdout)

			if (err != nil) != tt.wantErr {
				t.Errorf("runNewWithIO() error = %v, wantErr %v\nOutput: %s", err, tt.wantErr, stdout.String())
				return
			}

			if !tt.wantErr {
				// Check all expected paths exist
				for _, checkPath := range tt.checkExists {
					fullPath := filepath.Join(tt.path, checkPath)
					if _, err := os.Stat(fullPath); os.IsNotExist(err) {
						t.Errorf("expected %s to exist", fullPath)
					}
				}
			}

			// Reset flags
			newName = ""
			newDescription = ""
			newStack = ""
			scaffoldAgentic = false
		})
	}
}

// TestExpandPath tests the path expansion function
func TestExpandPath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantHome bool // true if result should start with home directory
	}{
		{
			name:     "relative path",
			input:    "./myproject",
			wantHome: false,
		},
		{
			name:     "home expansion",
			input:    "~/myproject",
			wantHome: true,
		},
		{
			name:     "absolute path",
			input:    "/tmp/myproject",
			wantHome: false,
		},
	}

	home, _ := os.UserHomeDir()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := expandPath(tt.input)

			if tt.wantHome {
				if !strings.HasPrefix(result, home) {
					t.Errorf("expandPath(%s) = %s, expected to start with %s", tt.input, result, home)
				}
			}

			// Result should always be absolute
			if !filepath.IsAbs(result) {
				t.Errorf("expandPath(%s) = %s, expected absolute path", tt.input, result)
			}
		})
	}
}

// TestSanitizeName tests the name sanitization function
func TestSanitizeName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"MyProject", "myproject"},
		{"my project", "my-project"},
		{"my_project", "my-project"},
		{"My Cool Project", "my-cool-project"},
		{"already-good", "already-good"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := sanitizeName(tt.input)
			if got != tt.want {
				t.Errorf("sanitizeName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// TestNewProjectConfig tests the config struct defaults
func TestNewProjectConfig(t *testing.T) {
	config := NewProjectConfig{
		Name:  "TestProject",
		Path:  "/tmp/test",
		Stack: "go",
		Model: "sonnet",
	}

	if config.Name != "TestProject" {
		t.Errorf("expected Name to be 'TestProject', got '%s'", config.Name)
	}

	if config.Scaffold {
		t.Error("expected Scaffold to default to false")
	}

	if config.MCPPreset != "" {
		t.Error("expected MCPPreset to default to empty string")
	}
}

// TestCreateProjectMetadata tests metadata file creation
func TestCreateProjectMetadata(t *testing.T) {
	tmpDir := t.TempDir()

	config := NewProjectConfig{
		Name:        "MetaTest",
		Path:        tmpDir,
		Stack:       "go",
		Model:       "sonnet",
		Description: "A test project",
	}

	err := createProjectMetadata(config)
	if err != nil {
		t.Fatalf("createProjectMetadata() error = %v", err)
	}

	// Check file exists
	metaPath := filepath.Join(tmpDir, ".ce", "project.yaml")
	if _, err := os.Stat(metaPath); os.IsNotExist(err) {
		t.Fatal("expected .ce/project.yaml to exist")
	}

	// Check contents
	content, err := os.ReadFile(metaPath)
	if err != nil {
		t.Fatalf("failed to read metadata file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "name: MetaTest") {
		t.Error("metadata should contain project name")
	}
	if !strings.Contains(contentStr, "stack: go") {
		t.Error("metadata should contain stack")
	}
	if !strings.Contains(contentStr, "model: sonnet") {
		t.Error("metadata should contain model")
	}
	if !strings.Contains(contentStr, "description: A test project") {
		t.Error("metadata should contain description")
	}
}

// TestAvailableStacks verifies the available stacks list
func TestAvailableStacks(t *testing.T) {
	expectedStacks := []string{"go", "rust", "python", "node", "fullstack", "custom"}

	if len(availableStacks) != len(expectedStacks) {
		t.Errorf("expected %d stacks, got %d", len(expectedStacks), len(availableStacks))
	}

	for i, stack := range expectedStacks {
		if availableStacks[i] != stack {
			t.Errorf("expected stack[%d] to be %s, got %s", i, stack, availableStacks[i])
		}
	}
}

// TestNewCommandFlags verifies all expected flags are registered
func TestNewCommandFlags(t *testing.T) {
	expectedFlags := []struct {
		name      string
		shorthand string
	}{
		{"name", "n"},
		{"description", "D"},
		{"stack", "s"},
		{"scaffold", ""},
		{"mcp-preset", ""},
		{"with-qa", ""},
	}

	for _, ef := range expectedFlags {
		flag := newCmd.Flags().Lookup(ef.name)
		if flag == nil {
			t.Errorf("expected flag '%s' to exist", ef.name)
			continue
		}

		if ef.shorthand != "" {
			shortFlag := newCmd.Flags().ShorthandLookup(ef.shorthand)
			if shortFlag == nil {
				t.Errorf("expected shorthand '%s' for flag '%s' to exist", ef.shorthand, ef.name)
			}
		}
	}
}

// TestPromptWithIO tests the prompt helper function
func TestPromptWithIO(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		question string
		want     string
		wantErr  bool
	}{
		{
			name:     "simple input",
			input:    "hello\n",
			question: "Test",
			want:     "hello",
			wantErr:  false,
		},
		{
			name:     "input with spaces trimmed",
			input:    "  trimmed  \n",
			question: "Test",
			want:     "trimmed",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdin := strings.NewReader(tt.input)
			stdout := new(bytes.Buffer)

			got, err := promptWithIO(tt.question, stdin, stdout)
			if (err != nil) != tt.wantErr {
				t.Errorf("promptWithIO() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("promptWithIO() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestConfirmWithIO tests the confirm helper function
func TestConfirmWithIO(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"lowercase y", "y\n", true},
		{"uppercase Y", "Y\n", true},
		{"yes", "yes\n", true},
		{"YES", "YES\n", true},
		{"no", "n\n", false},
		{"empty", "\n", false},
		{"anything else", "maybe\n", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdin := strings.NewReader(tt.input)
			stdout := new(bytes.Buffer)

			got, err := confirmWithIO("Test?", stdin, stdout)
			if err != nil {
				t.Errorf("confirmWithIO() error = %v", err)
				return
			}
			if got != tt.want {
				t.Errorf("confirmWithIO() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestSelectWithIO tests the select helper function
func TestSelectWithIO(t *testing.T) {
	options := []string{"one", "two", "three"}

	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{"select first", "1\n", 0, false},
		{"select second", "2\n", 1, false},
		{"select third", "3\n", 2, false},
		{"out of range high", "4\n", -1, true},
		{"out of range low", "0\n", -1, true},
		{"invalid input", "abc\n", -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdin := strings.NewReader(tt.input)
			stdout := new(bytes.Buffer)

			got, err := selectWithIO("Test?", options, stdin, stdout)
			if (err != nil) != tt.wantErr {
				t.Errorf("selectWithIO() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("selectWithIO() = %v, want %v", got, tt.want)
			}
		})
	}
}
