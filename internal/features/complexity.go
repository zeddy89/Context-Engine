// Package features handles feature list parsing, validation, and selection.
package features

import (
	"strings"
)

// ComplexityKeywords defines keywords that suggest higher complexity.
var ComplexityKeywords = struct {
	High   []string
	Medium []string
}{
	High: []string{
		"autonomous",
		"loop",
		"orchestrat",
		"integrat",
		"multi-step",
		"multistep",
		"complex",
		"advanced",
		"recursive",
		"concurrent",
		"parallel",
		"distributed",
		"authentication",
		"authorization",
		"security",
		"encryption",
		"workflow",
		"state machine",
	},
	Medium: []string{
		"validate",
		"validation",
		"parse",
		"parsing",
		"detect",
		"detection",
		"sync",
		"verify",
		"verification",
		"handle",
		"handling",
		"manage",
		"management",
		"multiple",
		"interactive",
		"execute",
		"execution",
	},
}

// DependencyThresholds defines how many dependencies suggest each complexity level.
var DependencyThresholds = struct {
	High   int
	Medium int
}{
	High:   4, // 4+ dependencies = high complexity
	Medium: 2, // 2-3 dependencies = medium complexity
}

// DetectComplexity analyzes a feature and determines its complexity.
// If the feature already has an explicit complexity set, it returns that.
// Otherwise, it analyzes keywords in the description and dependency count.
func DetectComplexity(f *Feature) Complexity {
	// If complexity is explicitly set (not empty), respect the override
	if f.Complexity != "" {
		return f.Complexity
	}

	// Start with low complexity as baseline
	complexity := ComplexityLow

	// Check dependency count
	depCount := len(f.Dependencies)
	if depCount >= DependencyThresholds.High {
		complexity = ComplexityHigh
	} else if depCount >= DependencyThresholds.Medium {
		complexity = ComplexityMedium
	}

	// Check keywords in description (case-insensitive)
	descLower := strings.ToLower(f.Description)
	nameLower := strings.ToLower(f.Name)
	textToCheck := descLower + " " + nameLower

	// Check for high complexity keywords
	for _, kw := range ComplexityKeywords.High {
		if strings.Contains(textToCheck, kw) {
			return ComplexityHigh
		}
	}

	// Check for medium complexity keywords (only upgrade if currently low)
	if complexity == ComplexityLow {
		for _, kw := range ComplexityKeywords.Medium {
			if strings.Contains(textToCheck, kw) {
				complexity = ComplexityMedium
				break
			}
		}
	}

	return complexity
}

// DetectAndSetComplexity analyzes a feature and sets its complexity field.
// Returns the detected complexity.
func DetectAndSetComplexity(f *Feature) Complexity {
	// If already set, don't override
	if f.Complexity != "" {
		return f.Complexity
	}

	complexity := DetectComplexity(f)
	f.Complexity = complexity
	return complexity
}

// DetectAllComplexities runs complexity detection on all features in a list.
// Only features without explicit complexity will be updated.
func DetectAllComplexities(fl *FeatureList) {
	for i := range fl.Features {
		DetectAndSetComplexity(&fl.Features[i])
	}
}

// GetComplexityScore returns a numeric score for sorting by complexity.
// Higher score = higher complexity.
func GetComplexityScore(c Complexity) int {
	switch c {
	case ComplexityHigh:
		return 3
	case ComplexityMedium:
		return 2
	case ComplexityLow:
		return 1
	default:
		return 2 // Default to medium
	}
}
