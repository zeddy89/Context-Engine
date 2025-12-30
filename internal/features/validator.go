// Package features handles feature list parsing, validation, and selection.
package features

import (
	"fmt"
	"strings"
)

// ValidationError represents a validation error with context.
type ValidationError struct {
	FeatureID string
	Field     string
	Message   string
}

func (e ValidationError) Error() string {
	if e.FeatureID != "" {
		return fmt.Sprintf("feature %s: %s: %s", e.FeatureID, e.Field, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// ValidationResult contains all validation errors found.
type ValidationResult struct {
	Errors []ValidationError
}

// IsValid returns true if no validation errors were found.
func (r *ValidationResult) IsValid() bool {
	return len(r.Errors) == 0
}

// Error returns a combined error message for all validation errors.
func (r *ValidationResult) Error() string {
	if r.IsValid() {
		return ""
	}
	var msgs []string
	for _, err := range r.Errors {
		msgs = append(msgs, err.Error())
	}
	return strings.Join(msgs, "; ")
}

// AddError adds a validation error to the result.
func (r *ValidationResult) AddError(featureID, field, message string) {
	r.Errors = append(r.Errors, ValidationError{
		FeatureID: featureID,
		Field:     field,
		Message:   message,
	})
}

// Validate performs full validation on a feature list.
// It checks schema, missing dependencies, and circular dependencies.
func (fl *FeatureList) Validate() *ValidationResult {
	result := &ValidationResult{}

	// Schema validation
	fl.validateSchema(result)

	// Build ID map for dependency validation
	idMap := make(map[string]bool)
	for _, f := range fl.Features {
		idMap[f.ID] = true
	}

	// Check for duplicate IDs
	fl.validateDuplicateIDs(result)

	// Missing dependency validation
	fl.validateDependencies(result, idMap)

	// Circular dependency validation
	fl.validateCircularDependencies(result)

	return result
}

// validateSchema checks that all required fields are present.
func (fl *FeatureList) validateSchema(result *ValidationResult) {
	for i, f := range fl.Features {
		// Check required fields
		if f.ID == "" {
			result.AddError(fmt.Sprintf("features[%d]", i), "id", "required field is missing")
		}
		if f.Name == "" {
			featureID := f.ID
			if featureID == "" {
				featureID = fmt.Sprintf("features[%d]", i)
			}
			result.AddError(featureID, "name", "required field is missing")
		}
		if f.Description == "" {
			featureID := f.ID
			if featureID == "" {
				featureID = fmt.Sprintf("features[%d]", i)
			}
			result.AddError(featureID, "description", "required field is missing")
		}
		if f.Category == "" {
			featureID := f.ID
			if featureID == "" {
				featureID = fmt.Sprintf("features[%d]", i)
			}
			result.AddError(featureID, "category", "required field is missing")
		}

		// Validate complexity value if present
		if f.Complexity != "" && f.Complexity != ComplexityLow &&
			f.Complexity != ComplexityMedium && f.Complexity != ComplexityHigh {
			result.AddError(f.ID, "complexity", fmt.Sprintf("invalid value '%s', must be low, medium, or high", f.Complexity))
		}
	}
}

// validateDuplicateIDs checks for duplicate feature IDs.
func (fl *FeatureList) validateDuplicateIDs(result *ValidationResult) {
	seen := make(map[string]bool)
	for _, f := range fl.Features {
		if f.ID == "" {
			continue // Already caught by schema validation
		}
		if seen[f.ID] {
			result.AddError(f.ID, "id", "duplicate feature ID")
		}
		seen[f.ID] = true
	}
}

// validateDependencies checks that all dependency references exist.
func (fl *FeatureList) validateDependencies(result *ValidationResult, idMap map[string]bool) {
	for _, f := range fl.Features {
		for _, dep := range f.Dependencies {
			if !idMap[dep] {
				result.AddError(f.ID, "dependencies", fmt.Sprintf("references non-existent feature '%s'", dep))
			}
			// Check for self-dependency
			if dep == f.ID {
				result.AddError(f.ID, "dependencies", "feature cannot depend on itself")
			}
		}
	}
}

// validateCircularDependencies detects circular dependencies in the feature graph.
func (fl *FeatureList) validateCircularDependencies(result *ValidationResult) {
	// Build adjacency list
	deps := make(map[string][]string)
	for _, f := range fl.Features {
		deps[f.ID] = f.Dependencies
	}

	// Track visit state for each node
	// 0 = unvisited, 1 = visiting (in current path), 2 = visited (completed)
	state := make(map[string]int)

	// DFS to detect cycles
	var path []string
	var dfs func(id string) bool
	dfs = func(id string) bool {
		if state[id] == 2 {
			return false // Already fully processed
		}
		if state[id] == 1 {
			// Found a cycle - find where it starts
			cycleStart := -1
			for i, p := range path {
				if p == id {
					cycleStart = i
					break
				}
			}
			if cycleStart >= 0 {
				cycle := append(path[cycleStart:], id)
				result.AddError(id, "dependencies", fmt.Sprintf("circular dependency detected: %s", strings.Join(cycle, " -> ")))
			}
			return true
		}

		state[id] = 1
		path = append(path, id)

		for _, dep := range deps[id] {
			if dfs(dep) {
				// Cycle detected, but we've already recorded it
				// Don't propagate further to avoid duplicate errors
			}
		}

		path = path[:len(path)-1]
		state[id] = 2
		return false
	}

	// Run DFS from each node
	for _, f := range fl.Features {
		if state[f.ID] == 0 {
			dfs(f.ID)
		}
	}
}

// ValidateFeatureList is a convenience function to validate a feature list.
func ValidateFeatureList(fl *FeatureList) error {
	result := fl.Validate()
	if !result.IsValid() {
		return fmt.Errorf("validation failed: %s", result.Error())
	}
	return nil
}
