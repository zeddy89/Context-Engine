package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/zeddy89/context-engine/internal/features"
	"github.com/zeddy89/context-engine/internal/git"
	"github.com/zeddy89/context-engine/internal/runner"
)

// TestLoopCommand tests the loop command configuration and basic functionality.
func TestLoopCommand(t *testing.T) {
	// Verify command is properly configured
	if loopCmd.Use != "loop [path]" {
		t.Errorf("expected Use 'loop [path]', got %q", loopCmd.Use)
	}

	if loopCmd.Short == "" {
		t.Error("expected non-empty short description")
	}

	if loopCmd.Long == "" {
		t.Error("expected non-empty long description")
	}

	// Verify flags exist
	if loopCmd.Flags().Lookup("max-sessions") == nil {
		t.Error("expected --max-sessions flag")
	}

	if loopCmd.Flags().Lookup("skip-review") == nil {
		t.Error("expected --skip-review flag")
	}

	// Verify flag defaults
	maxSessionsFlag := loopCmd.Flags().Lookup("max-sessions")
	if maxSessionsFlag.DefValue != "100" {
		t.Errorf("expected max-sessions default '100', got %q", maxSessionsFlag.DefValue)
	}

	skipReviewFlag := loopCmd.Flags().Lookup("skip-review")
	if skipReviewFlag.DefValue != "false" {
		t.Errorf("expected skip-review default 'false', got %q", skipReviewFlag.DefValue)
	}

	// Verify command accepts at most 1 argument
	err := loopCmd.Args(loopCmd, []string{"arg1", "arg2"})
	if err == nil {
		t.Error("expected error for too many arguments")
	}
}

// TestLoopCommandMissingFeatureList tests error handling when feature_list.json is missing.
func TestLoopCommandMissingFeatureList(t *testing.T) {
	tmpDir := t.TempDir()

	var buf bytes.Buffer
	err := runLoopWithIO(loopCmd, []string{tmpDir}, &buf)

	if err == nil {
		t.Fatal("expected error for missing feature_list.json")
	}

	if !strings.Contains(err.Error(), "feature_list.json not found") {
		t.Errorf("expected error about missing feature_list.json, got: %v", err)
	}
}

// TestLoopCommandHeader tests that the header is printed correctly.
func TestLoopCommandHeader(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Test Feature", Passes: true},
		},
	}
	createTestFeatureListCLI(t, tmpDir, fl)

	// Initialize git repo
	initGitRepoCLI(t, tmpDir)

	var buf bytes.Buffer
	_ = runLoopWithIO(loopCmd, []string{tmpDir}, &buf)

	output := buf.String()

	// Check header content
	if !strings.Contains(output, "Context Engine") {
		t.Error("expected output to contain 'Context Engine'")
	}
	if !strings.Contains(output, "Autonomous Loop") {
		t.Error("expected output to contain 'Autonomous Loop'")
	}
	if !strings.Contains(output, "Project:") {
		t.Error("expected output to contain 'Project:'")
	}
	if !strings.Contains(output, "Model:") {
		t.Error("expected output to contain 'Model:'")
	}
	if !strings.Contains(output, "Max Sessions:") {
		t.Error("expected output to contain 'Max Sessions:'")
	}
}

// TestLoopCommandFeatureStatus tests that feature status is displayed correctly.
func TestLoopCommandFeatureStatus(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a feature list with various states
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Completed Feature", Passes: true},
			{ID: "F002", Name: "Remaining Feature", Passes: false},
			{ID: "F003", Name: "Blocked Feature", Passes: false, Blocked: true},
			{ID: "F004", Name: "Needs Review", Passes: false, NeedsReview: true},
		},
	}
	createTestFeatureListCLI(t, tmpDir, fl)

	// Initialize git repo
	initGitRepoCLI(t, tmpDir)

	var buf bytes.Buffer
	_ = runLoopWithIO(loopCmd, []string{tmpDir}, &buf)

	output := buf.String()

	// Check feature status
	if !strings.Contains(output, "Feature Status:") {
		t.Error("expected output to contain 'Feature Status:'")
	}
	if !strings.Contains(output, "Total: 4") {
		t.Error("expected output to contain 'Total: 4'")
	}
	if !strings.Contains(output, "Blocked:") {
		t.Error("expected output to contain blocked count")
	}
	if !strings.Contains(output, "Needs Review:") {
		t.Error("expected output to contain needs review count")
	}
}

