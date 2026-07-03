package main

import (
	"testing"
	"time"
)

// Tests for cmd/agent/websocket_agent.go

func TestAG1WebsAgenGetCrowdSecReportIntervalFallback(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	if got := w.GetCrowdSecReportInterval(); got != 5*time.Minute {
		t.Errorf("expected fallback 5m when runtimeConfig is nil, got %v", got)
	}
}

func TestAG1WebsAgenGetCrowdSecReportIntervalConfigured(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{
		runtimeConfig: &AgentRuntimeConfig{CrowdSecReportInterval: 42 * time.Second},
	}
	if got := w.GetCrowdSecReportInterval(); got != 42*time.Second {
		t.Errorf("expected configured 42s, got %v", got)
	}
}

func TestAG1WebsAgenGetFirewallDriftCheckIntervalFallback(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	if got := w.GetFirewallDriftCheckInterval(); got != 30*time.Second {
		t.Errorf("expected fallback 30s when runtimeConfig is nil, got %v", got)
	}
}

func TestAG1WebsAgenGetFirewallDriftCheckIntervalConfigured(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{
		runtimeConfig: &AgentRuntimeConfig{FirewallDriftCheckInterval: 7 * time.Second},
	}
	if got := w.GetFirewallDriftCheckInterval(); got != 7*time.Second {
		t.Errorf("expected configured 7s, got %v", got)
	}
}

func TestAG1WebsAgenUpdateRuntimeConfigNilConfig(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}

	w.UpdateRuntimeConfig(
		1*time.Second,
		2*time.Second,
		3*time.Second,
		4*time.Second,
		5*time.Second,
		6*time.Second,
	)

	if w.runtimeConfig == nil {
		t.Fatalf("expected runtimeConfig to be initialized")
	}
	if w.runtimeConfig.MetricsCollectionInterval != 1*time.Second {
		t.Errorf("expected MetricsCollectionInterval=1s, got %v", w.runtimeConfig.MetricsCollectionInterval)
	}
	if w.runtimeConfig.VPNMonitorInterval != 2*time.Second {
		t.Errorf("expected VPNMonitorInterval=2s, got %v", w.runtimeConfig.VPNMonitorInterval)
	}
	if w.runtimeConfig.CrowdSecReportInterval != 3*time.Second {
		t.Errorf("expected CrowdSecReportInterval=3s, got %v", w.runtimeConfig.CrowdSecReportInterval)
	}
	if w.runtimeConfig.FirewallDriftCheckInterval != 4*time.Second {
		t.Errorf("expected FirewallDriftCheckInterval=4s, got %v", w.runtimeConfig.FirewallDriftCheckInterval)
	}
	if w.runtimeConfig.VPNTrafficMetricsInterval != 5*time.Second {
		t.Errorf("expected VPNTrafficMetricsInterval=5s, got %v", w.runtimeConfig.VPNTrafficMetricsInterval)
	}
	if w.runtimeConfig.OverlayHealthCheckInterval != 6*time.Second {
		t.Errorf("expected OverlayHealthCheckInterval=6s, got %v", w.runtimeConfig.OverlayHealthCheckInterval)
	}
}

func TestAG1WebsAgenUpdateRuntimeConfigOverwritesExisting(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{
		runtimeConfig: &AgentRuntimeConfig{
			MetricsCollectionInterval: 99 * time.Second,
			CrowdSecReportInterval:    99 * time.Second,
		},
	}

	w.UpdateRuntimeConfig(
		10*time.Second,
		20*time.Second,
		30*time.Second,
		40*time.Second,
		50*time.Second,
		60*time.Second,
	)

	if w.GetCrowdSecReportInterval() != 30*time.Second {
		t.Errorf("expected updated CrowdSecReportInterval=30s, got %v", w.GetCrowdSecReportInterval())
	}
	if w.GetFirewallDriftCheckInterval() != 40*time.Second {
		t.Errorf("expected updated FirewallDriftCheckInterval=40s, got %v", w.GetFirewallDriftCheckInterval())
	}
}
