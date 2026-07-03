package main

import (
	"testing"
	"time"
)

func AG1WebsLateMoniNewAgent(gatewayURL string) *WebSocketAgent {
	return &WebSocketAgent{
		config: &GatewayClientConfig{
			AgentID:    "test-agent-1",
			GatewayURL: gatewayURL,
		},
	}
}

// ============================================================================
// NewLatencyMonitor
// ============================================================================

func TestAG1WebsLateMoniNewLatencyMonitor(t *testing.T) {
	agent := AG1WebsLateMoniNewAgent("wss://gateway.example.com:8443/ws")
	lm := NewLatencyMonitor(agent, 30*time.Second)

	if lm == nil {
		t.Fatal("expected non-nil LatencyMonitor")
	}
	if lm.gatewayID != "gateway.example.com" {
		t.Errorf("unexpected gatewayID: %q", lm.gatewayID)
	}
	if lm.serverHostname != "gateway.example.com" {
		t.Errorf("unexpected serverHostname: %q", lm.serverHostname)
	}
	if lm.gatewayEndpoint != "gateway.example.com:8443" {
		t.Errorf("unexpected gatewayEndpoint: %q", lm.gatewayEndpoint)
	}
	if lm.interval != 30*time.Second {
		t.Errorf("unexpected interval: %v", lm.interval)
	}
	if lm.stopCh == nil {
		t.Error("expected stopCh to be initialized")
	}
}

func TestAG1WebsLateMoniNewLatencyMonitorNoPort(t *testing.T) {
	agent := AG1WebsLateMoniNewAgent("wss://gateway.example.com/ws")
	lm := NewLatencyMonitor(agent, time.Minute)

	if lm.gatewayEndpoint != "gateway.example.com" {
		t.Errorf("unexpected gatewayEndpoint without port: %q", lm.gatewayEndpoint)
	}
}

func TestAG1WebsLateMoniNewLatencyMonitorInvalidURL(t *testing.T) {
	agent := AG1WebsLateMoniNewAgent("://bad-url")
	lm := NewLatencyMonitor(agent, time.Minute)

	if lm.gatewayID != "unknown" {
		t.Errorf("expected fallback gatewayID for invalid URL, got %q", lm.gatewayID)
	}
}

// ============================================================================
// Stop (never started - measurementTicker is nil)
// ============================================================================

func TestAG1WebsLateMoniStopNeverStarted(t *testing.T) {
	agent := AG1WebsLateMoniNewAgent("wss://gateway.example.com:443/ws")
	lm := NewLatencyMonitor(agent, time.Minute)

	// measurementTicker is nil since Start() was never called - Stop must
	// guard against that and simply close stopCh.
	lm.Stop()
}

// ============================================================================
// sendMeasurementToGateway
// ============================================================================

func TestAG1WebsLateMoniSendMeasurementToGatewaySuccessCase(t *testing.T) {
	agent := AG1WebsLateMoniNewAgent("wss://gateway.example.com:443/ws")
	lm := NewLatencyMonitor(agent, time.Minute)

	measurement := &LatencyMeasurement{
		GatewayID:          lm.gatewayID,
		Hostname:           lm.serverHostname,
		LatencyMS:          12.5,
		MinLatencyMS:       10.0,
		MaxLatencyMS:       15.0,
		AvgLatencyMS:       12.5,
		JitterMS:           5.0,
		PacketLossPercent:  0,
		PacketsSent:        4,
		PacketsReceived:    4,
		MeasurementType:    "icmp_ping",
		MeasurementSuccess: true,
		GatewayEndpoint:    lm.gatewayEndpoint,
		Protocol:           "icmp",
	}

	// agent is not authenticated - SendMessage will fail internally but
	// sendMeasurementToGateway only logs the error, it never panics.
	lm.sendMeasurementToGateway(measurement)
}

func TestAG1WebsLateMoniSendMeasurementToGatewayFailureCase(t *testing.T) {
	agent := AG1WebsLateMoniNewAgent("wss://gateway.example.com:443/ws")
	lm := NewLatencyMonitor(agent, time.Minute)

	measurement := &LatencyMeasurement{
		GatewayID:          lm.gatewayID,
		MeasurementSuccess: false,
		ErrorMessage:       "all TCP connection attempts failed",
	}

	lm.sendMeasurementToGateway(measurement)
}
