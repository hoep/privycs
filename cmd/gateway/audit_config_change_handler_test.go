package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// settingsHandlerWithMock builds the real handler over a mocked database and a
// scripted host.
//
// The host fake is not optional. These handlers apply hostname and timezone to the
// machine before storing them, and an earlier version of this helper omitted the
// fake: the tests renamed the development host to "new-host" and set its timezone
// to UTC, and passed while doing it. The appliers now refuse to run real commands
// from a test binary (errHostCommandInTest), so a missing fake fails the test
// instead of the machine -- but scripting the host is what makes these tests
// exercise the path at all.
func settingsHandlerWithMock(t *testing.T) (*ServerSettingsAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	gw, mock := gwWithMockDB(t)

	f := newFakeHost(t)
	// The payload these tests send asks for no host change: the fake reports the
	// values already in place, so both appliers are no-ops.
	f.replies["timedatectl show -p Timezone --value"] = "UTC"
	f.replies["hostnamectl hostname"] = "new-host"

	return NewServerSettingsAPIHandler(gw), mock
}

// adminRequest builds an authenticated POST, as RequireAdmin would hand it over.
func adminRequest(body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost,
		"/api/v1/server/settings/system", strings.NewReader(body))
	r.Header.Set("User-Agent", "privycs-test/1.0")
	r.RemoteAddr = "203.0.113.7:51514"
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims,
		&JWTClaims{UserID: "u-1", Email: "admin@example.test"}))
}

// TestSaveSystemSettingsWritesAnAuditRow is the end-to-end proof that the hook
// exists. audit_events held 0 rows because LogConfigurationChange had no callers;
// a test that only asserted the helpers would repeat that mistake at one remove.
func TestSaveSystemSettingsWritesAnAuditRow(t *testing.T) {
	h, mock := settingsHandlerWithMock(t)

	// 1. the handler's own ensure-table
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS server_settings").
		WillReturnResult(sqlmock.NewResult(0, 0))
	// 2. the prior-state read (loadSettings ensures the table, then selects)
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS server_settings").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("FROM server_settings").WillReturnRows(
		sqlmock.NewRows([]string{
			"id", "system_hostname", "system_timezone", "system_log_level",
			"network_primary_dns", "network_secondary_dns", "network_default_gateway",
			"security_firewall_enabled", "security_auto_updates", "security_ssh_key_auth",
			"backup_automatic_backups", "backup_retention", "backup_location",
			"updated_at",
		}).AddRow(1, "old-host", "UTC", "debug",
			"1.1.1.1", "8.8.8.8", "10.0.0.1",
			true, true, false,
			true, "30", "/mnt/privycs-backup", nil))
	// 3. the settings write
	mock.ExpectExec("INSERT INTO server_settings").
		WillReturnResult(sqlmock.NewResult(1, 1))
	// 4. the audit row -- the point of this test
	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	w := httptest.NewRecorder()
	h.SaveSystemSettings(w, adminRequest(
		`{"system":{"hostname":"new-host","timezone":"UTC","logLevel":"info"}}`))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the settings save did not write the expected statements: %v", err)
	}
}

// TestFailedSaveWritesNoAuditRow: a change that did not happen must not be
// recorded as one. The audit row is written only after the write succeeds.
func TestFailedSaveWritesNoAuditRow(t *testing.T) {
	h, mock := settingsHandlerWithMock(t)

	mock.ExpectExec("CREATE TABLE IF NOT EXISTS server_settings").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS server_settings").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("FROM server_settings").
		WillReturnRows(sqlmock.NewRows([]string{"id"})) // ErrNoRows -> defaults
	mock.ExpectExec("INSERT INTO server_settings").
		WillReturnError(context.DeadlineExceeded)
	// deliberately NO audit expectation

	w := httptest.NewRecorder()
	h.SaveSystemSettings(w, adminRequest(
		`{"system":{"hostname":"new-host","timezone":"UTC","logLevel":"info"}}`))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("a failed save must not report success; status = %d", w.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unexpected statements around a failed save: %v", err)
	}
}
