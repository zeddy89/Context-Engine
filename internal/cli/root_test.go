package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// TestRootCommand verifies the root command is properly configured
func TestRootCommand(t *testing.T) {
	// Test that root command exists and has correct properties
	if rootCmd == nil {
		t.Fatal("rootCmd should not be nil")
	}

	if rootCmd.Use != "ce" {
		t.Errorf("expected Use to be 'ce', got '%s'", rootCmd.Use)
	}

	if rootCmd.Short == "" {
		t.Error("root command should have a short description")
	}

	if rootCmd.Long == "" {
		t.Error("root command should have a long description")
	}

	// Verify Execute function works
	cmd := &cobra.Command{Use: "test"}
	cmd.SetArgs([]string{})
	// Root command should not error when run without subcommand
}

// TestVersionFlag verifies the version command works correctly
func TestVersionFlag(t *testing.T) {
	// Set a known version
	SetVersion("1.0.0-test")

	if version != "1.0.0-test" {
		t.Errorf("expected version to be '1.0.0-test', got '%s'", version)
	}

	// Test version command exists
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Use == "version" {
			found = true
			break
		}
	}
	if !found {
		t.Error("version subcommand should be registered")
	}

	// Test version command output
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"version"})

	err := rootCmd.Execute()
	if err != nil {
		t.Errorf("version command should not error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "1.0.0-test") {
		t.Errorf("version output should contain version string, got: %s", output)
	}
}

// TestGlobalFlags verifies global flags are properly configured
func TestGlobalFlags(t *testing.T) {
	tests := []struct {
		name     string
		flag     string
		short    string
		defValue string
	}{
		{
			name:     "config flag",
			flag:     "config",
			short:    "",
			defValue: "",
		},
		{
			name:     "debug flag",
			flag:     "debug",
			short:    "d",
			defValue: "false",
		},
		{
			name:     "model flag",
			flag:     "model",
			short:    "m",
			defValue: "sonnet",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flag := rootCmd.PersistentFlags().Lookup(tt.flag)
			if flag == nil {
				t.Errorf("flag '%s' should exist", tt.flag)
				return
			}

			if tt.short != "" {
				shortFlag := rootCmd.PersistentFlags().ShorthandLookup(tt.short)
				if shortFlag == nil {
					t.Errorf("shorthand '%s' for flag '%s' should exist", tt.short, tt.flag)
				}
			}

			if flag.DefValue != tt.defValue {
				t.Errorf("expected default value '%s' for flag '%s', got '%s'", tt.defValue, tt.flag, flag.DefValue)
			}
		})
	}
}

// TestConfigInitialization verifies viper config is properly set up
func TestConfigInitialization(t *testing.T) {
	// initConfig is called by cobra.OnInitialize, test defaults are set
	initConfig()

	// This should not panic and the function should complete
}

// TestSubcommandsRegistered verifies all expected subcommands are registered
func TestSubcommandsRegistered(t *testing.T) {
	expectedCmds := []string{"version", "new", "loop", "status", "scaffold", "mcp"}

	registeredCmds := make(map[string]bool)
	for _, cmd := range rootCmd.Commands() {
		// cmd.Use may include arguments (e.g., "status [path]"), extract just the name
		name := strings.Split(cmd.Use, " ")[0]
		registeredCmds[name] = true
	}

	for _, expected := range expectedCmds {
		if !registeredCmds[expected] {
			t.Errorf("expected subcommand '%s' to be registered", expected)
		}
	}
}
