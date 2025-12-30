// Package runner provides session execution and prompt building for Claude Code.
package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// LanguageType represents the detected project language.
type LanguageType string

const (
	LangGo     LanguageType = "go"
	LangPython LanguageType = "python"
	LangNode   LanguageType = "node"
	LangRust   LanguageType = "rust"
	LangUnknown LanguageType = "unknown"
)

// TestResult holds the result of running tests.
type TestResult struct {
	// Language is the detected project language.
	Language LanguageType

	// Command is the test command that was executed.
	Command string

	// Args are the arguments passed to the test command.
	Args []string

	// Passed indicates if all tests passed.
	Passed bool

	// Output is the combined stdout/stderr output from the test run.
	Output string

	// Duration is how long the tests took to run.
	Duration time.Duration

	// Error contains any error that occurred during test execution.
	Error error

	// TotalTests is the number of tests that were run (if detectable).
	TotalTests int

	// PassedTests is the number of tests that passed (if detectable).
	PassedTests int

	// FailedTests is the number of tests that failed (if detectable).
	FailedTests int
}

// VerificationResult holds the complete verification result.
type VerificationResult struct {
	// TestResult contains the test execution result.
	TestResult *TestResult

	// FeatureComplete indicates if the feature appears to be complete.
	// This is determined by tests passing and no obvious issues.
	FeatureComplete bool

	// CommitFound indicates if a completion commit was found for the feature.
	CommitFound bool

	// FeatureID is the ID of the feature being verified.
	FeatureID string

	// Notes contains any additional notes about the verification.
	Notes []string
}

// Verifier handles post-session verification.
type Verifier struct {
	// projectPath is the path to the project being verified.
	projectPath string

	// timeout is the maximum time to wait for tests to complete.
	timeout time.Duration
}

// NewVerifier creates a new Verifier for the given project path.
func NewVerifier(projectPath string) *Verifier {
	return &Verifier{
		projectPath: projectPath,
		timeout:     10 * time.Minute,
	}
}

// WithTimeout sets the test timeout and returns the verifier for chaining.
func (v *Verifier) WithTimeout(timeout time.Duration) *Verifier {
	v.timeout = timeout
	return v
}

// DetectLanguage detects the project language based on marker files.
func (v *Verifier) DetectLanguage() LanguageType {
	return DetectLanguage(v.projectPath)
}

// DetectLanguage detects the project language based on marker files.
func DetectLanguage(projectPath string) LanguageType {
	markers := map[LanguageType][]string{
		LangGo:     {"go.mod", "go.sum"},
		LangPython: {"pyproject.toml", "setup.py", "requirements.txt", "Pipfile"},
		LangNode:   {"package.json"},
		LangRust:   {"Cargo.toml"},
	}

	// Check each language's markers
	for lang, files := range markers {
		for _, f := range files {
			path := filepath.Join(projectPath, f)
			if _, err := os.Stat(path); err == nil {
				return lang
			}
		}
	}

	return LangUnknown
}

// GetTestCommand returns the appropriate test command for the detected language.
func (v *Verifier) GetTestCommand() (string, []string, error) {
	return GetTestCommand(v.projectPath)
}

// GetTestCommand returns the test command and args for a project.
func GetTestCommand(projectPath string) (string, []string, error) {
	lang := DetectLanguage(projectPath)
	return GetTestCommandForLanguage(lang, projectPath)
}

// GetTestCommandForLanguage returns the test command for a specific language.
func GetTestCommandForLanguage(lang LanguageType, projectPath string) (string, []string, error) {
	switch lang {
	case LangGo:
		return "go", []string{"test", "-v", "./..."}, nil

	case LangPython:
		// Check for pytest first
		if hasPytest(projectPath) {
			return "pytest", []string{"-v"}, nil
		}
		// Fall back to unittest, trying python3 first then python
		pythonCmd := findPythonCommand()
		return pythonCmd, []string{"-m", "unittest", "discover", "-v"}, nil

	case LangNode:
		// Check if npm test script exists
		return "npm", []string{"test"}, nil

	case LangRust:
		return "cargo", []string{"test"}, nil

	case LangUnknown:
		return "", nil, fmt.Errorf("could not detect project language")
	}

	return "", nil, fmt.Errorf("unsupported language: %s", lang)
}

