package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zeddy89/context-engine/internal/features"
)

func setupFailureTestDir(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()

	// Create .agent directory
	agentDir := filepath.Join(tmpDir, ".agent")
	if err := os.MkdirAll(agentDir, 0755); err != nil {
		t.Fatalf("Failed to create .agent dir: %v", err)
	}

	// Create memory directory for memory manager
	memoryDir := filepath.Join(agentDir, "memory")
	if err := os.MkdirAll(memoryDir, 0755); err != nil {
		t.Fatalf("Failed to create memory dir: %v", err)
	}

	return tmpDir
}

func TestConsecutiveFailures(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	tracker := NewFailureTracker(tmpDir)

	// First failure
	shouldMark := tracker.RecordFailure("F001", "tests failed", "output 1")
	if shouldMark {
		t.Error("Should not mark needs_review after 1 failure")
	}
	if tracker.GetConsecutiveFailures("F001") != 1 {
		t.Errorf("Expected 1 consecutive failure, got %d", tracker.GetConsecutiveFailures("F001"))
	}

	// Second failure
	shouldMark = tracker.RecordFailure("F001", "tests failed again", "output 2")
	if shouldMark {
		t.Error("Should not mark needs_review after 2 failures")
	}
	if tracker.GetConsecutiveFailures("F001") != 2 {
		t.Errorf("Expected 2 consecutive failures, got %d", tracker.GetConsecutiveFailures("F001"))
	}

	// Third failure - should trigger needs_review
	shouldMark = tracker.RecordFailure("F001", "tests failed third time", "output 3")
	if !shouldMark {
		t.Error("Should mark needs_review after 3 failures")
	}
	if tracker.GetConsecutiveFailures("F001") != 3 {
		t.Errorf("Expected 3 consecutive failures, got %d", tracker.GetConsecutiveFailures("F001"))
	}

	// Verify ShouldMarkNeedsReview
	if !tracker.ShouldMarkNeedsReview("F001") {
		t.Error("ShouldMarkNeedsReview should return true after 3 failures")
	}
}

func TestConsecutiveFailuresReset(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	tracker := NewFailureTracker(tmpDir)

	// Record 2 failures
	tracker.RecordFailure("F001", "failure 1", "")
	tracker.RecordFailure("F001", "failure 2", "")

	if tracker.GetConsecutiveFailures("F001") != 2 {
		t.Errorf("Expected 2 consecutive failures, got %d", tracker.GetConsecutiveFailures("F001"))
	}

	// Success resets count
	tracker.RecordSuccess("F001")

	if tracker.GetConsecutiveFailures("F001") != 0 {
		t.Errorf("Expected 0 consecutive failures after success, got %d", tracker.GetConsecutiveFailures("F001"))
	}

	// Verify threshold not reached after reset
	if tracker.ShouldMarkNeedsReview("F001") {
		t.Error("ShouldMarkNeedsReview should return false after success")
	}
}

func TestNeedsReviewMarked(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false, NeedsReview: false},
			{ID: "F002", Name: "Feature 2", Passes: false, NeedsReview: false},
		},
	}

	tracker := NewFailureTracker(tmpDir)

	// Record 3 failures
	tracker.RecordFailure("F001", "failure 1", "")
	tracker.RecordFailure("F001", "failure 2", "")
	tracker.RecordFailure("F001", "failure 3", "")

	// Mark feature as needs_review
	err := MarkFeatureNeedsReview(fl, "F001", tracker)
	if err != nil {
		t.Errorf("MarkFeatureNeedsReview() error = %v", err)
	}

	// Verify feature is marked
	feature := fl.GetFeatureByID("F001")
	if feature == nil {
		t.Fatal("Feature F001 not found")
	}
	if !feature.NeedsReview {
		t.Error("Feature should be marked as needs_review")
	}

	// Verify F002 is not affected
	feature2 := fl.GetFeatureByID("F002")
	if feature2.NeedsReview {
		t.Error("Feature F002 should not be marked as needs_review")
	}
}

func TestNeedsReviewMarkedNotFound(t *testing.T) {
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1"},
		},
	}

	tracker := NewFailureTracker(t.TempDir())
	err := MarkFeatureNeedsReview(fl, "F999", tracker)
	if err == nil {
		t.Error("Expected error for non-existent feature")
	}
}

func TestFailureTrackerPersistence(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	// Create tracker and record failures
	tracker1 := NewFailureTracker(tmpDir)
	tracker1.RecordFailure("F001", "failure 1", "")
	tracker1.RecordFailure("F001", "failure 2", "")

	// Create new tracker - should load existing data
	tracker2 := NewFailureTracker(tmpDir)

	if tracker2.GetConsecutiveFailures("F001") != 2 {
		t.Errorf("Expected 2 consecutive failures after reload, got %d", tracker2.GetConsecutiveFailures("F001"))
	}
}

func TestFailureTrackerWithCustomThreshold(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	// Create tracker with threshold of 2
	tracker := NewFailureTrackerWithThreshold(tmpDir, 2)

	// First failure
	shouldMark := tracker.RecordFailure("F001", "failure 1", "")
	if shouldMark {
		t.Error("Should not mark after 1 failure with threshold 2")
	}

	// Second failure - should trigger with threshold 2
	shouldMark = tracker.RecordFailure("F001", "failure 2", "")
	if !shouldMark {
		t.Error("Should mark after 2 failures with threshold 2")
	}
}

