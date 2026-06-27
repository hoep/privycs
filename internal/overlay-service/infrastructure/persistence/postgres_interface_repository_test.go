package persistence

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func TestPostgresInterfaceRepository_Exists(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresInterfaceRepository(db)

	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM wireguard_interfaces WHERE id = \$1\)`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	exists, err := repo.Exists(context.Background(), 7)
	if err != nil {
		t.Fatalf("Exists: %v", err)
	}
	if !exists {
		t.Fatalf("expected exists=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPostgresInterfaceRepository_ExistsError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresInterfaceRepository(db)

	mock.ExpectQuery(`SELECT EXISTS`).
		WithArgs(1).
		WillReturnError(errors.New("boom"))

	if _, err := repo.Exists(context.Background(), 1); err == nil {
		t.Fatalf("expected error")
	}
}

func TestPostgresInterfaceRepository_GetName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresInterfaceRepository(db)

	mock.ExpectQuery(`SELECT interface_name FROM wireguard_interfaces WHERE id = \$1`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("wg0"))

	name, err := repo.GetName(context.Background(), 3)
	if err != nil {
		t.Fatalf("GetName: %v", err)
	}
	if name != "wg0" {
		t.Fatalf("got %q, want wg0", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPostgresInterfaceRepository_GetNameNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresInterfaceRepository(db)

	mock.ExpectQuery(`SELECT interface_name FROM wireguard_interfaces`).
		WithArgs(99).
		WillReturnError(errors.New("query failed"))

	if _, err := repo.GetName(context.Background(), 99); err == nil {
		t.Fatalf("expected error")
	}
}

func TestPostgresInterfaceRepository_ListAll(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresInterfaceRepository(db)

	mock.ExpectQuery(`SELECT id FROM wireguard_interfaces ORDER BY id ASC`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2).AddRow(5))

	ids, err := repo.ListAll(context.Background())
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(ids) != 3 || ids[0] != 1 || ids[2] != 5 {
		t.Fatalf("unexpected ids: %v", ids)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPostgresInterfaceRepository_ListAllError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresInterfaceRepository(db)

	mock.ExpectQuery(`SELECT id FROM wireguard_interfaces`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.ListAll(context.Background()); err == nil {
		t.Fatalf("expected error")
	}
}
