// Package git provides Git operations via exec.
package git

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ErrGitNotInstalled is returned when git is not found in PATH.
var ErrGitNotInstalled = errors.New("git is not installed or not in PATH")

// Git provides Git operations for a repository.
type Git struct {
	repoPath string
}

// New creates a new Git instance for the given repository path.
func New(repoPath string) *Git {
	return &Git{repoPath: repoPath}
}

// IsInstalled checks if git is available in PATH.
func IsInstalled() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

// run executes a git command and returns the output.
func (g *Git) run(args ...string) (string, error) {
	if !IsInstalled() {
		return "", ErrGitNotInstalled
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = g.repoPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", args[0], errMsg)
	}

	return strings.TrimSpace(stdout.String()), nil
}

// Init initializes a new git repository.
func (g *Git) Init() error {
	_, err := g.run("init")
	return err
}

// Add stages files for commit.
// Pass "." to add all files, or specific paths.
func (g *Git) Add(paths ...string) error {
	if len(paths) == 0 {
		paths = []string{"."}
	}
	args := append([]string{"add"}, paths...)
	_, err := g.run(args...)
	return err
}

// Commit creates a commit with the given message.
func (g *Git) Commit(message string) error {
	_, err := g.run("commit", "-m", message)
	return err
}

// Diff returns the diff output.
// If staged is true, shows staged changes (--cached).
// Otherwise shows unstaged changes.
func (g *Git) Diff(staged bool) (string, error) {
	args := []string{"diff"}
	if staged {
		args = append(args, "--cached")
	}
	return g.run(args...)
}

// Log returns the git log output.
// limit specifies the maximum number of commits to show (0 for unlimited).
func (g *Git) Log(limit int) (string, error) {
	args := []string{"log", "--oneline"}
	if limit > 0 {
		args = append(args, fmt.Sprintf("-n%d", limit))
	}
	return g.run(args...)
}

// Status returns the git status output.
func (g *Git) Status() (string, error) {
	return g.run("status", "--short")
}

// IsRepo checks if the path is inside a git repository.
func (g *Git) IsRepo() bool {
	_, err := g.run("rev-parse", "--git-dir")
	return err == nil
}
