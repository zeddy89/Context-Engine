package runner

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestDefaultInitConfig(t *testing.T) {
	cfg := DefaultInitConfig()

	if cfg.Model != "sonnet" {
		t.Errorf("expected default model 'sonnet', got %q", cfg.Model)
	}
	if cfg.Timeout != 30*time.Minute {
		t.Errorf("expected default timeout 30m, got %v", cfg.Timeout)
	}
	if cfg.Stdout != os.Stdout {
		t.Error("expected default Stdout to be os.Stdout")
	}
	if cfg.Stderr != os.Stderr {
		t.Error("expected default Stderr to be os.Stderr")
	}
}

func TestNewInitSession(t *testing.T) {
	s := NewInitSession()
	if s.runner == nil {
		t.Error("expected runner to be initialized")
	}
}

func TestNewInitSessionWithRunner(t *testing.T) {
	r := NewRunnerWithPath("/custom/path")
	s := NewInitSessionWithRunner(r)
	if s.runner != r {
		t.Error("expected custom runner to be used")
	}
}

func TestInitResultFilesCreated(t *testing.T) {
	tests := []struct {
		name     string
		result   InitResult
		expected int
	}{
		{
			name:     "no files",
			result:   InitResult{},
			expected: 0,
		},
		{
			name: "all files",
			result: InitResult{
				FeatureListCreated: true,
				AppSpecCreated:     true,
				InitScriptCreated:  true,
			},
			expected: 3,
		},
		{
			name: "only feature list",
			result: InitResult{
				FeatureListCreated: true,
			},
			expected: 1,
		},
		{
			name: "feature list and spec",
			result: InitResult{
				FeatureListCreated: true,
				AppSpecCreated:     true,
			},
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.result.FilesCreated() != tt.expected {
				t.Errorf("expected %d files, got %d", tt.expected, tt.result.FilesCreated())
			}
		})
	}
}

func TestInitSessionNoDescription(t *testing.T) {
	s := NewInitSession()
	cfg := InitConfig{
		ProjectName: "test-project",
		ProjectPath: t.TempDir(),
		Language:    "go",
		Description: "", // Missing description
	}

	ctx := context.Background()
	result := s.Run(ctx, cfg)

	if result.Success {
		t.Error("expected failure for missing description")
	}
	if result.Error != ErrNoDescription {
		t.Errorf("expected ErrNoDescription, got %v", result.Error)
	}
}

// TestInitCreatesFeatureList tests that an init session creates feature_list.json.
// This test mocks Claude by using a script that creates the required files.
func TestInitCreatesFeatureList(t *testing.T) {
	// Create a temp directory for our test script and project
	tmpDir := t.TempDir()
	projectDir := t.TempDir()

	// Create a mock "claude" script that creates the expected files
	var scriptPath string
	var scriptContent string

	featureListContent := `{
  "features": [
    {
      "id": "F001",
      "name": "Test Feature",
      "description": "A test feature",
      "complexity": "low",
      "dependencies": [],
      "tests": ["TestFeature"]
    }
  ]
}`

	specContent := `# Test App Spec

## Overview
This is a test specification.
`

	initScript := `#!/bin/sh
echo "Setting up project..."
`

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		// Windows batch to create files
		scriptContent = `@echo off
echo { > "` + filepath.Join(projectDir, "feature_list.json") + `"
echo   "features": [] >> "` + filepath.Join(projectDir, "feature_list.json") + `"
echo } >> "` + filepath.Join(projectDir, "feature_list.json") + `"
mkdir "` + filepath.Join(projectDir, "specs") + `" 2>nul
echo # Spec > "` + filepath.Join(projectDir, "specs", "app_spec.md") + `"
echo #!/bin/sh > "` + filepath.Join(projectDir, "init.sh") + `"
`
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		// Unix script to create files
		scriptContent = `#!/bin/sh
cat > "` + filepath.Join(projectDir, "feature_list.json") + `" << 'FEATURES'
` + featureListContent + `
FEATURES
mkdir -p "` + filepath.Join(projectDir, "specs") + `"
cat > "` + filepath.Join(projectDir, "specs", "app_spec.md") + `" << 'SPEC'
` + specContent + `
SPEC
cat > "` + filepath.Join(projectDir, "init.sh") + `" << 'INIT'
` + initScript + `
INIT
chmod +x "` + filepath.Join(projectDir, "init.sh") + `"
`
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	// Create runner with our mock script
	r := NewRunnerWithPath(scriptPath)
	s := NewInitSessionWithRunner(r)

	var stdout, stderr bytes.Buffer

	cfg := InitConfig{
		ProjectName: "test-project",
		ProjectPath: projectDir,
		Language:    "go",
		Description: "A test project for unit testing",
		Model:       "sonnet",
		Timeout:     5 * time.Minute,
		Stdout:      &stdout,
		Stderr:      &stderr,
	}

	ctx := context.Background()
	result := s.Run(ctx, cfg)

	// Verify success
	if !result.Success {
		t.Errorf("expected success, got error: %v", result.Error)
	}

	// Verify feature_list.json was created
	if !result.FeatureListCreated {
		t.Error("expected FeatureListCreated to be true")
	}
	if !fileExists(filepath.Join(projectDir, "feature_list.json")) {
		t.Error("feature_list.json was not created")
	}

	// Verify app_spec.md was created
	if !result.AppSpecCreated {
		t.Error("expected AppSpecCreated to be true")
	}
	if !fileExists(filepath.Join(projectDir, "specs", "app_spec.md")) {
		t.Error("specs/app_spec.md was not created")
	}

	// Verify init.sh was created
	if !result.InitScriptCreated {
		t.Error("expected InitScriptCreated to be true")
	}
	if !fileExists(filepath.Join(projectDir, "init.sh")) {
		t.Error("init.sh was not created")
	}

	// Verify FilesCreated count
	if result.FilesCreated() != 3 {
		t.Errorf("expected 3 files created, got %d", result.FilesCreated())
	}

	// Verify duration was measured
	if result.Duration == 0 {
		t.Error("expected non-zero duration")
	}
}

