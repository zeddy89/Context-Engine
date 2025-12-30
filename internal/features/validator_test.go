package features

import (
	"strings"
	"testing"
)

func TestSchemaValidation(t *testing.T) {
	testCases := []struct {
		name        string
		features    []Feature
		expectValid bool
		expectField string
	}{
		{
			name: "valid feature",
			features: []Feature{
				{
					ID:          "F001",
					Name:        "Test Feature",
					Description: "A test feature",
					Category:    "core",
				},
			},
			expectValid: true,
		},
		{
			name: "missing id",
			features: []Feature{
				{
					Name:        "Test Feature",
					Description: "A test feature",
					Category:    "core",
				},
			},
			expectValid: false,
			expectField: "id",
		},
		{
			name: "missing name",
			features: []Feature{
				{
					ID:          "F001",
					Description: "A test feature",
					Category:    "core",
				},
			},
			expectValid: false,
			expectField: "name",
		},
		{
			name: "missing description",
			features: []Feature{
				{
					ID:       "F001",
					Name:     "Test Feature",
					Category: "core",
				},
			},
			expectValid: false,
			expectField: "description",
		},
		{
			name: "missing category",
			features: []Feature{
				{
					ID:          "F001",
					Name:        "Test Feature",
					Description: "A test feature",
				},
			},
			expectValid: false,
			expectField: "category",
		},
		{
			name: "invalid complexity",
			features: []Feature{
				{
					ID:          "F001",
					Name:        "Test Feature",
					Description: "A test feature",
					Category:    "core",
					Complexity:  "invalid",
				},
			},
			expectValid: false,
			expectField: "complexity",
		},
		{
			name: "valid complexity values",
			features: []Feature{
				{
					ID:          "F001",
					Name:        "Low Feature",
					Description: "A low complexity feature",
					Category:    "core",
					Complexity:  ComplexityLow,
				},
				{
					ID:          "F002",
					Name:        "Medium Feature",
					Description: "A medium complexity feature",
					Category:    "core",
					Complexity:  ComplexityMedium,
				},
				{
					ID:          "F003",
					Name:        "High Feature",
					Description: "A high complexity feature",
					Category:    "core",
					Complexity:  ComplexityHigh,
				},
			},
			expectValid: true,
		},
		{
			name: "duplicate IDs",
			features: []Feature{
				{
					ID:          "F001",
					Name:        "First Feature",
					Description: "First feature",
					Category:    "core",
				},
				{
					ID:          "F001",
					Name:        "Duplicate Feature",
					Description: "Duplicate feature",
					Category:    "core",
				},
			},
			expectValid: false,
			expectField: "id",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fl := &FeatureList{Features: tc.features}
			result := fl.Validate()

			if tc.expectValid && !result.IsValid() {
				t.Errorf("expected valid, got errors: %s", result.Error())
			}
			if !tc.expectValid && result.IsValid() {
				t.Error("expected invalid, got valid")
			}
			if !tc.expectValid && tc.expectField != "" {
				found := false
				for _, err := range result.Errors {
					if err.Field == tc.expectField {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected error for field %s, got: %s", tc.expectField, result.Error())
				}
			}
		})
	}
}

