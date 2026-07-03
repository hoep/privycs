package main

import (
	"testing"
	"time"
)

// TestP1AgenConnUpdateHeartbeat verifies UpdateHeartbeat bumps LastHeartbeat forward.
func TestP1AgenConnUpdateHeartbeat(t *testing.T) {
	a := NewAgentConnection(nil, "1.2.3.4:1234")
	old := a.GetLastHeartbeat()
	time.Sleep(2 * time.Millisecond)
	a.UpdateHeartbeat()
	if !a.GetLastHeartbeat().After(old) {
		t.Fatalf("expected LastHeartbeat to advance")
	}
}

// TestP1AgenConnAddMetricAndGetAndClear verifies buffering and clearing of metrics.
func TestP1AgenConnAddMetricAndGetAndClear(t *testing.T) {
	a := NewAgentConnection(nil, "1.2.3.4:1234")

	msg1 := GatewayMessage{Type: "metrics", AgentID: "agent-1"}
	msg2 := GatewayMessage{Type: "metrics", AgentID: "agent-2"}

	a.AddMetric(msg1)
	a.AddMetric(msg2)

	got := a.GetAndClearMetrics()
	if len(got) != 2 {
		t.Fatalf("expected 2 buffered metrics, got %d", len(got))
	}

	// Buffer should now be empty.
	got2 := a.GetAndClearMetrics()
	if len(got2) != 0 {
		t.Fatalf("expected empty buffer after clear, got %d", len(got2))
	}
}

// TestP1AgenConnSendCommandSuccess verifies SendCommand enqueues onto the channel.
func TestP1AgenConnSendCommandSuccess(t *testing.T) {
	a := NewAgentConnection(nil, "1.2.3.4:1234")
	err := a.SendCommand(GatewayMessage{Type: "command"})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

// TestP1AgenConnSendCommandNilChannel verifies SendCommand errors when channel is nil.
func TestP1AgenConnSendCommandNilChannel(t *testing.T) {
	a := &AgentConnection{}
	err := a.SendCommand(GatewayMessage{Type: "command"})
	if err != ErrCommandTimeout {
		t.Fatalf("expected ErrCommandTimeout, got %v", err)
	}
}

// TestP1AgenConnSendMessageNilConn verifies SendMessage returns ErrAgentNotFound when Conn is nil.
func TestP1AgenConnSendMessageNilConn(t *testing.T) {
	a := NewAgentConnection(nil, "1.2.3.4:1234")
	err := a.SendMessage(GatewayMessage{Type: "hello", Data: map[string]interface{}{}})
	if err != ErrAgentNotFound {
		t.Fatalf("expected ErrAgentNotFound, got %v", err)
	}
}

// TestP1AgenConnSendMessageClosed verifies SendMessage returns ErrConnectionClosed once closed flag is set.
func TestP1AgenConnSendMessageClosed(t *testing.T) {
	a := NewAgentConnection(nil, "1.2.3.4:1234")
	a.closed.Store(true)
	err := a.SendMessage(GatewayMessage{Type: "hello", Data: map[string]interface{}{}})
	if err != ErrConnectionClosed {
		t.Fatalf("expected ErrConnectionClosed, got %v", err)
	}
}

// TestP1AgenConnIsAlive verifies IsAlive timeout comparison behavior.
func TestP1AgenConnIsAlive(t *testing.T) {
	a := NewAgentConnection(nil, "1.2.3.4:1234")

	if !a.IsAlive(1 * time.Hour) {
		t.Fatalf("expected alive within a generous timeout")
	}

	a.mutex.Lock()
	a.LastHeartbeat = time.Now().Add(-1 * time.Hour)
	a.mutex.Unlock()

	if a.IsAlive(1 * time.Minute) {
		t.Fatalf("expected not alive after stale heartbeat")
	}
}

// TestP1AgenConnUpdateLatestMetricsSystem verifies system_metrics bucket routing.
func TestP1AgenConnUpdateLatestMetricsSystem(t *testing.T) {
	a := NewAgentConnection(nil, "1.2.3.4:1234")
	a.UpdateLatestMetrics(map[string]interface{}{
		"metric_category": "system_metrics",
		"cpu":             float64(42),
	})

	sys := a.GetSystemMetrics()
	if sys["cpu"] != float64(42) {
		t.Fatalf("expected cpu=42 in system metrics, got %v", sys["cpu"])
	}
}

// TestP1AgenConnUpdateLatestMetricsVPN verifies vpn_metrics bucket routing.
func TestP1AgenConnUpdateLatestMetricsVPN(t *testing.T) {
	a := NewAgentConnection(nil, "1.2.3.4:1234")
	a.UpdateLatestMetrics(map[string]interface{}{
		"metric_category": "vpn_metrics",
		"peers":           float64(3),
	})

	vpn := a.GetVPNMetrics()
	if vpn["peers"] != float64(3) {
		t.Fatalf("expected peers=3 in vpn metrics, got %v", vpn["peers"])
	}
}

// TestP1AgenConnUpdateLatestMetricsDefault verifies fallback merge into LatestMetrics.
func TestP1AgenConnUpdateLatestMetricsDefault(t *testing.T) {
	a := NewAgentConnection(nil, "1.2.3.4:1234")
	a.UpdateLatestMetrics(map[string]interface{}{
		"foo": "bar",
	})

	latest := a.GetLatestMetrics()
	if latest["foo"] != "bar" {
		t.Fatalf("expected foo=bar in latest metrics, got %v", latest["foo"])
	}
}
