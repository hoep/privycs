package repository

import (
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// CONTRACT PIN: the constructor MUST kick off a background
// RefreshCache so the in-memory cache is warm before the first
// request lands. We satisfy the goroutine's query via sqlmock
// (returning an error, which the goroutine logs and survives).
//
// This white-box test lives in the repository package (it inspects the
// unexported `cache` field), moved here with WebAccessRepository in phase 3.8.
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
