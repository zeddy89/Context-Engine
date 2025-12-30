// Package runner provides session execution and prompt building for Claude Code.
package runner

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zeddy89/context-engine/internal/features"
	"github.com/zeddy89/context-engine/internal/git"
)

// Loop execution errors.
var (
	ErrNoImplementableFeatures = errors.New("no implementable features found")
	ErrMaxSessionsReached      = errors.New("maximum sessions reached")
	ErrAllFeaturesComplete     = errors.New("all features are complete")
	ErrAllFeaturesBlocked      = errors.New("all remaining features are blocked")
)

// LoopConfig configures the autonomous loop runner.
type LoopConfig struct {
	// ProjectPath is the path to the project directory.
	ProjectPath string

	// FeatureListPath is the path to the feature_list.json file.
	FeatureListPath string

	// Model is the Claude model to use (e.g., "sonnet", "opus").
	Model string

	// MaxSessions is the maximum number of sessions to run.
	// 0 means no limit.
	MaxSessions int

	// SessionTimeout is the maximum duration for each session.
	SessionTimeout time.Duration

	// SkipNeedsReview includes features with needs_review=true in selection.
	SkipNeedsReview bool

	// OnSessionStart is called before each session starts.
	// The callback receives the feature being implemented.
	OnSessionStart func(f *features.Feature, sessionNum int)

	// OnSessionComplete is called after each session completes.
	// The callback receives the result of the session.
	OnSessionComplete func(result *LoopSessionResult)

	// OnProgress is called after each loop iteration with current status.
	OnProgress func(status *LoopStatus)
}

// DefaultLoopConfig returns a LoopConfig with sensible defaults.
func DefaultLoopConfig(projectPath, featureListPath string) LoopConfig {
	return LoopConfig{
		ProjectPath:     projectPath,
		FeatureListPath: featureListPath,
		Model:           "sonnet",
		MaxSessions:     0, // No limit
		SessionTimeout:  30 * time.Minute,
		SkipNeedsReview: false,
	}
}

// LoopSessionResult contains the result of a single session in the loop.
type LoopSessionResult struct {
	// Feature is the feature that was being implemented.
	Feature *features.Feature

	// SessionNumber is the 1-based session number.
	SessionNumber int

	// SessionResult contains the session execution result.
	SessionResult *SessionResult

	// VerificationResult contains the post-session verification result.
	VerificationResult *VerificationResult

	// Committed indicates if the changes were committed.
	Committed bool

	// CommitMessage is the commit message used (if committed).
	CommitMessage string

	// Error contains any error that occurred.
	Error error
}

// Success returns true if the session completed successfully.
func (r *LoopSessionResult) Success() bool {
	return r.Error == nil &&
		r.SessionResult != nil &&
		r.SessionResult.Success() &&
		r.VerificationResult != nil &&
		r.VerificationResult.Success()
}

// LoopStatus contains the current status of the loop.
type LoopStatus struct {
	// SessionsRun is the number of sessions that have been run.
	SessionsRun int

	// SessionsSuccessful is the number of sessions that succeeded.
	SessionsSuccessful int

	// SessionsFailed is the number of sessions that failed.
	SessionsFailed int

	// FeaturesCompleted is the number of features completed in this loop.
	FeaturesCompleted int

	// RemainingFeatures is the number of features remaining.
	RemainingFeatures int

	// BlockedFeatures is the number of blocked features.
	BlockedFeatures int

	// NeedsReviewFeatures is the number of features needing review.
	NeedsReviewFeatures int

	// TotalDuration is the total time spent running sessions.
	TotalDuration time.Duration

	// LastFeatureID is the ID of the last feature attempted.
	LastFeatureID string

	// StopReason indicates why the loop stopped.
	StopReason string
}

// LoopResult contains the final result of the loop execution.
type LoopResult struct {
	// Status contains the final loop status.
	Status *LoopStatus

	// Sessions contains results from all sessions run.
	Sessions []*LoopSessionResult

	// Error contains the error that caused the loop to stop, if any.
	Error error
}

// Success returns true if the loop completed successfully (all features done).
func (r *LoopResult) Success() bool {
	return r.Error == nil || errors.Is(r.Error, ErrAllFeaturesComplete)
}

// Loop runs the autonomous feature implementation loop.
type Loop struct {
	config         LoopConfig
	runner         *Runner
	builder        *PromptBuilder
	gitOps         *git.Git
	failureTracker *FailureTracker
}

// NewLoop creates a new Loop with the given configuration.
func NewLoop(cfg LoopConfig) *Loop {
	return &Loop{
		config:         cfg,
		runner:         NewRunner(),
		builder:        NewPromptBuilder("", cfg.ProjectPath, ""),
		gitOps:         git.New(cfg.ProjectPath),
		failureTracker: NewFailureTracker(cfg.ProjectPath),
	}
}

