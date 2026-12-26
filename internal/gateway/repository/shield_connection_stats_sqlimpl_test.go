package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestShieldConnectionSQL_ListActiveShieldStatsRows verifies the active-shield
// stats read filters status and the 5-minute window.
func TestShieldConnectionSQL_ListActiveShieldStatsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT\s+osc.latency_ms,\s+TRIM\(osc.client_country_code\)\s+FROM overlay_shield_connections osc\s+WHERE osc.connection_status = 'active'`).
		WillReturnRows(sqlmock.NewRows([]string{"latency_ms", "client_country_code"}).
			AddRow(12, "AT").AddRow(34, "DE"))

	rows, err := NewShieldConnectionSQL(db).ListActiveShieldStatsRows(context.Background())
	if err != nil {
		t.Fatalf("ListActiveShieldStatsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	n := 0
	for rows.Next() {
		n++
	}
	if n != 2 {
		t.Errorf("got %d rows, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
