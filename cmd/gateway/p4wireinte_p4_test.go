package main

import (
	"context"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// p4wireinteNewIntegration builds a WireGuardIntegration whose repositories
// point at a sqlmock database with no expectations registered, so any query
// issued against it errors out and the method under test returns its
// documented error without any real `wg` command execution or firewall call.
func p4wireinteNewIntegration(t *testing.T) *WireGuardIntegration {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	peersRepo := repository.NewVPNPeersRepository(db)
	networkAccessRepo := NewNetworkAccessRepository(db)
	return NewWireGuardIntegration(peersRepo, networkAccessRepo, nil)
}

// TestP4WireInteGenerateClientConfigListPeersError verifies GenerateClientConfig
// surfaces a wrapped error when the underlying peer lookup query fails.
func TestP4WireInteGenerateClientConfigListPeersError(t *testing.T) {
	w := p4wireinteNewIntegration(t)
	cfg, err := w.GenerateClientConfig(context.Background(), "user-1", 1)
	if err == nil {
		t.Fatalf("expected error when ListUserPeers query fails")
	}
	if cfg != "" {
		t.Errorf("expected empty config on error, got %q", cfg)
	}
	if !strings.Contains(err.Error(), "failed to get user peers") {
		t.Errorf("expected 'failed to get user peers' in error, got: %v", err)
	}
}

// TestP4WireInteHandlePeerConnectLookupError verifies HandlePeerConnect
// surfaces a wrapped error when the peer lookup query fails, without ever
// reaching the firewall service (kept nil here).
func TestP4WireInteHandlePeerConnectLookupError(t *testing.T) {
	w := p4wireinteNewIntegration(t)
	err := w.HandlePeerConnect(context.Background(), 1, "some-public-key")
	if err == nil {
		t.Fatalf("expected error when GetPeerByPublicKey query fails")
	}
	if !strings.Contains(err.Error(), "failed to get peer by public key") {
		t.Errorf("expected 'failed to get peer by public key' in error, got: %v", err)
	}
}

// TestP4WireInteHandlePeerDisconnectLookupErrorSwallowed verifies
// HandlePeerDisconnect treats a peer lookup failure as "peer already gone"
// and returns nil, without touching the (nil) firewall service.
func TestP4WireInteHandlePeerDisconnectLookupErrorSwallowed(t *testing.T) {
	w := p4wireinteNewIntegration(t)
	err := w.HandlePeerDisconnect(context.Background(), 1, "some-public-key")
	if err != nil {
		t.Errorf("expected nil error (lookup failure is swallowed), got: %v", err)
	}
}
