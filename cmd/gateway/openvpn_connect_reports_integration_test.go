//go:build integration

package main

import (
	"testing"
	"time"
)

// One connect reaches the gateway up to three times: from the log line (no
// interface, no address yet), from the status file and from the management
// interface. It has to end as one session with one stored event, and the end of
// the session has to be stored too.
func TestOpenVPNConnectReports_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.openvpnMissedSyncs = map[string]int{}
	for id, name := range map[int]string{700: "ovpn-a", 701: "ovpn-b"} {
		if _, err := db.Exec(`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_type, interface_role, listen_port, server_network)
			VALUES ($1,'site-r',$2,'server','overlay_clients',$1,'10.70.0.0/24')`, id, name); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO openvpn_clients (id, interface_id, client_name, certificate_cn) VALUES
		(900,700,'laptop','laptop-cn'), (901,700,'twice','twice'), (902,701,'twice','twice'), (903,701,'laptop-cn','other-cn')`); err != nil {
		t.Fatal(err)
	}
	agent := &AgentConnection{ID: "site-r"}
	started := time.Now().Add(-time.Hour).Truncate(time.Second)
	connect := func(iface, cn, vip string, since int64) {
		g.handleOpenVPNClientConnect(agent, GatewayMessage{Data: map[string]interface{}{
			"interface_name": iface, "client_name": cn, "common_name": cn, "real_address": "198.51.100.7:1194", "virtual_address": vip, "connected_since": since}})
	}
	disconnect := func(iface, cn string) {
		g.handleOpenVPNClientDisconnect(agent, GatewayMessage{Data: map[string]interface{}{"interface_name": iface, "client_name": cn, "common_name": cn}})
	}
	state := func(id int) (connected bool, real, vip string) {
		t.Helper()
		if err := db.QueryRow(`SELECT COALESCE(is_connected,false), COALESCE(real_address,''), COALESCE(host(virtual_address),'') FROM openvpn_clients WHERE id=$1`, id).
			Scan(&connected, &real, &vip); err != nil {
			t.Fatal(err)
		}
		return
	}
	// events are stored in the background
	events := func(want string) {
		t.Helper()
		var got string
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
			if err := db.QueryRow(`SELECT COALESCE(string_agg(event_type||'@'||interface_name, ' ' ORDER BY id),'') FROM openvpn_client_events WHERE common_name='laptop-cn'`).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got == want {
				return
			}
		}
		t.Errorf("events %q, want %q", got, want)
	}

	// earlier versions stored no end of a session: the last event is an old connect
	if _, err := db.Exec(`INSERT INTO openvpn_client_events (interface_name, agent_id, common_name, event_type, created_at)
		VALUES ('ovpn-a','site-r','laptop-cn','connected', NOW()-interval '2 days')`); err != nil {
		t.Fatal(err)
	}
	connect("unknown", "laptop-cn", "", 0)
	if c, real, vip := state(900); !c || real != "198.51.100.7" || vip != "" {
		t.Errorf("after the log line: %v %q %q", c, real, vip)
	}
	if c, _, _ := state(903); c {
		t.Error("a client whose name equals the certificate name of another was marked connected")
	}
	events("connected@ovpn-a connected@ovpn-a")

	connect("ovpn-a", "laptop-cn", "10.70.0.2", started.Unix())
	connect("unknown", "laptop-cn", "", 0)
	if c, _, vip := state(900); !c || vip != "10.70.0.2" {
		t.Errorf("a late report without address dropped it: %v %q", c, vip)
	}

	disconnect("ovpn-a", "laptop-cn")
	disconnect("unknown", "laptop-cn")
	if c, real, vip := state(900); c || real != "" || vip != "" {
		t.Errorf("after the end: %v %q %q", c, real, vip)
	}
	events("connected@ovpn-a connected@ovpn-a disconnected@ovpn-a")

	connect("ovpn-a", "laptop-cn", "10.70.0.2", started.Unix())
	events("connected@ovpn-a connected@ovpn-a disconnected@ovpn-a connected@ovpn-a")
	var since time.Time
	if err := db.QueryRow(`SELECT connected_since FROM openvpn_clients WHERE id=900`).Scan(&since); err != nil || since.Unix() != started.Unix() {
		t.Errorf("session start %v (%v), want %v", since, err, started)
	}

	// The statistics notice the end first; it has to be stored then too.
	stats := func(cns ...string) {
		clients := []map[string]interface{}{}
		for _, cn := range cns {
			clients = append(clients, map[string]interface{}{"common_name": cn, "real_address": "udp4:198.51.100.7:1194", "virtual_address": "10.70.0.2", "connected_since": started.Unix()})
		}
		g.handleOpenVPNClientStats(agent, GatewayMessage{Data: map[string]interface{}{"interface_name": "ovpn-a", "clients": clients}})
	}
	stats("laptop-cn")
	if c, _, _ := state(900); !c {
		t.Error("the statistics ended a running session")
	}
	stats()
	if c, _, _ := state(900); c {
		t.Error("still connected although the server does not know the client")
	}
	events("connected@ovpn-a connected@ovpn-a disconnected@ovpn-a connected@ovpn-a disconnected@ovpn-a")

	// The same name on two interfaces: only a report that names one counts.
	connect("unknown", "twice", "", 0)
	if a, _, _ := state(901); a {
		t.Error("an ambiguous report marked a client connected")
	}
	connect("ovpn-b", "twice", "10.70.0.9", 0)
	a, _, _ := state(901)
	b, _, _ := state(902)
	if a || !b {
		t.Errorf("connected: ovpn-a %v, ovpn-b %v", a, b)
	}
}

func TestOpenVPNClientStateChanged(t *testing.T) {
	g := &Gateway{}
	for i, step := range []struct{ connected, news bool }{{true, true}, {true, false}, {false, true}, {false, false}, {true, true}} {
		if got := g.openvpnClientStateChanged(5, step.connected); got != step.news {
			t.Errorf("step %d: %v", i, got)
		}
	}
}
