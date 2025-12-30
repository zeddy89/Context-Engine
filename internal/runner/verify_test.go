package runner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		name     string
		files    map[string]string
		expected LanguageType
	}{
		{
			name:     "Go project",
			files:    map[string]string{"go.mod": "module test"},
			expected: LangGo,
		},
		{
			name:     "Python project with pyproject.toml",
			files:    map[string]string{"pyproject.toml": "[project]"},
			expected: LangPython,
		},
		{
			name:     "Python project with requirements.txt",
			files:    map[string]string{"requirements.txt": "pytest"},
			expected: LangPython,
		},
		{
			name:     "Node project",
			files:    map[string]string{"package.json": "{}"},
			expected: LangNode,
		},
		{
			name:     "Rust project",
			files:    map[string]string{"Cargo.toml": "[package]"},
			expected: LangRust,
		},
		{
			name:     "Unknown project",
			files:    map[string]string{"README.md": "# Hello"},
			expected: LangUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			// Create marker files
			for name, content := range tt.files {
				path := filepath.Join(tmpDir, name)
				if err := os.WriteFile(path, []byte(content), 0644); err != nil {
					t.Fatalf("failed to create file: %v", err)
				}
			}

			lang := DetectLanguage(tmpDir)
			if lang != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, lang)
			}
		})
	}
}

func TestGetTestCommandForLanguage(t *testing.T) {
	tests := []struct {
		name         string
		lang         LanguageType
		expectedCmds []string // Allow multiple valid commands
		expectedErr  bool
	}{
		{
			name:         "Go",
			lang:         LangGo,
			expectedCmds: []string{"go"},
		},
		{
			name:         "Python",
			lang:         LangPython,
			expectedCmds: []string{"python", "python3"}, // Either is valid
		},
		{
			name:         "Node",
			lang:         LangNode,
			expectedCmds: []string{"npm"},
		},
		{
			name:         "Rust",
			lang:         LangRust,
			expectedCmds: []string{"cargo"},
		},
		{
			name:        "Unknown",
			lang:        LangUnknown,
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			cmd, _, err := GetTestCommandForLanguage(tt.lang, tmpDir)

			if tt.expectedErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			// Check if cmd matches any expected command
			found := false
			for _, expected := range tt.expectedCmds {
				if cmd == expected {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected one of %v, got %q", tt.expectedCmds, cmd)
			}
		})
	}
}

