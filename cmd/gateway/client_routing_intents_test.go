package main

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// nowForTest supplies a timestamp for sqlmock rows. The value is never asserted
// on; only its type matters for the scan.
func nowForTest() time.Time { return time.Unix(1_780_000_000, 0).UTC() }

// The intent store is what turns routing delivery from best-effort into
// guaranteed. These tests pin the properties the guarantee rests on: an intent
// can be attributed to a client, the same desired state hashes identically, and
// a failed dispatch leaves the obligation outstanding rather than clearing it.

func criNewRepo(t *testing.T) (*ClientRoutingIntentsRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	repo, err := NewClientRoutingIntentsRepository(&ConnectionPoolManager{currentDB: db})
	if err != nil {
		t.Fatalf("NewClientRoutingIntentsRepository: %v", err)
	}
	return repo, mock
}

// ---------------------------------------------------------------------------
// Identity
// ---------------------------------------------------------------------------

func TestRoutingIntentIdentity_ReadsBothNumberShapes(t *testing.T) {
	t.Parallel()
	// Args are built in Go (native int) on some paths and round-trip through
	// JSON (float64) on others. Missing one shape would silently stop recording
	// intents for a whole protocol.
	for _, v := range []interface{}{19, int64(19), float64(19)} {
		id, proto, ok := routingIntentIdentity(map[string]interface{}{
			"client_id": v, "client_protocol": "openvpn",
		})
		if !ok || id != 19 || proto != "openvpn" {
			t.Errorf("client_id %T(%v) -> (%d, %q, %v), want (19, openvpn, true)", v, v, id, proto, ok)
		}
	}
}

func TestRoutingIntentIdentity_ConnectionIDMeansIPSec(t *testing.T) {
	t.Parallel()
	// The IPSec paths name their client connection_id and never set
	// client_protocol. Before this key was recognised, seventeen IPSec dispatch
	// sites recorded no intent at all and silently kept the old best-effort
	// behaviour, while a peer_id fallback would have filed them under wireguard
	// where no reconciliation could ever match them.
	id, proto, ok := routingIntentIdentity(map[string]interface{}{
		"connection_id": 42, "client_virtual_ip": "10.100.121.3",
	})
	if !ok || id != 42 || proto != "ipsec" {
		t.Errorf("connection_id -> (%d, %q, %v), want (42, ipsec, true)", id, proto, ok)
	}
}

func TestRoutingIntentIdentity_ProtocolsMatchTheIntentTables(t *testing.T) {
	t.Parallel()
	// Every protocol the identity function can produce must have a client table,
	// or the existence check silently passes and a removed client keeps its
	// intent forever.
	for _, args := range []map[string]interface{}{
		{"client_id": 1, "client_protocol": "openvpn"},
		{"connection_id": 1},
		{"peer_id": 1},
	} {
		_, proto, ok := routingIntentIdentity(args)
		if !ok {
			t.Fatalf("args %v produced no identity", args)
		}
		if _, known := intentClientTables[proto]; !known {
			t.Errorf("protocol %q has no client table -- deleted clients would never be detected", proto)
		}
	}
}

func TestRoutingIntentIdentity_PeerIDMeansWireGuard(t *testing.T) {
	t.Parallel()
	id, proto, ok := routingIntentIdentity(map[string]interface{}{"peer_id": 7})
	if !ok || id != 7 || proto != "wireguard" {
		t.Errorf("peer_id -> (%d, %q, %v), want (7, wireguard, true)", id, proto, ok)
	}
	// A client_id without a protocol also comes from the peer path.
	_, proto, ok = routingIntentIdentity(map[string]interface{}{"client_id": 3})
	if !ok || proto != "wireguard" {
		t.Errorf("client_id without protocol -> (%q, %v), want (wireguard, true)", proto, ok)
	}
}

func TestRoutingIntentIdentity_UnattributableCommandsGetNoIntent(t *testing.T) {
	t.Parallel()
	// An obligation nothing can be reconciled against would be a row that never
	// clears, so these must be dispatched without recording anything.
	for _, args := range []map[string]interface{}{
		{},
		{"interface_id": 4},
		{"client_id": 0},
		{"client_id": "nineteen"},
	} {
		if _, _, ok := routingIntentIdentity(args); ok {
			t.Errorf("args %v must not yield an intent identity", args)
		}
	}
}

