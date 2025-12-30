package mcp

import (
	"context"
	"testing"
)

func TestMCPAdd(t *testing.T) {
	tests := []struct {
		name     string
		server   ServerConfig
		opts     SetupOptions
		wantArgs []string
	}{
		{
			name: "basic server add",
			server: ServerConfig{
				Name:    "test-server",
				Command: "npx",
				Args:    []string{"-y", "test-mcp-server"},
			},
			opts: DefaultSetupOptions(),
			wantArgs: []string{
				"mcp", "add",
				"--scope", "local",
				"--transport", "stdio",
				"test-server",
				"npx", "-y", "test-mcp-server",
			},
		},
		{
			name: "server with project scope",
			server: ServerConfig{
				Name:    "project-server",
				Command: "uvx",
				Args:    []string{"mcp-server-test"},
			},
			opts: SetupOptions{Scope: "project"},
			wantArgs: []string{
				"mcp", "add",
				"--scope", "project",
				"--transport", "stdio",
				"project-server",
				"uvx", "mcp-server-test",
			},
		},
		{
			name: "server with user scope",
			server: ServerConfig{
				Name:    "user-server",
				Command: "npx",
				Args:    []string{"-y", "@anthropic/mcp-server-test"},
			},
			opts: SetupOptions{Scope: "user"},
			wantArgs: []string{
				"mcp", "add",
				"--scope", "user",
				"--transport", "stdio",
				"user-server",
				"npx", "-y", "@anthropic/mcp-server-test",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := buildAddArgs(tt.server, tt.opts)

			if len(args) != len(tt.wantArgs) {
				t.Errorf("buildAddArgs() returned %d args, want %d", len(args), len(tt.wantArgs))
				t.Errorf("got: %v", args)
				t.Errorf("want: %v", tt.wantArgs)
				return
			}

			for i, arg := range args {
				if arg != tt.wantArgs[i] {
					t.Errorf("buildAddArgs()[%d] = %q, want %q", i, arg, tt.wantArgs[i])
				}
			}
		})
	}
}

func TestMCPAlreadyExists(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   bool
	}{
		{
			name:   "already exists message",
			output: "Error: Server 'test' already exists",
			want:   true,
		},
		{
			name:   "already configured message",
			output: "MCP server is already configured",
			want:   true,
		},
		{
			name:   "already added message",
			output: "Server test has already been added",
			want:   true,
		},
		{
			name:   "case insensitive",
			output: "ERROR: SERVER ALREADY EXISTS",
			want:   true,
		},
		{
			name:   "not an already exists error",
			output: "Error: Command not found",
			want:   false,
		},
		{
			name:   "empty output",
			output: "",
			want:   false,
		},
		{
			name:   "success message",
			output: "Server added successfully",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isAlreadyExistsError(tt.output)
			if got != tt.want {
				t.Errorf("isAlreadyExistsError(%q) = %v, want %v", tt.output, got, tt.want)
			}
		})
	}
}

func TestSetupResultDryRun(t *testing.T) {
	server := ServerConfig{
		Name:    "test-server",
		Command: "npx",
		Args:    []string{"-y", "test-mcp"},
	}

	opts := SetupOptions{
		DryRun: true,
	}

	result := AddServer(context.Background(), server, opts)

	if !result.Success {
		t.Error("DryRun should always succeed")
	}

	if result.ServerName != "test-server" {
		t.Errorf("ServerName = %q, want %q", result.ServerName, "test-server")
	}

	if result.AlreadyExists {
		t.Error("DryRun should not set AlreadyExists")
	}
}

func TestSetupPresetUnknown(t *testing.T) {
	_, err := SetupPreset(context.Background(), "nonexistent-preset", DefaultSetupOptions())
	if err == nil {
		t.Error("SetupPreset with unknown preset should return error")
	}
}

func TestSetupPresetDryRun(t *testing.T) {
	opts := SetupOptions{
		DryRun: true,
	}

	results, err := SetupPreset(context.Background(), "web", opts)
	if err != nil {
		t.Fatalf("SetupPreset failed: %v", err)
	}

	// Web preset should have at least 2 servers
	if len(results) < 2 {
		t.Errorf("SetupPreset returned %d results, want at least 2", len(results))
	}

	// All results should be successful in dry run mode
	for _, r := range results {
		if !r.Success {
			t.Errorf("Server %s should succeed in dry run mode", r.ServerName)
		}
	}
}

