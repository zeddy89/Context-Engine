package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/zeddy89/context-engine/internal/features"
)

func TestParseCompletedFeatures(t *testing.T) {
	tests := []struct {
		name     string
		log      string
		expected []string
	}{
		{
			name:     "empty log",
			log:      "",
			expected: []string{},
		},
		{
			name:     "single completed feature",
			log:      "abc123 session: completed F001",
			expected: []string{"F001"},
		},
		{
			name: "multiple completed features",
			log: `abc123 session: completed F003
def456 session: completed F002
ghi789 session: completed F001`,
			expected: []string{"F003", "F002", "F001"},
		},
		{
			name: "duplicates are deduplicated",
			log: `abc123 session: completed F001
def456 session: completed F001
ghi789 session: completed F001`,
			expected: []string{"F001"},
		},
		{
			name: "mixed commits",
			log: `abc123 session: completed F003
def456 fix: typo in readme
ghi789 session: completed F001
jkl012 chore: update deps`,
			expected: []string{"F003", "F001"},
		},
		{
			name:     "no space after colon",
			log:      "abc123 session:completed F001",
			expected: []string{"F001"},
		},
		{
			name:     "extra spaces",
			log:      "abc123 session:   completed   F001",
			expected: []string{"F001"},
		},
		{
			name:     "feature with large number",
			log:      "abc123 session: completed F999",
			expected: []string{"F999"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseCompletedFeatures(tt.log)
			if len(result) != len(tt.expected) {
				t.Errorf("expected %d features, got %d", len(tt.expected), len(result))
				return
			}
			for i, id := range tt.expected {
				if result[i] != id {
					t.Errorf("at index %d: expected %s, got %s", i, id, result[i])
				}
			}
		})
	}
}

func TestSyncFromHistory(t *testing.T) {
	if !IsInstalled() {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	g := New(dir)

	// Init repo
	if err := g.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Configure git user
	cmd := exec.Command("git", "config", "user.email", "test@example.com")
	cmd.Dir = dir
	cmd.Run()
	cmd = exec.Command("git", "config", "user.name", "Test User")
	cmd.Dir = dir
	cmd.Run()

	// Create feature list with some features
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false},
			{ID: "F002", Name: "Feature 2", Passes: false},
			{ID: "F003", Name: "Feature 3", Passes: true}, // already passed
		},
	}

	// Create commits with "session: completed FXXX" messages
	testFile := filepath.Join(dir, "test.txt")

	// Create F001 completion commit
	os.WriteFile(testFile, []byte("v1"), 0644)
	g.Add(".")
	g.Commit("session: completed F001")

	// Create F002 completion commit
	os.WriteFile(testFile, []byte("v2"), 0644)
	g.Add(".")
	g.Commit("session: completed F002")

	// Create F003 completion commit (already passed)
	os.WriteFile(testFile, []byte("v3"), 0644)
	g.Add(".")
	g.Commit("session: completed F003")

	// Create F999 completion commit (doesn't exist in feature list)
	os.WriteFile(testFile, []byte("v4"), 0644)
	g.Add(".")
	g.Commit("session: completed F999")

	// Sync from history
	result, err := g.SyncFromHistory(fl)
	if err != nil {
		t.Fatalf("SyncFromHistory failed: %v", err)
	}

	// Verify result
	if len(result.UpdatedFeatures) != 2 {
		t.Errorf("expected 2 updated features, got %d: %v", len(result.UpdatedFeatures), result.UpdatedFeatures)
	}

	if len(result.AlreadyPassed) != 1 {
		t.Errorf("expected 1 already passed, got %d: %v", len(result.AlreadyPassed), result.AlreadyPassed)
	}

	if len(result.NotFound) != 1 {
		t.Errorf("expected 1 not found, got %d: %v", len(result.NotFound), result.NotFound)
	}

	// Verify feature list was updated
	f1 := fl.GetFeatureByID("F001")
	if f1 == nil || !f1.Passes {
		t.Error("F001 should be marked as passed")
	}

	f2 := fl.GetFeatureByID("F002")
	if f2 == nil || !f2.Passes {
		t.Error("F002 should be marked as passed")
	}

	f3 := fl.GetFeatureByID("F003")
	if f3 == nil || !f3.Passes {
		t.Error("F003 should still be marked as passed")
	}
}

