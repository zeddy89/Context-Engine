package features

import (
	"testing"
)

func TestSelectNext(t *testing.T) {
	tests := []struct {
		name     string
		features []Feature
		opts     *SelectOptions
		wantID   string // empty string means expect nil
	}{
		{
			name: "selects first available feature",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false},
			},
			opts:   nil,
			wantID: "F001",
		},
		{
			name: "skips completed features",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: true},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false},
			},
			opts:   nil,
			wantID: "F002",
		},
		{
			name: "respects priority ordering",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, Priority: 10},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, Priority: 1},
			},
			opts:   nil,
			wantID: "F002",
		},
		{
			name: "returns nil when all completed",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: true},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: true},
			},
			opts:   nil,
			wantID: "",
		},
		{
			name:     "returns nil for empty list",
			features: []Feature{},
			opts:     nil,
			wantID:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fl := &FeatureList{Features: tt.features}
			got := fl.SelectNext(tt.opts)

			if tt.wantID == "" {
				if got != nil {
					t.Errorf("SelectNext() = %v, want nil", got.ID)
				}
			} else {
				if got == nil {
					t.Errorf("SelectNext() = nil, want %s", tt.wantID)
				} else if got.ID != tt.wantID {
					t.Errorf("SelectNext() = %s, want %s", got.ID, tt.wantID)
				}
			}
		})
	}
}

func TestDependencyOrder(t *testing.T) {
	tests := []struct {
		name     string
		features []Feature
		wantID   string
	}{
		{
			name: "respects dependencies - selects feature with no deps",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, Dependencies: []string{}},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, Dependencies: []string{"F001"}},
			},
			wantID: "F001",
		},
		{
			name: "selects dependent after dependency passes",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: true, Dependencies: []string{}},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, Dependencies: []string{"F001"}},
			},
			wantID: "F002",
		},
		{
			name: "skips feature with unmet dependencies",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, Dependencies: []string{}},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, Dependencies: []string{"F001"}},
				{ID: "F003", Name: "Third", Description: "Third feature", Category: "core", Passes: false, Dependencies: []string{}},
			},
			wantID: "F001", // F001 is first, F002 blocked by deps, F003 after
		},
		{
			name: "handles multiple dependencies",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: true},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false},
				{ID: "F003", Name: "Third", Description: "Third feature", Category: "core", Passes: false, Dependencies: []string{"F001", "F002"}},
			},
			wantID: "F002", // F003 can't be selected because F002 not done
		},
		{
			name: "all dependencies met selects feature",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: true},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: true},
				{ID: "F003", Name: "Third", Description: "Third feature", Category: "core", Passes: false, Dependencies: []string{"F001", "F002"}},
			},
			wantID: "F003",
		},
		{
			name: "returns nil when all incomplete features have unmet deps",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, Dependencies: []string{"F002"}},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, Dependencies: []string{"F001"}},
			},
			wantID: "", // circular, neither can be selected
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fl := &FeatureList{Features: tt.features}
			got := fl.SelectNext(nil)

			if tt.wantID == "" {
				if got != nil {
					t.Errorf("SelectNext() = %v, want nil", got.ID)
				}
			} else {
				if got == nil {
					t.Errorf("SelectNext() = nil, want %s", tt.wantID)
				} else if got.ID != tt.wantID {
					t.Errorf("SelectNext() = %s, want %s", got.ID, tt.wantID)
				}
			}
		})
	}
}

func TestSkipBlocked(t *testing.T) {
	tests := []struct {
		name     string
		features []Feature
		wantID   string
	}{
		{
			name: "skips blocked features",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, Blocked: true},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, Blocked: false},
			},
			wantID: "F002",
		},
		{
			name: "skips blocked even with higher priority",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, Blocked: true, Priority: 1},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, Blocked: false, Priority: 10},
			},
			wantID: "F002",
		},
		{
			name: "returns nil when all blocked",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, Blocked: true},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, Blocked: true},
			},
			wantID: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fl := &FeatureList{Features: tt.features}
			got := fl.SelectNext(nil)

			if tt.wantID == "" {
				if got != nil {
					t.Errorf("SelectNext() = %v, want nil", got.ID)
				}
			} else {
				if got == nil {
					t.Errorf("SelectNext() = nil, want %s", tt.wantID)
				} else if got.ID != tt.wantID {
					t.Errorf("SelectNext() = %s, want %s", got.ID, tt.wantID)
				}
			}
		})
	}
}

