package main

// Handler-level coverage tests for threat_intel_api.go.
//
// The handlers route through g.threatIntelService (*ThreatIntelService). We
// construct that service value DIRECTLY (NOT via NewThreatIntelService, which
// spawns a cleanupExpiredCache goroutine) with all upstream providers disabled
// in its in-memory settings. With every provider disabled, Lookup short-circuits
// to "no threat intelligence services configured" BEFORE any outbound HTTP call,
// so no real network is touched. Settings/Status read in-memory state only.
// The synchronous DB branches (UpdateSettings, ClearCache) use a sqlmock *sql.DB.
//
// All helpers/tests are prefixed `tiaCov` to avoid collision with existing
// helpers (newSQLMockDBManager, covWithClaims, newHandlerCovGateway, reqWithClaims).

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// tiaCovService builds a ThreatIntelService directly (no goroutine) with all
// providers disabled. getDB returns the supplied *sql.DB (may be nil).
func tiaCovService(db *sql.DB) *ThreatIntelService {
	return &ThreatIntelService{
		cache:      make(map[string]*ThreatIntelResult),
		cacheTTL:   24 * time.Hour,
		rateLimits: make(map[string]*ThreatIntelRateLimit),
		settings: &ThreatIntelSettings{
			CacheTTLHours: DefaultCacheTTLHours,
			// All *Enabled flags default to false -> Lookup returns
			// "not configured" and never performs a network call.
		},
		httpClient: &http.Client{Timeout: time.Second},
		getDB:      func() *sql.DB { return db },
	}
}

// tiaCovGateway returns a Gateway whose threatIntelService is configured as above.
func tiaCovGateway(db *sql.DB) *Gateway {
	return &Gateway{threatIntelService: tiaCovService(db)}
}

// tiaCovMock returns a sqlmock *sql.DB plus its controller.
func tiaCovMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

func tiaCovDecode(t *testing.T, body []byte) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("response not JSON: %v (%s)", err, string(body))
	}
	return m
}

// ---------------------------------------------------------------------------
// handleThreatIntelLookup
// ---------------------------------------------------------------------------

