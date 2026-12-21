package main

// Coverage tests for the previously-untested posture policy / compliance HTTP
// handlers in posture_policy_api.go. Every test drives a handler through
// httptest + sqlmock; no real database, network, agent WebSocket, or process
// execution is touched. Each handler is exercised on its reachable happy path
// (200/201) plus its easy error branches (400 invalid body / missing field,
// 404 not found, 500 DB error).
//
// The shared Gateway is built via newHandlerCovGateway (handler_coverage_ipsec_
// openvpn_test.go, same package), which points dbManager and connectionPool at
// the same mocked *sql.DB. Helpers/tests are prefixed ppCov to avoid clashes.

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ppCovPolicyColumns mirrors the SELECT in ListPoliciesRows.
var ppCovPolicyColumns = []string{
	"id", "name", "description", "action", "enabled", "priority",
	"created_at", "updated_at",
}

// ppCovGetPolicyColumns mirrors the SELECT in GetPolicyRow.
var ppCovGetPolicyColumns = []string{
	"name", "description", "action", "enabled", "priority",
	"created_at", "updated_at",
}

// ppCovRuleColumns mirrors the SELECT in ListPolicyRulesRows.
var ppCovRuleColumns = []string{
	"id", "check_type", "operator", "expected_value", "created_at",
}

func ppCovHandler(t *testing.T) (*PosturePolicyAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	g, mock := newHandlerCovGateway(t)
	return NewPosturePolicyAPIHandler(g), mock
}

// ===========================================================================
// handleListPolicies
// ===========================================================================

