package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/zeddy89/context-engine/internal/features"
	"github.com/zeddy89/context-engine/internal/runner"
)

var (
	maxSessions int
	skipReview  bool
)

var loopCmd = &cobra.Command{
	Use:   "loop [path]",
	Short: "Run autonomous implementation loop",
	Long: `Run the autonomous implementation loop on a project.

Continuously implements features until all are complete or max sessions reached.
Uses feature_list.json to track progress.

Examples:
  ce loop                          # Run loop in current directory
  ce loop /path/to/project         # Run loop in specific project
  ce loop --max-sessions 10        # Limit to 10 sessions
  ce loop --model opus             # Use Claude Opus model
  ce loop --skip-review            # Include features marked needs_review`,
	Args: cobra.MaximumNArgs(1),
	RunE: runLoop,
}

func init() {
	loopCmd.Flags().IntVar(&maxSessions, "max-sessions", 100, "maximum sessions to run")
	loopCmd.Flags().BoolVar(&skipReview, "skip-review", false, "skip features marked needs_review")

	viper.BindPFlag("max_sessions", loopCmd.Flags().Lookup("max-sessions"))
}

func runLoop(cmd *cobra.Command, args []string) error {
	return runLoopWithIO(cmd, args, os.Stdout)
}

// runLoopWithIO is the testable version of runLoop that accepts an io.Writer.
func runLoopWithIO(cmd *cobra.Command, args []string, out io.Writer) error {
	projectPath := "."
	if len(args) > 0 {
		projectPath = args[0]
	}

	// Resolve to absolute path
	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return fmt.Errorf("resolving project path: %w", err)
	}
	projectPath = absPath

	// Determine feature list path
	featureListPath := filepath.Join(projectPath, "feature_list.json")

	// Check feature list exists
	if _, err := os.Stat(featureListPath); os.IsNotExist(err) {
		return fmt.Errorf("feature_list.json not found in %s (run 'ce init' first)", projectPath)
	}

	model := viper.GetString("model")
	maxSess := viper.GetInt("max_sessions")

	// Print header
	printLoopHeader(out, projectPath, model, maxSess, skipReview)

	// Load and display initial status
	fl, err := features.ParseFeatureList(featureListPath)
	if err != nil {
		return fmt.Errorf("loading feature list: %w", err)
	}
	printFeatureStatus(out, fl)

	// Create cancelable context for interrupt handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up interrupt handler
	interrupted := setupInterruptHandler(cancel, out)

	// Configure the loop
	cfg := runner.LoopConfig{
		ProjectPath:     projectPath,
		FeatureListPath: featureListPath,
		Model:           model,
		MaxSessions:     maxSess,
		SessionTimeout:  30 * time.Minute,
		SkipNeedsReview: skipReview,
		OnSessionStart:  createSessionStartCallback(out),
		OnSessionComplete: createSessionCompleteCallback(out),
		OnProgress:      createProgressCallback(out),
	}

	// Run the loop
	loop := runner.NewLoop(cfg)
	result := loop.Run(ctx)

	// Print final results
	printLoopResult(out, result, interrupted)

	// Return error if loop failed (but not for "all complete" or "max sessions")
	if result.Error != nil {
		if result.Error == runner.ErrAllFeaturesComplete {
			return nil
		}
		if result.Error == runner.ErrMaxSessionsReached {
			return nil
		}
		if result.Error == context.Canceled {
			return nil // User requested interrupt
		}
		return result.Error
	}

	return nil
}

// printLoopHeader prints the loop startup header.
func printLoopHeader(out io.Writer, projectPath, model string, maxSessions int, skipReview bool) {
	fmt.Fprintln(out, Green("═══════════════════════════════════════════════════════════"))
	fmt.Fprintln(out, Green("  Context Engine - Autonomous Loop"))
	fmt.Fprintln(out, Green("═══════════════════════════════════════════════════════════"))

	fmt.Fprintf(out, "\n%s Project: %s\n", Cyan("→"), projectPath)
	fmt.Fprintf(out, "  Model: %s\n", model)
	fmt.Fprintf(out, "  Max Sessions: %d\n", maxSessions)
	fmt.Fprintf(out, "  Skip Review: %v\n", skipReview)
	fmt.Fprintln(out)
}

// printFeatureStatus prints the current feature status.
func printFeatureStatus(out io.Writer, fl *features.FeatureList) {
	status := fl.Status()
	fmt.Fprintf(out, "%s Feature Status:\n", Cyan("→"))
	fmt.Fprintf(out, "  Total: %d | Completed: %d | Remaining: %d\n",
		status.Total, status.Completed, status.Remaining)
	if status.Blocked > 0 {
		fmt.Fprintf(out, "  %s Blocked: %d\n", Yellow("⚠"), status.Blocked)
	}
	if status.NeedsReview > 0 {
		fmt.Fprintf(out, "  %s Needs Review: %d\n", Yellow("⚠"), status.NeedsReview)
	}
	fmt.Fprintln(out)
}