// NewLoopWithRunner creates a Loop with a custom runner (for testing).
func NewLoopWithRunner(cfg LoopConfig, runner *Runner, gitOps *git.Git) *Loop {
	return &Loop{
		config:         cfg,
		runner:         runner,
		builder:        NewPromptBuilder("", cfg.ProjectPath, ""),
		gitOps:         gitOps,
		failureTracker: NewFailureTracker(cfg.ProjectPath),
	}
}

// NewLoopWithFailureTracker creates a Loop with a custom failure tracker (for testing).
func NewLoopWithFailureTracker(cfg LoopConfig, runner *Runner, gitOps *git.Git, tracker *FailureTracker) *Loop {
	return &Loop{
		config:         cfg,
		runner:         runner,
		builder:        NewPromptBuilder("", cfg.ProjectPath, ""),
		gitOps:         gitOps,
		failureTracker: tracker,
	}
}

// Run executes the autonomous loop.
// It continues until all features are complete, max sessions reached, or an error occurs.
func (l *Loop) Run(ctx context.Context) *LoopResult {
	result := &LoopResult{
		Status:   &LoopStatus{},
		Sessions: []*LoopSessionResult{},
	}

	startTime := time.Now()

	for {
		// Check context cancellation
		if ctx.Err() != nil {
			result.Error = ctx.Err()
			result.Status.StopReason = "context canceled"
			break
		}

		// Check max sessions
		if l.config.MaxSessions > 0 && result.Status.SessionsRun >= l.config.MaxSessions {
			result.Error = ErrMaxSessionsReached
			result.Status.StopReason = "max sessions reached"
			break
		}

		// Load feature list
		fl, err := features.ParseFeatureList(l.config.FeatureListPath)
		if err != nil {
			result.Error = fmt.Errorf("loading feature list: %w", err)
			result.Status.StopReason = "failed to load feature list"
			break
		}

		// Update status from feature list
		status := fl.Status()
		result.Status.RemainingFeatures = status.Remaining
		result.Status.BlockedFeatures = status.Blocked
		result.Status.NeedsReviewFeatures = status.NeedsReview

		// Select next feature
		selectOpts := &features.SelectOptions{
			SkipNeedsReview: l.config.SkipNeedsReview,
		}
		feature := fl.SelectNext(selectOpts)

		if feature == nil {
			// No more features to implement
			if status.Remaining == 0 {
				result.Error = ErrAllFeaturesComplete
				result.Status.StopReason = "all features complete"
			} else if status.Blocked == status.Remaining {
				result.Error = ErrAllFeaturesBlocked
				result.Status.StopReason = "all remaining features blocked"
			} else {
				result.Error = ErrNoImplementableFeatures
				result.Status.StopReason = "no implementable features"
			}
			break
		}

		// Run session for this feature
		sessionNum := result.Status.SessionsRun + 1
		sessionResult := l.runFeatureSession(ctx, feature, fl, sessionNum)

		// Record session
		result.Sessions = append(result.Sessions, sessionResult)
		result.Status.SessionsRun++
		result.Status.LastFeatureID = feature.ID

		if sessionResult.Success() {
			result.Status.SessionsSuccessful++
			result.Status.FeaturesCompleted++
		} else {
			result.Status.SessionsFailed++
		}

		// Call progress callback if set
		if l.config.OnProgress != nil {
			result.Status.TotalDuration = time.Since(startTime)
			l.config.OnProgress(result.Status)
		}

		// If session failed, check if we should continue
		if !sessionResult.Success() && sessionResult.Error != nil {
			// Continue to next feature unless it's a critical error
			if errors.Is(sessionResult.Error, context.Canceled) {
				result.Error = sessionResult.Error
				result.Status.StopReason = "session canceled"
				break
			}
		}
	}

	result.Status.TotalDuration = time.Since(startTime)
	return result
}

