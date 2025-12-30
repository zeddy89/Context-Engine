package features

import (
	"testing"
)

func TestComplexityKeywords(t *testing.T) {
	tests := []struct {
		name        string
		feature     Feature
		expected    Complexity
		description string
	}{
		{
			name: "high complexity - autonomous keyword",
			feature: Feature{
				ID:          "F001",
				Name:        "Loop Runner",
				Description: "Autonomous loop that runs continuously",
			},
			expected:    ComplexityHigh,
			description: "autonomous keyword should trigger high complexity",
		},
		{
			name: "high complexity - loop keyword in name",
			feature: Feature{
				ID:          "F002",
				Name:        "Main Loop",
				Description: "Runs the main process",
			},
			expected:    ComplexityHigh,
			description: "loop in name should trigger high complexity",
		},
		{
			name: "high complexity - integration keyword",
			feature: Feature{
				ID:          "F003",
				Name:        "API Handler",
				Description: "Integration with external services",
			},
			expected:    ComplexityHigh,
			description: "integration keyword should trigger high complexity",
		},
		{
			name: "high complexity - security keyword",
			feature: Feature{
				ID:          "F004",
				Name:        "Auth Module",
				Description: "Handle authentication and security",
			},
			expected:    ComplexityHigh,
			description: "security keyword should trigger high complexity",
		},
		{
			name: "medium complexity - validation keyword",
			feature: Feature{
				ID:          "F005",
				Name:        "Input Validator",
				Description: "Validate user input",
			},
			expected:    ComplexityMedium,
			description: "validation keyword should trigger medium complexity",
		},
		{
			name: "medium complexity - parsing keyword",
			feature: Feature{
				ID:          "F006",
				Name:        "JSON Parser",
				Description: "Parse JSON configuration files",
			},
			expected:    ComplexityMedium,
			description: "parsing keyword should trigger medium complexity",
		},
		{
			name: "medium complexity - detection keyword",
			feature: Feature{
				ID:          "F007",
				Name:        "Error Detector",
				Description: "Detect errors in output",
			},
			expected:    ComplexityMedium,
			description: "detection keyword should trigger medium complexity",
		},
		{
			name: "low complexity - simple feature",
			feature: Feature{
				ID:          "F008",
				Name:        "Hello World",
				Description: "Print hello world",
			},
			expected:    ComplexityLow,
			description: "no complexity keywords should result in low complexity",
		},
		{
			name: "low complexity - basic utility",
			feature: Feature{
				ID:          "F009",
				Name:        "String Utils",
				Description: "Basic string formatting helpers",
			},
			expected:    ComplexityLow,
			description: "basic utility should be low complexity",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetectComplexity(&tt.feature)
			if result != tt.expected {
				t.Errorf("%s: got %s, want %s", tt.description, result, tt.expected)
			}
		})
	}
}

