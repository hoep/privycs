package persistence

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/hoep/privycs/pkg/testutil"
)

func newValidRoutingPolicy() *entities.RoutingPolicy {
	return &entities.RoutingPolicy{
		ID:                          uuid.New(),
		InterfaceID:                 9,
		SelectionStrategy:           value_objects.Manual,
		PreferredCountries:          []string{"DE"},
		ExcludeCountries:            []string{},
		EnableRotation:              false,
		RotationIntervalMinutes:     60,
		FallbackEnabled:             true,
		MaxAcceptableLatencyMs:      300,
		LatencyCheckIntervalMinutes: 5,
		CreatedAt:                   time.Now(),
		UpdatedAt:                   time.Now(),
	}
}

func routingPolicyRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "interface_id", "selection_strategy",
		"preferred_countries", "exclude_countries",
		"enable_rotation", "rotation_interval_minutes", "last_rotation",
		"fallback_provider_id", "fallback_enabled",
		"max_acceptable_latency_ms", "latency_check_interval_minutes",
		"created_at", "updated_at",
	}).AddRow(
		uuid.New(), 9, "manual",
		"{DE}", "{}",
		false, 60, nil,
		nil, true,
		300, 5,
		time.Now(), time.Now(),
	)
}

func TestRoutingPolicyRepo_Create(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	mock.ExpectExec(`INSERT INTO overlay_routing_policies`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.Create(context.Background(), newValidRoutingPolicy()); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestRoutingPolicyRepo_CreateError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	mock.ExpectExec(`INSERT INTO overlay_routing_policies`).
		WillReturnError(errors.New("boom"))

	if err := repo.Create(context.Background(), newValidRoutingPolicy()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestRoutingPolicyRepo_CreateValidationFails(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	p := newValidRoutingPolicy()
	p.SelectionStrategy = value_objects.SelectionStrategy("bogus")
	if err := repo.Create(context.Background(), p); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestRoutingPolicyRepo_GetByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	mock.ExpectQuery(`FROM overlay_routing_policies\s+WHERE interface_id = \$1`).
		WithArgs(9).
		WillReturnRows(routingPolicyRows())

	p, err := repo.GetByInterface(context.Background(), 9)
	if err != nil {
		t.Fatalf("GetByInterface: %v", err)
	}
	if p == nil || p.SelectionStrategy != value_objects.Manual {
		t.Fatalf("unexpected policy: %+v", p)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestRoutingPolicyRepo_GetByInterfaceNoRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	mock.ExpectQuery(`FROM overlay_routing_policies\s+WHERE interface_id = \$1`).
		WithArgs(9).
		WillReturnError(errors.New("query error"))

	if _, err := repo.GetByInterface(context.Background(), 9); err == nil {
		t.Fatalf("expected error")
	}
}

func TestRoutingPolicyRepo_GetByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	id := uuid.New()
	mock.ExpectQuery(`FROM overlay_routing_policies\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(routingPolicyRows())

	p, err := repo.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if p == nil {
		t.Fatalf("expected policy")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestRoutingPolicyRepo_Update(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	mock.ExpectExec(`UPDATE overlay_routing_policies SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Update(context.Background(), newValidRoutingPolicy()); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestRoutingPolicyRepo_UpdateNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	mock.ExpectExec(`UPDATE overlay_routing_policies SET`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Update(context.Background(), newValidRoutingPolicy()); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestRoutingPolicyRepo_Delete(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	id := uuid.New()
	mock.ExpectExec(`DELETE FROM overlay_routing_policies WHERE id = \$1`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(context.Background(), id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestRoutingPolicyRepo_DeleteNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	mock.ExpectExec(`DELETE FROM overlay_routing_policies`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Delete(context.Background(), uuid.New()); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestRoutingPolicyRepo_GetRotationDue(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	mock.ExpectQuery(`FROM overlay_routing_policies\s+WHERE enable_rotation = true`).
		WillReturnRows(routingPolicyRows())

	list, err := repo.GetRotationDue(context.Background())
	if err != nil {
		t.Fatalf("GetRotationDue: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 policy, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestRoutingPolicyRepo_GetRotationDueError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	mock.ExpectQuery(`FROM overlay_routing_policies`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.GetRotationDue(context.Background()); err == nil {
		t.Fatalf("expected error")
	}
}
