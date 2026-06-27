package persistence

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/pkg/testutil"
)

func newValidConfigImport() *entities.ConfigImport {
	return &entities.ConfigImport{
		ID:            uuid.New(),
		InterfaceID:   5,
		ImportType:    entities.ImportFullInterface,
		ConfigContent: "[Interface]\nPrivateKey=abc",
		ParsedData:    map[string]interface{}{"k": "v"},
		ImportStatus:  entities.ImportPending,
		Warnings:      []string{},
		CreatedAt:     time.Now(),
	}
}

func configImportRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "interface_id", "import_type", "config_content", "parsed_data",
		"import_status", "error_message", "warnings",
		"provider_name", "country_code", "created_provider_id",
		"imported_by", "created_at",
	}).AddRow(
		uuid.New(), 5, "full_interface", "content", []byte(`{"k":"v"}`),
		"pending", nil, "{}",
		nil, nil, nil,
		nil, time.Now(),
	)
}

func TestConfigImportRepo_Create(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	mock.ExpectExec(`INSERT INTO interface_config_imports`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.Create(context.Background(), newValidConfigImport()); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigImportRepo_CreateError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	mock.ExpectExec(`INSERT INTO interface_config_imports`).
		WillReturnError(errors.New("boom"))

	if err := repo.Create(context.Background(), newValidConfigImport()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestConfigImportRepo_CreateValidationFails(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	ci := newValidConfigImport()
	ci.ConfigContent = "" // fails Validate
	if err := repo.Create(context.Background(), ci); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestConfigImportRepo_GetByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	id := uuid.New()
	mock.ExpectQuery(`FROM interface_config_imports\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(configImportRows())

	ci, err := repo.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if ci.ImportType != entities.ImportFullInterface {
		t.Fatalf("unexpected import type: %s", ci.ImportType)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigImportRepo_GetByIDNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	id := uuid.New()
	mock.ExpectQuery(`FROM interface_config_imports`).
		WithArgs(id).
		WillReturnError(errors.New("query error"))

	if _, err := repo.GetByID(context.Background(), id); err == nil {
		t.Fatalf("expected error")
	}
}

func TestConfigImportRepo_GetByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	mock.ExpectQuery(`FROM interface_config_imports\s+WHERE interface_id = \$1`).
		WithArgs(5, 10, 0).
		WillReturnRows(configImportRows())

	list, err := repo.GetByInterface(context.Background(), 5, 10, 0)
	if err != nil {
		t.Fatalf("GetByInterface: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 row, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigImportRepo_GetByStatus(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	mock.ExpectQuery(`WHERE import_status = \$1`).
		WithArgs("pending", 10, 0).
		WillReturnRows(configImportRows())

	list, err := repo.GetByStatus(context.Background(), entities.ImportPending, 10, 0)
	if err != nil {
		t.Fatalf("GetByStatus: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 row, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigImportRepo_GetByInterfaceQueryError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	mock.ExpectQuery(`FROM interface_config_imports`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.GetByInterface(context.Background(), 5, 10, 0); err == nil {
		t.Fatalf("expected error")
	}
}

func TestConfigImportRepo_UpdateStatus(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	id := uuid.New()
	msg := "oops"
	mock.ExpectExec(`UPDATE interface_config_imports SET`).
		WithArgs(id, "failed", &msg).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UpdateStatus(context.Background(), id, entities.ImportFailed, &msg); err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigImportRepo_UpdateStatusNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	id := uuid.New()
	mock.ExpectExec(`UPDATE interface_config_imports SET`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.UpdateStatus(context.Background(), id, entities.ImportSuccess, nil); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestConfigImportRepo_Update(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	mock.ExpectExec(`UPDATE interface_config_imports SET\s+import_type`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Update(context.Background(), newValidConfigImport()); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigImportRepo_UpdateNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	mock.ExpectExec(`UPDATE interface_config_imports SET`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Update(context.Background(), newValidConfigImport()); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestConfigImportRepo_CountByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM interface_config_imports WHERE interface_id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(4))

	n, err := repo.CountByInterface(context.Background(), 5)
	if err != nil {
		t.Fatalf("CountByInterface: %v", err)
	}
	if n != 4 {
		t.Fatalf("got %d, want 4", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigImportRepo_CountByStatus(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM interface_config_imports WHERE import_status = \$1`).
		WithArgs("success").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	n, err := repo.CountByStatus(context.Background(), entities.ImportSuccess)
	if err != nil {
		t.Fatalf("CountByStatus: %v", err)
	}
	if n != 2 {
		t.Fatalf("got %d, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestConfigImportRepo_CountByInterfaceError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresConfigImportRepository(db)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM interface_config_imports`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.CountByInterface(context.Background(), 5); err == nil {
		t.Fatalf("expected error")
	}
}