// ---------------------------------------------------------------------------
// Hashing
// ---------------------------------------------------------------------------

func TestHashIntentArgs_StableAcrossMapOrder(t *testing.T) {
	t.Parallel()
	// The digest decides whether a re-stated intent is "the same". Go map
	// iteration order is randomised, so an unstable digest would reset the
	// attempt history on every client connect.
	a := map[string]interface{}{"client_id": 19, "networks": []string{"10.0.0.0/24", "10.1.0.0/24"}}
	b := map[string]interface{}{"networks": []string{"10.0.0.0/24", "10.1.0.0/24"}, "client_id": 19}
	_, ha, err := hashIntentArgs(a)
	if err != nil {
		t.Fatalf("hash a: %v", err)
	}
	_, hb, err := hashIntentArgs(b)
	if err != nil {
		t.Fatalf("hash b: %v", err)
	}
	if ha != hb {
		t.Error("identical arguments must hash identically regardless of map order")
	}

	// A different desired set must be a different intent, or a changed routing
	// set would be mistaken for the one already applied.
	c := map[string]interface{}{"client_id": 19, "networks": []string{"10.0.0.0/24"}}
	if _, hc, _ := hashIntentArgs(c); hc == ha {
		t.Error("a different network set must produce a different digest")
	}
}

// ---------------------------------------------------------------------------
// Repository
// ---------------------------------------------------------------------------

