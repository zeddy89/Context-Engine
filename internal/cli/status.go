package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/zeddy89/context-engine/internal/features"
)

var jsonOutput bool

var statusCmd = &cobra.Command{
	Use:   "status [path]",
	Short: "Show project status",
	Long:  `Display feature completion status for a project.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runStatus,
}

func init() {
	statusCmd.Flags().BoolVar(&jsonOutput, "json", false, "output as JSON")
}

func runStatus(cmd *cobra.Command, args []string) error {
	return runStatusWithWriter(cmd.OutOrStdout(), args)
}

func runStatusWithWriter(w io.Writer, args []string) error {
	projectPath := "."
	if len(args) > 0 {
		projectPath = args[0]
	}

	featureListPath := filepath.Join(projectPath, "feature_list.json")
	fl, err := features.ParseFeatureList(featureListPath)
	if err != nil {
		return fmt.Errorf("loading feature list: %w", err)
	}

	status := fl.Status()

	if jsonOutput {
		return outputJSON(w, status)
	}

	return outputHuman(w, projectPath, status)
}

func outputJSON(w io.Writer, status features.Status) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(status)
}

func outputHuman(w io.Writer, projectPath string, status features.Status) error {
	fmt.Fprintln(w, Green("═══════════════════════════════════════════════════════════"))
	fmt.Fprintln(w, Green("  Context Engine - Project Status"))
	fmt.Fprintln(w, Green("═══════════════════════════════════════════════════════════"))

	fmt.Fprintf(w, "\n%s Project: %s\n\n", Cyan("→"), projectPath)

	fmt.Fprintf(w, "  %s\n\n", ProgressBar(status.Completed, status.Total, 30))

	fmt.Fprintf(w, "  %s Completed:    %d\n", Green("✓"), status.Completed)
	fmt.Fprintf(w, "  %s Remaining:    %d\n", Cyan("○"), status.Remaining)
	fmt.Fprintf(w, "  %s Blocked:      %d\n", Red("✗"), status.Blocked)
	fmt.Fprintf(w, "  %s Needs Review: %d\n", Yellow("⚠"), status.NeedsReview)
	fmt.Fprintf(w, "  %s Total:        %d\n\n", Blue("∑"), status.Total)

	return nil
}

// SetUseColors allows tests to disable color output
func SetUseColors(enabled bool) {
	useColors = enabled
}

// GetUseColors returns the current color setting
func GetUseColors() bool {
	return useColors
}
