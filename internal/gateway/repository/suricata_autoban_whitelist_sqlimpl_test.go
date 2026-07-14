package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSuricataAutoBanSQL_CountWhitelistMatches verifies the whitelist check
// binds the IP into both predicates.
func TestSuricataAutoBanSQL_CountWhitelistMatches(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM crowdsec_whitelist\s+WHERE ip_address = \$1::inet\s+OR \(cidr_notation IS NOT NULL AND btrim\(cidr_notation\) <> '' AND \$1::inet <<= cidr_notation::cidr\)`).
		WithArgs("10.0.0.5").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	got, err := NewSuricataAutoBanSQL(db).CountWhitelistMatches(context.Background(), "10.0.0.5")
	if err != nil {
		t.Fatalf("CountWhitelistMatches: %v", err)
	}
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