func TestDiagnosticInfo(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	tracker := NewFailureTracker(tmpDir)

	// Record failures
	tracker.RecordFailure("F001", "tests failed: undefined var", "var x\nundefined")
	tracker.RecordFailure("F001", "build error", "syntax error")
	tracker.RecordFailure("F001", "timeout", "took too long")

	// Get diagnostic info
	info := tracker.DiagnosticInfo("F001")

	if info == "" {
		t.Error("DiagnosticInfo should not be empty")
	}

	// Check contents
	if !strings.Contains(info, "F001") {
		t.Error("DiagnosticInfo should contain feature ID")
	}
	if !strings.Contains(info, "3 consecutive") {
		t.Error("DiagnosticInfo should mention consecutive failures")
	}
	if !strings.Contains(info, "timeout") {
		t.Error("DiagnosticInfo should contain last failure reason")
	}
	if !strings.Contains(info, "failure history") {
		t.Error("DiagnosticInfo should contain failure history")
	}
}

func TestDiagnosticInfoEmpty(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	tracker := NewFailureTracker(tmpDir)

	// Get info for feature with no failures
	info := tracker.DiagnosticInfo("F999")
	if info != "" {
		t.Errorf("DiagnosticInfo should be empty for unknown feature, got: %s", info)
	}
}

func TestGetFailureInfo(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	tracker := NewFailureTracker(tmpDir)

	// No failure info initially
	if tracker.GetFailureInfo("F001") != nil {
		t.Error("GetFailureInfo should return nil for unknown feature")
	}

	// Record a failure
	tracker.RecordFailure("F001", "test reason", "test output")

	info := tracker.GetFailureInfo("F001")
	if info == nil {
		t.Fatal("GetFailureInfo should not be nil after failure")
	}
	if info.FeatureID != "F001" {
		t.Errorf("Expected feature ID F001, got %s", info.FeatureID)
	}
	if info.ConsecutiveFailures != 1 {
		t.Errorf("Expected 1 consecutive failure, got %d", info.ConsecutiveFailures)
	}
	if info.LastFailureReason != "test reason" {
		t.Errorf("Expected reason 'test reason', got %s", info.LastFailureReason)
	}
}

func TestClearFailures(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	tracker := NewFailureTracker(tmpDir)

	// Record failures for multiple features
	tracker.RecordFailure("F001", "failure", "")
	tracker.RecordFailure("F002", "failure", "")

	// Clear F001
	tracker.ClearFailures("F001")

	if tracker.GetFailureInfo("F001") != nil {
		t.Error("F001 failures should be cleared")
	}
	if tracker.GetFailureInfo("F002") == nil {
		t.Error("F002 failures should still exist")
	}
}

func TestClearAll(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	tracker := NewFailureTracker(tmpDir)

	// Record failures for multiple features
	tracker.RecordFailure("F001", "failure", "")
	tracker.RecordFailure("F002", "failure", "")

	// Clear all
	tracker.ClearAll()

	if tracker.GetFailureInfo("F001") != nil {
		t.Error("F001 failures should be cleared")
	}
	if tracker.GetFailureInfo("F002") != nil {
		t.Error("F002 failures should be cleared")
	}
}

func TestFailureHistoryLimit(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	tracker := NewFailureTracker(tmpDir)

	// Record 7 failures
	for i := 1; i <= 7; i++ {
		tracker.RecordFailure("F001", "failure", "")
	}

	info := tracker.GetFailureInfo("F001")
	if info == nil {
		t.Fatal("GetFailureInfo should not be nil")
	}

	// Should only keep last 5
	if len(info.FailureHistory) != 5 {
		t.Errorf("Expected 5 failures in history (limit), got %d", len(info.FailureHistory))
	}
}

func TestSessionOutputTruncation(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	tracker := NewFailureTracker(tmpDir)

	// Create very long output
	longOutput := strings.Repeat("x", 2000)

	tracker.RecordFailure("F001", "failure", longOutput)

	info := tracker.GetFailureInfo("F001")
	if info == nil {
		t.Fatal("GetFailureInfo should not be nil")
	}

	// Output should be truncated
	if len(info.FailureHistory) != 1 {
		t.Fatal("Expected 1 failure in history")
	}

	output := info.FailureHistory[0].SessionOutput
	if len(output) > 1100 { // 1000 + "... (truncated)"
		t.Errorf("Output should be truncated, got length %d", len(output))
	}
	if !strings.Contains(output, "truncated") {
		t.Error("Truncated output should mention truncation")
	}
}

func TestMultipleFeatures(t *testing.T) {
	tmpDir := setupFailureTestDir(t)

	tracker := NewFailureTracker(tmpDir)

	// Record failures for different features
	tracker.RecordFailure("F001", "failure 1", "")
	tracker.RecordFailure("F001", "failure 2", "")
	tracker.RecordFailure("F002", "failure 1", "")

	if tracker.GetConsecutiveFailures("F001") != 2 {
		t.Errorf("F001 should have 2 failures, got %d", tracker.GetConsecutiveFailures("F001"))
	}
	if tracker.GetConsecutiveFailures("F002") != 1 {
		t.Errorf("F002 should have 1 failure, got %d", tracker.GetConsecutiveFailures("F002"))
	}

	// Success on F001 shouldn't affect F002
	tracker.RecordSuccess("F001")

	if tracker.GetConsecutiveFailures("F001") != 0 {
		t.Errorf("F001 should have 0 failures after success, got %d", tracker.GetConsecutiveFailures("F001"))
	}
	if tracker.GetConsecutiveFailures("F002") != 1 {
		t.Errorf("F002 should still have 1 failure, got %d", tracker.GetConsecutiveFailures("F002"))
	}
}
