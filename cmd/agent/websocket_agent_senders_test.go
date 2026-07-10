package main

import "testing"

// TestSendMessage_RoutesFloodProneTypesToBulk pins the fix for the production
// "priority send channel full" incident: Suricata alerts and log batches arrive
// in bursts and must NOT share the priority channel with heartbeats/commands, or
// a burst starves critical control traffic and the agent goes stale. SendMessage
// must route suricata_alert / agent_log_batch to the bulk channel and everything
// else to the priority channel.
func TestSendMessage_RoutesFloodProneTypesToBulk(t *testing.T) {
	cases := []struct {
		msgType  string
		wantBulk bool
	}{
		{"suricata_alert", true},
		{"agent_log_batch", true},
		{"heartbeat", false},
		{"wireguard_sync", false},
		{"metrics", false},
	}

	for _, tc := range cases {
		w := &WebSocketAgent{
			authenticated:  true,
			config:         &GatewayClientConfig{AgentID: "test-agent"},
			prioritySendCh: make(chan []byte, 1),
			bulkSendCh:     make(chan []byte, 1),
		}

		if err := w.SendMessage(GatewayMessage{Type: tc.msgType}); err != nil {
			t.Fatalf("SendMessage(%s): unexpected error: %v", tc.msgType, err)
		}

		gotBulk := len(w.bulkSendCh)
		gotPriority := len(w.prioritySendCh)
		if tc.wantBulk {
			if gotBulk != 1 || gotPriority != 0 {
				t.Errorf("%s: expected exactly the bulk channel used, got priority=%d bulk=%d", tc.msgType, gotPriority, gotBulk)
			}
		} else {
			if gotPriority != 1 || gotBulk != 0 {
				t.Errorf("%s: expected exactly the priority channel used, got priority=%d bulk=%d", tc.msgType, gotPriority, gotBulk)
			}
		}
	}
}
