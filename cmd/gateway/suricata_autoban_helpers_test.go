package main

// Unit tests for suricata_autoban_helpers.go.
//
// Coverage focus:
//   - shouldEmitBlockedThreat: pure per-IP rate-limit decision logic.
//   - CheckWhitelist: real single-IP / CIDR matching decision logic
//     (driven end-to-end via a sqlmock-backed whitelist repository).
//   - CheckExistingBan: active vs. inactive decision branching.
//   - broadcastAutoBanEvent / createLiveActivityEvent /
//     createBlockedThreatActivityEvent: nil-guard early-return paths
//     (the non-nil-gateway paths need a fully wired *Gateway and are
//     covered by integration tests, not unit-testable here).
//
// RecordAutoBan / UpdateAlertAutoBanStatus / GetSuricataConfig delegate
// straight to repository.NewSuricataAutoBanSQL queries with no branching
// decision logic of their own, so they are out of scope here (a sqlmock round
// trip would re-test the repository, not this file's logic).

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/testutil"
)

// whitelistColumns mirrors the SELECT in WhitelistRepository.GetActiveEntries.
var whitelistColumns = []string{
	"id", "agent_id", "ip_address", "cidr_notation", "whitelist_type",
	"reason", "created_by", "created_at", "updated_at", "is_active",
	"source", "sync_status",
}

// decisionColumns mirrors the SELECT in CrowdSecRepository.GetDecisionByIP.
var decisionColumns = []string{
	"id", "agent_id", "decision_id", "ip_address", "decision_type", "origin",
	"scenario", "scope", "value", "duration", "created_at", "expires_at",
	"deleted_at", "is_active", "reason", "metadata", "created_by", "updated_at", "cidr_range",
}

// newAutoBanServiceWithMock builds a SuricataAutoBanService whose whitelist and
// crowdsec repositories are backed by the same sqlmock DB. gateway is nil so the
// broadcast/activity paths take their nil-guarded early returns.
func newAutoBanServiceWithMock(t *testing.T) (*SuricataAutoBanService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	getDB := func() *sql.DB { return db }
	svc := NewSuricataAutoBanService(
		getDB,
		NewCrowdSecRepository(getDB),
		repository.NewWhitelistRepository(getDB),
		nil, // gateway: nil triggers early-return paths in broadcast helpers
	)
	return svc, mock
}

// whitelistRow appends a single active whitelist row with the given CIDR/IP
// notation. Only cidr_notation is load-bearing for CheckWhitelist matching;
// the remaining columns are filled with benign values.
func whitelistRow(rows *sqlmock.Rows, cidrNotation string) *sqlmock.Rows {
	now := time.Now()
	return rows.AddRow(
		int64(1), "agent-1", "10.0.0.1", cidrNotation, "manual",
		nil, nil, now, now, true,
		nil, nil,
	)
}

// ============================================================================
// shouldEmitBlockedThreat - PURE rate-limit decision logic
// ============================================================================

func TestSuricataShouldEmitBlockedThreat(t *testing.T) {
	svc := &SuricataAutoBanService{}

	t.Run("first emit for a fresh IP is allowed", func(t *testing.T) {
		ip := "203.0.113.10" // unique per subtest to avoid sync.Map cross-talk
		if !svc.shouldEmitBlockedThreat(ip) {
			t.Fatalf("first emit for fresh IP should be allowed")
		}
	})

	t.Run("immediate second emit is rate-limited", func(t *testing.T) {
		ip := "203.0.113.11"
		if !svc.shouldEmitBlockedThreat(ip) {
			t.Fatalf("first emit should be allowed")
		}
		if svc.shouldEmitBlockedThreat(ip) {
			t.Fatalf("second emit within the rate-limit window should be suppressed")
		}
	})

	t.Run("emit allowed again once the rate-limit window has elapsed", func(t *testing.T) {
		ip := "203.0.113.12"
		// Seed last-emit time older than the rate-limit window.
		blockedThreatLastEmit.Store(ip, time.Now().Add(-blockedThreatLastWindowExceeded()))
		if !svc.shouldEmitBlockedThreat(ip) {
			t.Fatalf("emit should be allowed after the rate-limit window elapsed")
		}
		// And the just-emitted timestamp now suppresses the very next call.
		if svc.shouldEmitBlockedThreat(ip) {
			t.Fatalf("emit immediately after a fresh emit should be suppressed")
		}
	})

	t.Run("corrupt stored value type is recovered and allows emit", func(t *testing.T) {
		ip := "203.0.113.13"
		blockedThreatLastEmit.Store(ip, "not-a-time") // wrong type on purpose
		if !svc.shouldEmitBlockedThreat(ip) {
			t.Fatalf("a non-time stored value should be treated as recoverable and allow emit")
		}
	})
}

