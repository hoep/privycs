package main

// Coverage tests for notification_health_monitor.go (Phase F-129).
//
// Covers the pure / synchronous-state-machine parts:
//   DefaultHealthMonitorConfig -- baseline-defaults factory
//   NewHealthMonitor           -- constructor wires fields cleanly
//   SetThresholdService        -- wiring of optional services
//   UpdateMetricsLastSeen      -- map-mutation + alert-clearance
//   UpdateAgentLastSeen        -- map-mutation (without reconnect dispatch)
//   getEffectiveConfig         -- falls back to base config when no
//                                 threshold service is wired up
//
// Skipped: monitorAgentConnectivity / monitorVPNMetrics /
// monitorCertificates / Start / Stop -- they are long-running tickers
// that need the dispatcher + DB stack.

import (
	"context"
	"testing"
	"time"
)

// ============================================================================
// DefaultHealthMonitorConfig -- pin every default
// ============================================================================

// CONTRACT PIN: each default is consumed by downstream alert
// thresholds. The 3-minute agent-stale threshold (180s) tolerates
// "multiple missed heartbeats"; tightening it would page on every
// brief network blip. Pin every numeric default.
func TestDefaultHealthMonitorConfig_PinsAllDefaults(t *testing.T) {
	t.Parallel()
	c := DefaultHealthMonitorConfig()
	if c.VPNMetricsCheckInterval != 30*time.Second {
		t.Errorf("VPNMetricsCheckInterval: %v", c.VPNMetricsCheckInterval)
	}
	if c.VPNMetricsStaleThreshold != 180*time.Second {
		t.Errorf("VPNMetricsStaleThreshold: %v", c.VPNMetricsStaleThreshold)
	}
	if c.AgentCheckInterval != 30*time.Second {
		t.Errorf("AgentCheckInterval: %v", c.AgentCheckInterval)
	}
	if c.AgentStaleThreshold != 180*time.Second {
		t.Errorf("AgentStaleThreshold: %v", c.AgentStaleThreshold)
	}
	if c.CertCheckInterval != 1*time.Hour {
		t.Errorf("CertCheckInterval: %v", c.CertCheckInterval)
	}
	if c.CertWarningDays != 30 {
		t.Errorf("CertWarningDays: %d", c.CertWarningDays)
	}
	if c.ResourceCheckInterval != 60*time.Second {
		t.Errorf("ResourceCheckInterval: %v", c.ResourceCheckInterval)
	}
	if c.CPUWarningThreshold != 90.0 {
		t.Errorf("CPUWarningThreshold: %v", c.CPUWarningThreshold)
	}
	if c.MemoryWarningThreshold != 90.0 {
		t.Errorf("MemoryWarningThreshold: %v", c.MemoryWarningThreshold)
	}
	if c.DiskWarningThreshold != 85.0 {
		t.Errorf("DiskWarningThreshold: %v", c.DiskWarningThreshold)
	}
}

// ============================================================================
// NewHealthMonitor -- constructor initialises all internal maps
// ============================================================================

func TestNewHealthMonitor_InitializesInternalMaps(t *testing.T) {
	t.Parallel()
	h := NewHealthMonitor(nil, nil, DefaultHealthMonitorConfig())
	if h == nil {
		t.Fatal("monitor must not be nil")
	}
	// CONTRACT PIN: a nil internal map would cause map-write panics
	// on the very first heartbeat. Pin that they're all initialised.
	if h.agentLastSeen == nil {
		t.Error("agentLastSeen map not initialised")
	}
	if h.metricsLastSeen == nil {
		t.Error("metricsLastSeen map not initialised")
	}
	if h.agentHostnames == nil {
		t.Error("agentHostnames map not initialised")
	}
	if h.alertedAgents == nil {
		t.Error("alertedAgents map not initialised")
	}
	if h.alertedMetrics == nil {
		t.Error("alertedMetrics map not initialised")
	}
	if h.alertedCerts == nil {
		t.Error("alertedCerts map not initialised")
	}
	if h.shutdown == nil {
		t.Error("shutdown channel not initialised")
	}
}

