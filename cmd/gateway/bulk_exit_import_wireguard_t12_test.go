package main

// Coverage tests for bulk_exit_import_wireguard.go (batch T12B).
//
// endpointHost already has full-branch coverage in bulk_exit_import_wireguard_test.go.
// This batch targets the cleanly-reachable error branches of the remaining
// funcs that do NOT require a live agent/namespace activation:
//
//   - bulkCreateWireGuardExit: the .conf parse-failure branch. The parser's
//     own validate() already rejects a missing [Interface]/[Peer]/PublicKey/
//     Endpoint at Parse() time, so those later defensive checks in
//     bulkCreateWireGuardExit are unreachable via a real parser and are left
//     uncovered per the task's "fewer tests that compile" guidance -- only
//     the parse-error return is reachable/testable here.
//   - insertBulkWireGuardExitRow: the "missing [Interface] PrivateKey" guard
//     (no DB/agent key manager touched) and the DB-insert-error branch
//     (sqlmock with zero expectations, Strategy 1).
//   - sendBulkWireGuardAddPeer: the "no agent id on job" no-op branch (no DB
//     touched) and the interface-lookup-error branch (sqlmock, Strategy 1).

import (
	"context"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/overlay-service/infrastructure/config"
)

func TestT12BBulkCreateWGExit_ParseError(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	_, err := g.bulkCreateWireGuardExit(context.Background(), bulkJobMeta{}, "EXIT1", []byte("not a valid config line"))
	if err == nil {
		t.Fatal("expected error for unparseable config content")
	}
	if !strings.Contains(err.Error(), "parse wireguard config") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestT12BInsertBulkWGExitRow_NoPrivateKey_Error(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	iface := &config.InterfaceConfig{Address: []string{"10.100.126.5/32"}}
	peer := &config.PeerConfig{PublicKey: "pk", Endpoint: "203.0.113.10:51820"}
	_, err := g.insertBulkWireGuardExitRow(context.Background(), bulkJobMeta{}, "EXIT1", iface, peer, bulkGeoResult{})
	if err == nil {
		t.Fatal("expected error when [Interface] PrivateKey is empty")
	}
	if !strings.Contains(err.Error(), "PrivateKey") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestT12BInsertBulkWGExitRow_DBInsertError(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		dbManager:       newSQLMockDBManager(t),
		agentKeyManager: NewAgentKeyManager(nil, "t12b-bulk-exit-master-key"),
	}
	iface := &config.InterfaceConfig{
		PrivateKey: "cHJpdmF0ZWtleQ==",
		Address:    []string{"10.100.126.5/32"},
	}
	peer := &config.PeerConfig{
		PublicKey:    "pk",
		PresharedKey: "cHNr",
		Endpoint:     "203.0.113.10:51820",
	}
	geo := bulkGeoResult{CountryCode: "US", City: "NYC"}
	_, err := g.insertBulkWireGuardExitRow(context.Background(), bulkJobMeta{ProviderInterfaceID: 7}, "EXIT1", iface, peer, geo)
	if err == nil {
		t.Fatal("expected error when the INSERT query has no registered sqlmock expectation")
	}
}

func TestT12BSendBulkWGAddPeer_NoAgentID_NoOp(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	peer := &config.PeerConfig{PublicKey: "pk", Endpoint: "203.0.113.10:51820"}
	// job.AgentID == "" short-circuits before any DB/agent interaction; must
	// not panic even with a zero-value Gateway.
	g.sendBulkWireGuardAddPeer(context.Background(), bulkJobMeta{ID: 1}, 99, peer)
}

func TestT12BSendBulkWGAddPeer_InterfaceLookupError(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	peer := &config.PeerConfig{PublicKey: "pk", Endpoint: "203.0.113.10:51820"}
	// job.AgentID set -> getInterfaceAgentInfo runs a query against the
	// zero-expectation sqlmock DB and fails, so the function logs a warning
	// and returns without reaching sendAddPeerCommand.
	g.sendBulkWireGuardAddPeer(context.Background(), bulkJobMeta{ID: 1, AgentID: "agent-1", ProviderInterfaceID: 7}, 99, peer)
}
