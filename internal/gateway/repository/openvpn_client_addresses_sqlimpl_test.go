package repository

import (
	"context"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestListClientAddresses(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	r, ctx := NewOpenVPNSQL(db), context.Background()
	cols := []string{"id", "client_name", "v4", "v6"}

	mock.ExpectQuery(`FROM openvpn_clients WHERE interface_id`).WithArgs(7).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(1, "anna", "10.8.0.2", "").AddRow(2, "pool", "", ""))
	got, err := r.ListClientAddresses(ctx, 7)
	if err != nil || len(got) != 2 || got[0] != (OpenVPNClientAddress{ID: 1, Name: "anna", IPv4: "10.8.0.2"}) {
		t.Errorf("got %+v, %v", got, err)
	}

	mock.ExpectQuery(`FROM openvpn_clients`).WillReturnError(errors.New("boom"))
	if _, err := r.ListClientAddresses(ctx, 7); err == nil {
		t.Error("a failed query must be reported")
	}
	mock.ExpectQuery(`FROM openvpn_clients`).WillReturnRows(sqlmock.NewRows(cols).AddRow("x", "anna", "", ""))
	if _, err := r.ListClientAddresses(ctx, 7); err == nil {
		t.Error("an unreadable row must be reported")
	}
}

func TestMoveClientAddresses(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	r, ctx := NewOpenVPNSQL(db), context.Background()
	moves := []OpenVPNClientAddress{{ID: 1, Name: "anna", IPv4: "10.9.0.2"}, {ID: 2, Name: "bert", IPv4: "10.9.0.3"}}

	if err := r.MoveClientAddresses(ctx, nil); err != nil {
		t.Errorf("nothing to move: %v", err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE openvpn_clients`).WithArgs(1, "10.9.0.2", "").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE openvpn_clients`).WithArgs(2, "10.9.0.3", "").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := r.MoveClientAddresses(ctx, moves); err != nil {
		t.Error(err)
	}

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE openvpn_clients`).WillReturnError(errors.New("duplicate address"))
	mock.ExpectRollback()
	if err := r.MoveClientAddresses(ctx, moves); err == nil {
		t.Error("a failed move must be reported")
	}

	mock.ExpectBegin().WillReturnError(errors.New("no connection"))
	if err := r.MoveClientAddresses(ctx, moves); err == nil {
		t.Error("a missing transaction must be reported")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
