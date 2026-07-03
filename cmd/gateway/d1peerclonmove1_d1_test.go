package main

import (
	"context"
	"database/sql"
	"strings"
	"sync"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// d1PeerClonMove1MockDB returns a fresh *sql.DB backed by sqlmock with no
// expectations registered, so any query issued against it errors.
func d1PeerClonMove1MockDB(t *testing.T) *sql.DB {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestD1PeerClonMove1_processOnePeer_loadSourcePeerDBError(t *testing.T) {
	gw := &Gateway{}
	db := d1PeerClonMove1MockDB(t)

	target := &targetInterfaceInfo{
		ID:            2,
		InterfaceName: "wg1",
		AgentID:       "agent-b",
		Address:       "10.100.1.0/24",
		InterfaceRole: "routing",
		Protocol:      "wireguard",
	}

	result := gw.processOnePeer(
		context.Background(), db,
		1, target,
		"10.100.2.0/24", "",
		map[string]bool{}, map[string]bool{},
		"clone",
	)

	if result.Status != "error" {
		t.Fatalf("expected status 'error' when loadSourcePeer fails, got %+v", result)
	}
	if !strings.Contains(result.Error, "load peer") {
		t.Fatalf("expected error to mention 'load peer', got %q", result.Error)
	}
}

func TestD1PeerClonMove1_copyPeerRelatedData_noPanicOnDBErrors(t *testing.T) {
	gw := &Gateway{}
	db := d1PeerClonMove1MockDB(t)

	// All internal queries error against the unmatched mock; every failure
	// path is swallowed (logged) so this must simply not panic.
	gw.copyPeerRelatedData(context.Background(), db, 1, 2, 10, 20, true)
}

func TestD1PeerClonMove1_removePeerFromSource_noAgentNoPanic(t *testing.T) {
	gw := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	db := d1PeerClonMove1MockDB(t)

	src := &peerSourceData{
		ID:            1,
		PeerName:      "peer-1",
		PublicKey:     "pubkey",
		InterfaceID:   10,
		InterfaceName: "wg0",
		AgentID:       "agent-not-connected",
	}

	// The agent is not in gw.agents, so SendCommandAndWait fails fast without
	// any network I/O; the subsequent DB cleanup calls also error against the
	// unmatched mock. All failures are logged/swallowed - must not panic.
	gw.removePeerFromSource(context.Background(), db, 1, src)
}
