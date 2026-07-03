package main

import (
	"testing"
	"time"

	"github.com/hoep/privycs/cmd/agent/infrastructure/wireguard"
)

// ---------------------------------------------------------------------------
// SendMessage -- adapts a wireguard.GatewayMessage into a main.GatewayMessage
// and forwards it via WebSocketAgent.SendMessage. On a zero-value (not
// authenticated) agent this deterministically returns an error.
// ---------------------------------------------------------------------------

func TestAG1WebsAgenAdapSendMessage(t *testing.T) {
	adapter := &WebSocketAgentAdapter{wsAgent: &WebSocketAgent{}}

	err := adapter.SendMessage(wireguard.GatewayMessage{
		Type:      "test_type",
		AgentID:   "ag1-agent",
		Timestamp: time.Now(),
		Data:      map[string]interface{}{"key": "value"},
		RequestID: "req-1",
	})
	if err == nil {
		t.Fatal("expected error from SendMessage on a not-authenticated agent, got nil")
	}
}

// SendMessage must also handle a struct (non-map) Data payload by round
// tripping it through JSON via convertToMapInterface.
func TestAG1WebsAgenAdapSendMessageStructData(t *testing.T) {
	adapter := &WebSocketAgentAdapter{wsAgent: &WebSocketAgent{}}

	type payload struct {
		Foo string `json:"foo"`
	}
	err := adapter.SendMessage(wireguard.GatewayMessage{
		Type: "test_type",
		Data: payload{Foo: "bar"},
	})
	if err == nil {
		t.Fatal("expected error from SendMessage on a not-authenticated agent, got nil")
	}
}

// ---------------------------------------------------------------------------
// GetEncryptionKey / HasEncryptionKey
// ---------------------------------------------------------------------------

func TestAG1WebsAgenAdapGetEncryptionKey(t *testing.T) {
	w := &WebSocketAgent{}
	adapter := &WebSocketAgentAdapter{wsAgent: w}

	if adapter.HasEncryptionKey() {
		t.Error("expected HasEncryptionKey to be false for a fresh agent")
	}
	if got := adapter.GetEncryptionKey(); got != "" {
		t.Errorf("expected empty encryption key, got %q", got)
	}

	w.encryptionKey = "ag1-test-key"
	if !adapter.HasEncryptionKey() {
		t.Error("expected HasEncryptionKey to be true after setting a key")
	}
	if got := adapter.GetEncryptionKey(); got != "ag1-test-key" {
		t.Errorf("GetEncryptionKey = %q, want %q", got, "ag1-test-key")
	}
}
