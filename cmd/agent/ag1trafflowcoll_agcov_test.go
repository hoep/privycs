package main

import (
	"os/exec"
	"testing"
	"time"
)

// Tests for cmd/agent/traffic_flow_collector.go

// ---------------------------------------------------------------------------
// Stop (PURE) - idempotent guard against double-close panics
// ---------------------------------------------------------------------------

func TestAG1TrafFlowColl_Stop_Idempotent(t *testing.T) {
	t.Parallel()
	c := NewTrafficFlowCollector("agent-1", nil)
	c.Stop()
	// Calling Stop a second time must not panic (would double-close stopCh
	// without the c.stopped guard).
	c.Stop()
}

// ---------------------------------------------------------------------------
// collectAndSend (PURE) - swap execCommand so every conntrack/ss/sysctl
// invocation fails deterministically, driving the "no flows detected" early
// return without ever calling SendMessage on a nil wsAgent.
// ---------------------------------------------------------------------------

func TestAG1TrafFlowColl_collectAndSend_NoFlowsDetected(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		// #nosec G204 -- constant, forces every collector command to fail
		return exec.Command("false")
	}

	c := &TrafficFlowCollector{agentID: "agent-1"}
	c.collectAndSend()
}

// ---------------------------------------------------------------------------
// handleTrafficFlowConfig (PURE)
// ---------------------------------------------------------------------------

func TestAG1TrafFlowColl_handleTrafficFlowConfig_NilCollector(t *testing.T) {
	t.Parallel()
	w := &WebSocketAgent{}
	// trafficFlowCollector is nil -> guarded no-op, must not panic.
	w.handleTrafficFlowConfig(GatewayMessage{Data: map[string]interface{}{
		"interval_seconds": float64(45),
	}})
}

func TestAG1TrafFlowColl_handleTrafficFlowConfig_UpdatesInterval(t *testing.T) {
	t.Parallel()
	c := NewTrafficFlowCollector("agent-1", nil)
	w := &WebSocketAgent{trafficFlowCollector: c}
	w.handleTrafficFlowConfig(GatewayMessage{Data: map[string]interface{}{
		"interval_seconds": float64(45),
	}})

	c.mu.Lock()
	got := c.interval
	c.mu.Unlock()
	if got != 45*time.Second {
		t.Errorf("expected interval updated to 45s, got %v", got)
	}
}
