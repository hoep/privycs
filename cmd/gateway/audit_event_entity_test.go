package main

// Tests for audit_event_entity.go -- 8 funcs that were at 0%%
// brought to 100%%. Pure-data helpers (no DB, no HTTP).
//
// The chain of builder methods (WithCommand/WithAgent/WithResource/...)
// is already covered by existing tests in audit_event_entity_test.go
// (NewAuditEvent + the builders that DON'T involve retention/lifecycle).
// This file fills the 8 remaining gaps: retention/lifecycle (WithRetention,
// IsExpired, IsArchived, IsDeleted), JSON round-trip (ToJSON,
// FromAuditJSON), and the enum-list helpers (ValidEventCategories,
// ValidEventSeverities).

import (
	"strings"
	"testing"
	"time"
)

// ============================================================================
// WithRetention + IsExpired -- expiry contract
// ============================================================================

// CONTRACT PIN: WithRetention sets RetentionUntil = CreatedAt + duration
// (NOT now + duration). This is critical because the same retention
// rule replayed at different times must produce the same expiry date,
// or back-dated event imports would set expiries in the wrong era.
func TestAuditEvent_WithRetention(t *testing.T) {
	t.Parallel()
	created := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	e := &AuditEvent{CreatedAt: created}
	got := e.WithRetention(48 * time.Hour)
	if got != e {
		t.Error("WithRetention should return the same receiver (chain pattern)")
	}
	want := created.Add(48 * time.Hour)
	if !e.RetentionUntil.Equal(want) {
		t.Errorf("RetentionUntil = %v, want %v (CreatedAt + 48h)", e.RetentionUntil, want)
	}
}

func TestAuditEvent_IsExpired(t *testing.T) {
	t.Parallel()
	// Past-retention event
	pastEvent := &AuditEvent{RetentionUntil: time.Now().Add(-1 * time.Hour)}
	if !pastEvent.IsExpired() {
		t.Error("past RetentionUntil must be IsExpired=true")
	}
	// Future-retention event
	futureEvent := &AuditEvent{RetentionUntil: time.Now().Add(time.Hour)}
	if futureEvent.IsExpired() {
		t.Error("future RetentionUntil must be IsExpired=false")
	}
}

// ============================================================================
// IsArchived + IsDeleted -- nil-pointer lifecycle flags
// ============================================================================

// CONTRACT PIN: lifecycle flags are nil-pointer-based, NOT zero-time-
// based. A nil ArchivedAt means 'not archived'; a non-nil zero-value
// time means 'archived (at the epoch)'. This distinction matters because
// SQL Scan of NULL into a *time.Time gives nil, while Scan into time.Time
// gives the zero time -- the underlying repository must use pointer
// destinations for these columns.
func TestAuditEvent_IsArchived(t *testing.T) {
	t.Parallel()
	notArchived := &AuditEvent{ArchivedAt: nil}
	if notArchived.IsArchived() {
		t.Error("nil ArchivedAt must report IsArchived=false")
	}
	archivedAtEpoch := time.Time{}
	archived := &AuditEvent{ArchivedAt: &archivedAtEpoch}
	if !archived.IsArchived() {
		t.Error("non-nil ArchivedAt (even at epoch) must report IsArchived=true")
	}
}

func TestAuditEvent_IsDeleted(t *testing.T) {
	t.Parallel()
	notDeleted := &AuditEvent{DeletedAt: nil}
	if notDeleted.IsDeleted() {
		t.Error("nil DeletedAt must report IsDeleted=false")
	}
	deletedAt := time.Now()
	deleted := &AuditEvent{DeletedAt: &deletedAt}
	if !deleted.IsDeleted() {
		t.Error("non-nil DeletedAt must report IsDeleted=true")
	}
}

// ============================================================================
// ToJSON + FromAuditJSON -- round-trip contract
// ============================================================================

