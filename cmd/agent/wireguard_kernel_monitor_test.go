package main

import (
	"testing"
	"time"
)

func TestNewWireGuardKernelMonitor(t *testing.T) {
	wsAgent := &WebSocketAgent{}
	interval := 30 * time.Second

	monitor := NewWireGuardKernelMonitor(wsAgent, interval)

	if monitor == nil {
		t.Fatal("Expected monitor to be created")
	}

	if monitor.agent != wsAgent {
		t.Error("Expected agent to be set")
	}

	if monitor.checkInterval != interval {
		t.Errorf("Expected check interval %v, got %v", interval, monitor.checkInterval)
	}

	if monitor.isRunning {
		t.Error("Expected monitor to not be running initially")
	}
}

func TestNewWireGuardKernelMonitor_DefaultInterval(t *testing.T) {
	wsAgent := &WebSocketAgent{}

	monitor := NewWireGuardKernelMonitor(wsAgent, 0)

	expectedInterval := 30 * time.Second
	if monitor.checkInterval != expectedInterval {
		t.Errorf("Expected default interval %v, got %v", expectedInterval, monitor.checkInterval)
	}
}

func TestWireGuardKernelMonitor_GetStats(t *testing.T) {
	monitor := &WireGuardKernelMonitor{
		isRunning:          true,
		checkInterval:      30 * time.Second,
		lastDmesgTimestamp: "Wed Nov 16 12:00:00 2025",
	}

	stats := monitor.GetStats()

	if stats["running"] != true {
		t.Error("Expected running to be true")
	}

	if stats["check_interval"] != "30s" {
		t.Errorf("Expected check_interval to be '30s', got %v", stats["check_interval"])
	}

	if stats["last_check"] != "Wed Nov 16 12:00:00 2025" {
		t.Errorf("Expected last_check timestamp, got %v", stats["last_check"])
	}
}

func TestWireGuardKernelMonitor_ParseHandshakeEvents(t *testing.T) {
	monitor := &WireGuardKernelMonitor{}

	tests := []struct {
		name     string
		line     string
		expected bool
	}{
		{
			name:     "handshake received",
			line:     "wireguard: wg0: Receiving handshake initiation from peer 1 (10.0.0.2:51820)",
			expected: true,
		},
		{
			name:     "handshake sent",
			line:     "wireguard: wg0: Sending handshake response to peer 1 (10.0.0.2:51820)",
			expected: true,
		},
		{
			name:     "handshake complete",
			line:     "wireguard: wg0: Handshake for peer 1 (10.0.0.2:51820) complete",
			expected: true,
		},
		{
			name:     "handshake failed",
			line:     "wireguard: wg0: Handshake for peer 1 did not complete after 5 seconds",
			expected: true,
		},
		{
			name:     "non-handshake event",
			line:     "kernel: some other message",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.parseHandshakeEvents(tt.line)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for line: %s", tt.expected, result, tt.line)
			}
		})
	}
}

func TestWireGuardKernelMonitor_ParsePeerEvents(t *testing.T) {
	monitor := &WireGuardKernelMonitor{}

	tests := []struct {
		name     string
		line     string
		expected bool
	}{
		{
			name:     "peer connected",
			line:     "wireguard: wg0: Peer 1 (10.0.0.2:51820) connected",
			expected: true,
		},
		{
			name:     "peer disconnected",
			line:     "wireguard: wg0: Peer 1 (10.0.0.2:51820) disconnected",
			expected: true,
		},
		{
			name:     "non-peer event",
			line:     "kernel: some other message",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.parsePeerEvents(tt.line)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for line: %s", tt.expected, result, tt.line)
			}
		})
	}
}

