package main

// WS5 coverage for additional SIMPLE read-only HTTP handlers (GET/list endpoints
// whose body is essentially "run one or two SELECTs and write JSON"). Same
// approach as simple_read_handlers_coverage_test.go: httptest + a sqlmock-backed
// Gateway (via the shared newReadHandlerGateway helper), asserting the documented
// status code and response-body shape on happy / empty / DB-error paths.
//
// Query regexps are byte-faithful to the source SQL (anchored on a stable
// fragment) so a query-text change surfaces as a test failure.
//
// Handlers covered here (all previously 0% in cmd/gateway):
//   RetentionPolicyAPIHandler.HandleGetRetentionPolicies
//   RetentionPolicyAPIHandler.HandleGetStorageUsage
//   Gateway.HandleGetLDAPSyncStatus
//   Gateway.handleListEnrollmentTokens
//   Gateway.HandleListAuditLog

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// --- RetentionPolicyAPIHandler.HandleGetRetentionPolicies -------------------

func TestHandleGetRetentionPolicies_Happy_ReturnsRows(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{
		"id", "table_name", "retention_days", "aggregation_tier",
		"enabled", "description", "last_cleanup_at", "created_at", "updated_at",
	}).AddRow(1, "client_traffic_raw", 7, "raw", true, "raw traffic", nil, time.Now(), time.Now())
	mock.ExpectQuery("FROM data_retention_policies").WillReturnRows(rows)

	h := NewRetentionPolicyAPIHandler(g.connectionPool.GetDB)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/retention/policies", nil)
	w := httptest.NewRecorder()
	h.HandleGetRetentionPolicies(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var policies []struct {
		TableName     string `json:"table_name"`
		RetentionDays int    `json:"retention_days"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &policies); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(policies) != 1 || policies[0].TableName != "client_traffic_raw" || policies[0].RetentionDays != 7 {
		t.Errorf("unexpected policies: %+v", policies)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleGetRetentionPolicies_Empty_ReturnsEmptyArray(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{
		"id", "table_name", "retention_days", "aggregation_tier",
		"enabled", "description", "last_cleanup_at", "created_at", "updated_at",
	}) // no rows
	mock.ExpectQuery("FROM data_retention_policies").WillReturnRows(rows)

	h := NewRetentionPolicyAPIHandler(g.connectionPool.GetDB)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleGetRetentionPolicies(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	// Must serialize as [] (not null).
	if body := w.Body.String(); !contains(body, "[]") {
		t.Errorf("expected empty array, got %s", body)
	}
}

func TestHandleGetRetentionPolicies_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM data_retention_policies").WillReturnError(sql.ErrConnDone)

	h := NewRetentionPolicyAPIHandler(g.connectionPool.GetDB)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleGetRetentionPolicies(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- RetentionPolicyAPIHandler.HandleGetStorageUsage ------------------------

func TestHandleGetStorageUsage_Happy_ReturnsRows(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{
		"schemaname", "tablename", "total_size", "total_bytes",
		"table_size", "table_bytes", "indexes_size", "indexes_bytes",
	}).AddRow("public", "agents", "1024 kB", int64(1048576), "512 kB", int64(524288), "512 kB", int64(524288))
	mock.ExpectQuery("FROM pg_tables").WillReturnRows(rows)

	h := NewRetentionPolicyAPIHandler(g.connectionPool.GetDB)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/retention/storage", nil)
	w := httptest.NewRecorder()
	h.HandleGetStorageUsage(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var usage []struct {
		TableName  string `json:"table_name"`
		TotalBytes int64  `json:"total_bytes"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &usage); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(usage) != 1 || usage[0].TableName != "agents" || usage[0].TotalBytes != 1048576 {
		t.Errorf("unexpected storage usage: %+v", usage)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleGetStorageUsage_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM pg_tables").WillReturnError(sql.ErrConnDone)

	h := NewRetentionPolicyAPIHandler(g.connectionPool.GetDB)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleGetStorageUsage(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleGetLDAPSyncStatus ----------------------------------------

func TestHandleGetLDAPSyncStatus_Happy_ReturnsStatus(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{
		"sync_running", "last_sync_at", "last_sync_result", "last_sync_error",
	}).AddRow(false, "2026-06-25T10:00:00", "success", "")
	mock.ExpectQuery("FROM ldap_configurations WHERE id = 1").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/ldap/sync/status", nil)
	w := httptest.NewRecorder()
	g.HandleGetLDAPSyncStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Data    struct {
			SyncRunning    bool    `json:"sync_running"`
			LastSyncAt     *string `json:"last_sync_at"`
			LastSyncResult string  `json:"last_sync_result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Data.SyncRunning || resp.Data.LastSyncResult != "success" ||
		resp.Data.LastSyncAt == nil || *resp.Data.LastSyncAt != "2026-06-25T10:00:00" {
		t.Errorf("unexpected sync status body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleGetLDAPSyncStatus_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM ldap_configurations WHERE id = 1").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetLDAPSyncStatus(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.handleListEnrollmentTokens -------------------------------------

func TestHandleListEnrollmentTokens_Happy_ComputesStats(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	cols := []string{
		"id", "token", "token_hint", "label", "created_by", "location", "agent_tags",
		"expires_at", "used_at", "used_by_agent_id", "used_from_ip",
		"max_uses", "use_count", "is_revoked", "created_at",
	}
	future := time.Now().Add(24 * time.Hour)
	past := time.Now().Add(-24 * time.Hour)
	rows := sqlmock.NewRows(cols).
		// active: not revoked, not expired, uses left
		AddRow(1, hashEnrollmentToken("tok-active"), "tive", "active", nil, "loc", "{}", future, nil, nil, nil, 5, 0, false, time.Now()).
		// used: not revoked, not expired, use_count >= max_uses
		AddRow(2, hashEnrollmentToken("tok-used"), "used", "used", nil, "loc", "{}", future, nil, nil, nil, 1, 1, false, time.Now()).
		// expired: not revoked, expired
		AddRow(3, hashEnrollmentToken("tok-expired"), "ired", "expired", nil, "loc", "{}", past, nil, nil, nil, 5, 0, false, time.Now()).
		// revoked: counted as none of the three
		AddRow(4, hashEnrollmentToken("tok-revoked"), "oked", "revoked", nil, "loc", "{}", future, nil, nil, nil, 5, 0, true, time.Now())
	mock.ExpectQuery("FROM agent_enrollment_tokens").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/enrollment/tokens", nil)
	w := httptest.NewRecorder()
	g.handleListEnrollmentTokens(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Total int `json:"total"`
		Stats struct {
			Active  int `json:"active"`
			Used    int `json:"used"`
			Expired int `json:"expired"`
		} `json:"stats"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Total != 4 || resp.Stats.Active != 1 || resp.Stats.Used != 1 || resp.Stats.Expired != 1 {
		t.Errorf("unexpected stats: total=%d %+v", resp.Total, resp.Stats)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleListEnrollmentTokens_Empty_ZeroStats(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	cols := []string{
		"id", "token", "token_hint", "label", "created_by", "location", "agent_tags",
		"expires_at", "used_at", "used_by_agent_id", "used_from_ip",
		"max_uses", "use_count", "is_revoked", "created_at",
	}
	mock.ExpectQuery("FROM agent_enrollment_tokens").WillReturnRows(sqlmock.NewRows(cols))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleListEnrollmentTokens(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if body := w.Body.String(); !contains(body, `"total":0`) {
		t.Errorf("expected total 0, got %s", body)
	}
}

func TestHandleListEnrollmentTokens_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM agent_enrollment_tokens").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.handleListEnrollmentTokens(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- Gateway.HandleListAuditLog ---------------------------------------------
//
// The handler runs a COUNT query (its Scan error is intentionally ignored) and
// then the paginated list query. The happy path registers both; the error path
// fails the list query (the only one whose error produces a 500).

func TestHandleListAuditLog_Happy_ReturnsEvents(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	eventCols := []string{
		"id", "user_id", "email", "action", "ip_address", "user_agent",
		"success", "error_message", "metadata", "created_at", "event_type",
	}
	mock.ExpectQuery("ORDER BY created_at DESC").
		WillReturnRows(sqlmock.NewRows(eventCols).AddRow(
			"evt-1", "user-1", "a@example.com", "login",
			"10.0.0.1", "agent/1", true, "", []byte(`{"k":"v"}`), time.Now(), "auth_login",
		))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/audit", nil)
	w := httptest.NewRecorder()
	g.HandleListAuditLog(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Total   int  `json:"total"`
		Limit   int  `json:"limit"`
		Events  []struct {
			ID       string `json:"id"`
			Action   string `json:"action"`
			Metadata struct {
				K string `json:"k"`
			} `json:"metadata"`
		} `json:"events"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success || resp.Total != 1 || resp.Limit != 50 || len(resp.Events) != 1 ||
		resp.Events[0].ID != "evt-1" || resp.Events[0].Metadata.K != "v" {
		t.Errorf("unexpected audit log body: %+v", resp)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestHandleListAuditLog_Empty_ReturnsEmptyEvents(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	eventCols := []string{
		"id", "user_id", "email", "action", "ip_address", "user_agent",
		"success", "error_message", "metadata", "created_at", "event_type",
	}
	mock.ExpectQuery("ORDER BY created_at DESC").WillReturnRows(sqlmock.NewRows(eventCols))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListAuditLog(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	// events must serialize as [] (not null) and total 0.
	if body := w.Body.String(); !contains(body, `"events":[]`) || !contains(body, `"total":0`) {
		t.Errorf("expected empty events array + total 0, got %s", body)
	}
}

func TestHandleListAuditLog_ListQueryError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	// COUNT error is swallowed by the handler; the list query error drives the 500.
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery("ORDER BY created_at DESC").WillReturnError(sql.ErrConnDone)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleListAuditLog(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}
