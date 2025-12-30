package features

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFeatureList(t *testing.T) {
	// Create a temp file with valid JSON
	dir := t.TempDir()
	path := filepath.Join(dir, "feature_list.json")

	validJSON := `{
		"features": [
			{
				"id": "F001",
				"name": "Test Feature",
				"description": "A test feature",
				"category": "core",
				"complexity": "low",
				"dependencies": ["F000"],
				"tests": ["TestOne", "TestTwo"],
				"passes": true,
				"blocked": false,
				"needs_review": false,
				"priority": 1
			}
		],
		"metadata": {
			"project_name": "test-project",
			"version": "1.0.0",
			"created_at": "2025-01-01T00:00:00Z",
			"language": "go",
			"description": "A test project"
		}
	}`

	if err := os.WriteFile(path, []byte(validJSON), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	fl, err := ParseFeatureList(path)
	if err != nil {
		t.Fatalf("ParseFeatureList failed: %v", err)
	}

	// Validate features
	if len(fl.Features) != 1 {
		t.Errorf("expected 1 feature, got %d", len(fl.Features))
	}

	f := fl.Features[0]
	if f.ID != "F001" {
		t.Errorf("expected ID F001, got %s", f.ID)
	}
	if f.Name != "Test Feature" {
		t.Errorf("expected name 'Test Feature', got %s", f.Name)
	}
	if f.Complexity != ComplexityLow {
		t.Errorf("expected complexity low, got %s", f.Complexity)
	}
	if len(f.Dependencies) != 1 || f.Dependencies[0] != "F000" {
		t.Errorf("expected dependencies [F000], got %v", f.Dependencies)
	}
	if len(f.Tests) != 2 {
		t.Errorf("expected 2 tests, got %d", len(f.Tests))
	}
	if !f.Passes {
		t.Error("expected passes to be true")
	}

	// Validate metadata
	if fl.Metadata.ProjectName != "test-project" {
		t.Errorf("expected project_name 'test-project', got %s", fl.Metadata.ProjectName)
	}
	if fl.Metadata.Language != "go" {
		t.Errorf("expected language 'go', got %s", fl.Metadata.Language)
	}
}

func TestMissingFields(t *testing.T) {
	// Test with minimal JSON - missing optional fields
	minimalJSON := `{
		"features": [
			{
				"id": "F001",
				"name": "Minimal Feature",
				"description": "Feature with missing optional fields",
				"category": "core"
			}
		]
	}`

	fl, err := ParseFeatureListFromBytes([]byte(minimalJSON))
	if err != nil {
		t.Fatalf("ParseFeatureListFromBytes failed: %v", err)
	}

	if len(fl.Features) != 1 {
		t.Fatalf("expected 1 feature, got %d", len(fl.Features))
	}

	f := fl.Features[0]

	// Check defaults for missing optional fields
	if f.Complexity != ComplexityMedium {
		t.Errorf("expected default complexity 'medium', got %s", f.Complexity)
	}
	if f.Dependencies == nil {
		t.Error("expected dependencies to be initialized to empty slice, got nil")
	}
	if len(f.Dependencies) != 0 {
		t.Errorf("expected empty dependencies, got %v", f.Dependencies)
	}
	if f.Tests == nil {
		t.Error("expected tests to be initialized to empty slice, got nil")
	}
	if len(f.Tests) != 0 {
		t.Errorf("expected empty tests, got %v", f.Tests)
	}
	if f.Passes {
		t.Error("expected passes to default to false")
	}
	if f.Blocked {
		t.Error("expected blocked to default to false")
	}
	if f.NeedsReview {
		t.Error("expected needs_review to default to false")
	}
	if f.Priority != 0 {
		t.Errorf("expected priority to default to 0, got %d", f.Priority)
	}
}

func TestMalformedJSON(t *testing.T) {
	testCases := []struct {
		name string
		json string
	}{
		{
			name: "invalid JSON syntax",
			json: `{"features": [{"id": "F001",}]}`,
		},
		{
			name: "unclosed brace",
			json: `{"features": [{"id": "F001"`,
		},
		{
			name: "wrong type for field",
			json: `{"features": [{"id": 123}]}`,
		},
		{
			name: "empty input",
			json: ``,
		},
		{
			name: "not an object",
			json: `[]`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseFeatureListFromBytes([]byte(tc.json))
			if err == nil {
				t.Errorf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestGetFeatureByID(t *testing.T) {
	fl := &FeatureList{
		Features: []Feature{
			{ID: "F001", Name: "First"},
			{ID: "F002", Name: "Second"},
			{ID: "F003", Name: "Third"},
		},
	}

	// Test finding existing feature
	f := fl.GetFeatureByID("F002")
	if f == nil {
		t.Fatal("expected to find F002")
	}
	if f.Name != "Second" {
		t.Errorf("expected name 'Second', got %s", f.Name)
	}

	// Test not finding non-existent feature
	f = fl.GetFeatureByID("F999")
	if f != nil {
		t.Error("expected nil for non-existent feature")
	}
}

func TestUpdateFeature(t *testing.T) {
	fl := &FeatureList{
		Features: []Feature{
			{ID: "F001", Name: "Original", Passes: false},
		},
	}

	// Update existing feature
	updated := fl.UpdateFeature(Feature{ID: "F001", Name: "Updated", Passes: true})
	if !updated {
		t.Error("expected UpdateFeature to return true")
	}
	if fl.Features[0].Name != "Updated" {
		t.Errorf("expected name 'Updated', got %s", fl.Features[0].Name)
	}
	if !fl.Features[0].Passes {
		t.Error("expected passes to be true")
	}

	// Update non-existent feature
	updated = fl.UpdateFeature(Feature{ID: "F999", Name: "New"})
	if updated {
		t.Error("expected UpdateFeature to return false for non-existent feature")
	}
}

func TestSaveFeatureList(t *testing.T) {
	fl := &FeatureList{
		Features: []Feature{
			{
				ID:          "F001",
				Name:        "Test Feature",
				Description: "A test",
				Category:    "core",
				Complexity:  ComplexityLow,
			},
		},
		Metadata: Metadata{
			ProjectName: "test",
			Language:    "go",
		},
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "feature_list.json")

	err := SaveFeatureList(fl, path)
	if err != nil {
		t.Fatalf("SaveFeatureList failed: %v", err)
	}

	// Read it back
	loaded, err := ParseFeatureList(path)
	if err != nil {
		t.Fatalf("ParseFeatureList failed: %v", err)
	}

	if len(loaded.Features) != 1 {
		t.Errorf("expected 1 feature, got %d", len(loaded.Features))
	}
	if loaded.Features[0].ID != "F001" {
		t.Errorf("expected ID F001, got %s", loaded.Features[0].ID)
	}
	if loaded.Metadata.ProjectName != "test" {
		t.Errorf("expected project_name 'test', got %s", loaded.Metadata.ProjectName)
	}
}

func TestParseFeatureListFileNotFound(t *testing.T) {
	_, err := ParseFeatureList("/nonexistent/path/feature_list.json")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestStatusCounts(t *testing.T) {
	fl := &FeatureList{
		Features: []Feature{
			{ID: "F001", Passes: true},
			{ID: "F002", Passes: true},
			{ID: "F003", Passes: false},
			{ID: "F004", Passes: false, Blocked: true},
			{ID: "F005", Passes: false, NeedsReview: true},
			{ID: "F006", Passes: false, Blocked: true, NeedsReview: true},
		},
	}

	s := fl.Status()

	if s.Total != 6 {
		t.Errorf("expected Total 6, got %d", s.Total)
	}
	if s.Completed != 2 {
		t.Errorf("expected Completed 2, got %d", s.Completed)
	}
	if s.Remaining != 4 {
		t.Errorf("expected Remaining 4, got %d", s.Remaining)
	}
	if s.Blocked != 2 {
		t.Errorf("expected Blocked 2, got %d", s.Blocked)
	}
	if s.NeedsReview != 2 {
		t.Errorf("expected NeedsReview 2, got %d", s.NeedsReview)
	}
}

func TestEmptyList(t *testing.T) {
	fl := &FeatureList{
		Features: []Feature{},
	}

	s := fl.Status()

	if s.Total != 0 {
		t.Errorf("expected Total 0, got %d", s.Total)
	}
	if s.Completed != 0 {
		t.Errorf("expected Completed 0, got %d", s.Completed)
	}
	if s.Remaining != 0 {
		t.Errorf("expected Remaining 0, got %d", s.Remaining)
	}
	if s.Blocked != 0 {
		t.Errorf("expected Blocked 0, got %d", s.Blocked)
	}
	if s.NeedsReview != 0 {
		t.Errorf("expected NeedsReview 0, got %d", s.NeedsReview)
	}
}

func TestAllComplete(t *testing.T) {
	fl := &FeatureList{
		Features: []Feature{
			{ID: "F001", Passes: true},
			{ID: "F002", Passes: true},
			{ID: "F003", Passes: true},
		},
	}

	s := fl.Status()

	if s.Total != 3 {
		t.Errorf("expected Total 3, got %d", s.Total)
	}
	if s.Completed != 3 {
		t.Errorf("expected Completed 3, got %d", s.Completed)
	}
	if s.Remaining != 0 {
		t.Errorf("expected Remaining 0, got %d", s.Remaining)
	}
	if s.Blocked != 0 {
		t.Errorf("expected Blocked 0, got %d", s.Blocked)
	}
	if s.NeedsReview != 0 {
		t.Errorf("expected NeedsReview 0, got %d", s.NeedsReview)
	}
}
