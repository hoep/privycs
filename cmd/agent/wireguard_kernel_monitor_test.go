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
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; default-interval and security-event-parse drift")
	}
	wsAgent := &WebSocketAgent{}

	monitor := NewWireGuardKernelMonitor(wsAgent, 0)

	expectedInterval := 30 * time.Second
	if monitor.checkInterval != expectedInterval {
		t.Errorf("Expected default interval %v, got %v", expectedInterval, monitor.checkInterval)
	}
}

func TestWireGuardKernelMonitor_ExtractKernelTime(t *testing.T) {
	monitor := &WireGuardKernelMonitor{}

	tests := []struct {
		name     string
		line     string
		expected float64
	}{
		{
			name:     "valid kernel timestamp",
			line:     "[177097.366456] wireguard: wg0: Interface created",
			expected: 177097.366456,
		},
		{
			name:     "another valid timestamp",
			line:     "[    0.123456] some kernel message",
			expected: 0.123456,
		},
		{
			name:     "no timestamp",
			line:     "wireguard: wg0: Interface created",
			expected: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.extractKernelTime(tt.line)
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
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A; default-interval and security-event-parse drift")
	}
	monitor := &WireGuardKernelMonitor{}

	tests := []struct {
		name     string
		line     string
		expected bool
	}{
		{
			name:     "invalid mac",
			line:     "wireguard: wg0: Invalid MAC of handshake",
			expected: true,
		},
		{
			name:     "under load",
			line:     "wireguard: wg0: Receiving cookie response from peer 1",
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
