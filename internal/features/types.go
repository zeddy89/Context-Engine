// Package features handles feature list parsing, validation, and selection.
package features

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Complexity represents feature implementation complexity.
type Complexity string

const (
	ComplexityLow    Complexity = "low"
	ComplexityMedium Complexity = "medium"
	ComplexityHigh   Complexity = "high"
)

// Feature represents a single feature in the feature list.
type Feature struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Description  string     `json:"description"`
	Category     string     `json:"category"`
	Complexity   Complexity `json:"complexity"`
	Dependencies []string   `json:"dependencies"`
	Tests        []string   `json:"tests"`
	Passes       bool       `json:"passes"`
	Blocked      bool       `json:"blocked"`
	NeedsReview  bool       `json:"needs_review"`
	Priority     int        `json:"priority"`
}

// Metadata contains project-level metadata from the feature list.
type Metadata struct {
	ProjectName string    `json:"project_name"`
	Version     string    `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	Language    string    `json:"language"`
	Description string    `json:"description"`
}

// FeatureList represents the complete feature_list.json structure.
type FeatureList struct {
	Features []Feature `json:"features"`
	Metadata Metadata  `json:"metadata"`
}

// ParseFeatureList reads and parses a feature_list.json file.
func ParseFeatureList(path string) (*FeatureList, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading feature list: %w", err)
	}

	return ParseFeatureListFromBytes(data)
}

// ParseFeatureListFromBytes parses feature list JSON from bytes.
func ParseFeatureListFromBytes(data []byte) (*FeatureList, error) {
	var fl FeatureList
	if err := json.Unmarshal(data, &fl); err != nil {
		return nil, fmt.Errorf("parsing feature list JSON: %w", err)
	}

	// Set defaults for optional fields
	for i := range fl.Features {
		if fl.Features[i].Dependencies == nil {
			fl.Features[i].Dependencies = []string{}
		}
		if fl.Features[i].Tests == nil {
			fl.Features[i].Tests = []string{}
		}
		if fl.Features[i].Complexity == "" {
			fl.Features[i].Complexity = ComplexityMedium
		}
	}

	return &fl, nil
}

// SaveFeatureList writes a feature list to a JSON file.
func SaveFeatureList(fl *FeatureList, path string) error {
	data, err := json.MarshalIndent(fl, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling feature list: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing feature list: %w", err)
	}

	return nil
}

// GetFeatureByID returns a feature by its ID, or nil if not found.
func (fl *FeatureList) GetFeatureByID(id string) *Feature {
	for i := range fl.Features {
		if fl.Features[i].ID == id {
			return &fl.Features[i]
		}
	}
	return nil
}

// UpdateFeature updates a feature in the list by ID.
func (fl *FeatureList) UpdateFeature(f Feature) bool {
	for i := range fl.Features {
		if fl.Features[i].ID == f.ID {
			fl.Features[i] = f
			return true
		}
	}
	return false
}

// Status contains statistics about features in the list.
type Status struct {
	Total       int `json:"total"`
	Completed   int `json:"completed"`
	Remaining   int `json:"remaining"`
	Blocked     int `json:"blocked"`
	NeedsReview int `json:"needs_review"`
}

// Status calculates and returns feature statistics.
func (fl *FeatureList) Status() Status {
	var s Status
	s.Total = len(fl.Features)

	for _, f := range fl.Features {
		if f.Passes {
			s.Completed++
		}
		if f.Blocked {
			s.Blocked++
		}
		if f.NeedsReview {
			s.NeedsReview++
		}
	}

	s.Remaining = s.Total - s.Completed

	return s
}