func TestHasPytest(t *testing.T) {
	tests := []struct {
		name     string
		files    map[string]string
		expected bool
	}{
		{
			name:     "pytest.ini exists",
			files:    map[string]string{"pytest.ini": "[pytest]"},
			expected: true,
		},
		{
			name:     "conftest.py exists",
			files:    map[string]string{"conftest.py": "# pytest config"},
			expected: true,
		},
		{
			name:     "pyproject.toml with pytest",
			files:    map[string]string{"pyproject.toml": "[tool.pytest]"},
			expected: true,
		},
		{
			name:     "no pytest config",
			files:    map[string]string{"setup.py": "from setuptools import setup"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()

			for name, content := range tt.files {
				path := filepath.Join(tmpDir, name)
				if err := os.WriteFile(path, []byte(content), 0644); err != nil {
					t.Fatalf("failed to create file: %v", err)
				}
			}

			result := hasPytest(tmpDir)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestParseGoTestOutput(t *testing.T) {
	result := &TestResult{
		Language: LangGo,
		Output: `=== RUN   TestFoo
--- PASS: TestFoo (0.00s)
=== RUN   TestBar
--- PASS: TestBar (0.00s)
=== RUN   TestBaz
--- FAIL: TestBaz (0.00s)
FAIL
`,
	}

	parseGoTestOutput(result)

	if result.PassedTests != 2 {
		t.Errorf("expected 2 passed, got %d", result.PassedTests)
	}
	if result.FailedTests != 1 {
		t.Errorf("expected 1 failed, got %d", result.FailedTests)
	}
	if result.TotalTests != 3 {
		t.Errorf("expected 3 total, got %d", result.TotalTests)
	}
}

func TestParsePythonTestOutput(t *testing.T) {
	tests := []struct {
		name       string
		output     string
		passed     bool
		wantPassed int
		wantFailed int
		wantTotal  int
	}{
		{
			name:       "pytest output",
			output:     "5 passed, 2 failed in 1.23s",
			passed:     false,
			wantPassed: 5,
			wantFailed: 2,
			wantTotal:  7,
		},
		{
			name:       "unittest output",
			output:     "Ran 10 tests in 0.5s\n\nOK",
			passed:     true,
			wantPassed: 10,
			wantFailed: 0,
			wantTotal:  10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := &TestResult{
				Language: LangPython,
				Output:   tt.output,
				Passed:   tt.passed,
			}

			parsePythonTestOutput(result)

			if result.PassedTests != tt.wantPassed {
				t.Errorf("expected %d passed, got %d", tt.wantPassed, result.PassedTests)
			}
			if result.FailedTests != tt.wantFailed {
				t.Errorf("expected %d failed, got %d", tt.wantFailed, result.FailedTests)
			}
			if result.TotalTests != tt.wantTotal {
				t.Errorf("expected %d total, got %d", tt.wantTotal, result.TotalTests)
			}
		})
	}
}

func TestParseNodeTestOutput(t *testing.T) {
	tests := []struct {
		name       string
		output     string
		wantPassed int
		wantFailed int
	}{
		{
			name:       "jest output",
			output:     "Tests:       3 passed, 2 failed, 5 total",
			wantPassed: 3,
			wantFailed: 2,
		},
		{
			name:       "mocha output",
			output:     "  5 passing (1s)\n  2 failing",
			wantPassed: 5,
			wantFailed: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := &TestResult{
				Language: LangNode,
				Output:   tt.output,
			}

			parseNodeTestOutput(result)

			if result.PassedTests != tt.wantPassed {
				t.Errorf("expected %d passed, got %d", tt.wantPassed, result.PassedTests)
			}
			if result.FailedTests != tt.wantFailed {
				t.Errorf("expected %d failed, got %d", tt.wantFailed, result.FailedTests)
			}
		})
	}
}

func TestParseRustTestOutput(t *testing.T) {
	result := &TestResult{
		Language: LangRust,
		Output:   "test result: ok. 5 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out",
	}

	parseRustTestOutput(result)

	if result.PassedTests != 5 {
		t.Errorf("expected 5 passed, got %d", result.PassedTests)
	}
	if result.FailedTests != 0 {
		t.Errorf("expected 0 failed, got %d", result.FailedTests)
	}
	if result.TotalTests != 5 {
		t.Errorf("expected 5 total, got %d", result.TotalTests)
	}
}

// TestVerifyGo tests verification with a real Go project.
func TestVerifyGo(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a minimal Go project
	goMod := `module testproject

go 1.22
`
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0644); err != nil {
		t.Fatalf("failed to create go.mod: %v", err)
	}

	// Create a simple Go file
	mainGo := `package main

func Add(a, b int) int {
	return a + b
}
`
	if err := os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte(mainGo), 0644); err != nil {
		t.Fatalf("failed to create main.go: %v", err)
	}

	// Create a test file
	testGo := `package main

import "testing"

func TestAdd(t *testing.T) {
	result := Add(2, 3)
	if result != 5 {
		t.Errorf("expected 5, got %d", result)
	}
}
`
	if err := os.WriteFile(filepath.Join(tmpDir, "main_test.go"), []byte(testGo), 0644); err != nil {
		t.Fatalf("failed to create main_test.go: %v", err)
	}

	v := NewVerifier(tmpDir)
	ctx := context.Background()

	// Test language detection
	lang := v.DetectLanguage()
	if lang != LangGo {
		t.Errorf("expected LangGo, got %s", lang)
	}

	// Run tests
	result := v.RunTests(ctx)

	if result.Error != nil {
		t.Errorf("unexpected error: %v", result.Error)
	}
	if !result.Passed {
		t.Error("expected tests to pass")
	}
	if result.Language != LangGo {
		t.Errorf("expected LangGo, got %s", result.Language)
	}
	if result.Duration == 0 {
		t.Error("expected non-zero duration")
	}
}

