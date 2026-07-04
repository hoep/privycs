package main

// Coverage tests for dead_letter_queue_api.go (parseDLQFilter branches not
// already exercised by dead_letter_queue_api_coverage_test.go /
// dead_letter_queue_api_validation_test.go) and dns_sync_api.go (agent-mismatch,
// exec-error, decrypt/fetch-error, and success branches not already covered by
// p2dnssyncapi_p2_test.go / handler_coverage_dns_settings_test.go).
//
// All DB access goes through sqlmock (no real database); the DNS "fetch"
// branches either use an invalid source type (no network at all) or a closed
// local loopback port (fails fast with connection-refused, no real network).
// Success paths that would spawn the background PushDNSConfigToAgent /
// DNS-repush goroutine (HandleDeleteDNSSyncSource success, pullDNSSyncSource
// success) are intentionally NOT exercised here: that goroutine issues a
// second, unsynchronized query against the same sqlmock instance used by the
// foreground assertions, which is unsafe with sqlmock's non-concurrent design.
// t.Parallel() is deliberately never used: execCommand and sqlmock state are
// process-global per existing project convention for this test group.

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// ---------------------------------------------------------------------------
// shared helpers
// ---------------------------------------------------------------------------

// dlqdnsBoom is a generic sentinel DB error distinct from sql.ErrNoRows.
var dlqdnsBoom = errors.New("gwcov synthetic db error")

// dlqdnsGateway builds a *Gateway wired to a sqlmock-backed DatabaseManager and
// a real (DB-less) AgentKeyManager so password encryption succeeds without
// touching a database.
func dlqdnsGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager:       &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agentKeyManager: NewAgentKeyManager(nil, "gwcov-test-master-key"),
	}, mock
}

// dlqdnsSourceCols mirrors dnsSyncSourceColumns' scan order in
// internal/gateway/repository/dns_sync.go: id, agent_id, type, url, username,
// credential_encrypted, priority, enabled, sync_interval_seconds,
// last_sync_at, last_sync_status, last_error, created_at, updated_at.
var dlqdnsSourceCols = []string{
	"id", "agent_id", "type", "url", "username",
	"credential_encrypted", "priority", "enabled", "sync_interval_seconds",
	"last_sync_at", "last_sync_status", "last_error",
	"created_at", "updated_at",
}

// ---------------------------------------------------------------------------
// dead_letter_queue_api.go -- parseDLQFilter branch coverage
// ---------------------------------------------------------------------------

func dlqdnsDLQHandlers() *DLQAPIHandlers {
	return &DLQAPIHandlers{}
}

func TestGwcovParseDLQFilter_InvalidCommandID(t *testing.T) {
	h := dlqdnsDLQHandlers()
	req := httptest.NewRequest(http.MethodGet, "/x?command_id=not-a-uuid", nil)
	if _, err := h.parseDLQFilter(req); err == nil {
		t.Fatal("expected error for invalid command_id")
	}
}

func TestGwcovParseDLQFilter_InvalidMinRetryCount(t *testing.T) {
	h := dlqdnsDLQHandlers()
	req := httptest.NewRequest(http.MethodGet, "/x?min_retry_count=abc", nil)
	if _, err := h.parseDLQFilter(req); err == nil {
		t.Fatal("expected error for invalid min_retry_count")
	}
}

func TestGwcovParseDLQFilter_InvalidMaxRetryCount(t *testing.T) {
	h := dlqdnsDLQHandlers()
	req := httptest.NewRequest(http.MethodGet, "/x?max_retry_count=abc", nil)
	if _, err := h.parseDLQFilter(req); err == nil {
		t.Fatal("expected error for invalid max_retry_count")
	}
}

func TestGwcovParseDLQFilter_InvalidCreatedAfter(t *testing.T) {
	h := dlqdnsDLQHandlers()
	req := httptest.NewRequest(http.MethodGet, "/x?created_after=not-a-time", nil)
	if _, err := h.parseDLQFilter(req); err == nil {
		t.Fatal("expected error for invalid created_after")
	}
}

