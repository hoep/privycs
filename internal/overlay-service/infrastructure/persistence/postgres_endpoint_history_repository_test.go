package persistence

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/pkg/testutil"
)

// overlay_endpoint_history EXISTS -- and that is exactly what made these tests dangerous.
//
// The table is alive and operator-visible (552,758 rows, id ~1,054,507 at the time of
// writing), but its shape is PEER-CENTRIC and shares no column with the provider-centric
// entity this repository persists. Verified real columns:
//
//	id (bigint), event_type (varchar NOT NULL), peer_id, peer_name, old_status, new_status,
//	exit_peer_id, exit_peer_name, exit_endpoint, exit_country, routing_policy,
//	latency_ms (real), trigger_reason, agent_id, created_at
//
// Every statement in the repository named interface_id, provider_id, trigger_type,
// provider_name, country_code, endpoint, activated_at, deactivated_at or metadata -- NONE of
// which exist -- so PostgreSQL rejected all of them at parse time:
//
//	pq: column "interface_id" does not exist
//
// The tests below were green anyway, because sqlmock matches SQL as TEXT and never contacts a
// database. They asserted, in effect, that a broken statement works.
//
// The fabricated 13-column endpointHistoryRows() helper is gone with them. It also asserted a
// fiction the live data refutes: it returned event_type 'activated', but the only event_type
// values any producer actually writes are health_change (525,156) and client_reroute (27,602).
//
// WHY THESE METHODS MUST FAIL RATHER THAN BE REMAPPED.
// Create is the sharp edge. entities.EndpointHistory has a uuid ID and a *uuid ProviderID; the
// real id is a bigint and exit_peer_id an integer, so no uuid can address a row. A "repair"
// that made the INSERT parse would be writing entity-shaped rows -- NULL peer_id, NULL
// exit_peer_id -- into the LIVE table that GET /api/v1/overlay/endpoint-history/unified reads
// and that v_overlay_endpoint_history joins on peer_id. That corrupts the history operators
// actually look at, in order to feed a legacy endpoint nothing depends on. Failing loudly is
// strictly safer than succeeding wrongly.
//
// So each test now pins two things: the method reports a precise, actionable error, AND it
// emits NO SQL. The second assertion is the load-bearing one -- sqlmock fails on any
// unexpected statement, so an implementation that started issuing SQL here would break these
// tests rather than quietly writing to a live table.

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

// assertUnsupported checks the shared contract: a precise error naming the schema mismatch,
// and no statement reaching the database.
func assertUnsupported(t *testing.T, method string, err error, mock interface{ ExpectationsWereMet() error }) {
	t.Helper()

	if err == nil {
		t.Fatalf("%s must report unsupported: overlay_endpoint_history has no interface_id/"+
			"provider_id/trigger_type/metadata column", method)
	}
	if !strings.Contains(err.Error(), "not supported") {
		t.Errorf("%s: error should say the operation is unsupported, got: %v", method, err)
	}
	if !strings.Contains(err.Error(), "overlay_endpoint_history") {
		t.Errorf("%s: error should name the table, got: %v", method, err)
	}
	// Load-bearing: no expectations registered, so ANY statement is an unexpected call.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("%s must not issue SQL against the live history table: %v", method, err)
	}
}

// TestEndpointHistoryRepo_Create pins that Create refuses the write instead of polluting the
// live table with a NULL-peer row.
func TestEndpointHistoryRepo_Create(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	err := repo.Create(context.Background(), newValidEndpointHistory())
	assertUnsupported(t, "Create", err, mock)
}

func TestEndpointHistoryRepo_CreateError(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	if err := repo.Create(context.Background(), newValidEndpointHistory()); err == nil {
		t.Fatalf("expected error")
	}
}

// TestEndpointHistoryRepo_CreateValidationFails pins that entity validation still runs BEFORE
// the schema-mismatch error, so a malformed entry is reported as malformed.
func TestEndpointHistoryRepo_CreateValidationFails(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	h := newValidEndpointHistory()
	h.InterfaceID = 0 // fails Validate
	err := repo.Create(context.Background(), h)
	if err == nil {
		t.Fatalf("expected validation error")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("validation must be reported before the schema-mismatch error, got: %v", err)
	}
}

