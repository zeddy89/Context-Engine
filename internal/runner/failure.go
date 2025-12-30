// Package runner provides session execution and prompt building for Claude Code.
package runner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/zeddy89/context-engine/internal/features"
	"github.com/zeddy89/context-engine/internal/memory"
)

const (
	// DefaultMaxConsecutiveFailures is the number of consecutive failures
	// before a feature is marked as needs_review.
	DefaultMaxConsecutiveFailures = 3

	// failureTrackerFile is the name of the file where failure counts are stored.
	failureTrackerFile = "failure_tracker.json"
)

// FailureInfo contains information about a feature's failure state.
type FailureInfo struct {
	// FeatureID is the ID of the feature.
	FeatureID string `json:"feature_id"`

	// ConsecutiveFailures is the number of consecutive failures.
	ConsecutiveFailures int `json:"consecutive_failures"`

	// LastFailureTime is when the last failure occurred.
	LastFailureTime time.Time `json:"last_failure_time"`

	// LastFailureReason describes why the last failure occurred.
	LastFailureReason string `json:"last_failure_reason"`

	// FailureHistory contains recent failure reasons.
	FailureHistory []FailureRecord `json:"failure_history"`
}

// FailureRecord represents a single failure event.
type FailureRecord struct {
	// Time is when the failure occurred.
	Time time.Time `json:"time"`

	// Reason is why the failure occurred.
	Reason string `json:"reason"`

	// SessionOutput contains relevant output from the session (truncated).
	SessionOutput string `json:"session_output,omitempty"`
}

// FailureTracker tracks consecutive failures for features.
type FailureTracker struct {
	// projectPath is the path to the project directory.
	projectPath string

	// maxConsecutiveFailures is the threshold for marking needs_review.
	maxConsecutiveFailures int

	// failures maps feature ID to failure info.
	failures map[string]*FailureInfo

	// memoryMgr is used to log failures to memory files.
	memoryMgr *memory.Manager
}

// NewFailureTracker creates a new failure tracker for the given project.
func NewFailureTracker(projectPath string) *FailureTracker {
	ft := &FailureTracker{
		projectPath:            projectPath,
		maxConsecutiveFailures: DefaultMaxConsecutiveFailures,
		failures:               make(map[string]*FailureInfo),
		memoryMgr:              memory.NewManager(projectPath),
	}
	// Load existing failure data
	ft.load()
	return ft
}

// NewFailureTrackerWithThreshold creates a failure tracker with a custom threshold.
func NewFailureTrackerWithThreshold(projectPath string, maxFailures int) *FailureTracker {
	ft := NewFailureTracker(projectPath)
	ft.maxConsecutiveFailures = maxFailures
	return ft
}

// trackerPath returns the path to the failure tracker file.
func (ft *FailureTracker) trackerPath() string {
	return filepath.Join(ft.projectPath, ".agent", failureTrackerFile)
}

// load loads failure data from disk.
func (ft *FailureTracker) load() error {
	data, err := os.ReadFile(ft.trackerPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No existing data is fine
		}
		return fmt.Errorf("reading failure tracker: %w", err)
	}

	var failures map[string]*FailureInfo
	if err := json.Unmarshal(data, &failures); err != nil {
		return fmt.Errorf("parsing failure tracker: %w", err)
	}

	ft.failures = failures
	return nil
}

// save saves failure data to disk.
func (ft *FailureTracker) save() error {
	// Ensure .agent directory exists
	agentDir := filepath.Dir(ft.trackerPath())
	if err := os.MkdirAll(agentDir, 0755); err != nil {
		return fmt.Errorf("creating .agent directory: %w", err)
	}

	data, err := json.MarshalIndent(ft.failures, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling failure tracker: %w", err)
	}

	if err := os.WriteFile(ft.trackerPath(), data, 0644); err != nil {
		return fmt.Errorf("writing failure tracker: %w", err)
	}

	return nil
}