// TestInitCreatesSpec tests that an init session creates specs/app_spec.md.
func TestInitCreatesSpec(t *testing.T) {
	// Create a temp directory for our test script and project
	tmpDir := t.TempDir()
	projectDir := t.TempDir()

	// Create a mock "claude" script that creates only feature_list.json and spec
	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		scriptContent = `@echo off
echo {"features":[]} > "` + filepath.Join(projectDir, "feature_list.json") + `"
mkdir "` + filepath.Join(projectDir, "specs") + `" 2>nul
echo # App Spec > "` + filepath.Join(projectDir, "specs", "app_spec.md") + `"
`
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		scriptContent = `#!/bin/sh
echo '{"features":[]}' > "` + filepath.Join(projectDir, "feature_list.json") + `"
mkdir -p "` + filepath.Join(projectDir, "specs") + `"
echo '# App Spec' > "` + filepath.Join(projectDir, "specs", "app_spec.md") + `"
`
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	r := NewRunnerWithPath(scriptPath)
	s := NewInitSessionWithRunner(r)

	var stdout, stderr bytes.Buffer

	cfg := InitConfig{
		ProjectName: "spec-test-project",
		ProjectPath: projectDir,
		Language:    "python",
		Description: "A Python project to test spec creation",
		Model:       "sonnet",
		Timeout:     5 * time.Minute,
		Stdout:      &stdout,
		Stderr:      &stderr,
	}

	ctx := context.Background()
	result := s.Run(ctx, cfg)

	if !result.Success {
		t.Errorf("expected success, got error: %v", result.Error)
	}

	// Verify spec was created
	if !result.AppSpecCreated {
		t.Error("expected AppSpecCreated to be true")
	}

	specPath := filepath.Join(projectDir, "specs", "app_spec.md")
	if !fileExists(specPath) {
		t.Error("specs/app_spec.md was not created")
	}

	// Read and verify spec content exists
	content, err := os.ReadFile(specPath)
	if err != nil {
		t.Errorf("failed to read spec file: %v", err)
	}
	if len(content) == 0 {
		t.Error("spec file is empty")
	}
}

// TestInitSessionFailure tests handling of session failure.
func TestInitSessionFailure(t *testing.T) {
	// Create a temp directory for our test script
	tmpDir := t.TempDir()
	projectDir := t.TempDir()

	// Create a mock "claude" script that exits with error
	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		scriptContent = "@echo off\necho Session failed 1>&2\nexit /b 1\n"
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		scriptContent = "#!/bin/sh\necho 'Session failed' >&2\nexit 1\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	r := NewRunnerWithPath(scriptPath)
	s := NewInitSessionWithRunner(r)

	var stdout, stderr bytes.Buffer

	cfg := InitConfig{
		ProjectName: "fail-project",
		ProjectPath: projectDir,
		Language:    "go",
		Description: "A project that will fail",
		Stdout:      &stdout,
		Stderr:      &stderr,
	}

	ctx := context.Background()
	result := s.Run(ctx, cfg)

	if result.Success {
		t.Error("expected failure")
	}
	if result.Error == nil {
		t.Error("expected error to be set")
	}
	if !result.FeatureListCreated {
		// This is expected - file shouldn't exist
	}
}

