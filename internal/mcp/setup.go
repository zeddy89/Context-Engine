// Package mcp provides MCP (Model Context Protocol) server management.
package mcp

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// SetupResult represents the result of setting up an MCP server.
type SetupResult struct {
	// ServerName is the name of the server that was set up.
	ServerName string
	// Success indicates whether the setup was successful.
	Success bool
	// AlreadyExists indicates whether the server was already configured.
	AlreadyExists bool
	// Error contains any error message if setup failed.
	Error string
}

// SetupOptions configures how MCP servers are set up.
type SetupOptions struct {
	// Scope specifies the configuration scope (local, user, or project).
	// Defaults to "local" if empty.
	Scope string
	// ProjectPath is the working directory for the claude command.
	// If empty, uses current directory.
	ProjectPath string
	// DryRun if true, doesn't actually run the commands.
	DryRun bool
}

// DefaultSetupOptions returns SetupOptions with default values.
func DefaultSetupOptions() SetupOptions {
	return SetupOptions{
		Scope:       "local",
		ProjectPath: "",
		DryRun:      false,
	}
}

// SetupPreset sets up all MCP servers for a given preset.
// Returns results for each server setup attempt.
func SetupPreset(ctx context.Context, presetName string, opts SetupOptions) ([]SetupResult, error) {
	preset := GetPreset(presetName)
	if preset == nil {
		return nil, fmt.Errorf("unknown preset: %s", presetName)
	}

	results := make([]SetupResult, 0, len(preset.Servers))
	for _, server := range preset.Servers {
		result := AddServer(ctx, server, opts)
		results = append(results, result)
	}

	return results, nil
}

// AddServer adds a single MCP server using the 'claude mcp add' command.
// It handles already-exists errors gracefully.
func AddServer(ctx context.Context, server ServerConfig, opts SetupOptions) SetupResult {
	result := SetupResult{
		ServerName: server.Name,
	}

	if opts.DryRun {
		result.Success = true
		return result
	}

	// Build the command arguments
	args := buildAddArgs(server, opts)

	cmd := exec.CommandContext(ctx, "claude", args...)
	if opts.ProjectPath != "" {
		cmd.Dir = opts.ProjectPath
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		// Check if it's an "already exists" error
		stderrStr := stderr.String()
		stdoutStr := stdout.String()
		combinedOutput := stderrStr + stdoutStr

		if isAlreadyExistsError(combinedOutput) {
			result.Success = true
			result.AlreadyExists = true
			return result
		}

		result.Success = false
		result.Error = fmt.Sprintf("failed to add server: %v: %s", err, combinedOutput)
		return result
	}

	result.Success = true
	return result
}

// buildAddArgs constructs the arguments for 'claude mcp add'.
func buildAddArgs(server ServerConfig, opts SetupOptions) []string {
	args := []string{"mcp", "add"}

	// Add scope option
	scope := opts.Scope
	if scope == "" {
		scope = "local"
	}
	args = append(args, "--scope", scope)

	// Add transport (always stdio for our presets)
	args = append(args, "--transport", "stdio")

	// Add server name
	args = append(args, server.Name)

	// Add command
	args = append(args, server.Command)

	// Add arguments
	args = append(args, server.Args...)

	return args
}

// isAlreadyExistsError checks if the error indicates the server already exists.
func isAlreadyExistsError(output string) bool {
	output = strings.ToLower(output)
	return strings.Contains(output, "already exists") ||
		strings.Contains(output, "already configured") ||
		strings.Contains(output, "already added") ||
		strings.Contains(output, "already been added")
}

// VerifyServer checks if an MCP server is properly configured.
// It runs 'claude mcp list' and checks if the server appears in the output.
func VerifyServer(ctx context.Context, serverName string, opts SetupOptions) (bool, error) {
	args := []string{"mcp", "list"}

	cmd := exec.CommandContext(ctx, "claude", args...)
	if opts.ProjectPath != "" {
		cmd.Dir = opts.ProjectPath
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return false, fmt.Errorf("failed to list MCP servers: %v: %s", err, stderr.String())
	}

	// Check if server name appears in the output
	output := stdout.String()
	return strings.Contains(output, serverName), nil
}

// VerifyPreset verifies that all servers in a preset are configured.
// Returns a map of server name to verification status.
func VerifyPreset(ctx context.Context, presetName string, opts SetupOptions) (map[string]bool, error) {
	preset := GetPreset(presetName)
	if preset == nil {
		return nil, fmt.Errorf("unknown preset: %s", presetName)
	}

	results := make(map[string]bool, len(preset.Servers))
	for _, server := range preset.Servers {
		verified, err := VerifyServer(ctx, server.Name, opts)
		if err != nil {
			// If verification fails, mark as not verified but continue
			results[server.Name] = false
			continue
		}
		results[server.Name] = verified
	}

	return results, nil
}

// RemoveServer removes an MCP server using the 'claude mcp remove' command.
func RemoveServer(ctx context.Context, serverName string, opts SetupOptions) error {
	args := []string{"mcp", "remove"}

	// Add scope option
	scope := opts.Scope
	if scope == "" {
		scope = "local"
	}
	args = append(args, "--scope", scope)
	args = append(args, serverName)

	cmd := exec.CommandContext(ctx, "claude", args...)
	if opts.ProjectPath != "" {
		cmd.Dir = opts.ProjectPath
	}

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("failed to remove server %s: %v: %s", serverName, err, stderr.String())
	}

	return nil
}

// SetupSummary provides a summary of setup results.
type SetupSummary struct {
	// Total is the total number of servers attempted.
	Total int
	// Succeeded is the number of servers successfully set up.
	Succeeded int
	// AlreadyExisted is the number of servers that were already configured.
	AlreadyExisted int
	// Failed is the number of servers that failed to set up.
	Failed int
	// Errors contains error messages for failed servers.
	Errors []string
}

// SummarizeResults creates a summary from setup results.
func SummarizeResults(results []SetupResult) SetupSummary {
	summary := SetupSummary{
		Total:  len(results),
		Errors: make([]string, 0),
	}

	for _, r := range results {
		if r.Success {
			summary.Succeeded++
			if r.AlreadyExists {
				summary.AlreadyExisted++
			}
		} else {
			summary.Failed++
			if r.Error != "" {
				summary.Errors = append(summary.Errors, fmt.Sprintf("%s: %s", r.ServerName, r.Error))
			}
		}
	}

	return summary
}