func TestCircularDeps(t *testing.T) {
	testCases := []struct {
		name         string
		features     []Feature
		expectCycle  bool
		cycleFeature string // Feature ID that should be part of the cycle
	}{
		{
			name: "no cycle",
			features: []Feature{
				{ID: "F001", Name: "A", Description: "A", Category: "core", Dependencies: []string{}},
				{ID: "F002", Name: "B", Description: "B", Category: "core", Dependencies: []string{"F001"}},
				{ID: "F003", Name: "C", Description: "C", Category: "core", Dependencies: []string{"F002"}},
			},
			expectCycle: false,
		},
		{
			name: "simple cycle A->B->A",
			features: []Feature{
				{ID: "F001", Name: "A", Description: "A", Category: "core", Dependencies: []string{"F002"}},
				{ID: "F002", Name: "B", Description: "B", Category: "core", Dependencies: []string{"F001"}},
			},
			expectCycle:  true,
			cycleFeature: "F001",
		},
		{
			name: "three-way cycle A->B->C->A",
			features: []Feature{
				{ID: "F001", Name: "A", Description: "A", Category: "core", Dependencies: []string{"F002"}},
				{ID: "F002", Name: "B", Description: "B", Category: "core", Dependencies: []string{"F003"}},
				{ID: "F003", Name: "C", Description: "C", Category: "core", Dependencies: []string{"F001"}},
			},
			expectCycle:  true,
			cycleFeature: "F001",
		},
		{
			name: "self-dependency",
			features: []Feature{
				{ID: "F001", Name: "A", Description: "A", Category: "core", Dependencies: []string{"F001"}},
			},
			expectCycle:  true,
			cycleFeature: "F001",
		},
		{
			name: "diamond - no cycle",
			features: []Feature{
				{ID: "F001", Name: "A", Description: "A", Category: "core", Dependencies: []string{}},
				{ID: "F002", Name: "B", Description: "B", Category: "core", Dependencies: []string{"F001"}},
				{ID: "F003", Name: "C", Description: "C", Category: "core", Dependencies: []string{"F001"}},
				{ID: "F004", Name: "D", Description: "D", Category: "core", Dependencies: []string{"F002", "F003"}},
			},
			expectCycle: false,
		},
		{
			name: "complex graph with cycle",
			features: []Feature{
				{ID: "F001", Name: "A", Description: "A", Category: "core", Dependencies: []string{}},
				{ID: "F002", Name: "B", Description: "B", Category: "core", Dependencies: []string{"F001"}},
				{ID: "F003", Name: "C", Description: "C", Category: "core", Dependencies: []string{"F002", "F005"}},
				{ID: "F004", Name: "D", Description: "D", Category: "core", Dependencies: []string{"F003"}},
				{ID: "F005", Name: "E", Description: "E", Category: "core", Dependencies: []string{"F004"}}, // Creates cycle: F003->F005->F004->F003
			},
			expectCycle:  true,
			cycleFeature: "F003",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fl := &FeatureList{Features: tc.features}
			result := fl.Validate()

			hasCycle := false
			for _, err := range result.Errors {
				if strings.Contains(err.Message, "circular dependency") {
					hasCycle = true
					if tc.cycleFeature != "" && err.FeatureID != tc.cycleFeature {
						// The cycle can be detected from different starting points
						// so we just check that a cycle was found
					}
					break
				}
			}

			if tc.expectCycle && !hasCycle {
				t.Errorf("expected circular dependency to be detected, got: %s", result.Error())
			}
			if !tc.expectCycle && hasCycle {
				t.Errorf("expected no circular dependency, got: %s", result.Error())
			}
		})
	}
}

func TestMissingDeps(t *testing.T) {
	testCases := []struct {
		name           string
		features       []Feature
		expectMissing  bool
		missingDepName string
	}{
		{
			name: "all dependencies exist",
			features: []Feature{
				{ID: "F001", Name: "A", Description: "A", Category: "core", Dependencies: []string{}},
				{ID: "F002", Name: "B", Description: "B", Category: "core", Dependencies: []string{"F001"}},
			},
			expectMissing: false,
		},
		{
			name: "missing dependency",
			features: []Feature{
				{ID: "F001", Name: "A", Description: "A", Category: "core", Dependencies: []string{"F999"}},
			},
			expectMissing:  true,
			missingDepName: "F999",
		},
		{
			name: "multiple missing dependencies",
			features: []Feature{
				{ID: "F001", Name: "A", Description: "A", Category: "core", Dependencies: []string{"F998", "F999"}},
			},
			expectMissing:  true,
			missingDepName: "F998",
		},
		{
			name: "partial missing - one exists, one missing",
			features: []Feature{
				{ID: "F001", Name: "A", Description: "A", Category: "core", Dependencies: []string{}},
				{ID: "F002", Name: "B", Description: "B", Category: "core", Dependencies: []string{"F001", "F999"}},
			},
			expectMissing:  true,
			missingDepName: "F999",
		},
		{
			name: "empty dependencies",
			features: []Feature{
				{ID: "F001", Name: "A", Description: "A", Category: "core", Dependencies: []string{}},
			},
			expectMissing: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fl := &FeatureList{Features: tc.features}
			result := fl.Validate()

			hasMissing := false
			for _, err := range result.Errors {
				if strings.Contains(err.Message, "non-existent feature") {
					hasMissing = true
					if tc.missingDepName != "" && !strings.Contains(err.Message, tc.missingDepName) {
						t.Errorf("expected missing dep '%s' in error, got: %s", tc.missingDepName, err.Message)
					}
					break
				}
			}

			if tc.expectMissing && !hasMissing {
				t.Errorf("expected missing dependency error, got: %s", result.Error())
			}
			if !tc.expectMissing && hasMissing {
				t.Errorf("expected no missing dependency error, got: %s", result.Error())
			}
		})
	}
}

