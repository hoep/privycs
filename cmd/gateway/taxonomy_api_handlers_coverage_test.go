package main

// Coverage tests for taxonomy_api_handlers.go.
//
// These are pure HTTP handlers over the TaxonomyRepository. They validate
// agent_id / domain / source inputs, then delegate to sqlmock-backed repo
// queries. Tests drive the validation branches (400s), the repo-error branch
// (500), and the happy paths. The classify happy path exercises the
// sql.ErrNoRows default-classification fallback so no brittle column scan is
// required. No real DB, no network, no exec.
//
// Unique prefix: txh*. Reuses no existing helpers besides the repository
// constructor under test.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// txhHandler builds a TaxonomyAPIHandler whose repo uses the sqlmock DB.
func txhHandler(t *testing.T) (*TaxonomyAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewTaxonomyAPIHandler(func() *sql.DB { return db }), mock
}

// txhValidDomain is one of the six taxonomy domains accepted by ValidDomains().
const txhValidDomain = "POLICY & REPUTATION"

// txhCategoriesReq builds a GET request for HandleGetCategories with the domain
// safely URL-encoded into the query string (the domain contains spaces and an
// ampersand which would otherwise corrupt the raw request line).
func txhCategoriesReq(domain string) *http.Request {
	u := "/api/v1/taxonomy/categories?domain=" + url.QueryEscape(domain)
	return httptest.NewRequest(http.MethodGet, u, nil)
}

func txhBodyError(t *testing.T, body []byte) string {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("decode error body: %v (%s)", err, string(body))
	}
	if msg, ok := m["message"].(string); ok {
		return msg
	}
	return ""
}

// ---------------------------------------------------------------------------
// HandleGetDomains
// ---------------------------------------------------------------------------

