package main

import (
	"testing"
	"time"
)

func TestIsSiteMetrics(t *testing.T) {
	for name, tc := range map[string]struct {
		msg  GatewayMessage
		want bool
	}{
		"readings":      {GatewayMessage{Type: "metrics", Data: map[string]interface{}{"metric_type": "agent_metrics"}}, true},
		"agent health":  {GatewayMessage{Type: "metrics", Data: map[string]interface{}{"metric_type": "health_status"}}, false},
		"heartbeat":     {GatewayMessage{Type: "heartbeat"}, false},
		"log":           {GatewayMessage{Type: "log"}, false},
		"traffic stats": {GatewayMessage{Type: MessageTypePeerTraffic}, false},
	} {
		if got := isSiteMetrics(tc.msg); got != tc.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// A connected site owes metrics from its first message on, and again from the
// moment it is back after an absence.
func TestMetricsExpectedFromAConnectedSite(t *testing.T) {
	h := NewHealthMonitor(nil, NewNotificationDispatcher(nil, nil, nil, nil, nil, nil), DefaultHealthMonitorConfig())
	h.config.VPNMetricsFailureCount = 1
	h.UpdateAgentLastSeen("a1", "a1")
	h.checkVPNMetrics()
	if h.alertedMetrics["a1"] {
		t.Fatal("reported right after the first message")
	}

	long := time.Now().Add(-time.Hour)
	h.metricsLastSeen["a1"] = long
	h.UpdateAgentLastSeen("a1", "a1")
	if h.metricsLastSeen["a1"] != long {
		t.Fatal("other messages count as metrics")
	}
	h.checkVPNMetrics()
	if !h.alertedMetrics["a1"] {
		t.Fatal("a connected site without metrics was not reported")
	}

	h.alertedMetrics["a1"] = false
	h.agentLastSeen["a1"] = long
	h.UpdateAgentLastSeen("a1", "a1")
	h.checkVPNMetrics()
	if h.alertedMetrics["a1"] {
		t.Fatal("reported for the time it was offline")
	}
}
