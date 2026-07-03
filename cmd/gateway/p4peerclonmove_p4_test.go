package main

// Coverage for cmd/gateway/peer_clone_move_api.go (Phase P4 batch).
// Prefix: P4PeerClonMove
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
	"strconv"
	"strings"
	"testing"
)

func p4PeerClonMoveGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t), agents: map[string]*AgentConnection{}}
}

// ---------------------------------------------------------------------
// HandlePeerCloneMovePreview
// ---------------------------------------------------------------------

func TestP4PeerClonMovePreview_BadJSON(t *testing.T) {
	gw := p4PeerClonMoveGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString("{not-valid"))
	w := httptest.NewRecorder()

	gw.HandlePeerCloneMovePreview(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP4PeerClonMovePreview_InvalidProtocolReturns400(t *testing.T) {
	gw := p4PeerClonMoveGateway(t)
	body := `{"peer_ids":[1],"target_interface_id":1,"mode":"clone","protocol":"quic"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	gw.HandlePeerCloneMovePreview(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP4PeerClonMovePreview_TooManyPeersReturns400(t *testing.T) {
	gw := p4PeerClonMoveGateway(t)
	ids := make([]int, 0, 101)
	for i := 0; i < 101; i++ {
		ids = append(ids, i+1)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", peerCloneMoveJSONBody(ids, 1, "clone"))
	w := httptest.NewRecorder()

	gw.HandlePeerCloneMovePreview(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP4PeerClonMovePreview_TargetLoadErrorReturns404(t *testing.T) {
	gw := p4PeerClonMoveGateway(t)
	body := `{"peer_ids":[1,2],"target_interface_id":9,"mode":"clone","protocol":"wireguard"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	gw.HandlePeerCloneMovePreview(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP4PeerClonMovePreview_NonWGTargetLoadErrorReturns404(t *testing.T) {
	gw := p4PeerClonMoveGateway(t)
	body := `{"peer_ids":[1],"target_interface_id":3,"mode":"move","protocol":"openvpn"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/peers/clone-move/preview", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	gw.HandlePeerCloneMovePreview(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (%s)", w.Code, w.Body.String())
	}
}

// peerCloneMoveJSONBody is a tiny helper building a minimal valid JSON body
// for HandlePeerCloneMovePreview from a peer id slice.
func peerCloneMoveJSONBody(ids []int, targetInterfaceID int, mode string) *bytes.Buffer {
	var sb strings.Builder
	sb.WriteString(`{"peer_ids":[`)
	for i, id := range ids {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(strconv.Itoa(id))
	}
	sb.WriteString(`],"target_interface_id":`)
	sb.WriteString(strconv.Itoa(targetInterfaceID))
	sb.WriteString(`,"mode":"`)
	sb.WriteString(mode)
	sb.WriteString(`"}`)
	return bytes.NewBufferString(sb.String())
}

// ---------------------------------------------------------------------
// executePeerCloneMoveWithReassign
// ---------------------------------------------------------------------

func TestP4PeerClonMoveExecuteWithReassign_TargetLoadErrorPropagates(t *testing.T) {
	gw := p4PeerClonMoveGateway(t)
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

func TestP4PeerClonMoveExecuteWithReassign_AllowReassignTargetLoadErrorPropagates(t *testing.T) {
	gw := p4PeerClonMoveGateway(t)
	req := PeerCloneMoveAPIRequest{
		PeerIDs:           []int{7},
		TargetInterfaceID: 13,
		Mode:              "move",
		Protocol:          "wireguard",
		AllowReassign:     true,
	}

	resp, err := gw.executePeerCloneMoveWithReassign(context.Background(), req)

	if err == nil {
		t.Fatal("expected error from target-interface load against unmocked DB, got nil")
	}
	if resp != nil {
		t.Errorf("expected nil response on error, got %+v", resp)
	}
}

// ---------------------------------------------------------------------
// executePeerCloneMoveMultiProtocol
// ---------------------------------------------------------------------

func TestP4PeerClonMoveExecuteMultiProtocol_TargetLoadErrorPropagates(t *testing.T) {
	gw := p4PeerClonMoveGateway(t)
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

func TestP4PeerClonMoveExecuteMultiProtocol_OpenVPNTargetLoadErrorPropagates(t *testing.T) {
	gw := p4PeerClonMoveGateway(t)
	req := PeerCloneMoveAPIRequest{
		PeerIDs:           []int{2, 3},
		TargetInterfaceID: 21,
		Mode:              "clone",
		Protocol:          "openvpn",
	}

	resp, err := gw.executePeerCloneMoveMultiProtocol(context.Background(), req)

	if err == nil {
		t.Fatal("expected error from target-interface load against unmocked DB, got nil")
	}
	if resp != nil {
		t.Errorf("expected nil response on error, got %+v", resp)
	}
}
