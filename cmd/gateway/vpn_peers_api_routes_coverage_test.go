package main

// Coverage tests for the VPN-peers HTTP handlers in vpn_peers_api_routes.go.
//
// All handlers are driven via httptest + sqlmock; no real database, network,
// agent dispatch, or exec is touched. NetworkAccessAPIHandler only needs its
// peersRepo field (a *repository.VPNPeersRepository backed by sqlmock), so we
// build it directly rather than via the full constructor.
//
// Per handler we exercise the easy branches: 400 bad JSON / validation, 404
// not-found, 201/200 happy path, and 500 DB error.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/testutil"
)

// vpnPeerCovHandler builds a NetworkAccessAPIHandler whose peersRepo is backed
// by a mocked *sql.DB.
func vpnPeerCovHandler(t *testing.T) (*NetworkAccessAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return &NetworkAccessAPIHandler{
		peersRepo: repository.NewVPNPeersRepository(db),
	}, mock
}

// vpnPeerCovBody marshals v to a JSON request body reader.
func vpnPeerCovBody(t *testing.T, v interface{}) *bytes.Buffer {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return bytes.NewBuffer(b)
}

// vpnPeerCovCreateCols mirrors the 16-column RETURNING in CreateVPNPeer/UpdateVPNPeer.
var vpnPeerCovCreateCols = []string{
	"id", "peer_name", "user_id", "interface_id", "peer_type", "public_key",
	"preshared_key", "vpn_ip", "allowed_ips", "endpoint", "persistent_keepalive",
	"is_active", "last_handshake", "created_at", "updated_at", "created_by",
}

// vpnPeerCovListCols mirrors the 17-column SELECT joins in the List handlers
// (no created_by column).
var vpnPeerCovListCols = []string{
	"id", "peer_name", "user_id", "interface_id", "peer_type", "public_key",
	"preshared_key", "vpn_ip", "allowed_ips", "endpoint", "persistent_keepalive",
	"is_active", "last_handshake", "created_at", "updated_at",
	"user_email", "interface_name",
}

// vpnPeerCovGetCols mirrors the 18-column SELECT in GetVPNPeer (includes
// created_by between updated_at and user_email).
var vpnPeerCovGetCols = []string{
	"id", "peer_name", "user_id", "interface_id", "peer_type", "public_key",
	"preshared_key", "vpn_ip", "allowed_ips", "endpoint", "persistent_keepalive",
	"is_active", "last_handshake", "created_at", "updated_at", "created_by",
	"user_email", "interface_name",
}

// ---------------------------------------------------------------------------
// CreateVPNPeer
// ---------------------------------------------------------------------------

