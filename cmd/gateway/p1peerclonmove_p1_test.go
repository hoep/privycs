package main

// Coverage tests for peer_clone_move_api.go (Phase P1 batch).
//
// Covered:
//   PURE:  validateCloneMoveRequest
//   PURE-ish (Gateway methods, no HTTP): executePeerCloneMoveWithReassign,
//          executePeerCloneMoveMultiProtocol -- both load the target
//          interface first via g.loadTargetInterface, which fails fast
//          against the shared unconfigured sqlmock DB.
//   HTTP:  HandlePeerCloneMovePreview, handleNonWGPreview

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// --- PURE: validateCloneMoveRequest ---

func TestP1PeerClonMove_ValidateCloneMoveRequest_EmptyPeerIDs(t *testing.T) {
	req := &PeerCloneMoveAPIRequest{Mode: "clone", TargetInterfaceID: 1}
	if err := validateCloneMoveRequest(req); err == nil {
		t.Fatalf("expected error for empty peer_ids")
	}
}

func TestP1PeerClonMove_ValidateCloneMoveRequest_MissingTargetInterface(t *testing.T) {
	req := &PeerCloneMoveAPIRequest{Mode: "clone", PeerIDs: []int{1}}
	if err := validateCloneMoveRequest(req); err == nil {
		t.Fatalf("expected error for missing target_interface_id")
	}
}

func TestP1PeerClonMove_ValidateCloneMoveRequest_InvalidMode(t *testing.T) {
	req := &PeerCloneMoveAPIRequest{Mode: "delete", PeerIDs: []int{1}, TargetInterfaceID: 2}
	if err := validateCloneMoveRequest(req); err == nil {
		t.Fatalf("expected error for invalid mode")
	}
}

func TestP1PeerClonMove_ValidateCloneMoveRequest_DefaultsProtocol(t *testing.T) {
	req := &PeerCloneMoveAPIRequest{Mode: "clone", PeerIDs: []int{1}, TargetInterfaceID: 2}
	if err := validateCloneMoveRequest(req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Protocol != "wireguard" {
		t.Errorf("expected protocol to default to wireguard, got %q", req.Protocol)
	}
}

func TestP1PeerClonMove_ValidateCloneMoveRequest_InvalidProtocol(t *testing.T) {
	req := &PeerCloneMoveAPIRequest{Mode: "clone", PeerIDs: []int{1}, TargetInterfaceID: 2, Protocol: "sstp"}
	if err := validateCloneMoveRequest(req); err == nil {
		t.Fatalf("expected error for invalid protocol")
	}
}

func TestP1PeerClonMove_ValidateCloneMoveRequest_TooManyPeers(t *testing.T) {
	ids := make([]int, 101)
	for i := range ids {
		ids[i] = i + 1
	}
	req := &PeerCloneMoveAPIRequest{Mode: "clone", PeerIDs: ids, TargetInterfaceID: 2}
	if err := validateCloneMoveRequest(req); err == nil {
		t.Fatalf("expected error for >100 peers")
	}
}

func TestP1PeerClonMove_ValidateCloneMoveRequest_Valid(t *testing.T) {
	req := &PeerCloneMoveAPIRequest{Mode: "move", PeerIDs: []int{1, 2}, TargetInterfaceID: 3, Protocol: "openvpn"}
	if err := validateCloneMoveRequest(req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// --- Gateway methods (DB-error branch via unconfigured sqlmock) ---

func TestP1PeerClonMove_ExecutePeerCloneMoveWithReassign_TargetNotFound(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := PeerCloneMoveAPIRequest{Mode: "clone", PeerIDs: []int{1}, TargetInterfaceID: 999, Protocol: "wireguard"}
	if _, err := g.executePeerCloneMoveWithReassign(context.Background(), req); err == nil {
		t.Fatalf("expected error when target interface cannot be loaded")
	}
}

func TestP1PeerClonMove_ExecutePeerCloneMoveMultiProtocol_TargetNotFound(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := PeerCloneMoveAPIRequest{Mode: "clone", PeerIDs: []int{1}, TargetInterfaceID: 999, Protocol: "openvpn"}
	if _, err := g.executePeerCloneMoveMultiProtocol(context.Background(), req); err == nil {
		t.Fatalf("expected error when target interface cannot be loaded")
	}
}

// --- HTTP: HandlePeerCloneMovePreview ---

func TestP1PeerClonMove_HandlePeerCloneMovePreview_BadJSON(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandlePeerCloneMovePreview(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1PeerClonMove_HandlePeerCloneMovePreview_ValidationError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"mode":"clone"}`))
	w := httptest.NewRecorder()
	g.HandlePeerCloneMovePreview(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1PeerClonMove_HandlePeerCloneMovePreview_TargetNotFound(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	body := `{"mode":"clone","peer_ids":[1],"target_interface_id":999,"protocol":"wireguard"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandlePeerCloneMovePreview(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// --- HTTP-style: handleNonWGPreview (called directly with a hand-built target) ---

func TestP1PeerClonMove_HandleNonWGPreview_OpenVPN_ClientNotFound(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	g := &Gateway{}
	target := &targetInterfaceInfo{ID: 1, InterfaceName: "ovpn-server0", AgentID: "agent-1"}
	req := PeerCloneMoveAPIRequest{Mode: "clone", Protocol: "openvpn", PeerIDs: []int{42}}
	w := httptest.NewRecorder()

	g.handleNonWGPreview(context.Background(), w, db, req, target)

	if w.Code != 0 && w.Code != http.StatusOK {
		t.Errorf("want default/200 status, got %d", w.Code)
	}
	if w.Body.Len() == 0 {
		t.Errorf("expected a JSON body to be written")
	}
}

func TestP1PeerClonMove_HandleNonWGPreview_IPSec_ConnectionNotFound(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	g := &Gateway{}
	target := &targetInterfaceInfo{ID: 2, InterfaceName: "ipsec-server0", AgentID: "agent-2"}
	req := PeerCloneMoveAPIRequest{Mode: "move", Protocol: "ipsec", PeerIDs: []int{7}}
	w := httptest.NewRecorder()

	g.handleNonWGPreview(context.Background(), w, db, req, target)

	if w.Body.Len() == 0 {
		t.Errorf("expected a JSON body to be written")
	}
}