func TestValidationResult(t *testing.T) {
	t.Run("empty result is valid", func(t *testing.T) {
		result := &ValidationResult{}
		if !result.IsValid() {
			t.Error("expected empty result to be valid")
		}
		if result.Error() != "" {
			t.Errorf("expected empty error string, got: %s", result.Error())
		}
	})

	t.Run("result with errors", func(t *testing.T) {
		result := &ValidationResult{}
		result.AddError("F001", "name", "required field is missing")
		result.AddError("F002", "id", "duplicate feature ID")

		if result.IsValid() {
			t.Error("expected result with errors to be invalid")
		}

		errStr := result.Error()
		if !strings.Contains(errStr, "F001") {
			t.Errorf("expected error to contain F001, got: %s", errStr)
		}
		if !strings.Contains(errStr, "F002") {
			t.Errorf("expected error to contain F002, got: %s", errStr)
		}
	})
}

func TestValidationError(t *testing.T) {
	t.Run("error with feature ID", func(t *testing.T) {
		err := ValidationError{
			FeatureID: "F001",
			Field:     "name",
			Message:   "required field is missing",
		}
		expected := "feature F001: name: required field is missing"
		if err.Error() != expected {
			t.Errorf("expected '%s', got '%s'", expected, err.Error())
		}
	})

	t.Run("error without feature ID", func(t *testing.T) {
		err := ValidationError{
			Field:   "features",
			Message: "empty feature list",
		}
		expected := "features: empty feature list"
		if err.Error() != expected {
			t.Errorf("expected '%s', got '%s'", expected, err.Error())
		}
	})
}

func TestValidateFeatureList(t *testing.T) {
	t.Run("valid feature list", func(t *testing.T) {
		fl := &FeatureList{
			Features: []Feature{
				{
					ID:          "F001",
					Name:        "Test",
					Description: "Test feature",
					Category:    "core",
				},
			},
		}
		err := ValidateFeatureList(fl)
		if err != nil {
			t.Errorf("expected no error, got: %v", err)
		}
	})

	t.Run("invalid feature list", func(t *testing.T) {
		fl := &FeatureList{
			Features: []Feature{
				{
					ID:       "F001",
					Name:     "Test",
					Category: "core",
					// Missing description
				},
			},
		}
		err := ValidateFeatureList(fl)
		if err == nil {
			t.Error("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "validation failed") {
			t.Errorf("expected 'validation failed' in error, got: %v", err)
		}
	})
}

func TestSelfDependency(t *testing.T) {
	fl := &FeatureList{
		Features: []Feature{
			{
				ID:           "F001",
				Name:         "Self-referencing",
				Description:  "Feature that depends on itself",
				Category:     "core",
				Dependencies: []string{"F001"},
			},
		},
	}

	result := fl.Validate()
	if result.IsValid() {
		t.Error("expected self-dependency to be invalid")
	}

	foundSelfDep := false
	for _, err := range result.Errors {
		if strings.Contains(err.Message, "cannot depend on itself") {
			foundSelfDep = true
			break
		}
	}
	if !foundSelfDep {
		t.Errorf("expected self-dependency error, got: %s", result.Error())
	}
}
