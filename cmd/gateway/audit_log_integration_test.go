//go:build integration

package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// TestAuditLogIntegration sends changes through a real router and reads them
// back with the handlers of the Audit Log page.
func TestAuditLogIntegration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = &ConnectionPoolManager{currentDB: db}
	if _, err := db.Exec(`INSERT INTO users (id, email, role, is_active) VALUES ('boss','boss@example.com','admin',true), ('u1','u1@example.com','user',true)`); err != nil {
		t.Fatal(err)
	}
	router := mux.NewRouter()
	router.Use(ClientIPContextMiddleware)
	router.Use(g.auditChanges(router))
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") == "" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			h(w, r.WithContext(withAuthenticatedUser(r.Context(), &JWTClaims{UserID: "boss", Email: "boss@example.com"})))
		}
	}
	router.HandleFunc("/api/v1/users/{id}", auth(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"user":{"email":"u1@example.com","role":"user"}}`))
	})).Methods("GET")
	router.HandleFunc("/api/v1/users/{id}", auth(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["role"] != "admin" {
			t.Errorf("the handler got %v %v", body, err)
		}
		_, _ = w.Write([]byte(`{"success":true}`))
	})).Methods("PUT")
	router.HandleFunc("/api/v1/agents/{agentId}/thing", auth(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":"in use"}`))
	})).Methods("DELETE")
	router.HandleFunc("/api/v1/access-control", auth(func(w http.ResponseWriter, r *http.Request) {
		recordAccessChange(db, r, "access_grant_created", "access_grant", "7", "x", nil)
	})).Methods("POST")
	router.HandleFunc("/api/v1/roles/{id}", auth(func(w http.ResponseWriter, r *http.Request) {
		(&UserManagementService{db: db}).LogAuditEvent(r.Context(), "boss", "USER_ROLE_CHANGED", "Changed role")
	})).Methods("PUT")

	send := func(method, path, body string, signedIn bool) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if signedIn {
			r.Header.Set("Authorization", "x")
		}
		router.ServeHTTP(httptest.NewRecorder(), r)
	}
	send("PUT", "/api/v1/users/u1", `{"role":"admin","password":"s"}`, true)
	send("PUT", "/api/v1/users/u1", `{"role":"admin"}`, false)
	send("DELETE", "/api/v1/agents/site-1/thing", "", true)
	send("POST", "/api/v1/access-control", `{}`, true)
	send("PUT", "/api/v1/roles/u1", `{}`, true)
	// The automatic commands and the mirror of a sign-in.
	l := NewAuditLogger(db)
	if err := l.LogAuthentication(context.Background(), NewAuditEvent("auth_failed_login", EventCategoryAuthentication, EventSeverityInfo, "boss", "boss@example.com", false)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO audit_events (event_type, event_category, username, success) VALUES ('command_dns.sync','command_execution','system',true)`); err != nil {
		t.Fatal(err)
	}

	list := func(query string) (total int, events []auditEntry) {
		t.Helper()
		w := httptest.NewRecorder()
		g.HandleListAuditLog(w, httptest.NewRequest(http.MethodGet, "/x?"+query, nil))
		var b struct {
			Total  int          `json:"total"`
			Events []auditEntry `json:"events"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil || w.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", query, w.Code, w.Body.String())
		}
		return b.Total, b.Events
	}
	total, events := list("sort_by=event_type&sort_order=ASC")
	byType := map[string]auditEntry{}
	for _, e := range events {
		byType[e.EventType] = e
	}
	if total != 4 || len(byType) != 4 {
		t.Fatalf("%d events: %v", total, events)
	}
	if e := byType["users_updated"]; e.Email != "boss@example.com" || e.ResourceID != "u1" || e.ResourceName != "u1@example.com" ||
		!strings.Contains(string(e.StateBefore), `"role":"user"`) || !strings.Contains(string(e.StateAfter), `"role":"admin"`) ||
		!strings.Contains(string(e.StateAfter), auditRedactedValue) || !e.Success {
		t.Errorf("user change: %+v", e)
	}
	if e := byType["agents_thing_deleted"]; e.Success || e.ErrorMessage != "in use" || e.AgentID != "site-1" {
		t.Errorf("failed change: %+v", e)
	}
	if e := byType["USER_ROLE_CHANGED"]; e.Email != "boss@example.com" || e.IPAddress != "192.0.2.1" {
		t.Errorf("own record without the actor: %+v", e)
	}
	if n, _ := list("include_system=true"); n != 5 {
		t.Errorf("with system events %d", n)
	}
	if n, _ := list("search=site-1"); n != 1 {
		t.Errorf("search for the site finds %d", n)
	}
	if n, _ := list("success=false&start=2020-01-01T00:00:00Z"); n != 1 {
		t.Errorf("failed %d", n)
	}

	w := httptest.NewRecorder()
	g.HandleGetAuditStats(w, httptest.NewRequest(http.MethodGet, "/x?hours=1&success=false", nil))
	var stats struct {
		Total  int              `json:"total"`
		Failed int              `json:"failure_count"`
		Types  map[string]int   `json:"by_event_type"`
		Recent []map[string]any `json:"recent_failures"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil || stats.Total != 1 || stats.Failed != 1 || len(stats.Types) != 4 || len(stats.Recent) != 1 {
		t.Errorf("stats %s", w.Body.String())
	}

	w = httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/x?event_type=users_updated", nil)
	g.HandleExportAuditLog(w, r.WithContext(withAuthenticatedUser(r.Context(), &JWTClaims{UserID: "boss", Email: "boss@example.com"})))
	lines, err := csv.NewReader(w.Body).ReadAll()
	if err != nil || len(lines) != 2 || w.Header().Get("X-Audit-Total") != "1" {
		t.Errorf("export: %v %v", lines, err)
	}
	if n, _ := list("event_type=audit_log_exported"); n != 1 {
		t.Errorf("the export is not recorded: %d", n)
	}
}
