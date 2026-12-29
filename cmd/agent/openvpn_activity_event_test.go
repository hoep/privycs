package main

import (
	"encoding/json"
	"testing"

	"github.com/gorilla/websocket"
)

// The event goes through the queue. Written to the connection directly it could
// meet the writer loop, and the agent ended with a panic.
func TestOpenVPNActivityEventIsQueued(t *testing.T) {
	w := &WebSocketAgent{
		config:         &GatewayClientConfig{AgentID: "site"},
		conn:           &websocket.Conn{},
		prioritySendCh: make(chan []byte, 1),
	}
	w.sendOpenVPNActivityEvent("openvpn_started", "ovn1", nil)
	select {
	case data := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(data, &msg); err != nil || msg.Type != "system_activity_event" || msg.Data["target_name"] != "ovn1" {
			t.Errorf("queued %s, %v", data, err)
		}
	default:
		t.Error("nothing was queued")
	}
}