// TestEndpointHistoryRepo_GetByInterface backs the legacy
// GET /api/v1/overlay/endpoint-history?interface_id=N, which returned HTTP 500 in production.
// The working replacement is GET /api/v1/overlay/endpoint-history/unified.
func TestEndpointHistoryRepo_GetByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	list, err := repo.GetByInterface(context.Background(), 4, 10, 0)
	assertUnsupported(t, "GetByInterface", err, mock)
	if list != nil {
		t.Errorf("expected nil list, got %+v", list)
	}
}

func TestEndpointHistoryRepo_GetByProvider(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	list, err := repo.GetByProvider(context.Background(), uuid.New(), 5, 0)
	assertUnsupported(t, "GetByProvider", err, mock)
	if list != nil {
		t.Errorf("expected nil list, got %+v", list)
	}
}

func TestEndpointHistoryRepo_GetRecent(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	list, err := repo.GetRecent(context.Background(), 10, 0)
	assertUnsupported(t, "GetRecent", err, mock)
	if list != nil {
		t.Errorf("expected nil list, got %+v", list)
	}
}

func TestEndpointHistoryRepo_GetByInterfaceQueryError(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	if _, err := repo.GetByInterface(context.Background(), 4, 10, 0); err == nil {
		t.Fatalf("expected error")
	}
}

func TestEndpointHistoryRepo_CountByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	n, err := repo.CountByInterface(context.Background(), 4)
	assertUnsupported(t, "CountByInterface", err, mock)
	if n != 0 {
		t.Errorf("expected zero count on failure, got %d", n)
	}
}

func TestEndpointHistoryRepo_CountByProvider(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	n, err := repo.CountByProvider(context.Background(), uuid.New())
	assertUnsupported(t, "CountByProvider", err, mock)
	if n != 0 {
		t.Errorf("expected zero count on failure, got %d", n)
	}
}

// TestEndpointHistoryRepo_GetCurrentActiveProvider previously asserted a query filtering on
// "event_type = 'activated'". Besides interface_id not existing, no producer has EVER written
// that event_type: the live vocabulary is health_change and client_reroute only. The old test
// therefore pinned a filter that would match zero rows even on a table that parsed.
func TestEndpointHistoryRepo_GetCurrentActiveProvider(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	h, err := repo.GetCurrentActiveProvider(context.Background(), 4)
	assertUnsupported(t, "GetCurrentActiveProvider", err, mock)
	if h != nil {
		t.Errorf("expected nil entry, got %+v", h)
	}
}

func TestEndpointHistoryRepo_GetCurrentActiveProviderError(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	if _, err := repo.GetCurrentActiveProvider(context.Background(), 4); err == nil {
		t.Fatalf("expected error")
	}
}

// TestEndpointHistoryRepo_AllMethodsRefuseSQL is the backstop across every method at once, so
// a newly added method cannot quietly start writing to the live history table.
func TestEndpointHistoryRepo_AllMethodsRefuseSQL(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresEndpointHistoryRepository(db)

	calls := map[string]func(repositories.EndpointHistoryRepository) error{
		"Create": func(r repositories.EndpointHistoryRepository) error {
			return r.Create(context.Background(), newValidEndpointHistory())
		},
		"GetByInterface": func(r repositories.EndpointHistoryRepository) error {
			_, err := r.GetByInterface(context.Background(), 4, 10, 0)
			return err
		},
		"GetByProvider": func(r repositories.EndpointHistoryRepository) error {
			_, err := r.GetByProvider(context.Background(), uuid.New(), 5, 0)
			return err
		},
		"GetRecent": func(r repositories.EndpointHistoryRepository) error {
			_, err := r.GetRecent(context.Background(), 10, 0)
			return err
		},
		"CountByInterface": func(r repositories.EndpointHistoryRepository) error {
			_, err := r.CountByInterface(context.Background(), 4)
			return err
		},
		"CountByProvider": func(r repositories.EndpointHistoryRepository) error {
			_, err := r.CountByProvider(context.Background(), uuid.New())
			return err
		},
		"GetCurrentActiveProvider": func(r repositories.EndpointHistoryRepository) error {
			_, err := r.GetCurrentActiveProvider(context.Background(), 4)
			return err
		},
	}

	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(repo); err == nil {
				t.Fatalf("%s must report unsupported", name)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("%s must not issue SQL: %v", name, err)
			}
		})
	}
}
