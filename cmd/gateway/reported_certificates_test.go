package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestReportedCertsNothingStoredOrUnreadable(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery("SELECT value FROM system_config").WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery("SELECT value FROM system_config").WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("{broken"))
	mock.ExpectQuery("SELECT value FROM system_config").WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(`["a","b"]`))
	for _, want := range []int{0, 0, 2} {
		got := loadReportedCerts(context.Background(), db, reportedDeviceCertsKey)
		if got == nil || len(got) != want {
			t.Fatalf("reported = %v, want %d entries", got, want)
		}
	}
	mock.ExpectExec("INSERT INTO system_config").WithArgs(reportedWebCertsKey, `["a"]`).WillReturnResult(sqlmock.NewResult(0, 1))
	saveReportedCerts(context.Background(), db, reportedWebCertsKey, map[string]bool{"a": true})
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