func TestGwcovParseDLQFilter_InvalidCreatedBefore(t *testing.T) {
	h := dlqdnsDLQHandlers()
	req := httptest.NewRequest(http.MethodGet, "/x?created_before=not-a-time", nil)
	if _, err := h.parseDLQFilter(req); err == nil {
		t.Fatal("expected error for invalid created_before")
	}
}

func TestGwcovParseDLQFilter_InvalidOffset(t *testing.T) {
	h := dlqdnsDLQHandlers()
	req := httptest.NewRequest(http.MethodGet, "/x?offset=-1", nil)
	if _, err := h.parseDLQFilter(req); err == nil {
		t.Fatal("expected error for negative offset")
	}
}

func TestGwcovParseDLQFilter_LimitOutOfRange(t *testing.T) {
	h := dlqdnsDLQHandlers()
	req := httptest.NewRequest(http.MethodGet, "/x?limit=5000", nil)
	if _, err := h.parseDLQFilter(req); err == nil {
		t.Fatal("expected error for out-of-range limit")
	}
}

func TestGwcovParseDLQFilter_FullValidSet(t *testing.T) {
	h := dlqdnsDLQHandlers()
	q := "/x?command_id=aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee" +
		"&command_type=deploy&agent_id=agent-1&user_id=user-1&status=pending" +
		"&min_retry_count=1&max_retry_count=5" +
		"&created_after=2024-01-01T00:00:00Z&created_before=2024-12-31T00:00:00Z" +
		"&limit=50&offset=10&sort_by=created_at&sort_order=desc"
	req := httptest.NewRequest(http.MethodGet, q, nil)
	filter, err := h.parseDLQFilter(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filter.CommandID == nil {
		t.Error("expected CommandID to be set")
	}
	if filter.CommandType != "deploy" || filter.AgentID != "agent-1" || filter.UserID != "user-1" {
		t.Errorf("string filters not parsed correctly: %+v", filter)
	}
	if filter.Status != DLQStatus("pending") {
		t.Errorf("status = %q, want pending", filter.Status)
	}
	if filter.MinRetryCount == nil || *filter.MinRetryCount != 1 {
		t.Errorf("MinRetryCount = %v, want 1", filter.MinRetryCount)
	}
	if filter.MaxRetryCount == nil || *filter.MaxRetryCount != 5 {
		t.Errorf("MaxRetryCount = %v, want 5", filter.MaxRetryCount)
	}
	if filter.CreatedAfter == nil || filter.CreatedBefore == nil {
		t.Error("expected CreatedAfter/CreatedBefore to be set")
	}
	if filter.Limit != 50 || filter.Offset != 10 {
		t.Errorf("pagination = limit=%d offset=%d, want 50/10", filter.Limit, filter.Offset)
	}
	if filter.SortBy != "created_at" || filter.SortOrder != "desc" {
		t.Errorf("sort = %q/%q, want created_at/desc", filter.SortBy, filter.SortOrder)
	}
}

func TestGwcovParseDLQFilter_DefaultLimitWhenAbsent(t *testing.T) {
	h := dlqdnsDLQHandlers()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	filter, err := h.parseDLQFilter(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filter.Limit != 100 {
		t.Errorf("default Limit = %d, want 100", filter.Limit)
	}
}

// End-to-end sanity check that an invalid filter parameter propagates through
// HandleListEntries as a 400, using a query param not already exercised by
// dead_letter_queue_api_coverage_test.go (limit=notanumber).
func TestGwcovHandleListEntries_InvalidCreatedAfter_400(t *testing.T) {
	h := dlqdnsDLQHandlers()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/dlq/entries?created_after=nope", nil)
	w := httptest.NewRecorder()
	h.HandleListEntries(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// dns_sync_api.go -- HandleListDNSSyncSources / HandleListSyncedDNSRecords
// success paths (not covered elsewhere)
// ---------------------------------------------------------------------------

func TestGwcovListDNSSyncSources_Success(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	mock.ExpectQuery("dns_sync_sources").WillReturnRows(
		sqlmock.NewRows(dlqdnsSourceCols).AddRow(
			1, "agent-1", "adguard", "http://10.0.0.1", "admin",
			"", 100, true, 900,
			nil, "ok", "",
			now, now,
		),
	)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agents/agent-1/dns/sync-sources", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleListDNSSyncSources(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total":1`) {
		t.Errorf("body = %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleCreateDNSSyncSource -- success (no goroutine spawned on this path)
// ---------------------------------------------------------------------------

func TestGwcovCreateDNSSyncSource_Success(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	mock.ExpectQuery("INSERT INTO dns_sync_sources").WillReturnRows(
		sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(42, now, now),
	)

	body := `{"type":"adguard","url":"http://10.0.0.1","password":"secret"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/agent-1/dns/sync-sources", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDNSSyncSource(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("body = %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateDNSSyncSource
// ---------------------------------------------------------------------------

func TestGwcovUpdateDNSSyncSource_NotFound_404(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	mock.ExpectQuery("dns_sync_sources").WillReturnError(sql.ErrNoRows)

	body := `{"type":"adguard","url":"http://10.0.0.1"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/agents/agent-1/dns/sync-sources/1", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateDNSSyncSource(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGwcovUpdateDNSSyncSource_AgentMismatch_404(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	mock.ExpectQuery("dns_sync_sources").WillReturnRows(
		sqlmock.NewRows(dlqdnsSourceCols).AddRow(
			1, "other-agent", "adguard", "http://10.0.0.1", "",
			"", 100, true, 900,
			nil, "", "",
			now, now,
		),
	)

	body := `{"type":"adguard","url":"http://10.0.0.1"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/agents/agent-1/dns/sync-sources/1", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateDNSSyncSource(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "not found for this agent") {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestGwcovUpdateDNSSyncSource_ExecError_500(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	mock.ExpectQuery("dns_sync_sources").WillReturnRows(
		sqlmock.NewRows(dlqdnsSourceCols).AddRow(
			1, "agent-1", "adguard", "http://10.0.0.1", "",
			"", 100, true, 900,
			nil, "", "",
			now, now,
		),
	)
	mock.ExpectExec("dns_sync_sources").WillReturnError(dlqdnsBoom)

	body := `{"type":"adguard","url":"http://10.0.0.1"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/agents/agent-1/dns/sync-sources/1", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateDNSSyncSource(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGwcovUpdateDNSSyncSource_NoRowsAffected_404(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	mock.ExpectQuery("dns_sync_sources").WillReturnRows(
		sqlmock.NewRows(dlqdnsSourceCols).AddRow(
			1, "agent-1", "adguard", "http://10.0.0.1", "",
			"", 100, true, 900,
			nil, "", "",
			now, now,
		),
	)
	mock.ExpectExec("dns_sync_sources").WillReturnResult(sqlmock.NewResult(0, 0))

	body := `{"type":"adguard","url":"http://10.0.0.1"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/agents/agent-1/dns/sync-sources/1", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateDNSSyncSource(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGwcovUpdateDNSSyncSource_SuccessNoPassword(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	mock.ExpectQuery("dns_sync_sources").WillReturnRows(
		sqlmock.NewRows(dlqdnsSourceCols).AddRow(
			1, "agent-1", "adguard", "http://10.0.0.1", "",
			"", 100, true, 900,
			nil, "", "",
			now, now,
		),
	)
	mock.ExpectExec("dns_sync_sources").WillReturnResult(sqlmock.NewResult(0, 1))

	body := `{"type":"adguard","url":"http://10.0.0.2"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/agents/agent-1/dns/sync-sources/1", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateDNSSyncSource(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Sync source updated") {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestGwcovUpdateDNSSyncSource_SuccessWithPassword(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	mock.ExpectQuery("dns_sync_sources").WillReturnRows(
		sqlmock.NewRows(dlqdnsSourceCols).AddRow(
			1, "agent-1", "adguard", "http://10.0.0.1", "",
			"", 100, true, 900,
			nil, "", "",
			now, now,
		),
	)
	mock.ExpectExec("dns_sync_sources").WillReturnResult(sqlmock.NewResult(0, 1))

	body := `{"type":"adguard","url":"http://10.0.0.2","password":"newpass"}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/agents/agent-1/dns/sync-sources/1", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateDNSSyncSource(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleDeleteDNSSyncSource -- error branches only (success spawns a
// background PushDNSConfigToAgent goroutine against the same sqlmock DB,
// intentionally not exercised here -- see file header).
// ---------------------------------------------------------------------------

func TestGwcovDeleteDNSSyncSource_NotFound_404(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	mock.ExpectQuery("dns_sync_sources").WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/agents/agent-1/dns/sync-sources/1", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleDeleteDNSSyncSource(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGwcovDeleteDNSSyncSource_AgentMismatch_404(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	mock.ExpectQuery("dns_sync_sources").WillReturnRows(
		sqlmock.NewRows(dlqdnsSourceCols).AddRow(
			1, "other-agent", "adguard", "http://10.0.0.1", "",
			"", 100, true, 900,
			nil, "", "",
			now, now,
		),
	)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/agents/agent-1/dns/sync-sources/1", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleDeleteDNSSyncSource(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGwcovDeleteDNSSyncSource_ExecError_500(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	mock.ExpectQuery("dns_sync_sources").WillReturnRows(
		sqlmock.NewRows(dlqdnsSourceCols).AddRow(
			1, "agent-1", "adguard", "http://10.0.0.1", "",
			"", 100, true, 900,
			nil, "", "",
			now, now,
		),
	)
	mock.ExpectExec("DELETE FROM dns_sync_sources").WillReturnError(dlqdnsBoom)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/agents/agent-1/dns/sync-sources/1", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleDeleteDNSSyncSource(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGwcovDeleteDNSSyncSource_NoRowsAffected_404(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	mock.ExpectQuery("dns_sync_sources").WillReturnRows(
		sqlmock.NewRows(dlqdnsSourceCols).AddRow(
			1, "agent-1", "adguard", "http://10.0.0.1", "",
			"", 100, true, 900,
			nil, "", "",
			now, now,
		),
	)
	mock.ExpectExec("DELETE FROM dns_sync_sources").WillReturnResult(sqlmock.NewResult(0, 0))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/agents/agent-1/dns/sync-sources/1", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleDeleteDNSSyncSource(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleSyncDNSSourceNow -- error/no-match branches only; the fetch-error
// case exercises pullDNSSyncSource's error path without spawning the
// success-only push goroutine.
// ---------------------------------------------------------------------------

func TestGwcovSyncDNSSourceNow_NotFound_404(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	mock.ExpectQuery("dns_sync_sources").WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/agent-1/dns/sync-sources/1/sync-now", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleSyncDNSSourceNow(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGwcovSyncDNSSourceNow_AgentMismatch_404(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	mock.ExpectQuery("dns_sync_sources").WillReturnRows(
		sqlmock.NewRows(dlqdnsSourceCols).AddRow(
			1, "other-agent", "adguard", "http://10.0.0.1", "",
			"", 100, true, 900,
			nil, "", "",
			now, now,
		),
	)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/agent-1/dns/sync-sources/1/sync-now", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleSyncDNSSourceNow(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGwcovSyncDNSSourceNow_FetchError_200WithErrorPayload(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	now := time.Now()
	// type "unsupported" makes fetchDNSSyncSource fail immediately -- no
	// network call at all.
	mock.ExpectQuery("dns_sync_sources").WillReturnRows(
		sqlmock.NewRows(dlqdnsSourceCols).AddRow(
			1, "agent-1", "unsupported", "http://10.0.0.1", "",
			"", 100, true, 900,
			nil, "", "",
			now, now,
		),
	)
	mock.ExpectExec("dns_sync_sources").WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/agent-1/dns/sync-sources/1/sync-now", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	w := httptest.NewRecorder()
	g.HandleSyncDNSSourceNow(w, req)

	// This endpoint always answers 200 with the operation result in the body,
	// even when the underlying pull failed.
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "unsupported dns sync source type") {
		t.Errorf("body = %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// pullDNSSyncSource -- direct unit coverage of the decrypt-error and
// fetch-error branches (both hermetic: no network, no success-goroutine).
// ---------------------------------------------------------------------------

func TestGwcovPullDNSSyncSource_DecryptError(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	mock.ExpectExec("dns_sync_sources").WillReturnResult(sqlmock.NewResult(0, 1))

	src := repository.DNSSyncSource{
		ID: 7, AgentID: "agent-1", Type: "adguard", URL: "http://10.0.0.1",
		CredentialEncrypted: "not-valid-encrypted-blob",
	}
	fetched, err := g.pullDNSSyncSource(context.Background(), src)
	if err == nil {
		t.Fatal("expected decrypt error")
	}
	if fetched != 0 {
		t.Errorf("fetched = %d, want 0", fetched)
	}
	if !strings.Contains(err.Error(), "decrypt") {
		t.Errorf("error = %v, want decrypt-related", err)
	}
}

func TestGwcovPullDNSSyncSource_FetchError(t *testing.T) {
	g, mock := dlqdnsGateway(t)
	mock.ExpectExec("dns_sync_sources").WillReturnResult(sqlmock.NewResult(0, 1))

	src := repository.DNSSyncSource{
		ID: 7, AgentID: "agent-1", Type: "unsupported", URL: "http://10.0.0.1",
	}
	fetched, err := g.pullDNSSyncSource(context.Background(), src)
	if err == nil {
		t.Fatal("expected fetch error")
	}
	if fetched != 0 {
		t.Errorf("fetched = %d, want 0", fetched)
	}
	if !strings.Contains(err.Error(), "unsupported dns sync source type") {
		t.Errorf("error = %v", err)
	}
}

// ---------------------------------------------------------------------------
// validateDNSSyncSourceRequest / valueOr / valueOrBool -- pure function
// branch coverage.
// ---------------------------------------------------------------------------

func TestGwcovValidateDNSSyncSourceRequest_NegativePriority(t *testing.T) {
	neg := -1
	req := &dnsSyncSourceRequest{Type: "adguard", URL: "http://x", Priority: &neg}
	if _, ok := validateDNSSyncSourceRequest(req); ok {
		t.Fatal("expected validation failure for negative priority")
	}
}

func TestGwcovValidateDNSSyncSourceRequest_TooShortInterval(t *testing.T) {
	tooShort := 5
	req := &dnsSyncSourceRequest{Type: "pihole", URL: "http://x", SyncIntervalSeconds: &tooShort}
	if _, ok := validateDNSSyncSourceRequest(req); ok {
		t.Fatal("expected validation failure for too-short sync interval")
	}
}

func TestGwcovValidateDNSSyncSourceRequest_Valid(t *testing.T) {
	req := &dnsSyncSourceRequest{Type: "PiHole", URL: "http://x"}
	if _, ok := validateDNSSyncSourceRequest(req); !ok {
		t.Fatal("expected validation success")
	}
}

func TestGwcovValueOr(t *testing.T) {
	v := 5
	if got := valueOr(&v, 99); got != 5 {
		t.Errorf("valueOr with non-nil = %d, want 5", got)
	}
	if got := valueOr(nil, 99); got != 99 {
		t.Errorf("valueOr with nil = %d, want 99", got)
	}
}

func TestGwcovValueOrBool(t *testing.T) {
	b := true
	if got := valueOrBool(&b, false); got != true {
		t.Errorf("valueOrBool with non-nil = %v, want true", got)
	}
	if got := valueOrBool(nil, true); got != true {
		t.Errorf("valueOrBool with nil = %v, want true", got)
	}
}
