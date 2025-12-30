// Package runner provides session execution and prompt building for Claude Code.
package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// InitSession errors.
var (
	ErrNoDescription       = errors.New("project description is required for init session")
	ErrInitSessionFailed   = errors.New("init session failed")
	ErrFeatureListNotFound = errors.New("feature_list.json was not created")
)

// InitConfig holds configuration for an initialization session.
type InitConfig struct {
	// ProjectName is the name of the project.
	ProjectName string

	// ProjectPath is the path to the project directory.
	ProjectPath string

	// Language is the programming language/stack (e.g., "go", "python", "node").
	Language string

	// Description is the project description used to generate features.
	Description string

	// Model is the Claude model to use (e.g., "sonnet", "opus").
	Model string

	// Timeout is the maximum duration for the init session.
	// Init sessions often need more time, so default should be generous.
	Timeout time.Duration

	// Stdout is where to write stdout output.
	// If nil, uses os.Stdout.
	Stdout io.Writer

	// Stderr is where to write stderr output.
	// If nil, uses os.Stderr.
	Stderr io.Writer
}

// DefaultInitConfig returns an InitConfig with sensible defaults.
func DefaultInitConfig() InitConfig {
	return InitConfig{
		Model:   "sonnet",
		Timeout: 30 * time.Minute, // Init sessions can take a while
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
	}
}

// InitResult holds the result of an initialization session.
type InitResult struct {
	// Success indicates if the init session completed successfully.
	Success bool

	// Duration is how long the session took.
	Duration time.Duration

	// FeatureListCreated indicates if feature_list.json was created.
	FeatureListCreated bool

	// AppSpecCreated indicates if specs/app_spec.md was created.
	AppSpecCreated bool

	// InitScriptCreated indicates if init.sh was created.
	InitScriptCreated bool

	// Error contains any error that occurred.
	Error error
}

// FilesCreated returns the count of expected files that were created.
func (r *InitResult) FilesCreated() int {
	count := 0
	if r.FeatureListCreated {
		count++
	}
	if r.AppSpecCreated {
		count++
	}
	if r.InitScriptCreated {
		count++
	}
	return count
}

// InitSession runs an initialization session to create feature_list.json,
// app_spec.md, and init.sh from a project description.
type InitSession struct {
	runner *Runner
}

// NewInitSession creates a new InitSession with the default runner.
func NewInitSession() *InitSession {
	return &InitSession{
		runner: NewRunner(),
	}
}

// NewInitSessionWithRunner creates a new InitSession with a custom runner.
// This is useful for testing.
func NewInitSessionWithRunner(r *Runner) *InitSession {
	return &InitSession{
		runner: r,
	}
}

// Run executes the initialization session.
func (s *InitSession) Run(ctx context.Context, cfg InitConfig) *InitResult {
	result := &InitResult{}
	startTime := time.Now()

	// Validate configuration
	if cfg.Description == "" {
		result.Error = ErrNoDescription
		return result
	}

	// Ensure project path exists
	if cfg.ProjectPath == "" {
		cfg.ProjectPath = "."
	}
	absPath, err := filepath.Abs(cfg.ProjectPath)
	if err != nil {
		result.Error = fmt.Errorf("invalid project path: %w", err)
		return result
	}
	cfg.ProjectPath = absPath

	// Create specs directory if it doesn't exist
	specsDir := filepath.Join(cfg.ProjectPath, "specs")
	if err := os.MkdirAll(specsDir, 0755); err != nil {
		result.Error = fmt.Errorf("failed to create specs directory: %w", err)
		return result
	}

	// Build the init prompt
	pb := NewPromptBuilder(cfg.ProjectName, cfg.ProjectPath, cfg.Language)
	prompt := pb.InitPrompt(cfg.Description)

	// Configure the session
	sessionCfg := SessionConfig{
		Model:          cfg.Model,
		Prompt:         prompt,
		WorkDir:        cfg.ProjectPath,
		Timeout:        cfg.Timeout,
		PermissionMode: "bypassPermissions",
		Stdout:         cfg.Stdout,
		Stderr:         cfg.Stderr,
	}

	// Run the session
	sessionResult := s.runner.Run(ctx, sessionCfg)
	result.Duration = time.Since(startTime)

	// Check session result
	if !sessionResult.Success() {
		result.Error = fmt.Errorf("%w: %v", ErrInitSessionFailed, sessionResult.Error)
		return result
	}

	// Verify expected files were created
	result.FeatureListCreated = fileExists(filepath.Join(cfg.ProjectPath, "feature_list.json"))
	result.AppSpecCreated = fileExists(filepath.Join(cfg.ProjectPath, "specs", "app_spec.md"))
	result.InitScriptCreated = fileExists(filepath.Join(cfg.ProjectPath, "init.sh"))

	// Success requires at least feature_list.json
	if !result.FeatureListCreated {
		result.Error = ErrFeatureListNotFound
		return result
	}

	result.Success = true
	return result
}

// fileExists checks if a file exists and is not a directory.
func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// RunInit is a convenience function to run an init session with common defaults.
func RunInit(ctx context.Context, projectPath, projectName, language, description, model string) *InitResult {
	cfg := DefaultInitConfig()
	cfg.ProjectPath = projectPath
	cfg.ProjectName = projectName
	cfg.Language = language
	cfg.Description = description
	if model != "" {
		cfg.Model = model
	}

	session := NewInitSession()
	return session.Run(ctx, cfg)
}
