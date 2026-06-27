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

func newValidEndpointHistory() *entities.EndpointHistory {
	return &entities.EndpointHistory{
		ID:          uuid.New(),
		InterfaceID: 4,
		EventType:   entities.EventActivated,
		TriggerType: entities.TriggerManual,
		CreatedAt:   time.Now(),
		Metadata:    map[string]interface{}{"x": 1},
	}
}

func endpointHistoryRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "interface_id", "provider_id",
		"event_type", "trigger_type",
		"provider_name", "country_code", "endpoint", "latency_ms",
		"activated_at", "deactivated_at", "created_at", "metadata",
	}).AddRow(
		uuid.New(), 4, nil,
		"activated", "manual",
		nil, nil, nil, nil,
		nil, nil, time.Now(), []byte(`{"x":1}`),
	)
}

func TestEndpointHistoryRepo_Create(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	mock.ExpectExec(`INSERT INTO overlay_endpoint_history`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.Create(context.Background(), newValidEndpointHistory()); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestEndpointHistoryRepo_CreateError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	mock.ExpectExec(`INSERT INTO overlay_endpoint_history`).
		WillReturnError(errors.New("boom"))

	if err := repo.Create(context.Background(), newValidEndpointHistory()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestEndpointHistoryRepo_CreateValidationFails(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	h := newValidEndpointHistory()
	h.InterfaceID = 0 // fails Validate
	if err := repo.Create(context.Background(), h); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestEndpointHistoryRepo_GetByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	mock.ExpectQuery(`FROM overlay_endpoint_history\s+WHERE interface_id = \$1`).
		WithArgs(4, 10, 0).
		WillReturnRows(endpointHistoryRows())

	list, err := repo.GetByInterface(context.Background(), 4, 10, 0)
	if err != nil {
		t.Fatalf("GetByInterface: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestEndpointHistoryRepo_GetByProvider(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`WHERE provider_id = \$1`).
		WithArgs(pid, 5, 0).
		WillReturnRows(endpointHistoryRows())

	list, err := repo.GetByProvider(context.Background(), pid, 5, 0)
	if err != nil {
		t.Fatalf("GetByProvider: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestEndpointHistoryRepo_GetRecent(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	mock.ExpectQuery(`FROM overlay_endpoint_history\s+ORDER BY created_at DESC\s+LIMIT \$1 OFFSET \$2`).
		WithArgs(10, 0).
		WillReturnRows(endpointHistoryRows())

	list, err := repo.GetRecent(context.Background(), 10, 0)
	if err != nil {
		t.Fatalf("GetRecent: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestEndpointHistoryRepo_GetByInterfaceQueryError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	mock.ExpectQuery(`FROM overlay_endpoint_history`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.GetByInterface(context.Background(), 4, 10, 0); err == nil {
		t.Fatalf("expected error")
	}
}

func TestEndpointHistoryRepo_CountByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM overlay_endpoint_history WHERE interface_id = \$1`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(7))

	n, err := repo.CountByInterface(context.Background(), 4)
	if err != nil {
		t.Fatalf("CountByInterface: %v", err)
	}
	if n != 7 {
		t.Fatalf("got %d, want 7", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestEndpointHistoryRepo_CountByProvider(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM overlay_endpoint_history WHERE provider_id = \$1`).
		WithArgs(pid).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	n, err := repo.CountByProvider(context.Background(), pid)
	if err != nil {
		t.Fatalf("CountByProvider: %v", err)
	}
	if n != 2 {
		t.Fatalf("got %d, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestEndpointHistoryRepo_GetCurrentActiveProvider(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	mock.ExpectQuery(`WHERE interface_id = \$1\s+AND event_type = 'activated'`).
		WithArgs(4).
		WillReturnRows(endpointHistoryRows())

	h, err := repo.GetCurrentActiveProvider(context.Background(), 4)
	if err != nil {
		t.Fatalf("GetCurrentActiveProvider: %v", err)
	}
	if h == nil || h.EventType != entities.EventActivated {
		t.Fatalf("unexpected entry: %+v", h)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestEndpointHistoryRepo_GetCurrentActiveProviderError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	mock.ExpectQuery(`WHERE interface_id = \$1\s+AND event_type = 'activated'`).
		WithArgs(4).
		WillReturnError(errors.New("boom"))

	if _, err := repo.GetCurrentActiveProvider(context.Background(), 4); err == nil {
		t.Fatalf("expected error")
	}
}
