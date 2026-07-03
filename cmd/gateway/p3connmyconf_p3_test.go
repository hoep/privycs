package main

// Coverage tests for connect_my_configs_api.go (P3 batch).
//
// Covers the ownership-check-fails-first-DB-call branch of:
//   downloadMyWireGuardConfig
//   downloadMyOpenVPNConfig
//   downloadMyIPSecConfig
//
// All three take (ctx, w, r, db, userID, peerID) directly rather than the
// standard http.HandlerFunc shape, and all three do an ownership lookup as
// their very first DB call. With an error-only sqlmock DB that lookup
// fails, and each handler must respond 404 "Config not found" before
// touching g.agentKeyManager or any config generator (both nil on our bare
// Gateway, so a wrong branch would nil-pointer panic instead of just
// failing the assertion).

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestP3ConnMyConfDownloadMyWireGuardConfigOwnershipLookupFails(t *testing.T) {
	g := &Gateway{}
	db := newSQLMockDBManager(t).GetDB()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/my-configs/wireguard-1", nil)
	w := httptest.NewRecorder()

	g.downloadMyWireGuardConfig(context.Background(), w, req, db, "user-1", 1)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 when ownership lookup fails, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3ConnMyConfDownloadMyOpenVPNConfigOwnershipLookupFails(t *testing.T) {
	g := &Gateway{}
	db := newSQLMockDBManager(t).GetDB()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/my-configs/openvpn-1", nil)
	w := httptest.NewRecorder()

	g.downloadMyOpenVPNConfig(context.Background(), w, req, db, "user-1", 1)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 when ownership lookup fails, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3ConnMyConfDownloadMyIPSecConfigOwnershipLookupFails(t *testing.T) {
	g := &Gateway{}
	db := newSQLMockDBManager(t).GetDB()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/my-configs/ipsec-1", nil)
	w := httptest.NewRecorder()

	g.downloadMyIPSecConfig(context.Background(), w, req, db, "user-1", 1)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 when ownership lookup fails, got %d body=%s", w.Code, w.Body.String())
	}
}
