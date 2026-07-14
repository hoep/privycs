package main

// Tests for the two halves of the auto-ban repair that pull in OPPOSITE
// directions, and which are therefore easy to get wrong one at a time:
//
//  1. The database must not claim a ban is enforced before an agent has
//     confirmed it. The old code wrote is_active = TRUE and never read the
//     reply, so an IP the bans view showed as blocked was often not blocked in
//     any kernel anywhere.
//
//  2. Establishing that truth must NOT be paid for on the Suricata alert hot
//     path. Suricata emits alerts continuously, and the autoban fires on every
//     one of them. Making each alert wait on a round-trip to an agent that may
//     be offline, far away or mid-restart would stall alert processing behind a
//     WebSocket write -- trading a silent failure for an outage, which is
//     strictly worse.
//
// The only shape that satisfies both: persist PENDING, dispatch in a background
// goroutine, read the reply THERE, and reconcile the row to ACTIVE or FAILED.
// These tests pin that shape from both sides, so neither half can be "fixed" by
// quietly undoing the other.

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// abhpJSONContaining matches a bind argument that is a JSON patch containing the
// given substring, so these tests can assert on the enforcement_state the
// reconciliation actually wrote instead of accepting any patch at all.
type abhpJSONContaining struct{ needle string }

func (m abhpJSONContaining) Match(v driver.Value) bool {
	var s string
	switch typed := v.(type) {
	case string:
		s = typed
	case []byte:
		s = string(typed)
	default:
		return false
	}
	return strings.Contains(s, m.needle)
}

// abhpAlert builds a Suricata alert that clears every validation gate in
// TriggerCrowdSecBan. Each test passes its own source IP: the in-flight
// enforcement claim is keyed by agent+IP and lives in a package-level map, so
// distinct IPs keep the tests independent of each other's timing.
func abhpAlert(agentID, srcIP string) *SuricataAlertEvent {
	return &SuricataAlertEvent{
		AgentID:     agentID,
		AlertID:     "alert-" + srcIP,
		SrcIP:       srcIP,
		DestIP:      "10.0.0.1",
		Signature:   "ET CINS Active Threat Intelligence Poor Reputation IP",
		SignatureID: 2403320,
		Severity:    "high",
		Category:    "Misc Attack",
		Proto:       "TCP",
	}
}

// abhpMockDB builds an unordered regexp-matching sqlmock. Unordered because the
// enforcement reconciliation runs on its own goroutine and may interleave with
// the incidental writes (activity feed) the failure path performs.
func abhpMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mock.MatchExpectationsInOrder(false)
	return db, mock
}

// abhpExpectPendingInsert pins the INSERT that persists the decision and asserts
// the column carrying the whole point of this repair: is_active is FALSE. A ban
// is not active because the gateway decided to ban -- it is active when an agent
// says the rule is in the kernel.
//
// is_active is the 15th bind parameter of CreateDecision's INSERT.
func abhpExpectPendingInsert(mock sqlmock.Sqlmock, decisionID int64) {
	mock.ExpectQuery(`INSERT INTO crowdsec_decisions`).
		WithArgs(
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			false, // is_active -- NOT active until an agent confirms
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(decisionID, time.Now(), time.Now()))
}

