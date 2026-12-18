package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// Pins for the per-entry sync status. Before this, crowdsec_whitelist rows were
// created 'pending' and nothing ever promoted them after a confirmed sync, so the
// column showed 'pending' on whitelists that had long been in effect.

const markAgentID = "agent-mark-synced"

const promoteSQL = `UPDATE crowdsec_whitelist\s+SET sync_status = 'synced'`

func markGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}, mock
}

func expectSyncStatusUpsert(mock sqlmock.Sqlmock, status string) {
	now := time.Now()
	mock.ExpectQuery(`INSERT INTO crowdsec_whitelist_sync`).
		WithArgs(markAgentID, sqlmock.AnyArg(), status, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(1, now, now))
}

func mustMeet(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// plantPromotion registers the promoting UPDATE as the LAST expectation. An
// unexpected statement in sqlmock only returns an error that the code logs, so
// the negative tests plant it and then require it to be the one thing left unmet.
func plantPromotion(mock sqlmock.Sqlmock) {
	mock.ExpectExec(promoteSQL).WillReturnResult(sqlmock.NewResult(0, 1))
}

// mustNotPromote requires that everything BEFORE the planted UPDATE ran (so a
// mismatched status upsert cannot pass as "nothing promoted") and that the
// planted UPDATE itself did not. ExpectationsWereMet names the first unmet one.
func mustNotPromote(t *testing.T, mock sqlmock.Sqlmock) {
	t.Helper()
	err := mock.ExpectationsWereMet()
	if err == nil {
		t.Fatal("entries were promoted to 'synced' although this sync must not confirm them")
	}
	if !strings.Contains(err.Error(), "UPDATE crowdsec_whitelist") {
		t.Fatalf("an earlier expectation was not met: %v", err)
	}
}

func TestWhitelistSyncID_RoundTrip(t *testing.T) {
	sent := time.Unix(1_800_000_000, 123456789)
	got, ok := whitelistSyncDispatchTime(newWhitelistSyncID(sent))
	if !ok || !got.Equal(sent) {
		t.Fatalf("dispatch time = %v (ok=%v), want %v", got, ok, sent)
	}
}

// Agent-minted ids carry the AGENT's clock; trusting them as a cutoff could
// promote entries the agent never received.
func TestWhitelistSyncID_RejectsForeignAndMalformed(t *testing.T) {
	for _, id := range []string{"", "sync-1800000000000000000", "gw-", "gw-abc", "gw-0", "gw--5"} {
		if _, ok := whitelistSyncDispatchTime(id); ok {
			t.Errorf("sync_id %q accepted as a gateway dispatch time", id)
		}
	}
}

func TestWhitelistSyncResponse_AppliedPromotesEntriesUpToDispatch(t *testing.T) {
	gw, mock := markGateway(t)
	sent := time.Unix(1_800_000_000, 0)

	expectSyncStatusUpsert(mock, "synced")
	mock.ExpectExec(promoteSQL).
		WithArgs(markAgentID, sent).
		WillReturnResult(sqlmock.NewResult(0, 4))

	gw.handleWhitelistSyncResponse(&AgentConnection{ID: markAgentID}, GatewayMessage{
		Data: map[string]interface{}{
			"success":         true,
			"parser_loaded":   true,
			"entries_written": float64(4),
			"sync_id":         newWhitelistSyncID(sent),
		},
	})
	mustMeet(t, mock)
}

func TestWhitelistSyncResponse_AgentMintedIDPromotesNothing(t *testing.T) {
	gw, mock := markGateway(t)
	expectSyncStatusUpsert(mock, "synced")
	plantPromotion(mock)

	gw.handleWhitelistSyncResponse(&AgentConnection{ID: markAgentID}, GatewayMessage{
		Data: map[string]interface{}{
			"success":       true,
			"parser_loaded": true,
			"sync_id":       "sync-1800000000000000000",
		},
	})
	mustNotPromote(t, mock)
}

func TestWhitelistSyncResponse_FailedSyncPromotesNothing(t *testing.T) {
	gw, mock := markGateway(t)
	expectSyncStatusUpsert(mock, "failed")
	plantPromotion(mock)

	gw.handleWhitelistSyncResponse(&AgentConnection{ID: markAgentID}, GatewayMessage{
		Data: map[string]interface{}{
			"success":       true,
			"parser_loaded": false,
			"sync_id":       newWhitelistSyncID(time.Now()),
		},
	})
	mustNotPromote(t, mock)
}

func TestRecordLocalWhitelistSync_AppliedPromotes(t *testing.T) {
	gw, mock := markGateway(t)
	asOf := time.Unix(1_800_000_000, 0)

	expectSyncStatusUpsert(mock, "synced")
	mock.ExpectExec(promoteSQL).
		WithArgs(markAgentID, asOf).
		WillReturnResult(sqlmock.NewResult(0, 2))

	gw.recordLocalWhitelistSync(markAgentID, asOf, 2, nil, true)
	mustMeet(t, mock)
}

// A parser written without a CrowdSec reload is not in effect.
func TestRecordLocalWhitelistSync_NotReloadedIsFailed(t *testing.T) {
	gw, mock := markGateway(t)
	expectSyncStatusUpsert(mock, "failed")
	plantPromotion(mock)
	gw.recordLocalWhitelistSync(markAgentID, time.Now(), 2, nil, false)
	mustNotPromote(t, mock)
}

func TestRecordLocalWhitelistSync_WriteErrorIsFailed(t *testing.T) {
	gw, mock := markGateway(t)
	expectSyncStatusUpsert(mock, "failed")
	plantPromotion(mock)
	gw.recordLocalWhitelistSync(markAgentID, time.Now(), 0, errors.New("read-only file system"), false)
	mustNotPromote(t, mock)
}

func TestRecordLocalWhitelistSync_NilSafe(t *testing.T) {
	var gw *Gateway
	gw.recordLocalWhitelistSync(markAgentID, time.Now(), 0, nil, true)
	(&Gateway{}).recordLocalWhitelistSync(markAgentID, time.Now(), 0, nil, true)
}

func TestMarkWhitelistEntriesSynced_DBErrorIsLoggedNotFatal(t *testing.T) {
	gw, mock := markGateway(t)
	mock.ExpectExec(promoteSQL).WillReturnError(errors.New("boom"))
	gw.markWhitelistEntriesSynced(markAgentID, time.Now())
	mustMeet(t, mock)
}

// A site without CrowdSec: no "failed" sync status (that would raise the
// failure alarm on every reconnect) and no entry promoted to "synced".
func TestWhitelistSyncResponse_NoCrowdSecRecordsNothing(t *testing.T) {
	gw, mock := markGateway(t)
	expectSyncStatusUpsert(mock, "failed")
	plantPromotion(mock)

	gw.handleWhitelistSyncResponse(&AgentConnection{ID: markAgentID}, GatewayMessage{
		Data: map[string]interface{}{
			"success":            true,
			"parser_loaded":      false,
			"crowdsec_installed": false,
			"sync_id":            newWhitelistSyncID(time.Now()),
		},
	})
	err := mock.ExpectationsWereMet()
	if err == nil || !strings.Contains(err.Error(), "INSERT INTO crowdsec_whitelist_sync") {
		t.Fatalf("no sync status may be written for a site without CrowdSec: %v", err)
	}
}
