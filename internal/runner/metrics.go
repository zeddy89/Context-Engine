// Package runner provides session execution and prompt building for Claude Code.
package runner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// MetricsFile is the default path for metrics storage relative to project root.
const MetricsFile = ".agent/metrics.json"

// SessionMetric represents metrics for a single session execution.
type SessionMetric struct {
	// FeatureID is the ID of the feature implemented.
	FeatureID string `json:"feature_id"`

	// StartTime is when the session started.
	StartTime time.Time `json:"start_time"`

	// Duration is how long the session took.
	Duration time.Duration `json:"duration"`

	// Success indicates if the session completed successfully.
	Success bool `json:"success"`

	// ExitCode from the claude command.
	ExitCode int `json:"exit_code"`

	// Error message if the session failed.
	Error string `json:"error,omitempty"`
}

// MarshalJSON custom marshals SessionMetric to handle Duration as string.
func (s SessionMetric) MarshalJSON() ([]byte, error) {
	type Alias SessionMetric
	return json.Marshal(&struct {
		Duration string `json:"duration"`
		*Alias
	}{
		Duration: s.Duration.String(),
		Alias:    (*Alias)(&s),
	})
}

// UnmarshalJSON custom unmarshals SessionMetric to handle Duration as string.
func (s *SessionMetric) UnmarshalJSON(data []byte) error {
	type Alias SessionMetric
	aux := &struct {
		Duration string `json:"duration"`
		*Alias
	}{
		Alias: (*Alias)(s),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.Duration != "" {
		d, err := time.ParseDuration(aux.Duration)
		if err != nil {
			return fmt.Errorf("parsing duration: %w", err)
		}
		s.Duration = d
	}
	return nil
}

// Metrics holds aggregated session metrics.
type Metrics struct {
	// Sessions is a list of all recorded sessions.
	Sessions []SessionMetric `json:"sessions"`

	// TotalSessions is the total number of sessions.
	TotalSessions int `json:"total_sessions"`

	// SuccessfulSessions is the number of successful sessions.
	SuccessfulSessions int `json:"successful_sessions"`

	// FailedSessions is the number of failed sessions.
	FailedSessions int `json:"failed_sessions"`

	// TotalDuration is the total time spent across all sessions.
	TotalDuration time.Duration `json:"total_duration"`

	// AverageDuration is the average session duration.
	AverageDuration time.Duration `json:"average_duration"`

	// SuccessRate is the percentage of successful sessions (0-100).
	SuccessRate float64 `json:"success_rate"`

	// FeaturesPerHour is the rate of successful features per hour.
	FeaturesPerHour float64 `json:"features_per_hour"`

	// LastUpdated is when these metrics were last updated.
	LastUpdated time.Time `json:"last_updated"`
}

// MarshalJSON custom marshals Metrics to handle Duration fields as strings.
func (m Metrics) MarshalJSON() ([]byte, error) {
	type Alias Metrics
	return json.Marshal(&struct {
		TotalDuration   string `json:"total_duration"`
		AverageDuration string `json:"average_duration"`
		*Alias
	}{
		TotalDuration:   m.TotalDuration.String(),
		AverageDuration: m.AverageDuration.String(),
		Alias:           (*Alias)(&m),
	})
}

// UnmarshalJSON custom unmarshals Metrics to handle Duration fields as strings.
func (m *Metrics) UnmarshalJSON(data []byte) error {
	type Alias Metrics
	aux := &struct {
		TotalDuration   string `json:"total_duration"`
		AverageDuration string `json:"average_duration"`
		*Alias
	}{
		Alias: (*Alias)(m),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.TotalDuration != "" {
		d, err := time.ParseDuration(aux.TotalDuration)
		if err != nil {
			return fmt.Errorf("parsing total_duration: %w", err)
		}
		m.TotalDuration = d
	}
	if aux.AverageDuration != "" {
		d, err := time.ParseDuration(aux.AverageDuration)
		if err != nil {
			return fmt.Errorf("parsing average_duration: %w", err)
		}
		m.AverageDuration = d
	}
	return nil
}

// recalculate updates derived metrics from the sessions list.
func (m *Metrics) recalculate() {
	m.TotalSessions = len(m.Sessions)
	m.SuccessfulSessions = 0
	m.FailedSessions = 0
	m.TotalDuration = 0

	for _, s := range m.Sessions {
		m.TotalDuration += s.Duration
		if s.Success {
			m.SuccessfulSessions++
		} else {
			m.FailedSessions++
		}
	}

	if m.TotalSessions > 0 {
		m.AverageDuration = m.TotalDuration / time.Duration(m.TotalSessions)
		m.SuccessRate = float64(m.SuccessfulSessions) / float64(m.TotalSessions) * 100
	} else {
		m.AverageDuration = 0
		m.SuccessRate = 0
	}

	// Calculate features per hour based on successful sessions
	if m.TotalDuration > 0 {
		hours := m.TotalDuration.Hours()
		m.FeaturesPerHour = float64(m.SuccessfulSessions) / hours
	} else {
		m.FeaturesPerHour = 0
	}

	m.LastUpdated = time.Now()
}

// Record adds a new session metric and recalculates aggregates.
func (m *Metrics) Record(metric SessionMetric) {
	m.Sessions = append(m.Sessions, metric)
	m.recalculate()
}

// RecordFromResult creates a SessionMetric from a SessionResult and records it.
func (m *Metrics) RecordFromResult(featureID string, startTime time.Time, result *SessionResult) {
	metric := SessionMetric{
		FeatureID: featureID,
		StartTime: startTime,
		Duration:  result.Duration,
		Success:   result.Success(),
		ExitCode:  result.ExitCode,
	}
	if result.Error != nil {
		metric.Error = result.Error.Error()
	}
	m.Record(metric)
}

// LoadMetrics loads metrics from a JSON file.
// If the file doesn't exist, returns an empty Metrics struct.
func LoadMetrics(projectPath string) (*Metrics, error) {
	path := filepath.Join(projectPath, MetricsFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Metrics{Sessions: []SessionMetric{}}, nil
		}
		return nil, fmt.Errorf("reading metrics file: %w", err)
	}

	var m Metrics
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parsing metrics JSON: %w", err)
	}

	// Ensure sessions slice is initialized
	if m.Sessions == nil {
		m.Sessions = []SessionMetric{}
	}

	return &m, nil
}

// SaveMetrics saves metrics to a JSON file.
func SaveMetrics(projectPath string, m *Metrics) error {
	path := filepath.Join(projectPath, MetricsFile)

	// Ensure the .agent directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating metrics directory: %w", err)
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling metrics: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing metrics file: %w", err)
	}

	return nil
}

// NewMetrics creates an empty Metrics struct.
func NewMetrics() *Metrics {
	return &Metrics{
		Sessions: []SessionMetric{},
	}
}

// GetSessionByFeatureID returns all sessions for a given feature ID.
func (m *Metrics) GetSessionByFeatureID(featureID string) []SessionMetric {
	var sessions []SessionMetric
	for _, s := range m.Sessions {
		if s.FeatureID == featureID {
			sessions = append(sessions, s)
		}
	}
	return sessions
}

// GetRecentSessions returns the N most recent sessions.
func (m *Metrics) GetRecentSessions(n int) []SessionMetric {
	if n <= 0 || len(m.Sessions) == 0 {
		return []SessionMetric{}
	}
	if n > len(m.Sessions) {
		n = len(m.Sessions)
	}
	// Sessions are appended, so most recent are at the end
	start := len(m.Sessions) - n
	return m.Sessions[start:]
}
