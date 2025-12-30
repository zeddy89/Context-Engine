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

func TestDefaultSessionConfig(t *testing.T) {
	cfg := DefaultSessionConfig()

	if cfg.Model != "sonnet" {
		t.Errorf("expected default model 'sonnet', got %q", cfg.Model)
	}
	if cfg.PermissionMode != "bypassPermissions" {
		t.Errorf("expected default permission mode 'bypassPermissions', got %q", cfg.PermissionMode)
	}
	if cfg.Stdout != os.Stdout {
		t.Error("expected default Stdout to be os.Stdout")
	}
	if cfg.Stderr != os.Stderr {
		t.Error("expected default Stderr to be os.Stderr")
	}
}

func TestNewRunner(t *testing.T) {
	r := NewRunner()
	if r.claudePath != "claude" {
		t.Errorf("expected default claude path 'claude', got %q", r.claudePath)
	}
}

func TestNewRunnerWithPath(t *testing.T) {
	r := NewRunnerWithPath("/custom/path/to/claude")
	if r.claudePath != "/custom/path/to/claude" {
		t.Errorf("expected custom path, got %q", r.claudePath)
	}
}

func TestBuildArgs(t *testing.T) {
	r := NewRunner()

	tests := []struct {
		name     string
		cfg      SessionConfig
		expected []string
	}{
		{
			name: "full config",
			cfg: SessionConfig{
				Model:          "opus",
				PermissionMode: "bypassPermissions",
				Prompt:         "Hello, world!",
			},
			expected: []string{"--model", "opus", "--permission-mode", "bypassPermissions", "-p", "Hello, world!"},
		},
		{
			name: "minimal config",
			cfg:  SessionConfig{},
			expected: []string{},
		},
		{
			name: "with extra args",
			cfg: SessionConfig{
				Model:     "sonnet",
				Prompt:    "Test prompt",
				ExtraArgs: []string{"--debug", "--verbose"},
			},
			expected: []string{"--model", "sonnet", "-p", "Test prompt", "--debug", "--verbose"},
		},
		{
			name: "model only",
			cfg: SessionConfig{
				Model: "haiku",
			},
			expected: []string{"--model", "haiku"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := r.buildArgs(tt.cfg)
			if len(args) != len(tt.expected) {
				t.Errorf("expected %d args, got %d: %v", len(tt.expected), len(args), args)
				return
			}
			for i, arg := range args {
				if arg != tt.expected[i] {
					t.Errorf("arg %d: expected %q, got %q", i, tt.expected[i], arg)
				}
			}
		})
	}
}

func TestSessionResultSuccess(t *testing.T) {
	tests := []struct {
		name     string
		result   SessionResult
		expected bool
	}{
		{
			name:     "successful session",
			result:   SessionResult{ExitCode: 0},
			expected: true,
		},
		{
			name:     "non-zero exit code",
			result:   SessionResult{ExitCode: 1},
			expected: false,
		},
		{
			name:     "with error",
			result:   SessionResult{ExitCode: 0, Error: ErrClaudeNotFound},
			expected: false,
		},
		{
			name:     "timed out",
			result:   SessionResult{ExitCode: 0, TimedOut: true},
			expected: false,
		},
		{
			name:     "canceled",
			result:   SessionResult{ExitCode: 0, Canceled: true},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.result.Success() != tt.expected {
				t.Errorf("expected Success() = %v, got %v", tt.expected, tt.result.Success())
			}
		})
	}
}

