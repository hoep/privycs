package main

import (
	"encoding/csv"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// audit_events (configuration changes, key rotations, denied authorizations)
// is part of the audit view; the automatic commands of "system" only on request.
func TestAuditSource_IncludesAuditEvents(t *testing.T) {
	for _, src := range []string{auditEventsSource, auditEventsSourceWithSystem} {
		if !strings.Contains(src, "FROM audit_events") {
			t.Fatal("audit_events missing from an audit source")
		}
	}
	if !strings.Contains(auditEventsSource, "<> 'system'") {
		t.Error("default source must leave out the system user's events")
	}
	if strings.Contains(auditEventsSourceWithSystem, "<> 'system'") {
		t.Error("include_system source must not filter the system user")
	}
	if auditSource(httptest.NewRequest(http.MethodGet, "/x?include_system=true", nil)) != auditEventsSourceWithSystem {
		t.Error("include_system=true not honoured")
	}
	if auditSource(httptest.NewRequest(http.MethodGet, "/x", nil)) != auditEventsSource {
		t.Error("default source wrong")
	}
}

func TestCSVSafe(t *testing.T) {
	cases := map[string]string{
		"=HYPERLINK(\"x\")": "'=HYPERLINK(\"x\")",
		"+1":                "'+1",
		"-2":                "'-2",
		"@SUM(A1)":          "'@SUM(A1)",
		"ops@example.test":  "ops@example.test",
		"":                  "",
	}
	for in, want := range cases {
		if got := csvSafe(in); got != want {
			t.Errorf("csvSafe(%q) = %q, want %q", in, got, want)
		}
	}
}

// The export honours the selected start and writes valid CSV even when a
// field contains commas, quotes or a formula.
func TestHandleExportAuditLog_StartAndQuoting(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	mock.ExpectQuery(`WHERE created_at >= \$1 ORDER BY created_at DESC LIMIT 10000`).
		WithArgs(start).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "email", "action", "event_type", "ip", "success", "error", "created_at"}).
			AddRow("1", "u", "=cmd|' /C calc'!A0", "login", "failed_login", "1.2.3.4", false, `bad "quote", comma`, start))
	w := httptest.NewRecorder()
	g.HandleExportAuditLog(w, httptest.NewRequest(http.MethodGet, "/x?start="+start.Format(time.RFC3339), nil))
	recs, err := csv.NewReader(strings.NewReader(w.Body.String())).ReadAll()
	if err != nil {
		t.Fatalf("invalid CSV: %v\n%s", err, w.Body.String())
	}
	if len(recs) != 2 || len(recs[1]) != 9 {
		t.Fatalf("records %v", recs)
	}
	if !strings.HasPrefix(recs[1][2], "'=") {
		t.Errorf("formula not neutralised: %q", recs[1][2])
	}
	if recs[1][7] != `bad "quote", comma` {
		t.Errorf("error message mangled: %q", recs[1][7])
	}
}

// Sign-ins are recorded in auth_audit_log; audit_events repeats them and
// must not show every login twice.
func TestAuditSource_NoDuplicateSignIns(t *testing.T) {
	for _, src := range []string{auditEventsSource, auditEventsSourceWithSystem} {
		if !strings.Contains(src, "NOT IN ('auth_login', 'auth_logout')") {
			t.Fatal("audit_events sign-in duplicates not excluded")
		}
	}
}