func TestSkipNeedsReview(t *testing.T) {
	tests := []struct {
		name     string
		features []Feature
		opts     *SelectOptions
		wantID   string
	}{
		{
			name: "skips needs_review by default",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, NeedsReview: true},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, NeedsReview: false},
			},
			opts:   nil,
			wantID: "F002",
		},
		{
			name: "skips needs_review with empty opts",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, NeedsReview: true},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, NeedsReview: false},
			},
			opts:   &SelectOptions{SkipNeedsReview: false},
			wantID: "F002",
		},
		{
			name: "includes needs_review when SkipNeedsReview=true",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, NeedsReview: true, Priority: 1},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, NeedsReview: false, Priority: 10},
			},
			opts:   &SelectOptions{SkipNeedsReview: true},
			wantID: "F001",
		},
		{
			name: "returns nil when all need review and SkipNeedsReview=false",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, NeedsReview: true},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, NeedsReview: true},
			},
			opts:   nil,
			wantID: "",
		},
		{
			name: "selects needs_review when SkipNeedsReview=true and all need review",
			features: []Feature{
				{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, NeedsReview: true, Priority: 2},
				{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, NeedsReview: true, Priority: 1},
			},
			opts:   &SelectOptions{SkipNeedsReview: true},
			wantID: "F002",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fl := &FeatureList{Features: tt.features}
			got := fl.SelectNext(tt.opts)

			if tt.wantID == "" {
				if got != nil {
					t.Errorf("SelectNext() = %v, want nil", got.ID)
				}
			} else {
				if got == nil {
					t.Errorf("SelectNext() = nil, want %s", tt.wantID)
				} else if got.ID != tt.wantID {
					t.Errorf("SelectNext() = %s, want %s", got.ID, tt.wantID)
				}
			}
		})
	}
}

func TestSelectAll(t *testing.T) {
	fl := &FeatureList{
		Features: []Feature{
			{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: false, Priority: 3},
			{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: true, Priority: 1},
			{ID: "F003", Name: "Third", Description: "Third feature", Category: "core", Passes: false, Priority: 2, Dependencies: []string{"F002"}},
			{ID: "F004", Name: "Fourth", Description: "Fourth feature", Category: "core", Passes: false, Blocked: true, Priority: 0},
		},
	}

	got := fl.SelectAll(nil)

	// Should return F003, F001 (sorted by priority, F002 completed, F004 blocked)
	if len(got) != 2 {
		t.Fatalf("SelectAll() returned %d features, want 2", len(got))
	}

	if got[0].ID != "F003" {
		t.Errorf("SelectAll()[0] = %s, want F003", got[0].ID)
	}
	if got[1].ID != "F001" {
		t.Errorf("SelectAll()[1] = %s, want F001", got[1].ID)
	}
}

func TestCanImplement(t *testing.T) {
	fl := &FeatureList{
		Features: []Feature{
			{ID: "F001", Name: "First", Description: "First feature", Category: "core", Passes: true},
			{ID: "F002", Name: "Second", Description: "Second feature", Category: "core", Passes: false, Dependencies: []string{"F001"}},
			{ID: "F003", Name: "Third", Description: "Third feature", Category: "core", Passes: false, Blocked: true},
			{ID: "F004", Name: "Fourth", Description: "Fourth feature", Category: "core", Passes: false, NeedsReview: true},
			{ID: "F005", Name: "Fifth", Description: "Fifth feature", Category: "core", Passes: false, Dependencies: []string{"F002", "F003"}},
		},
	}

	tests := []struct {
		name       string
		featureID  string
		opts       *SelectOptions
		wantOK     bool
		wantReason string
	}{
		{
			name:       "can implement feature with satisfied deps",
			featureID:  "F002",
			opts:       nil,
			wantOK:     true,
			wantReason: "",
		},
		{
			name:       "cannot implement completed feature",
			featureID:  "F001",
			opts:       nil,
			wantOK:     false,
			wantReason: "feature already completed",
		},
		{
			name:       "cannot implement blocked feature",
			featureID:  "F003",
			opts:       nil,
			wantOK:     false,
			wantReason: "feature is blocked",
		},
		{
			name:       "cannot implement needs_review by default",
			featureID:  "F004",
			opts:       nil,
			wantOK:     false,
			wantReason: "feature needs review",
		},
		{
			name:       "can implement needs_review with SkipNeedsReview",
			featureID:  "F004",
			opts:       &SelectOptions{SkipNeedsReview: true},
			wantOK:     true,
			wantReason: "",
		},
		{
			name:       "cannot implement with missing deps",
			featureID:  "F005",
			opts:       nil,
			wantOK:     false,
			wantReason: "missing dependencies: F002, F003",
		},
		{
			name:       "non-existent feature",
			featureID:  "F999",
			opts:       nil,
			wantOK:     false,
			wantReason: "feature not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, reason := fl.CanImplement(tt.featureID, tt.opts)
			if ok != tt.wantOK {
				t.Errorf("CanImplement() ok = %v, want %v", ok, tt.wantOK)
			}
			if reason != tt.wantReason {
				t.Errorf("CanImplement() reason = %q, want %q", reason, tt.wantReason)
			}
		})
	}
}
