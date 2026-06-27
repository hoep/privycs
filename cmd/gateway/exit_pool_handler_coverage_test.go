package main

// Handler-level coverage tests for previously-untested ExitPoolHandler HTTP
// handlers in exit_pool_handler.go. These targets were at 0% statement coverage:
//
//   - ListPools                 (happy 200 + DB-error 500)
//   - ListPoolMembers           (invalid-id 400 + DB-error 500)
//   - AddPoolMember             (invalid-id 400 + bad-body 400)
//   - RemovePoolMember          (invalid-id 400 + happy 200)
//   - EnableAllMembers          (invalid-id 400 + happy 200)
//   - DisableAllMembers         (invalid-id 400 + happy 200)
//   - ListAssignmentsByInterface(invalid-id 400 + DB-error 500)
//   - CreateAssignment          (bad-body 400 + invalid-pool-id 400)
//   - RemoveAssignment          (invalid-id 400 + happy 200)
//   - GetPoolStats              (invalid-id 400 + not-found 404)
//   - GetVisualizationData      (invalid-id 400 + DB-error 500)
//
// All tests drive the handlers via httptest + sqlmock; no real database or
// network is touched. The pool IDs parsed by these handlers are UUIDs
// (uuid.Parse), so a non-UUID path value yields the 400 branch.
//
// Helper and test names are prefixed `epCov` / `TestEPCov` to stay unique and
// avoid colliding with existing handler-coverage helpers (newSQLMockDBManager,
// covWithClaims, wgpeerNewGatewayMock, etc.).

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// epCovNewHandler builds an ExitPoolHandler whose repository is backed by a
// sqlmock *sql.DB. NewExitPoolHandler calls getDB() during construction, so the
// closure returns the live mocked handle.
func epCovNewHandler(t *testing.T) (*ExitPoolHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	getDB := func() *sql.DB { return db }
	return NewExitPoolHandler(getDB), mock
}

const epCovValidUUID = "11111111-1111-1111-1111-111111111111"

// ===========================================================================
// ListPools
// ===========================================================================

