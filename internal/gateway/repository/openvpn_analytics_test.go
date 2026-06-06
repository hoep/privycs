package repository

// Tests for OpenVPNAnalyticsRepository -- the first Phase F sqlmock pattern.
//
// Pattern: testutil.NewSQLMock(t) returns a *sql.DB + sqlmock.Sqlmock pair
// wired with QueryMatcherRegexp so we can write tolerant SQL patterns rather
// than mirror whitespace exactly. Each test:
//   1. Constructs the repository with the sqlmock-backed *sql.DB.
//   2. Declares expected queries via mock.ExpectQuery(<regex>).WithArgs(...).
//      WillReturnRows(...).
//   3. Calls the method under test.
//   4. Asserts the method's return value.
//   5. Calls mock.ExpectationsWereMet() to confirm all expectations fired.
//
// This file sets the precedent every subsequent Phase F repository test
// should follow. Keep tests narrow: one query path per test function.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func TestNewOpenVPNAnalyticsRepository(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)
	if r == nil || r.db == nil {
		t.Fatal("constructor returned nil or unwired db")
	}
}

// ===== GetInterfaceStats =====

func TestOpenVPNAnalyticsRepository_GetInterfaceStats_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)

	rows := sqlmock.NewRows([]string{
		"id", "interface_name", "total_clients", "active_clients",
		"revoked_clients", "total_bytes_in", "total_bytes_out",
	}).AddRow(7, "ovpn0", 12, 5, 1, int64(1024), int64(2048))

	mock.ExpectQuery(`SELECT\s+i\.id.*FROM openvpn_interfaces i\s+LEFT JOIN openvpn_clients c.*WHERE i\.id = \$1\s+GROUP BY`).
		WithArgs(7).
		WillReturnRows(rows)

	stats, err := r.GetInterfaceStats(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if stats.InterfaceID != 7 || stats.InterfaceName != "ovpn0" {
		t.Errorf("stats mismatch: %+v", stats)
	}
	if stats.TotalClients != 12 || stats.ActiveClients != 5 || stats.RevokedClients != 1 {
		t.Errorf("counters mismatch: %+v", stats)
	}
	if stats.TotalBytesIn != 1024 || stats.TotalBytesOut != 2048 {
		t.Errorf("bytes mismatch: %+v", stats)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestOpenVPNAnalyticsRepository_GetInterfaceStats_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)

	mock.ExpectQuery(`SELECT\s+i\.id.*FROM openvpn_interfaces`).
		WithArgs(99).
		WillReturnError(sql.ErrNoRows)

	_, err := r.GetInterfaceStats(context.Background(), 99)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "interface not found" {
		t.Errorf("err = %q, want 'interface not found'", err)
	}
}

func TestOpenVPNAnalyticsRepository_GetInterfaceStats_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)

	mock.ExpectQuery(`SELECT\s+i\.id.*FROM openvpn_interfaces`).
		WithArgs(7).
		WillReturnError(errors.New("connection lost"))

	_, err := r.GetInterfaceStats(context.Background(), 7)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ===== GetClientStats =====

func TestOpenVPNAnalyticsRepository_GetClientStats_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)

	lastConnected := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows([]string{"id", "client_name", "total_bytes_in", "total_bytes_out", "last_connected"}).
		AddRow(42, "alice", int64(5000), int64(3000), lastConnected)

	mock.ExpectQuery(`SELECT\s+id.*FROM openvpn_clients\s+WHERE id = \$1`).
		WithArgs(42).
		WillReturnRows(rows)

	stats, err := r.GetClientStats(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if stats.ClientID != 42 || stats.ClientName != "alice" {
		t.Errorf("mismatch: %+v", stats)
	}
	// Fields not tracked yet are zeroed per the production code's contract.
	if stats.ConnectionCount != 0 || stats.TotalUptime != 0 {
		t.Errorf("untracked fields should be zero: %+v", stats)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestOpenVPNAnalyticsRepository_GetClientStats_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)
	mock.ExpectQuery(`SELECT\s+id.*FROM openvpn_clients`).
		WithArgs(99).
		WillReturnError(sql.ErrNoRows)
	_, err := r.GetClientStats(context.Background(), 99)
	if err == nil || err.Error() != "client not found" {
		t.Errorf("err = %v, want 'client not found'", err)
	}
}

func TestOpenVPNAnalyticsRepository_GetClientStats_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)
	mock.ExpectQuery(`SELECT\s+id.*FROM openvpn_clients`).
		WithArgs(42).
		WillReturnError(errors.New("boom"))
	if _, err := r.GetClientStats(context.Background(), 42); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetTopClients =====

func TestOpenVPNAnalyticsRepository_GetTopClients_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows([]string{"id", "client_name", "total_bytes_in", "total_bytes_out", "last_connected"}).
		AddRow(1, "first", int64(1000), int64(2000), now).
		AddRow(2, "second", int64(500), int64(1000), now)
	mock.ExpectQuery(`FROM openvpn_clients\s+WHERE interface_id = \$1\s+ORDER BY.*LIMIT \$2`).
		WithArgs(7, 10).
		WillReturnRows(rows)

	clients, err := r.GetTopClients(context.Background(), 7, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(clients) != 2 {
		t.Fatalf("got %d, want 2", len(clients))
	}
	if clients[0].ClientID != 1 || clients[1].ClientID != 2 {
		t.Errorf("ordering wrong: %+v", clients)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestOpenVPNAnalyticsRepository_GetTopClients_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)
	mock.ExpectQuery(`FROM openvpn_clients\s+WHERE interface_id`).
		WithArgs(7, 10).
		WillReturnError(errors.New("query failed"))
	if _, err := r.GetTopClients(context.Background(), 7, 10); err == nil {
		t.Fatal("expected error")
	}
}

func TestOpenVPNAnalyticsRepository_GetTopClients_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)
	// Wrong column type to force Scan failure: int64 column receives a string.
	rows := sqlmock.NewRows([]string{"id", "client_name", "total_bytes_in", "total_bytes_out", "last_connected"}).
		AddRow(1, "x", "not-an-int", int64(0), time.Now())
	mock.ExpectQuery(`FROM openvpn_clients`).
		WithArgs(7, 10).
		WillReturnRows(rows)
	if _, err := r.GetTopClients(context.Background(), 7, 10); err == nil {
		t.Fatal("expected scan error")
	}
}

func TestOpenVPNAnalyticsRepository_GetTopClients_EmptyResult(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)
	rows := sqlmock.NewRows([]string{"id", "client_name", "total_bytes_in", "total_bytes_out", "last_connected"})
	mock.ExpectQuery(`FROM openvpn_clients`).
		WithArgs(7, 10).
		WillReturnRows(rows)
	got, err := r.GetTopClients(context.Background(), 7, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}
}

// ===== GetConnectionHistory (placeholder) =====

func TestOpenVPNAnalyticsRepository_GetConnectionHistory_Stub(t *testing.T) {
	t.Parallel()
	db, _ := testutil.NewSQLMock(t)
	r := NewOpenVPNAnalyticsRepository(db)
	// This method is a TODO placeholder; it returns an empty slice without
	// querying the DB. The test pins that contract.
	got, err := r.GetConnectionHistory(context.Background(), 7, 24)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("placeholder should return empty, got %v", got)
	}
}
