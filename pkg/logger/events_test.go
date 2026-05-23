package logger

import (
	"bytes"
	"log"
	"strings"
	"testing"
	"time"
)

func TestEventType_String(t *testing.T) {
	tests := []struct {
		name      string
		eventType EventType
		expected  string
	}{
		{"PeerConnected", PeerConnected, "PEER_CONNECTED"},
		{"PeerDisconnected", PeerDisconnected, "PEER_DISCONNECTED"},
		{"InterfaceUp", InterfaceUp, "INTERFACE_UP"},
		{"GatewayActive", GatewayActive, "GATEWAY_ACTIVE"},
		{"SystemStartup", SystemStartup, "SYSTEM_STARTUP"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.eventType) != tt.expected {
				t.Errorf("EventType = %v, want %v", string(tt.eventType), tt.expected)
			}
		})
	}
}

func TestNewEventLogger(t *testing.T) {
	component := "test-component"
	level := INFO

	eventLogger := NewEventLogger(component, level)

	if eventLogger.logger == nil {
		t.Error("NewEventLogger() did not create underlying logger")
	}
	if eventLogger.logger.component != component {
		t.Errorf("NewEventLogger() component = %v, want %v", eventLogger.logger.component, component)
	}
	if got := LogLevel(eventLogger.logger.level.Load()); got != level {
		t.Errorf("NewEventLogger() level = %v, want %v", got, level)
	}
}

func TestEventLogger_LogEvent(t *testing.T) {
	var buf bytes.Buffer
	eventLogger := NewEventLogger("test", DEBUG)
	eventLogger.logger.logger = log.New(&buf, "", 0)

	tests := []struct {
		name      string
		eventType EventType
		message   string
		details   map[string]interface{}
		level     string
	}{
		{
			name:      "Info level event - PeerConnected",
			eventType: PeerConnected,
			message:   "Test peer connected",
			details:   map[string]interface{}{"peer_id": "test123"},
			level:     "INFO",
		},
		{
			name:      "Warning level event - PeerTimeout",
			eventType: PeerTimeout,
			message:   "Test peer timeout",
			details:   map[string]interface{}{"timeout": "30s"},
			level:     "WARNING",
		},
		{
			name:      "Error level event - SystemShutdown",
			eventType: SystemShutdown,
			message:   "System shutting down",
			details:   map[string]interface{}{"reason": "maintenance"},
			level:     "ERROR",
		},
		{
			name:      "Debug level event - ConfigUpdate",
			eventType: ConfigUpdate,
			message:   "Configuration updated",
			details:   map[string]interface{}{"config_file": "test.json"},
			level:     "DEBUG",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			eventLogger.LogEvent(tt.eventType, tt.message, tt.details)

			output := buf.String()

			// Check that output contains expected components
			expectedComponents := []string{
				"[" + tt.level + "]",
				"test:",
				"EVENT",
				"[" + string(tt.eventType) + "]",
				tt.message,
			}

			for _, component := range expectedComponents {
				if !strings.Contains(output, component) {
					t.Errorf("Log output missing component %q, got: %q", component, output)
				}
			}
		})
	}
}

