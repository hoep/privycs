package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// A dns_only exit forwards DNS and nothing else. Auto-selection must NEVER bind one
// as a client's default route -- the client then resolves names and loads nothing,
// which presents as "the VPN is connected but no page opens" and looks like anything
// except a routing bug.
//
// This bit for real on 2026-07-13: agent-privycs-us had exactly ONE exit in country
// AT -- the DNS-only Homesite site-to-site tunnel. The geo policy orders by
// LOWEST LATENCY, and a local s2s tunnel beats every commercial exit, so it won every
// single time. The latency and round-robin selectors had always excluded dns_only; the
// geo variants had not. The intent was documented in three places and implemented in
// none of them.
//
// These tests pin the exclusion into the query text: sqlmock matches the SQL by
// regexp, so deleting the filter makes the expectation miss and the test fail.
func TestExitSelection_AutoSelectionQueriesExcludeDNSOnly(t *testing.T) {
	// Each entry: the query under test, and the call that issues it.
	tests := []struct {
		name string
		// The dns_only exclusion, as it must appear in the SQL.
		wantFilter string
		run        func(db *sql.DB)
	}{
		{
			name:       "WireGuard geo (by country) -- the one that bound the DNS exit",
			wantFilter: `COALESCE\(p\.dns_only, false\) = false`,
			run: func(db *sql.DB) {
				_ = NewWireGuardSQL(db).HealthyOverlayProviderPeerByCountryRow(
					context.Background(), "agent-privycs-us", "AT").Scan()
			},
		},
		{
			name:       "WireGuard latency / round-robin",
			wantFilter: `COALESCE\(p\.dns_only, false\) = false`,
			run: func(db *sql.DB) {
				rows, _ := NewWireGuardSQL(db).HealthyOverlayProviderPeerRows(
					context.Background(), "agent-privycs-us")
				if rows != nil {
					_ = rows.Close()
				}
			},
		},
		{
			name:       "OpenVPN geo (by country)",
			wantFilter: `COALESCE\(e\.dns_only, false\) = false`,
			run: func(db *sql.DB) {
				_ = NewOpenVPNSQL(db).HealthyOverlayExitByCountryRow(
					context.Background(), "agent-privycs-us", "AT").Scan()
			},
		},
		{
			name:       "OpenVPN healthy exits",
			wantFilter: `COALESCE\(e\.dns_only, false\) = false`,
			run: func(db *sql.DB) {
				rows, _ := NewOpenVPNSQL(db).HealthyOverlayExitsRows(
					context.Background(), "agent-privycs-us")
				if rows != nil {
					_ = rows.Close()
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			defer func() { _ = db.Close() }()

			// The expectation only matches if the exclusion is still in the SQL.
			mock.ExpectQuery(tt.wantFilter).WillReturnRows(sqlmock.NewRows([]string{"id"}))

			tt.run(db)

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("the dns_only exclusion is missing from this auto-selection query — "+
					"a DNS-only exit can be bound as a client's default route again: %v", err)
			}
		})
	}
}
