package runner

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMetricsRecord(t *testing.T) {
	t.Run("record single session", func(t *testing.T) {
		m := NewMetrics()

		metric := SessionMetric{
			FeatureID: "F001",
			StartTime: time.Now(),
			Duration:  5 * time.Minute,
			Success:   true,
			ExitCode:  0,
		}
		m.Record(metric)

		if m.TotalSessions != 1 {
			t.Errorf("TotalSessions = %d, want 1", m.TotalSessions)
		}
		if m.SuccessfulSessions != 1 {
			t.Errorf("SuccessfulSessions = %d, want 1", m.SuccessfulSessions)
		}
		if m.FailedSessions != 0 {
			t.Errorf("FailedSessions = %d, want 0", m.FailedSessions)
		}
		if m.SuccessRate != 100 {
			t.Errorf("SuccessRate = %f, want 100", m.SuccessRate)
		}
	})

	t.Run("record multiple sessions", func(t *testing.T) {
		m := NewMetrics()

		// Record 3 successful, 1 failed
		for i := 0; i < 3; i++ {
			m.Record(SessionMetric{
				FeatureID: "F00" + string(rune('1'+i)),
				StartTime: time.Now(),
				Duration:  10 * time.Minute,
				Success:   true,
				ExitCode:  0,
			})
		}
		m.Record(SessionMetric{
			FeatureID: "F004",
			StartTime: time.Now(),
			Duration:  5 * time.Minute,
			Success:   false,
			ExitCode:  1,
			Error:     "test failed",
		})

		if m.TotalSessions != 4 {
			t.Errorf("TotalSessions = %d, want 4", m.TotalSessions)
		}
		if m.SuccessfulSessions != 3 {
			t.Errorf("SuccessfulSessions = %d, want 3", m.SuccessfulSessions)
		}
		if m.FailedSessions != 1 {
			t.Errorf("FailedSessions = %d, want 1", m.FailedSessions)
		}
		if m.SuccessRate != 75 {
			t.Errorf("SuccessRate = %f, want 75", m.SuccessRate)
		}
		if m.TotalDuration != 35*time.Minute {
			t.Errorf("TotalDuration = %v, want 35m", m.TotalDuration)
		}
	})

	t.Run("record from result", func(t *testing.T) {
		m := NewMetrics()

		result := &SessionResult{
			ExitCode: 0,
			Duration: 15 * time.Minute,
			Error:    nil,
		}
		startTime := time.Now().Add(-15 * time.Minute)
		m.RecordFromResult("F010", startTime, result)

		if len(m.Sessions) != 1 {
			t.Fatalf("Sessions length = %d, want 1", len(m.Sessions))
		}
		if m.Sessions[0].FeatureID != "F010" {
			t.Errorf("FeatureID = %s, want F010", m.Sessions[0].FeatureID)
		}
		if !m.Sessions[0].Success {
			t.Error("Session should be successful")
		}
	})

	t.Run("features per hour calculation", func(t *testing.T) {
		m := NewMetrics()

		// Record 6 successful sessions each taking 10 minutes = 1 hour total
		for i := 0; i < 6; i++ {
			m.Record(SessionMetric{
				FeatureID: "F00" + string(rune('1'+i)),
				StartTime: time.Now(),
				Duration:  10 * time.Minute,
				Success:   true,
				ExitCode:  0,
			})
		}

		// 6 features in 1 hour = 6 features/hour
		if m.FeaturesPerHour != 6 {
			t.Errorf("FeaturesPerHour = %f, want 6", m.FeaturesPerHour)
		}
	})
}

func TestMetricsLoad(t *testing.T) {
	t.Run("load from non-existent file", func(t *testing.T) {
		tmpDir := t.TempDir()

		m, err := LoadMetrics(tmpDir)
		if err != nil {
			t.Fatalf("LoadMetrics failed: %v", err)
		}
		if m == nil {
			t.Fatal("Metrics should not be nil")
		}
		if m.TotalSessions != 0 {
			t.Errorf("TotalSessions = %d, want 0", m.TotalSessions)
		}
		if m.Sessions == nil {
			t.Error("Sessions should be initialized")
		}
	})

	t.Run("save and load metrics", func(t *testing.T) {
		tmpDir := t.TempDir()

		// Create and save metrics
		m := NewMetrics()
		m.Record(SessionMetric{
			FeatureID: "F001",
			StartTime: time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			Duration:  5 * time.Minute,
			Success:   true,
			ExitCode:  0,
		})
		m.Record(SessionMetric{
			FeatureID: "F002",
			StartTime: time.Date(2024, 1, 15, 10, 10, 0, 0, time.UTC),
			Duration:  10 * time.Minute,
			Success:   false,
			ExitCode:  1,
			Error:     "compilation error",
		})

		if err := SaveMetrics(tmpDir, m); err != nil {
			t.Fatalf("SaveMetrics failed: %v", err)
		}

		// Verify file exists
		path := filepath.Join(tmpDir, MetricsFile)
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("Metrics file not created: %v", err)
		}

		// Load and verify
		loaded, err := LoadMetrics(tmpDir)
		if err != nil {
			t.Fatalf("LoadMetrics failed: %v", err)
		}

		if loaded.TotalSessions != 2 {
			t.Errorf("TotalSessions = %d, want 2", loaded.TotalSessions)
		}
		if loaded.SuccessfulSessions != 1 {
			t.Errorf("SuccessfulSessions = %d, want 1", loaded.SuccessfulSessions)
		}
		if loaded.FailedSessions != 1 {
			t.Errorf("FailedSessions = %d, want 1", loaded.FailedSessions)
		}
		if loaded.TotalDuration != 15*time.Minute {
			t.Errorf("TotalDuration = %v, want 15m", loaded.TotalDuration)
		}
		if len(loaded.Sessions) != 2 {
			t.Fatalf("Sessions length = %d, want 2", len(loaded.Sessions))
		}
		if loaded.Sessions[0].FeatureID != "F001" {
			t.Errorf("First session FeatureID = %s, want F001", loaded.Sessions[0].FeatureID)
		}
		if loaded.Sessions[1].Error != "compilation error" {
			t.Errorf("Second session Error = %s, want 'compilation error'", loaded.Sessions[1].Error)
		}
	})

	t.Run("load invalid JSON", func(t *testing.T) {
		tmpDir := t.TempDir()
		agentDir := filepath.Join(tmpDir, ".agent")
		if err := os.MkdirAll(agentDir, 0755); err != nil {
			t.Fatalf("Failed to create .agent dir: %v", err)
		}

		path := filepath.Join(agentDir, "metrics.json")
		if err := os.WriteFile(path, []byte("not json"), 0644); err != nil {
			t.Fatalf("Failed to write invalid JSON: %v", err)
		}

		_, err := LoadMetrics(tmpDir)
		if err == nil {
			t.Error("LoadMetrics should fail on invalid JSON")
		}
	})
}