// TestLoopCommandAllComplete tests the loop with all features already complete.
func TestLoopCommandAllComplete(t *testing.T) {
	tmpDir := t.TempDir()

	// Create feature list with all features completed
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: true},
			{ID: "F002", Name: "Feature 2", Passes: true},
		},
	}
	createTestFeatureListCLI(t, tmpDir, fl)

	// Initialize git repo
	initGitRepoCLI(t, tmpDir)

	var buf bytes.Buffer
	err := runLoopWithIO(loopCmd, []string{tmpDir}, &buf)

	// Should not return an error (all complete is a success)
	if err != nil {
		t.Errorf("expected no error for all features complete, got: %v", err)
	}

	output := buf.String()

	// Check that it recognizes all features are complete
	if !strings.Contains(output, "Loop Complete") {
		t.Error("expected output to contain 'Loop Complete'")
	}
	if !strings.Contains(output, "all features complete") {
		t.Error("expected output to contain 'all features complete'")
	}
}

// TestLoopInterrupt tests interrupt handling with context cancellation.
func TestLoopInterrupt(t *testing.T) {
	tmpDir := t.TempDir()
	toolDir := t.TempDir()

	// Create a slow mock claude script
	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(toolDir, "claude.bat")
		scriptContent = "@echo off\nping -n 5 127.0.0.1 > nul\necho Done\n"
	} else {
		scriptPath = filepath.Join(toolDir, "claude")
		scriptContent = "#!/bin/sh\nsleep 5\necho 'Done'\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false, Dependencies: []string{}, Tests: []string{}},
		},
	}
	createTestFeatureListCLI(t, tmpDir, fl)

	// Initialize git repo
	initGitRepoCLI(t, tmpDir)

	// Create a cancelable context
	ctx, cancel := context.WithCancel(context.Background())

	// Configure loop
	cfg := runner.LoopConfig{
		ProjectPath:     tmpDir,
		FeatureListPath: filepath.Join(tmpDir, "feature_list.json"),
		Model:           "sonnet",
		MaxSessions:     10,
		SessionTimeout:  10 * time.Second,
	}

	loop := runner.NewLoop(cfg)
	loop = runner.NewLoopWithRunner(cfg, runner.NewRunnerWithPath(scriptPath), git.New(tmpDir))

	// Cancel quickly to simulate interrupt
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	// Run the loop
	result := loop.Run(ctx)

	// Verify it was canceled
	if result.Error != context.Canceled {
		t.Errorf("expected context.Canceled error, got: %v", result.Error)
	}

	if result.Status.StopReason != "context canceled" {
		t.Errorf("expected stop reason 'context canceled', got %q", result.Status.StopReason)
	}
}

// TestLoopCommandUsage tests command usage string.
func TestLoopCommandUsage(t *testing.T) {
	usage := loopCmd.UsageString()

	if !strings.Contains(usage, "loop [path]") {
		t.Error("expected usage to contain 'loop [path]'")
	}
	if !strings.Contains(usage, "--max-sessions") {
		t.Error("expected usage to contain '--max-sessions'")
	}
	if !strings.Contains(usage, "--skip-review") {
		t.Error("expected usage to contain '--skip-review'")
	}
}

