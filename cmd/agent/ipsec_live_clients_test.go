package main

import (
	"encoding/json"
	"testing"
)

// The list goes out once per connection, also when nobody is connected: an
// empty list is what tells the gateway that everybody left.
func TestReportLiveClients_OncePerConnection(t *testing.T) {
	agent := &WebSocketAgent{prioritySendCh: make(chan []byte, 4)}
	m := &ipsecSAMonitor{agent: agent}
	m.reportLiveClients(map[string]*ipsecSAState{"a": {ConnectionName: "ips1", RemoteID: "phone@example.com"}})
	m.reportLiveClients(nil)
	if len(agent.prioritySendCh) != 1 {
		t.Fatalf("%d messages, want 1", len(agent.prioritySendCh))
	}
	var msg struct {
		Type string
		Data struct{ Clients []map[string]string }
	}
	if err := json.Unmarshal(<-agent.prioritySendCh, &msg); err != nil {
		t.Fatal(err)
	}
	if msg.Type != "ipsec_live_clients" || len(msg.Data.Clients) != 1 || msg.Data.Clients[0]["remote_id"] != "phone@example.com" {
		t.Fatalf("message = %+v", msg)
	}

	(&ipsecSAMonitor{agent: agent}).reportLiveClients(nil)
	var raw map[string]map[string]interface{}
	_ = json.Unmarshal(<-agent.prioritySendCh, &raw)
	if list, ok := raw["data"]["clients"].([]interface{}); !ok || len(list) != 0 {
		t.Fatalf("clients = %#v, want an empty list", raw["data"]["clients"])
	}
}
