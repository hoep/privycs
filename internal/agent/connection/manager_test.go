package connection

import (
	"crypto/tls"
	"testing"
	"time"
)

func TestNewManager(t *testing.T) {
	url := "wss://localhost/ws"
	tlsConfig := &tls.Config{}

	manager := NewManager(url, tlsConfig)
	if manager == nil {
		t.Fatal("NewManager returned nil")
	}

	if manager.url != url {
		t.Errorf("Expected URL %s, got %s", url, manager.url)
	}

	if manager.tlsConfig != tlsConfig {
		t.Error("TLS config not set correctly")
	}
}

func TestManagerConfiguration(t *testing.T) {
	manager := NewManager("wss://localhost", nil)

	// Test SetReconnectDelay
	delay := 10 * time.Second
	manager.SetReconnectDelay(delay)
	if manager.reconnectDelay != delay {
		t.Errorf("Expected reconnect delay %v, got %v", delay, manager.reconnectDelay)
	}

	// Test SetHeartbeatInterval
	interval := 60 * time.Second
	manager.SetHeartbeatInterval(interval)
	if manager.heartbeatInterval != interval {
		t.Errorf("Expected heartbeat interval %v, got %v", interval, manager.heartbeatInterval)
	}

	// Test SetMaxRetries
	maxRetries := 10
	manager.SetMaxRetries(maxRetries)
	if manager.maxRetries != maxRetries {
		t.Errorf("Expected max retries %d, got %d", maxRetries, manager.maxRetries)
	}
}

func TestManagerInitialState(t *testing.T) {
	manager := NewManager("wss://localhost", nil)

	if manager.IsConnected() {
		t.Error("Expected manager to not be connected initially")
	}

	if manager.GetReceiveChannel() == nil {
		t.Error("Expected receive channel to be initialized")
	}
}
