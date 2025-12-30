// Package runner provides session execution and prompt building for Claude Code.
package runner

import (
	"context"
	"fmt"

	"github.com/zeddy89/context-engine/internal/features"
	"github.com/zeddy89/context-engine/internal/git"
)

// AutoCompleteResult holds the result of an auto-complete check.
type AutoCompleteResult struct {
	// FeatureID is the ID of the feature being checked.
	FeatureID string

	// AutoCompleted indicates if the feature was auto-completed.
	AutoCompleted bool

	// AlreadyComplete indicates if the feature was already marked complete.
	AlreadyComplete bool

	// TestsPassed indicates if the tests passed.
	TestsPassed bool

	// SkippedDueToQA indicates the feature was skipped because it needs QA review.
	SkippedDueToQA bool

	// CommitCreated indicates if a completion commit was created.
	CommitCreated bool

	// CommitMessage is the commit message used (if committed).
	CommitMessage string

	// Error contains any error that occurred.
	Error error
}

// AutoCompleter handles automatic feature completion detection.
type AutoCompleter struct {
	// projectPath is the path to the project directory.
	projectPath string

	// featureListPath is the path to the feature_list.json file.
	featureListPath string

	// gitOps provides git operations.
	gitOps *git.Git
}

// NewAutoCompleter creates a new AutoCompleter.
func NewAutoCompleter(projectPath, featureListPath string) *AutoCompleter {
	return &AutoCompleter{
		projectPath:     projectPath,
		featureListPath: featureListPath,
		gitOps:          git.New(projectPath),
	}
}

// NewAutoCompleterWithGit creates an AutoCompleter with a custom git instance (for testing).
func NewAutoCompleterWithGit(projectPath, featureListPath string, gitOps *git.Git) *AutoCompleter {
	return &AutoCompleter{
		projectPath:     projectPath,
		featureListPath: featureListPath,
		gitOps:          gitOps,
	}
}

// Check detects if a feature should be auto-completed and performs the completion.
// A feature is auto-completed when:
// - Tests pass
// - The feature is not already marked as passes=true
// - The feature does not have needs_review=true (QA features skip auto-complete)
func (ac *AutoCompleter) Check(ctx context.Context, featureID string) *AutoCompleteResult {
	result := &AutoCompleteResult{
		FeatureID: featureID,
	}

	// Load feature list
	fl, err := features.ParseFeatureList(ac.featureListPath)
	if err != nil {
		result.Error = fmt.Errorf("loading feature list: %w", err)
		return result
	}

	// Find the feature
	feature := fl.GetFeatureByID(featureID)
	if feature == nil {
		result.Error = fmt.Errorf("feature %s not found", featureID)
		return result
	}

	// Check if already complete
	if feature.Passes {
		result.AlreadyComplete = true
		return result
	}

	// Check if feature needs QA review - skip auto-complete for these
	if feature.NeedsReview {
		result.SkippedDueToQA = true
		return result
	}

	// Run tests to check if they pass
	verifier := NewVerifier(ac.projectPath)
	testResult := verifier.RunTests(ctx)

	result.TestsPassed = testResult.Passed

	// If tests don't pass, don't auto-complete
	if !testResult.Passed {
		return result
	}

	// Tests passed and feature not marked complete - auto-complete it
	feature.Passes = true
	fl.UpdateFeature(*feature)

	// Save feature list
	if err := features.SaveFeatureList(fl, ac.featureListPath); err != nil {
		result.Error = fmt.Errorf("saving feature list: %w", err)
		return result
	}

	// Commit the auto-completion
	commitMsg := fmt.Sprintf("session: completed %s (auto-completed by harness)", featureID)
	if err := ac.commitChanges(commitMsg); err != nil {
		result.Error = fmt.Errorf("committing changes: %w", err)
		return result
	}

	result.AutoCompleted = true
	result.CommitCreated = true
	result.CommitMessage = commitMsg

	return result
}

// CheckWithTestResult checks for auto-completion using an existing test result.
// This is useful when tests have already been run and you don't want to re-run them.
func (ac *AutoCompleter) CheckWithTestResult(featureID string, testResult *TestResult) *AutoCompleteResult {
	result := &AutoCompleteResult{
		FeatureID:   featureID,
		TestsPassed: testResult != nil && testResult.Passed,
	}

	// Load feature list
	fl, err := features.ParseFeatureList(ac.featureListPath)
	if err != nil {
		result.Error = fmt.Errorf("loading feature list: %w", err)
		return result
	}

	// Find the feature
	feature := fl.GetFeatureByID(featureID)
	if feature == nil {
		result.Error = fmt.Errorf("feature %s not found", featureID)
		return result
	}

	// Check if already complete
	if feature.Passes {
		result.AlreadyComplete = true
		return result
	}

	// Check if feature needs QA review - skip auto-complete for these
	if feature.NeedsReview {
		result.SkippedDueToQA = true
		return result
	}

	// If tests don't pass, don't auto-complete
	if !result.TestsPassed {
		return result
	}

	// Tests passed and feature not marked complete - auto-complete it
	feature.Passes = true
	fl.UpdateFeature(*feature)

	// Save feature list
	if err := features.SaveFeatureList(fl, ac.featureListPath); err != nil {
		result.Error = fmt.Errorf("saving feature list: %w", err)
		return result
	}

	// Commit the auto-completion
	commitMsg := fmt.Sprintf("session: completed %s (auto-completed by harness)", featureID)
	if err := ac.commitChanges(commitMsg); err != nil {
		result.Error = fmt.Errorf("committing changes: %w", err)
		return result
	}

	result.AutoCompleted = true
	result.CommitCreated = true
	result.CommitMessage = commitMsg

	return result
}

// commitChanges stages all changes and commits with the given message.
func (ac *AutoCompleter) commitChanges(message string) error {
	// Stage all changes
	if err := ac.gitOps.Add("."); err != nil {
		return fmt.Errorf("staging changes: %w", err)
	}

	// Commit
	if err := ac.gitOps.Commit(message); err != nil {
		return fmt.Errorf("creating commit: %w", err)
	}

	return nil
}

// ShouldAutoComplete returns true if a feature should be auto-completed based on
// the current state. This is a lightweight check that doesn't run tests.
func ShouldAutoComplete(feature *features.Feature) bool {
	// Already complete - no auto-complete needed
	if feature.Passes {
		return false
	}

	// Needs QA review - skip auto-complete
	if feature.NeedsReview {
		return false
	}

	// Blocked features shouldn't be auto-completed
	if feature.Blocked {
		return false
	}

	return true
}
