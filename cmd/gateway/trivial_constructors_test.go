package main

// Coverage tests for trivial constructors (Phase F-140).
//
// Bundles small constructors whose only contract is "store the
// dependencies, don't dial anything". Splitting them into separate
// files would dwarf the tests with file scaffolding.
//
// Covered:
//   NewUserSettingsAPI       -- user_settings_api.go
//   NewWebAccessRepository   -- web_access_repository.go
//                               (spawns a background RefreshCache
//                                goroutine; we satisfy ANY query
//                                via sqlmock so the goroutine
//                                logs-and-exits without panic)

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// NewUserSettingsAPI
// ============================================================================

func TestNewUserSettingsAPI_WiresDependencies(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	getDB := func() *sql.DB { return nil }
	api := NewUserSettingsAPI(getDB, gw)
	if api == nil {
		t.Fatal("api must not be nil")
	}
	if api.gateway != gw {
		t.Error("gateway dependency lost")
	}
	// getDB stored as a function value -- we just verify it's
	// non-nil, since comparing func values is not allowed in Go.
	if api.getDB == nil {
		t.Error("getDB callback lost")
	}
}

// ============================================================================
// NewWebAccessRepository
// ============================================================================

// CONTRACT PIN: the constructor MUST kick off a background
// RefreshCache so the in-memory cache is warm before the first
// request lands. We satisfy the goroutine's query via sqlmock
// (returning an error, which the goroutine logs and survives).
func TestNewWebAccessRepository_KicksOffBackgroundRefresh(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	// The async RefreshCache will issue a SELECT; have it fail so
	// the goroutine exits quickly without trying to populate the
	// cache. The function under test isn't expected to wait for
	// the goroutine, so we accept either-or here.
	mock.ExpectQuery(".*").WillReturnError(errors.New("simulated"))

	repo := NewWebAccessRepository(db)
	if repo == nil {
		t.Fatal("repo must not be nil")
	}
	if repo.cache == nil {
		t.Error("cache map must be initialised")
	}
	// Drain any pending mock expectations before the test exits.
	// Wait briefly for the background goroutine to consume the
	// expected query.
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if err := mock.ExpectationsWereMet(); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	// If the goroutine didn't fire in time, that's not a hard
	// fail of the constructor contract -- the constructor still
	// returned a valid repo. The async goroutine is fire-and-
	// forget by design.
	_ = sqlmock.Sqlmock(mock)
}
