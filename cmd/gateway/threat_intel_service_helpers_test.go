package main

// Coverage tests for pure/simple helpers in threat_intel_service.go
// (Phase F-178).
//
// Covers:
//   maskAPIKey               -- pure string masker
//   canQuery                 -- rate-limit check (lock-protected map read)
//   incrementRequestCount    -- bumps RequestsToday + spawns persist goroutine
//   ClearCache               -- empties in-memory map + DELETEs DB cache

import (
	"context"
	"database/sql"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// maskAPIKey
// ============================================================================

// CONTRACT PIN: keys 8 chars or shorter are fully masked. The
// public/private divide is 8 chars; shorter keys could be guessed
// if any chars leaked.
func TestMaskAPIKey_ShortKeyFullyMasked(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"", "abc", "12345678"} {
		got := maskAPIKey(key)
		if got != "********" {
			t.Errorf("key=%q: got %q want ********", key, got)
		}
	}
}

// CONTRACT PIN: longer keys show first 4 and last 4 chars only.
// This is the canonical display format the admin UI relies on.
func TestMaskAPIKey_LongKeyShowsFourFourFour(t *testing.T) {
	t.Parallel()
	got := maskAPIKey("ABCD1234567890XYZW")
	if !strings.HasPrefix(got, "ABCD") {
		t.Errorf("missing 4-char prefix, got %q", got)
	}
	if !strings.HasSuffix(got, "XYZW") {
		t.Errorf("missing 4-char suffix, got %q", got)
	}
	if len(got) != len("ABCD1234567890XYZW") {
		t.Errorf("length changed: got %d want %d", len(got), len("ABCD1234567890XYZW"))
	}
	// middle must be all *
	middle := got[4 : len(got)-4]
	for _, c := range middle {
		if c != '*' {
			t.Errorf("middle must be all *, got %q", middle)
			break
		}
	}
}

// ============================================================================
// canQuery -- rate-limit gate
// ============================================================================

// CONTRACT PIN: a service not present in the rateLimits map is
// allowed (defaults to "no limit"). The fresh-service path.
func TestCanQuery_UnknownServiceAllowed(t *testing.T) {
	t.Parallel()
	s := &ThreatIntelService{
		rateLimits: map[string]*ThreatIntelRateLimit{},
	}
	if !s.canQuery("brand-new") {
		t.Error("unknown service must default to allowed")
	}
}

// CONTRACT PIN: under-limit returns true, at-or-over-limit returns false.
func TestCanQuery_UnderLimitAllowed(t *testing.T) {
	t.Parallel()
	s := &ThreatIntelService{
		rateLimits: map[string]*ThreatIntelRateLimit{
			"x": {
				ServiceName:   "x",
				DailyLimit:    1000,
				RequestsToday: 500,
				ResetAt:       time.Now().Add(time.Hour),
			},
		},
	}
	if !s.canQuery("x") {
		t.Error("under-limit must allow")
	}
}

func TestCanQuery_AtLimitDenied(t *testing.T) {
	t.Parallel()
	s := &ThreatIntelService{
		rateLimits: map[string]*ThreatIntelRateLimit{
			"x": {
				ServiceName:   "x",
				DailyLimit:    100,
				RequestsToday: 100,
				ResetAt:       time.Now().Add(time.Hour),
			},
		},
	}
	if s.canQuery("x") {
		t.Error("at-limit must deny")
	}
}

// CONTRACT PIN: past the reset time, the counter rolls over to 0
// and queries are allowed again. This is the daily-budget reset
// path; missing it would silently lock the service out for >24h.
func TestCanQuery_PastResetTimeRollsOver(t *testing.T) {
	t.Parallel()
	s := &ThreatIntelService{
		rateLimits: map[string]*ThreatIntelRateLimit{
			"x": {
				ServiceName:   "x",
				DailyLimit:    100,
				RequestsToday: 100, // at limit
				ResetAt:       time.Now().Add(-time.Hour),
			},
		},
	}
	if !s.canQuery("x") {
		t.Error("past reset time must allow (rollover)")
	}
}

// ============================================================================
// incrementRequestCount
// ============================================================================

// CONTRACT PIN: incrementing a known service bumps RequestsToday
// by 1 and updates LastRequestAt/UpdatedAt. A nil DB callback
// makes the goroutine no-op (persistRateLimit early-returns).
func TestIncrementRequestCount_KnownServiceBumpsCounter(t *testing.T) {
	t.Parallel()
	s := &ThreatIntelService{
		getDB: func() *sql.DB { return nil }, // persistRateLimit no-ops
		rateLimits: map[string]*ThreatIntelRateLimit{
			"x": {ServiceName: "x", RequestsToday: 5},
		},
	}
	s.incrementRequestCount("x")
	// Verify the bump.
	if s.rateLimits["x"].RequestsToday != 6 {
		t.Errorf("RequestsToday: got %d want 6", s.rateLimits["x"].RequestsToday)
	}
	if s.rateLimits["x"].LastRequestAt == nil {
		t.Error("LastRequestAt must be set")
	}
	// Allow the background persist goroutine to spin down.
	time.Sleep(20 * time.Millisecond)
}

// CONTRACT PIN: incrementing an unknown service is a silent no-op.
// Otherwise a typo in the service name would write a phantom
// rate-limit entry to the map.
func TestIncrementRequestCount_UnknownServiceNoOp(t *testing.T) {
	t.Parallel()
	s := &ThreatIntelService{
		getDB:      func() *sql.DB { return nil },
		rateLimits: map[string]*ThreatIntelRateLimit{},
	}
	s.incrementRequestCount("unknown")
	if len(s.rateLimits) != 0 {
		t.Errorf("must not create phantom entry, got %v", s.rateLimits)
	}
}

// ============================================================================
// persistRateLimit -- nil-DB branch
// ============================================================================

// CONTRACT PIN: with a nil getDB callback, persistRateLimit silently
// returns. This is the bootstrap path before DB is ready.
func TestPersistRateLimit_NilDBNoOp(t *testing.T) {
	t.Parallel()
	s := &ThreatIntelService{
		getDB: func() *sql.DB { return nil },
	}
	// Must not panic.
	s.persistRateLimit(&ThreatIntelRateLimit{ServiceName: "x"})
}

// ============================================================================
// ClearCache
// ============================================================================

func TestClearCache_NilDBClearsInMemoryOnly(t *testing.T) {
	t.Parallel()
	s := &ThreatIntelService{
		getDB:      func() *sql.DB { return nil },
		cache:      map[string]*ThreatIntelResult{"1.1.1.1": {}},
		cacheMutex: sync.RWMutex{},
	}
	if err := s.ClearCache(context.Background()); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(s.cache) != 0 {
		t.Errorf("in-memory cache not cleared: %v", s.cache)
	}
}

func TestClearCache_WithDB(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	s := &ThreatIntelService{
		getDB:      func() *sql.DB { return db },
		cache:      map[string]*ThreatIntelResult{},
		cacheMutex: sync.RWMutex{},
	}
	mock.ExpectExec("DELETE FROM threat_intel_cache").
		WillReturnResult(sqlmock.NewResult(0, 10))
	if err := s.ClearCache(context.Background()); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
