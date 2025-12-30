package mcp

import (
	"testing"
)

func TestPresetDefinitions(t *testing.T) {
	// Test that all required presets are defined
	requiredPresets := []string{"web", "fullstack", "data", "devops", "rust", "python", "node", "docs"}

	for _, name := range requiredPresets {
		t.Run(name, func(t *testing.T) {
			preset := GetPreset(name)
			if preset == nil {
				t.Errorf("expected preset %q to exist", name)
				return
			}

			// Each preset should have at least one server
			if len(preset.Servers) == 0 {
				t.Errorf("preset %q has no servers", name)
			}

			// Each preset should have a description
			if preset.Description == "" {
				t.Errorf("preset %q has no description", name)
			}

			// Each server should have required fields
			for i, server := range preset.Servers {
				if server.Name == "" {
					t.Errorf("preset %q server[%d] has no name", name, i)
				}
				if server.Command == "" {
					t.Errorf("preset %q server[%d] has no command", name, i)
				}
				if len(server.Args) == 0 {
					t.Errorf("preset %q server[%d] has no args", name, i)
				}
			}
		})
	}
}

func TestPresetLookup(t *testing.T) {
	tests := []struct {
		name     string
		preset   string
		exists   bool
		minServers int
	}{
		{
			name:       "web preset exists",
			preset:     "web",
			exists:     true,
			minServers: 2,
		},
		{
			name:       "fullstack preset exists",
			preset:     "fullstack",
			exists:     true,
			minServers: 3,
		},
		{
			name:       "data preset exists",
			preset:     "data",
			exists:     true,
			minServers: 2,
		},
		{
			name:       "devops preset exists",
			preset:     "devops",
			exists:     true,
			minServers: 2,
		},
		{
			name:       "rust preset exists",
			preset:     "rust",
			exists:     true,
			minServers: 2,
		},
		{
			name:       "python preset exists",
			preset:     "python",
			exists:     true,
			minServers: 2,
		},
		{
			name:       "node preset exists",
			preset:     "node",
			exists:     true,
			minServers: 2,
		},
		{
			name:       "docs preset exists",
			preset:     "docs",
			exists:     true,
			minServers: 2,
		},
		{
			name:       "nonexistent preset",
			preset:     "nonexistent",
			exists:     false,
			minServers: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test PresetExists
			if got := PresetExists(tt.preset); got != tt.exists {
				t.Errorf("PresetExists(%q) = %v, want %v", tt.preset, got, tt.exists)
			}

			// Test GetPreset
			preset := GetPreset(tt.preset)
			if tt.exists {
				if preset == nil {
					t.Errorf("GetPreset(%q) = nil, expected preset", tt.preset)
					return
				}
				if len(preset.Servers) < tt.minServers {
					t.Errorf("GetPreset(%q) has %d servers, want at least %d",
						tt.preset, len(preset.Servers), tt.minServers)
				}
			} else {
				if preset != nil {
					t.Errorf("GetPreset(%q) = %v, want nil", tt.preset, preset)
				}
			}
		})
	}
}

func TestListPresets(t *testing.T) {
	presetList := ListPresets()

	// Should have at least 8 presets
	if len(presetList) < 8 {
		t.Errorf("ListPresets() returned %d presets, want at least 8", len(presetList))
	}

	// All listed presets should exist
	for _, name := range presetList {
		if !PresetExists(name) {
			t.Errorf("ListPresets() included %q but PresetExists(%q) = false", name, name)
		}
	}
}

func TestGetAllPresets(t *testing.T) {
	allPresets := GetAllPresets()

	// Should have at least 8 presets
	if len(allPresets) < 8 {
		t.Errorf("GetAllPresets() returned %d presets, want at least 8", len(allPresets))
	}

	// Verify that modifying the returned map doesn't affect the original
	allPresets["test-mutation"] = Preset{Name: "test"}
	if PresetExists("test-mutation") {
		t.Error("GetAllPresets() should return a copy, but original was modified")
	}
}

func TestServerConfigFields(t *testing.T) {
	// Test that web preset has expected server configurations
	preset := GetPreset("web")
	if preset == nil {
		t.Fatal("web preset not found")
	}

	// Check for puppeteer server
	var foundPuppeteer bool
	for _, server := range preset.Servers {
		if server.Name == "puppeteer" {
			foundPuppeteer = true
			if server.Command != "npx" {
				t.Errorf("puppeteer command = %q, want %q", server.Command, "npx")
			}
			if server.Description == "" {
				t.Error("puppeteer server has no description")
			}
		}
	}

	if !foundPuppeteer {
		t.Error("web preset should include puppeteer server")
	}
}