func TestNoHistoryChanges(t *testing.T) {
	if !IsInstalled() {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	g := New(dir)

	// Init repo
	if err := g.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Configure git user
	cmd := exec.Command("git", "config", "user.email", "test@example.com")
	cmd.Dir = dir
	cmd.Run()
	cmd = exec.Command("git", "config", "user.name", "Test User")
	cmd.Dir = dir
	cmd.Run()

	// Create feature list
	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false},
			{ID: "F002", Name: "Feature 2", Passes: true},
		},
	}

	// Create commits WITHOUT "session: completed" messages
	testFile := filepath.Join(dir, "test.txt")
	os.WriteFile(testFile, []byte("v1"), 0644)
	g.Add(".")
	g.Commit("fix: some bug")

	os.WriteFile(testFile, []byte("v2"), 0644)
	g.Add(".")
	g.Commit("feat: new feature")

	// Sync from history
	result, err := g.SyncFromHistory(fl)
	if err != nil {
		t.Fatalf("SyncFromHistory failed: %v", err)
	}

	// Verify no changes were made
	if len(result.UpdatedFeatures) != 0 {
		t.Errorf("expected 0 updated features, got %d", len(result.UpdatedFeatures))
	}

	if len(result.AlreadyPassed) != 0 {
		t.Errorf("expected 0 already passed, got %d", len(result.AlreadyPassed))
	}

	if len(result.NotFound) != 0 {
		t.Errorf("expected 0 not found, got %d", len(result.NotFound))
	}

	// Verify feature list is unchanged
	f1 := fl.GetFeatureByID("F001")
	if f1 == nil || f1.Passes {
		t.Error("F001 should still be marked as not passed")
	}

	f2 := fl.GetFeatureByID("F002")
	if f2 == nil || !f2.Passes {
		t.Error("F002 should still be marked as passed")
	}
}

func TestSyncEmptyRepo(t *testing.T) {
	if !IsInstalled() {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	g := New(dir)

	// Init repo but don't create any commits
	if err := g.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	fl := &features.FeatureList{
		Features: []features.Feature{
			{ID: "F001", Name: "Feature 1", Passes: false},
		},
	}

	// Sync should not fail on empty repo
	result, err := g.SyncFromHistory(fl)
	if err != nil {
		t.Fatalf("SyncFromHistory should not fail on empty repo: %v", err)
	}

	if len(result.UpdatedFeatures) != 0 {
		t.Errorf("expected 0 updated features, got %d", len(result.UpdatedFeatures))
	}
}

func TestGetCompletedFeatureIDs(t *testing.T) {
	if !IsInstalled() {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	g := New(dir)

	// Init repo
	if err := g.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Configure git user
	cmd := exec.Command("git", "config", "user.email", "test@example.com")
	cmd.Dir = dir
	cmd.Run()
	cmd = exec.Command("git", "config", "user.name", "Test User")
	cmd.Dir = dir
	cmd.Run()

	// Create commits
	testFile := filepath.Join(dir, "test.txt")

	os.WriteFile(testFile, []byte("v1"), 0644)
	g.Add(".")
	g.Commit("session: completed F001")

	os.WriteFile(testFile, []byte("v2"), 0644)
	g.Add(".")
	g.Commit("session: completed F002")

	os.WriteFile(testFile, []byte("v3"), 0644)
	g.Add(".")
	g.Commit("chore: cleanup")

	// Get completed feature IDs
	ids, err := g.GetCompletedFeatureIDs()
	if err != nil {
		t.Fatalf("GetCompletedFeatureIDs failed: %v", err)
	}

	if len(ids) != 2 {
		t.Errorf("expected 2 feature IDs, got %d: %v", len(ids), ids)
	}

	// Note: most recent commits appear first in git log
	expected := map[string]bool{"F001": true, "F002": true}
	for _, id := range ids {
		if !expected[id] {
			t.Errorf("unexpected feature ID: %s", id)
		}
	}
}

func TestGetCompletedFeatureIDsEmptyRepo(t *testing.T) {
	if !IsInstalled() {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	g := New(dir)

	// Init repo but don't create any commits
	if err := g.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Should return empty list, not error
	ids, err := g.GetCompletedFeatureIDs()
	if err != nil {
		t.Fatalf("GetCompletedFeatureIDs should not fail on empty repo: %v", err)
	}

	if len(ids) != 0 {
		t.Errorf("expected 0 feature IDs, got %d", len(ids))
	}
}