func TestPpCovListPolicies_Empty200(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectQuery(`FROM posture_policies`).
		WillReturnRows(sqlmock.NewRows(ppCovPolicyColumns))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/posture/policies", nil)
	w := httptest.NewRecorder()
	h.handleListPolicies(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPpCovListPolicies_DBError500(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectQuery(`FROM posture_policies`).
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/posture/policies", nil)
	w := httptest.NewRecorder()
	h.handleListPolicies(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// handleCreatePolicy
// ===========================================================================

func TestPpCovCreatePolicy_BadJSON400(t *testing.T) {
	h, _ := ppCovHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/posture/policies",
		bytes.NewBufferString("{not json"))
	w := httptest.NewRecorder()
	h.handleCreatePolicy(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestPpCovCreatePolicy_MissingName400(t *testing.T) {
	h, _ := ppCovHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/posture/policies",
		bytes.NewBufferString(`{"description":"x"}`))
	w := httptest.NewRecorder()
	h.handleCreatePolicy(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestPpCovCreatePolicy_Created201(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectQuery(`INSERT INTO posture_policies`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/posture/policies",
		bytes.NewBufferString(`{"name":"baseline"}`))
	w := httptest.NewRecorder()
	h.handleCreatePolicy(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPpCovCreatePolicy_DBError500(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectQuery(`INSERT INTO posture_policies`).
		WillReturnError(errors.New("dberr"))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/posture/policies",
		bytes.NewBufferString(`{"name":"x","action":"block","enabled":true}`))
	w := httptest.NewRecorder()
	h.handleCreatePolicy(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// ===========================================================================
// handleGetPolicy
// ===========================================================================

func ppCovMuxReq(method, target string, body []byte, vars map[string]string) *http.Request {
	var r *http.Request
	if body == nil {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, bytes.NewBuffer(body))
	}
	return mux.SetURLVars(r, vars)
}

func TestPpCovGetPolicy_NotFound404(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectQuery(`SELECT name, description, action`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := ppCovMuxReq(http.MethodGet, "/api/v1/posture/policies/7", nil,
		map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	h.handleGetPolicy(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestPpCovGetPolicy_OK200(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectQuery(`SELECT name, description, action`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows(ppCovGetPolicyColumns).
			AddRow("baseline", "desc", "warn", true, 5, "2026-01-01", "2026-01-02"))
	mock.ExpectQuery(`SELECT id, check_type, operator`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows(ppCovRuleColumns))

	req := ppCovMuxReq(http.MethodGet, "/api/v1/posture/policies/3", nil,
		map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	h.handleGetPolicy(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// handleUpdatePolicy
// ===========================================================================

func TestPpCovUpdatePolicy_BadJSON400(t *testing.T) {
	h, _ := ppCovHandler(t)
	req := ppCovMuxReq(http.MethodPut, "/api/v1/posture/policies/1",
		[]byte("{broken"), map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.handleUpdatePolicy(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestPpCovUpdatePolicy_NotFound404(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectExec(`UPDATE posture_policies`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	req := ppCovMuxReq(http.MethodPut, "/api/v1/posture/policies/9",
		[]byte(`{"name":"n"}`), map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	h.handleUpdatePolicy(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPpCovUpdatePolicy_OK200(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectExec(`UPDATE posture_policies`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := ppCovMuxReq(http.MethodPut, "/api/v1/posture/policies/2",
		[]byte(`{"name":"n","description":"d","action":"block"}`),
		map[string]string{"id": "2"})
	w := httptest.NewRecorder()
	h.handleUpdatePolicy(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// handleDeletePolicy
// ===========================================================================

func TestPpCovDeletePolicy_NotFound404(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectExec(`DELETE FROM posture_policies`).
		WithArgs(11).
		WillReturnResult(sqlmock.NewResult(0, 0))

	req := ppCovMuxReq(http.MethodDelete, "/api/v1/posture/policies/11", nil,
		map[string]string{"id": "11"})
	w := httptest.NewRecorder()
	h.handleDeletePolicy(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestPpCovDeletePolicy_OK200(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectExec(`DELETE FROM posture_policies`).
		WithArgs(4).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := ppCovMuxReq(http.MethodDelete, "/api/v1/posture/policies/4", nil,
		map[string]string{"id": "4"})
	w := httptest.NewRecorder()
	h.handleDeletePolicy(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// handleListPolicyRules
// ===========================================================================

func TestPpCovListPolicyRules_OK200(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectQuery(`SELECT id, check_type, operator`).
		WithArgs(8).
		WillReturnRows(sqlmock.NewRows(ppCovRuleColumns).
			AddRow(1, "os_version", "eq", "12", "2026-01-01"))

	req := ppCovMuxReq(http.MethodGet, "/api/v1/posture/policies/8/rules", nil,
		map[string]string{"id": "8"})
	w := httptest.NewRecorder()
	h.handleListPolicyRules(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestPpCovListPolicyRules_DBError500(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectQuery(`SELECT id, check_type, operator`).
		WithArgs(8).
		WillReturnError(errors.New("boom"))

	req := ppCovMuxReq(http.MethodGet, "/api/v1/posture/policies/8/rules", nil,
		map[string]string{"id": "8"})
	w := httptest.NewRecorder()
	h.handleListPolicyRules(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// ===========================================================================
// handleAddPolicyRule
// ===========================================================================

func TestPpCovAddPolicyRule_MissingFields400(t *testing.T) {
	h, _ := ppCovHandler(t)
	req := ppCovMuxReq(http.MethodPost, "/api/v1/posture/policies/1/rules",
		[]byte(`{"check_type":"os_version"}`), map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.handleAddPolicyRule(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestPpCovAddPolicyRule_Created201(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectQuery(`INSERT INTO posture_policy_rules`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(77))

	req := ppCovMuxReq(http.MethodPost, "/api/v1/posture/policies/1/rules",
		[]byte(`{"check_type":"os_version","operator":"gte","expected_value":"12"}`),
		map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.handleAddPolicyRule(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// handleDeletePolicyRule
// ===========================================================================

func TestPpCovDeletePolicyRule_NotFound404(t *testing.T) {
	h, mock := ppCovHandler(t)
	// The rule must belong to the policy in the path.
	mock.ExpectExec(`DELETE FROM posture_policy_rules WHERE id = \$1 AND policy_id = \$2`).
		WithArgs(5, 1).
		WillReturnResult(sqlmock.NewResult(0, 0))

	req := ppCovMuxReq(http.MethodDelete, "/api/v1/posture/policies/1/rules/5", nil,
		map[string]string{"id": "1", "rule_id": "5"})
	w := httptest.NewRecorder()
	h.handleDeletePolicyRule(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// handleComplianceSummary
// ===========================================================================

func TestPpCovComplianceSummary_OK200(t *testing.T) {
	h, mock := ppCovHandler(t)
	// compliant, non_compliant, unknown, then total agents
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posture_reports WHERE compliance_status`).
		WithArgs("compliant").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posture_reports WHERE compliance_status`).
		WithArgs("non_compliant").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posture_reports WHERE compliance_status`).
		WithArgs("unknown").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM agent_configurations`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/posture/compliance/summary", nil)
	w := httptest.NewRecorder()
	h.handleComplianceSummary(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// All rules are replaced in one transaction; an unknown operator is refused
// before anything is written.
func TestPpCovReplacePolicyRules(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT id FROM posture_policies WHERE id = \$1 FOR UPDATE`).WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))
	mock.ExpectExec(`DELETE FROM posture_policy_rules WHERE policy_id = \$1`).WithArgs(3).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(`INSERT INTO posture_policy_rules`).WithArgs(3, "firewall_enabled", "equals", "true").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	body := []byte(`{"rules":[{"check_type":"firewall_enabled","operator":"equals","expected_value":"true"}]}`)
	req := ppCovMuxReq(http.MethodPut, "/api/v1/posture/policies/3/rules", body, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	h.handleReplacePolicyRules(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}

	bad := []byte(`{"rules":[{"check_type":"os","operator":"approximately","expected_value":"linux"}]}`)
	w = httptest.NewRecorder()
	h.handleReplacePolicyRules(w, ppCovMuxReq(http.MethodPut, "/x", bad, map[string]string{"id": "3"}))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("unknown operator: want 400, got %d", w.Code)
	}
}

func TestPpCovReplacePolicyRules_UnknownPolicy404(t *testing.T) {
	h, mock := ppCovHandler(t)
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT id FROM posture_policies`).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectRollback()
	w := httptest.NewRecorder()
	h.handleReplacePolicyRules(w, ppCovMuxReq(http.MethodPut, "/x", []byte(`{"rules":[]}`), map[string]string{"id": "9"}))
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
}
