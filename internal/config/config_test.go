package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestConfigLoad verifies that configuration loads correctly from a YAML file.
func TestConfigLoad(t *testing.T) {
	// Create a temporary config file
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	content := `model: opus
max_sessions: 50
session_timeout: 7200
debug: true
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := Load(cfgFile)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Model != "opus" {
		t.Errorf("expected model 'opus', got '%s'", cfg.Model)
	}
	if cfg.MaxSessions != 50 {
		t.Errorf("expected max_sessions 50, got %d", cfg.MaxSessions)
	}
	if cfg.SessionTimeout != 7200 {
		t.Errorf("expected session_timeout 7200, got %d", cfg.SessionTimeout)
	}
	if !cfg.Debug {
		t.Errorf("expected debug true, got false")
	}
}

// TestConfigLoadDefaults verifies that defaults are used when no config file exists.
func TestConfigLoadDefaults(t *testing.T) {
	// Load without a config file - should use defaults
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	defaults := DefaultConfig()

	if cfg.Model != defaults.Model {
		t.Errorf("expected default model '%s', got '%s'", defaults.Model, cfg.Model)
	}
	if cfg.MaxSessions != defaults.MaxSessions {
		t.Errorf("expected default max_sessions %d, got %d", defaults.MaxSessions, cfg.MaxSessions)
	}
	if cfg.SessionTimeout != defaults.SessionTimeout {
		t.Errorf("expected default session_timeout %d, got %d", defaults.SessionTimeout, cfg.SessionTimeout)
	}
	if cfg.Debug != defaults.Debug {
		t.Errorf("expected default debug %v, got %v", defaults.Debug, cfg.Debug)
	}
}

// TestConfigLoadMissingFile verifies that explicit config file path returns error if missing.
func TestConfigLoadMissingFile(t *testing.T) {
	_, err := Load("/nonexistent/path/to/config.yaml")
	if err == nil {
		t.Error("expected error for missing config file, got nil")
	}
}

// TestEnvOverride verifies that environment variables override config values.
func TestEnvOverride(t *testing.T) {
	// Create a config file with base values
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	content := `model: sonnet
max_sessions: 100
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	// Set environment variables to override
	os.Setenv("CE_MODEL", "opus")
	os.Setenv("CE_MAX_SESSIONS", "200")
	defer func() {
		os.Unsetenv("CE_MODEL")
		os.Unsetenv("CE_MAX_SESSIONS")
	}()

	cfg, err := Load(cfgFile)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Environment variables should override file values
	if cfg.Model != "opus" {
		t.Errorf("expected model 'opus' from env, got '%s'", cfg.Model)
	}
	if cfg.MaxSessions != 200 {
		t.Errorf("expected max_sessions 200 from env, got %d", cfg.MaxSessions)
	}
}

// TestEnvOverrideDefaults verifies that environment variables override default values.
func TestEnvOverrideDefaults(t *testing.T) {
	// Set environment variables
	os.Setenv("CE_MODEL", "haiku")
	os.Setenv("CE_DEBUG", "true")
	defer func() {
		os.Unsetenv("CE_MODEL")
		os.Unsetenv("CE_DEBUG")
	}()

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Model != "haiku" {
		t.Errorf("expected model 'haiku' from env, got '%s'", cfg.Model)
	}
	if !cfg.Debug {
		t.Errorf("expected debug true from env, got false")
	}
}

// TestFlagOverride verifies that CLI flags can override config values via viper binding.
func TestFlagOverride(t *testing.T) {
	// Create a config file
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	content := `model: sonnet
max_sessions: 100
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	// Load config with viper instance
	cfg, v, err := LoadWithViper(cfgFile)
	if err != nil {
		t.Fatalf("LoadWithViper() error = %v", err)
	}

	// Verify initial config values
	if cfg.Model != "sonnet" {
		t.Errorf("expected initial model 'sonnet', got '%s'", cfg.Model)
	}

	// Simulate flag override by directly setting the viper value
	// (In real usage, this would be done via cobra.BindPFlag)
	v.Set("model", "opus")
	v.Set("debug", true)

	// Re-read the config after "flag" override
	var updatedCfg Config
	if err := v.Unmarshal(&updatedCfg); err != nil {
		t.Fatalf("failed to unmarshal updated config: %v", err)
	}

	if updatedCfg.Model != "opus" {
		t.Errorf("expected model 'opus' after flag override, got '%s'", updatedCfg.Model)
	}
	if !updatedCfg.Debug {
		t.Errorf("expected debug true after flag override, got false")
	}
}

// TestDefaultConfig verifies the default config values.
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Model != "sonnet" {
		t.Errorf("expected default model 'sonnet', got '%s'", cfg.Model)
	}
	if cfg.MaxSessions != 100 {
		t.Errorf("expected default max_sessions 100, got %d", cfg.MaxSessions)
	}
	if cfg.SessionTimeout != 3600 {
		t.Errorf("expected default session_timeout 3600, got %d", cfg.SessionTimeout)
	}
	if cfg.Debug {
		t.Errorf("expected default debug false, got true")
	}
}

// TestLoadWithViper verifies LoadWithViper returns both config and viper instance.
func TestLoadWithViper(t *testing.T) {
	cfg, v, err := LoadWithViper("")
	if err != nil {
		t.Fatalf("LoadWithViper() error = %v", err)
	}

	if cfg == nil {
		t.Error("expected non-nil config")
	}
	if v == nil {
		t.Error("expected non-nil viper instance")
	}

	// Verify viper has the expected defaults
	if v.GetString("model") != "sonnet" {
		t.Errorf("expected viper model 'sonnet', got '%s'", v.GetString("model"))
	}
}

// TestPartialConfig verifies that partial config files work with defaults.
func TestPartialConfig(t *testing.T) {
	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")

	// Only set model, other values should be defaults
	content := `model: opus
`
	if err := os.WriteFile(cfgFile, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := Load(cfgFile)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Model from file
	if cfg.Model != "opus" {
		t.Errorf("expected model 'opus', got '%s'", cfg.Model)
	}
	// Other values from defaults
	if cfg.MaxSessions != 100 {
		t.Errorf("expected default max_sessions 100, got %d", cfg.MaxSessions)
	}
	if cfg.SessionTimeout != 3600 {
		t.Errorf("expected default session_timeout 3600, got %d", cfg.SessionTimeout)
	}
}
