package main

// Coverage for cmd/gateway/wireguard_integration.go PURE-ish helper
// methods: GenerateClientConfig, HandlePeerConnect, HandlePeerDisconnect.
//
// These methods are receivers on WireGuardIntegration, which wraps a
// *repository.VPNPeersRepository backed by *sql.DB. We drive them with a
// sqlmock database: with no registered expectations every query errors,
// exercising each function's first DB-error branch. GenerateClientConfig
// additionally gets a case with an explicit empty-rows expectation to
// exercise its "no VPN peer found" branch.

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// p3WireInteMockPeersRepo builds a VPNPeersRepository backed by a fresh
// sqlmock DB with no expectations registered (every query errors).
func p3WireInteMockPeersRepo(t *testing.T) *repository.VPNPeersRepository {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return repository.NewVPNPeersRepository(db)
}

// ---------------------------------------------------------------------------
// GenerateClientConfig
// ---------------------------------------------------------------------------

func TestP3WireInteGenerateClientConfig_ListPeersDBError(t *testing.T) {
	peersRepo := p3WireInteMockPeersRepo(t)
	w := NewWireGuardIntegration(peersRepo, nil, nil)

	_, err := w.GenerateClientConfig(context.Background(), "user-1", 1)
	if err == nil {
		t.Fatal("expected error when ListUserPeers query fails, got nil")
	}
	if !strings.Contains(err.Error(), "failed to get user peers") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestP3WireInteGenerateClientConfig_NoPeersFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("(?s).*").WillReturnRows(sqlmock.NewRows([]string{
		"id", "peer_name", "user_id", "interface_id", "peer_type",
		"public_key", "preshared_key", "vpn_ip", "allowed_ips",
		"endpoint", "persistent_keepalive", "is_active", "last_handshake",
		"created_at", "updated_at", "user_email", "interface_name",
	}))

	peersRepo := repository.NewVPNPeersRepository(db)
	w := NewWireGuardIntegration(peersRepo, nil, nil)

	_, err = w.GenerateClientConfig(context.Background(), "user-1", 1)
	if err == nil {
		t.Fatal("expected error when no peers found, got nil")
	}
	if !strings.Contains(err.Error(), "no VPN peer found for user") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandlePeerConnect
// ---------------------------------------------------------------------------

func TestP3WireInteHandlePeerConnect_LookupDBError(t *testing.T) {
	peersRepo := p3WireInteMockPeersRepo(t)
	w := NewWireGuardIntegration(peersRepo, nil, nil)

	err := w.HandlePeerConnect(context.Background(), 1, "some-pubkey")
	if err == nil {
		t.Fatal("expected error when GetPeerByPublicKey query fails, got nil")
	}
	if !strings.Contains(err.Error(), "failed to get peer by public key") {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandlePeerDisconnect
// ---------------------------------------------------------------------------