// ============================================================================
// SetThresholdService
// ============================================================================

// CONTRACT PIN: SetThresholdService is the wiring point for the
// optional user-threshold subsystem. Calling it MUST store both
// references without touching the rest of the monitor's state.
func TestSetThresholdService_StoresBothReferences(t *testing.T) {
	t.Parallel()
	h := NewHealthMonitor(nil, nil, DefaultHealthMonitorConfig())
	ts := &NotificationThresholdService{}
	fd := &FlappingDetector{}
	h.SetThresholdService(ts, fd)
	if h.thresholdService != ts {
		t.Error("thresholdService dependency lost")
	}
	if h.flappingDetector != fd {
		t.Error("flappingDetector dependency lost")
	}
}

// ============================================================================
// UpdateAgentLastSeen / UpdateMetricsLastSeen -- map mutations
// ============================================================================

// CONTRACT PIN: a heartbeat from an agent that was NOT previously
// alerted as disconnected MUST be a quiet update -- it must not
// fan out a reconnect notification. The dispatch path only fires
// when wasAlerted == true.
func TestUpdateAgentLastSeen_NewAgentSilentUpdate(t *testing.T) {
	t.Parallel()
	h := NewHealthMonitor(nil, nil, DefaultHealthMonitorConfig())
	h.UpdateAgentLastSeen("agent-1", "router1")

	if _, ok := h.agentLastSeen["agent-1"]; !ok {
		t.Error("agent last-seen not recorded")
	}
	if h.agentHostnames["agent-1"] != "router1" {
		t.Errorf("hostname: got %q want router1", h.agentHostnames["agent-1"])
	}
}

// CONTRACT PIN: when metrics resume for a previously-alerted agent,
// the alerted flag MUST be cleared so the next stale window can
// re-alert. Without this reset, a single stale window would mark
// the agent permanently "alerted = true" and silence future alerts.
func TestUpdateMetricsLastSeen_ClearsAlertedFlag(t *testing.T) {
	t.Parallel()
	h := NewHealthMonitor(nil, nil, DefaultHealthMonitorConfig())
	h.alertedMetrics["agent-1"] = true

	h.UpdateMetricsLastSeen("agent-1", "router1")
	if h.alertedMetrics["agent-1"] {
		t.Error("alertedMetrics must be cleared when metrics resume")
	}
	if _, ok := h.metricsLastSeen["agent-1"]; !ok {
		t.Error("metricsLastSeen not updated")
	}
}

func TestUpdateMetricsLastSeen_NewAgentQuietPath(t *testing.T) {
	t.Parallel()
	h := NewHealthMonitor(nil, nil, DefaultHealthMonitorConfig())
	h.UpdateMetricsLastSeen("agent-1", "router1")
	if h.alertedMetrics["agent-1"] {
		t.Error("a fresh agent must not be marked alerted by an update")
	}
}

// ============================================================================
// getEffectiveConfig -- falls back to base config without threshold service
// ============================================================================

// CONTRACT PIN: when no threshold service is wired up, the monitor
// MUST return its baked-in config unchanged. This is the cold-boot
// path before the threshold service is initialised; without this
// fallback, every monitor cycle would dereference a nil pointer.
func TestGetEffectiveConfig_NoThresholdServiceReturnsBaseConfig(t *testing.T) {
	t.Parallel()
	base := DefaultHealthMonitorConfig()
	h := NewHealthMonitor(nil, nil, base)
	got := h.getEffectiveConfig(context.Background())
	if got.AgentStaleThreshold != base.AgentStaleThreshold {
		t.Errorf("fallback config drifted: got %v want %v",
			got.AgentStaleThreshold, base.AgentStaleThreshold)
	}
}
