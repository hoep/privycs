package main

// Coverage for cmd/gateway/connect_my_configs_api.go (Phase P4 batch).
// Prefix: P4ConnMyConf
//
// Covers the ownership-check-fails-first-DB-call branch of:
//   downloadMyWireGuardConfig
//   downloadMyOpenVPNConfig
//   downloadMyIPSecConfig
//
// All three take (ctx, w, r, db, userID, peerID) directly rather than the
// standard http.HandlerFunc shape, and all three do an ownership lookup as
// their very first DB call. With an error-only sqlmock DB that lookup fails,
// and each handler must respond 404 "Config not found" before touching
// g.agentKeyManager or any config generator (both nil on our bare Gateway,
// so a wrong branch would nil-pointer panic instead of just failing the
// assertion).

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestP4ConnMyConfDownloadMyWireGuardConfig_OwnershipLookupFails_404(t *testing.T) {
	g := &Gateway{}
	db := newSQLMockDBManager(t).GetDB()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/my-configs/wireguard-7", nil)
	w := httptest.NewRecorder()

	g.downloadMyWireGuardConfig(context.Background(), w, req, db, "user-7", 7)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 when ownership lookup fails, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4ConnMyConfDownloadMyOpenVPNConfig_OwnershipLookupFails_404(t *testing.T) {
	g := &Gateway{}
	db := newSQLMockDBManager(t).GetDB()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/my-configs/openvpn-8", nil)
	w := httptest.NewRecorder()

	g.downloadMyOpenVPNConfig(context.Background(), w, req, db, "user-8", 8)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 when ownership lookup fails, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4ConnMyConfDownloadMyIPSecConfig_OwnershipLookupFails_404(t *testing.T) {
	g := &Gateway{}
	db := newSQLMockDBManager(t).GetDB()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/my-configs/ipsec-9", nil)
	w := httptest.NewRecorder()

	g.downloadMyIPSecConfig(context.Background(), w, req, db, "user-9", 9)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404 when ownership lookup fails, got %d body=%s", w.Code, w.Body.String())
	}
}