// runFeatureSession runs a single session for a feature.
func (l *Loop) runFeatureSession(ctx context.Context, feature *features.Feature, fl *features.FeatureList, sessionNum int) *LoopSessionResult {
	result := &LoopSessionResult{
		Feature:       feature,
		SessionNumber: sessionNum,
	}

	// Call start callback
	if l.config.OnSessionStart != nil {
		l.config.OnSessionStart(feature, sessionNum)
	}

	// Build prompt for this feature
	prompt := l.builder.FeaturePrompt(feature)

	// Configure session
	sessionCfg := SessionConfig{
		Model:          l.config.Model,
		Prompt:         prompt,
		WorkDir:        l.config.ProjectPath,
		Timeout:        l.config.SessionTimeout,
		PermissionMode: "bypassPermissions",
	}

	// Run the session
	result.SessionResult = l.runner.Run(ctx, sessionCfg)

	if !result.SessionResult.Success() {
		result.Error = result.SessionResult.Error
		// Track the failure
		l.handleSessionFailure(feature, fl, nil, "session execution failed")
		l.callCompleteCallback(result)
		return result
	}

	// Verify the session
	verifier := NewVerifier(l.config.ProjectPath)
	result.VerificationResult = verifier.Verify(ctx, feature.ID)

	// If verification succeeded, update feature and commit
	if result.VerificationResult.Success() {
		// Record success (resets consecutive failure count)
		if l.failureTracker != nil {
			l.failureTracker.RecordSuccess(feature.ID)
		}

		// Update feature status
		feature.Passes = true
		fl.UpdateFeature(*feature)

		// Save feature list
		if err := features.SaveFeatureList(fl, l.config.FeatureListPath); err != nil {
			result.Error = fmt.Errorf("saving feature list: %w", err)
			l.callCompleteCallback(result)
			return result
		}

		// Commit changes
		commitMsg := fmt.Sprintf("session: completed %s", feature.ID)
		if err := l.commitChanges(commitMsg); err != nil {
			result.Error = fmt.Errorf("committing changes: %w", err)
			l.callCompleteCallback(result)
			return result
		}

		result.Committed = true
		result.CommitMessage = commitMsg
	} else {
		// Verification failed - track this as a failure
		reason := "verification failed"
		if result.VerificationResult != nil && result.VerificationResult.TestResult != nil {
			if result.VerificationResult.TestResult.Error != nil {
				reason = result.VerificationResult.TestResult.Error.Error()
			} else if !result.VerificationResult.TestResult.Passed {
				reason = "tests failed"
			}
		}
		l.handleSessionFailure(feature, fl, result.VerificationResult, reason)
	}

	l.callCompleteCallback(result)
	return result
}

// handleSessionFailure tracks a failure and marks the feature as needs_review if threshold is reached.
func (l *Loop) handleSessionFailure(feature *features.Feature, fl *features.FeatureList, verifyResult *VerificationResult, reason string) {
	if l.failureTracker == nil {
		return
	}

	// Get test output for diagnostics (if available)
	testOutput := ""
	if verifyResult != nil && verifyResult.TestResult != nil {
		testOutput = verifyResult.TestResult.Output
	}

	// Record the failure
	shouldMarkNeedsReview := l.failureTracker.RecordFailure(feature.ID, reason, testOutput)

	// If threshold reached, mark as needs_review
	if shouldMarkNeedsReview && !feature.NeedsReview {
		if err := MarkFeatureNeedsReview(fl, feature.ID, l.failureTracker); err == nil {
			// Save the updated feature list
			features.SaveFeatureList(fl, l.config.FeatureListPath)
		}
	}
}

// commitChanges stages all changes and commits with the given message.
func (l *Loop) commitChanges(message string) error {
	// Stage all changes
	if err := l.gitOps.Add("."); err != nil {
		return fmt.Errorf("staging changes: %w", err)
	}

	// Commit
	if err := l.gitOps.Commit(message); err != nil {
		return fmt.Errorf("creating commit: %w", err)
	}

	return nil
}

// callCompleteCallback safely calls the OnSessionComplete callback.
func (l *Loop) callCompleteCallback(result *LoopSessionResult) {
	if l.config.OnSessionComplete != nil {
		l.config.OnSessionComplete(result)
	}
}

// RunSingle runs a single session for the next implementable feature.
// This is useful for running one feature at a time.
func (l *Loop) RunSingle(ctx context.Context) *LoopSessionResult {
	// Load feature list
	fl, err := features.ParseFeatureList(l.config.FeatureListPath)
	if err != nil {
		return &LoopSessionResult{
			Error: fmt.Errorf("loading feature list: %w", err),
		}
	}

	// Select next feature
	selectOpts := &features.SelectOptions{
		SkipNeedsReview: l.config.SkipNeedsReview,
	}
	feature := fl.SelectNext(selectOpts)

	if feature == nil {
		status := fl.Status()
		if status.Remaining == 0 {
			return &LoopSessionResult{Error: ErrAllFeaturesComplete}
		}
		return &LoopSessionResult{Error: ErrNoImplementableFeatures}
	}

	return l.runFeatureSession(ctx, feature, fl, 1)
}

// RunFeature runs a session for a specific feature by ID.
func (l *Loop) RunFeature(ctx context.Context, featureID string) *LoopSessionResult {
	// Load feature list
	fl, err := features.ParseFeatureList(l.config.FeatureListPath)
	if err != nil {
		return &LoopSessionResult{
			Error: fmt.Errorf("loading feature list: %w", err),
		}
	}

	// Find the feature
	feature := fl.GetFeatureByID(featureID)
	if feature == nil {
		return &LoopSessionResult{
			Error: fmt.Errorf("feature %s not found", featureID),
		}
	}

	// Check if it can be implemented
	selectOpts := &features.SelectOptions{
		SkipNeedsReview: l.config.SkipNeedsReview,
	}
	can, reason := fl.CanImplement(featureID, selectOpts)
	if !can {
		return &LoopSessionResult{
			Feature: feature,
			Error:   fmt.Errorf("cannot implement feature: %s", reason),
		}
	}

	return l.runFeatureSession(ctx, feature, fl, 1)
}