func TestComplexityOverride(t *testing.T) {
	tests := []struct {
		name     string
		feature  Feature
		expected Complexity
	}{
		{
			name: "explicit low overrides keyword detection",
			feature: Feature{
				ID:          "F001",
				Name:        "Security Module",
				Description: "Advanced security with authentication",
				Complexity:  ComplexityLow, // Explicit override
			},
			expected: ComplexityLow,
		},
		{
			name: "explicit medium preserved",
			feature: Feature{
				ID:          "F002",
				Name:        "Simple Feature",
				Description: "Just prints hello",
				Complexity:  ComplexityMedium,
			},
			expected: ComplexityMedium,
		},
		{
			name: "explicit high preserved",
			feature: Feature{
				ID:          "F003",
				Name:        "Config Reader",
				Description: "Read config file",
				Complexity:  ComplexityHigh,
			},
			expected: ComplexityHigh,
		},
		{
			name: "empty complexity allows detection",
			feature: Feature{
				ID:          "F004",
				Name:        "Loop Controller",
				Description: "Autonomous loop runner",
				Complexity:  "", // Empty - should detect
			},
			expected: ComplexityHigh, // Should be detected from keywords
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetectComplexity(&tt.feature)
			if result != tt.expected {
				t.Errorf("got %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestDependencyCount(t *testing.T) {
	tests := []struct {
		name         string
		feature      Feature
		expected     Complexity
		description  string
	}{
		{
			name: "zero dependencies - low complexity",
			feature: Feature{
				ID:           "F001",
				Name:         "Standalone",
				Description:  "No dependencies needed",
				Dependencies: []string{},
			},
			expected:    ComplexityLow,
			description: "zero dependencies should be low complexity",
		},
		{
			name: "one dependency - low complexity",
			feature: Feature{
				ID:           "F002",
				Name:         "Single Dep",
				Description:  "Has one dependency",
				Dependencies: []string{"F001"},
			},
			expected:    ComplexityLow,
			description: "one dependency should still be low complexity",
		},
		{
			name: "two dependencies - medium complexity",
			feature: Feature{
				ID:           "F003",
				Name:         "Two Deps",
				Description:  "Has two dependencies",
				Dependencies: []string{"F001", "F002"},
			},
			expected:    ComplexityMedium,
			description: "two dependencies should be medium complexity",
		},
		{
			name: "three dependencies - medium complexity",
			feature: Feature{
				ID:           "F004",
				Name:         "Three Deps",
				Description:  "Has three dependencies",
				Dependencies: []string{"F001", "F002", "F003"},
			},
			expected:    ComplexityMedium,
			description: "three dependencies should be medium complexity",
		},
		{
			name: "four dependencies - high complexity",
			feature: Feature{
				ID:           "F005",
				Name:         "Four Deps",
				Description:  "Has four dependencies",
				Dependencies: []string{"F001", "F002", "F003", "F004"},
			},
			expected:    ComplexityHigh,
			description: "four dependencies should be high complexity",
		},
		{
			name: "five dependencies - high complexity",
			feature: Feature{
				ID:           "F006",
				Name:         "Five Deps",
				Description:  "Has five dependencies",
				Dependencies: []string{"F001", "F002", "F003", "F004", "F005"},
			},
			expected:    ComplexityHigh,
			description: "five dependencies should be high complexity",
		},
		{
			name: "keyword trumps dependency count",
			feature: Feature{
				ID:           "F007",
				Name:         "Runner Loop",
				Description:  "Autonomous execution loop",
				Dependencies: []string{"F001"}, // Only 1 dep, but keywords say high
			},
			expected:    ComplexityHigh,
			description: "high complexity keywords should trump low dependency count",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetectComplexity(&tt.feature)
			if result != tt.expected {
				t.Errorf("%s: got %s, want %s", tt.description, result, tt.expected)
			}
		})
	}
}

func TestDetectAndSetComplexity(t *testing.T) {
	t.Run("sets complexity on empty feature", func(t *testing.T) {
		f := Feature{
			ID:          "F001",
			Name:        "Simple",
			Description: "Basic feature",
			Complexity:  "",
		}
		result := DetectAndSetComplexity(&f)
		if result != ComplexityLow {
			t.Errorf("expected low, got %s", result)
		}
		if f.Complexity != ComplexityLow {
			t.Errorf("feature.Complexity should be set to low, got %s", f.Complexity)
		}
	})

	t.Run("preserves existing complexity", func(t *testing.T) {
		f := Feature{
			ID:          "F001",
			Name:        "Autonomous Loop",
			Description: "Complex feature",
			Complexity:  ComplexityLow, // Already set
		}
		result := DetectAndSetComplexity(&f)
		if result != ComplexityLow {
			t.Errorf("expected low (preserved), got %s", result)
		}
		if f.Complexity != ComplexityLow {
			t.Errorf("feature.Complexity should remain low, got %s", f.Complexity)
		}
	})
}

func TestDetectAllComplexities(t *testing.T) {
	fl := &FeatureList{
		Features: []Feature{
			{ID: "F001", Name: "Simple", Description: "Basic", Complexity: ""},
			{ID: "F002", Name: "Loop Runner", Description: "Autonomous loop", Complexity: ""},
			{ID: "F003", Name: "Validator", Description: "Validate input", Complexity: ""},
			{ID: "F004", Name: "Override", Description: "Complex thing", Complexity: ComplexityLow},
		},
	}

	DetectAllComplexities(fl)

	// Check results
	if fl.Features[0].Complexity != ComplexityLow {
		t.Errorf("F001 should be low, got %s", fl.Features[0].Complexity)
	}
	if fl.Features[1].Complexity != ComplexityHigh {
		t.Errorf("F002 should be high (loop keyword), got %s", fl.Features[1].Complexity)
	}
	if fl.Features[2].Complexity != ComplexityMedium {
		t.Errorf("F003 should be medium (validate keyword), got %s", fl.Features[2].Complexity)
	}
	if fl.Features[3].Complexity != ComplexityLow {
		t.Errorf("F004 should remain low (override), got %s", fl.Features[3].Complexity)
	}
}

func TestGetComplexityScore(t *testing.T) {
	tests := []struct {
		complexity Complexity
		expected   int
	}{
		{ComplexityLow, 1},
		{ComplexityMedium, 2},
		{ComplexityHigh, 3},
		{Complexity("unknown"), 2}, // Default to medium
		{Complexity(""), 2},        // Empty defaults to medium
	}

	for _, tt := range tests {
		t.Run(string(tt.complexity), func(t *testing.T) {
			result := GetComplexityScore(tt.complexity)
			if result != tt.expected {
				t.Errorf("GetComplexityScore(%q) = %d, want %d", tt.complexity, result, tt.expected)
			}
		})
	}
}
