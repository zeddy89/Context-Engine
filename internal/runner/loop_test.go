package runner

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/zeddy89/context-engine/internal/features"
	"github.com/zeddy89/context-engine/internal/git"
)

// createTestFeatureList creates a test feature_list.json file.
func createTestFeatureList(t *testing.T, dir string, fl *features.FeatureList) string {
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

// createMockClaude creates a mock claude script that succeeds.
func createMockClaude(t *testing.T, dir string) string {
	t.Helper()

	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(dir, "claude.bat")
		scriptContent = "@echo off\necho Mock claude executed\n"
	} else {
		scriptPath = filepath.Join(dir, "claude")
		scriptContent = "#!/bin/sh\necho 'Mock claude executed'\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	return scriptPath
}

// createMockClaudeWithGoMod creates a mock claude script that also creates a go.mod for testing.
func createMockClaudeWithGoMod(t *testing.T, dir string, projectDir string) string {
	t.Helper()

	var scriptPath string
	var scriptContent string

	goModPath := filepath.Join(projectDir, "go.mod")

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(dir, "claude.bat")
		scriptContent = "@echo off\necho Mock claude executed\necho module test > " + goModPath + "\n"
	} else {
		scriptPath = filepath.Join(dir, "claude")
		scriptContent = "#!/bin/sh\necho 'Mock claude executed'\necho 'module test' > " + goModPath + "\n"
	}

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("failed to create mock script: %v", err)
	}

	return scriptPath
}

// initGitRepo initializes a git repository in the given directory.
func initGitRepo(t *testing.T, dir string) {
	t.Helper()

	g := git.New(dir)
	if err := g.Init(); err != nil {
		t.Fatalf("failed to init git repo: %v", err)
	}

	// Configure git for test environment
	configGitForTest(t, dir)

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

// configGitForTest configures git with test user.
func configGitForTest(t *testing.T, dir string) {
	t.Helper()

	// Use exec.Command directly to set git config
	cmd := exec.Command("git", "-C", dir, "config", "--local", "user.email", "test@example.com")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to set git email: %v", err)
	}

	cmd = exec.Command("git", "-C", dir, "config", "--local", "user.name", "Test User")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to set git name: %v", err)
	}
}

func TestLoopConfigDefaults(t *testing.T) {
	cfg := DefaultLoopConfig("/project", "/project/feature_list.json")

	if cfg.ProjectPath != "/project" {
		t.Errorf("expected project path '/project', got %q", cfg.ProjectPath)
	}
	if cfg.FeatureListPath != "/project/feature_list.json" {
		t.Errorf("expected feature list path '/project/feature_list.json', got %q", cfg.FeatureListPath)
	}
	if cfg.Model != "sonnet" {
		t.Errorf("expected default model 'sonnet', got %q", cfg.Model)
	}
	if cfg.MaxSessions != 0 {
		t.Errorf("expected max sessions 0 (unlimited), got %d", cfg.MaxSessions)
	}
	if cfg.SessionTimeout != 30*time.Minute {
		t.Errorf("expected session timeout 30m, got %v", cfg.SessionTimeout)
	}
}

