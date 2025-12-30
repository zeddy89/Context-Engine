package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupTestDir(t *testing.T) (string, func()) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "memory-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Create the .agent/memory directory structure
	memoryDir := filepath.Join(tmpDir, ".agent", "memory")
	if err := os.MkdirAll(memoryDir, 0755); err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("Failed to create memory dir: %v", err)
	}

	return tmpDir, func() { os.RemoveAll(tmpDir) }
}

func TestMemoryRead(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	mgr := NewManager(tmpDir)

	// Write a test file first
	testContent := "# Test Content\n\nThis is a test.\n"
	memoryPath := filepath.Join(tmpDir, ".agent", "memory", string(Learnings))
	if err := os.WriteFile(memoryPath, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Test reading
	content, err := mgr.Read(Learnings)
	if err != nil {
		t.Errorf("Read() error = %v", err)
	}

	if content != testContent {
		t.Errorf("Read() = %q, want %q", content, testContent)
	}

	// Test reading non-existent file
	_, err = mgr.Read(RecallFailures)
	if err == nil {
		t.Error("Read() should error on non-existent file")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("Read() error should mention 'not found', got: %v", err)
	}
}

func TestMemoryWrite(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	mgr := NewManager(tmpDir)

	testContent := "# New Content\n\nWritten by test.\n"

	// Test writing
	if err := mgr.Write(Decisions, testContent); err != nil {
		t.Errorf("Write() error = %v", err)
	}

	// Verify content was written
	memoryPath := filepath.Join(tmpDir, ".agent", "memory", string(Decisions))
	data, err := os.ReadFile(memoryPath)
	if err != nil {
		t.Fatalf("Failed to read written file: %v", err)
	}

	if string(data) != testContent {
		t.Errorf("Write() wrote %q, want %q", string(data), testContent)
	}

	// Test overwriting
	newContent := "# Overwritten Content\n"
	if err := mgr.Write(Decisions, newContent); err != nil {
		t.Errorf("Write() overwrite error = %v", err)
	}

	data, _ = os.ReadFile(memoryPath)
	if string(data) != newContent {
		t.Errorf("Write() overwrite failed, got %q, want %q", string(data), newContent)
	}
}

func TestMemoryAppend(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	mgr := NewManager(tmpDir)

	// Start with initial content
	initial := "# Log\n"
	if err := mgr.Write(Learnings, initial); err != nil {
		t.Fatalf("Write() setup error = %v", err)
	}

	// Append content
	appendContent := "Entry 1"
	if err := mgr.Append(Learnings, appendContent); err != nil {
		t.Errorf("Append() error = %v", err)
	}

	// Append more content
	appendContent2 := "Entry 2"
	if err := mgr.Append(Learnings, appendContent2); err != nil {
		t.Errorf("Append() error = %v", err)
	}

	// Verify appended content
	content, err := mgr.Read(Learnings)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	if !strings.Contains(content, initial) {
		t.Errorf("Append() lost initial content")
	}
	if !strings.Contains(content, "Entry 1") {
		t.Errorf("Append() missing Entry 1")
	}
	if !strings.Contains(content, "Entry 2") {
		t.Errorf("Append() missing Entry 2")
	}

	// Test appending to non-existent file (should create it)
	if err := mgr.Append(RecallFailures, "New failure"); err != nil {
		t.Errorf("Append() to new file error = %v", err)
	}

	content, err = mgr.Read(RecallFailures)
	if err != nil {
		t.Errorf("Read() after append to new file error = %v", err)
	}
	if !strings.Contains(content, "New failure") {
		t.Errorf("Append() to new file failed")
	}
}

func TestAppendWithTimestamp(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	mgr := NewManager(tmpDir)

	if err := mgr.AppendWithTimestamp(Learnings, "Test entry"); err != nil {
		t.Errorf("AppendWithTimestamp() error = %v", err)
	}

	content, err := mgr.Read(Learnings)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	// Should contain timestamp in RFC3339 format (contains T and + or Z)
	if !strings.Contains(content, "T") {
		t.Errorf("AppendWithTimestamp() missing timestamp, got: %s", content)
	}
	if !strings.Contains(content, "Test entry") {
		t.Errorf("AppendWithTimestamp() missing content, got: %s", content)
	}
}

func TestExists(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	mgr := NewManager(tmpDir)

	// File doesn't exist initially
	if mgr.Exists(Decisions) {
		t.Error("Exists() should return false for non-existent file")
	}

	// Create file
	if err := mgr.Write(Decisions, "content"); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	// File should exist now
	if !mgr.Exists(Decisions) {
		t.Error("Exists() should return true for existing file")
	}
}

func TestClear(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	mgr := NewManager(tmpDir)

	// Write content
	if err := mgr.Write(Learnings, "Some content"); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	// Clear it
	if err := mgr.Clear(Learnings); err != nil {
		t.Errorf("Clear() error = %v", err)
	}

	// Verify it's empty
	content, err := mgr.Read(Learnings)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	if content != "" {
		t.Errorf("Clear() didn't empty file, got: %q", content)
	}
}

func TestReadAll(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	mgr := NewManager(tmpDir)

	// Write some files
	if err := mgr.Write(Learnings, "learnings content"); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if err := mgr.Write(Decisions, "decisions content"); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	// Read all
	all, err := mgr.ReadAll()
	if err != nil {
		t.Errorf("ReadAll() error = %v", err)
	}

	if all[Learnings] != "learnings content" {
		t.Errorf("ReadAll() Learnings = %q, want %q", all[Learnings], "learnings content")
	}
	if all[Decisions] != "decisions content" {
		t.Errorf("ReadAll() Decisions = %q, want %q", all[Decisions], "decisions content")
	}

	// Files that don't exist should be skipped
	if _, exists := all[RecallFailures]; exists {
		t.Error("ReadAll() should skip non-existent files")
	}
}

func TestLogSuccess(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	mgr := NewManager(tmpDir)

	if err := mgr.LogSuccess("F001", "completed successfully"); err != nil {
		t.Errorf("LogSuccess() error = %v", err)
	}

	content, err := mgr.Read(Learnings)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	if !strings.Contains(content, "SUCCESS") {
		t.Error("LogSuccess() missing SUCCESS prefix")
	}
	if !strings.Contains(content, "F001") {
		t.Error("LogSuccess() missing feature ID")
	}
	if !strings.Contains(content, "completed successfully") {
		t.Error("LogSuccess() missing message")
	}
}

func TestLogFailure(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	mgr := NewManager(tmpDir)

	if err := mgr.LogFailure("F002", "test failed"); err != nil {
		t.Errorf("LogFailure() error = %v", err)
	}

	content, err := mgr.Read(RecallFailures)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	if !strings.Contains(content, "FAILURE") {
		t.Error("LogFailure() missing FAILURE prefix")
	}
	if !strings.Contains(content, "F002") {
		t.Error("LogFailure() missing feature ID")
	}
	if !strings.Contains(content, "test failed") {
		t.Error("LogFailure() missing message")
	}
}

func TestLogDecision(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	mgr := NewManager(tmpDir)

	if err := mgr.LogDecision("Decided to use Go for performance"); err != nil {
		t.Errorf("LogDecision() error = %v", err)
	}

	content, err := mgr.Read(Decisions)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	if !strings.Contains(content, "Decided to use Go for performance") {
		t.Error("LogDecision() missing decision text")
	}
}

func TestAddConstraint(t *testing.T) {
	tmpDir, cleanup := setupTestDir(t)
	defer cleanup()

	mgr := NewManager(tmpDir)

	if err := mgr.AddConstraint("No files over 500 lines"); err != nil {
		t.Errorf("AddConstraint() error = %v", err)
	}

	content, err := mgr.Read(ProjectConstraints)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	if !strings.Contains(content, "- No files over 500 lines") {
		t.Errorf("AddConstraint() missing constraint, got: %s", content)
	}
}

func TestValidFiles(t *testing.T) {
	files := ValidFiles()
	if len(files) != 4 {
		t.Errorf("ValidFiles() returned %d files, want 4", len(files))
	}

	expected := map[File]bool{
		ProjectConstraints: false,
		Decisions:          false,
		Learnings:          false,
		RecallFailures:     false,
	}

	for _, f := range files {
		if _, ok := expected[f]; ok {
			expected[f] = true
		}
	}

	for f, found := range expected {
		if !found {
			t.Errorf("ValidFiles() missing %s", f)
		}
	}
}

func TestIsValidFile(t *testing.T) {
	tests := []struct {
		filename string
		want     bool
	}{
		{"project_constraints.md", true},
		{"decisions.md", true},
		{"learnings.md", true},
		{"recall_failures.md", true},
		{"invalid.md", false},
		{"", false},
		{"project_constraints", false},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			if got := IsValidFile(tt.filename); got != tt.want {
				t.Errorf("IsValidFile(%q) = %v, want %v", tt.filename, got, tt.want)
			}
		})
	}
}

