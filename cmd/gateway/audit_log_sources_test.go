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
func TestAuditFilter(t *testing.T) {
	where, args := auditFilter(httptest.NewRequest(http.MethodGet, "/x?event_type=login&success=false&search=a_b%25&start=2026-12-01T00:00:00Z", nil))
	want := `true AND email <> 'system' AND event_type = $1 AND NOT success AND (email ILIKE $2 OR`
	if !strings.HasPrefix(where, want) || !strings.HasSuffix(where, "created_at >= $3") {
		t.Errorf("where %s", where)
	}
	if len(args) != 3 || args[1] != `%a\_b\%%` {
		t.Errorf("args %v", args)
	}
	if where, _ := auditFilter(httptest.NewRequest(http.MethodGet, "/x?include_system=true", nil)); where != "true" {
		t.Errorf("include_system: %s", where)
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
	mock.ExpectQuery(`COUNT`).WithArgs(start).WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	mock.ExpectQuery(`created_at >= \$1 ORDER BY created_at DESC, id LIMIT 50000`).
		WithArgs(start).
		WillReturnRows(auditEntryRows().AddRow("1", "u", "=cmd|' /C calc'!A0", "login", "1.2.3.4", "", false, `bad "quote", comma`, nil,
			start, "failed_login", "site-1", "", "", "", nil, []byte(`{"role":"admin"}`)))
	w := httptest.NewRecorder()
	g.HandleExportAuditLog(w, httptest.NewRequest(http.MethodGet, "/x?start="+start.Format(time.RFC3339), nil))
	recs, err := csv.NewReader(strings.NewReader(w.Body.String())).ReadAll()
	if err != nil {
		t.Fatalf("invalid CSV: %v\n%s", err, w.Body.String())
	}
	if len(recs) != 2 || len(recs[1]) != 16 || recs[1][14] != `{"role":"admin"}` || w.Header().Get("X-Audit-Total") != "1" {
		t.Fatalf("records %v", recs)
	}
	if !strings.HasPrefix(recs[1][2], "'=") {
		t.Errorf("formula not neutralised: %q", recs[1][2])
	}
	if recs[1][7] != `bad "quote", comma` {
		t.Errorf("error message mangled: %q", recs[1][7])
	}
}

// auditEntryRows has the columns scanAuditEntry reads.
func auditEntryRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{"id", "user_id", "email", "action", "ip_address", "user_agent", "success", "error_message",
		"metadata", "created_at", "event_type", "agent_id", "resource_type", "resource_id", "resource_name", "state_before", "state_after"})
}
