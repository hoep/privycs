package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSSLHealthSQL_ListActiveCertsRows verifies the active-cert sweep filters
// is_active and certificate_path.
func TestSSLHealthSQL_ListActiveCertsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT domain, updated_at\s+FROM ssl_configurations\s+WHERE is_active = true\s+AND certificate_path IS NOT NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"domain", "updated_at"}).
			AddRow("a.example", time.Unix(1_700_000_000, 0)))

	rows, err := NewSSLHealthSQL(db).ListActiveCertsRows(context.Background())
	if err != nil {
		t.Fatalf("ListActiveCertsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