func TestWireGuardKernelMonitor_ParseInterfaceEvents(t *testing.T) {
	monitor := &WireGuardKernelMonitor{}

	tests := []struct {
		name     string
		line     string
		expected bool
	}{
		{
			name:     "interface created",
			line:     "wireguard: wg0: Interface created",
			expected: true,
		},
		{
			name:     "interface destroyed",
			line:     "wireguard: wg0: Interface destroyed",
			expected: true,
		},
		{
			name:     "key rotation",
			line:     "wireguard: wg0: Rotating encryption keys for peer 1",
			expected: true,
		},
		{
			name:     "non-interface event",
			line:     "kernel: some other message",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.parseInterfaceEvents(tt.line)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for line: %s", tt.expected, result, tt.line)
			}
		})
	}
}

func TestWireGuardKernelMonitor_ParseSecurityEvents(t *testing.T) {
	monitor := &WireGuardKernelMonitor{}

	tests := []struct {
		name     string
		line     string
		expected bool
	}{
		{
			name:     "invalid key",
			line:     "wireguard: wg0: Invalid public key from peer",
			expected: true,
		},
		{
			name:     "cookie reply",
			line:     "wireguard: wg0: Sending cookie reply to 10.0.0.2:51820",
			expected: true,
		},
		{
			name:     "retry handshake",
			line:     "wireguard: wg0: Handshake did not complete after 5 seconds, retrying",
			expected: true,
		},
		{
			name:     "non-security event",
			line:     "kernel: some other message",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.parseSecurityEvents(tt.line)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for line: %s", tt.expected, result, tt.line)
			}
		})
	}
}

func TestWireGuardKernelMonitor_ParseModuleEvents(t *testing.T) {
	monitor := &WireGuardKernelMonitor{}

	tests := []struct {
		name     string
		line     string
		expected bool
	}{
		{
			name:     "module loaded",
			line:     "wireguard: WireGuard 1.0.0 loaded",
			expected: true,
		},
		{
			name:     "module unloaded",
			line:     "wireguard: WireGuard 1.0.0 unloaded",
			expected: true,
		},
		{
			name:     "non-module event",
			line:     "kernel: some other message",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.parseModuleEvents(tt.line)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for line: %s", tt.expected, result, tt.line)
			}
		})
	}
}

func TestWireGuardKernelMonitor_ParseAndLogEvent(t *testing.T) {
	monitor := &WireGuardKernelMonitor{}

	tests := []struct {
		name     string
		line     string
		expected bool
	}{
		{
			name:     "with timestamp",
			line:     "[Wed Nov 16 12:00:00 2025] wireguard: wg0: Interface created",
			expected: true,
		},
		{
			name:     "handshake event",
			line:     "wireguard: wg0: Handshake for peer 1 (10.0.0.2:51820) complete",
			expected: true,
		},
		{
			name:     "generic wireguard event",
			line:     "wireguard: some unrecognized event",
			expected: true,
		},
		{
			name:     "non-wireguard event",
			line:     "kernel: some other message",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.parseAndLogEvent(tt.line)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v for line: %s", tt.expected, result, tt.line)
			}
		})
	}
}

func TestWireGuardKernelMonitor_TimestampExtraction(t *testing.T) {
	monitor := &WireGuardKernelMonitor{}

	line := "[Wed Nov 16 12:00:00 2025] wireguard: wg0: Interface created"
	monitor.parseAndLogEvent(line)

	expectedTimestamp := "Wed Nov 16 12:00:00 2025"
	if monitor.lastDmesgTimestamp != expectedTimestamp {
		t.Errorf("Expected timestamp '%s', got '%s'", expectedTimestamp, monitor.lastDmesgTimestamp)
	}
}

func TestWireGuardKernelMonitor_Stop(t *testing.T) {
	monitor := &WireGuardKernelMonitor{
		isRunning: true,
		stopCh:    make(chan struct{}),
	}

	// Stop should close the channel and set isRunning to false
	go monitor.Stop()

	// Give it a moment to process
	time.Sleep(10 * time.Millisecond)

	if monitor.isRunning {
		t.Error("Expected monitor to be stopped")
	}

	// Stopping again should be safe (idempotent)
	monitor.Stop()
}
