package main

import (
	"context"
	"database/sql"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestExitIdentityBlocked(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT COALESCE\(catalog_status, ''\)`).WithArgs("EXIT-A", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("identity_mismatch"))
	mock.ExpectQuery(`SELECT COALESCE\(catalog_status, ''\)`).WithArgs("EXIT-B", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"s"}).AddRow("exit_ip_listed"))
	mock.ExpectQuery(`SELECT COALESCE\(catalog_status, ''\)`).WithArgs("EXIT-C", "agent-1").
		WillReturnError(sql.ErrNoRows)
	ctx := context.Background()
	if !exitIdentityBlocked(ctx, db, "agent-1", "EXIT-A") {
		t.Error("identity mismatch must block")
	}
	if exitIdentityBlocked(ctx, db, "agent-1", "EXIT-B") {
		t.Error("a blocklisted egress address still carries traffic via the provider: not blocked")
	}
	if exitIdentityBlocked(ctx, db, "agent-1", "EXIT-C") || exitIdentityBlocked(ctx, nil, "agent-1", "EXIT-C") {
		t.Error("unknown status / no db: not blocked")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