func TestFilePath(t *testing.T) {
	mgr := NewManager("/my/project")
	path := mgr.FilePath(Learnings)
	expected := filepath.Join("/my/project", ".agent", "memory", "learnings.md")
	if path != expected {
		t.Errorf("FilePath() = %s, want %s", path, expected)
	}
}

func TestMemoryDir(t *testing.T) {
	mgr := NewManager("/my/project")
	dir := mgr.MemoryDir()
	expected := filepath.Join("/my/project", ".agent", "memory")
	if dir != expected {
		t.Errorf("MemoryDir() = %s, want %s", dir, expected)
	}
}

func TestWriteCreatesDirectory(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "memory-nodir-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Don't create the .agent/memory directory - Write should create it
	mgr := NewManager(tmpDir)

	if err := mgr.Write(Learnings, "test"); err != nil {
		t.Errorf("Write() should create directory, got error: %v", err)
	}

	// Verify file was created
	if !mgr.Exists(Learnings) {
		t.Error("Write() didn't create file")
	}
}

func TestAppendCreatesDirectory(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "memory-nodir-append-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Don't create the .agent/memory directory - Append should create it
	mgr := NewManager(tmpDir)

	if err := mgr.Append(RecallFailures, "test failure"); err != nil {
		t.Errorf("Append() should create directory, got error: %v", err)
	}

	// Verify file was created
	if !mgr.Exists(RecallFailures) {
		t.Error("Append() didn't create file")
	}
}
