package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestServerSettingsSQL_GeoMaxMindCredentials(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewServerSettingsSQL(db)
	ctx := context.Background()

	mock.ExpectQuery(`COALESCE\(geo_maxmind_account_id, ''\), COALESCE\(geo_maxmind_license_key_encrypted, ''\)`).
		WillReturnRows(sqlmock.NewRows([]string{"a", "k"}).AddRow("123", "cipher"))
	var a, k string
	if err := repo.GetGeoMaxMindCredentialsRow(ctx).Scan(&a, &k); err != nil || a != "123" || k != "cipher" {
		t.Fatalf("read: %q %q %v", a, k, err)
	}

	// nil key keeps the stored one: only the account ID is written.
	mock.ExpectExec(`SET geo_maxmind_account_id = \$1 WHERE id = 1`).WithArgs("123").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.SetGeoMaxMindCredentials(ctx, "123", nil); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec(`geo_maxmind_license_key_encrypted = \$2`).WithArgs("123", "new").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.SetGeoMaxMindCredentials(ctx, "123", "new"); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec(`UPDATE server_settings`).WillReturnResult(sqlmock.NewResult(0, 0))
	if err := repo.SetGeoMaxMindCredentials(ctx, "1", nil); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing row: %v", err)
	}
	mock.ExpectExec(`UPDATE server_settings`).WillReturnError(errors.New("db down"))
	if err := repo.SetGeoMaxMindCredentials(ctx, "1", "x"); err == nil {
		t.Fatal("want error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
