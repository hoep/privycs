package repository

import (
	"context"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
)

var errUndefinedColumn = &pq.Error{Code: "42703", Message: "column \"custom_post_up\" does not exist"}

func TestGetInterfaceCustomHooks(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	r := NewWireGuardSQL(db)

	mock.ExpectQuery(`custom_post_up`).WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c"}).AddRow("echo up", "", "echo down"))
	h, err := r.GetInterfaceCustomHooks(context.Background(), 7)
	if err != nil || h.PostUp != "echo up" || h.PostDown != "echo down" {
		t.Fatalf("got %+v, %v", h, err)
	}

	// Migration not applied yet: empty, no error.
	mock.ExpectQuery(`custom_post_up`).WillReturnError(errUndefinedColumn)
	if h, err := r.GetInterfaceCustomHooks(context.Background(), 7); err != nil || h != (WireGuardCustomHooks{}) {
		t.Fatalf("undefined column: got %+v, %v", h, err)
	}

	// Other errors are returned.
	mock.ExpectQuery(`custom_post_up`).WillReturnError(errors.New("boom"))
	if _, err := r.GetInterfaceCustomHooks(context.Background(), 7); err == nil {
		t.Fatal("expected error")
	}
}

func TestSetInterfaceCustomHooks(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	r := NewWireGuardSQL(db)
	h := WireGuardCustomHooks{PostUp: "echo up"}

	mock.ExpectExec(`SET custom_post_up`).WithArgs(7, "echo up", "", "").WillReturnResult(sqlmock.NewResult(0, 1))
	if ok, err := r.SetInterfaceCustomHooks(context.Background(), 7, h); !ok || err != nil {
		t.Fatalf("got %v, %v", ok, err)
	}
	mock.ExpectExec(`SET custom_post_up`).WillReturnError(errUndefinedColumn)
	if ok, err := r.SetInterfaceCustomHooks(context.Background(), 7, h); ok || err != nil {
		t.Fatalf("undefined column: got %v, %v", ok, err)
	}
	mock.ExpectExec(`SET custom_post_up`).WithArgs("agent-1", "wg0", "echo up", "", "").WillReturnResult(sqlmock.NewResult(0, 1))
	if ok, err := r.SetInterfaceCustomHooksByName(context.Background(), "agent-1", "wg0", h); !ok || err != nil {
		t.Fatalf("by name: got %v, %v", ok, err)
	}
	mock.ExpectExec(`SET custom_post_up`).WillReturnError(errUndefinedColumn)
	if ok, err := r.SetInterfaceCustomHooksByName(context.Background(), "agent-1", "wg0", h); ok || err != nil {
		t.Fatalf("by name undefined column: got %v, %v", ok, err)
	}
	mock.ExpectExec(`SET custom_post_up`).WillReturnError(errors.New("boom"))
	if _, err := r.SetInterfaceCustomHooksByName(context.Background(), "agent-1", "wg0", h); err == nil {
		t.Fatal("expected error")
	}
}

func TestSetInterfaceFwMarkTableByName(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	mock.ExpectExec(`SET fw_mark = \$3, routing_table = \$4`).WithArgs("agent-1", "wg0", 51, "auto").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetInterfaceFwMarkTableByName(context.Background(), "agent-1", "wg0", 51, ""); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestLatestPrimaryInterface(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()
	r := NewAgentMetricsAgentSpecificSQL(db)
	mock.ExpectQuery(`system_primary_interface`).WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"i"}).AddRow("ens18"))
	if got, err := r.LatestPrimaryInterface(context.Background(), "agent-1"); err != nil || got != "ens18" {
		t.Fatalf("got %q, %v", got, err)
	}
	mock.ExpectQuery(`system_primary_interface`).WillReturnRows(sqlmock.NewRows([]string{"i"}))
	if got, err := r.LatestPrimaryInterface(context.Background(), "agent-1"); err != nil || got != "" {
		t.Fatalf("no rows: got %q, %v", got, err)
	}
}
