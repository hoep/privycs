package main

// Coverage tests for buildDLQWhereClauses / buildDLQOrderBy /
// buildDLQPagination (Phase F-204).
//
// These are pure SQL-fragment builders. Pin every conditional
// branch since they directly determine which rows the admin UI
// sees in the DLQ.

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// buildDLQWhereClauses
// ============================================================================

func TestBuildDLQWhereClauses_NilReturnsEmpty(t *testing.T) {
	t.Parallel()
	clauses, args := buildDLQWhereClauses(nil)
	if len(clauses) != 0 {
		t.Errorf("nil filter must yield 0 clauses, got %d", len(clauses))
	}
	if len(args) != 0 {
		t.Errorf("nil filter must yield 0 args, got %d", len(args))
	}
}

// CONTRACT PIN: each populated filter field emits one clause + one
// arg. The $N placeholder index increments by 1 per clause. Drift
// would silently bind args to the wrong placeholders.
func TestBuildDLQWhereClauses_EachFieldEmitsOneClause(t *testing.T) {
	t.Parallel()
	id := uuid.New()
	cmdID := uuid.New()
	minR := 0
	maxR := 10
	minP := 1
	maxP := 9
	now := time.Now()
	filter := &DLQFilter{
		ID:            &id,
		CommandID:     &cmdID,
		CommandType:   "vpn.connect",
		AgentID:       "a-1",
		UserID:        "u-1",
		Status:        "failed",
		MinRetryCount: &minR,
		MaxRetryCount: &maxR,
		CreatedAfter:  &now,
		CreatedBefore: &now,
		MinPriority:   &minP,
		MaxPriority:   &maxP,
	}
	clauses, args := buildDLQWhereClauses(filter)
	if len(clauses) != 12 {
		t.Errorf("want 12 clauses, got %d", len(clauses))
	}
	if len(args) != 12 {
		t.Errorf("want 12 args, got %d", len(args))
	}
	// Pin first 3 placeholders to verify ordering.
	for i, c := range clauses[:3] {
		want := "$" + string(rune('1'+i))
		if !strings.Contains(c, want) {
			t.Errorf("clause %d %q missing placeholder %s", i, c, want)
		}
	}
}

func TestBuildDLQWhereClauses_EmptyFilterNoClauses(t *testing.T) {
	t.Parallel()
	clauses, args := buildDLQWhereClauses(&DLQFilter{})
	if len(clauses) != 0 || len(args) != 0 {
		t.Errorf("empty filter must yield no clauses/args, got %d/%d",
			len(clauses), len(args))
	}
}

// ============================================================================
// buildDLQOrderBy
// ============================================================================

// CONTRACT PIN: nil filter or empty sort_by defaults to "ORDER BY
// priority DESC, created_at DESC". This is the operator-friendly
// default (highest-priority failures first).
func TestBuildDLQOrderBy_NilDefault(t *testing.T) {
	t.Parallel()
	got := buildDLQOrderBy(nil)
	if got != " ORDER BY priority DESC, created_at DESC" {
		t.Errorf("nil default wrong: %q", got)
	}
}

func TestBuildDLQOrderBy_EmptyDefault(t *testing.T) {
	t.Parallel()
	got := buildDLQOrderBy(&DLQFilter{})
	if got != " ORDER BY priority DESC, created_at DESC" {
		t.Errorf("empty default wrong: %q", got)
	}
}

// CONTRACT PIN: ASC/asc both produce ASC ordering. Any other
// SortOrder value silently becomes DESC.
func TestBuildDLQOrderBy_ASCAcceptedCaseInsensitive(t *testing.T) {
	t.Parallel()
	for _, order := range []string{"ASC", "asc"} {
		f := &DLQFilter{SortBy: "priority", SortOrder: order}
		got := buildDLQOrderBy(f)
		if !strings.HasSuffix(got, " ASC") {
			t.Errorf("order=%q: expected ASC, got %q", order, got)
		}
	}
}

// CONTRACT PIN: the sort column allow-list MUST reject anything
// not in the 9-column whitelist (mapping to "created_at" fallback).
// This is the only thing between user input and a SQL injection.
func TestBuildDLQOrderBy_UnknownColumnFallsBackToCreatedAt(t *testing.T) {
	t.Parallel()
	f := &DLQFilter{SortBy: "DROP TABLE users", SortOrder: "DESC"}
	got := buildDLQOrderBy(f)
	if !strings.Contains(got, "created_at") {
		t.Errorf("unknown column should fall back to created_at: %q", got)
	}
	if strings.Contains(got, "DROP TABLE") {
		t.Errorf("injection payload leaked into ORDER BY: %q", got)
	}
}

// CONTRACT PIN: every whitelisted column passes through.
func TestBuildDLQOrderBy_AllowlistedColumns(t *testing.T) {
	t.Parallel()
	cols := []string{
		"created_at", "updated_at", "command_type", "agent_id",
		"user_id", "status", "retry_count", "priority", "next_retry_at",
	}
	for _, col := range cols {
		f := &DLQFilter{SortBy: col, SortOrder: "DESC"}
		got := buildDLQOrderBy(f)
		if !strings.Contains(got, col) {
			t.Errorf("column %q should pass through, got %q", col, got)
		}
	}
}

// ============================================================================
// buildDLQPagination
// ============================================================================

func TestBuildDLQPagination_NilReturnsEmpty(t *testing.T) {
	t.Parallel()
	if got := buildDLQPagination(nil, 1); got != "" {
		t.Errorf("nil should yield empty, got %q", got)
	}
}

func TestBuildDLQPagination_LimitOnly(t *testing.T) {
	t.Parallel()
	got := buildDLQPagination(&DLQFilter{Limit: 100}, 1)
	if !strings.Contains(got, "LIMIT 100") {
		t.Errorf("LIMIT 100 missing: %q", got)
	}
	if strings.Contains(got, "OFFSET") {
		t.Errorf("OFFSET should not appear when Offset=0: %q", got)
	}
}

func TestBuildDLQPagination_OffsetOnly(t *testing.T) {
	t.Parallel()
	got := buildDLQPagination(&DLQFilter{Offset: 50}, 1)
	if !strings.Contains(got, "OFFSET 50") {
		t.Errorf("OFFSET 50 missing: %q", got)
	}
}

func TestBuildDLQPagination_Both(t *testing.T) {
	t.Parallel()
	got := buildDLQPagination(&DLQFilter{Limit: 100, Offset: 50}, 1)
	if !strings.Contains(got, "LIMIT 100") || !strings.Contains(got, "OFFSET 50") {
		t.Errorf("both LIMIT and OFFSET missing: %q", got)
	}
}
