// Package git provides Git operations via exec.
package git

import (
	"regexp"
	"strings"

	"github.com/zeddy89/context-engine/internal/features"
)

// completedPattern matches "session: completed FXXX" commit messages.
var completedPattern = regexp.MustCompile(`session:\s*completed\s+(F\d+)`)

// SyncResult contains the results of syncing git history to feature list.
type SyncResult struct {
	// UpdatedFeatures is the list of feature IDs that were updated.
	UpdatedFeatures []string
	// AlreadyPassed is the list of feature IDs that were already marked as passed.
	AlreadyPassed []string
	// NotFound is the list of feature IDs from commits that weren't in the feature list.
	NotFound []string
}

// SyncFromHistory scans git log for "session: completed FXXX" commits and
// syncs the passes:true status back to the feature list.
// It returns the number of features updated and any error encountered.
func (g *Git) SyncFromHistory(fl *features.FeatureList) (*SyncResult, error) {
	result := &SyncResult{
		UpdatedFeatures: []string{},
		AlreadyPassed:   []string{},
		NotFound:        []string{},
	}

	// Get all commit messages from log
	log, err := g.Log(0)
	if err != nil {
		// If the repo has no commits, log will fail - that's OK
		if strings.Contains(err.Error(), "does not have any commits") ||
			strings.Contains(err.Error(), "bad revision") {
			return result, nil
		}
		return nil, err
	}

	// Parse commit messages to find completed features
	completedIDs := parseCompletedFeatures(log)

	// Update feature list
	for _, id := range completedIDs {
		feature := fl.GetFeatureByID(id)
		if feature == nil {
			result.NotFound = append(result.NotFound, id)
			continue
		}

		if feature.Passes {
			result.AlreadyPassed = append(result.AlreadyPassed, id)
			continue
		}

		// Mark as passed
		feature.Passes = true
		fl.UpdateFeature(*feature)
		result.UpdatedFeatures = append(result.UpdatedFeatures, id)
	}

	return result, nil
}

// parseCompletedFeatures extracts feature IDs from git log output.
// Returns a deduplicated list of feature IDs in the order they first appear.
func parseCompletedFeatures(log string) []string {
	seen := make(map[string]bool)
	var ids []string

	lines := strings.Split(log, "\n")
	for _, line := range lines {
		matches := completedPattern.FindStringSubmatch(line)
		if len(matches) >= 2 {
			id := matches[1]
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}

	return ids
}

// GetCompletedFeatureIDs returns a list of feature IDs that have been marked
// as completed in the git history.
func (g *Git) GetCompletedFeatureIDs() ([]string, error) {
	log, err := g.Log(0)
	if err != nil {
		// If the repo has no commits, log will fail - that's OK
		if strings.Contains(err.Error(), "does not have any commits") ||
			strings.Contains(err.Error(), "bad revision") {
			return []string{}, nil
		}
		return nil, err
	}

	return parseCompletedFeatures(log), nil
}