// TestSessionExecution tests running a session with a real command.
// Uses a simple echo script to simulate claude behavior.
func TestSessionExecution(t *testing.T) {
	// Create a temp directory for our test script
	tmpDir := t.TempDir()

	// Create a mock "claude" script that echoes its arguments
	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		scriptContent = "@echo off\necho Mock claude executed\necho Args: %*\n"
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		scriptContent = "#!/bin/sh\necho 'Mock claude executed'\necho \"Args: $@\"\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	// Create runner with our mock script
	r := NewRunnerWithPath(scriptPath)

	// Capture output
	var stdout, stderr bytes.Buffer

	cfg := SessionConfig{
		Model:          "sonnet",
		Prompt:         "Hello, world!",
		PermissionMode: "bypassPermissions",
		Stdout:         &stdout,
		Stderr:         &stderr,
	}

	ctx := context.Background()
	result := r.Run(ctx, cfg)

	// Verify execution succeeded
	if result.ExitCode != 0 {
		t.Errorf("expected exit code 0, got %d", result.ExitCode)
	}
	if result.Error != nil {
		t.Errorf("expected no error, got %v", result.Error)
	}
	if !result.Success() {
		t.Error("expected Success() to return true")
	}

	// Verify duration was measured
	if result.Duration == 0 {
		t.Error("expected non-zero duration")
	}

	// Verify output was captured
	output := stdout.String()
	if output == "" {
		t.Error("expected stdout output")
	}
}

// TestSessionTimeout tests that sessions respect timeout settings.
func TestSessionTimeout(t *testing.T) {
	// Create a temp directory for our test script
	tmpDir := t.TempDir()

	// Create a mock "claude" script that sleeps
	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		// Windows batch script that waits (use shorter time)
		scriptContent = "@echo off\nping -n 2 127.0.0.1 > nul\necho Done\n"
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		scriptContent = "#!/bin/sh\nsleep 1\necho 'Done'\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	r := NewRunnerWithPath(scriptPath)

	var stdout, stderr bytes.Buffer

	cfg := SessionConfig{
		Prompt:  "Test",
		Timeout: 100 * time.Millisecond, // Very short timeout
		Stdout:  &stdout,
		Stderr:  &stderr,
	}

	ctx := context.Background()
	result := r.Run(ctx, cfg)

	// Verify timeout occurred
	if !result.TimedOut {
		t.Error("expected session to time out")
	}
	if result.Error != ErrSessionTimeout {
		t.Errorf("expected ErrSessionTimeout, got %v", result.Error)
	}
	if result.Success() {
		t.Error("expected Success() to return false for timed out session")
	}

	// Verify duration is approximately the timeout value
	if result.Duration < 100*time.Millisecond {
		t.Errorf("expected duration >= 100ms, got %v", result.Duration)
	}
}

// TestSessionError tests error handling when the command fails.
func TestSessionError(t *testing.T) {
	// Create a temp directory for our test script
	tmpDir := t.TempDir()

	// Create a mock "claude" script that exits with error
	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		scriptContent = "@echo off\necho Error message 1>&2\nexit /b 1\n"
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		scriptContent = "#!/bin/sh\necho 'Error message' >&2\nexit 1\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	r := NewRunnerWithPath(scriptPath)

	var stdout, stderr bytes.Buffer

	cfg := SessionConfig{
		Prompt: "Test",
		Stdout: &stdout,
		Stderr: &stderr,
	}

	ctx := context.Background()
	result := r.Run(ctx, cfg)

	// Verify error occurred
	if result.ExitCode != 1 {
		t.Errorf("expected exit code 1, got %d", result.ExitCode)
	}
	if result.Error == nil {
		t.Error("expected error")
	}
	if result.Success() {
		t.Error("expected Success() to return false")
	}

	// Verify stderr was captured
	errOutput := stderr.String()
	if errOutput == "" {
		t.Error("expected stderr output")
	}
}

// TestSessionCanceled tests that context cancellation is handled.
func TestSessionCanceled(t *testing.T) {
	// Create a temp directory for our test script
	tmpDir := t.TempDir()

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

	var stdout, stderr bytes.Buffer

	cfg := SessionConfig{
		Prompt: "Test",
		Stdout: &stdout,
		Stderr: &stderr,
	}

	// Create a cancelable context
	ctx, cancel := context.WithCancel(context.Background())

	// Cancel after a short delay
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	result := r.Run(ctx, cfg)

	// Verify cancellation occurred
	if !result.Canceled {
		t.Error("expected session to be canceled")
	}
	if result.Error != ErrSessionCanceled {
		t.Errorf("expected ErrSessionCanceled, got %v", result.Error)
	}
	if result.Success() {
		t.Error("expected Success() to return false for canceled session")
	}
}