// hasPytest checks if pytest is configured for the project.
func hasPytest(projectPath string) bool {
	// Check for pytest.ini
	if _, err := os.Stat(filepath.Join(projectPath, "pytest.ini")); err == nil {
		return true
	}

	// Check for pyproject.toml with pytest
	pyproject := filepath.Join(projectPath, "pyproject.toml")
	if data, err := os.ReadFile(pyproject); err == nil {
		if strings.Contains(string(data), "pytest") {
			return true
		}
	}

	// Check for conftest.py
	if _, err := os.Stat(filepath.Join(projectPath, "conftest.py")); err == nil {
		return true
	}

	return false
}

// findPythonCommand returns the available Python command (python3 or python).
func findPythonCommand() string {
	// Prefer python3
	if _, err := exec.LookPath("python3"); err == nil {
		return "python3"
	}
	// Fall back to python
	return "python"
}

// RunTests executes the test suite for the project.
func (v *Verifier) RunTests(ctx context.Context) *TestResult {
	result := &TestResult{
		Language: v.DetectLanguage(),
	}

	startTime := time.Now()

	// Get test command
	cmd, args, err := v.GetTestCommand()
	if err != nil {
		result.Error = err
		result.Duration = time.Since(startTime)
		return result
	}

	result.Command = cmd
	result.Args = args

	// Apply timeout
	if v.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, v.timeout)
		defer cancel()
	}

	// Run the tests
	testCmd := exec.CommandContext(ctx, cmd, args...)
	testCmd.Dir = v.projectPath

	var output bytes.Buffer
	testCmd.Stdout = &output
	testCmd.Stderr = &output

	err = testCmd.Run()
	result.Duration = time.Since(startTime)
	result.Output = output.String()

	if err != nil {
		result.Error = err
		result.Passed = false
		// Try to parse output for test counts even on failure
		v.parseTestOutput(result)
		return result
	}

	result.Passed = true
	v.parseTestOutput(result)

	return result
}

// parseTestOutput attempts to extract test counts from the output.
func (v *Verifier) parseTestOutput(result *TestResult) {
	switch result.Language {
	case LangGo:
		parseGoTestOutput(result)
	case LangPython:
		parsePythonTestOutput(result)
	case LangNode:
		parseNodeTestOutput(result)
	case LangRust:
		parseRustTestOutput(result)
	}
}

// parseGoTestOutput parses Go test output for test counts.
func parseGoTestOutput(result *TestResult) {
	lines := strings.Split(result.Output, "\n")
	passed := 0
	failed := 0

	// Look for "--- PASS:" and "--- FAIL:" lines
	passRe := regexp.MustCompile(`--- PASS:`)
	failRe := regexp.MustCompile(`--- FAIL:`)

	for _, line := range lines {
		if passRe.MatchString(line) {
			passed++
		}
		if failRe.MatchString(line) {
			failed++
		}
	}

	result.PassedTests = passed
	result.FailedTests = failed
	result.TotalTests = passed + failed
}

// parsePythonTestOutput parses Python test output for test counts.
func parsePythonTestOutput(result *TestResult) {
	// pytest format: "5 passed, 2 failed"
	pytestRe := regexp.MustCompile(`(\d+) passed`)
	pytestFailRe := regexp.MustCompile(`(\d+) failed`)

	if matches := pytestRe.FindStringSubmatch(result.Output); len(matches) > 1 {
		fmt.Sscanf(matches[1], "%d", &result.PassedTests)
	}
	if matches := pytestFailRe.FindStringSubmatch(result.Output); len(matches) > 1 {
		fmt.Sscanf(matches[1], "%d", &result.FailedTests)
	}

	// unittest format: "Ran 10 tests"
	unittestRe := regexp.MustCompile(`Ran (\d+) tests?`)
	if matches := unittestRe.FindStringSubmatch(result.Output); len(matches) > 1 {
		fmt.Sscanf(matches[1], "%d", &result.TotalTests)
		if result.Passed {
			result.PassedTests = result.TotalTests
		}
	}

	if result.TotalTests == 0 {
		result.TotalTests = result.PassedTests + result.FailedTests
	}
}

// parseNodeTestOutput parses Node.js test output for test counts.
func parseNodeTestOutput(result *TestResult) {
	// Jest format: "Tests:       3 passed, 2 failed, 5 total"
	jestRe := regexp.MustCompile(`Tests:\s+(\d+) passed(?:, (\d+) failed)?`)
	if matches := jestRe.FindStringSubmatch(result.Output); len(matches) > 1 {
		fmt.Sscanf(matches[1], "%d", &result.PassedTests)
		if len(matches) > 2 && matches[2] != "" {
			fmt.Sscanf(matches[2], "%d", &result.FailedTests)
		}
	}

	// Mocha format: "5 passing" "2 failing"
	mochaPassRe := regexp.MustCompile(`(\d+) passing`)
	mochaFailRe := regexp.MustCompile(`(\d+) failing`)
	if matches := mochaPassRe.FindStringSubmatch(result.Output); len(matches) > 1 {
		fmt.Sscanf(matches[1], "%d", &result.PassedTests)
	}
	if matches := mochaFailRe.FindStringSubmatch(result.Output); len(matches) > 1 {
		fmt.Sscanf(matches[1], "%d", &result.FailedTests)
	}

	result.TotalTests = result.PassedTests + result.FailedTests
}