// blockedThreatLastWindowExceeded returns a duration safely larger than the
// production rate-limit window so a seeded last-emit is considered stale.
func blockedThreatLastWindowExceeded() time.Duration {
	return blockedThreatRateLimit + time.Minute
}

// ============================================================================
// CheckWhitelist - single-IP / CIDR matching decision logic
// ============================================================================

func TestSuricataCheckWhitelist(t *testing.T) {
	t.Run("invalid target IP returns error", func(t *testing.T) {
		svc, mock := newAutoBanServiceWithMock(t)
		// GetActiveEntries is called before the IP parse, so expect the query.
		mock.ExpectQuery(`FROM crowdsec_whitelist`).
			WithArgs("agent-1").
			WillReturnRows(sqlmock.NewRows(whitelistColumns))

		ok, err := svc.CheckWhitelist(context.Background(), "agent-1", "not-an-ip")
		if err == nil {
			t.Fatalf("expected error for invalid IP, got nil")
		}
		if ok {
			t.Fatalf("invalid IP must not be reported as whitelisted")
		}
	})

	t.Run("repository error is propagated", func(t *testing.T) {
		svc, mock := newAutoBanServiceWithMock(t)
		mock.ExpectQuery(`FROM crowdsec_whitelist`).
			WithArgs("agent-1").
			WillReturnError(errors.New("boom"))

		ok, err := svc.CheckWhitelist(context.Background(), "agent-1", "192.0.2.5")
		if err == nil {
			t.Fatalf("expected propagated repo error, got nil")
		}
		if ok {
			t.Fatalf("error path must report not-whitelisted")
		}
	})

	t.Run("exact single-IP match returns true", func(t *testing.T) {
		svc, mock := newAutoBanServiceWithMock(t)
		rows := sqlmock.NewRows(whitelistColumns)
		whitelistRow(rows, "192.0.2.5") // bare IP, not CIDR
		mock.ExpectQuery(`FROM crowdsec_whitelist`).
			WithArgs("agent-1").
			WillReturnRows(rows)

		ok, err := svc.CheckWhitelist(context.Background(), "agent-1", "192.0.2.5")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !ok {
			t.Fatalf("exact single-IP whitelist entry should match")
		}
	})

	t.Run("CIDR subnet containing target returns true", func(t *testing.T) {
		svc, mock := newAutoBanServiceWithMock(t)
		rows := sqlmock.NewRows(whitelistColumns)
		whitelistRow(rows, "192.0.2.0/24")
		mock.ExpectQuery(`FROM crowdsec_whitelist`).
			WithArgs("agent-1").
			WillReturnRows(rows)

		ok, err := svc.CheckWhitelist(context.Background(), "agent-1", "192.0.2.77")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !ok {
			t.Fatalf("IP inside whitelisted CIDR should match")
		}
	})

	t.Run("CIDR not containing target returns false", func(t *testing.T) {
		svc, mock := newAutoBanServiceWithMock(t)
		rows := sqlmock.NewRows(whitelistColumns)
		whitelistRow(rows, "10.0.0.0/8")
		mock.ExpectQuery(`FROM crowdsec_whitelist`).
			WithArgs("agent-1").
			WillReturnRows(rows)

		ok, err := svc.CheckWhitelist(context.Background(), "agent-1", "192.0.2.5")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ok {
			t.Fatalf("IP outside whitelisted CIDR must not match")
		}
	})

	t.Run("single-IP entry that differs from target returns false", func(t *testing.T) {
		svc, mock := newAutoBanServiceWithMock(t)
		rows := sqlmock.NewRows(whitelistColumns)
		whitelistRow(rows, "198.51.100.9")
		mock.ExpectQuery(`FROM crowdsec_whitelist`).
			WithArgs("agent-1").
			WillReturnRows(rows)

		ok, err := svc.CheckWhitelist(context.Background(), "agent-1", "192.0.2.5")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ok {
			t.Fatalf("non-matching single IP must not match")
		}
	})

	t.Run("empty whitelist returns false", func(t *testing.T) {
		svc, mock := newAutoBanServiceWithMock(t)
		mock.ExpectQuery(`FROM crowdsec_whitelist`).
			WithArgs("agent-1").
			WillReturnRows(sqlmock.NewRows(whitelistColumns))

		ok, err := svc.CheckWhitelist(context.Background(), "agent-1", "192.0.2.5")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ok {
			t.Fatalf("empty whitelist must report not-whitelisted")
		}
	})
}

