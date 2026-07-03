package main

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// UcWgUpsertMockDM returns a *DatabaseManager backed by a sqlmock database using
// the regexp query matcher, plus the mock controller for setting expectations.
// It mirrors the fwsvcCovMockDB + newSQLMockDBManager patterns already used in
// this package (regexp matching keeps expectations resilient to the multi-line
// SQL literals in wireguard_upsert_operations.go).
func UcWgUpsertMockDM(t *testing.T) (*DatabaseManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	dm := &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}
	return dm, mock
}

// UcWgUpsertIfaceReturnCols are the 8 columns UpsertWireGuardInterface RETURNs.
var UcWgUpsertIfaceReturnCols = []string{
	"id", "interface_name", "interface_type", "interface_role",
	"interface_mode", "status", "created_at", "updated_at",
}

// UcWgUpsertPeerReturnCols are the 6 columns UpsertWireGuardPeer RETURNs.
var UcWgUpsertPeerReturnCols = []string{
	"id", "public_key", "peer_name", "is_connected", "created_at", "updated_at",
}

func TestUcWgUpsertInterfaceSuccessNoObfuscation(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	now := time.Now()
	rows := sqlmock.NewRows(UcWgUpsertIfaceReturnCols).
		AddRow(42, "wg0", "wireguard", "overlay_providers", "server", "active", now, now)
	mock.ExpectQuery("INSERT INTO wireguard_interfaces").WillReturnRows(rows)

	in := &WireGuardInterface{
		AgentID:       "agent-1",
		InterfaceName: "wg0",
		InterfaceType: "wireguard",
		InterfaceRole: "overlay_providers",
		InterfaceMode: "server",
		ListenPort:    51820,
		Address:       "10.8.0.1/24",
		PublicKey:     "pub-key",
		DNSServers:    "1.1.1.1",
		Status:        "active",
	}
	out, err := dm.UpsertWireGuardInterface(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.ID != 42 || out.InterfaceName != "wg0" || out.InterfaceRole != "overlay_providers" {
		t.Fatalf("unexpected result: %+v", out)
	}
	// Post-scan enrichment copies input-only fields back onto the result.
	if out.AgentID != "agent-1" || out.ListenPort != 51820 || out.Address != "10.8.0.1/24" ||
		out.PublicKey != "pub-key" || out.DNSServers != "1.1.1.1" {
		t.Fatalf("enrichment fields not copied: %+v", out)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcWgUpsertInterfaceSuccessWithObfuscation(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	now := time.Now()
	rows := sqlmock.NewRows(UcWgUpsertIfaceReturnCols).
		AddRow(7, "awg0", "amneziawg", "overlay_clients", "client", "active", now, now)
	mock.ExpectQuery("INSERT INTO wireguard_interfaces").WillReturnRows(rows)

	in := &WireGuardInterface{
		AgentID:               "agent-2",
		InterfaceName:         "awg0",
		ObfuscationEnabled:    true,
		ObfuscationConfigJSON: []byte(`{"jc":7}`),
	}
	out, err := dm.UpsertWireGuardInterface(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.ID != 7 {
		t.Fatalf("unexpected id: %d", out.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcWgUpsertInterfaceError(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	mock.ExpectQuery("INSERT INTO wireguard_interfaces").
		WillReturnError(errors.New("boom"))

	_, err := dm.UpsertWireGuardInterface(&WireGuardInterface{InterfaceName: "wg9"})
	if err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcWgUpsertPeerSuccess(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	now := time.Now()
	rows := sqlmock.NewRows(UcWgUpsertPeerReturnCols).
		AddRow(11, "peer-pub", "peerA", true, now, now)
	mock.ExpectQuery("INSERT INTO wireguard_peers").WillReturnRows(rows)

	peer := &WireGuardPeer{
		InterfaceID:         42,
		PublicKey:           "peer-pub",
		PeerName:            "peerA",
		Endpoint:            "1.2.3.4:51820",
		AllowedIPs:          "10.8.0.2/32",
		PersistentKeepalive: 25,
		PeerType:            "client",
		IsConnected:         true,
	}
	out, err := dm.UpsertWireGuardPeer(peer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.ID != 11 || !out.IsConnected || out.PeerName != "peerA" {
		t.Fatalf("unexpected result: %+v", out)
	}
	if out.InterfaceID != 42 || out.Endpoint != "1.2.3.4:51820" ||
		out.AllowedIPs != "10.8.0.2/32" || out.PersistentKeepalive != 25 || out.PeerType != "client" {
		t.Fatalf("enrichment fields not copied: %+v", out)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcWgUpsertPeerWithOverridesAndError(t *testing.T) {
	t.Run("with overrides json", func(t *testing.T) {
		dm, mock := UcWgUpsertMockDM(t)
		now := time.Now()
		rows := sqlmock.NewRows(UcWgUpsertPeerReturnCols).
			AddRow(12, "pk2", "peerB", false, now, now)
		mock.ExpectQuery("INSERT INTO wireguard_peers").WillReturnRows(rows)

		out, err := dm.UpsertWireGuardPeer(&WireGuardPeer{
			InterfaceID:              1,
			PublicKey:                "pk2",
			ObfuscationOverridesJSON: []byte(`{"jc":12}`),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out.ID != 12 {
			t.Fatalf("unexpected id: %d", out.ID)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})

	t.Run("db error", func(t *testing.T) {
		dm, mock := UcWgUpsertMockDM(t)
		mock.ExpectQuery("INSERT INTO wireguard_peers").
			WillReturnError(errors.New("peer boom"))
		if _, err := dm.UpsertWireGuardPeer(&WireGuardPeer{PublicKey: "x"}); err == nil {
			t.Fatal("expected error")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})
}

func TestUcWgUpsertCleanupOrphanedPeersEmpty(t *testing.T) {
	dm, _ := UcWgUpsertMockDM(t)
	// No keys => early return, zero DB interaction.
	if err := dm.cleanupOrphanedPeers(5, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := dm.cleanupOrphanedPeers(5, []string{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUcWgUpsertCleanupOrphanedPeersSingleKey(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	rows := sqlmock.NewRows([]string{"public_key"}).AddRow("orphan-1")
	mock.ExpectQuery("DELETE FROM wireguard_peers").WillReturnRows(rows)

	if err := dm.cleanupOrphanedPeers(5, []string{"keep-1"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcWgUpsertCleanupOrphanedPeersMultiKey(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	// Two returned deletions across a multi-placeholder IN clause.
	rows := sqlmock.NewRows([]string{"public_key"}).
		AddRow("gone-1").
		AddRow("gone-2")
	mock.ExpectQuery("DELETE FROM wireguard_peers").WillReturnRows(rows)

	if err := dm.cleanupOrphanedPeers(9, []string{"k1", "k2", "k3"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcWgUpsertCleanupOrphanedPeersQueryError(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	mock.ExpectQuery("DELETE FROM wireguard_peers").
		WillReturnError(errors.New("delete boom"))
	if err := dm.cleanupOrphanedPeers(1, []string{"k1"}); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcWgUpsertGetInterface(t *testing.T) {
	cols := []string{
		"id", "agent_id", "interface_name", "listen_port", "address",
		"public_key", "dns_servers", "status", "created_at", "updated_at",
	}

	t.Run("found", func(t *testing.T) {
		dm, mock := UcWgUpsertMockDM(t)
		now := time.Now()
		rows := sqlmock.NewRows(cols).
			AddRow(3, "agent-x", "wg0", 51820, "10.8.0.1/24", "pk", "1.1.1.1", "active", now, now)
		mock.ExpectQuery("SELECT(.|\n)*FROM wireguard_interfaces").WillReturnRows(rows)

		out, err := dm.GetWireGuardInterface("agent-x", "wg0")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out == nil || out.ID != 3 || out.AgentID != "agent-x" || out.ListenPort != 51820 {
			t.Fatalf("unexpected result: %+v", out)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})

	t.Run("not found returns nil,nil", func(t *testing.T) {
		dm, mock := UcWgUpsertMockDM(t)
		mock.ExpectQuery("SELECT(.|\n)*FROM wireguard_interfaces").
			WillReturnError(sql.ErrNoRows)
		out, err := dm.GetWireGuardInterface("nope", "wgz")
		if err != nil {
			t.Fatalf("expected nil error on no rows, got %v", err)
		}
		if out != nil {
			t.Fatalf("expected nil interface, got %+v", out)
		}
	})

	t.Run("query error", func(t *testing.T) {
		dm, mock := UcWgUpsertMockDM(t)
		mock.ExpectQuery("SELECT(.|\n)*FROM wireguard_interfaces").
			WillReturnError(errors.New("db down"))
		if _, err := dm.GetWireGuardInterface("a", "b"); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestUcWgUpsertGetPeers(t *testing.T) {
	cols := []string{
		"id", "interface_id", "public_key", "peer_name", "endpoint",
		"allowed_ips", "persistent_keepalive", "peer_type", "is_connected",
		"created_at", "updated_at",
	}

	t.Run("multiple rows", func(t *testing.T) {
		dm, mock := UcWgUpsertMockDM(t)
		now := time.Now()
		rows := sqlmock.NewRows(cols).
			AddRow(1, 10, "pkA", "peerA", "1.2.3.4:1", "10.8.0.2/32", 25, "client", true, now, now).
			AddRow(2, 10, "pkB", "peerB", "", "10.8.0.3/32", 0, "client", false, now, now)
		mock.ExpectQuery("SELECT(.|\n)*FROM wireguard_peers").WillReturnRows(rows)

		peers, err := dm.GetWireGuardPeers(10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(peers) != 2 || peers[0].PublicKey != "pkA" || peers[1].PeerName != "peerB" {
			t.Fatalf("unexpected peers: %+v", peers)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})

	t.Run("query error", func(t *testing.T) {
		dm, mock := UcWgUpsertMockDM(t)
		mock.ExpectQuery("SELECT(.|\n)*FROM wireguard_peers").
			WillReturnError(errors.New("boom"))
		if _, err := dm.GetWireGuardPeers(1); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("scan error", func(t *testing.T) {
		dm, mock := UcWgUpsertMockDM(t)
		// Non-integer id forces a Scan failure on the first row.
		rows := sqlmock.NewRows(cols).
			AddRow("not-an-int", 10, "pk", "peer", "", "10.8.0.2/32", 25, "client", true, time.Now(), time.Now())
		mock.ExpectQuery("SELECT(.|\n)*FROM wireguard_peers").WillReturnRows(rows)
		if _, err := dm.GetWireGuardPeers(10); err == nil {
			t.Fatal("expected scan error")
		}
	})
}

func TestUcWgUpsertSyncSkipsNamespaceInterface(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	// The transaction is opened/closed even though queries run on the base DB;
	// the "@ns-" interface is skipped so no upsert query is expected.
	mock.ExpectBegin()
	mock.ExpectCommit()

	ifaces := []WireGuardInterfaceWithPeers{
		{WireGuardInterface: WireGuardInterface{InterfaceName: "AT-VIE-001@ns-AT-VIE-001"}},
	}
	if err := dm.SyncWireGuardConfiguration("agent-ns", ifaces); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcWgUpsertSyncBeginError(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	mock.ExpectBegin().WillReturnError(errors.New("begin failed"))
	if err := dm.SyncWireGuardConfiguration("a", nil); err == nil {
		t.Fatal("expected begin error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcWgUpsertSyncUpsertError(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	mock.ExpectBegin()
	mock.ExpectQuery("INSERT INTO wireguard_interfaces").
		WillReturnError(errors.New("upsert failed"))
	// The loop's upsert error is captured in a := shadowed `err`, so the
	// function's outer named `err` (checked by the deferred cleanup) stays nil
	// and the transaction COMMITS even though the sync returns an error.
	mock.ExpectCommit()

	ifaces := []WireGuardInterfaceWithPeers{
		{WireGuardInterface: WireGuardInterface{InterfaceName: "wg0"}},
	}
	if err := dm.SyncWireGuardConfiguration("agent-e", ifaces); err == nil {
		t.Fatal("expected upsert error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcWgUpsertSyncWithPeersSuccess(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	now := time.Now()

	mock.ExpectBegin()
	// Interface upsert.
	mock.ExpectQuery("INSERT INTO wireguard_interfaces").WillReturnRows(
		sqlmock.NewRows(UcWgUpsertIfaceReturnCols).
			AddRow(55, "wg0", "wireguard", "overlay_providers", "server", "active", now, now),
	)
	// One peer upsert.
	mock.ExpectQuery("INSERT INTO wireguard_peers").WillReturnRows(
		sqlmock.NewRows(UcWgUpsertPeerReturnCols).
			AddRow(1, "pkA", "peerA", true, now, now),
	)
	// cleanupOrphanedPeers DELETE (currentPeerKeys non-empty).
	mock.ExpectQuery("DELETE FROM wireguard_peers").WillReturnRows(
		sqlmock.NewRows([]string{"public_key"}),
	)
	mock.ExpectCommit()

	ifaces := []WireGuardInterfaceWithPeers{
		{
			WireGuardInterface: WireGuardInterface{InterfaceName: "wg0"},
			Peers:              []WireGuardPeer{{PublicKey: "pkA", PeerName: "peerA"}},
		},
	}
	if err := dm.SyncWireGuardConfigurationWithPeers("agent-ok", ifaces); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUcWgUpsertSyncWithPeersSkipsNamespace(t *testing.T) {
	dm, mock := UcWgUpsertMockDM(t)
	mock.ExpectBegin()
	mock.ExpectCommit()
	ifaces := []WireGuardInterfaceWithPeers{
		{WireGuardInterface: WireGuardInterface{InterfaceName: "peer@ns-peer"}},
	}
	if err := dm.SyncWireGuardConfigurationWithPeers("agent-ns2", ifaces); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