// parseRustTestOutput parses Rust test output for test counts.
func parseRustTestOutput(result *TestResult) {
	// Rust format: "test result: ok. 5 passed; 0 failed"
	rustRe := regexp.MustCompile(`test result: \w+\. (\d+) passed; (\d+) failed`)
	if matches := rustRe.FindStringSubmatch(result.Output); len(matches) > 2 {
		fmt.Sscanf(matches[1], "%d", &result.PassedTests)
		fmt.Sscanf(matches[2], "%d", &result.FailedTests)
	}

	result.TotalTests = result.PassedTests + result.FailedTests
}

// Verify performs a complete verification of the session.
func (v *Verifier) Verify(ctx context.Context, featureID string) *VerificationResult {
	result := &VerificationResult{
		FeatureID: featureID,
		Notes:     []string{},
	}

	// Run tests
	result.TestResult = v.RunTests(ctx)

	// Check for feature completion
	result.FeatureComplete = v.checkFeatureComplete(result.TestResult, featureID)

	// Check for completion commit
	result.CommitFound = v.checkCompletionCommit(featureID)

	// Add notes based on results
	if result.TestResult.Error != nil {
		result.Notes = append(result.Notes, fmt.Sprintf("Test error: %v", result.TestResult.Error))
	}

	if result.TestResult.Passed && !result.CommitFound {
		result.Notes = append(result.Notes, "Tests passed but no completion commit found")
	}

	return result
}

// checkFeatureComplete determines if the feature appears complete.
func (v *Verifier) checkFeatureComplete(testResult *TestResult, featureID string) bool {
	// Tests must pass for feature to be complete
	if !testResult.Passed {
		return false
	}

	// If we have test counts, ensure some tests actually ran
	if testResult.TotalTests > 0 && testResult.PassedTests == 0 {
		return false
	}

	return true
}

// checkCompletionCommit checks if a completion commit exists for the feature.
func (v *Verifier) checkCompletionCommit(featureID string) bool {
	// Look for "session: completed FXXX" in git log
	cmd := exec.Command("git", "log", "--oneline", "--grep=session: completed "+featureID)
	cmd.Dir = v.projectPath

	output, err := cmd.Output()
	if err != nil {
		return false
	}

	return len(strings.TrimSpace(string(output))) > 0
}

// Success returns true if verification was successful.
func (r *VerificationResult) Success() bool {
	return r.TestResult != nil && r.TestResult.Passed && r.FeatureComplete
}

// Summary returns a human-readable summary of the verification.
func (r *VerificationResult) Summary() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Feature: %s\n", r.FeatureID))

	if r.TestResult != nil {
		sb.WriteString(fmt.Sprintf("Language: %s\n", r.TestResult.Language))
		sb.WriteString(fmt.Sprintf("Test Command: %s %s\n", r.TestResult.Command, strings.Join(r.TestResult.Args, " ")))

		if r.TestResult.Passed {
			sb.WriteString("Tests: PASSED\n")
		} else {
			sb.WriteString("Tests: FAILED\n")
		}

		if r.TestResult.TotalTests > 0 {
			sb.WriteString(fmt.Sprintf("  Passed: %d/%d\n", r.TestResult.PassedTests, r.TestResult.TotalTests))
			if r.TestResult.FailedTests > 0 {
				sb.WriteString(fmt.Sprintf("  Failed: %d\n", r.TestResult.FailedTests))
			}
		}

		sb.WriteString(fmt.Sprintf("Duration: %v\n", r.TestResult.Duration.Round(time.Millisecond)))
	}

	if r.FeatureComplete {
		sb.WriteString("Feature Complete: Yes\n")
	} else {
		sb.WriteString("Feature Complete: No\n")
	}

	if r.CommitFound {
		sb.WriteString("Commit Found: Yes\n")
	} else {
		sb.WriteString("Commit Found: No\n")
	}

	for _, note := range r.Notes {
		sb.WriteString(fmt.Sprintf("Note: %s\n", note))
	}

	return sb.String()
}