func TestMetricsHelpers(t *testing.T) {
	t.Run("get sessions by feature ID", func(t *testing.T) {
		m := NewMetrics()

		// Record multiple sessions for same feature
		m.Record(SessionMetric{FeatureID: "F001", Duration: 5 * time.Minute, Success: true})
		m.Record(SessionMetric{FeatureID: "F002", Duration: 10 * time.Minute, Success: true})
		m.Record(SessionMetric{FeatureID: "F001", Duration: 3 * time.Minute, Success: false})

		sessions := m.GetSessionByFeatureID("F001")
		if len(sessions) != 2 {
			t.Errorf("GetSessionByFeatureID returned %d sessions, want 2", len(sessions))
		}

		sessions = m.GetSessionByFeatureID("F003")
		if len(sessions) != 0 {
			t.Errorf("GetSessionByFeatureID for non-existent feature returned %d sessions, want 0", len(sessions))
		}
	})

	t.Run("get recent sessions", func(t *testing.T) {
		m := NewMetrics()

		for i := 1; i <= 5; i++ {
			m.Record(SessionMetric{
				FeatureID: "F00" + string(rune('0'+i)),
				Duration:  time.Duration(i) * time.Minute,
				Success:   true,
			})
		}

		recent := m.GetRecentSessions(3)
		if len(recent) != 3 {
			t.Fatalf("GetRecentSessions(3) returned %d sessions, want 3", len(recent))
		}
		if recent[0].FeatureID != "F003" {
			t.Errorf("First recent session = %s, want F003", recent[0].FeatureID)
		}
		if recent[2].FeatureID != "F005" {
			t.Errorf("Last recent session = %s, want F005", recent[2].FeatureID)
		}

		// Request more than available
		all := m.GetRecentSessions(10)
		if len(all) != 5 {
			t.Errorf("GetRecentSessions(10) returned %d sessions, want 5", len(all))
		}

		// Edge cases
		empty := m.GetRecentSessions(0)
		if len(empty) != 0 {
			t.Errorf("GetRecentSessions(0) returned %d sessions, want 0", len(empty))
		}

		empty = m.GetRecentSessions(-1)
		if len(empty) != 0 {
			t.Errorf("GetRecentSessions(-1) returned %d sessions, want 0", len(empty))
		}
	})

	t.Run("empty metrics", func(t *testing.T) {
		m := NewMetrics()

		if m.TotalSessions != 0 {
			t.Errorf("TotalSessions = %d, want 0", m.TotalSessions)
		}
		if m.SuccessRate != 0 {
			t.Errorf("SuccessRate = %f, want 0", m.SuccessRate)
		}
		if m.FeaturesPerHour != 0 {
			t.Errorf("FeaturesPerHour = %f, want 0", m.FeaturesPerHour)
		}

		recent := m.GetRecentSessions(5)
		if len(recent) != 0 {
			t.Errorf("GetRecentSessions on empty metrics returned %d sessions, want 0", len(recent))
		}
	})
}

func TestSessionMetricJSON(t *testing.T) {
	t.Run("marshal and unmarshal session metric", func(t *testing.T) {
		original := SessionMetric{
			FeatureID: "F001",
			StartTime: time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			Duration:  5*time.Minute + 30*time.Second,
			Success:   true,
			ExitCode:  0,
		}

		// Marshal
		data, err := original.MarshalJSON()
		if err != nil {
			t.Fatalf("MarshalJSON failed: %v", err)
		}

		// Unmarshal
		var loaded SessionMetric
		if err := loaded.UnmarshalJSON(data); err != nil {
			t.Fatalf("UnmarshalJSON failed: %v", err)
		}

		if loaded.Duration != original.Duration {
			t.Errorf("Duration = %v, want %v", loaded.Duration, original.Duration)
		}
		if loaded.FeatureID != original.FeatureID {
			t.Errorf("FeatureID = %s, want %s", loaded.FeatureID, original.FeatureID)
		}
	})
}