// RecordFailure records a failure for a feature.
// Returns true if the feature should be marked as needs_review.
func (ft *FailureTracker) RecordFailure(featureID, reason, sessionOutput string) bool {
	info := ft.failures[featureID]
	if info == nil {
		info = &FailureInfo{
			FeatureID:      featureID,
			FailureHistory: []FailureRecord{},
		}
		ft.failures[featureID] = info
	}

	// Truncate session output if too long
	const maxOutputLen = 1000
	if len(sessionOutput) > maxOutputLen {
		sessionOutput = sessionOutput[:maxOutputLen] + "... (truncated)"
	}

	// Update failure info
	info.ConsecutiveFailures++
	info.LastFailureTime = time.Now()
	info.LastFailureReason = reason

	// Add to history (keep last 5 failures)
	record := FailureRecord{
		Time:          time.Now(),
		Reason:        reason,
		SessionOutput: sessionOutput,
	}
	info.FailureHistory = append(info.FailureHistory, record)
	if len(info.FailureHistory) > 5 {
		info.FailureHistory = info.FailureHistory[len(info.FailureHistory)-5:]
	}

	// Save to disk
	if err := ft.save(); err != nil {
		// Log but don't fail - tracking is best-effort
		fmt.Printf("Warning: failed to save failure tracker: %v\n", err)
	}

	// Log failure to memory
	if ft.memoryMgr != nil {
		ft.memoryMgr.LogFailure(featureID, reason)
	}

	// Check if threshold reached
	return info.ConsecutiveFailures >= ft.maxConsecutiveFailures
}

// RecordSuccess resets the failure count for a feature.
func (ft *FailureTracker) RecordSuccess(featureID string) {
	if info, ok := ft.failures[featureID]; ok {
		info.ConsecutiveFailures = 0
		ft.save()
	}
}

// GetFailureInfo returns failure info for a feature, or nil if none.
func (ft *FailureTracker) GetFailureInfo(featureID string) *FailureInfo {
	return ft.failures[featureID]
}

// GetConsecutiveFailures returns the number of consecutive failures for a feature.
func (ft *FailureTracker) GetConsecutiveFailures(featureID string) int {
	if info, ok := ft.failures[featureID]; ok {
		return info.ConsecutiveFailures
	}
	return 0
}

// ShouldMarkNeedsReview returns true if a feature has reached the failure threshold.
func (ft *FailureTracker) ShouldMarkNeedsReview(featureID string) bool {
	if info, ok := ft.failures[featureID]; ok {
		return info.ConsecutiveFailures >= ft.maxConsecutiveFailures
	}
	return false
}

// DiagnosticInfo returns diagnostic information for a feature that needs review.
func (ft *FailureTracker) DiagnosticInfo(featureID string) string {
	info := ft.failures[featureID]
	if info == nil {
		return ""
	}

	var result string
	result += fmt.Sprintf("Feature %s has failed %d consecutive times.\n", featureID, info.ConsecutiveFailures)
	result += fmt.Sprintf("Last failure: %s\n", info.LastFailureTime.Format(time.RFC3339))
	result += fmt.Sprintf("Last failure reason: %s\n", info.LastFailureReason)

	if len(info.FailureHistory) > 0 {
		result += "\nRecent failure history:\n"
		for i, record := range info.FailureHistory {
			result += fmt.Sprintf("  %d. [%s] %s\n", i+1, record.Time.Format("2006-01-02 15:04:05"), record.Reason)
		}
	}

	return result
}

// MarkFeatureNeedsReview marks a feature as needs_review in the feature list
// and logs diagnostic information.
func MarkFeatureNeedsReview(fl *features.FeatureList, featureID string, tracker *FailureTracker) error {
	feature := fl.GetFeatureByID(featureID)
	if feature == nil {
		return fmt.Errorf("feature %s not found", featureID)
	}

	// Mark as needs_review
	feature.NeedsReview = true
	fl.UpdateFeature(*feature)

	// Log diagnostic info to memory
	if tracker != nil && tracker.memoryMgr != nil {
		diagInfo := tracker.DiagnosticInfo(featureID)
		if diagInfo != "" {
			msg := fmt.Sprintf("Feature %s marked as needs_review due to %d consecutive failures.\n%s",
				featureID, tracker.GetConsecutiveFailures(featureID), diagInfo)
			tracker.memoryMgr.AppendWithTimestamp(memory.RecallFailures, msg)
		}
	}

	return nil
}

// ClearFailures removes all failure tracking data for a feature.
func (ft *FailureTracker) ClearFailures(featureID string) {
	delete(ft.failures, featureID)
	ft.save()
}

// ClearAll removes all failure tracking data.
func (ft *FailureTracker) ClearAll() {
	ft.failures = make(map[string]*FailureInfo)
	ft.save()
}