func TestLoopSessionResultSuccess(t *testing.T) {
	tests := []struct {
		name     string
		result   LoopSessionResult
		expected bool
	}{
		{
			name: "successful session",
			result: LoopSessionResult{
				SessionResult:      &SessionResult{ExitCode: 0},
				VerificationResult: &VerificationResult{FeatureComplete: true, TestResult: &TestResult{Passed: true}},
			},
			expected: true,
		},
		{
			name: "session with error",
			result: LoopSessionResult{
				Error: ErrSessionTimeout,
			},
			expected: false,
		},
		{
			name: "session failed",
			result: LoopSessionResult{
				SessionResult: &SessionResult{ExitCode: 1},
			},
			expected: false,
		},
		{
			name: "verification failed",
			result: LoopSessionResult{
				SessionResult:      &SessionResult{ExitCode: 0},
				VerificationResult: &VerificationResult{FeatureComplete: false, TestResult: &TestResult{Passed: false}},
			},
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

func TestLoopResultSuccess(t *testing.T) {
	tests := []struct {
		name     string
		result   LoopResult
		expected bool
	}{
		{
			name:     "no error",
			result:   LoopResult{},
			expected: true,
		},
		{
			name:     "all features complete",
			result:   LoopResult{Error: ErrAllFeaturesComplete},
			expected: true,
		},
		{
			name:     "max sessions reached",
			result:   LoopResult{Error: ErrMaxSessionsReached},
			expected: false,
		},
		{
			name:     "no implementable features",
			result:   LoopResult{Error: ErrNoImplementableFeatures},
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

// TestLoopComplete tests that the loop completes when all features are done.
func TestLoopComplete(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create mock claude
	claudePath := createMockClaude(t, toolDir)

	// Create feature list with all features completed
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: true},
			{ID: "F002", Name: "Feature 2", Passes: true},
			{ID: "F003", Name: "Feature 3", Passes: true},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create and configure loop
	cfg := DefaultLoopConfig(projectDir, featureListPath)
	cfg.MaxSessions = 10 // Limit to prevent infinite loops in test

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	// Run the loop
	ctx := context.Background()
	result := loop.Run(ctx)

	// Verify loop stopped because all features are complete
	if result.Error != ErrAllFeaturesComplete {
		t.Errorf("expected ErrAllFeaturesComplete, got %v", result.Error)
	}
	if result.Status.StopReason != "all features complete" {
		t.Errorf("expected stop reason 'all features complete', got %q", result.Status.StopReason)
	}
	if !result.Success() {
		t.Error("expected Success() to return true when all features complete")
	}
	if result.Status.SessionsRun != 0 {
		t.Errorf("expected 0 sessions run (all already complete), got %d", result.Status.SessionsRun)
	}
}

// TestLoopMaxSessions tests that the loop stops when max sessions is reached.
func TestLoopMaxSessions(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create mock claude that creates go.mod for test detection
	claudePath := createMockClaudeWithGoMod(t, toolDir, projectDir)

	// Create feature list with multiple features
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false, Dependencies: []string{}, Tests: []string{}},
			{ID: "F002", Name: "Feature 2", Passes: false, Dependencies: []string{}, Tests: []string{}},
			{ID: "F003", Name: "Feature 3", Passes: false, Dependencies: []string{}, Tests: []string{}},
			{ID: "F004", Name: "Feature 4", Passes: false, Dependencies: []string{}, Tests: []string{}},
			{ID: "F005", Name: "Feature 5", Passes: false, Dependencies: []string{}, Tests: []string{}},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create go.mod so tests can be "detected"
	goModPath := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module test\n"), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Create and configure loop with max sessions = 2
	cfg := DefaultLoopConfig(projectDir, featureListPath)
	cfg.MaxSessions = 2
	cfg.SessionTimeout = 5 * time.Second

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	// Run the loop
	ctx := context.Background()
	result := loop.Run(ctx)

	// Verify loop stopped because max sessions reached
	if result.Error != ErrMaxSessionsReached {
		t.Errorf("expected ErrMaxSessionsReached, got %v", result.Error)
	}
	if result.Status.StopReason != "max sessions reached" {
		t.Errorf("expected stop reason 'max sessions reached', got %q", result.Status.StopReason)
	}
	if result.Status.SessionsRun != 2 {
		t.Errorf("expected 2 sessions run, got %d", result.Status.SessionsRun)
	}
	if len(result.Sessions) != 2 {
		t.Errorf("expected 2 session results, got %d", len(result.Sessions))
	}
}

// TestLoopBlocked tests that the loop stops when all remaining features are blocked.
func TestLoopBlocked(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create mock claude
	claudePath := createMockClaude(t, toolDir)

	// Create feature list with blocked features
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: true},                    // Already completed
			{ID: "F002", Name: "Feature 2", Passes: false, Blocked: true},    // Blocked
			{ID: "F003", Name: "Feature 3", Passes: false, Blocked: true},    // Blocked
			{ID: "F004", Name: "Feature 4", Passes: false, NeedsReview: true}, // Needs review (not blocked but skipped)
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create and configure loop
	cfg := DefaultLoopConfig(projectDir, featureListPath)
	cfg.MaxSessions = 10

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	// Run the loop
	ctx := context.Background()
	result := loop.Run(ctx)

	// Verify loop stopped because no implementable features
	// (F001 is done, F002/F003 blocked, F004 needs review)
	if result.Error != ErrNoImplementableFeatures {
		t.Errorf("expected ErrNoImplementableFeatures, got %v", result.Error)
	}
	if result.Status.BlockedFeatures != 2 {
		t.Errorf("expected 2 blocked features, got %d", result.Status.BlockedFeatures)
	}
	if result.Status.NeedsReviewFeatures != 1 {
		t.Errorf("expected 1 needs_review feature, got %d", result.Status.NeedsReviewFeatures)
	}
}

// TestLoopWithAllBlocked tests the specific "all blocked" error.
func TestLoopWithAllBlocked(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create mock claude
	claudePath := createMockClaude(t, toolDir)

	// Create feature list where all remaining features are blocked
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: true},                 // Completed
			{ID: "F002", Name: "Feature 2", Passes: false, Blocked: true}, // Blocked
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create and configure loop
	cfg := DefaultLoopConfig(projectDir, featureListPath)

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	// Run the loop
	ctx := context.Background()
	result := loop.Run(ctx)

	// Verify loop stopped because all remaining features are blocked
	if result.Error != ErrAllFeaturesBlocked {
		t.Errorf("expected ErrAllFeaturesBlocked, got %v", result.Error)
	}
	if result.Status.StopReason != "all remaining features blocked" {
		t.Errorf("expected stop reason 'all remaining features blocked', got %q", result.Status.StopReason)
	}
}

// TestLoopCancellation tests that the loop can be canceled via context.
func TestLoopCancellation(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create a mock claude that takes some time
	var scriptPath string
	var scriptContent string

	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(toolDir, "claude.bat")
		scriptContent = "@echo off\nping -n 2 127.0.0.1 > nul\necho Done\n"
	} else {
		scriptPath = filepath.Join(toolDir, "claude")
		scriptContent = "#!/bin/sh\nsleep 1\necho 'Done'\n"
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
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create and configure loop
	cfg := DefaultLoopConfig(projectDir, featureListPath)

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(scriptPath)

	// Create cancelable context
	ctx, cancel := context.WithCancel(context.Background())

	// Cancel after a short delay
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel()
	}()

	// Run the loop
	result := loop.Run(ctx)

	// Verify loop was canceled
	if result.Error != context.Canceled {
		t.Errorf("expected context.Canceled, got %v", result.Error)
	}
	if result.Status.StopReason != "context canceled" {
		t.Errorf("expected stop reason 'context canceled', got %q", result.Status.StopReason)
	}
}

// TestLoopCallbacks tests that callbacks are called correctly.
func TestLoopCallbacks(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create mock claude
	claudePath := createMockClaudeWithGoMod(t, toolDir, projectDir)

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false, Dependencies: []string{}, Tests: []string{}},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create go.mod
	goModPath := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module test\n"), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Track callbacks
	var sessionStarts []string
	var sessionCompletes int
	var progressUpdates int

	// Create and configure loop
	cfg := DefaultLoopConfig(projectDir, featureListPath)
	cfg.MaxSessions = 1
	cfg.SessionTimeout = 5 * time.Second
	cfg.OnSessionStart = func(f *features.Feature, sessionNum int) {
		sessionStarts = append(sessionStarts, f.ID)
	}
	cfg.OnSessionComplete = func(result *LoopSessionResult) {
		sessionCompletes++
	}
	cfg.OnProgress = func(status *LoopStatus) {
		progressUpdates++
	}

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	// Run the loop
	ctx := context.Background()
	loop.Run(ctx)

	// Verify callbacks were called
	if len(sessionStarts) != 1 {
		t.Errorf("expected 1 session start callback, got %d", len(sessionStarts))
	}
	if sessionStarts[0] != "F001" {
		t.Errorf("expected session start for F001, got %s", sessionStarts[0])
	}
	if sessionCompletes != 1 {
		t.Errorf("expected 1 session complete callback, got %d", sessionCompletes)
	}
	if progressUpdates != 1 {
		t.Errorf("expected 1 progress update callback, got %d", progressUpdates)
	}
}

