package main

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// These tests use the package-level ldapSyncActive guard and do not run in
// parallel.

func TestLDAPManualSyncContext_SurvivesRequestCancel(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	ctx, cancel := ldapManualSyncContext(parent)
	defer cancel()
	cancelParent() // the HTTP handler has answered
	if err := ctx.Err(); err != nil {
		t.Fatalf("sync context cancelled with the request: %v", err)
	}
	if _, ok := ctx.Deadline(); !ok {
		t.Error("sync context must be bounded by a timeout")
	}
}

func TestSyncUsers_RefusesSecondRunInProcess(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	ldapSyncActive.Store(true)
	t.Cleanup(func() { ldapSyncActive.Store(false) })
	if _, err := syncUsers(context.Background(), g); !errors.Is(err, errLDAPSyncRunning) {
		t.Fatalf("want errLDAPSyncRunning, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("no database access expected: %v", err)
	}
}

// An early failure (the config cannot be loaded) records the error, clears
// sync_running and releases the guard.
func TestSyncUsers_EarlyFailureClearsRunningFlag(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE ldap_configurations SET sync_running = $1`)).
		WithArgs(true).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`.*`).WillReturnError(errors.New("db down"))
	mock.ExpectExec(regexp.QuoteMeta(`SET last_sync_at = NOW(), last_sync_result = $1, last_sync_error = $2`)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE ldap_configurations SET sync_running = $1`)).
		WithArgs(false).WillReturnResult(sqlmock.NewResult(0, 1))

	if _, err := syncUsers(context.Background(), g); err == nil {
		t.Fatal("want an error from the failed config load")
	}
	if ldapSyncActive.Load() {
		t.Error("in-process guard must be released")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// With the cancelled request context of the old handler, the clear still
// reaches the database: it does not inherit the cancellation.
func TestSyncUsers_CancelledContextStillClearsRunningFlag(t *testing.T) {
	g, mock := gwCovLdapOvpnGateway(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE ldap_configurations SET sync_running = $1`)).
		WithArgs(false).WillReturnResult(sqlmock.NewResult(0, 1))

	if _, err := syncUsers(ctx, g); err == nil {
		t.Fatal("want an error with a cancelled context")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sync_running not cleared: %v", err)
	}
}
