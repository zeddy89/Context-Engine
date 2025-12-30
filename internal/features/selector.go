// Package features handles feature list parsing, validation, and selection.
package features

import "sort"

// SelectOptions configures feature selection behavior.
type SelectOptions struct {
	// SkipNeedsReview includes features with needs_review=true in selection.
	SkipNeedsReview bool
}

// SelectNext returns the next implementable feature based on:
// 1. Dependencies satisfied (all deps have passes=true)
// 2. Not already completed (passes=false)
// 3. Not blocked (blocked=false)
// 4. Not needs_review (unless opts.SkipNeedsReview=true)
// 5. Sorted by priority (lower number = higher priority)
//
// Returns nil if no implementable feature is found.
func (fl *FeatureList) SelectNext(opts *SelectOptions) *Feature {
	if opts == nil {
		opts = &SelectOptions{}
	}

	// Build a map of completed features for quick lookup
	completed := make(map[string]bool)
	for _, f := range fl.Features {
		if f.Passes {
			completed[f.ID] = true
		}
	}

	// Find all implementable features
	var candidates []Feature
	for _, f := range fl.Features {
		if isImplementable(f, completed, opts) {
			candidates = append(candidates, f)
		}
	}

	if len(candidates) == 0 {
		return nil
	}

	// Sort by priority (lower = higher priority)
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Priority < candidates[j].Priority
	})

	// Return pointer to the feature in the original list
	return fl.GetFeatureByID(candidates[0].ID)
}

// isImplementable checks if a feature can be implemented.
func isImplementable(f Feature, completed map[string]bool, opts *SelectOptions) bool {
	// Skip already completed features
	if f.Passes {
		return false
	}

	// Skip blocked features
	if f.Blocked {
		return false
	}

	// Skip needs_review unless opted out
	if f.NeedsReview && !opts.SkipNeedsReview {
		return false
	}

	// Check all dependencies are satisfied
	for _, dep := range f.Dependencies {
		if !completed[dep] {
			return false
		}
	}

	return true
}

// SelectAll returns all implementable features sorted by priority.
// This is useful for planning or displaying what can be worked on.
func (fl *FeatureList) SelectAll(opts *SelectOptions) []Feature {
	if opts == nil {
		opts = &SelectOptions{}
	}

	// Build a map of completed features
	completed := make(map[string]bool)
	for _, f := range fl.Features {
		if f.Passes {
			completed[f.ID] = true
		}
	}

	// Find all implementable features
	var candidates []Feature
	for _, f := range fl.Features {
		if isImplementable(f, completed, opts) {
			candidates = append(candidates, f)
		}
	}

	// Sort by priority
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Priority < candidates[j].Priority
	})

	return candidates
}

// CanImplement checks if a specific feature can be implemented.
func (fl *FeatureList) CanImplement(featureID string, opts *SelectOptions) (bool, string) {
	if opts == nil {
		opts = &SelectOptions{}
	}

	f := fl.GetFeatureByID(featureID)
	if f == nil {
		return false, "feature not found"
	}

	if f.Passes {
		return false, "feature already completed"
	}

	if f.Blocked {
		return false, "feature is blocked"
	}

	if f.NeedsReview && !opts.SkipNeedsReview {
		return false, "feature needs review"
	}

	// Build completed map
	completed := make(map[string]bool)
	for _, feat := range fl.Features {
		if feat.Passes {
			completed[feat.ID] = true
		}
	}

	// Check dependencies
	var missingDeps []string
	for _, dep := range f.Dependencies {
		if !completed[dep] {
			missingDeps = append(missingDeps, dep)
		}
	}

	if len(missingDeps) > 0 {
		return false, "missing dependencies: " + joinStrings(missingDeps)
	}

	return true, ""
}

// joinStrings joins strings with commas.
func joinStrings(s []string) string {
	if len(s) == 0 {
		return ""
	}
	result := s[0]
	for i := 1; i < len(s); i++ {
		result += ", " + s[i]
	}
	return result
}
