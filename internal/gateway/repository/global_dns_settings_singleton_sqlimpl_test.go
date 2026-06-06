package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestGlobalDNSSettingsSQL_GetSettingsRow verifies the singleton read.
func TestGlobalDNSSettingsSQL_GetSettingsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT id, domain_suffix, domain_suffixes, internal_dns_records, coredns_port,.*FROM global_dns_settings\s+WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	var id int
	if err := NewGlobalDNSSettingsSQL(db).GetSettingsRow(context.Background()).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 1 {
		t.Errorf("got %d, want 1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestGlobalDNSSettingsSQL_UpsertSettings verifies the singleton upsert binds
// its seven values.
func TestGlobalDNSSettingsSQL_UpsertSettings(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)INSERT INTO global_dns_settings .*VALUES \(1, \$1, \$2, \$3, \$4, \$5, \$6, \$7\)\s+ON CONFLICT \(id\) DO UPDATE SET`).
		WithArgs("privycs.internal", []byte(`["privycs.internal"]`), []byte(`[]`), 5353, "single", true, []byte(`["1.1.1.1"]`)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewGlobalDNSSettingsSQL(db).UpsertSettings(context.Background(),
		"privycs.internal", []byte(`["privycs.internal"]`), []byte(`[]`), 5353, "single", true, []byte(`["1.1.1.1"]`))
	if err != nil {
		t.Fatalf("UpsertSettings: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
