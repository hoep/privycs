package persistence

import (
	"context"
	"errors"
	"strings"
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

// routingPolicyRows mirrors the REAL overlay_routing_policies columns that the repository
// selects, verified against the live schema:
//
//	interface_id, selection_strategy, preferred_countries, enable_rotation,
//	rotation_interval_minutes, last_rotation, created_at, updated_at
//
// It previously fabricated 14 columns -- id, exclude_countries, fallback_provider_id,
// fallback_enabled, max_acceptable_latency_ms, latency_check_interval_minutes -- none of
// which exist. sqlmock matched the SQL as TEXT, so the tests were green while PostgreSQL
// rejected every one of these statements at parse time with:
//
//	pq: column "id" does not exist
//
// The row shape below is the one the database will actually return.
func routingPolicyRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"interface_id", "selection_strategy", "preferred_countries",
		"enable_rotation", "rotation_interval_minutes", "last_rotation",
		"created_at", "updated_at",
	}).AddRow(
		9, "manual", "{DE}",
		false, 60, nil,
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
	// Assert every column the repository actually scans is mapped onto the entity, so a
	// future column-order change cannot silently shift values between fields.
	if p.InterfaceID != 9 {
		t.Errorf("InterfaceID = %d, want 9", p.InterfaceID)
	}
	if len(p.PreferredCountries) != 1 || p.PreferredCountries[0] != "DE" {
		t.Errorf("PreferredCountries = %v, want [DE]", p.PreferredCountries)
	}
	if p.EnableRotation {
		t.Errorf("EnableRotation = true, want false")
	}
	if p.RotationIntervalMinutes != 60 {
		t.Errorf("RotationIntervalMinutes = %d, want 60", p.RotationIntervalMinutes)
	}
	if p.LastRotation != nil {
		t.Errorf("LastRotation = %v, want nil for a NULL last_rotation", p.LastRotation)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRoutingPolicyRepo_GetByInterfaceNullableColumns pins the NULL-tolerance of scanPolicy.
// enable_rotation, rotation_interval_minutes, created_at and updated_at are all NULLable in
// the live schema while the entity fields are not pointers, so they must be scanned through
// Null* intermediates. Scanning them directly would fail with
// "converting NULL to int is unsupported".
func TestRoutingPolicyRepo_GetByInterfaceNullableColumns(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	rows := sqlmock.NewRows([]string{
		"interface_id", "selection_strategy", "preferred_countries",
		"enable_rotation", "rotation_interval_minutes", "last_rotation",
		"created_at", "updated_at",
	}).AddRow(9, "manual", "{}", nil, nil, nil, nil, nil)

	mock.ExpectQuery(`FROM overlay_routing_policies\s+WHERE interface_id = \$1`).
		WithArgs(9).
		WillReturnRows(rows)

	p, err := repo.GetByInterface(context.Background(), 9)
	if err != nil {
		t.Fatalf("GetByInterface with NULL columns: %v", err)
	}
	if p == nil {
		t.Fatalf("expected a policy")
	}
	if p.EnableRotation || p.RotationIntervalMinutes != 0 || p.LastRotation != nil {
		t.Errorf("NULLs should scan to zero values, got %+v", p)
	}
}

// TestRoutingPolicyRepo_GetByInterfaceNoRowsReturnsNil pins the documented contract that a
// missing policy is (nil, nil), not an error.
func TestRoutingPolicyRepo_GetByInterfaceNoRowsReturnsNil(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	mock.ExpectQuery(`FROM overlay_routing_policies\s+WHERE interface_id = \$1`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{
			"interface_id", "selection_strategy", "preferred_countries",
			"enable_rotation", "rotation_interval_minutes", "last_rotation",
			"created_at", "updated_at",
		}))

	p, err := repo.GetByInterface(context.Background(), 9)
	if err != nil {
		t.Fatalf("expected no error for no rows, got %v", err)
	}
	if p != nil {
		t.Fatalf("expected nil policy for no rows, got %+v", p)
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

// TestRoutingPolicyRepo_GetByID pins that GetByID reports "unsupported" instead of issuing a
// statement PostgreSQL rejects.
//
// This test previously asserted that "SELECT id, ... WHERE id = $1" SUCCEEDS. It could only
// ever pass under sqlmock, which matches the query as TEXT: overlay_routing_policies has no
// id column at all (its PRIMARY KEY is interface_id), so the real database answers every such
// call with `pq: column "id" does not exist`. The old assertion documented that defect as if
// it were a contract.
//
// A uuid cannot address a row in this table, so the correct behaviour is to fail loudly and
// precisely rather than corrupt a read. Callers must use GetByInterface.
func TestRoutingPolicyRepo_GetByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	id := uuid.New()

	p, err := repo.GetByID(context.Background(), id)
	if err == nil {
		t.Fatalf("expected GetByID to report unsupported, got policy %+v", p)
	}
	if p != nil {
		t.Errorf("expected nil policy, got %+v", p)
	}
	if !strings.Contains(err.Error(), "not supported") {
		t.Errorf("error should explain the method is unsupported, got: %v", err)
	}
	if !strings.Contains(err.Error(), "GetByInterface") {
		t.Errorf("error should point the caller at GetByInterface, got: %v", err)
	}
	// No statement may reach the database: no expectations were registered, so any query
	// issued here would be an unexpected call.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("GetByID must not issue SQL: %v", err)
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

// TestRoutingPolicyRepo_Delete pins that Delete reports "unsupported" instead of issuing a
// statement PostgreSQL rejects.
//
// This test previously asserted that "DELETE FROM overlay_routing_policies WHERE id = $1"
// SUCCEEDS -- again only true under sqlmock's text matching. There is no id column, so the
// real database rejects it with `pq: column "id" does not exist`.
//
// Failing loudly matters more here than anywhere else in this file: a "repair" that dropped
// the WHERE clause to make the statement parse would delete EVERY routing policy in the
// table. The table is keyed by interface_id; a future deletion path must key on that.
func TestRoutingPolicyRepo_Delete(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	id := uuid.New()

	err := repo.Delete(context.Background(), id)
	if err == nil {
		t.Fatalf("expected Delete to report unsupported")
	}
	if !strings.Contains(err.Error(), "not supported") {
		t.Errorf("error should explain the method is unsupported, got: %v", err)
	}
	if !strings.Contains(err.Error(), "interface_id") {
		t.Errorf("error should name the real key column, got: %v", err)
	}
	// Critically: no DELETE may reach the database.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Delete must not issue SQL: %v", err)
	}
}

// TestRoutingPolicyRepo_DeleteIssuesNoStatement guards the blast radius directly: whatever
// uuid it is handed, Delete must never emit SQL. sqlmock fails the test on any unexpected
// call, so an implementation that regained a DELETE here would break this test.
func TestRoutingPolicyRepo_DeleteIssuesNoStatement(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresRoutingPolicyRepository(db)

	if err := repo.Delete(context.Background(), uuid.New()); err == nil {
		t.Fatalf("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Delete must not issue SQL: %v", err)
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
