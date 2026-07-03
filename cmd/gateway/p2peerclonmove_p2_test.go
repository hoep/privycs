package main

// Coverage tests for peer_clone_move_api.go.
//
// Strategy: httptest + shared no-expectations sqlmock DB manager. The
// target-interface load is the first DB touch in every one of these
// functions, so with no sqlmock expectations set it deterministically
// errors before any agent/network interaction is attempted.

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func p2peerclonmoveGateway(t *testing.T) *Gateway {
	return &Gateway{dbManager: newSQLMockDBManager(t), agents: map[string]*AgentConnection{}}
}

// ---------------------------------------------------------------------
// HandlePeerCloneMovePreview
// ---------------------------------------------------------------------

func TestP2PeerClonMovePreview_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := p2peerclonmoveGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	gw.HandlePeerCloneMovePreview(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2PeerClonMovePreview_ValidationErrorReturns400(t *testing.T) {
	t.Parallel()
	gw := p2peerclonmoveGateway(t)
	body := `{"peer_ids":[],"target_interface_id":1,"mode":"clone"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	gw.HandlePeerCloneMovePreview(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "peer_ids") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestP2PeerClonMovePreview_InvalidModeReturns400(t *testing.T) {
	t.Parallel()
	gw := p2peerclonmoveGateway(t)
	body := `{"peer_ids":[1],"target_interface_id":1,"mode":"invalid-mode"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	gw.HandlePeerCloneMovePreview(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2PeerClonMovePreview_TargetNotFoundReturns404(t *testing.T) {
	t.Parallel()
	gw := p2peerclonmoveGateway(t)
	body := `{"peer_ids":[1,2],"target_interface_id":5,"mode":"clone","protocol":"wireguard"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	gw.HandlePeerCloneMovePreview(w, req)
	// loadTargetInterface fails against the unmocked DB -> 404.
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// executePeerCloneMoveWithReassign
// ---------------------------------------------------------------------

func TestP2PeerClonMoveExecutePeerCloneMoveWithReassign_TargetLoadErrorPropagates(t *testing.T) {
	t.Parallel()
	gw := p2peerclonmoveGateway(t)
	req := PeerCloneMoveAPIRequest{
		PeerIDs:           []int{1, 2},
		TargetInterfaceID: 5,
		Mode:              "clone",
		Protocol:          "wireguard",
	}
	resp, err := gw.executePeerCloneMoveWithReassign(context.Background(), req)
	if err == nil {
		t.Fatal("expected error from target-interface load against unmocked DB, got nil")
	}
	if resp != nil {
		t.Errorf("expected nil response on error, got %+v", resp)
	}
	if !strings.Contains(err.Error(), "target interface") {
		t.Errorf("unexpected error message: %v", err)
	}
}

// ---------------------------------------------------------------------
// executePeerCloneMoveMultiProtocol
// ---------------------------------------------------------------------

func TestP2PeerClonMoveExecutePeerCloneMoveMultiProtocol_TargetLoadErrorPropagates(t *testing.T) {
	t.Parallel()
	gw := p2peerclonmoveGateway(t)
	req := PeerCloneMoveAPIRequest{
		PeerIDs:           []int{1},
		TargetInterfaceID: 9,
		Mode:              "move",
		Protocol:          "openvpn",
	}
	resp, err := gw.executePeerCloneMoveMultiProtocol(context.Background(), req)
	if err == nil {
		t.Fatal("expected error from target-interface load against unmocked DB, got nil")
	}
	if resp != nil {
		t.Errorf("expected nil response on error, got %+v", resp)
	}
	if !strings.Contains(err.Error(), "target interface") {
		t.Errorf("unexpected error message: %v", err)
	}
}