func TestAuditEvent_JSON_RoundTrip(t *testing.T) {
	t.Parallel()
	original := &AuditEvent{
		EventType:     "login_success",
		EventCategory: EventCategoryAuthentication,
		Severity:      EventSeverityInfo,
		UserID:        "user-1",
		Username:      "alice",
		UserIP:        "10.0.0.1",
		UserAgent:     "test-client/1.0",
	}
	data, err := original.ToJSON()
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("ToJSON returned empty bytes")
	}

	parsed, err := FromAuditJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	// All round-trippable fields must match.
	if parsed.EventType != original.EventType {
		t.Errorf("EventType: %q vs %q", parsed.EventType, original.EventType)
	}
	if parsed.EventCategory != original.EventCategory {
		t.Errorf("EventCategory: %q vs %q", parsed.EventCategory, original.EventCategory)
	}
	if parsed.Severity != original.Severity {
		t.Errorf("Severity: %q vs %q", parsed.Severity, original.Severity)
	}
	if parsed.UserID != original.UserID || parsed.Username != original.Username {
		t.Errorf("user fields: %+v vs %+v", parsed, original)
	}
}

// CONTRACT PIN: FromAuditJSON wraps the unmarshal error with a
// descriptive prefix so log readers can grep for it. A regression
// that returned the raw json.SyntaxError would lose this context.
func TestFromAuditJSON_MalformedReturnsWrappedError(t *testing.T) {
	t.Parallel()
	_, err := FromAuditJSON([]byte("not-json"))
	if err == nil {
		t.Fatal("malformed JSON must return error")
	}
	// The error message MUST mention 'failed to parse audit event JSON'.
	if !strings.Contains(err.Error(), "failed to parse audit event JSON") {
		t.Errorf("error message lost wrapping prefix: %v", err)
	}
}

// ============================================================================
// ValidEventCategories / ValidEventSeverities -- enum list contracts
// ============================================================================

// CONTRACT PIN: ValidEventCategories returns EXACTLY 6 entries (the
// ones declared as EventCategory* constants). Adding a new category
// constant without updating this list (or vice versa) would create a
// drift between validation logic and the enum surface.
func TestValidEventCategories(t *testing.T) {
	t.Parallel()
	got := ValidEventCategories()
	want := []EventCategory{
		EventCategoryCommandExecution,
		EventCategoryAuthentication,
		EventCategoryAuthorization,
		EventCategoryConfigChange,
		EventCategorySystemEvent,
		EventCategorySecurityEvent,
	}
	if len(got) != len(want) {
		t.Errorf("len = %d want %d", len(got), len(want))
	}
	for i, w := range want {
		if i >= len(got) || got[i] != w {
			t.Errorf("[%d] = %q want %q", i, got[i], w)
		}
	}
	// Cross-check: every returned entry MUST pass IsValidEventCategory
	// (otherwise validation would reject our own enum).
	for _, c := range got {
		if !IsValidEventCategory(string(c)) {
			t.Errorf("IsValidEventCategory rejects own enum entry %q", c)
		}
	}
}

// CONTRACT PIN: ValidEventSeverities returns EXACTLY 5 entries
// (debug/info/warning/error/critical).
func TestValidEventSeverities(t *testing.T) {
	t.Parallel()
	got := ValidEventSeverities()
	want := []EventSeverity{
		EventSeverityDebug,
		EventSeverityInfo,
		EventSeverityWarning,
		EventSeverityError,
		EventSeverityCritical,
	}
	if len(got) != len(want) {
		t.Errorf("len = %d want %d", len(got), len(want))
	}
	for i, w := range want {
		if i >= len(got) || got[i] != w {
			t.Errorf("[%d] = %q want %q", i, got[i], w)
		}
	}
	// Cross-check round-trip.
	for _, s := range got {
		if !IsValidEventSeverity(string(s)) {
			t.Errorf("IsValidEventSeverity rejects own enum entry %q", s)
		}
	}
}