func TestTiaCovLookup_MissingIP_400(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	rec := httptest.NewRecorder()
	g.handleThreatIntelLookup(rec, httptest.NewRequest(http.MethodGet, "/lookup", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing ip: want 400, got %d", rec.Code)
	}
}

func TestTiaCovLookup_PrivateIP_400(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	rec := httptest.NewRecorder()
	g.handleThreatIntelLookup(rec, httptest.NewRequest(http.MethodGet, "/lookup?ip=10.0.0.1", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("private ip: want 400, got %d", rec.Code)
	}
}

func TestTiaCovLookup_NoServicesConfigured_500(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	rec := httptest.NewRecorder()
	// Public IP, but no providers enabled. The service returns
	// "no threat intelligence services configured", which does NOT contain the
	// substring "not configured" that the handler special-cases, so the handler
	// falls through to its generic 500 "Lookup failed" branch. No network call
	// happens because Lookup short-circuits before contacting any provider.
	g.handleThreatIntelLookup(rec, httptest.NewRequest(http.MethodGet, "/lookup?ip=8.8.8.8", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("no services configured: want 500, got %d (%s)", rec.Code, rec.Body.String())
	}
	m := tiaCovDecode(t, rec.Body.Bytes())
	if m["success"] != false {
		t.Fatalf("expected success=false, got %v", m["success"])
	}
}

// ---------------------------------------------------------------------------
// handleThreatIntelBatchLookup
// ---------------------------------------------------------------------------

func TestTiaCovBatch_InvalidJSON_400(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/batch", bytes.NewBufferString("{bad"))
	g.handleThreatIntelBatchLookup(rec, r)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid json: want 400, got %d", rec.Code)
	}
}

func TestTiaCovBatch_EmptyIPs_400(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/batch", bytes.NewBufferString(`{"ips":[]}`))
	g.handleThreatIntelBatchLookup(rec, r)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty ips: want 400, got %d", rec.Code)
	}
}

func TestTiaCovBatch_TooManyIPs_400(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	ips := make([]string, 101)
	for i := range ips {
		ips[i] = "8.8.8.8"
	}
	payload, _ := json.Marshal(ThreatIntelBatchLookupRequest{IPs: ips})
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/batch", bytes.NewReader(payload))
	g.handleThreatIntelBatchLookup(rec, r)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("too many ips: want 400, got %d", rec.Code)
	}
}

func TestTiaCovBatch_PrivateIPs_200Skipped(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	// Private IPs are skipped by BulkLookup before any network call.
	payload, _ := json.Marshal(ThreatIntelBatchLookupRequest{IPs: []string{"10.0.0.1", "192.168.1.1"}})
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/batch", bytes.NewReader(payload))
	g.handleThreatIntelBatchLookup(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("batch private: want 200, got %d", rec.Code)
	}
	m := tiaCovDecode(t, rec.Body.Bytes())
	if _, ok := m["results"]; !ok {
		t.Fatalf("expected results key in response: %s", rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleGetThreatIntelSettings / handleThreatIntelStatus
// ---------------------------------------------------------------------------

func TestTiaCovGetSettings_200(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	rec := httptest.NewRecorder()
	g.handleGetThreatIntelSettings(rec, httptest.NewRequest(http.MethodGet, "/settings", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("get settings: want 200, got %d", rec.Code)
	}
	m := tiaCovDecode(t, rec.Body.Bytes())
	if m["success"] != true {
		t.Fatalf("expected success=true, got %v", m["success"])
	}
	if _, ok := m["settings"]; !ok {
		t.Fatalf("expected settings key: %s", rec.Body.String())
	}
}

func TestTiaCovStatus_200(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	rec := httptest.NewRecorder()
	g.handleThreatIntelStatus(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status: want 200, got %d", rec.Code)
	}
	m := tiaCovDecode(t, rec.Body.Bytes())
	if m["success"] != true {
		t.Fatalf("expected success=true, got %v", m["success"])
	}
}

// ---------------------------------------------------------------------------
// handleUpdateThreatIntelSettings
// ---------------------------------------------------------------------------

func TestTiaCovUpdateSettings_InvalidJSON_400(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPut, "/settings", bytes.NewBufferString("{bad"))
	g.handleUpdateThreatIntelSettings(rec, r)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid json: want 400, got %d", rec.Code)
	}
}

func TestTiaCovUpdateSettings_BadTTL_400(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	ttl := 999
	payload, _ := json.Marshal(ThreatIntelSettingsRequest{CacheTTLHours: &ttl})
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPut, "/settings", bytes.NewReader(payload))
	g.handleUpdateThreatIntelSettings(rec, r)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad ttl: want 400, got %d", rec.Code)
	}
}

func TestTiaCovUpdateSettings_DBError_500(t *testing.T) {
	t.Parallel()
	db, mock := tiaCovMock(t)
	g := tiaCovGateway(db)
	mock.ExpectExec("UPDATE threat_intel_settings").WillReturnError(sql.ErrConnDone)

	enabled := true
	payload, _ := json.Marshal(ThreatIntelSettingsRequest{AbuseIPDBEnabled: &enabled})
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPut, "/settings", bytes.NewReader(payload))
	g.handleUpdateThreatIntelSettings(rec, r)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("db error: want 500, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// handleClearThreatIntelCache
// ---------------------------------------------------------------------------

func TestTiaCovClearCache_DBError_500(t *testing.T) {
	t.Parallel()
	db, mock := tiaCovMock(t)
	g := tiaCovGateway(db)
	mock.ExpectExec("DELETE FROM threat_intel_cache").WillReturnError(sql.ErrConnDone)

	rec := httptest.NewRecorder()
	g.handleClearThreatIntelCache(rec, httptest.NewRequest(http.MethodDelete, "/cache", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("clear cache db error: want 500, got %d", rec.Code)
	}
}

func TestTiaCovClearCache_OK_200(t *testing.T) {
	t.Parallel()
	db, mock := tiaCovMock(t)
	g := tiaCovGateway(db)
	mock.ExpectExec("DELETE FROM threat_intel_cache").WillReturnResult(sqlmock.NewResult(0, 1))

	rec := httptest.NewRecorder()
	g.handleClearThreatIntelCache(rec, httptest.NewRequest(http.MethodDelete, "/cache", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("clear cache ok: want 200, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// handleTestThreatIntelConnection
// ---------------------------------------------------------------------------

func TestTiaCovTestConnection_NotConfigured_200Fail(t *testing.T) {
	t.Parallel()
	g := tiaCovGateway(nil)
	rec := httptest.NewRecorder()
	// 8.8.8.8 is public; with no providers enabled Lookup errors before
	// any network call -> handler emits success=false (HTTP 200).
	g.handleTestThreatIntelConnection(rec, httptest.NewRequest(http.MethodPost, "/test", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("test connection: want 200, got %d", rec.Code)
	}
	m := tiaCovDecode(t, rec.Body.Bytes())
	if m["success"] != false {
		t.Fatalf("expected success=false (not configured), got %v", m["success"])
	}
}
