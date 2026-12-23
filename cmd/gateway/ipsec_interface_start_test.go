package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// ipsecStartTestGateway is a gateway with a mock DB and an agent map, for the
// start-on-create tests. The payload builder's lookups hit the mock without
// expectations and fall back to defaults, which is all these tests need.
func ipsecStartTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	gw, mock := gwWithMockDB(t)
	gw.agents = map[string]*AgentConnection{}
	gw.pendingCommands = map[string]chan *GatewayMessage{}
	return gw, mock
}

// expectNoIPSecTSOverrides answers the lookup for clients with their own
// traffic selectors with "none".
func expectNoIPSecTSOverrides(mock sqlmock.Sqlmock) {
	mock.MatchExpectationsInOrder(false)
	mock.ExpectQuery(`SELECT DISTINCT c.id, c.remote_id, c.remote_cert_id`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "remote_id", "remote_cert_id"}))
}

func ipsecStartTestInterface(agentID string) *IPSecInterface {
	iface := &IPSecInterface{}
	iface.ID = 6
	iface.AgentID = agentID
	iface.InterfaceName = "ips-ui"
	iface.InterfaceType = "roadwarrior"
	iface.AuthMethod = "psk"
	return iface
}

// Without autostart a new IPsec interface is only stored, as the operator
// asked: nothing is sent to the site (there is no agent to send it to here).
func TestIPSecCreateStartWarning_NoAutostartDoesNothing(t *testing.T) {
	gw, _ := ipsecStartTestGateway(t)
	if w := gw.ipsecCreateStartWarning(context.Background(), ipsecStartTestInterface("agent-a"), false); w != "" {
		t.Fatalf("want no warning without autostart, got %q", w)
	}
}

// With autostart the interface is started on the site with the same command
// the Start button sends, and no warning is returned.
func TestIPSecCreateStartWarning_AutostartStartsOnSite(t *testing.T) {
	gw, mock := ipsecStartTestGateway(t)
	expectNoIPSecTSOverrides(mock)
	_, received := autostartCreateAgent(t, gw, "agent-a", map[string]interface{}{"success": true})

	if w := gw.ipsecCreateStartWarning(context.Background(), ipsecStartTestInterface("agent-a"), true); w != "" {
		t.Fatalf("want no warning after a successful start, got %q", w)
	}
	select {
	case msg := <-received:
		data, _ := msg["data"].(map[string]interface{})
		if msg["type"] != "ipsec_start_interface" || data["interface_name"] != "ips-ui" || data["create_config"] != true {
			t.Fatalf("site got %v, want ipsec_start_interface for ips-ui with create_config", msg)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("site received no command")
	}
}

// An offline site leaves the interface stored and says so.
func TestIPSecCreateStartWarning_SiteOfflineWarns(t *testing.T) {
	gw, _ := ipsecStartTestGateway(t)
	w := gw.ipsecCreateStartWarning(context.Background(), ipsecStartTestInterface("agent-gone"), true)
	if !strings.Contains(w, "could not be started") || !strings.Contains(w, "offline") {
		t.Fatalf("want a not-started warning naming the offline site, got %q", w)
	}
}

// A site that cannot load the connection: its reason reaches the warning.
func TestIPSecCreateStartWarning_SiteRefusalWarns(t *testing.T) {
	gw, mock := ipsecStartTestGateway(t)
	expectNoIPSecTSOverrides(mock)
	autostartCreateAgent(t, gw, "agent-b", map[string]interface{}{"success": false, "error": "charon not running"})

	w := gw.ipsecCreateStartWarning(context.Background(), ipsecStartTestInterface("agent-b"), true)
	if !strings.Contains(w, "could not be started") || !strings.Contains(w, "charon not running") {
		t.Fatalf("want a not-started warning with the site's reason, got %q", w)
	}
}

// The warning is added to the created interface's response; without one the
// body stays the interface itself.
func TestCreateResponseWithWarning(t *testing.T) {
	type iface struct {
		ID int `json:"id"`
	}
	if got := createResponseWithWarning(iface{ID: 6}, ""); got != (iface{ID: 6}) {
		t.Fatalf("without warning want the interface unchanged, got %#v", got)
	}
	got, ok := createResponseWithWarning(iface{ID: 6}, "not started").(map[string]interface{})
	if !ok || got["warning"] != "not started" || got["id"] != float64(6) {
		t.Fatalf("want the interface with a warning field, got %#v", got)
	}
}
