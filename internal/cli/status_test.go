package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zeddy89/context-engine/internal/features"
)

func TestStatusDisplay(t *testing.T) {
	// Create a temporary directory with a feature list
	tmpDir := t.TempDir()

	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: true},
			{ID: "F002", Name: "Feature 2", Passes: true},
			{ID: "F003", Name: "Feature 3", Passes: false, Blocked: true},
			{ID: "F004", Name: "Feature 4", Passes: false, NeedsReview: true},
			{ID: "F005", Name: "Feature 5", Passes: false},
		},
	}

	data, err := json.MarshalIndent(fl, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal feature list: %v", err)
	}

	featureListPath := filepath.Join(tmpDir, "feature_list.json")
	if err := os.WriteFile(featureListPath, data, 0644); err != nil {
		t.Fatalf("failed to write feature list: %v", err)
	}

	// Disable colors for consistent test output
	originalColors := GetUseColors()
	SetUseColors(false)
	defer SetUseColors(originalColors)

	// Reset jsonOutput flag
	originalJsonOutput := jsonOutput
	jsonOutput = false
	defer func() { jsonOutput = originalJsonOutput }()

	// Run status command
	var buf bytes.Buffer
	err = runStatusWithWriter(&buf, []string{tmpDir})
	if err != nil {
		t.Fatalf("runStatusWithWriter failed: %v", err)
	}

	output := buf.String()

	// Verify output contains expected information
	expectedStrings := []string{
		"Context Engine - Project Status",
		"Completed:    2",
		"Remaining:    3",
		"Blocked:      1",
		"Needs Review: 1",
		"Total:        5",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(output, expected) {
			t.Errorf("output missing expected string %q\nGot:\n%s", expected, output)
		}
	}
}

func TestStatusJSON(t *testing.T) {
	// Create a temporary directory with a feature list
	tmpDir := t.TempDir()

	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: true},
			{ID: "F002", Name: "Feature 2", Passes: true},
			{ID: "F003", Name: "Feature 3", Passes: true},
			{ID: "F004", Name: "Feature 4", Passes: false, Blocked: true},
			{ID: "F005", Name: "Feature 5", Passes: false, NeedsReview: true},
			{ID: "F006", Name: "Feature 6", Passes: false},
		},
	}

	data, err := json.MarshalIndent(fl, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal feature list: %v", err)
	}

	featureListPath := filepath.Join(tmpDir, "feature_list.json")
	if err := os.WriteFile(featureListPath, data, 0644); err != nil {
		t.Fatalf("failed to write feature list: %v", err)
	}

	// Enable JSON output
	originalJsonOutput := jsonOutput
	jsonOutput = true
	defer func() { jsonOutput = originalJsonOutput }()

	// Run status command
	var buf bytes.Buffer
	err = runStatusWithWriter(&buf, []string{tmpDir})
	if err != nil {
		t.Fatalf("runStatusWithWriter failed: %v", err)
	}

	// Parse JSON output
	var status features.Status
	if err := json.Unmarshal(buf.Bytes(), &status); err != nil {
		t.Fatalf("failed to parse JSON output: %v\nGot:\n%s", err, buf.String())
	}

	// Verify status values
	if status.Total != 6 {
		t.Errorf("expected Total=6, got %d", status.Total)
	}
	if status.Completed != 3 {
		t.Errorf("expected Completed=3, got %d", status.Completed)
	}
	if status.Remaining != 3 {
		t.Errorf("expected Remaining=3, got %d", status.Remaining)
	}
	if status.Blocked != 1 {
		t.Errorf("expected Blocked=1, got %d", status.Blocked)
	}
	if status.NeedsReview != 1 {
		t.Errorf("expected NeedsReview=1, got %d", status.NeedsReview)
	}
}

func TestStatusNoFeatureList(t *testing.T) {
	// Create a temporary directory without a feature list
	tmpDir := t.TempDir()

	var buf bytes.Buffer
	err := runStatusWithWriter(&buf, []string{tmpDir})
	if err == nil {
		t.Error("expected error when feature list doesn't exist")
	}

	if !strings.Contains(err.Error(), "loading feature list") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestStatusEmptyFeatureList(t *testing.T) {
	// Create a temporary directory with an empty feature list
	tmpDir := t.TempDir()

	fl := &features.FeatureList{
		Features: []features.Feature{},
	}

	data, err := json.MarshalIndent(fl, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal feature list: %v", err)
	}

	featureListPath := filepath.Join(tmpDir, "feature_list.json")
	if err := os.WriteFile(featureListPath, data, 0644); err != nil {
		t.Fatalf("failed to write feature list: %v", err)
	}

	// Disable colors for consistent test output
	originalColors := GetUseColors()
	SetUseColors(false)
	defer SetUseColors(originalColors)

	// Reset jsonOutput flag
	originalJsonOutput := jsonOutput
	jsonOutput = false
	defer func() { jsonOutput = originalJsonOutput }()

	// Run status command
	var buf bytes.Buffer
	err = runStatusWithWriter(&buf, []string{tmpDir})
	if err != nil {
		t.Fatalf("runStatusWithWriter failed: %v", err)
	}

	output := buf.String()

	// Verify output shows zero counts
	if !strings.Contains(output, "Total:        0") {
		t.Errorf("expected Total: 0 in output\nGot:\n%s", output)
	}
}
