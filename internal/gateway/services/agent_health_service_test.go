package services

import (
	"testing"
	"time"
)

func TestClassifyMetricsFlowByHeartbeat(t *testing.T) {
	now := time.Date(2026, 6, 4, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name          string
		agentCount    int
		heartbeat     time.Time
		wantStatus    string
		wantHealthy   bool
		wantSeconds   int
		wantUpdateNil bool // expect LastUpdateTime == zero
	}{
		{"no agents -> disconnected", 0, time.Time{}, "disconnected", false, 0, true},
		// agents present but no heartbeat seen yet -> disconnected
		{"zero heartbeat -> disconnected", 2, time.Time{}, "disconnected", false, 0, true},
		{"fresh heartbeat -> active", 1, now.Add(-5 * time.Second), "active", true, 5, false},
		{"boundary 30s -> still active", 1, now.Add(-30 * time.Second), "active", true, 30, false},
		{"31s -> disconnected", 1, now.Add(-31 * time.Second), "disconnected", false, 31, false},
		{"very stale -> disconnected", 3, now.Add(-10 * time.Minute), "disconnected", false, 600, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ClassifyMetricsFlowByHeartbeat(now, c.agentCount, c.heartbeat)
			if got.Status != c.wantStatus || got.Healthy != c.wantHealthy {
				t.Errorf("status/healthy = %q/%v, want %q/%v", got.Status, got.Healthy, c.wantStatus, c.wantHealthy)
			}
			if got.SecondsSinceUpdate != c.wantSeconds {
				t.Errorf("SecondsSinceUpdate = %d, want %d", got.SecondsSinceUpdate, c.wantSeconds)
			}
			if c.wantUpdateNil && !got.LastUpdateTime.IsZero() {
				t.Errorf("LastUpdateTime = %v, want zero", got.LastUpdateTime)
			}
			if !c.wantUpdateNil && !got.LastUpdateTime.Equal(c.heartbeat) {
				t.Errorf("LastUpdateTime = %v, want %v", got.LastUpdateTime, c.heartbeat)
			}
		})
	}
}

func TestApplyMetricLagDegradation(t *testing.T) {
	now := time.Date(2026, 6, 4, 12, 0, 0, 0, time.UTC)

	// Unhealthy flow is returned unchanged (no-op).
	unhealthy := MetricsFlowState{Status: "disconnected", Healthy: false, SecondsSinceUpdate: 99}
	if got := ApplyMetricLagDegradation(unhealthy, now, now.Add(-1*time.Hour)); got != unhealthy {
		t.Errorf("unhealthy flow must be unchanged, got %+v", got)
	}

	// Healthy flow, metric lag within threshold -> stays active.
	// heartbeat 5s ago; metric 14s ago; 14 <= 5+10 -> no degrade.
	healthy := MetricsFlowState{Status: "active", Healthy: true, SecondsSinceUpdate: 5, LastUpdateTime: now.Add(-5 * time.Second)}
	if got := ApplyMetricLagDegradation(healthy, now, now.Add(-14*time.Second)); got.Status != "active" || !got.Healthy {
		t.Errorf("within-threshold lag must stay active, got %+v", got)
	}

	// Boundary: metric lag exactly secondsSinceUpdate+10 -> still active (strict >).
	if got := ApplyMetricLagDegradation(healthy, now, now.Add(-15*time.Second)); got.Status != "active" || !got.Healthy {
		t.Errorf("boundary lag (==+10) must stay active, got %+v", got)
	}

	// Just over: metric lag secondsSinceUpdate+11 -> degraded.
	if got := ApplyMetricLagDegradation(healthy, now, now.Add(-16*time.Second)); got.Status != "degraded" || got.Healthy {
		t.Errorf("over-threshold lag must degrade, got %+v", got)
	}
}
