// Package runner provides session execution and prompt building for Claude Code.
package runner

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"time"
)

// Session execution errors.
var (
	ErrSessionTimeout  = errors.New("session timed out")
	ErrSessionCanceled = errors.New("session was canceled")
	ErrClaudeNotFound  = errors.New("claude command not found in PATH")
)

// SessionConfig holds configuration for a Claude Code session.
type SessionConfig struct {
	// Model is the Claude model to use (e.g., "sonnet", "opus").
	Model string

	// Prompt is the prompt to send to Claude Code.
	Prompt string

	// WorkDir is the working directory for the session.
	// If empty, uses the current directory.
	WorkDir string

	// Timeout is the maximum duration for the session.
	// If zero, no timeout is applied.
	Timeout time.Duration

	// PermissionMode controls how Claude handles permissions.
	// Common values: "bypassPermissions", "default".
	PermissionMode string

	// Stdout is where to write stdout output.
	// If nil, uses os.Stdout.
	Stdout io.Writer

	// Stderr is where to write stderr output.
	// If nil, uses os.Stderr.
	Stderr io.Writer

	// ExtraArgs are additional arguments to pass to the claude command.
	ExtraArgs []string
}

// DefaultSessionConfig returns a SessionConfig with sensible defaults.
func DefaultSessionConfig() SessionConfig {
	return SessionConfig{
		Model:          "sonnet",
		PermissionMode: "bypassPermissions",
		Stdout:         os.Stdout,
		Stderr:         os.Stderr,
	}
}

// SessionResult holds the result of a session execution.
type SessionResult struct {
	// ExitCode is the exit code from the claude command.
	// 0 indicates success.
	ExitCode int

	// Duration is how long the session took to execute.
	Duration time.Duration

	// TimedOut indicates if the session was killed due to timeout.
	TimedOut bool

	// Canceled indicates if the session was canceled via context.
	Canceled bool

	// Error contains any error that occurred during execution.
	Error error
}

// Success returns true if the session completed successfully.
func (r *SessionResult) Success() bool {
	return r.ExitCode == 0 && r.Error == nil && !r.TimedOut && !r.Canceled
}

// Runner executes Claude Code sessions.
type Runner struct {
	// claudePath is the path to the claude executable.
	// If empty, "claude" is used (looks up in PATH).
	claudePath string
}

// NewRunner creates a new Runner.
func NewRunner() *Runner {
	return &Runner{
		claudePath: "claude",
	}
}

// NewRunnerWithPath creates a new Runner with a custom claude path.
// This is useful for testing or when claude is not in PATH.
func NewRunnerWithPath(claudePath string) *Runner {
	return &Runner{
		claudePath: claudePath,
	}
}

// IsClaudeInstalled checks if the claude command is available.
func (r *Runner) IsClaudeInstalled() bool {
	_, err := exec.LookPath(r.claudePath)
	return err == nil
}

// Run executes a Claude Code session with the given configuration.
// It streams output to the configured writers and returns the result.
func (r *Runner) Run(ctx context.Context, cfg SessionConfig) *SessionResult {
	result := &SessionResult{}
	startTime := time.Now()

	// Apply timeout if configured
	var cancel context.CancelFunc
	if cfg.Timeout > 0 {
		ctx, cancel = context.WithTimeout(ctx, cfg.Timeout)
		defer cancel()
	}

	// Build command arguments
	args := r.buildArgs(cfg)

	// Create command with context
	cmd := exec.CommandContext(ctx, r.claudePath, args...)

	// Set working directory
	if cfg.WorkDir != "" {
		cmd.Dir = cfg.WorkDir
	}

	// Set output streams
	if cfg.Stdout != nil {
		cmd.Stdout = cfg.Stdout
	} else {
		cmd.Stdout = os.Stdout
	}
	if cfg.Stderr != nil {
		cmd.Stderr = cfg.Stderr
	} else {
		cmd.Stderr = os.Stderr
	}

	// Run the command
	err := cmd.Run()

	// Calculate duration
	result.Duration = time.Since(startTime)

	// Handle errors
	if err != nil {
		result.Error = err

		// Check for context errors (timeout or cancellation)
		if ctx.Err() != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				result.TimedOut = true
				result.Error = ErrSessionTimeout
			} else if errors.Is(ctx.Err(), context.Canceled) {
				result.Canceled = true
				result.Error = ErrSessionCanceled
			}
		}

		// Extract exit code if available
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			// Non-exit error (e.g., command not found)
			result.ExitCode = -1
			if errors.Is(err, exec.ErrNotFound) {
				result.Error = ErrClaudeNotFound
			}
		}
	}

	return result
}

// buildArgs constructs the command-line arguments for the claude command.
func (r *Runner) buildArgs(cfg SessionConfig) []string {
	args := make([]string, 0, 10)

	// Add model flag
	if cfg.Model != "" {
		args = append(args, "--model", cfg.Model)
	}

	// Add permission mode
	if cfg.PermissionMode != "" {
		args = append(args, "--permission-mode", cfg.PermissionMode)
	}

	// Add prompt
	if cfg.Prompt != "" {
		args = append(args, "-p", cfg.Prompt)
	}

	// Add any extra arguments
	args = append(args, cfg.ExtraArgs...)

	return args
}

// RunWithPrompt is a convenience method for running a session with just a prompt.
// It uses default configuration values.
func (r *Runner) RunWithPrompt(ctx context.Context, prompt string) *SessionResult {
	cfg := DefaultSessionConfig()
	cfg.Prompt = prompt
	return r.Run(ctx, cfg)
}

// RunFeatureSession runs a session for implementing a feature.
// It applies recommended settings for feature implementation.
func (r *Runner) RunFeatureSession(ctx context.Context, prompt, workDir string, timeout time.Duration) *SessionResult {
	cfg := DefaultSessionConfig()
	cfg.Prompt = prompt
	cfg.WorkDir = workDir
	cfg.Timeout = timeout
	cfg.PermissionMode = "bypassPermissions"
	return r.Run(ctx, cfg)
}

// SessionRunner is an interface for running sessions.
// This allows for mocking in tests.
type SessionRunner interface {
	Run(ctx context.Context, cfg SessionConfig) *SessionResult
	IsClaudeInstalled() bool
}

// Ensure Runner implements SessionRunner.
var _ SessionRunner = (*Runner)(nil)
