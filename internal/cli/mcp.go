package cli

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zeddy89/context-engine/internal/mcp"
)

var (
	mcpScope   string
	mcpDryRun  bool
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Manage MCP servers",
	Long:  `Manage MCP (Model Context Protocol) server configurations.`,
}

var mcpPresetCmd = &cobra.Command{
	Use:   "preset <name>",
	Short: "Apply an MCP preset",
	Long: `Apply a predefined MCP preset.

Available presets:
  web       - Web development (browser, fetch)
  fullstack - Full-stack development (browser, database, fetch)
  data      - Data science (filesystem, fetch)
  devops    - DevOps (kubernetes, fetch)
  rust      - Rust development (filesystem, fetch)
  python    - Python development (filesystem, fetch)
  node      - Node.js development (filesystem, fetch)
  docs      - Documentation (context7, fetch)`,
	Args: cobra.ExactArgs(1),
	RunE: runMCPPreset,
}

var mcpAddCmd = &cobra.Command{
	Use:   "add <name> <command> [args...]",
	Short: "Add an MCP server",
	Long: `Add an MCP server to the configuration.

Examples:
  ce mcp add fetch uvx mcp-server-fetch
  ce mcp add puppeteer npx -y @anthropic/mcp-server-puppeteer`,
	Args: cobra.MinimumNArgs(2),
	RunE: runMCPAdd,
}

var mcpListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available MCP presets",
	Long:  `List all available MCP presets and their servers.`,
	RunE:  runMCPList,
}

func init() {
	// Add scope flag to preset and add commands
	mcpPresetCmd.Flags().StringVarP(&mcpScope, "scope", "s", "local", "configuration scope (local, user, project)")
	mcpPresetCmd.Flags().BoolVar(&mcpDryRun, "dry-run", false, "show what would be done without making changes")

	mcpAddCmd.Flags().StringVarP(&mcpScope, "scope", "s", "local", "configuration scope (local, user, project)")
	mcpAddCmd.Flags().BoolVar(&mcpDryRun, "dry-run", false, "show what would be done without making changes")

	mcpCmd.AddCommand(mcpPresetCmd)
	mcpCmd.AddCommand(mcpAddCmd)
	mcpCmd.AddCommand(mcpListCmd)
}

func runMCPPreset(cmd *cobra.Command, args []string) error {
	presetName := args[0]

	// Validate preset exists
	preset := mcp.GetPreset(presetName)
	if preset == nil {
		// List available presets
		available := mcp.ListPresets()
		sort.Strings(available)
		return fmt.Errorf("unknown preset %q. Available presets: %s", presetName, strings.Join(available, ", "))
	}

	fmt.Fprintf(cmd.OutOrStdout(), "%s Applying MCP preset: %s\n", Cyan("→"), presetName)
	fmt.Fprintf(cmd.OutOrStdout(), "  %s\n\n", Dim(preset.Description))

	if mcpDryRun {
		fmt.Fprintf(cmd.OutOrStdout(), "%s Dry run - would add the following servers:\n", Yellow("⚠"))
		for _, server := range preset.Servers {
			fmt.Fprintf(cmd.OutOrStdout(), "  • %s (%s %s)\n", server.Name, server.Command, strings.Join(server.Args, " "))
		}
		return nil
	}

	opts := mcp.SetupOptions{
		Scope:  mcpScope,
		DryRun: mcpDryRun,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	results, err := mcp.SetupPreset(ctx, presetName, opts)
	if err != nil {
		return fmt.Errorf("failed to setup preset: %w", err)
	}

	// Display results
	summary := mcp.SummarizeResults(results)

	for _, r := range results {
		if r.Success {
			if r.AlreadyExists {
				fmt.Fprintf(cmd.OutOrStdout(), "  %s %s (already configured)\n", Yellow("○"), r.ServerName)
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "  %s %s\n", Green("✓"), r.ServerName)
			}
		} else {
			fmt.Fprintf(cmd.OutOrStdout(), "  %s %s: %s\n", Red("✗"), r.ServerName, r.Error)
		}
	}

	fmt.Fprintln(cmd.OutOrStdout())

	if summary.Failed > 0 {
		return fmt.Errorf("%d server(s) failed to configure", summary.Failed)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "%s Preset %s applied successfully (%d servers)\n", Green("✓"), presetName, summary.Succeeded)
	return nil
}

func runMCPAdd(cmd *cobra.Command, args []string) error {
	serverName := args[0]
	serverCmd := args[1]
	serverArgs := args[2:]

	fmt.Fprintf(cmd.OutOrStdout(), "%s Adding MCP server: %s\n", Cyan("→"), serverName)

	if mcpDryRun {
		fmt.Fprintf(cmd.OutOrStdout(), "%s Dry run - would run: claude mcp add --scope %s --transport stdio %s %s %s\n",
			Yellow("⚠"), mcpScope, serverName, serverCmd, strings.Join(serverArgs, " "))
		return nil
	}

	server := mcp.ServerConfig{
		Name:    serverName,
		Command: serverCmd,
		Args:    serverArgs,
	}

	opts := mcp.SetupOptions{
		Scope:  mcpScope,
		DryRun: mcpDryRun,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result := mcp.AddServer(ctx, server, opts)

	if !result.Success {
		return fmt.Errorf("failed to add server: %s", result.Error)
	}

	if result.AlreadyExists {
		fmt.Fprintf(cmd.OutOrStdout(), "%s Server %s already configured\n", Yellow("○"), serverName)
	} else {
		fmt.Fprintf(cmd.OutOrStdout(), "%s Server %s added successfully\n", Green("✓"), serverName)
	}

	return nil
}

func runMCPList(cmd *cobra.Command, args []string) error {
	fmt.Fprintf(cmd.OutOrStdout(), "%s Available MCP presets:\n\n", Cyan("→"))

	presets := mcp.GetAllPresets()

	// Get sorted preset names
	names := make([]string, 0, len(presets))
	for name := range presets {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		preset := presets[name]
		fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", Bold(name))
		fmt.Fprintf(cmd.OutOrStdout(), "    %s\n", Dim(preset.Description))
		fmt.Fprintf(cmd.OutOrStdout(), "    Servers:\n")
		for _, server := range preset.Servers {
			fmt.Fprintf(cmd.OutOrStdout(), "      • %s - %s\n", server.Name, server.Description)
		}
		fmt.Fprintln(cmd.OutOrStdout())
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Use %s to apply a preset.\n", Cyan("ce mcp preset <name>"))
	return nil
}