func TestDefaultSetupOptions(t *testing.T) {
	opts := DefaultSetupOptions()

	if opts.Scope != "local" {
		t.Errorf("Default Scope = %q, want %q", opts.Scope, "local")
	}

	if opts.ProjectPath != "" {
		t.Errorf("Default ProjectPath = %q, want empty", opts.ProjectPath)
	}

	if opts.DryRun {
		t.Error("Default DryRun should be false")
	}
}

func TestSummarizeResults(t *testing.T) {
	tests := []struct {
		name    string
		results []SetupResult
		want    SetupSummary
	}{
		{
			name: "all success",
			results: []SetupResult{
				{ServerName: "s1", Success: true},
				{ServerName: "s2", Success: true},
			},
			want: SetupSummary{
				Total:          2,
				Succeeded:      2,
				AlreadyExisted: 0,
				Failed:         0,
			},
		},
		{
			name: "some already exist",
			results: []SetupResult{
				{ServerName: "s1", Success: true, AlreadyExists: false},
				{ServerName: "s2", Success: true, AlreadyExists: true},
				{ServerName: "s3", Success: true, AlreadyExists: true},
			},
			want: SetupSummary{
				Total:          3,
				Succeeded:      3,
				AlreadyExisted: 2,
				Failed:         0,
			},
		},
		{
			name: "some failed",
			results: []SetupResult{
				{ServerName: "s1", Success: true},
				{ServerName: "s2", Success: false, Error: "connection error"},
				{ServerName: "s3", Success: false, Error: "command not found"},
			},
			want: SetupSummary{
				Total:          3,
				Succeeded:      1,
				AlreadyExisted: 0,
				Failed:         2,
			},
		},
		{
			name:    "empty results",
			results: []SetupResult{},
			want: SetupSummary{
				Total:          0,
				Succeeded:      0,
				AlreadyExisted: 0,
				Failed:         0,
			},
		},
		{
			name: "mixed results",
			results: []SetupResult{
				{ServerName: "s1", Success: true, AlreadyExists: false},
				{ServerName: "s2", Success: true, AlreadyExists: true},
				{ServerName: "s3", Success: false, Error: "failed"},
			},
			want: SetupSummary{
				Total:          3,
				Succeeded:      2,
				AlreadyExisted: 1,
				Failed:         1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SummarizeResults(tt.results)

			if got.Total != tt.want.Total {
				t.Errorf("Total = %d, want %d", got.Total, tt.want.Total)
			}
			if got.Succeeded != tt.want.Succeeded {
				t.Errorf("Succeeded = %d, want %d", got.Succeeded, tt.want.Succeeded)
			}
			if got.AlreadyExisted != tt.want.AlreadyExisted {
				t.Errorf("AlreadyExisted = %d, want %d", got.AlreadyExisted, tt.want.AlreadyExisted)
			}
			if got.Failed != tt.want.Failed {
				t.Errorf("Failed = %d, want %d", got.Failed, tt.want.Failed)
			}
		})
	}
}

func TestSummarizeResultsErrors(t *testing.T) {
	results := []SetupResult{
		{ServerName: "s1", Success: false, Error: "error 1"},
		{ServerName: "s2", Success: true},
		{ServerName: "s3", Success: false, Error: "error 3"},
	}

	summary := SummarizeResults(results)

	if len(summary.Errors) != 2 {
		t.Errorf("Errors count = %d, want 2", len(summary.Errors))
	}

	// Check error messages are included
	foundError1 := false
	foundError3 := false
	for _, err := range summary.Errors {
		if err == "s1: error 1" {
			foundError1 = true
		}
		if err == "s3: error 3" {
			foundError3 = true
		}
	}

	if !foundError1 {
		t.Error("Error for s1 not found in summary")
	}
	if !foundError3 {
		t.Error("Error for s3 not found in summary")
	}
}

func TestVerifyPresetUnknown(t *testing.T) {
	_, err := VerifyPreset(context.Background(), "nonexistent-preset", DefaultSetupOptions())
	if err == nil {
		t.Error("VerifyPreset with unknown preset should return error")
	}
}

func TestBuildAddArgsEmptyScope(t *testing.T) {
	server := ServerConfig{
		Name:    "test",
		Command: "npx",
		Args:    []string{"-y", "test"},
	}

	// Empty scope should default to "local"
	opts := SetupOptions{Scope: ""}
	args := buildAddArgs(server, opts)

	// Find scope argument
	for i, arg := range args {
		if arg == "--scope" && i+1 < len(args) {
			if args[i+1] != "local" {
				t.Errorf("Empty scope should default to 'local', got %q", args[i+1])
			}
			return
		}
	}

	t.Error("--scope argument not found in args")
}
