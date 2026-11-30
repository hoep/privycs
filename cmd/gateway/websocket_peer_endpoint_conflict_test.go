package main

import (
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
)

func endpointConflictMsg(data map[string]interface{}) GatewayMessage {
	return GatewayMessage{Type: "peer_endpoint_conflict", Data: data}
}

// GUARANTEE: the conflict is stored on the peer identified by agent +
// interface + key, never by the key alone.
func TestHandlePeerEndpointConflict_MarksPeerByAgentInterfaceKey(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`UPDATE wireguard_peers p SET endpoint_conflict_at = NOW\(\)`).
		WithArgs("agent-a", "wgShield1", "KEY").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}).AddRow(42, "phone"))

	g.handlePeerEndpointConflict(&AgentConnection{ID: "agent-a"}, endpointConflictMsg(map[string]interface{}{
		"interface_name":  "wgShield1",
		"peer_public_key": "KEY",
		"endpoints":       []interface{}{"198.51.100.7:1", "198.51.100.7:2"},
	}))
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: an incomplete message touches nothing.
func TestHandlePeerEndpointConflict_MissingFieldsIgnored(t *testing.T) {
	g, mock := gw2IfGateway(t)
	g.handlePeerEndpointConflict(&AgentConnection{ID: "agent-a"}, endpointConflictMsg(map[string]interface{}{
		"interface_name": "wgShield1",
	}))
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: an unknown peer is logged, not a panic, and nothing else runs.
func TestHandlePeerEndpointConflict_UnknownPeer(t *testing.T) {
	g, mock := gw2IfGateway(t)
	mock.ExpectQuery(`UPDATE wireguard_peers p SET endpoint_conflict_at`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}))
	g.handlePeerEndpointConflict(&AgentConnection{ID: "agent-a"}, endpointConflictMsg(map[string]interface{}{
		"interface_name": "wgShield1", "peer_public_key": "KEY",
	}))
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: the notification goes to the health category (on by default),
// names the peer and both endpoints, and is keyed per peer for the cooldown.
func TestCreatePeerEndpointConflictEvent(t *testing.T) {
	ev := CreatePeerEndpointConflictEvent("agent-a", "wgShield1", "phone", "KEYKEYKEYKEY", 42,
		[]string{"198.51.100.7:1", "198.51.100.7:2"})
	if ev.Category != CategoryHealthAlerts || ev.Severity != SeverityWarning {
		t.Fatalf("category/severity = %s/%s", ev.Category, ev.Severity)
	}
	if ev.SourceID != "KEYKEYKEYKEY" {
		t.Fatalf("SourceID = %q", ev.SourceID)
	}
	for _, want := range []string{"phone", "198.51.100.7:1", "198.51.100.7:2", "wgShield1"} {
		if !strings.Contains(ev.Title+ev.Message, want) {
			t.Errorf("missing %q in %q / %q", want, ev.Title, ev.Message)
		}
	}
	if label := CreatePeerEndpointConflictEvent("a", "i", "", "KEYKEYKEYKEY", 1, nil).Title; !strings.Contains(label, "KEYKEYKE") {
		t.Errorf("unnamed peer falls back to short key, got %q", label)
	}
}

// GUARANTEE: recent conflicts are read with the display window as argument.
func TestListRecentEndpointConflicts(t *testing.T) {
	g, mock := gw2IfGateway(t)
	at := time.Now()
	mock.ExpectQuery(`SELECT id, endpoint_conflict_at FROM wireguard_peers`).
		WithArgs(endpointConflictDisplayHours).
		WillReturnRows(sqlmock.NewRows([]string{"id", "endpoint_conflict_at"}).AddRow(42, at))
	got, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).ListRecentEndpointConflicts(t.Context(), endpointConflictDisplayHours)
	if err != nil || !got[42].Valid {
		t.Fatalf("got %v, %v", got, err)
	}
}