// TestVerifyPython tests verification with a Python project.
func TestVerifyPython(t *testing.T) {
	// Skip if Python is not available
	if _, err := LookPath("python"); err != nil {
		if _, err := LookPath("python3"); err != nil {
			t.Skip("Python not found, skipping test")
		}
	}

	tmpDir := t.TempDir()

	// Create a Python project marker
	if err := os.WriteFile(filepath.Join(tmpDir, "requirements.txt"), []byte("# empty"), 0644); err != nil {
		t.Fatalf("failed to create requirements.txt: %v", err)
	}

	// Create a simple Python module
	moduleCode := `def add(a, b):
    return a + b
`
	if err := os.WriteFile(filepath.Join(tmpDir, "calc.py"), []byte(moduleCode), 0644); err != nil {
		t.Fatalf("failed to create calc.py: %v", err)
	}

	// Create a test file
	testCode := `import unittest
from calc import add

class TestCalc(unittest.TestCase):
    def test_add(self):
        self.assertEqual(add(2, 3), 5)

if __name__ == '__main__':
    unittest.main()
`
	if err := os.WriteFile(filepath.Join(tmpDir, "test_calc.py"), []byte(testCode), 0644); err != nil {
		t.Fatalf("failed to create test_calc.py: %v", err)
	}

	v := NewVerifier(tmpDir)
	ctx := context.Background()

	// Test language detection
	lang := v.DetectLanguage()
	if lang != LangPython {
		t.Errorf("expected LangPython, got %s", lang)
	}

	// Run tests
	result := v.RunTests(ctx)

	if result.Error != nil {
		t.Logf("Test output: %s", result.Output)
		t.Errorf("unexpected error: %v", result.Error)
	}
	if !result.Passed {
		t.Logf("Test output: %s", result.Output)
		t.Error("expected tests to pass")
	}
}

// TestVerifyRust tests verification with a Rust project.
func TestVerifyRust(t *testing.T) {
	// Skip if cargo is not available
	if _, err := LookPath("cargo"); err != nil {
		t.Skip("Cargo not found, skipping test")
	}

	tmpDir := t.TempDir()

	// Create a minimal Cargo.toml
	cargoToml := `[package]
name = "testproject"
version = "0.1.0"
edition = "2021"
`
	if err := os.WriteFile(filepath.Join(tmpDir, "Cargo.toml"), []byte(cargoToml), 0644); err != nil {
		t.Fatalf("failed to create Cargo.toml: %v", err)
	}

	// Create src directory and lib.rs
	srcDir := filepath.Join(tmpDir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatalf("failed to create src dir: %v", err)
	}

	libRs := `pub fn add(a: i32, b: i32) -> i32 {
    a + b
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_add() {
        assert_eq!(add(2, 3), 5);
    }
}
`
	if err := os.WriteFile(filepath.Join(srcDir, "lib.rs"), []byte(libRs), 0644); err != nil {
		t.Fatalf("failed to create lib.rs: %v", err)
	}

	v := NewVerifier(tmpDir)
	ctx := context.Background()

	// Test language detection
	lang := v.DetectLanguage()
	if lang != LangRust {
		t.Errorf("expected LangRust, got %s", lang)
	}

	// Run tests (may take a while due to compilation)
	v.WithTimeout(5 * time.Minute)
	result := v.RunTests(ctx)

	if result.Error != nil {
		t.Logf("Test output: %s", result.Output)
		t.Errorf("unexpected error: %v", result.Error)
	}
	if !result.Passed {
		t.Logf("Test output: %s", result.Output)
		t.Error("expected tests to pass")
	}
}

