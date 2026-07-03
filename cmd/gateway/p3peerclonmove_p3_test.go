package main

// Coverage for cmd/gateway/peer_clone_move_api.go.
//
// PURE: executePeerCloneMoveWithReassign, executePeerCloneMoveMultiProtocol
// HTTP: HandlePeerCloneMovePreview
//
// The target-interface load is the first DB touch in every one of these
// functions, so with a no-expectations sqlmock DB it deterministically
// errors before any agent/network interaction is attempted.

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func p3PeerClonMoveGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t), agents: map[string]*AgentConnection{}}
}

// ---------------------------------------------------------------------
// HandlePeerCloneMovePreview
// ---------------------------------------------------------------------

func TestP3PeerClonMovePreview_BadJSON(t *testing.T) {
	gw := p3PeerClonMoveGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString("{bad"))
	w := httptest.NewRecorder()

	gw.HandlePeerCloneMovePreview(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP3PeerClonMovePreview_EmptyPeerIDsReturns400(t *testing.T) {
	gw := p3PeerClonMoveGateway(t)
	body := `{"peer_ids":[],"target_interface_id":1,"mode":"clone"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	gw.HandlePeerCloneMovePreview(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP3PeerClonMovePreview_MissingTargetInterfaceIDReturns400(t *testing.T) {
	gw := p3PeerClonMoveGateway(t)
	body := `{"peer_ids":[1],"target_interface_id":0,"mode":"clone"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	gw.HandlePeerCloneMovePreview(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP3PeerClonMovePreview_BadModeReturns400(t *testing.T) {
	gw := p3PeerClonMoveGateway(t)
	body := `{"peer_ids":[1],"target_interface_id":1,"mode":"bogus"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	gw.HandlePeerCloneMovePreview(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP3PeerClonMovePreview_TargetLoadErrorReturns404(t *testing.T) {
	gw := p3PeerClonMoveGateway(t)
	body := `{"peer_ids":[1,2],"target_interface_id":7,"mode":"move","protocol":"wireguard"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	gw.HandlePeerCloneMovePreview(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// executePeerCloneMoveWithReassign
// ---------------------------------------------------------------------

func TestP3PeerClonMoveExecuteWithReassign_TargetLoadErrorPropagates(t *testing.T) {
	gw := p3PeerClonMoveGateway(t)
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

func TestP3PeerClonMoveExecuteMultiProtocol_TargetLoadErrorPropagates(t *testing.T) {
	gw := p3PeerClonMoveGateway(t)
	req := PeerCloneMoveAPIRequest{
		PeerIDs:           []int{1},
		TargetInterfaceID: 9,
		Mode:              "move",
		Protocol:          "ipsec",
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

func TestP3PeerClonMoveExecuteMultiProtocol_DefaultProtocolTargetLoadErrorPropagates(t *testing.T) {
	gw := p3PeerClonMoveGateway(t)
	req := PeerCloneMoveAPIRequest{
		PeerIDs:           []int{1, 2, 3},
		TargetInterfaceID: 11,
		Mode:              "clone",
		Protocol:          "wireguard",
	}

	resp, err := gw.executePeerCloneMoveMultiProtocol(context.Background(), req)

	if err == nil {
		t.Fatal("expected error from target-interface load against unmocked DB, got nil")
	}
	if resp != nil {
		t.Errorf("expected nil response on error, got %+v", resp)
	}
}
