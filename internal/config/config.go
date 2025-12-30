// Package config provides configuration management for Context Engine.
// It handles loading from ~/.config/ce/config.yaml, environment variables,
// and CLI flag overrides using Viper.
package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config holds all configuration values for Context Engine.
type Config struct {
	Model          string `mapstructure:"model"`
	MaxSessions    int    `mapstructure:"max_sessions"`
	SessionTimeout int    `mapstructure:"session_timeout"`
	Debug          bool   `mapstructure:"debug"`
}

// DefaultConfig returns a Config with default values.
func DefaultConfig() *Config {
	return &Config{
		Model:          "sonnet",
		MaxSessions:    100,
		SessionTimeout: 3600,
		Debug:          false,
	}
}

// Load initializes and loads the configuration.
// It sets up config file paths, environment variable binding, and defaults.
// If cfgFile is non-empty, it will be used directly; otherwise, it searches
// standard locations (~/.config/ce/config.yaml, ./config.yaml).
func Load(cfgFile string) (*Config, error) {
	v := viper.New()

	if cfgFile != "" {
		v.SetConfigFile(cfgFile)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")

		// Add config paths
		if home, err := os.UserHomeDir(); err == nil {
			v.AddConfigPath(filepath.Join(home, ".config", "ce"))
		}
		v.AddConfigPath(".")
	}

	// Environment variables with CE_ prefix
	v.SetEnvPrefix("CE")
	v.AutomaticEnv()

	// Set defaults
	v.SetDefault("model", "sonnet")
	v.SetDefault("max_sessions", 100)
	v.SetDefault("session_timeout", 3600)
	v.SetDefault("debug", false)

	// Read config file (ignore if not found)
	if err := v.ReadInConfig(); err != nil {
		// Config file not found is not an error - we have defaults
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			// Only return error if it's not a "not found" error
			// and the user explicitly specified a config file
			if cfgFile != "" {
				return nil, err
			}
		}
	}

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// LoadWithViper loads configuration and returns both the Config and the Viper instance.
// This is useful when CLI flags need to be bound to the viper instance.
func LoadWithViper(cfgFile string) (*Config, *viper.Viper, error) {
	v := viper.New()

	if cfgFile != "" {
		v.SetConfigFile(cfgFile)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")

		// Add config paths
		if home, err := os.UserHomeDir(); err == nil {
			v.AddConfigPath(filepath.Join(home, ".config", "ce"))
		}
		v.AddConfigPath(".")
	}

	// Environment variables with CE_ prefix
	v.SetEnvPrefix("CE")
	v.AutomaticEnv()

	// Set defaults
	v.SetDefault("model", "sonnet")
	v.SetDefault("max_sessions", 100)
	v.SetDefault("session_timeout", 3600)
	v.SetDefault("debug", false)

	// Read config file (ignore if not found)
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			if cfgFile != "" {
				return nil, nil, err
			}
		}
	}

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, nil, err
	}

	return cfg, v, nil
}

// Get returns the value for a key from the global viper instance.
// This is a convenience function for accessing config values.
func Get(key string) interface{} {
	return viper.Get(key)
}

// GetString returns the value for a key as a string.
func GetString(key string) string {
	return viper.GetString(key)
}

// GetInt returns the value for a key as an int.
func GetInt(key string) int {
	return viper.GetInt(key)
}

// GetBool returns the value for a key as a bool.
func GetBool(key string) bool {
	return viper.GetBool(key)
}
