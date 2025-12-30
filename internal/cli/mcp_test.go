package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestMCPPreset(t *testing.T) {
	tests := []struct {
		name        string
		preset      string
		dryRun      bool
		wantErr     bool
		wantContain []string
	}{
		{
			name:    "valid preset web with dry run",
			preset:  "web",
			dryRun:  true,
			wantErr: false,
			wantContain: []string{
				"Applying MCP preset: web",
				"Dry run",
				"puppeteer",
				"fetch",
			},
		},
		{
			name:    "valid preset docs with dry run",
			preset:  "docs",
			dryRun:  true,
			wantErr: false,
			wantContain: []string{
				"Applying MCP preset: docs",
				"context7",
			},
		},
		{
			name:        "invalid preset",
			preset:      "nonexistent",
			dryRun:      true,
			wantErr:     true,
			wantContain: []string{"unknown preset"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetOut(&stdout)

			// Set dry run mode
			mcpDryRun = tt.dryRun
			mcpScope = "local"

			err := runMCPPreset(cmd, []string{tt.preset})

			if (err != nil) != tt.wantErr {
				t.Errorf("runMCPPreset() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			output := stdout.String()
			if err != nil {
				output = err.Error()
			}

			for _, want := range tt.wantContain {
				if !strings.Contains(output, want) {
					t.Errorf("Output should contain %q:\n%s", want, output)
				}
			}
		})
	}

	// Reset flags
	mcpDryRun = false
	mcpScope = "local"
}

func TestMCPAdd(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		dryRun      bool
		wantErr     bool
		wantContain []string
	}{
		{
			name:    "add server with dry run",
			args:    []string{"fetch", "uvx", "mcp-server-fetch"},
			dryRun:  true,
			wantErr: false,
			wantContain: []string{
				"Adding MCP server: fetch",
				"Dry run",
				"claude mcp add",
				"fetch",
				"uvx",
			},
		},
		{
			name:    "add server with args and dry run",
			args:    []string{"puppeteer", "npx", "-y", "@anthropic/mcp-server-puppeteer"},
			dryRun:  true,
			wantErr: false,
			wantContain: []string{
				"Adding MCP server: puppeteer",
				"npx",
				"@anthropic/mcp-server-puppeteer",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetOut(&stdout)

			// Set dry run mode
			mcpDryRun = tt.dryRun
			mcpScope = "local"

			err := runMCPAdd(cmd, tt.args)

			if (err != nil) != tt.wantErr {
				t.Errorf("runMCPAdd() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			output := stdout.String()
			for _, want := range tt.wantContain {
				if !strings.Contains(output, want) {
					t.Errorf("Output should contain %q:\n%s", want, output)
				}
			}
		})
	}

	// Reset flags
	mcpDryRun = false
	mcpScope = "local"
}

func TestMCPList(t *testing.T) {
	var stdout bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&stdout)

	err := runMCPList(cmd, []string{})
	if err != nil {
		t.Errorf("runMCPList() error = %v", err)
		return
	}

	output := stdout.String()

	// Should list all presets
	expectedPresets := []string{
		"web",
		"fullstack",
		"data",
		"devops",
		"rust",
		"python",
		"node",
		"docs",
	}

	for _, preset := range expectedPresets {
		if !strings.Contains(output, preset) {
			t.Errorf("Output should contain preset %q:\n%s", preset, output)
		}
	}

	// Should show usage hint
	if !strings.Contains(output, "ce mcp preset") {
		t.Errorf("Output should contain usage hint:\n%s", output)
	}

	// Should show server descriptions
	if !strings.Contains(output, "Servers:") {
		t.Errorf("Output should list servers:\n%s", output)
	}
}

func TestMCPCommands(t *testing.T) {
	// Test that the MCP command structure is correct
	if mcpCmd.Use != "mcp" {
		t.Errorf("mcpCmd.Use = %q, want %q", mcpCmd.Use, "mcp")
	}

	// Check subcommands are registered
	subcommands := mcpCmd.Commands()
	if len(subcommands) != 3 {
		t.Errorf("Expected 3 subcommands, got %d", len(subcommands))
	}

	// Verify each subcommand
	foundPreset, foundAdd, foundList := false, false, false
	for _, cmd := range subcommands {
		switch cmd.Use {
		case "preset <name>":
			foundPreset = true
		case "add <name> <command> [args...]":
			foundAdd = true
		case "list":
			foundList = true
		}
	}

	if !foundPreset {
		t.Error("Expected 'preset' subcommand")
	}
	if !foundAdd {
		t.Error("Expected 'add' subcommand")
	}
	if !foundList {
		t.Error("Expected 'list' subcommand")
	}
}

func TestMCPPresetFlags(t *testing.T) {
	// Test that flags are properly configured
	scopeFlag := mcpPresetCmd.Flags().Lookup("scope")
	if scopeFlag == nil {
		t.Error("Expected 'scope' flag on preset command")
	}
	if scopeFlag.DefValue != "local" {
		t.Errorf("scope flag default = %q, want %q", scopeFlag.DefValue, "local")
	}

	dryRunFlag := mcpPresetCmd.Flags().Lookup("dry-run")
	if dryRunFlag == nil {
		t.Error("Expected 'dry-run' flag on preset command")
	}
}

func TestMCPAddFlags(t *testing.T) {
	// Test that flags are properly configured
	scopeFlag := mcpAddCmd.Flags().Lookup("scope")
	if scopeFlag == nil {
		t.Error("Expected 'scope' flag on add command")
	}

	dryRunFlag := mcpAddCmd.Flags().Lookup("dry-run")
	if dryRunFlag == nil {
		t.Error("Expected 'dry-run' flag on add command")
	}
}