func TestIntentRepo_RecordWritesTheIntentAsOutstanding(t *testing.T) {
	repo, mock := criNewRepo(t)
	// applied_at is written as NULL: the obligation exists the moment it is
	// recorded and is only discharged by the agent's acknowledgement.
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO client_routing_intents")).
		WithArgs("agent-1", 19, "openvpn", "update_overlay_client_bypass_networks",
			sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.Record(context.Background(), "agent-1", 19, "openvpn",
		"update_overlay_client_bypass_networks", map[string]interface{}{"networks": []string{"10.0.0.0/24"}})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestIntentRepo_MarkAppliedIsScopedToTheExactIntent(t *testing.T) {
	repo, mock := criNewRepo(t)
	// The args_hash is part of the WHERE clause on purpose: a late
	// acknowledgement for a superseded intent must not mark the CURRENT desired
	// state as satisfied. That would be the same class of defect as a handler
	// reporting success for work it did not do.
	mock.ExpectExec(regexp.QuoteMeta("UPDATE client_routing_intents")).
		WithArgs("agent-1", 19, "openvpn", "cmd", "deadbeef").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.MarkApplied(context.Background(), "agent-1", 19, "openvpn", "cmd", "deadbeef"); err != nil {
		t.Fatalf("MarkApplied: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestIntentRepo_MarkFailedKeepsTheIntentOutstanding(t *testing.T) {
	repo, mock := criNewRepo(t)
	// The statement must not touch applied_at. If a failure discharged the
	// obligation, the reconnect sweep would never see it and the client would
	// keep its stale rules -- the exact bug this table exists to prevent.
	mock.ExpectExec(regexp.QuoteMeta("UPDATE client_routing_intents")).
		WithArgs("agent-1", 19, "openvpn", "cmd", "deadbeef", "connection closed").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.MarkFailed(context.Background(), "agent-1", 19, "openvpn", "cmd", "deadbeef", "connection closed")
	if err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestIntentRepo_ListOutstandingReturnsReplayableArgs(t *testing.T) {
	repo, mock := criNewRepo(t)
	rows := sqlmock.NewRows([]string{
		"id", "agent_id", "client_id", "client_protocol", "command", "args", "args_hash",
		"desired_at", "applied_at", "attempts", "last_attempt_at", "last_error",
	}).AddRow(int64(1), "agent-1", 19, "openvpn", "update_overlay_client_bypass_networks",
		`{"networks":["10.0.0.0/24"],"client_id":19}`, "deadbeef",
		nowForTest(), nil, 2, nil, "connection closed")

	mock.ExpectQuery(regexp.QuoteMeta("FROM client_routing_intents")).
		WithArgs("agent-1").WillReturnRows(rows)

	out, err := repo.ListOutstandingForAgent(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListOutstandingForAgent: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("got %d intents, want 1", len(out))
	}
	// The stored args are replayed verbatim rather than recomputed, so a retry
	// cannot silently differ from what was originally intended.
	if out[0].Args["client_id"] == nil {
		t.Error("stored args did not decode -- the intent could not be replayed")
	}
	if out[0].Applied() {
		t.Error("an outstanding intent must not report as applied")
	}
	if out[0].Attempts != 2 || out[0].LastError != "connection closed" {
		t.Errorf("attempt history lost: attempts=%d lastErr=%q", out[0].Attempts, out[0].LastError)
	}
}

func TestIntentRepo_UndecodableRowDoesNotSinkTheWholeSweep(t *testing.T) {
	repo, mock := criNewRepo(t)
	// One corrupt row must not strand every other obligation the agent has.
	rows := sqlmock.NewRows([]string{
		"id", "agent_id", "client_id", "client_protocol", "command", "args", "args_hash",
		"desired_at", "applied_at", "attempts", "last_attempt_at", "last_error",
	}).
		AddRow(int64(1), "agent-1", 19, "openvpn", "cmd", `{ not json`, "h1", nowForTest(), nil, 0, nil, "").
		AddRow(int64(2), "agent-1", 20, "openvpn", "cmd", `{"client_id":20}`, "h2", nowForTest(), nil, 0, nil, "")

	mock.ExpectQuery(regexp.QuoteMeta("FROM client_routing_intents")).
		WithArgs("agent-1").WillReturnRows(rows)

	out, err := repo.ListOutstandingForAgent(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListOutstandingForAgent: %v", err)
	}
	if len(out) != 1 || out[0].ClientID != 20 {
		t.Errorf("the decodable intent must survive, got %+v", out)
	}
}

func TestIntentRepo_NilPoolIsRejectedAtConstruction(t *testing.T) {
	t.Parallel()
	// Failing here rather than at the first write means a misconfigured gateway
	// degrades to best-effort dispatch loudly instead of silently.
	if _, err := NewClientRoutingIntentsRepository(nil); err == nil {
		t.Error("a nil pool must be rejected")
	}
	if _, err := NewClientRoutingIntentsRepository(&ConnectionPoolManager{}); err == nil {
		t.Error("a pool without a database must be rejected")
	}
}

func TestIntentRepo_QueryErrorsAreWrappedNotSwallowed(t *testing.T) {
	repo, mock := criNewRepo(t)
	mock.ExpectQuery(regexp.QuoteMeta("FROM client_routing_intents")).
		WithArgs("agent-1").WillReturnError(errors.New("connection refused"))

	if _, err := repo.ListOutstandingForAgent(context.Background(), "agent-1"); err == nil {
		t.Error("a failed sweep must report an error, never an empty debt list")
	}
}

// Without a command tracker or a database the hand-over reports that nothing
// was queued, so the intent is not marked as dead-lettered.
func TestRoutingIntentDeadLetter_NothingQueuedWithoutTrackerOrDB(t *testing.T) {
	intent := ClientRoutingIntent{AgentID: "agent-1", ClientID: 7, ClientProtocol: "wireguard", Command: "cmd"}
	if (&Gateway{}).deadLetterRoutingIntent(intent) {
		t.Fatal("no tracker: nothing can be queued")
	}
	if (&Gateway{commandTracker: NewCommandTracker(nil)}).deadLetterRoutingIntent(intent) {
		t.Fatal("no database: nothing can be queued")
	}
	(&Gateway{}).markRoutingIntentDeadLettered(intent) // no repository: no panic
}

// A failed command insert stops the hand-over before the queue entry.
func TestRoutingIntentDeadLetter_CommandInsertFailureStops(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectExec("INSERT INTO commands").WillReturnError(errors.New("db down"))
	g := &Gateway{commandTracker: NewCommandTracker(db)}
	defer g.commandTracker.Stop()
	intent := ClientRoutingIntent{AgentID: "agent-1", ClientID: 7, ClientProtocol: "wireguard", Command: "cmd",
		Args: map[string]interface{}{"peer_id": 7}}
	if g.deadLetterRoutingIntent(intent) {
		t.Fatal("hand-over reported success after the command insert failed")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
