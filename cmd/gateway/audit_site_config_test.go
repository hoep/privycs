package main

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// captureArg records the value sqlmock receives at one argument position.
type captureArg struct{ got *driver.Value }

func (c captureArg) Match(v driver.Value) bool { *c.got = v; return true }

// auditInsertArgs lists 22 matchers for the audit_events INSERT and returns
// pointers to the captured values (see AuditLogger.persistEvent for order).
func auditInsertArgs() ([]driver.Value, []driver.Value) {
	vals := make([]driver.Value, 22)
	args := make([]driver.Value, 22)
	for i := range args {
		args[i] = captureArg{got: &vals[i]}
	}
	return vals, args
}

func newSiteAuditGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}, mock
}

func siteAuditRequest(method, path, body string, vars map[string]string) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = "198.51.100.20:5555"
	r = reqWithClaims(r, &JWTClaims{UserID: "u-1", Email: "ops@example.org"})
	return mux.SetURLVars(r, vars)
}

func auditArgText(v driver.Value) string {
	switch s := v.(type) {
	case string:
		return s
	case []byte:
		return string(s)
	}
	return ""
}

// A successful change records who, which site, the state before (from the
// read handler), the requested change with its secret hidden, and success.
func TestAuditSiteChange_RecordsSuccessWithBeforeAndRedactedChange(t *testing.T) {
	g, mock := newSiteAuditGateway(t)
	vals, args := auditInsertArgs()
	mock.ExpectExec(`INSERT INTO audit_events`).WithArgs(args...).WillReturnResult(sqlmock.NewResult(1, 1))

	reader := func(w http.ResponseWriter, r *http.Request) {
		if mux.Vars(r)["agent_id"] != "site-a" {
			t.Errorf("read handler got agent %q", mux.Vars(r)["agent_id"])
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"interval": 30})
	}
	var handlerBody string
	handler := func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		handlerBody = string(b)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true}`))
	}
	body := `{"interval":60,"rules":[{"name":"r1","psk":"hidden-value"}]}`
	wrapped := g.auditSiteChange(siteAuditOptions{action: "site_intervals_updated", before: reader}, handler)
	rec := httptest.NewRecorder()
	wrapped(rec, siteAuditRequest(http.MethodPut, "/api/v1/agent/site-a/intervals", body, map[string]string{"agent_id": "site-a"}))

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if handlerBody != body {
		t.Fatalf("handler did not get the full body: %q", handlerBody)
	}
	if vals[2] != "site_intervals_updated" || vals[6] != "ops@example.org" || vals[9] != "site-a" {
		t.Fatalf("event_type/username/agent = %v/%v/%v", vals[2], vals[6], vals[9])
	}
	if vals[15] != true {
		t.Fatalf("success = %v, want true", vals[15])
	}
	before, after := auditArgText(vals[13]), auditArgText(vals[14])
	if !strings.Contains(before, `"interval":30`) {
		t.Fatalf("state_before = %s", before)
	}
	if strings.Contains(after, "hidden-value") || !strings.Contains(after, auditRedactedValue) || !strings.Contains(after, `"interval":60`) {
		t.Fatalf("state_after = %s", after)
	}
}

// A refused change is recorded as a failure with the handler's message.
func TestAuditSiteChange_RecordsFailureMessage(t *testing.T) {
	g, mock := newSiteAuditGateway(t)
	vals, args := auditInsertArgs()
	mock.ExpectExec(`INSERT INTO audit_events`).WithArgs(args...).WillReturnResult(sqlmock.NewResult(1, 1))

	handler := func(w http.ResponseWriter, r *http.Request) {
		respondWithError(w, http.StatusBadGateway, "the site could not remove the rule", nil)
	}
	wrapped := g.auditSiteChange(siteAuditOptions{action: "site_firewall_rule_removed"}, handler)
	rec := httptest.NewRecorder()
	wrapped(rec, siteAuditRequest(http.MethodPost, "/x", `{"command":"-D INPUT"}`, map[string]string{"agent_id": "site-a"}))

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("response code changed: %d", rec.Code)
	}
	if vals[15] != false || vals[4] != string(EventSeverityWarning) {
		t.Fatalf("success/severity = %v/%v", vals[15], vals[4])
	}
	if msg := auditArgText(vals[16]); msg != "the site could not remove the rule" {
		t.Fatalf("error_message = %q", msg)
	}
}

// A config module change stores the module's current desired state and
// version as the state before.
func TestAuditSiteChange_ModuleBeforeFromDatabase(t *testing.T) {
	g, mock := newSiteAuditGateway(t)
	mock.ExpectQuery(`SELECT desired_state, module_version FROM agent_config_modules`).
		WithArgs("site-a", "system_config").
		WillReturnRows(sqlmock.NewRows([]string{"desired_state", "module_version"}).
			AddRow([]byte(`{"sysctl":{"net.ipv4.ip_forward":"1"}}`), 4))
	vals, args := auditInsertArgs()
	mock.ExpectExec(`INSERT INTO audit_events`).WithArgs(args...).WillReturnResult(sqlmock.NewResult(1, 1))

	handler := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }
	wrapped := g.auditSiteChange(siteAuditOptions{action: "site_config_module_updated"}, handler)
	wrapped(httptest.NewRecorder(), siteAuditRequest(http.MethodPost, "/x", `{"desired_state":{}}`,
		map[string]string{"agent_id": "site-a", "module": "system_config"}))

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if before := auditArgText(vals[13]); !strings.Contains(before, `"module_version":4`) || !strings.Contains(before, "ip_forward") {
		t.Fatalf("state_before = %s", before)
	}
	if vals[12] != "system_config" {
		t.Fatalf("resource_name = %v", vals[12])
	}
}

// A missing module row (first save) leaves the state before empty and still
// records the change.
func TestAuditSiteChange_ModuleWithoutRow(t *testing.T) {
	g, mock := newSiteAuditGateway(t)
	mock.ExpectQuery(`SELECT desired_state`).WillReturnError(sql.ErrNoRows)
	vals, args := auditInsertArgs()
	mock.ExpectExec(`INSERT INTO audit_events`).WithArgs(args...).WillReturnResult(sqlmock.NewResult(1, 1))
	wrapped := g.auditSiteChange(siteAuditOptions{action: "a"}, func(w http.ResponseWriter, r *http.Request) {})
	wrapped(httptest.NewRecorder(), siteAuditRequest(http.MethodPost, "/x", "", map[string]string{"agent_id": "s", "module": "m"}))
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if auditArgText(vals[13]) != "" || vals[15] != true {
		t.Fatalf("state_before = %v success = %v", vals[13], vals[15])
	}
}

// Preflight requests are passed through without a record.
func TestAuditSiteChange_OptionsNotRecorded(t *testing.T) {
	g, mock := newSiteAuditGateway(t)
	called := false
	wrapped := g.auditSiteChange(siteAuditOptions{action: "a"}, func(w http.ResponseWriter, r *http.Request) { called = true })
	wrapped(httptest.NewRecorder(), siteAuditRequest(http.MethodOptions, "/x", "", nil))
	if !called {
		t.Fatal("handler not called")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// Without a gateway the handler is returned unwrapped.
func TestAuditSiteChange_NilGateway(t *testing.T) {
	var g *Gateway
	called := false
	g.auditSiteChange(siteAuditOptions{action: "a"}, func(w http.ResponseWriter, r *http.Request) { called = true })(
		httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/x", nil))
	if !called {
		t.Fatal("handler not called")
	}
}

func TestSiteAuditErrorText(t *testing.T) {
	cases := map[string]string{
		`{"message":"Failed","error":"boom"}`: "Failed: boom",
		`{"message":"Failed"}`:                "Failed",
		`{"error":"boom"}`:                    "boom",
		`plain text`:                          "plain text",
		``:                                    "HTTP 500",
	}
	for body, want := range cases {
		if got := siteAuditErrorText(500, []byte(body)); got != want {
			t.Errorf("%q -> %q, want %q", body, got, want)
		}
	}
}

func TestRedactAuditSecrets_InsideLists(t *testing.T) {
	out := redactAuditSecrets(map[string]interface{}{
		"peers": []interface{}{map[string]interface{}{"private_key": "x", "name": "p"}, "plain"},
	})
	peers := out["peers"].([]interface{})
	first := peers[0].(map[string]interface{})
	if first["private_key"] != auditRedactedValue || first["name"] != "p" || peers[1] != "plain" {
		t.Fatalf("got %#v", out)
	}
}