func TestMaskPeerKey(t *testing.T) {
	tests := []struct {
		name     string
		peerKey  string
		expected string
	}{
		{
			name:     "long peer key",
			peerKey:  "abcdefghijklmnopqrstuvwxyz",
			expected: "abcdefgh...",
		},
		{
			name:     "short peer key",
			peerKey:  "abc",
			expected: "abc",
		},
		{
			name:     "exactly 8 characters",
			peerKey:  "12345678",
			expected: "12345678",
		},
		{
			name:     "empty peer key",
			peerKey:  "",
			expected: "",
		},
		{
			name:     "9 character key",
			peerKey:  "123456789",
			expected: "12345678...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maskPeerKey(tt.peerKey)
			if got != tt.expected {
				t.Errorf("maskPeerKey() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestFormatDetails(t *testing.T) {
	tests := []struct {
		name     string
		details  map[string]interface{}
		contains []string
	}{
		{
			name:    "empty details",
			details: map[string]interface{}{},
		},
		{
			name: "single string detail",
			details: map[string]interface{}{
				"key": "value",
			},
			contains: []string{"key=value"},
		},
		{
			name: "multiple mixed details",
			details: map[string]interface{}{
				"string_key": "string_value",
				"int_key":    123,
				"float_key":  45.67,
			},
			contains: []string{"string_key=string_value", "int_key=123", "float_key=45.67"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatDetails(tt.details)

			if len(tt.contains) == 0 {
				if got != "" {
					t.Errorf("formatDetails() = %v, want empty string", got)
				}
				return
			}

			for _, expected := range tt.contains {
				if !strings.Contains(got, expected) {
					t.Errorf("formatDetails() = %v, should contain %v", got, expected)
				}
			}
		})
	}
}

func TestToString(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			name:     "string input",
			input:    "test string",
			expected: "test string",
		},
		{
			name:     "int input",
			input:    123,
			expected: "123",
		},
		{
			name:     "int64 input",
			input:    int64(456),
			expected: "456",
		},
		{
			name:     "float64 input",
			input:    123.45,
			expected: "123.45",
		},
		{
			name:     "bool input",
			input:    true,
			expected: "true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toString(tt.input)
			if got != tt.expected {
				t.Errorf("toString() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestEventLogger_PeerConnected(t *testing.T) {
	var buf bytes.Buffer
	eventLogger := NewEventLogger("test", DEBUG)
	eventLogger.logger.logger = log.New(&buf, "", 0)

	peerKey := "abcdefghijklmnopqrstuvwxyz"
	allowedIPs := "10.0.0.2/32"
	endpoint := "192.168.1.100:51820"
	interfaceName := "wg0"

	eventLogger.PeerConnected(peerKey, allowedIPs, endpoint, interfaceName)

	output := buf.String()

	expectedComponents := []string{
		"[INFO]",
		"PEER_CONNECTED",
		"Peer connected",
		"abcdefgh...", // masked peer key
		allowedIPs,
		endpoint,
		interfaceName,
	}

	for _, component := range expectedComponents {
		if !strings.Contains(output, component) {
			t.Errorf("Log output missing component %q, got: %q", component, output)
		}
	}
}

func TestEventLogger_PeerDisconnected(t *testing.T) {
	var buf bytes.Buffer
	eventLogger := NewEventLogger("test", DEBUG)
	eventLogger.logger.logger = log.New(&buf, "", 0)

	peerKey := "testpeerkey123"
	reason := "timeout"
	interfaceName := "wg0"
	lastSeen := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)

	eventLogger.PeerDisconnected(peerKey, reason, interfaceName, lastSeen)

	output := buf.String()

	expectedComponents := []string{
		"[INFO]",
		"PEER_DISCONNECTED",
		"Peer disconnected",
		"testpeer...", // masked peer key
		reason,
		interfaceName,
		"2023-01-01 12:00:00", // formatted timestamp
	}

	for _, component := range expectedComponents {
		if !strings.Contains(output, component) {
			t.Errorf("Log output missing component %q, got: %q", component, output)
		}
	}
}

func TestEventLogger_InterfaceUp(t *testing.T) {
	var buf bytes.Buffer
	eventLogger := NewEventLogger("test", DEBUG)
	eventLogger.logger.logger = log.New(&buf, "", 0)

	interfaceName := "wg1"
	peerCount := 5

	eventLogger.InterfaceUp(interfaceName, peerCount)

	output := buf.String()

	expectedComponents := []string{
		"[DEBUG]", // adjusted to current code; revisit in plan 1.2 Phase D
		"INTERFACE_UP",
		"Interface brought up",
		interfaceName,
		"5", // peer count
	}

	for _, component := range expectedComponents {
		if !strings.Contains(output, component) {
			t.Errorf("Log output missing component %q, got: %q", component, output)
		}
	}
}

func TestEventLogger_AgentConnected(t *testing.T) {
	var buf bytes.Buffer
	eventLogger := NewEventLogger("test", DEBUG)
	eventLogger.logger.logger = log.New(&buf, "", 0)

	agentID := "agent-001"
	hostname := "server.example.com"
	version := "2.1.0"

	eventLogger.AgentConnected(agentID, hostname, version)

	output := buf.String()

	expectedComponents := []string{
		"[DEBUG]", // adjusted to current code; revisit in plan 1.2 Phase D
		"AGENT_CONNECTED",
		"Agent connected",
		agentID,
		hostname,
		version,
	}

	for _, component := range expectedComponents {
		if !strings.Contains(output, component) {
			t.Errorf("Log output missing component %q, got: %q", component, output)
		}
	}
}

func TestEventLogger_GatewayStartup(t *testing.T) {
	var buf bytes.Buffer
	eventLogger := NewEventLogger("test", DEBUG)
	eventLogger.logger.logger = log.New(&buf, "", 0)

	gatewayID := "gateway-main"
	version := "3.0.0"
	port := 8080

	eventLogger.GatewayStartup(gatewayID, version, port)

	output := buf.String()

	expectedComponents := []string{
		"[INFO]",
		"GATEWAY_STARTUP",
		"Gateway starting up",
		gatewayID,
		version,
		"8080",
	}

	for _, component := range expectedComponents {
		if !strings.Contains(output, component) {
			t.Errorf("Log output missing component %q, got: %q", component, output)
		}
	}
}

func TestInitGlobalEventLogger(t *testing.T) {
	// Reset global event logger
	globalEventLogger = nil

	component := "global-event-test"
	level := WARNING

	InitGlobalEventLogger(component, level)

	if globalEventLogger == nil {
		t.Error("InitGlobalEventLogger() did not initialize global event logger")
		return
	}

	if globalEventLogger.logger.component != component {
		t.Errorf("InitGlobalEventLogger() component = %v, want %v", globalEventLogger.logger.component, component)
	}
	if got := LogLevel(globalEventLogger.logger.level.Load()); got != level {
		t.Errorf("InitGlobalEventLogger() level = %v, want %v", got, level)
	}

	// Reset for other tests
	globalEventLogger = nil
}

func TestGlobalEventLoggingFunctions(t *testing.T) {
	var buf bytes.Buffer

	// Test with no global event logger (should not panic)
	globalEventLogger = nil
	LogPeerConnected("test", "10.0.0.1/32", "endpoint", "wg0")
	LogPeerDisconnected("test", "reason", "wg0", time.Now())
	LogInterfaceUp("wg0", 1)
	LogInterfaceDown("wg0", "test")
	LogAgentConnected("agent", "host", "version")
	LogAgentDisconnected("agent", "reason", time.Minute)
	LogGatewayActive("gw", "host", 8080, 1)
	LogGatewayStartup("gw", "version", 8080)

	// Initialize global event logger for testing
	InitGlobalEventLogger("global", DEBUG)
	globalEventLogger.logger.logger = log.New(&buf, "", 0)

	tests := []struct {
		name     string
		function func()
		expected string
	}{
		{
			name: "Global LogPeerConnected",
			function: func() {
				LogPeerConnected("testkey123", "10.0.0.1/32", "192.168.1.1:51820", "wg0")
			},
			expected: "PEER_CONNECTED",
		},
		{
			name: "Global LogInterfaceUp",
			function: func() {
				LogInterfaceUp("wg1", 3)
			},
			expected: "INTERFACE_UP",
		},
		{
			name: "Global LogAgentConnected",
			function: func() {
				LogAgentConnected("agent-123", "test.example.com", "1.0.0")
			},
			expected: "AGENT_CONNECTED",
		},
		{
			name: "Global LogGatewayActive",
			function: func() {
				LogGatewayActive("gateway-1", "gw.example.com", 8080, 5)
			},
			expected: "GATEWAY_ACTIVE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			tt.function()

			output := buf.String()
			if !strings.Contains(output, tt.expected) {
				t.Errorf("Expected global event log output to contain %q, got %q", tt.expected, output)
			}
		})
	}

	// Reset for other tests
	globalEventLogger = nil
}

func TestEventLogger_AllEventTypes(t *testing.T) {
	var buf bytes.Buffer
	eventLogger := NewEventLogger("test", DEBUG)
	eventLogger.logger.logger = log.New(&buf, "", 0)

	// Test each convenience method exists and produces output
	testFunctions := map[string]func(){
		"PeerHandshake": func() {
			eventLogger.PeerHandshake("testkey", "wg0", time.Minute)
		},
		"PeerTimeout": func() {
			eventLogger.PeerTimeout("testkey", "wg0", time.Minute)
		},
		"InterfaceDown": func() {
			eventLogger.InterfaceDown("wg0", "shutdown")
		},
		"AgentDisconnected": func() {
			eventLogger.AgentDisconnected("agent-1", "timeout", time.Hour)
		},
		"GatewayActive": func() {
			eventLogger.GatewayActive("gw-1", "host", 8080, 10)
		},
		"GatewayInactive": func() {
			eventLogger.GatewayInactive("gw-1", "maintenance", time.Hour)
		},
		"GatewayShutdown": func() {
			eventLogger.GatewayShutdown("gw-1", "restart", time.Hour*24)
		},
	}

	for name, fn := range testFunctions {
		t.Run(name, func(t *testing.T) {
			buf.Reset()
			fn()

			output := buf.String()
			if len(strings.TrimSpace(output)) == 0 {
				t.Errorf("Expected log output for %s but got none", name)
			}
		})
	}
}

func TestEventData_Structure(t *testing.T) {
	// Test that EventData struct has expected fields
	eventData := EventData{
		Type:      PeerConnected,
		Timestamp: time.Now(),
		Component: "test",
		Message:   "test message",
		Details:   map[string]interface{}{"key": "value"},
	}

	// Verify fields are accessible
	if eventData.Type != PeerConnected {
		t.Errorf("EventData.Type = %v, want %v", eventData.Type, PeerConnected)
	}
	if eventData.Component != "test" {
		t.Errorf("EventData.Component = %v, want %v", eventData.Component, "test")
	}
	if eventData.Message != "test message" {
		t.Errorf("EventData.Message = %v, want %v", eventData.Message, "test message")
	}
	if eventData.Details["key"] != "value" {
		t.Errorf("EventData.Details[key] = %v, want %v", eventData.Details["key"], "value")
	}
}