// TestLoopCommandExamples tests that command has examples.
func TestLoopCommandExamples(t *testing.T) {
	if !strings.Contains(loopCmd.Long, "Examples:") {
		t.Error("expected long description to contain examples")
	}
	if !strings.Contains(loopCmd.Long, "ce loop") {
		t.Error("expected examples to show 'ce loop'")
	}
	if !strings.Contains(loopCmd.Long, "--max-sessions") {
		t.Error("expected examples to show --max-sessions usage")
	}
}

// TestPrintLoopHeader tests the header printing function.
func TestPrintLoopHeader(t *testing.T) {
	var buf bytes.Buffer
	printLoopHeader(&buf, "/test/project", "opus", 50, true)

	output := buf.String()

	if !strings.Contains(output, "/test/project") {
		t.Error("expected header to contain project path")
	}
	if !strings.Contains(output, "opus") {
		t.Error("expected header to contain model")
	}
	if !strings.Contains(output, "50") {
		t.Error("expected header to contain max sessions")
	}
	if !strings.Contains(output, "true") {
		t.Error("expected header to contain skip review value")
	}
}

// TestPrintFeatureStatus tests the feature status printing function.
func TestPrintFeatureStatus(t *testing.T) {
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Passes: true},
			{ID: "F002", Passes: false},
			{ID: "F003", Passes: false, Blocked: true},
			{ID: "F004", Passes: false, NeedsReview: true},
		},
	}

	var buf bytes.Buffer
	printFeatureStatus(&buf, fl)

	output := buf.String()

	if !strings.Contains(output, "Feature Status:") {
		t.Error("expected output to contain 'Feature Status:'")
	}
	if !strings.Contains(output, "Total: 4") {
		t.Error("expected output to contain total count")
	}
	if !strings.Contains(output, "Blocked:") {
		t.Error("expected output to contain blocked status")
	}
}

// TestCreateSessionStartCallback tests the session start callback.
func TestCreateSessionStartCallback(t *testing.T) {
	var buf bytes.Buffer
	callback := createSessionStartCallback(&buf)

	feature := &features.Feature{
		ID:           "F001",
		Name:         "Test Feature",
		Complexity:   "medium",
		Dependencies: []string{"F000"},
	}

	callback(feature, 1)

	output := buf.String()

	if !strings.Contains(output, "F001") {
		t.Error("expected output to contain feature ID")
	}
	if !strings.Contains(output, "Test Feature") {
		t.Error("expected output to contain feature name")
	}
	if !strings.Contains(output, "medium") {
		t.Error("expected output to contain complexity")
	}
	if !strings.Contains(output, "F000") {
		t.Error("expected output to contain dependencies")
	}
}

// TestCreateSessionCompleteCallback tests the session complete callback.
func TestCreateSessionCompleteCallback(t *testing.T) {
	t.Run("successful session", func(t *testing.T) {
		var buf bytes.Buffer
		callback := createSessionCompleteCallback(&buf)

		result := &runner.LoopSessionResult{
			SessionResult:      &runner.SessionResult{ExitCode: 0},
			VerificationResult: &runner.VerificationResult{FeatureComplete: true, TestResult: &runner.TestResult{Passed: true}},
			Committed:         true,
			CommitMessage:     "session: completed F001",
		}

		callback(result)

		output := buf.String()
		if !strings.Contains(output, "Completed successfully") {
			t.Error("expected output to show success")
		}
		if !strings.Contains(output, "session: completed F001") {
			t.Error("expected output to show commit message")
		}
	})

	t.Run("failed session", func(t *testing.T) {
		var buf bytes.Buffer
		callback := createSessionCompleteCallback(&buf)

		result := &runner.LoopSessionResult{
			SessionResult: &runner.SessionResult{ExitCode: 1},
			Error:        runner.ErrSessionTimeout,
		}

		callback(result)

		output := buf.String()
		if !strings.Contains(output, "Failed") {
			t.Error("expected output to show failure")
		}
	})
}

