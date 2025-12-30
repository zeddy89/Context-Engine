package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsInstalled(t *testing.T) {
	// Git should be installed on most dev machines
	// This test documents the expected behavior
	if !IsInstalled() {
		t.Skip("git not installed, skipping test")
	}
}

func TestGitNotInstalled(t *testing.T) {
	// We can't easily test this without modifying PATH
	// but we can verify ErrGitNotInstalled exists
	if ErrGitNotInstalled == nil {
		t.Error("ErrGitNotInstalled should not be nil")
	}
	if ErrGitNotInstalled.Error() != "git is not installed or not in PATH" {
		t.Errorf("unexpected error message: %s", ErrGitNotInstalled.Error())
	}
}

func TestGitInit(t *testing.T) {
	if !IsInstalled() {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	g := New(dir)

	err := g.Init()
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Verify .git directory was created
	gitDir := filepath.Join(dir, ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		t.Error("expected .git directory to exist after init")
	}

	// Verify IsRepo returns true
	if !g.IsRepo() {
		t.Error("expected IsRepo to return true after init")
	}
}

func TestGitCommit(t *testing.T) {
	if !IsInstalled() {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	g := New(dir)

	// Init repo
	if err := g.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Configure git user for the test repo
	cmd := exec.Command("git", "config", "user.email", "test@example.com")
	cmd.Dir = dir
	cmd.Run()
	cmd = exec.Command("git", "config", "user.name", "Test User")
	cmd.Dir = dir
	cmd.Run()

	// Create a file
	testFile := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(testFile, []byte("hello"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Add and commit
	if err := g.Add("."); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	if err := g.Commit("test commit"); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Verify commit exists in log
	log, err := g.Log(1)
	if err != nil {
		t.Fatalf("Log failed: %v", err)
	}
	if !strings.Contains(log, "test commit") {
		t.Errorf("expected log to contain 'test commit', got: %s", log)
	}
}

func TestGitDiff(t *testing.T) {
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

	// Create, add, and commit initial file
	testFile := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(testFile, []byte("hello"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	g.Add(".")
	g.Commit("initial")

	// Modify file
	if err := os.WriteFile(testFile, []byte("hello world"), 0644); err != nil {
		t.Fatalf("failed to modify test file: %v", err)
	}

	// Get unstaged diff
	diff, err := g.Diff(false)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}
	if !strings.Contains(diff, "hello world") {
		t.Errorf("expected diff to show changes, got: %s", diff)
	}

	// Stage changes
	g.Add(".")

	// Get staged diff
	diff, err = g.Diff(true)
	if err != nil {
		t.Fatalf("Diff --cached failed: %v", err)
	}
	if !strings.Contains(diff, "hello world") {
		t.Errorf("expected staged diff to show changes, got: %s", diff)
	}
}

func TestGitStatus(t *testing.T) {
	if !IsInstalled() {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	g := New(dir)

	// Init repo
	if err := g.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Create an untracked file
	testFile := filepath.Join(dir, "new.txt")
	if err := os.WriteFile(testFile, []byte("new"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Get status
	status, err := g.Status()
	if err != nil {
		t.Fatalf("Status failed: %v", err)
	}
	if !strings.Contains(status, "new.txt") {
		t.Errorf("expected status to show new.txt, got: %s", status)
	}
}

func TestIsRepo(t *testing.T) {
	if !IsInstalled() {
		t.Skip("git not installed")
	}

	// Non-repo directory
	dir := t.TempDir()
	g := New(dir)
	if g.IsRepo() {
		t.Error("expected IsRepo to return false for non-repo")
	}

	// After init
	g.Init()
	if !g.IsRepo() {
		t.Error("expected IsRepo to return true after init")
	}
}

func TestGitLog(t *testing.T) {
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

	// Create multiple commits
	for i := 1; i <= 3; i++ {
		testFile := filepath.Join(dir, "test.txt")
		if err := os.WriteFile(testFile, []byte(string(rune('a'+i))), 0644); err != nil {
			t.Fatalf("failed to create test file: %v", err)
		}
		g.Add(".")
		g.Commit("commit " + string(rune('0'+i)))
	}

	// Test log with limit
	log, err := g.Log(2)
	if err != nil {
		t.Fatalf("Log failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(log), "\n")
	if len(lines) != 2 {
		t.Errorf("expected 2 log entries, got %d: %s", len(lines), log)
	}

	// Test log without limit (0)
	log, err = g.Log(0)
	if err != nil {
		t.Fatalf("Log failed: %v", err)
	}
	lines = strings.Split(strings.TrimSpace(log), "\n")
	if len(lines) != 3 {
		t.Errorf("expected 3 log entries, got %d: %s", len(lines), log)
	}
}

func TestAddSpecificPaths(t *testing.T) {
	if !IsInstalled() {
		t.Skip("git not installed")
	}

	dir := t.TempDir()
	g := New(dir)

	if err := g.Init(); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// Create two files
	file1 := filepath.Join(dir, "file1.txt")
	file2 := filepath.Join(dir, "file2.txt")
	os.WriteFile(file1, []byte("file1"), 0644)
	os.WriteFile(file2, []byte("file2"), 0644)

	// Add only file1
	if err := g.Add("file1.txt"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	// Check status - file2 should be untracked, file1 should be staged
	status, _ := g.Status()
	if !strings.Contains(status, "A  file1.txt") && !strings.Contains(status, "A file1.txt") {
		// Different git versions format differently
		if !strings.Contains(status, "file1.txt") {
			t.Errorf("expected file1.txt to be staged, got: %s", status)
		}
	}
	if !strings.Contains(status, "??") || !strings.Contains(status, "file2.txt") {
		t.Errorf("expected file2.txt to still be untracked, got: %s", status)
	}
}
