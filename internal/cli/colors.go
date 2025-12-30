package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
)

var useColors = true

func init() {
	// Disable colors if not a terminal or NO_COLOR is set
	if os.Getenv("NO_COLOR") != "" {
		useColors = false
	}
	// Check if stdout is a terminal
	fi, _ := os.Stdout.Stat()
	if (fi.Mode() & os.ModeCharDevice) == 0 {
		useColors = false
	}
}

func colorize(color, s string) string {
	if !useColors {
		return s
	}
	return color + s + colorReset
}

// Color functions
func Red(s string) string    { return colorize(colorRed, s) }
func Green(s string) string  { return colorize(colorGreen, s) }
func Yellow(s string) string { return colorize(colorYellow, s) }
func Blue(s string) string   { return colorize(colorBlue, s) }
func Purple(s string) string { return colorize(colorPurple, s) }
func Cyan(s string) string   { return colorize(colorCyan, s) }
func White(s string) string  { return colorize(colorWhite, s) }
func Bold(s string) string   { return colorize(colorBold, s) }
func Dim(s string) string    { return colorize(colorDim, s) }

// Status helpers
func Success(msg string) {
	fmt.Printf("%s %s\n", Green("✓"), msg)
}

func Warning(msg string) {
	fmt.Printf("%s %s\n", Yellow("⚠"), msg)
}

func Error(msg string) {
	fmt.Printf("%s %s\n", Red("✗"), msg)
}

func Info(msg string) {
	fmt.Printf("%s %s\n", Cyan("→"), msg)
}

func Working(msg string) {
	fmt.Printf("%s %s\n", Blue("⟳"), msg)
}

// Progress bar
func ProgressBar(current, total int, width int) string {
	if total == 0 {
		return "[" + repeat("░", width) + "] 0%"
	}
	
	percent := float64(current) / float64(total)
	filled := int(percent * float64(width))
	empty := width - filled
	
	bar := "[" + Green(repeat("█", filled)) + repeat("░", empty) + "]"
	return fmt.Sprintf("%s %d%% (%d/%d)", bar, int(percent*100), current, total)
}

func repeat(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}

// Header
func Header(title string) {
	width := 60
	line := repeat("═", width)
	fmt.Println(Green(line))
	padding := (width - len(title)) / 2
	fmt.Printf("%s%s%s\n", repeat(" ", padding), Green(title), repeat(" ", padding))
	fmt.Println(Green(line))
}

// Spinner represents a terminal spinner for long-running operations
type Spinner struct {
	frames   []string
	message  string
	index    int
	done     chan struct{}
	stopped  bool
	interval time.Duration
}

// SpinnerFrames are the animation frames for the spinner
var SpinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// NewSpinner creates a new spinner with the given message
func NewSpinner(message string) *Spinner {
	return &Spinner{
		frames:   SpinnerFrames,
		message:  message,
		index:    0,
		done:     make(chan struct{}),
		stopped:  false,
		interval: 80 * time.Millisecond,
	}
}

// Start begins the spinner animation
func (s *Spinner) Start() {
	if !useColors {
		fmt.Printf("%s...\n", s.message)
		return
	}
	go func() {
		for {
			select {
			case <-s.done:
				return
			default:
				frame := s.frames[s.index]
				fmt.Printf("\r%s %s", Cyan(frame), s.message)
				s.index = (s.index + 1) % len(s.frames)
				time.Sleep(s.interval)
			}
		}
	}()
}

// Stop stops the spinner and clears the line
func (s *Spinner) Stop() {
	if s.stopped {
		return
	}
	s.stopped = true
	close(s.done)
	if useColors {
		fmt.Print("\r\033[K") // Clear line
	}
}

// StopSuccess stops the spinner with a success message
func (s *Spinner) StopSuccess(msg string) {
	s.Stop()
	Success(msg)
}

// StopError stops the spinner with an error message
func (s *Spinner) StopError(msg string) {
	s.Stop()
	Error(msg)
}

// Prompt displays a prompt and reads user input
func Prompt(question string) (string, error) {
	fmt.Printf("%s %s: ", Cyan("?"), question)
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(answer), nil
}

// Confirm asks a yes/no question and returns the boolean result
func Confirm(question string) (bool, error) {
	fmt.Printf("%s %s [y/N]: ", Cyan("?"), question)
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes", nil
}

// Select presents options and returns the selected index
func Select(question string, options []string) (int, error) {
	fmt.Printf("%s %s\n", Cyan("?"), question)
	for i, opt := range options {
		fmt.Printf("  %s %s\n", Yellow(fmt.Sprintf("[%d]", i+1)), opt)
	}
	fmt.Print("Enter selection: ")

	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil {
		return -1, err
	}

	var selection int
	_, err = fmt.Sscanf(strings.TrimSpace(answer), "%d", &selection)
	if err != nil {
		return -1, fmt.Errorf("invalid selection: %w", err)
	}

	if selection < 1 || selection > len(options) {
		return -1, fmt.Errorf("selection out of range: %d", selection)
	}

	return selection - 1, nil
}