// TestCreateProgressCallback tests the progress callback.
func TestCreateProgressCallback(t *testing.T) {
	var buf bytes.Buffer
	callback := createProgressCallback(&buf)

	status := &runner.LoopStatus{
		SessionsRun:        5,
		SessionsSuccessful: 3,
		SessionsFailed:     2,
		FeaturesCompleted:  3,
		RemainingFeatures:  7,
	}

	callback(status)

	output := buf.String()

	if !strings.Contains(output, "5 sessions") {
		t.Error("expected output to contain session count")
	}
	if !strings.Contains(output, "3 successful") {
		t.Error("expected output to contain successful count")
	}
	if !strings.Contains(output, "2 failed") {
		t.Error("expected output to contain failed count")
	}
}

// TestPrintLoopResult tests the loop result printing.
func TestPrintLoopResult(t *testing.T) {
	tests := []struct {
		name        string
		result      *runner.LoopResult
		interrupted bool
		expected    string
	}{
		{
			name: "all complete",
			result: &runner.LoopResult{
				Status: &runner.LoopStatus{
					SessionsRun:        5,
					SessionsSuccessful: 5,
					FeaturesCompleted:  5,
					StopReason:         "all features complete",
				},
				Error: runner.ErrAllFeaturesComplete,
			},
			interrupted: false,
			expected:    "All features completed!",
		},
		{
			name: "max sessions",
			result: &runner.LoopResult{
				Status: &runner.LoopStatus{
					SessionsRun:       10,
					RemainingFeatures: 5,
					StopReason:        "max sessions reached",
				},
				Error: runner.ErrMaxSessionsReached,
			},
			interrupted: false,
			expected:    "Max sessions reached",
		},
		{
			name: "interrupted",
			result: &runner.LoopResult{
				Status: &runner.LoopStatus{
					SessionsRun: 3,
					StopReason:  "context canceled",
				},
				Error: context.Canceled,
			},
			interrupted: true,
			expected:    "interrupted by user",
		},
		{
			name: "all blocked",
			result: &runner.LoopResult{
				Status: &runner.LoopStatus{
					BlockedFeatures: 5,
					StopReason:      "all remaining features blocked",
				},
				Error: runner.ErrAllFeaturesBlocked,
			},
			interrupted: false,
			expected:    "blocked",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			interrupted := tt.interrupted
			printLoopResult(&buf, tt.result, &interrupted)

			output := buf.String()

			if !strings.Contains(output, "Loop Complete") {
				t.Error("expected output to contain 'Loop Complete'")
			}
			if !strings.Contains(output, tt.expected) {
				t.Errorf("expected output to contain %q, got: %s", tt.expected, output)
			}
		})
	}
}

// Helper functions

// createTestFeatureListCLI creates a test feature_list.json file.
func createTestFeatureListCLI(t *testing.T, dir string, fl *features.FeatureList) string {
	t.Helper()

	path := filepath.Join(dir, "feature_list.json")
	data, err := json.MarshalIndent(fl, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal feature list: %v", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("failed to write feature list: %v", err)
	}

	return path
}

// initGitRepoCLI initializes a git repository in the given directory.
func initGitRepoCLI(t *testing.T, dir string) {
	t.Helper()

	g := git.New(dir)
	if err := g.Init(); err != nil {
		t.Fatalf("failed to init git repo: %v", err)
	}

	// Configure git for test environment
	cmd := exec.Command("git", "-C", dir, "config", "--local", "user.email", "test@example.com")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to set git email: %v", err)
	}

	cmd = exec.Command("git", "-C", dir, "config", "--local", "user.name", "Test User")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to set git name: %v", err)
	}

	// Create initial commit
	readme := filepath.Join(dir, "README.md")
	if err := os.WriteFile(readme, []byte("# Test\n"), 0644); err != nil {
		t.Fatalf("failed to create README: %v", err)
	}
	if err := g.Add("."); err != nil {
		t.Fatalf("failed to stage README: %v", err)
	}
	if err := g.Commit("Initial commit"); err != nil {
		t.Fatalf("failed to create initial commit: %v", err)
	}
}
