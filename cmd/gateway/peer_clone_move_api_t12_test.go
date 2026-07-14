package main

// Coverage tests for cmd/gateway/peer_clone_move_api.go.
// Unique prefix TestT12A.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func t12ACloneGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock, *sql.DB) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}
	return g, mock, db
}

func t12ACloneReq(method, path, body string) *http.Request {
	return httptest.NewRequest(method, path, bytes.NewBufferString(body))
}

func t12AWGInterfaceRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "interface_name", "agent_id", "address", "interface_role"}).
		AddRow(5, "wg0", "agent-1", "10.8.0.1/24", "server")
}

// ---------------------------------------------------------------------------
// validateCloneMoveRequest (pure)
// ---------------------------------------------------------------------------

func TestT12AValidateCloneMoveRequest(t *testing.T) {
	tests := []struct {
		name    string
		req     PeerCloneMoveAPIRequest
		wantErr bool
	}{
		{"empty_peer_ids", PeerCloneMoveAPIRequest{TargetInterfaceID: 1, Mode: "clone"}, true},
		{"missing_target", PeerCloneMoveAPIRequest{PeerIDs: []int{1}, Mode: "clone"}, true},
		{"bad_mode", PeerCloneMoveAPIRequest{PeerIDs: []int{1}, TargetInterfaceID: 1, Mode: "delete"}, true},
		{"bad_protocol", PeerCloneMoveAPIRequest{PeerIDs: []int{1}, TargetInterfaceID: 1, Mode: "clone", Protocol: "ppp"}, true},
		{"too_many_peers", PeerCloneMoveAPIRequest{PeerIDs: make([]int, 101), TargetInterfaceID: 1, Mode: "clone"}, true},
		{"valid_default_protocol", PeerCloneMoveAPIRequest{PeerIDs: []int{1}, TargetInterfaceID: 1, Mode: "clone"}, false},
		{"valid_openvpn", PeerCloneMoveAPIRequest{PeerIDs: []int{1}, TargetInterfaceID: 1, Mode: "move", Protocol: "openvpn"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCloneMoveRequest(&tt.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateCloneMoveRequest(%+v) err=%v, wantErr=%v", tt.req, err, tt.wantErr)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// HandlePeerCloneMovePreview
// ---------------------------------------------------------------------------

func TestT12APreview_InvalidJSON_400(t *testing.T) {
	g, _, _ := t12ACloneGateway(t)
	w := httptest.NewRecorder()
	g.HandlePeerCloneMovePreview(w, t12ACloneReq(http.MethodPost, "/x", `{bad`))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestT12APreview_ValidationFailure_400(t *testing.T) {
	g, _, _ := t12ACloneGateway(t)
	w := httptest.NewRecorder()
	g.HandlePeerCloneMovePreview(w, t12ACloneReq(http.MethodPost, "/x", `{"peer_ids":[1],"target_interface_id":1,"mode":"bogus"}`))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestT12APreview_TargetNotFound_404(t *testing.T) {
	g, _, _ := t12ACloneGateway(t)
	// No expectations queued at all -> loadTargetInterface fails every
	// protocol lookup -> 404.
	w := httptest.NewRecorder()
	g.HandlePeerCloneMovePreview(w, t12ACloneReq(http.MethodPost, "/x", `{"peer_ids":[1],"target_interface_id":5,"mode":"clone"}`))
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12APreview_WireGuard_PeerNotFound_200(t *testing.T) {
	g, mock, _ := t12ACloneGateway(t)
	mock.ExpectQuery(`FROM wireguard_interfaces WHERE id`).WithArgs(5).WillReturnRows(t12AWGInterfaceRows())
	mock.ExpectQuery(`FROM wireguard_peers`).WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"allowed_ips"}))

	w := httptest.NewRecorder()
	g.HandlePeerCloneMovePreview(w, t12ACloneReq(http.MethodPost, "/x", `{"peer_ids":[99],"target_interface_id":5,"mode":"clone"}`))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "peer not found") {
		t.Fatalf("expected 'peer not found' in body, got %s", w.Body.String())
	}
}

func TestT12APreview_NonWG_OpenVPN_ClientNotFound_200(t *testing.T) {
	g, mock, _ := t12ACloneGateway(t)
	mock.ExpectQuery(`FROM wireguard_interfaces WHERE id`).WithArgs(5).WillReturnRows(t12AWGInterfaceRows())

	w := httptest.NewRecorder()
	g.HandlePeerCloneMovePreview(w, t12ACloneReq(http.MethodPost, "/x",
		`{"peer_ids":[7],"target_interface_id":5,"mode":"clone","protocol":"openvpn"}`))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "client not found") {
		t.Fatalf("expected 'client not found' in body, got %s", w.Body.String())
	}
}

func TestT12APreview_NonWG_IPSec_ConnectionNotFound_200(t *testing.T) {
	g, mock, _ := t12ACloneGateway(t)
	mock.ExpectQuery(`FROM wireguard_interfaces WHERE id`).WithArgs(5).WillReturnRows(t12AWGInterfaceRows())

	w := httptest.NewRecorder()
	g.HandlePeerCloneMovePreview(w, t12ACloneReq(http.MethodPost, "/x",
		`{"peer_ids":[7],"target_interface_id":5,"mode":"clone","protocol":"ipsec"}`))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "connection not found") {
		t.Fatalf("expected 'connection not found' in body, got %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandlePeerCloneMoveExecute
// ---------------------------------------------------------------------------

func TestT12AExecute_InvalidJSON_400(t *testing.T) {
	g, _, _ := t12ACloneGateway(t)
	w := httptest.NewRecorder()
	g.HandlePeerCloneMoveExecute(w, t12ACloneReq(http.MethodPost, "/x", `{bad`))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestT12AExecute_ValidationFailure_400(t *testing.T) {
	g, _, _ := t12ACloneGateway(t)
	w := httptest.NewRecorder()
	g.HandlePeerCloneMoveExecute(w, t12ACloneReq(http.MethodPost, "/x", `{"peer_ids":[],"target_interface_id":1,"mode":"clone"}`))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestT12AExecute_TargetNotFound_500(t *testing.T) {
	g, _, _ := t12ACloneGateway(t)
	w := httptest.NewRecorder()
	g.HandlePeerCloneMoveExecute(w, t12ACloneReq(http.MethodPost, "/x", `{"peer_ids":[1],"target_interface_id":5,"mode":"clone"}`))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestT12AExecute_AgentNotConnected_500(t *testing.T) {
	g, mock, _ := t12ACloneGateway(t)
	mock.ExpectQuery(`FROM wireguard_interfaces WHERE id`).WithArgs(5).WillReturnRows(t12AWGInterfaceRows())

	w := httptest.NewRecorder()
	g.HandlePeerCloneMoveExecute(w, t12ACloneReq(http.MethodPost, "/x", `{"peer_ids":[1],"target_interface_id":5,"mode":"clone"}`))
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "not connected") {
		t.Fatalf("expected 'not connected' in body, got %s", w.Body.String())
	}
}

func TestT12AExecute_WireGuard_PeerLoadFails_200(t *testing.T) {
	g, mock, _ := t12ACloneGateway(t)
	g.agents["a1"] = &AgentConnection{ID: "agent-1"}

	// executePeerCloneMoveMultiProtocol loads the target once, then the
	// default (wireguard) branch delegates to executePeerCloneMoveWithReassign
	// which loads it again.
	mock.ExpectQuery(`FROM wireguard_interfaces WHERE id`).WithArgs(5).WillReturnRows(t12AWGInterfaceRows())
	mock.ExpectQuery(`FROM wireguard_interfaces WHERE id`).WithArgs(5).WillReturnRows(t12AWGInterfaceRows())
	mock.ExpectQuery(`FROM wireguard_peers`).WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"allowed_ips"}))

	w := httptest.NewRecorder()
	g.HandlePeerCloneMoveExecute(w, t12ACloneReq(http.MethodPost, "/x", `{"peer_ids":[99],"target_interface_id":5,"mode":"clone"}`))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp PeerCloneMoveResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Summary.Total != 1 || resp.Summary.Failed != 1 {
		t.Fatalf("expected total=1 failed=1, got %+v", resp.Summary)
	}
}

func TestT12AExecute_OpenVPN_ClientLoadFails_200(t *testing.T) {
	g, mock, _ := t12ACloneGateway(t)
	g.agents["a1"] = &AgentConnection{ID: "agent-1"}
	mock.ExpectQuery(`FROM wireguard_interfaces WHERE id`).WithArgs(5).WillReturnRows(t12AWGInterfaceRows())

	w := httptest.NewRecorder()
	g.HandlePeerCloneMoveExecute(w, t12ACloneReq(http.MethodPost, "/x",
		`{"peer_ids":[7],"target_interface_id":5,"mode":"clone","protocol":"openvpn"}`))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp PeerCloneMoveResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Summary.Failed != 1 {
		t.Fatalf("expected failed=1, got %+v", resp.Summary)
	}
}

func TestT12AExecute_IPSec_ConnectionLoadFails_200(t *testing.T) {
	g, mock, _ := t12ACloneGateway(t)
	g.agents["a1"] = &AgentConnection{ID: "agent-1"}
	mock.ExpectQuery(`FROM wireguard_interfaces WHERE id`).WithArgs(5).WillReturnRows(t12AWGInterfaceRows())

	w := httptest.NewRecorder()
	g.HandlePeerCloneMoveExecute(w, t12ACloneReq(http.MethodPost, "/x",
		`{"peer_ids":[7],"target_interface_id":5,"mode":"clone","protocol":"ipsec"}`))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp PeerCloneMoveResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Summary.Failed != 1 {
		t.Fatalf("expected failed=1, got %+v", resp.Summary)
	}
}

// ---------------------------------------------------------------------------
// processOnePeerWithOverrideIPs (direct, deeper branch not reachable cheaply
// via the HTTP handlers above)
// ---------------------------------------------------------------------------

func t12AWGPeerSourceRows(peerID int, peerName, pubKey, agentID string) *sqlmock.Rows {
	cols := []string{
		"id", "peer_name", "public_key",
		"private_key_encrypted", "preshared_key_encrypted",
		"encryption_method", "endpoint",
		"allowed_ips", "persistent_keepalive",
		"peer_type", "user_id", "country_code",
		"wg_interface_ip", "peer_networks",
		"server_networks", "network_namespace",
		"overlay_autostart",
		"interface_id", "interface_name", "agent_id",
		"obfuscation_overrides",
		"routing_policy", "dns_only", "expires_at",
	}
	return sqlmock.NewRows(cols).AddRow(
		peerID, peerName, pubKey,
		"", "",
		"", "",
		"10.8.0.5/32", 0,
		"vpn_client", nil, "",
		"10.8.0.5", "",
		"", "",
		false,
		2, "wg0", agentID,
		nil,
		"", false, nil,
	)
}

func TestT12AProcessOnePeerWithOverrideIPs_DuplicatePublicKey(t *testing.T) {
	g, mock, db := t12ACloneGateway(t)
	target := &targetInterfaceInfo{ID: 5, InterfaceName: "wg0", AgentID: "agent-1", Address: "10.8.0.1/24"}

	mock.ExpectQuery(`FROM wireguard_peers p`).WithArgs(42).
		WillReturnRows(t12AWGPeerSourceRows(42, "peerA", "pubkey123", "agent-src"))
	mock.ExpectQuery(`FROM wireguard_peers WHERE interface_id`).WithArgs(5, "pubkey123").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	result := g.processOnePeerWithOverrideIPs(context.Background(), db, 42, target, "10.8.0.9/32", "10.8.0.9", map[string]bool{}, map[string]bool{}, "clone")

	if result.Status != "error" {
		t.Fatalf("expected error status, got %q", result.Status)
	}
	if !strings.Contains(result.Error, "already exists") {
		t.Fatalf("expected 'already exists' in error, got %q", result.Error)
	}
}

func TestT12AProcessOnePeerWithOverrideIPs_LoadFails(t *testing.T) {
	g, _, db := t12ACloneGateway(t)
	target := &targetInterfaceInfo{ID: 5, InterfaceName: "wg0", AgentID: "agent-1"}

	result := g.processOnePeerWithOverrideIPs(context.Background(), db, 42, target, "10.8.0.9/32", "10.8.0.9", map[string]bool{}, map[string]bool{}, "clone")

	if result.Status != "error" {
		t.Fatalf("expected error status, got %q", result.Status)
	}
	if !strings.Contains(result.Error, "load peer") {
		t.Fatalf("expected 'load peer' in error, got %q", result.Error)
	}
}