// TestLoopRunSingle tests running a single session.
func TestLoopRunSingle(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create mock claude
	claudePath := createMockClaudeWithGoMod(t, toolDir, projectDir)

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false, Dependencies: []string{}, Tests: []string{}},
			{ID: "F002", Name: "Feature 2", Passes: false, Dependencies: []string{"F001"}, Tests: []string{}},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create go.mod
	goModPath := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module test\n"), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Create and configure loop
	cfg := DefaultLoopConfig(projectDir, featureListPath)
	cfg.SessionTimeout = 5 * time.Second

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	// Run single session
	ctx := context.Background()
	result := loop.RunSingle(ctx)

	// Verify it ran for F001 (first available feature)
	if result.Feature == nil {
		t.Fatal("expected feature to be set")
	}
	if result.Feature.ID != "F001" {
		t.Errorf("expected feature F001, got %s", result.Feature.ID)
	}
	if result.SessionNumber != 1 {
		t.Errorf("expected session number 1, got %d", result.SessionNumber)
	}
}

// TestLoopRunSingleNoFeatures tests RunSingle when no features are available.
func TestLoopRunSingleNoFeatures(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create mock claude
	claudePath := createMockClaude(t, toolDir)

	// Create feature list with all features completed
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: true},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create and configure loop
	cfg := DefaultLoopConfig(projectDir, featureListPath)

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	// Run single session
	ctx := context.Background()
	result := loop.RunSingle(ctx)

	// Verify it returns error for no features
	if result.Error != ErrAllFeaturesComplete {
		t.Errorf("expected ErrAllFeaturesComplete, got %v", result.Error)
	}
}

