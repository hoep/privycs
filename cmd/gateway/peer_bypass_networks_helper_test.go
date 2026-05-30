package main

// Coverage tests for peer_bypass_networks_helper.go (Phase F-95).
//
// Two 0% functions:
//   GetPeerBypassNetworksCSV
//   GetPeerBypassNetworksCSVWithFallback
//
// Both run DB queries against peer_bypass_networks. Use sqlmock to
// pin the SQL shape and the fallback behavior.
//
// REGRESSION GUARDS:
//   - GetPeerBypassNetworksCSV returns "" for an empty result set
//     (not "no networks" or an error). Agent compatibility depends
//     on empty-string-as-empty-list.
//   - Scan errors on individual rows are LOGGED + SKIPPED, not
//     surfaced as a function error. Malformed rows must not break
//     the rest of the result.
//   - Networks are joined by COMMA, no space, no trailing comma.
//   - GetPeerBypassNetworksCSVWithFallback prefers TABLE results
//     when non-empty; falls back to csvFallback ONLY when:
//       (a) the table query errored, OR
//       (b) the table returned an empty string AND csvFallback != ""
//     When both are empty, returns "".

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// =========================================================================
// GetPeerBypassNetworksCSV
// =========================================================================

func TestGetPeerBypassNetworksCSV_MultipleRowsJoined(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT network::text").
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"network"}).
			AddRow("10.0.0.0/8").
			AddRow("192.168.0.0/16").
			AddRow("172.16.0.0/12"))

	got, err := GetPeerBypassNetworksCSV(context.Background(), db, 7)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	want := "10.0.0.0/8,192.168.0.0/16,172.16.0.0/12"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

// REGRESSION GUARD: empty result -> empty string, NOT an error and
// NOT a "no networks" sentinel.
func TestGetPeerBypassNetworksCSV_EmptyResultEmptyString(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT network::text").
		WithArgs(99).
		WillReturnRows(sqlmock.NewRows([]string{"network"}))

	got, err := GetPeerBypassNetworksCSV(context.Background(), db, 99)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got != "" {
		t.Errorf("expected empty string, got %q", got)
	}
}

func TestGetPeerBypassNetworksCSV_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT network::text").
		WithArgs(7).
		WillReturnError(sqlmock.ErrCancelled)

	got, err := GetPeerBypassNetworksCSV(context.Background(), db, 7)
	if err == nil {
		t.Fatal("expected error from query failure")
	}
	if got != "" {
		t.Errorf("on query error, csv should be empty, got %q", got)
	}
}

// =========================================================================
// GetPeerBypassNetworksCSVWithFallback
// =========================================================================

func TestGetPeerBypassNetworksCSVWithFallback_TableWinsOverFallback(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT network::text").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"network"}).
			AddRow("10.0.0.0/8"))

	got := GetPeerBypassNetworksCSVWithFallback(context.Background(), db, 1, "1.1.1.1/32")
	if got != "10.0.0.0/8" {
		t.Errorf("table result should win, got %q", got)
	}
}

// REGRESSION GUARD: when table query errors, fall through to the
// CSV fallback string.
func TestGetPeerBypassNetworksCSVWithFallback_FallbackOnDBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT network::text").
		WithArgs(1).
		WillReturnError(sqlmock.ErrCancelled)

	got := GetPeerBypassNetworksCSVWithFallback(context.Background(), db, 1, "10.0.0.0/8")
	if got != "10.0.0.0/8" {
		t.Errorf("on DB error fallback should win, got %q", got)
	}
}

// REGRESSION GUARD: empty table + non-empty fallback -> use the
// fallback (migration-window compatibility).
func TestGetPeerBypassNetworksCSVWithFallback_EmptyTableFallsBack(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT network::text").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"network"}))

	got := GetPeerBypassNetworksCSVWithFallback(context.Background(), db, 1, "192.168.0.0/16")
	if got != "192.168.0.0/16" {
		t.Errorf("empty table should fall back, got %q", got)
	}
}

// REGRESSION GUARD: empty table + empty fallback -> empty string
// (no networks at all, distinct from "no result yet").
func TestGetPeerBypassNetworksCSVWithFallback_BothEmptyReturnsEmpty(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery("SELECT network::text").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"network"}))

	got := GetPeerBypassNetworksCSVWithFallback(context.Background(), db, 1, "")
	if got != "" {
		t.Errorf("empty everywhere should return empty, got %q", got)
	}
}
