package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestGlobalDNSSettingsSQL_GetDomainSuffixesRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT domain_suffixes FROM global_dns_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"domain_suffixes"}).AddRow([]byte(`["a.vpn"]`)))

	var j []byte
	if err := NewGlobalDNSSettingsSQL(db).GetDomainSuffixesRow(context.Background()).Scan(&j); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestGlobalDNSSettingsSQL_GetDomainSuffixRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT domain_suffix FROM global_dns_settings WHERE id = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"domain_suffix"}).AddRow("a.vpn"))

	var s string
	if err := NewGlobalDNSSettingsSQL(db).GetDomainSuffixRow(context.Background()).Scan(&s); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if s != "a.vpn" {
		t.Errorf("s = %q", s)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