// TestLoopRunFeature tests running a specific feature by ID.
func TestLoopRunFeature(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create mock claude
	claudePath := createMockClaudeWithGoMod(t, toolDir, projectDir)

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: true, Dependencies: []string{}, Tests: []string{}},
			{ID: "F002", Name: "Feature 2", Passes: false, Dependencies: []string{"F001"}, Tests: []string{}},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create go.mod
	goModPath := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module test\n"), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Create and configure loop
	cfg := DefaultLoopConfig(projectDir, featureListPath)
	cfg.SessionTimeout = 5 * time.Second

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	// Run specific feature
	ctx := context.Background()
	result := loop.RunFeature(ctx, "F002")

	// Verify it ran for F002
	if result.Feature == nil {
		t.Fatal("expected feature to be set")
	}
	if result.Feature.ID != "F002" {
		t.Errorf("expected feature F002, got %s", result.Feature.ID)
	}
}

// TestLoopRunFeatureNotFound tests running a nonexistent feature.
func TestLoopRunFeatureNotFound(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create mock claude
	claudePath := createMockClaude(t, toolDir)

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create and configure loop
	cfg := DefaultLoopConfig(projectDir, featureListPath)

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	// Run nonexistent feature
	ctx := context.Background()
	result := loop.RunFeature(ctx, "F999")

	// Verify error
	if result.Error == nil {
		t.Error("expected error for nonexistent feature")
	}
}

// TestLoopRunFeatureBlocked tests running a blocked feature.
func TestLoopRunFeatureBlocked(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create mock claude
	claudePath := createMockClaude(t, toolDir)

	// Create feature list with blocked feature
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false, Blocked: true},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create and configure loop
	cfg := DefaultLoopConfig(projectDir, featureListPath)

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	// Run blocked feature
	ctx := context.Background()
	result := loop.RunFeature(ctx, "F001")

	// Verify error
	if result.Error == nil {
		t.Error("expected error for blocked feature")
	}
}

// TestLoopSkipNeedsReview tests the SkipNeedsReview option.
func TestLoopSkipNeedsReview(t *testing.T) {
	// Create temp directories
	projectDir := t.TempDir()
	toolDir := t.TempDir()

	// Create mock claude
	claudePath := createMockClaudeWithGoMod(t, toolDir, projectDir)

	// Create feature list with needs_review feature
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false, NeedsReview: true, Dependencies: []string{}, Tests: []string{}},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create go.mod
	goModPath := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module test\n"), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Test without SkipNeedsReview - should not run the feature
	cfg := DefaultLoopConfig(projectDir, featureListPath)
	cfg.SkipNeedsReview = false
	cfg.MaxSessions = 1

	loop := NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	ctx := context.Background()
	result := loop.Run(ctx)

	if result.Status.SessionsRun != 0 {
		t.Errorf("expected 0 sessions without SkipNeedsReview, got %d", result.Status.SessionsRun)
	}

	// Test with SkipNeedsReview - should run the feature
	cfg.SkipNeedsReview = true
	loop = NewLoop(cfg)
	loop.runner = NewRunnerWithPath(claudePath)

	result = loop.Run(ctx)

	if result.Status.SessionsRun != 1 {
		t.Errorf("expected 1 session with SkipNeedsReview, got %d", result.Status.SessionsRun)
	}
}

// TestNewLoopWithRunner tests creating a loop with a custom runner.
func TestNewLoopWithRunner(t *testing.T) {
	cfg := DefaultLoopConfig("/project", "/project/feature_list.json")
	runner := NewRunnerWithPath("/custom/claude")
	gitOps := git.New("/project")

	loop := NewLoopWithRunner(cfg, runner, gitOps)

	if loop.runner != runner {
		t.Error("expected custom runner to be used")
	}
	if loop.gitOps != gitOps {
		t.Error("expected custom git ops to be used")
	}
}

// TestLoopStatus tests the LoopStatus struct.
func TestLoopStatus(t *testing.T) {
	status := &LoopStatus{
		SessionsRun:         5,
		SessionsSuccessful:  3,
		SessionsFailed:      2,
		FeaturesCompleted:   3,
		RemainingFeatures:   7,
		BlockedFeatures:     2,
		NeedsReviewFeatures: 1,
		TotalDuration:       10 * time.Minute,
		LastFeatureID:       "F005",
		StopReason:          "max sessions reached",
	}

	if status.SessionsRun != 5 {
		t.Errorf("expected 5 sessions run, got %d", status.SessionsRun)
	}
	if status.SessionsSuccessful != 3 {
		t.Errorf("expected 3 successful sessions, got %d", status.SessionsSuccessful)
	}
	if status.SessionsFailed != 2 {
		t.Errorf("expected 2 failed sessions, got %d", status.SessionsFailed)
	}
}