// ============================================================================
// CheckExistingBan - active / inactive decision branching
// ============================================================================

func TestSuricataCheckExistingBan(t *testing.T) {
	t.Run("invalid IP returns error", func(t *testing.T) {
		svc, _ := newAutoBanServiceWithMock(t)
		ok, err := svc.CheckExistingBan(context.Background(), "agent-1", "bad-ip")
		if err == nil {
			t.Fatalf("expected error for invalid IP")
		}
		if ok {
			t.Fatalf("invalid IP must not report an existing ban")
		}
	})

	t.Run("no decision row means no existing ban", func(t *testing.T) {
		svc, mock := newAutoBanServiceWithMock(t)
		mock.ExpectQuery(`FROM crowdsec_decisions`).
			WithArgs("agent-1", "192.0.2.5").
			WillReturnError(sql.ErrNoRows)

		ok, err := svc.CheckExistingBan(context.Background(), "agent-1", "192.0.2.5")
		if err != nil {
			t.Fatalf("ErrNoRows should map to (false,nil), got err=%v", err)
		}
		if ok {
			t.Fatalf("no decision should report no existing ban")
		}
	})

	t.Run("active decision means existing ban", func(t *testing.T) {
		svc, mock := newAutoBanServiceWithMock(t)
		now := time.Now()
		rows := sqlmock.NewRows(decisionColumns).AddRow(
			int64(42), "agent-1", nil, "192.0.2.5", "ban", "crowdsec",
			nil, nil, nil, nil, now, nil,
			nil, true, nil, nil, nil, nil, nil,
		)
		mock.ExpectQuery(`FROM crowdsec_decisions`).
			WithArgs("agent-1", "192.0.2.5").
			WillReturnRows(rows)

		ok, err := svc.CheckExistingBan(context.Background(), "agent-1", "192.0.2.5")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !ok {
			t.Fatalf("active decision must report an existing ban")
		}
	})

	t.Run("inactive decision means no existing ban", func(t *testing.T) {
		svc, mock := newAutoBanServiceWithMock(t)
		now := time.Now()
		rows := sqlmock.NewRows(decisionColumns).AddRow(
			int64(43), "agent-1", nil, "192.0.2.6", "ban", "crowdsec",
			nil, nil, nil, nil, now, nil,
			nil, false, nil, nil, nil, nil, nil, // is_active = false
		)
		mock.ExpectQuery(`FROM crowdsec_decisions`).
			WithArgs("agent-1", "192.0.2.6").
			WillReturnRows(rows)

		ok, err := svc.CheckExistingBan(context.Background(), "agent-1", "192.0.2.6")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ok {
			t.Fatalf("inactive decision must NOT report an existing ban")
		}
	})

	t.Run("query error is propagated", func(t *testing.T) {
		svc, mock := newAutoBanServiceWithMock(t)
		mock.ExpectQuery(`FROM crowdsec_decisions`).
			WithArgs("agent-1", "192.0.2.5").
			WillReturnError(errors.New("db down"))

		ok, err := svc.CheckExistingBan(context.Background(), "agent-1", "192.0.2.5")
		if err == nil {
			t.Fatalf("expected propagated query error")
		}
		if ok {
			t.Fatalf("error path must report no existing ban")
		}
	})
}

// ============================================================================
// Broadcast / activity helpers - nil-guard early returns (no panic, no DB)
// ============================================================================

func TestSuricataBroadcastHelpers_NilGatewayNoPanic(t *testing.T) {
	svc := &SuricataAutoBanService{gateway: nil}
	alert := &SuricataAlertEvent{
		AlertID:     "a-1",
		AgentID:     "agent-1",
		SrcIP:       "192.0.2.5",
		Severity:    "high",
		Signature:   "ET TEST",
		SignatureID: 2000001,
		Category:    "test",
	}

	// None of these may panic when gateway is nil; they must take early returns.
	svc.broadcastAutoBanEvent(alert, 7, "24h")
	svc.createLiveActivityEvent(alert, 7, "24h")
	svc.createBlockedThreatActivityEvent(alert)
}

func TestSuricataCreateBlockedThreatActivityEvent_NilAlert(t *testing.T) {
	svc := &SuricataAutoBanService{gateway: nil}
	// nil alert must early-return without dereferencing.
	svc.createBlockedThreatActivityEvent(nil)
}
