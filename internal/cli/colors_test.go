package cli

import (
	"testing"
)

// TestColorOutput tests the color functions
func TestColorOutput(t *testing.T) {
	// Save original useColors and restore after test
	originalUseColors := useColors
	defer func() { useColors = originalUseColors }()

	t.Run("colors enabled", func(t *testing.T) {
		useColors = true

		tests := []struct {
			name     string
			fn       func(string) string
			input    string
			contains string
		}{
			{"Red", Red, "test", colorRed},
			{"Green", Green, "test", colorGreen},
			{"Yellow", Yellow, "test", colorYellow},
			{"Blue", Blue, "test", colorBlue},
			{"Purple", Purple, "test", colorPurple},
			{"Cyan", Cyan, "test", colorCyan},
			{"White", White, "test", colorWhite},
			{"Bold", Bold, "test", colorBold},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				result := tt.fn(tt.input)
				if result != tt.contains+tt.input+colorReset {
					t.Errorf("%s(%q) = %q, want %q", tt.name, tt.input, result, tt.contains+tt.input+colorReset)
				}
			})
		}
	})

	t.Run("colors disabled", func(t *testing.T) {
		useColors = false

		tests := []struct {
			name  string
			fn    func(string) string
			input string
		}{
			{"Red", Red, "test"},
			{"Green", Green, "test"},
			{"Yellow", Yellow, "test"},
			{"Blue", Blue, "test"},
			{"Cyan", Cyan, "test"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				result := tt.fn(tt.input)
				if result != tt.input {
					t.Errorf("%s(%q) with colors disabled = %q, want %q", tt.name, tt.input, result, tt.input)
				}
			})
		}
	})
}

// TestProgressBar tests the progress bar rendering
func TestProgressBar(t *testing.T) {
	// Save and restore original useColors
	originalUseColors := useColors
	defer func() { useColors = originalUseColors }()

	tests := []struct {
		name     string
		current  int
		total    int
		width    int
		contains string
	}{
		{"zero progress", 0, 10, 10, "0%"},
		{"half progress", 5, 10, 10, "50%"},
		{"full progress", 10, 10, 10, "100%"},
		{"zero total", 0, 0, 10, "0%"},
		{"quarter progress", 2, 8, 8, "25%"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test with colors disabled for predictable output
			useColors = false
			result := ProgressBar(tt.current, tt.total, tt.width)
			if len(result) == 0 {
				t.Error("ProgressBar should not return empty string")
			}
			// Check that percentage is included
			if !containsString(result, tt.contains) {
				t.Errorf("ProgressBar(%d, %d, %d) = %q, should contain %q", tt.current, tt.total, tt.width, result, tt.contains)
			}
		})
	}

	t.Run("progress bar structure", func(t *testing.T) {
		useColors = false
		result := ProgressBar(5, 10, 20)
		// Should contain brackets and percentage
		if result[0] != '[' {
			t.Error("Progress bar should start with '['")
		}
		if !containsString(result, "]") {
			t.Error("Progress bar should contain ']'")
		}
		if !containsString(result, "(5/10)") {
			t.Errorf("Progress bar should contain count, got %q", result)
		}
	})
}

// TestSpinner tests spinner creation and basic functionality
func TestSpinner(t *testing.T) {
	t.Run("NewSpinner creates valid spinner", func(t *testing.T) {
		s := NewSpinner("Loading...")
		if s == nil {
			t.Fatal("NewSpinner should not return nil")
		}
		if s.message != "Loading..." {
			t.Errorf("expected message 'Loading...', got %q", s.message)
		}
		if len(s.frames) == 0 {
			t.Error("spinner should have frames")
		}
		if s.done == nil {
			t.Error("spinner should have done channel")
		}
		if s.interval == 0 {
			t.Error("spinner should have non-zero interval")
		}
	})

	t.Run("spinner frames exist", func(t *testing.T) {
		if len(SpinnerFrames) == 0 {
			t.Error("SpinnerFrames should not be empty")
		}
	})

	t.Run("spinner stop is idempotent", func(t *testing.T) {
		// Save original useColors
		originalUseColors := useColors
		defer func() { useColors = originalUseColors }()
		useColors = false

		s := NewSpinner("Test")
		// Should not panic when called multiple times
		s.Stop()
		s.Stop()
		s.Stop()
	})
}

// TestRepeat tests the repeat helper function
func TestRepeat(t *testing.T) {
	tests := []struct {
		s      string
		n      int
		expect string
	}{
		{"a", 0, ""},
		{"a", 1, "a"},
		{"a", 3, "aaa"},
		{"ab", 2, "abab"},
		{"█", 5, "█████"},
	}

	for _, tt := range tests {
		t.Run(tt.s+"_"+string(rune('0'+tt.n)), func(t *testing.T) {
			result := repeat(tt.s, tt.n)
			if result != tt.expect {
				t.Errorf("repeat(%q, %d) = %q, want %q", tt.s, tt.n, result, tt.expect)
			}
		})
	}
}

// TestColorize tests the colorize helper function
func TestColorize(t *testing.T) {
	// Save and restore original useColors
	originalUseColors := useColors
	defer func() { useColors = originalUseColors }()

	t.Run("colorize with colors enabled", func(t *testing.T) {
		useColors = true
		result := colorize(colorRed, "test")
		expected := colorRed + "test" + colorReset
		if result != expected {
			t.Errorf("colorize with colors enabled = %q, want %q", result, expected)
		}
	})

	t.Run("colorize with colors disabled", func(t *testing.T) {
		useColors = false
		result := colorize(colorRed, "test")
		if result != "test" {
			t.Errorf("colorize with colors disabled = %q, want %q", result, "test")
		}
	})
}

// containsString is a helper to check if a string contains another string
func containsString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