// TestVerifyNode tests verification with a Node.js project.
func TestVerifyNode(t *testing.T) {
	// Skip if npm is not available
	if _, err := LookPath("npm"); err != nil {
		t.Skip("npm not found, skipping test")
	}

	tmpDir := t.TempDir()

	// Create a minimal package.json with test script
	packageJSON := `{
  "name": "testproject",
  "version": "1.0.0",
  "scripts": {
    "test": "node test.js"
  }
}
`
	if err := os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte(packageJSON), 0644); err != nil {
		t.Fatalf("failed to create package.json: %v", err)
	}

	// Create a simple test file
	testJS := `const assert = require('assert');

function add(a, b) {
    return a + b;
}

assert.strictEqual(add(2, 3), 5, 'add(2, 3) should equal 5');
console.log('All tests passed!');
`
	if err := os.WriteFile(filepath.Join(tmpDir, "test.js"), []byte(testJS), 0644); err != nil {
		t.Fatalf("failed to create test.js: %v", err)
	}

	v := NewVerifier(tmpDir)
	ctx := context.Background()

	// Test language detection
	lang := v.DetectLanguage()
	if lang != LangNode {
		t.Errorf("expected LangNode, got %s", lang)
	}

	// Run tests
	result := v.RunTests(ctx)

	if result.Error != nil {
		t.Logf("Test output: %s", result.Output)
		t.Errorf("unexpected error: %v", result.Error)
	}
	if !result.Passed {
		t.Logf("Test output: %s", result.Output)
		t.Error("expected tests to pass")
	}
}

func TestVerificationResult_Success(t *testing.T) {
	tests := []struct {
		name     string
		result   VerificationResult
		expected bool
	}{
		{
			name: "success",
			result: VerificationResult{
				TestResult:      &TestResult{Passed: true},
				FeatureComplete: true,
			},
			expected: true,
		},
		{
			name: "tests failed",
			result: VerificationResult{
				TestResult:      &TestResult{Passed: false},
				FeatureComplete: true,
			},
			expected: false,
		},
		{
			name: "feature not complete",
			result: VerificationResult{
				TestResult:      &TestResult{Passed: true},
				FeatureComplete: false,
			},
			expected: false,
		},
		{
			name: "no test result",
			result: VerificationResult{
				FeatureComplete: true,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.result.Success() != tt.expected {
				t.Errorf("expected Success() = %v, got %v", tt.expected, tt.result.Success())
			}
		})
	}
}

func TestVerificationResult_Summary(t *testing.T) {
	result := VerificationResult{
		FeatureID: "F001",
		TestResult: &TestResult{
			Language:    LangGo,
			Command:     "go",
			Args:        []string{"test", "-v", "./..."},
			Passed:      true,
			TotalTests:  5,
			PassedTests: 5,
			FailedTests: 0,
			Duration:    1234 * time.Millisecond,
		},
		FeatureComplete: true,
		CommitFound:     false,
		Notes:           []string{"Tests passed but no completion commit found"},
	}

	summary := result.Summary()

	// Check for expected content
	checks := []string{
		"Feature: F001",
		"Language: go",
		"go test -v ./...",
		"PASSED",
		"Passed: 5/5",
		"Feature Complete: Yes",
		"Commit Found: No",
		"Tests passed but no completion commit found",
	}

	for _, check := range checks {
		if !strings.Contains(summary, check) {
			t.Errorf("summary missing expected content: %q", check)
		}
	}
}

func TestVerifier_WithTimeout(t *testing.T) {
	v := NewVerifier("/tmp/test")
	if v.timeout != 10*time.Minute {
		t.Errorf("expected default timeout of 10 minutes, got %v", v.timeout)
	}

	v.WithTimeout(5 * time.Minute)
	if v.timeout != 5*time.Minute {
		t.Errorf("expected timeout of 5 minutes, got %v", v.timeout)
	}
}

func TestCheckFeatureComplete(t *testing.T) {
	v := NewVerifier("/tmp/test")

	tests := []struct {
		name       string
		testResult *TestResult
		expected   bool
	}{
		{
			name:       "tests passed",
			testResult: &TestResult{Passed: true, TotalTests: 5, PassedTests: 5},
			expected:   true,
		},
		{
			name:       "tests failed",
			testResult: &TestResult{Passed: false},
			expected:   false,
		},
		{
			name:       "no tests ran",
			testResult: &TestResult{Passed: true, TotalTests: 5, PassedTests: 0},
			expected:   false,
		},
		{
			name:       "passed with unknown count",
			testResult: &TestResult{Passed: true, TotalTests: 0},
			expected:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := v.checkFeatureComplete(tt.testResult, "F001")
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// LookPath wraps exec.LookPath for testing convenience.
func LookPath(file string) (string, error) {
	return exec.LookPath(file)
}
