//go:build integration

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// Two sites may have an exit of the same name and hand out the same addresses.
// What one of them reports must not touch the other.
func TestReportsStayWithTheirSite_Integration(t *testing.T) {
	_, db := newIntegrationGateway(t)
	for _, q := range []string{
		`INSERT INTO openvpn_overlay_providers (id, agent_id, name, ca_certificate) VALUES (901,'site-a','p','ca'), (902,'site-b','p','ca')`,
		`INSERT INTO openvpn_overlay_exits (id, provider_id, exit_name, server_hostname, port, health_status) VALUES (911,901,'same','192.0.2.1',1194,'healthy'), (912,902,'same','192.0.2.1',1194,'healthy')`,
		`INSERT INTO ipsec_interfaces (id, agent_id, interface_name) VALUES (921,'site-a','ips-a'), (922,'site-b','ips-b')`,
		`INSERT INTO ipsec_connections (id, interface_id, connection_name, is_connected, virtual_ip) VALUES
		 (931,921,'new',false,NULL), (932,921,'stale',true,'10.9.0.2'), (933,922,'other site',true,'10.9.0.2')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	health := repository.NewPeerHealthSQL(db)
	if err := health.UpdateOpenVPNExitHealth(ctx, "site-a", "same", "offline"); err != nil {
		t.Fatal(err)
	}
	for site, want := range map[string]string{"site-a": "offline", "site-b": "healthy"} {
		if got, err := health.GetOpenVPNExitHealthByName(ctx, site, "same"); err != nil || got != want {
			t.Errorf("exit of %s: %q (%v), want %q", site, got, err, want)
		}
	}
	if _, err := repository.NewIPSecSQL(db).ClearStaleVIPs(ctx, "10.9.0.2", "", 931); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int]bool{932: false, 933: true} {
		var connected bool
		if err := db.QueryRow(`SELECT is_connected FROM ipsec_connections WHERE id=$1`, id).Scan(&connected); err != nil || connected != want {
			t.Errorf("connection %d: connected=%v (%v), want %v", id, connected, err, want)
		}
	}
}

// A block counts as in place only once the site was told, and is repeated on a
// new connection; so is a lift.
func TestPostureEnforcementReachesTheSite_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	for _, q := range []string{
		`INSERT INTO agent_configurations (agent_id) VALUES ('site-p') ON CONFLICT DO NOTHING`,
		`UPDATE posture_policies SET enabled = false`,
		`INSERT INTO posture_policies (id, name, action, enabled) VALUES (941,'p','block',true)`,
		`INSERT INTO posture_policy_rules (policy_id, check_type, operator, expected_value) VALUES (941,'os_name','equals','linux')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		for {
			var m GatewayMessage
			if c.ReadJSON(&m) != nil {
				return
			}
			action, _ := m.Data["action"].(string)
			mu.Lock()
			got = append(got, action)
			mu.Unlock()
		}
	}))
	defer srv.Close()
	connect := func(ok bool) *AgentConnection {
		t.Helper()
		var conn *websocket.Conn
		if ok {
			var err error
			if conn, _, err = websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = conn.Close() })
		}
		a := NewAgentConnection(conn, "192.0.2.1:1")
		a.ID, a.ConnectedAt = "site-p", time.Now().Add(-time.Hour)
		return a
	}
	g.connectionPool = g.dbManager.connectionPool
	h := NewPostureReportHandler(g)
	report := func(a *AgentConnection, os string) {
		h.HandlePostureReport(a, GatewayMessage{Data: map[string]interface{}{"os_name": os}})
	}
	expect := func(step, stored string, sent ...string) {
		t.Helper()
		var action string
		if err := db.QueryRow(`SELECT COALESCE(last_enforcement_action,'none') FROM posture_reports WHERE agent_id='site-p'`).Scan(&action); err != nil {
			t.Fatal(err)
		}
		want := strings.Join(sent, ",")
		have := ""
		for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			mu.Lock()
			have = strings.Join(got, ",")
			mu.Unlock()
			if have == want {
				break
			}
		}
		if action != stored || have != want {
			t.Errorf("%s: stored %q, want %q; sent %q, want %q", step, action, stored, have, want)
		}
	}

	lost := connect(false)
	for i := 0; i < postureFlapThreshold; i++ {
		report(lost, "windows")
	}
	expect("site not reachable", "none")
	a := connect(true)
	report(a, "windows")
	expect("next report", "block", "block")
	report(a, "windows")
	expect("no repetition on the same connection", "block", "block")
	b := connect(true)
	b.ConnectedAt = time.Now()
	report(b, "windows")
	expect("new connection", "block", "block", "block")
	report(connect(false), "linux")
	expect("lift not sent", "block", "block", "block")
	c := connect(true)
	report(c, "linux")
	expect("lift", "none", "block", "block", "none")
	report(c, "linux")
	expect("no repeated lift", "none", "block", "block", "none")
}