func TestTxh_GetDomains_MissingAgentID(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/taxonomy/domains", nil)
	rr := httptest.NewRecorder()
	h.HandleGetDomains(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if msg := txhBodyError(t, rr.Body.Bytes()); msg != "agent_id is required" {
		t.Errorf("message = %q", msg)
	}
}

func TestTxh_GetDomains_InvalidAgentID(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/taxonomy/domains?agent_id=bad%20id%21", nil)
	rr := httptest.NewRecorder()
	h.HandleGetDomains(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if msg := txhBodyError(t, rr.Body.Bytes()); msg != "invalid agent_id format" {
		t.Errorf("message = %q", msg)
	}
}

func TestTxh_GetDomains_RepoError(t *testing.T) {
	h, mock := txhHandler(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).
		WithArgs("agent-1").
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/taxonomy/domains?agent_id=agent-1", nil)
	rr := httptest.NewRecorder()
	h.HandleGetDomains(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

func TestTxh_GetDomains_Success(t *testing.T) {
	h, mock := txhHandler(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{
			"threat_domain", "description", "icon",
			"category_count", "alert_count", "decision_count", "highest_severity",
		}).AddRow(txhValidDomain, "policy violations", "shield", 5, 200, 150, "medium"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/taxonomy/domains?agent_id=agent-1", nil)
	rr := httptest.NewRecorder()
	h.HandleGetDomains(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["count"].(float64) != 1 {
		t.Errorf("count = %v", resp["count"])
	}
}

// ---------------------------------------------------------------------------
// HandleGetDomainStatistics
// ---------------------------------------------------------------------------

func txhStatsReq(domain, query string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/taxonomy/domains/x"+query, nil)
	return mux.SetURLVars(req, map[string]string{"domain": domain})
}

func TestTxh_DomainStatistics_MissingDomainVar(t *testing.T) {
	h, _ := txhHandler(t)
	rr := httptest.NewRecorder()
	h.HandleGetDomainStatistics(rr, txhStatsReq("", "?agent_id=agent-1"))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if msg := txhBodyError(t, rr.Body.Bytes()); msg != "domain is required" {
		t.Errorf("message = %q", msg)
	}
}

func TestTxh_DomainStatistics_MissingAgentID(t *testing.T) {
	h, _ := txhHandler(t)
	rr := httptest.NewRecorder()
	h.HandleGetDomainStatistics(rr, txhStatsReq(txhValidDomain, ""))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if msg := txhBodyError(t, rr.Body.Bytes()); msg != "agent_id is required" {
		t.Errorf("message = %q", msg)
	}
}

func TestTxh_DomainStatistics_InvalidAgentID(t *testing.T) {
	h, _ := txhHandler(t)
	rr := httptest.NewRecorder()
	h.HandleGetDomainStatistics(rr, txhStatsReq(txhValidDomain, "?agent_id=a%20b"))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if msg := txhBodyError(t, rr.Body.Bytes()); msg != "invalid agent_id format" {
		t.Errorf("message = %q", msg)
	}
}

func TestTxh_DomainStatistics_InvalidDomainName(t *testing.T) {
	h, _ := txhHandler(t)
	rr := httptest.NewRecorder()
	h.HandleGetDomainStatistics(rr, txhStatsReq("NOPE", "?agent_id=agent-1"))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if msg := txhBodyError(t, rr.Body.Bytes()); msg != "invalid domain name" {
		t.Errorf("message = %q", msg)
	}
}

func TestTxh_DomainStatistics_RepoError(t *testing.T) {
	h, mock := txhHandler(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).
		WithArgs("agent-1", txhValidDomain).
		WillReturnError(errors.New("db down"))

	rr := httptest.NewRecorder()
	h.HandleGetDomainStatistics(rr, txhStatsReq(txhValidDomain, "?agent_id=agent-1"))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

func TestTxh_DomainStatistics_Success(t *testing.T) {
	h, mock := txhHandler(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).
		WithArgs("agent-1", txhValidDomain).
		WillReturnRows(sqlmock.NewRows([]string{
			"threat_domain", "description", "icon",
			"category_count", "alert_count", "decision_count", "highest_severity",
		}).AddRow(txhValidDomain, "policy violations", "shield", 5, 200, 150, "high"))

	rr := httptest.NewRecorder()
	h.HandleGetDomainStatistics(rr, txhStatsReq(txhValidDomain, "?agent_id=agent-1"))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var d ThreatDomain
	if err := json.Unmarshal(rr.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d.Domain != txhValidDomain || d.HighestSeverity != "high" {
		t.Errorf("domain = %+v", d)
	}
}

// ---------------------------------------------------------------------------
// HandleGetCategories (domain from query param)
// ---------------------------------------------------------------------------

func TestTxh_GetCategories_MissingDomain(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/taxonomy/categories", nil)
	rr := httptest.NewRecorder()
	h.HandleGetCategories(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if msg := txhBodyError(t, rr.Body.Bytes()); msg != "domain is required" {
		t.Errorf("message = %q", msg)
	}
}

func TestTxh_GetCategories_InvalidDomain(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/taxonomy/categories?domain=NOPE", nil)
	rr := httptest.NewRecorder()
	h.HandleGetCategories(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if msg := txhBodyError(t, rr.Body.Bytes()); msg != "invalid domain name" {
		t.Errorf("message = %q", msg)
	}
}

func TestTxh_GetCategories_RepoError(t *testing.T) {
	h, mock := txhHandler(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).
		WithArgs(txhValidDomain).
		WillReturnError(errors.New("query failed"))

	rr := httptest.NewRecorder()
	h.HandleGetCategories(rr, txhCategoriesReq(txhValidDomain))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

func TestTxh_GetCategories_SuccessEmpty(t *testing.T) {
	h, mock := txhHandler(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).
		WithArgs(txhValidDomain).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "threat_domain", "category_id", "category_name", "category_description",
			"severity", "priority", "mitre_tactic_id", "mitre_tactic_name", "mitre_technique_id",
			"is_active", "created_at",
		}))

	rr := httptest.NewRecorder()
	h.HandleGetCategories(rr, txhCategoriesReq(txhValidDomain))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["count"].(float64) != 0 {
		t.Errorf("count = %v", resp["count"])
	}
}

// ---------------------------------------------------------------------------
// HandleGetDomainCategories (domain from path var)
// ---------------------------------------------------------------------------

func txhDomainCatReq(domain string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/taxonomy/domains/x/categories", nil)
	return mux.SetURLVars(req, map[string]string{"domain": domain})
}

func TestTxh_DomainCategories_MissingDomain(t *testing.T) {
	h, _ := txhHandler(t)
	rr := httptest.NewRecorder()
	h.HandleGetDomainCategories(rr, txhDomainCatReq(""))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if msg := txhBodyError(t, rr.Body.Bytes()); msg != "domain is required" {
		t.Errorf("message = %q", msg)
	}
}

func TestTxh_DomainCategories_InvalidDomain(t *testing.T) {
	h, _ := txhHandler(t)
	rr := httptest.NewRecorder()
	h.HandleGetDomainCategories(rr, txhDomainCatReq("NOPE"))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestTxh_DomainCategories_Success(t *testing.T) {
	h, mock := txhHandler(t)
	mock.ExpectQuery(`FROM unified_threat_taxonomy`).
		WithArgs(txhValidDomain).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "threat_domain", "category_id", "category_name", "category_description",
			"severity", "priority", "mitre_tactic_id", "mitre_tactic_name", "mitre_technique_id",
			"is_active", "created_at",
		}))

	rr := httptest.NewRecorder()
	h.HandleGetDomainCategories(rr, txhDomainCatReq(txhValidDomain))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGetCategoryDetails (stub: 400 missing id / 501 not implemented)
// ---------------------------------------------------------------------------

func TestTxh_CategoryDetails_MissingID(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/taxonomy/categories/x", nil)
	req = mux.SetURLVars(req, map[string]string{"category_id": ""})
	rr := httptest.NewRecorder()
	h.HandleGetCategoryDetails(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestTxh_CategoryDetails_NotImplemented(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/taxonomy/categories/x", nil)
	req = mux.SetURLVars(req, map[string]string{"category_id": "POLICY-001"})
	rr := httptest.NewRecorder()
	h.HandleGetCategoryDetails(rr, req)
	if rr.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want 501", rr.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleClassifyThreat + classifyThreatBySource + writeTaxonomyResponse
// ---------------------------------------------------------------------------

func TestTxh_Classify_InvalidJSON(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/taxonomy/classify",
		strings.NewReader("{broken"))
	rr := httptest.NewRecorder()
	h.HandleClassifyThreat(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if msg := txhBodyError(t, rr.Body.Bytes()); msg != "invalid request body" {
		t.Errorf("message = %q", msg)
	}
}

func TestTxh_Classify_MissingSource(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/taxonomy/classify",
		strings.NewReader(`{"source":""}`))
	rr := httptest.NewRecorder()
	h.HandleClassifyThreat(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if msg := txhBodyError(t, rr.Body.Bytes()); msg != "source is required" {
		t.Errorf("message = %q", msg)
	}
}

func TestTxh_Classify_InvalidSource(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/taxonomy/classify",
		strings.NewReader(`{"source":"unknown"}`))
	rr := httptest.NewRecorder()
	h.HandleClassifyThreat(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestTxh_Classify_SuricataMissingClasstype(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/taxonomy/classify",
		strings.NewReader(`{"source":"suricata","classtype":""}`))
	rr := httptest.NewRecorder()
	h.HandleClassifyThreat(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestTxh_Classify_SuricataDefaultFallback(t *testing.T) {
	h, mock := txhHandler(t)
	// No mapping row -> repo returns the suricata_default classification.
	mock.ExpectQuery(`FROM suricata_taxonomy_mapping`).
		WithArgs("trojan-activity").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/taxonomy/classify",
		strings.NewReader(`{"source":"suricata","classtype":"trojan-activity"}`))
	rr := httptest.NewRecorder()
	h.HandleClassifyThreat(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var m TaxonomyMapping
	if err := json.Unmarshal(rr.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m.MappingSource != "suricata_default" || m.ThreatDomain != "POLICY & REPUTATION" {
		t.Errorf("mapping = %+v", m)
	}
}

func TestTxh_Classify_CrowdSecMissingScenario(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/taxonomy/classify",
		strings.NewReader(`{"source":"crowdsec","scenario":""}`))
	rr := httptest.NewRecorder()
	h.HandleClassifyThreat(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestTxh_Classify_BlocklistMissingProvider(t *testing.T) {
	h, _ := txhHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/taxonomy/classify",
		strings.NewReader(`{"source":"blocklist","provider":""}`))
	rr := httptest.NewRecorder()
	h.HandleClassifyThreat(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

// classifyThreatBySource direct unit coverage of the default switch branch.
func TestTxh_ClassifyBySource_DefaultBranch(t *testing.T) {
	h, _ := txhHandler(t)
	_, err := h.classifyThreatBySource(context.Background(), ClassifyRequest{Source: "nope"})
	if err == nil {
		t.Fatal("expected error for invalid source")
	}
	if !strings.Contains(err.Error(), "invalid source") {
		t.Errorf("err = %v", err)
	}
}