// TestInitNoFeatureList tests that init fails when feature_list.json is not created.
func TestInitNoFeatureList(t *testing.T) {
	// Create a temp directory for our test script
	tmpDir := t.TempDir()
	projectDir := t.TempDir()

	// Create a mock "claude" script that succeeds but doesn't create files
	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		scriptContent = "@echo off\necho Done\n"
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		scriptContent = "#!/bin/sh\necho 'Done'\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	r := NewRunnerWithPath(scriptPath)
	s := NewInitSessionWithRunner(r)

	var stdout, stderr bytes.Buffer

	cfg := InitConfig{
		ProjectName: "nofiles-project",
		ProjectPath: projectDir,
		Language:    "go",
		Description: "A project that won't create files",
		Stdout:      &stdout,
		Stderr:      &stderr,
	}

	ctx := context.Background()
	result := s.Run(ctx, cfg)

	// Session ran but feature_list.json wasn't created
	if result.Success {
		t.Error("expected failure when feature_list.json not created")
	}
	if result.Error != ErrFeatureListNotFound {
		t.Errorf("expected ErrFeatureListNotFound, got %v", result.Error)
	}
	if result.FeatureListCreated {
		t.Error("expected FeatureListCreated to be false")
	}
}

// TestRunInit tests the convenience function.
func TestRunInit(t *testing.T) {
	// This test would require mocking the global runner, so we just test that
	// it doesn't panic with invalid inputs
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// This will fail quickly because claude isn't installed in test env
	// We're just testing that the function handles errors gracefully
	result := RunInit(ctx, t.TempDir(), "test", "go", "test description", "sonnet")

	// We don't expect success in test env, just that it doesn't panic
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// TestInitSessionTimeout tests timeout handling.
func TestInitSessionTimeout(t *testing.T) {
	// Create a temp directory for our test script
	tmpDir := t.TempDir()
	projectDir := t.TempDir()

	// Create a mock "claude" script that sleeps
	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		scriptContent = "@echo off\nping -n 2 127.0.0.1 > nul\n"
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		scriptContent = "#!/bin/sh\nsleep 1\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	r := NewRunnerWithPath(scriptPath)
	s := NewInitSessionWithRunner(r)

	var stdout, stderr bytes.Buffer

	cfg := InitConfig{
		ProjectName: "timeout-project",
		ProjectPath: projectDir,
		Language:    "go",
		Description: "A project that times out",
		Timeout:     100 * time.Millisecond,
		Stdout:      &stdout,
		Stderr:      &stderr,
	}

	ctx := context.Background()
	result := s.Run(ctx, cfg)

	if result.Success {
		t.Error("expected failure due to timeout")
	}
	if result.Error == nil {
		t.Error("expected error to be set")
	}
}

// TestInitCreatesSpecsDirectory tests that specs directory is created.
func TestInitCreatesSpecsDirectory(t *testing.T) {
	// Create a temp directory for our test script
	tmpDir := t.TempDir()
	projectDir := t.TempDir()

	// Create a mock "claude" script that creates feature_list.json
	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		scriptContent = `@echo off
echo {"features":[]} > "` + filepath.Join(projectDir, "feature_list.json") + `"
`
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		scriptContent = `#!/bin/sh
echo '{"features":[]}' > "` + filepath.Join(projectDir, "feature_list.json") + `"
`
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	r := NewRunnerWithPath(scriptPath)
	s := NewInitSessionWithRunner(r)

	var stdout, stderr bytes.Buffer

	cfg := InitConfig{
		ProjectName: "specs-dir-project",
		ProjectPath: projectDir,
		Language:    "go",
		Description: "A project to test specs directory",
		Stdout:      &stdout,
		Stderr:      &stderr,
	}

	ctx := context.Background()
	_ = s.Run(ctx, cfg)

	// Verify specs directory was created (by our init session setup)
	specsDir := filepath.Join(projectDir, "specs")
	info, err := os.Stat(specsDir)
	if err != nil {
		t.Errorf("specs directory was not created: %v", err)
	} else if !info.IsDir() {
		t.Error("specs is not a directory")
	}
}