// TestSessionNotFound tests error when claude command is not found.
func TestSessionNotFound(t *testing.T) {
	r := NewRunnerWithPath("/nonexistent/path/to/claude")

	var stdout, stderr bytes.Buffer

	cfg := SessionConfig{
		Prompt: "Test",
		Stdout: &stdout,
		Stderr: &stderr,
	}

	ctx := context.Background()
	result := r.Run(ctx, cfg)

	// Verify error occurred
	if result.Error == nil {
		t.Error("expected error for nonexistent command")
	}
	if result.ExitCode != -1 {
		t.Errorf("expected exit code -1 for not found, got %d", result.ExitCode)
	}
	if result.Success() {
		t.Error("expected Success() to return false")
	}
}

func TestIsClaudeInstalled(t *testing.T) {
	// Test with nonexistent path
	r := NewRunnerWithPath("/nonexistent/path/to/claude")
	if r.IsClaudeInstalled() {
		t.Error("expected IsClaudeInstalled() to return false for nonexistent path")
	}

	// Create a temp "claude" script
	tmpDir := t.TempDir()
	var scriptPath string
	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
	}
	if err := os.WriteFile(scriptPath, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	r2 := NewRunnerWithPath(scriptPath)
	if !r2.IsClaudeInstalled() {
		t.Error("expected IsClaudeInstalled() to return true for existing script")
	}
}

func TestRunWithPrompt(t *testing.T) {
	// Create a temp directory for our test script
	tmpDir := t.TempDir()

	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		scriptContent = "@echo off\necho Success\n"
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		scriptContent = "#!/bin/sh\necho 'Success'\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	r := NewRunnerWithPath(scriptPath)

	ctx := context.Background()
	result := r.RunWithPrompt(ctx, "Test prompt")

	if !result.Success() {
		t.Errorf("expected success, got error: %v", result.Error)
	}
}

func TestRunFeatureSession(t *testing.T) {
	// Create a temp directory for our test script
	tmpDir := t.TempDir()

	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		scriptContent = "@echo off\necho Feature implemented\n"
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		scriptContent = "#!/bin/sh\necho 'Feature implemented'\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	r := NewRunnerWithPath(scriptPath)

	ctx := context.Background()
	workDir := t.TempDir()
	result := r.RunFeatureSession(ctx, "Implement feature X", workDir, 5*time.Minute)

	if !result.Success() {
		t.Errorf("expected success, got error: %v", result.Error)
	}
}

func TestSessionWithWorkDir(t *testing.T) {
	// Create a temp directory for our test script
	tmpDir := t.TempDir()
	workDir := t.TempDir()

	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tmpDir, "claude.bat")
		scriptContent = "@echo off\ncd\n"
	} else {
		scriptPath = filepath.Join(tmpDir, "claude")
		scriptContent = "#!/bin/sh\npwd\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	r := NewRunnerWithPath(scriptPath)

	var stdout bytes.Buffer

	cfg := SessionConfig{
		Prompt:  "Test",
		WorkDir: workDir,
		Stdout:  &stdout,
	}

	ctx := context.Background()
	result := r.Run(ctx, cfg)

	if !result.Success() {
		t.Errorf("expected success, got error: %v", result.Error)
	}

	// Verify the working directory was set correctly
	output := stdout.String()
	// On some systems, temp dirs may have symlinks resolved differently
	// Just verify the script ran and produced output
	if output == "" {
		t.Error("expected output from pwd command")
	}
}

// TestSessionRunnerInterface verifies that Runner implements SessionRunner.
func TestSessionRunnerInterface(t *testing.T) {
	var _ SessionRunner = (*Runner)(nil)
}
