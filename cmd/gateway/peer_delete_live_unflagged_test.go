package main

// A peer row flagged in_config_file=false can still be live on the interface:
// Connect enrollment and clone/move added peers without setting the flag. The
// delete handler used to drop such rows from the database only, so a deleted
// Connect device kept its tunnel. These tests pin that the delete now asks the
// agent whenever the row has a key, and keeps the immediate delete only when
// the agent is offline (the persisted command is retried from the DLQ).
//
// Unique prefix for helpers in this file: pdlu*.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

func pdluExpectPeerLookup(mock sqlmock.Sqlmock, publicKey string, inConfig bool) {
	// enforceNotManagedTwinClone looks the interface up first; an error there
	// is treated as "not a managed clone".
	mock.ExpectQuery(`.`).WillReturnError(sqlmock.ErrCancelled)
	mock.ExpectQuery(`FROM domain_routing_groups`).WillReturnRows(sqlmock.NewRows([]string{"group_name"}))
	mock.ExpectQuery(`FROM wireguard_peers p`).WillReturnRows(sqlmock.NewRows([]string{
		"public_key", "in_config_file", "pending_deletion", "id", "interface_name", "agent_id",
		"interface_role", "network_namespace", "peer_name",
	}).AddRow(publicKey, inConfig, false, 7, "wg0", "agent-1", "clients", nil, "connect-dev"))
	mock.ExpectQuery(`FROM openvpn_clients WHERE connect_peer_id`).WillReturnRows(sqlmock.NewRows([]string{"protocol", "id"}))
	mock.ExpectExec(`SET pending_deletion = true, in_config_file = false`).WillReturnResult(sqlmock.NewResult(0, 1))
}

func pdluDelete(t *testing.T, g *Gateway) (*httptest.ResponseRecorder, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/peers/42", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()
	g.HandleDeletePeer(w, req)
	var body map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	return w, body
}

func TestPdluUnflaggedPeerIsRemovedOnConnectedAgent(t *testing.T) {
	g, mock := ctdGateway(t)
	commandCh := make(chan GatewayMessage, 1)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1", commandChannel: commandCh}

	pdluExpectPeerLookup(mock, "PUBKEY==", false)
	mock.ExpectQuery(`obfuscation`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(false))
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))

	w, body := pdluDelete(t, g)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	select {
	case msg := <-commandCh:
		if msg.Data["command_type"] != string(CommandTypePeerRemove) {
			t.Fatalf("dispatched %v, want %s", msg.Data["command_type"], CommandTypePeerRemove)
		}
	default:
		t.Fatal("the agent was never asked to remove the peer: the device would keep its tunnel")
	}
	if body["orphaned"] != false {
		t.Fatalf("orphaned = %v, want false (removal is pending on the agent)", body["orphaned"])
	}
}

func TestPdluUnflaggedPeerOnOfflineAgentIsDeletedImmediately(t *testing.T) {
	g, mock := ctdGateway(t)

	pdluExpectPeerLookup(mock, "PUBKEY==", false)
	mock.ExpectQuery(`obfuscation`).WillReturnRows(sqlmock.NewRows([]string{"x"}).AddRow(false))
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`DELETE FROM wireguard_peers`).WillReturnResult(sqlmock.NewResult(0, 1))

	w, body := pdluDelete(t, g)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if body["orphaned"] != true {
		t.Fatalf("orphaned = %v, want true", body["orphaned"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected the removal to be persisted and the row deleted: %v", err)
	}
}

func TestPdluKeylessUnflaggedPeerSkipsTheAgent(t *testing.T) {
	g, mock := ctdGateway(t)
	commandCh := make(chan GatewayMessage, 1)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1", commandChannel: commandCh}

	pdluExpectPeerLookup(mock, "", false)
	mock.ExpectExec(`DELETE FROM wireguard_peers`).WillReturnResult(sqlmock.NewResult(0, 1))

	w, body := pdluDelete(t, g)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	select {
	case msg := <-commandCh:
		t.Fatalf("a keyless row cannot be removed from an interface, but %v was dispatched", msg.Data["command_type"])
	default:
	}
	if body["orphaned"] != true {
		t.Fatalf("orphaned = %v, want true", body["orphaned"])
	}
}