// setupInterruptHandler sets up signal handling for graceful shutdown.
// Returns a channel that receives true when interrupted.
func setupInterruptHandler(cancel context.CancelFunc, out io.Writer) *bool {
	interrupted := false
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		interrupted = true
		fmt.Fprintf(out, "\n%s Interrupt received, finishing current session...\n", Yellow("⚠"))
		cancel()
	}()

	return &interrupted
}

// createSessionStartCallback creates the OnSessionStart callback.
func createSessionStartCallback(out io.Writer) func(*features.Feature, int) {
	return func(f *features.Feature, sessionNum int) {
		fmt.Fprintln(out)
		fmt.Fprintf(out, "%s Session %d: %s [%s]\n",
			Cyan("▶"), sessionNum, f.ID, f.Name)
		fmt.Fprintf(out, "  Complexity: %s\n", f.Complexity)
		if len(f.Dependencies) > 0 {
			fmt.Fprintf(out, "  Dependencies: %v\n", f.Dependencies)
		}
	}
}

// createSessionCompleteCallback creates the OnSessionComplete callback.
func createSessionCompleteCallback(out io.Writer) func(*runner.LoopSessionResult) {
	return func(result *runner.LoopSessionResult) {
		if result.Success() {
			fmt.Fprintf(out, "  %s Completed successfully\n", Green("✓"))
			if result.Committed {
				fmt.Fprintf(out, "  %s Committed: %s\n", Green("✓"), result.CommitMessage)
			}
		} else {
			fmt.Fprintf(out, "  %s Failed\n", Red("✗"))
			if result.Error != nil {
				fmt.Fprintf(out, "  Error: %v\n", result.Error)
			}
		}
	}
}

// createProgressCallback creates the OnProgress callback.
func createProgressCallback(out io.Writer) func(*runner.LoopStatus) {
	return func(status *runner.LoopStatus) {
		fmt.Fprintf(out, "\n%s Progress: %d sessions (%d successful, %d failed)\n",
			Cyan("→"),
			status.SessionsRun,
			status.SessionsSuccessful,
			status.SessionsFailed)
		fmt.Fprintf(out, "  Features completed this run: %d | Remaining: %d\n",
			status.FeaturesCompleted,
			status.RemainingFeatures)
	}
}

// printLoopResult prints the final loop result.
func printLoopResult(out io.Writer, result *runner.LoopResult, interrupted *bool) {
	fmt.Fprintln(out)
	fmt.Fprintln(out, Green("═══════════════════════════════════════════════════════════"))
	fmt.Fprintln(out, Green("  Loop Complete"))
	fmt.Fprintln(out, Green("═══════════════════════════════════════════════════════════"))

	status := result.Status
	fmt.Fprintf(out, "\n%s Summary:\n", Cyan("→"))
	fmt.Fprintf(out, "  Sessions Run: %d\n", status.SessionsRun)
	fmt.Fprintf(out, "  Successful: %d\n", status.SessionsSuccessful)
	fmt.Fprintf(out, "  Failed: %d\n", status.SessionsFailed)
	fmt.Fprintf(out, "  Features Completed: %d\n", status.FeaturesCompleted)
	fmt.Fprintf(out, "  Duration: %s\n", status.TotalDuration.Round(time.Second))

	if status.StopReason != "" {
		fmt.Fprintf(out, "\n%s Stop Reason: %s\n", Cyan("→"), status.StopReason)
	}

	// Print final status message
	fmt.Fprintln(out)
	if *interrupted {
		fmt.Fprintf(out, "%s Loop interrupted by user\n", Yellow("⚠"))
	} else if result.Success() {
		fmt.Fprintf(out, "%s All features completed!\n", Green("✓"))
	} else if result.Error == runner.ErrMaxSessionsReached {
		fmt.Fprintf(out, "%s Max sessions reached. Run 'ce loop' again to continue.\n", Yellow("⚠"))
	} else if result.Error == runner.ErrAllFeaturesBlocked {
		fmt.Fprintf(out, "%s All remaining features are blocked. Review and unblock to continue.\n", Red("✗"))
	} else if result.Error == runner.ErrNoImplementableFeatures {
		fmt.Fprintf(out, "%s No implementable features found. Check dependencies and blocked status.\n", Yellow("⚠"))
	} else if result.Error != nil {
		fmt.Fprintf(out, "%s Loop stopped due to error: %v\n", Red("✗"), result.Error)
	}
}
