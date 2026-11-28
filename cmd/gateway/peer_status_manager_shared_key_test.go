package main

import (
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// One site router may use the same WireGuard key for tunnels on several
// agents (site-to-site on one, provider exits on others). PeerStatusManager
// used to key its state by the first 12 characters of the public key and to
// resolve the row by public key alone, so those peers shared one state and the
// status landed on an arbitrary row. These tests pin agent + interface + key
// as the identity.

const psmSharedKey = "c2hhcmVkLXJvdXRlci1rZXktZm9yLXBzbS10ZXN0cz0="

func psmSharedKeyNew(t *testing.T) (*PeerStatusManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	psm := psmCovNew()
	psm.db = db
	return psm, mock
}

// GUARANTEE: the same key reported by two agents produces two separate states,
// each resolved against its own agent and interface.
func TestPeerStatusManager_SharedKeyOnTwoAgentsKeepsSeparateStates(t *testing.T) {
	psm, mock := psmSharedKeyNew(t)

	mock.ExpectQuery("SELECT wp.id FROM wireguard_peers wp").
		WithArgs(psmSharedKey, "agent-site", "wg0").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(743))
	mock.ExpectQuery("SELECT wp.id FROM wireguard_peers wp").
		WithArgs(psmSharedKey, "agent-dev", "wgRouter1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(39))

	psm.UpdatePeerStatus(SourceTrafficHandler, "agent-site", "wg0", psmSharedKey, "", false, true, "", nil, nil, true)
	psm.UpdatePeerStatus(SourceTrafficHandler, "agent-dev", "wgRouter1", psmSharedKey, "", false, false, "", nil, nil, true)

	psm.peerStatesMu.RLock()
	site := psm.peerStates[psm.getPeerKey("agent-site", "wg0", psmSharedKey, "", false)]
	dev := psm.peerStates[psm.getPeerKey("agent-dev", "wgRouter1", psmSharedKey, "", false)]
	n := len(psm.peerStates)
	psm.peerStatesMu.RUnlock()

	if n != 2 || site == nil || dev == nil {
		t.Fatalf("want two separate states, got %d", n)
	}
	if site.PeerID != 743 || !site.IsConnected {
		t.Errorf("site state wrong: id=%d connected=%v", site.PeerID, site.IsConnected)
	}
	if dev.PeerID != 39 || dev.IsConnected {
		t.Errorf("dev state wrong: id=%d connected=%v", dev.PeerID, dev.IsConnected)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
}

// GUARANTEE: without a resolvable row (e.g. a namespaced provider exit reported
// as "<exit>@ns-<exit>") nothing is written, and in particular no UPDATE by
// public key alone is issued.
func TestPeerStatusManager_WriteWithoutRowWritesNothing(t *testing.T) {
	psm, mock := psmSharedKeyNew(t)

	mock.ExpectQuery("SELECT wp.id FROM wireguard_peers wp").
		WithArgs(psmSharedKey, "agent-dev", "AT-EXIT@ns-AT-EXIT").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	psm.writeRegularPeerStatus(&PeerStatusUpdate{
		PeerKey:       psm.getPeerKey("agent-dev", "AT-EXIT@ns-AT-EXIT", psmSharedKey, "", false),
		AgentID:       "agent-dev",
		InterfaceName: "AT-EXIT@ns-AT-EXIT",
		PublicKey:     psmSharedKey,
		IsConnected:   true,
		HealthStatus:  "healthy",
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("an unresolvable peer must not be written: %v", err)
	}
}

// GUARANTEE: a cached id that no longer matches a row (peer deleted and
// re-created) is looked up again and the write is retried with the new id.
func TestPeerStatusManager_StaleIDIsResolvedAgain(t *testing.T) {
	psm, mock := psmSharedKeyNew(t)
	key := psm.getPeerKey("agent-site", "wg0", psmSharedKey, "", false)
	psm.peerStates[key] = &PeerStatusState{PeerID: 100, AgentID: "agent-site", InterfaceName: "wg0", PublicKey: psmSharedKey}

	mock.ExpectExec("UPDATE wireguard_peers").
		WithArgs(true, "healthy", 100).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT wp.id FROM wireguard_peers wp").
		WithArgs(psmSharedKey, "agent-site", "wg0").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(200))
	mock.ExpectExec("UPDATE wireguard_peers").
		WithArgs(true, "healthy", 200).
		WillReturnResult(sqlmock.NewResult(0, 1))

	psm.writeRegularPeerStatus(&PeerStatusUpdate{
		PeerKey:       key,
		PeerID:        100,
		AgentID:       "agent-site",
		InterfaceName: "wg0",
		PublicKey:     psmSharedKey,
		IsConnected:   true,
		HealthStatus:  "healthy",
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}
	if got := psm.peerStates[key].PeerID; got != 200 {
		t.Errorf("state must keep the re-resolved id, got %d", got)
	}
}

// GUARANTEE: a new peer reported without a health value (the traffic path
// passes "") gets a derived health status in its state and in the initial
// write; an empty value violates wireguard_peers_health_status_check.
func TestPeerStatusManager_NewPeerWithoutHealthGetsDerivedHealth(t *testing.T) {
	psm, mock := psmSharedKeyNew(t)
	mock.ExpectQuery("SELECT wp.id FROM wireguard_peers wp").
		WithArgs(psmSharedKey, "agent-site", "wg0").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(743))

	hs := time.Now().Add(-30 * time.Second)
	psm.UpdatePeerStatus(SourceTrafficHandler, "agent-site", "wg0", psmSharedKey, "", false, true, "", nil, &hs, true)

	key := psm.getPeerKey("agent-site", "wg0", psmSharedKey, "", false)
	psm.peerStatesMu.RLock()
	got := psm.peerStates[key].HealthStatus
	psm.peerStatesMu.RUnlock()
	if got != "healthy" {
		t.Errorf("state health: want healthy, got %q", got)
	}

	psm.updateQueueMu.Lock()
	defer psm.updateQueueMu.Unlock()
	if len(psm.updateQueue) != 1 || psm.updateQueue[0].HealthStatus != "healthy" {
		t.Fatalf("initial write must carry the derived health, got %+v", psm.updateQueue)
	}
}
