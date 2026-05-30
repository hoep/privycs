package main

// Coverage tests for trivial Agent-related constructors (Phase F-168).
//
// Bundle:
//   NewAgentBackupHandler        -- agent_backup_api.go
//   NewAgentConnection           -- agent_connection.go (initializes
//                                   command + message channels with
//                                   specific buffer sizes)
//   NewAgentMetricsAPIHandler    -- agent_metrics_api.go

import (
	"testing"
)

// ============================================================================
// NewAgentBackupHandler
// ============================================================================

func TestNewAgentBackupHandler_WiresGateway(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	h := NewAgentBackupHandler(g)
	if h == nil {
		t.Fatal("handler must not be nil")
	}
	if h.gateway != g {
		t.Error("gateway dependency lost")
	}
}

// ============================================================================
// NewAgentConnection
// ============================================================================

// CONTRACT PIN: commandChannel must be buffered at 100 and messageQueue
// at 10000. The comment in the source notes both buffer sizes were
// increased for high-load scenarios; shrinking either would cause
// agent-message drops or back-pressure during peer flood events.
func TestNewAgentConnection_BufferSizes(t *testing.T) {
	t.Parallel()
	c := NewAgentConnection(nil, "10.0.0.1:12345")
	if c == nil {
		t.Fatal("connection must not be nil")
	}
	if cap(c.commandChannel) != 100 {
		t.Errorf("commandChannel buffer: got %d want 100", cap(c.commandChannel))
	}
	if cap(c.messageQueue) != 10000 {
		t.Errorf("messageQueue buffer: got %d want 10000", cap(c.messageQueue))
	}
}

// CONTRACT PIN: RemoteAddr is stored verbatim. Some auth/audit paths
// log this; truncation would break IP-based forensics.
func TestNewAgentConnection_StoresRemoteAddr(t *testing.T) {
	t.Parallel()
	c := NewAgentConnection(nil, "203.0.113.42:51820")
	if c.RemoteAddr != "203.0.113.42:51820" {
		t.Errorf("RemoteAddr: got %q want 203.0.113.42:51820", c.RemoteAddr)
	}
}

func TestNewAgentConnection_InitializesAllMaps(t *testing.T) {
	t.Parallel()
	c := NewAgentConnection(nil, "x")
	if c.LatestMetrics == nil {
		t.Error("LatestMetrics map not initialised")
	}
	if c.SystemMetrics == nil {
		t.Error("SystemMetrics map not initialised")
	}
	if c.VPNMetrics == nil {
		t.Error("VPNMetrics map not initialised")
	}
	if c.MetricsBuffer == nil {
		t.Error("MetricsBuffer slice not initialised")
	}
	if c.ConnectedAt.IsZero() {
		t.Error("ConnectedAt must be set to now")
	}
	if c.LastHeartbeat.IsZero() {
		t.Error("LastHeartbeat must be set to now")
	}
}

// ============================================================================
// NewAgentMetricsAPIHandler
// ============================================================================

func TestNewAgentMetricsAPIHandler_WiresGateway(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	h := NewAgentMetricsAPIHandler(g)
	if h == nil {
		t.Fatal("handler must not be nil")
	}
	if h.gateway != g {
		t.Error("gateway dependency lost")
	}
}