// abhpWaitForExpectations polls until every mocked statement has run, because
// the reconciliation deliberately happens on a background goroutine.
func abhpWaitForExpectations(t *testing.T, mock sqlmock.Sqlmock, within time.Duration) {
	t.Helper()
	deadline := time.Now().Add(within)
	for {
		if err := mock.ExpectationsWereMet(); err == nil {
			return
		} else if time.Now().After(deadline) {
			t.Fatalf("the background enforcement did not reconcile the decision within %s: %v", within, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestAutoban_HotPath_DoesNotBlockOnStalledAgentWrite is the guard against
// repairing the silent failure by introducing an outage.
//
// The agent is connected over a real WebSocket, but its write path is STALLED:
// the test holds the connection's writeMutex, which is exactly what a slow,
// half-open or mid-restart agent does to the next writer. Any dispatch to this
// agent is stuck for the whole stall.
//
// If TriggerCrowdSecBan waited for the agent -- as a naive "just read the reply
// everywhere" fix would make it -- this call could not return until the stall
// cleared, and every subsequent Suricata alert would queue behind it. It must
// return in milliseconds anyway.
//
// And then, once the write goes through, the confirmation must STILL be read and
// the row promoted to active: non-blocking must not mean unverified.
func TestAutoban_HotPath_DoesNotBlockOnStalledAgentWrite(t *testing.T) {
	db, mock := abhpMockDB(t)
	getDB := func() *sql.DB { return db }

	gw := &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
		agents:         map[string]*AgentConnection{},
	}
	// A real WebSocket-backed agent that answers success once it is written to.
	ovrsConnectAgent(t, gw)
	agent := gw.agents[ovrsAgentID]

	const stall = 2 * time.Second
	agent.writeMutex.Lock()
	go func() {
		time.Sleep(stall)
		agent.writeMutex.Unlock()
	}()

	svc := NewSuricataAutoBanService(getDB, NewCrowdSecRepository(getDB), nil, gw)

	abhpExpectPendingInsert(mock, 4242)
	mock.ExpectExec(`UPDATE crowdsec_decisions\s+SET is_active = TRUE`).
		WithArgs(int64(4242), abhpJSONContaining{needle: banEnforcementStateActive}).
		WillReturnResult(sqlmock.NewResult(0, 1))

	start := time.Now()
	decisionID, err := svc.TriggerCrowdSecBan(context.Background(), abhpAlert(ovrsAgentID, "203.0.113.77"), "24h")
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("TriggerCrowdSecBan: %v", err)
	}
	if decisionID != 4242 {
		t.Errorf("want decision 4242, got %d", decisionID)
	}

	// The agent write is stalled for 2s. Half of that is a ceiling that cannot
	// be reached by accident, and fails loudly if anyone moves the agent wait
	// back onto the alert goroutine.
	if elapsed > stall/2 {
		t.Fatalf("the alert hot path blocked for %s on a stalled agent write: the ban dispatch must be asynchronous", elapsed)
	}

	// Non-blocking, but still verified: the reply is read on the background
	// goroutine and the row becomes active only then.
	abhpWaitForExpectations(t, mock, 15*time.Second)
}

// TestAutoban_AgentReportsFailure_IsNotRecordedAsActive: the agent was reached
// and said it could NOT apply the ban (no CrowdSec installed, cscli failed).
// The IP is not blocked, and the row must say so -- inactive, with the reason --
// so the failure is visible in the bans view and retried on the next alert.
//
// Only the is_active = FALSE update is mocked. The old lie used
// `SET is_active = TRUE`; that statement would not match this expectation, so
// the test fails if the promotion ever comes back.
func TestAutoban_AgentReportsFailure_IsNotRecordedAsActive(t *testing.T) {
	db, mock := abhpMockDB(t)
	getDB := func() *sql.DB { return db }

	gw := &Gateway{
		connectionPool: &ConnectionPoolManager{currentDB: db},
		agents:         map[string]*AgentConnection{},
	}
	ovrsConnectAgent(t, gw, map[string]interface{}{
		"success": false,
		"error":   "crowdsec is not installed on this agent",
	})

	svc := NewSuricataAutoBanService(getDB, NewCrowdSecRepository(getDB), nil, gw)

	abhpExpectPendingInsert(mock, 77)
	mock.ExpectExec(`UPDATE crowdsec_decisions\s+SET is_active = FALSE`).
		WithArgs(int64(77), abhpJSONContaining{needle: banEnforcementStateFailed}).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if _, err := svc.TriggerCrowdSecBan(context.Background(), abhpAlert(ovrsAgentID, "203.0.113.78"), "24h"); err != nil {
		t.Fatalf("TriggerCrowdSecBan: %v", err)
	}

	abhpWaitForExpectations(t, mock, 10*time.Second)
}

// TestAutoban_DispatchImpossible_IsNotRecordedAsActive: the ban could not even
// be handed to a transport. Same rule -- the row does not get to claim it is
// protecting anything.
func TestAutoban_DispatchImpossible_IsNotRecordedAsActive(t *testing.T) {
	db, mock := abhpMockDB(t)
	getDB := func() *sql.DB { return db }

	// No websocket hub at all: the ban physically cannot reach an agent.
	svc := NewSuricataAutoBanService(getDB, NewCrowdSecRepository(getDB), nil, nil)

	abhpExpectPendingInsert(mock, 99)
	mock.ExpectExec(`UPDATE crowdsec_decisions\s+SET is_active = FALSE`).
		WithArgs(int64(99), abhpJSONContaining{needle: banEnforcementStateFailed}).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if _, err := svc.TriggerCrowdSecBan(context.Background(), abhpAlert("agent-gone", "203.0.113.79"), "24h"); err != nil {
		t.Fatalf("TriggerCrowdSecBan: %v", err)
	}

	abhpWaitForExpectations(t, mock, 10*time.Second)
}