func TestEPCov_ListPools_Empty_200(t *testing.T) {
	h, mock := epCovNewHandler(t)
	cols := []string{
		"id", "pool_name", "description", "pool_type", "routing_strategy",
		"region_codes", "provider_interface_id", "provider_interface_type",
		"max_latency_ms", "health_check_interval", "enable_auto_failover",
		"failover_threshold_ms", "enable_load_balancing", "max_concurrent_exits",
		"enabled", "member_count", "total_traffic_bytes", "average_latency_ms",
		"healthy_exit_count", "degraded_exit_count", "offline_exit_count",
		"last_health_check_time", "created_at", "updated_at",
	}
	mock.ExpectQuery(`FROM exit_pools`).WillReturnRows(sqlmock.NewRows(cols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/exit-pools", nil)
	w := httptest.NewRecorder()
	h.ListPools(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"status":"success"`) {
		t.Errorf("missing success status: %s", body)
	}
	if !strings.Contains(body, `"count":0`) {
		t.Errorf("expected count 0: %s", body)
	}
}

func TestEPCov_ListPools_DBError_500(t *testing.T) {
	h, mock := epCovNewHandler(t)
	mock.ExpectQuery(`FROM exit_pools`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/exit-pools", nil)
	w := httptest.NewRecorder()
	h.ListPools(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to list pools") {
		t.Errorf("expected list-failure message: %s", w.Body.String())
	}
}

// ===========================================================================
// ListPoolMembers
// ===========================================================================

func TestEPCov_ListPoolMembers_InvalidID_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/exit-pools/bad/members", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	h.ListPoolMembers(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid pool ID") {
		t.Errorf("expected invalid-id message: %s", w.Body.String())
	}
}

func TestEPCov_ListPoolMembers_DBError_500(t *testing.T) {
	h, mock := epCovNewHandler(t)
	mock.ExpectQuery(`FROM exit_pool_members`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/exit-pools/"+epCovValidUUID+"/members", nil)
	req = mux.SetURLVars(req, map[string]string{"id": epCovValidUUID})
	w := httptest.NewRecorder()
	h.ListPoolMembers(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to list members") {
		t.Errorf("expected members-failure message: %s", w.Body.String())
	}
}

// ===========================================================================
// AddPoolMember
// ===========================================================================

func TestEPCov_AddPoolMember_InvalidID_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/exit-pools/nope/members",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "nope"})
	w := httptest.NewRecorder()
	h.AddPoolMember(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid pool ID") {
		t.Errorf("expected invalid-id message: %s", w.Body.String())
	}
}

func TestEPCov_AddPoolMember_BadBody_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/exit-pools/"+epCovValidUUID+"/members",
		bytes.NewBufferString("{broken"))
	req = mux.SetURLVars(req, map[string]string{"id": epCovValidUUID})
	w := httptest.NewRecorder()
	h.AddPoolMember(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("expected invalid-body message: %s", w.Body.String())
	}
}

// ===========================================================================
// RemovePoolMember
// ===========================================================================

func TestEPCov_RemovePoolMember_InvalidID_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/exit-pools/x/members/y", nil)
	req = mux.SetURLVars(req, map[string]string{"memberId": "y"})
	w := httptest.NewRecorder()
	h.RemovePoolMember(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid member ID") {
		t.Errorf("expected invalid-member message: %s", w.Body.String())
	}
}

func TestEPCov_RemovePoolMember_Happy_200(t *testing.T) {
	h, mock := epCovNewHandler(t)
	mock.ExpectExec(`DELETE FROM exit_pool_members`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/exit-pools/x/members/"+epCovValidUUID, nil)
	req = mux.SetURLVars(req, map[string]string{"memberId": epCovValidUUID})
	w := httptest.NewRecorder()
	h.RemovePoolMember(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Member removed successfully") {
		t.Errorf("expected remove-success message: %s", w.Body.String())
	}
}

// ===========================================================================
// EnableAllMembers / DisableAllMembers
// ===========================================================================

func TestEPCov_EnableAllMembers_InvalidID_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/exit-pools/bad/members/enable-all", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	h.EnableAllMembers(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid pool ID") {
		t.Errorf("expected invalid-id message: %s", w.Body.String())
	}
}

func TestEPCov_EnableAllMembers_Happy_200(t *testing.T) {
	h, mock := epCovNewHandler(t)
	mock.ExpectExec(`UPDATE exit_pool_members SET enabled = true`).
		WillReturnResult(sqlmock.NewResult(0, 3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/exit-pools/"+epCovValidUUID+"/members/enable-all", nil)
	req = mux.SetURLVars(req, map[string]string{"id": epCovValidUUID})
	w := httptest.NewRecorder()
	h.EnableAllMembers(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "All members enabled") {
		t.Errorf("expected enable-all message: %s", w.Body.String())
	}
}

func TestEPCov_DisableAllMembers_InvalidID_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/exit-pools/bad/members/disable-all", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	h.DisableAllMembers(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid pool ID") {
		t.Errorf("expected invalid-id message: %s", w.Body.String())
	}
}

func TestEPCov_DisableAllMembers_Happy_200(t *testing.T) {
	h, mock := epCovNewHandler(t)
	mock.ExpectExec(`UPDATE exit_pool_members SET enabled = false`).
		WillReturnResult(sqlmock.NewResult(0, 2))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/exit-pools/"+epCovValidUUID+"/members/disable-all", nil)
	req = mux.SetURLVars(req, map[string]string{"id": epCovValidUUID})
	w := httptest.NewRecorder()
	h.DisableAllMembers(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "All members disabled") {
		t.Errorf("expected disable-all message: %s", w.Body.String())
	}
}

// ===========================================================================
// ListAssignmentsByInterface
// ===========================================================================

func TestEPCov_ListAssignmentsByInterface_InvalidID_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/exit-pools/assignments/interface/bad/wireguard", nil)
	req = mux.SetURLVars(req, map[string]string{"interfaceId": "bad", "vpnType": "wireguard"})
	w := httptest.NewRecorder()
	h.ListAssignmentsByInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("expected invalid-interface message: %s", w.Body.String())
	}
}

func TestEPCov_ListAssignmentsByInterface_DBError_500(t *testing.T) {
	h, mock := epCovNewHandler(t)
	mock.ExpectQuery(`FROM interface_pool_assignments`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/exit-pools/assignments/interface/5/wireguard", nil)
	req = mux.SetURLVars(req, map[string]string{"interfaceId": "5", "vpnType": "wireguard"})
	w := httptest.NewRecorder()
	h.ListAssignmentsByInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to list assignments") {
		t.Errorf("expected assignments-failure message: %s", w.Body.String())
	}
}

// ===========================================================================
// CreateAssignment
// ===========================================================================

func TestEPCov_CreateAssignment_BadBody_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/exit-pools/assignments",
		bytes.NewBufferString("{nope"))
	w := httptest.NewRecorder()
	h.CreateAssignment(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("expected invalid-body message: %s", w.Body.String())
	}
}

func TestEPCov_CreateAssignment_InvalidPoolID_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/exit-pools/assignments",
		bytes.NewBufferString(`{"interface_id":1,"interface_vpn_type":"wireguard","pool_id":"not-a-uuid"}`))
	w := httptest.NewRecorder()
	h.CreateAssignment(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid pool ID") {
		t.Errorf("expected invalid-pool message: %s", w.Body.String())
	}
}

// ===========================================================================
// RemoveAssignment
// ===========================================================================

func TestEPCov_RemoveAssignment_InvalidID_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/exit-pools/assignments/bad", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	h.RemoveAssignment(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid assignment ID") {
		t.Errorf("expected invalid-assignment message: %s", w.Body.String())
	}
}

func TestEPCov_RemoveAssignment_Happy_200(t *testing.T) {
	h, mock := epCovNewHandler(t)
	mock.ExpectExec(`DELETE FROM interface_pool_assignments`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/exit-pools/assignments/"+epCovValidUUID, nil)
	req = mux.SetURLVars(req, map[string]string{"id": epCovValidUUID})
	w := httptest.NewRecorder()
	h.RemoveAssignment(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Assignment removed successfully") {
		t.Errorf("expected remove-success message: %s", w.Body.String())
	}
}

// ===========================================================================
// GetPoolStats
// ===========================================================================

func TestEPCov_GetPoolStats_InvalidID_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/exit-pools/bad/stats", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	h.GetPoolStats(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid pool ID") {
		t.Errorf("expected invalid-id message: %s", w.Body.String())
	}
}

func TestEPCov_GetPoolStats_NotFound_404(t *testing.T) {
	h, mock := epCovNewHandler(t)
	// GetByID returns sql.ErrNoRows -> "exit pool not found" -> handler 404.
	mock.ExpectQuery(`FROM exit_pools`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/exit-pools/"+epCovValidUUID+"/stats", nil)
	req = mux.SetURLVars(req, map[string]string{"id": epCovValidUUID})
	w := httptest.NewRecorder()
	h.GetPoolStats(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Pool not found") {
		t.Errorf("expected not-found message: %s", w.Body.String())
	}
}

// ===========================================================================
// GetVisualizationData
// ===========================================================================

func TestEPCov_GetVisualizationData_InvalidID_400(t *testing.T) {
	h, _ := epCovNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/exit-pools/visualization/bad/wireguard", nil)
	req = mux.SetURLVars(req, map[string]string{"interfaceId": "bad", "vpnType": "wireguard"})
	w := httptest.NewRecorder()
	h.GetVisualizationData(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("expected invalid-interface message: %s", w.Body.String())
	}
}

func TestEPCov_GetVisualizationData_DBError_500(t *testing.T) {
	h, mock := epCovNewHandler(t)
	// First repository call (GetPoolsForInterface) fails -> 500.
	mock.ExpectQuery(`FROM exit_pools`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/exit-pools/visualization/3/wireguard", nil)
	req = mux.SetURLVars(req, map[string]string{"interfaceId": "3", "vpnType": "wireguard"})
	w := httptest.NewRecorder()
	h.GetVisualizationData(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to get pools") {
		t.Errorf("expected get-pools-failure message: %s", w.Body.String())
	}
}