func TestVPNPeerCov_CreateVPNPeer_BadJSON(t *testing.T) {
	t.Parallel()
	h, _ := vpnPeerCovHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/peers", bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	h.CreateVPNPeer(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestVPNPeerCov_CreateVPNPeer_ValidationError(t *testing.T) {
	t.Parallel()
	h, _ := vpnPeerCovHandler(t)
	// Missing peer_name -> service returns *ValidationError -> 400.
	body := vpnPeerCovBody(t, VPNPeerAPIRequest{InterfaceID: 1, VPNIP: "10.0.0.2"})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/peers", body)
	w := httptest.NewRecorder()
	h.CreateVPNPeer(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["message"] != "peer_name is required" {
		t.Fatalf("want validation message, got %v", resp["message"])
	}
}

func TestVPNPeerCov_CreateVPNPeer_Created(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	now := time.Now()
	rows := sqlmock.NewRows(vpnPeerCovCreateCols).AddRow(
		"peer-1", "alice", nil, 1, "wireguard", nil, nil, "10.0.0.2",
		"{10.0.0.2/32}", nil, 25, true, nil, now, now, nil,
	)
	mock.ExpectQuery("INSERT INTO vpn_peers").WillReturnRows(rows)

	body := vpnPeerCovBody(t, VPNPeerAPIRequest{PeerName: "alice", InterfaceID: 1, VPNIP: "10.0.0.2"})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/peers", body)
	w := httptest.NewRecorder()
	h.CreateVPNPeer(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d (%s)", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestVPNPeerCov_CreateVPNPeer_DBError(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	mock.ExpectQuery("INSERT INTO vpn_peers").WillReturnError(context.DeadlineExceeded)

	body := vpnPeerCovBody(t, VPNPeerAPIRequest{PeerName: "alice", InterfaceID: 1, VPNIP: "10.0.0.2"})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/vpn/peers", body)
	w := httptest.NewRecorder()
	h.CreateVPNPeer(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// GetVPNPeer
// ---------------------------------------------------------------------------

func TestVPNPeerCov_GetVPNPeer_NotFound(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	mock.ExpectQuery("FROM vpn_peers").WillReturnError(context.DeadlineExceeded)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/peers/peer-1", nil)
	r = mux.SetURLVars(r, map[string]string{"peer_id": "peer-1"})
	w := httptest.NewRecorder()
	h.GetVPNPeer(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestVPNPeerCov_GetVPNPeer_OK(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	now := time.Now()
	rows := sqlmock.NewRows(vpnPeerCovGetCols).AddRow(
		"peer-1", "alice", nil, 1, "wireguard", nil, nil, "10.0.0.2",
		"{10.0.0.2/32}", nil, 25, true, nil, now, now, nil, "a@b.c", "wg0",
	)
	mock.ExpectQuery("FROM vpn_peers").WillReturnRows(rows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/peers/peer-1", nil)
	r = mux.SetURLVars(r, map[string]string{"peer_id": "peer-1"})
	w := httptest.NewRecorder()
	h.GetVPNPeer(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// UpdateVPNPeer
// ---------------------------------------------------------------------------

func TestVPNPeerCov_UpdateVPNPeer_BadJSON(t *testing.T) {
	t.Parallel()
	h, _ := vpnPeerCovHandler(t)
	r := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/peers/peer-1", bytes.NewBufferString("{bad"))
	r = mux.SetURLVars(r, map[string]string{"peer_id": "peer-1"})
	w := httptest.NewRecorder()
	h.UpdateVPNPeer(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestVPNPeerCov_UpdateVPNPeer_OK(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	now := time.Now()
	rows := sqlmock.NewRows(vpnPeerCovCreateCols).AddRow(
		"peer-1", "alice2", nil, 1, "wireguard", nil, nil, "10.0.0.3",
		"{10.0.0.3/32}", nil, 25, true, nil, now, now, nil,
	)
	mock.ExpectQuery("UPDATE vpn_peers").WillReturnRows(rows)

	body := vpnPeerCovBody(t, VPNPeerAPIRequest{PeerName: "alice2", InterfaceID: 1, VPNIP: "10.0.0.3"})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/peers/peer-1", body)
	r = mux.SetURLVars(r, map[string]string{"peer_id": "peer-1"})
	w := httptest.NewRecorder()
	h.UpdateVPNPeer(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestVPNPeerCov_UpdateVPNPeer_DBError(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	mock.ExpectQuery("UPDATE vpn_peers").WillReturnError(context.DeadlineExceeded)

	body := vpnPeerCovBody(t, VPNPeerAPIRequest{PeerName: "alice2", InterfaceID: 1, VPNIP: "10.0.0.3"})
	r := httptest.NewRequest(http.MethodPut, "/api/v1/vpn/peers/peer-1", body)
	r = mux.SetURLVars(r, map[string]string{"peer_id": "peer-1"})
	w := httptest.NewRecorder()
	h.UpdateVPNPeer(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// DeleteVPNPeer
// ---------------------------------------------------------------------------

func TestVPNPeerCov_DeleteVPNPeer_OK(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	mock.ExpectExec("DELETE FROM vpn_peers").WillReturnResult(sqlmock.NewResult(0, 1))

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/peers/peer-1", nil)
	r = mux.SetURLVars(r, map[string]string{"peer_id": "peer-1"})
	w := httptest.NewRecorder()
	h.DeleteVPNPeer(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestVPNPeerCov_DeleteVPNPeer_NotFound(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	// 0 rows affected -> repo returns error -> 500.
	mock.ExpectExec("DELETE FROM vpn_peers").WillReturnResult(sqlmock.NewResult(0, 0))

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/peers/peer-1", nil)
	r = mux.SetURLVars(r, map[string]string{"peer_id": "peer-1"})
	w := httptest.NewRecorder()
	h.DeleteVPNPeer(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// ListUserVPNPeers
// ---------------------------------------------------------------------------

func TestVPNPeerCov_ListUserVPNPeers_OK(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	now := time.Now()
	rows := sqlmock.NewRows(vpnPeerCovListCols).AddRow(
		"peer-1", "alice", nil, 1, "wireguard", nil, nil, "10.0.0.2",
		"{10.0.0.2/32}", nil, 25, true, nil, now, now, "a@b.c", "wg0",
	)
	mock.ExpectQuery("WHERE vp.user_id").WillReturnRows(rows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/users/u1/peers", nil)
	r = mux.SetURLVars(r, map[string]string{"user_id": "u1"})
	w := httptest.NewRecorder()
	h.ListUserVPNPeers(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestVPNPeerCov_ListUserVPNPeers_DBError(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	mock.ExpectQuery("WHERE vp.user_id").WillReturnError(context.DeadlineExceeded)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/users/u1/peers", nil)
	r = mux.SetURLVars(r, map[string]string{"user_id": "u1"})
	w := httptest.NewRecorder()
	h.ListUserVPNPeers(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// ListInterfaceVPNPeers
// ---------------------------------------------------------------------------

func TestVPNPeerCov_ListInterfaceVPNPeers_BadID(t *testing.T) {
	t.Parallel()
	h, _ := vpnPeerCovHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/abc/peers", nil)
	r = mux.SetURLVars(r, map[string]string{"interface_id": "abc"})
	w := httptest.NewRecorder()
	h.ListInterfaceVPNPeers(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestVPNPeerCov_ListInterfaceVPNPeers_OK(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	now := time.Now()
	rows := sqlmock.NewRows(vpnPeerCovListCols).AddRow(
		"peer-1", "alice", nil, 1, "wireguard", nil, nil, "10.0.0.2",
		"{10.0.0.2/32}", nil, 25, true, nil, now, now, "a@b.c", "wg0",
	)
	mock.ExpectQuery("WHERE vp.interface_id").WillReturnRows(rows)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/1/peers", nil)
	r = mux.SetURLVars(r, map[string]string{"interface_id": "1"})
	w := httptest.NewRecorder()
	h.ListInterfaceVPNPeers(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestVPNPeerCov_ListInterfaceVPNPeers_DBError(t *testing.T) {
	t.Parallel()
	h, mock := vpnPeerCovHandler(t)
	mock.ExpectQuery("WHERE vp.interface_id").WillReturnError(context.DeadlineExceeded)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/interfaces/1/peers", nil)
	r = mux.SetURLVars(r, map[string]string{"interface_id": "1"})
	w := httptest.NewRecorder()
	h.ListInterfaceVPNPeers(w, r)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}
