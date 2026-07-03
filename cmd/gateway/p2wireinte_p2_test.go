package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// p2WireInteNewIntegration builds a WireGuardIntegration backed by a sqlmock
// *sql.DB with no expectations registered, so any repository query fails and
// exercises the error-return branches of the functions under test.
func p2WireInteNewIntegration(t *testing.T) *WireGuardIntegration {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	peersRepo := repository.NewVPNPeersRepository(db)
	networkAccessRepo := NewNetworkAccessRepository(db)
	firewallService := NewFirewallService(db, nil, nil)

	return &WireGuardIntegration{
		peersRepo:         peersRepo,
		networkAccessRepo: networkAccessRepo,
		firewallService:   firewallService,
	}
}

func TestP2WireInteGenerateClientConfigDBError(t *testing.T) {
	w := p2WireInteNewIntegration(t)
	_, err := w.GenerateClientConfig(context.Background(), "user-123", 1)
	if err == nil {
		t.Fatal("expected error when peers repo query fails")
	}
}

func TestP2WireInteSyncAllPeersDBError(t *testing.T) {
	w := p2WireInteNewIntegration(t)
	err := w.SyncAllPeers(context.Background(), 5)
	if err == nil {
		t.Fatal("expected error when ListInterfacePeers query fails")
	}
}

func TestP2WireInteSyncDatabasePeersToInterfaceEmpty(t *testing.T) {
	w := p2WireInteNewIntegration(t)
	// Empty peer list: nothing to sync, must not panic.
	w.syncDatabasePeersToInterface(context.Background(), "wg0", []repository.VPNPeer{})
}

func TestP2WireInteSyncDatabasePeersToInterfaceNilPublicKey(t *testing.T) {
	w := p2WireInteNewIntegration(t)
	peers := []repository.VPNPeer{
		{ID: "p1", VPNIP: "10.8.0.2", PublicKey: nil},
	}
	// Peer with nil PublicKey should be skipped without attempting exec.
	w.syncDatabasePeersToInterface(context.Background(), "wg0", peers)
}

func TestP2WireInteSyncDatabasePeersToInterfaceWithKey(t *testing.T) {
	w := p2WireInteNewIntegration(t)
	pk := "abcpublickey"
	peers := []repository.VPNPeer{
		{ID: "p1", VPNIP: "10.8.0.2", PublicKey: &pk, AllowedIPs: nil},
	}
	// Underlying exec of "wg" will fail in the test sandbox; the function only
	// logs the failure and must not panic or return an error.
	w.syncDatabasePeersToInterface(context.Background(), "wg0", peers)
}

func TestP2WireInteRemoveOrphanedPeersNoOrphans(t *testing.T) {
	w := p2WireInteNewIntegration(t)
	pk := "keepme"
	peers := []repository.VPNPeer{
		{ID: "p1", VPNIP: "10.8.0.2", PublicKey: &pk},
	}
	current := map[string]bool{"keepme": true}
	w.removeOrphanedPeers(context.Background(), "wg0", peers, current)
}

func TestP2WireInteRemoveOrphanedPeersWithOrphan(t *testing.T) {
	w := p2WireInteNewIntegration(t)
	pk := "keepme"
	peers := []repository.VPNPeer{
		{ID: "p1", VPNIP: "10.8.0.2", PublicKey: &pk},
	}
	current := map[string]bool{"keepme": true, "orphan-key": true}
	// orphan-key is not in the db peer set, so RemovePeerFromInterface is
	// invoked; exec will fail in sandbox but error is only logged.
	w.removeOrphanedPeers(context.Background(), "wg0", peers, current)
}
