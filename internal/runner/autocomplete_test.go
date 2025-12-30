package runner

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zeddy89/context-engine/internal/features"
	"github.com/zeddy89/context-engine/internal/git"
)

// TestAutoComplete tests that auto-completion works when tests pass but feature not marked complete.
func TestAutoComplete(t *testing.T) {
	// Create temp directory
	projectDir := t.TempDir()

	// Create feature list with a feature that has NOT been marked complete
	fl := &features.FeatureList{
		Features: []features.Feature{
			{
				ID:           "F001",
				Name:         "Feature 1",
				Description:  "Test feature",
				Passes:       false, // Not yet marked complete
				NeedsReview:  false,
				Blocked:      false,
				Dependencies: []string{},
				Tests:        []string{"TestSomething"},
			},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create a go.mod so language detection works
	goModPath := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module testproject\n\ngo 1.22\n"), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Create a passing test file
	testFile := filepath.Join(projectDir, "main_test.go")
	testContent := `package main

import "testing"

func TestSomething(t *testing.T) {
	// This test passes
}
`
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create AutoCompleter
	ac := NewAutoCompleter(projectDir, featureListPath)

	// Run auto-complete check
	ctx := context.Background()
	result := ac.Check(ctx, "F001")

	// Verify auto-completion occurred
	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}
	if !result.TestsPassed {
		t.Error("expected tests to pass")
	}
	if !result.AutoCompleted {
		t.Error("expected feature to be auto-completed")
	}
	if result.AlreadyComplete {
		t.Error("expected AlreadyComplete to be false")
	}
	if result.SkippedDueToQA {
		t.Error("expected SkippedDueToQA to be false")
	}
	if !result.CommitCreated {
		t.Error("expected commit to be created")
	}
	if !strings.Contains(result.CommitMessage, "auto-completed by harness") {
		t.Errorf("expected commit message to contain 'auto-completed by harness', got %q", result.CommitMessage)
	}

	// Verify feature_list.json was updated
	updatedFL, err := features.ParseFeatureList(featureListPath)
	if err != nil {
		t.Fatalf("failed to parse updated feature list: %v", err)
	}
	feature := updatedFL.GetFeatureByID("F001")
	if feature == nil {
		t.Fatal("feature F001 not found in updated list")
	}
	if !feature.Passes {
		t.Error("expected feature.Passes to be true after auto-complete")
	}

	// Verify git commit was created
	g := git.New(projectDir)
	log, err := g.Log(1)
	if err != nil {
		t.Fatalf("failed to get git log: %v", err)
	}
	if !strings.Contains(log, "session: completed F001") {
		t.Errorf("expected git log to contain completion commit, got %q", log)
	}
}

// TestNoAutoCompleteQA tests that features with needs_review=true are NOT auto-completed.
func TestNoAutoCompleteQA(t *testing.T) {
	// Create temp directory
	projectDir := t.TempDir()

	// Create feature list with a QA feature (needs_review=true)
	fl := &features.FeatureList{
		Features: []features.Feature{
			{
				ID:           "F001",
				Name:         "QA Feature",
				Description:  "Feature requiring manual QA review",
				Passes:       false,
				NeedsReview:  true, // QA feature - should NOT be auto-completed
				Blocked:      false,
				Dependencies: []string{},
				Tests:        []string{"TestSomething"},
			},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create a go.mod so language detection works
	goModPath := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module testproject\n\ngo 1.22\n"), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Create a passing test file
	testFile := filepath.Join(projectDir, "main_test.go")
	testContent := `package main

import "testing"

func TestSomething(t *testing.T) {
	// This test passes
}
`
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create AutoCompleter
	ac := NewAutoCompleter(projectDir, featureListPath)

	// Run auto-complete check
	ctx := context.Background()
	result := ac.Check(ctx, "F001")

	// Verify auto-completion did NOT occur due to QA
	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}
	if result.AutoCompleted {
		t.Error("expected feature to NOT be auto-completed (QA feature)")
	}
	if !result.SkippedDueToQA {
		t.Error("expected SkippedDueToQA to be true")
	}
	if result.CommitCreated {
		t.Error("expected no commit for QA feature")
	}
	// TestsPassed should be false because we skip before running tests
	if result.TestsPassed {
		t.Error("expected TestsPassed to be false (tests not run for QA features)")
	}

	// Verify feature_list.json was NOT updated
	updatedFL, err := features.ParseFeatureList(featureListPath)
	if err != nil {
		t.Fatalf("failed to parse updated feature list: %v", err)
	}
	feature := updatedFL.GetFeatureByID("F001")
	if feature == nil {
		t.Fatal("feature F001 not found in updated list")
	}
	if feature.Passes {
		t.Error("expected feature.Passes to still be false for QA feature")
	}
}

// TestAutoCompleteAlreadyComplete tests that already-complete features are detected.
func TestAutoCompleteAlreadyComplete(t *testing.T) {
	// Create temp directory
	projectDir := t.TempDir()

	// Create feature list with a feature that is already complete
	fl := &features.FeatureList{
		Features: []features.Feature{
			{
				ID:           "F001",
				Name:         "Feature 1",
				Description:  "Test feature",
				Passes:       true, // Already complete
				NeedsReview:  false,
				Blocked:      false,
				Dependencies: []string{},
				Tests:        []string{"TestSomething"},
			},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create AutoCompleter
	ac := NewAutoCompleter(projectDir, featureListPath)

	// Run auto-complete check
	ctx := context.Background()
	result := ac.Check(ctx, "F001")

	// Verify it detected already complete
	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}
	if !result.AlreadyComplete {
		t.Error("expected AlreadyComplete to be true")
	}
	if result.AutoCompleted {
		t.Error("expected AutoCompleted to be false for already complete feature")
	}
	if result.CommitCreated {
		t.Error("expected no commit for already complete feature")
	}
}

// TestAutoCompleteTestsFail tests that features are NOT auto-completed when tests fail.
func TestAutoCompleteTestsFail(t *testing.T) {
	// Create temp directory
	projectDir := t.TempDir()

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{
				ID:           "F001",
				Name:         "Feature 1",
				Passes:       false,
				NeedsReview:  false,
				Dependencies: []string{},
				Tests:        []string{"TestFailing"},
			},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create a go.mod so language detection works
	goModPath := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module testproject\n\ngo 1.22\n"), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Create a failing test file
	testFile := filepath.Join(projectDir, "main_test.go")
	testContent := `package main

import "testing"

func TestFailing(t *testing.T) {
	t.Error("This test fails")
}
`
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create AutoCompleter
	ac := NewAutoCompleter(projectDir, featureListPath)

	// Run auto-complete check
	ctx := context.Background()
	result := ac.Check(ctx, "F001")

	// Verify auto-completion did NOT occur
	if result.AutoCompleted {
		t.Error("expected feature to NOT be auto-completed (tests failed)")
	}
	if result.TestsPassed {
		t.Error("expected TestsPassed to be false")
	}
	if result.CommitCreated {
		t.Error("expected no commit when tests fail")
	}

	// Verify feature_list.json was NOT updated
	updatedFL, err := features.ParseFeatureList(featureListPath)
	if err != nil {
		t.Fatalf("failed to parse updated feature list: %v", err)
	}
	feature := updatedFL.GetFeatureByID("F001")
	if feature == nil {
		t.Fatal("feature F001 not found in updated list")
	}
	if feature.Passes {
		t.Error("expected feature.Passes to still be false")
	}
}

// TestAutoCompleteFeatureNotFound tests handling of non-existent feature ID.
func TestAutoCompleteFeatureNotFound(t *testing.T) {
	// Create temp directory
	projectDir := t.TempDir()

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Create AutoCompleter
	ac := NewAutoCompleter(projectDir, featureListPath)

	// Run auto-complete check for non-existent feature
	ctx := context.Background()
	result := ac.Check(ctx, "F999")

	// Verify error
	if result.Error == nil {
		t.Error("expected error for non-existent feature")
	}
	if !strings.Contains(result.Error.Error(), "not found") {
		t.Errorf("expected 'not found' error, got %v", result.Error)
	}
}

// TestAutoCompleteWithTestResult tests auto-completion with pre-run test result.
func TestAutoCompleteWithTestResult(t *testing.T) {
	// Create temp directory
	projectDir := t.TempDir()

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{
				ID:           "F001",
				Name:         "Feature 1",
				Passes:       false,
				NeedsReview:  false,
				Dependencies: []string{},
				Tests:        []string{},
			},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create AutoCompleter
	ac := NewAutoCompleter(projectDir, featureListPath)

	// Create a passing test result
	testResult := &TestResult{
		Passed:      true,
		TotalTests:  5,
		PassedTests: 5,
	}

	// Run auto-complete check with pre-existing test result
	result := ac.CheckWithTestResult("F001", testResult)

	// Verify auto-completion occurred
	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}
	if !result.AutoCompleted {
		t.Error("expected feature to be auto-completed")
	}
	if !result.TestsPassed {
		t.Error("expected TestsPassed to be true")
	}
	if !result.CommitCreated {
		t.Error("expected commit to be created")
	}
}

// TestAutoCompleteWithTestResultFailing tests that failing pre-run test result prevents auto-complete.
func TestAutoCompleteWithTestResultFailing(t *testing.T) {
	// Create temp directory
	projectDir := t.TempDir()

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{
				ID:          "F001",
				Name:        "Feature 1",
				Passes:      false,
				NeedsReview: false,
			},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create AutoCompleter
	ac := NewAutoCompleter(projectDir, featureListPath)

	// Create a failing test result
	testResult := &TestResult{
		Passed:      false,
		TotalTests:  5,
		PassedTests: 3,
		FailedTests: 2,
	}

	// Run auto-complete check with pre-existing test result
	result := ac.CheckWithTestResult("F001", testResult)

	// Verify auto-completion did NOT occur
	if result.AutoCompleted {
		t.Error("expected feature to NOT be auto-completed (tests failed)")
	}
	if result.TestsPassed {
		t.Error("expected TestsPassed to be false")
	}
	if result.CommitCreated {
		t.Error("expected no commit when tests fail")
	}
}

// TestShouldAutoComplete tests the ShouldAutoComplete helper function.
func TestShouldAutoComplete(t *testing.T) {
	tests := []struct {
		name     string
		feature  features.Feature
		expected bool
	}{
		{
			name: "normal incomplete feature",
			feature: features.Feature{
				ID:          "F001",
				Passes:      false,
				NeedsReview: false,
				Blocked:     false,
			},
			expected: true,
		},
		{
			name: "already complete",
			feature: features.Feature{
				ID:          "F001",
				Passes:      true,
				NeedsReview: false,
				Blocked:     false,
			},
			expected: false,
		},
		{
			name: "needs QA review",
			feature: features.Feature{
				ID:          "F001",
				Passes:      false,
				NeedsReview: true,
				Blocked:     false,
			},
			expected: false,
		},
		{
			name: "blocked",
			feature: features.Feature{
				ID:          "F001",
				Passes:      false,
				NeedsReview: false,
				Blocked:     true,
			},
			expected: false,
		},
		{
			name: "blocked and needs review",
			feature: features.Feature{
				ID:          "F001",
				Passes:      false,
				NeedsReview: true,
				Blocked:     true,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ShouldAutoComplete(&tt.feature)
			if result != tt.expected {
				t.Errorf("ShouldAutoComplete() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

// TestNewAutoCompleterWithGit tests creating AutoCompleter with custom git.
func TestNewAutoCompleterWithGit(t *testing.T) {
	projectDir := t.TempDir()
	featureListPath := filepath.Join(projectDir, "feature_list.json")
	gitOps := git.New(projectDir)

	ac := NewAutoCompleterWithGit(projectDir, featureListPath, gitOps)

	if ac.projectPath != projectDir {
		t.Errorf("expected projectPath %q, got %q", projectDir, ac.projectPath)
	}
	if ac.featureListPath != featureListPath {
		t.Errorf("expected featureListPath %q, got %q", featureListPath, ac.featureListPath)
	}
	if ac.gitOps != gitOps {
		t.Error("expected custom gitOps to be used")
	}
}

// TestAutoCompleteInvalidFeatureList tests handling of invalid feature list path.
func TestAutoCompleteInvalidFeatureList(t *testing.T) {
	// Create temp directory
	projectDir := t.TempDir()
	featureListPath := filepath.Join(projectDir, "nonexistent.json")

	// Create AutoCompleter with non-existent feature list
	ac := NewAutoCompleter(projectDir, featureListPath)

	// Run auto-complete check
	ctx := context.Background()
	result := ac.Check(ctx, "F001")

	// Verify error
	if result.Error == nil {
		t.Error("expected error for non-existent feature list")
	}
}

// TestAutoCompleteGitCommitMessage tests the commit message format.
func TestAutoCompleteGitCommitMessage(t *testing.T) {
	// Create temp directory
	projectDir := t.TempDir()

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{
				ID:          "F042",
				Name:        "Feature 42",
				Passes:      false,
				NeedsReview: false,
			},
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create a go.mod
	goModPath := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module testproject\n\ngo 1.22\n"), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Create a passing test
	testFile := filepath.Join(projectDir, "main_test.go")
	testContent := `package main

import "testing"

func TestPass(t *testing.T) {}
`
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create AutoCompleter
	ac := NewAutoCompleter(projectDir, featureListPath)

	// Run auto-complete check
	ctx := context.Background()
	result := ac.Check(ctx, "F042")

	// Verify commit message format
	expectedPrefix := "session: completed F042"
	expectedSuffix := "(auto-completed by harness)"
	if !strings.HasPrefix(result.CommitMessage, expectedPrefix) {
		t.Errorf("commit message should start with %q, got %q", expectedPrefix, result.CommitMessage)
	}
	if !strings.HasSuffix(result.CommitMessage, expectedSuffix) {
		t.Errorf("commit message should end with %q, got %q", expectedSuffix, result.CommitMessage)
	}

	// Verify git log contains the message
	cmd := exec.Command("git", "-C", projectDir, "log", "-1", "--format=%s")
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("failed to get git log: %v", err)
	}
	commitMsg := strings.TrimSpace(string(output))
	if commitMsg != result.CommitMessage {
		t.Errorf("git log commit message mismatch: expected %q, got %q", result.CommitMessage, commitMsg)
	}
}

// TestAutoCompleteMultipleFeatures tests auto-completing different features.
func TestAutoCompleteMultipleFeatures(t *testing.T) {
	// Create temp directory
	projectDir := t.TempDir()

	// Create feature list with multiple features
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false, NeedsReview: false},
			{ID: "F002", Name: "Feature 2", Passes: false, NeedsReview: false},
			{ID: "F003", Name: "Feature 3", Passes: true, NeedsReview: false}, // Already complete
		},
	}
	featureListPath := createTestFeatureList(t, projectDir, fl)

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create a go.mod
	goModPath := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module testproject\n\ngo 1.22\n"), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Create a passing test
	testFile := filepath.Join(projectDir, "main_test.go")
	testContent := `package main

import "testing"

func TestPass(t *testing.T) {}
`
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create AutoCompleter
	ac := NewAutoCompleter(projectDir, featureListPath)
	ctx := context.Background()

	// Auto-complete F001
	result1 := ac.Check(ctx, "F001")
	if !result1.AutoCompleted {
		t.Error("expected F001 to be auto-completed")
	}

	// Auto-complete F002
	result2 := ac.Check(ctx, "F002")
	if !result2.AutoCompleted {
		t.Error("expected F002 to be auto-completed")
	}

	// Check F003 (already complete)
	result3 := ac.Check(ctx, "F003")
	if result3.AutoCompleted {
		t.Error("expected F003 to NOT be auto-completed (already complete)")
	}
	if !result3.AlreadyComplete {
		t.Error("expected F003 AlreadyComplete to be true")
	}

	// Verify feature list has all features marked correctly
	updatedFL, err := features.ParseFeatureList(featureListPath)
	if err != nil {
		t.Fatalf("failed to parse updated feature list: %v", err)
	}

	for _, id := range []string{"F001", "F002", "F003"} {
		f := updatedFL.GetFeatureByID(id)
		if f == nil {
			t.Fatalf("feature %s not found", id)
		}
		if !f.Passes {
			t.Errorf("expected feature %s to have Passes=true", id)
		}
	}
}

// TestAutoCompletePreservesOtherFields tests that auto-complete preserves other feature fields.
func TestAutoCompletePreservesOtherFields(t *testing.T) {
	// Create temp directory
	projectDir := t.TempDir()

	// Create feature list with various fields set
	fl := &features.FeatureList{
		Features: []features.Feature{
			{
				ID:           "F001",
				Name:         "Complex Feature",
				Description:  "A complex feature with many fields",
				Category:     "core",
				Complexity:   features.ComplexityHigh,
				Dependencies: []string{"F000"},
				Tests:        []string{"TestA", "TestB"},
				Passes:       false,
				NeedsReview:  false,
				Blocked:      false,
				Priority:     5,
			},
		},
		Metadata: features.Metadata{
			ProjectName: "test-project",
			Version:     "1.0.0",
			Language:    "go",
			Description: "Test project",
		},
	}

	// Write the feature list manually to preserve exact structure
	featureListPath := filepath.Join(projectDir, "feature_list.json")
	data, err := json.MarshalIndent(fl, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal feature list: %v", err)
	}
	if err := os.WriteFile(featureListPath, data, 0644); err != nil {
		t.Fatalf("failed to write feature list: %v", err)
	}

	// Initialize git repo
	initGitRepo(t, projectDir)

	// Create a go.mod
	goModPath := filepath.Join(projectDir, "go.mod")
	if err := os.WriteFile(goModPath, []byte("module testproject\n\ngo 1.22\n"), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Create a passing test
	testFile := filepath.Join(projectDir, "main_test.go")
	testContent := `package main

import "testing"

func TestA(t *testing.T) {}
func TestB(t *testing.T) {}
`
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create AutoCompleter and run
	ac := NewAutoCompleter(projectDir, featureListPath)
	ctx := context.Background()
	result := ac.Check(ctx, "F001")

	if !result.AutoCompleted {
		t.Fatalf("expected auto-completion, got error: %v", result.Error)
	}

	// Verify all fields are preserved
	updatedFL, err := features.ParseFeatureList(featureListPath)
	if err != nil {
		t.Fatalf("failed to parse updated feature list: %v", err)
	}

	f := updatedFL.GetFeatureByID("F001")
	if f == nil {
		t.Fatal("feature F001 not found")
	}

	// Verify Passes changed
	if !f.Passes {
		t.Error("expected Passes to be true")
	}

	// Verify other fields preserved
	if f.Name != "Complex Feature" {
		t.Errorf("Name changed: expected 'Complex Feature', got %q", f.Name)
	}
	if f.Description != "A complex feature with many fields" {
		t.Errorf("Description changed: expected 'A complex feature with many fields', got %q", f.Description)
	}
	if f.Category != "core" {
		t.Errorf("Category changed: expected 'core', got %q", f.Category)
	}
	if f.Complexity != features.ComplexityHigh {
		t.Errorf("Complexity changed: expected 'high', got %q", f.Complexity)
	}
	if len(f.Dependencies) != 1 || f.Dependencies[0] != "F000" {
		t.Errorf("Dependencies changed: expected ['F000'], got %v", f.Dependencies)
	}
	if len(f.Tests) != 2 {
		t.Errorf("Tests changed: expected 2 tests, got %d", len(f.Tests))
	}
	if f.Priority != 5 {
		t.Errorf("Priority changed: expected 5, got %d", f.Priority)
	}

	// Verify metadata preserved
	if updatedFL.Metadata.ProjectName != "test-project" {
		t.Errorf("Metadata.ProjectName changed: expected 'test-project', got %q", updatedFL.Metadata.ProjectName)
	}
}
