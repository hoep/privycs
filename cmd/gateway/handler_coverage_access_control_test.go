package main

// Handler-level coverage tests for the access-control matrix HTTP handlers in
// access_control_api_routes.go. These exercise the read/delete endpoints that
// were previously at 0% statement coverage by driving them through httptest with
// a sqlmock-backed *sql.DB injected via NetworkAccessRepository.db.
//
// Each handler builds its own AccessControlRepository(h.repo.db), so a mocked
// *sql.DB on the embedded NetworkAccessRepository is sufficient to drive both the
// happy path (registered query/exec expectations) and the documented error
// branches (no/failed expectation -> 500, sql.ErrNoRows -> 404).

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// newAccessHandlerWithMock returns a NetworkAccessAPIHandler whose repo is backed
// by a sqlmock database, plus the mock controller for registering expectations.
// gateway is left nil: triggerAccessSync() guards on h.gateway != nil so the
// delete/revoke handlers do not start background goroutines under test.
func newAccessHandlerWithMock(t *testing.T) (*NetworkAccessAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &NetworkAccessAPIHandler{repo: &NetworkAccessRepository{db: db}}, mock
}

// ============================================================================
// ListNetworkGroups
// ============================================================================

func TestHandleListNetworkGroups_Happy_200(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	now := time.Now()
	rows := sqlmock.NewRows(networkGroupColsWithCount).
		AddRow("g-1", "ops", "desc", "#fff", "icon", true, now, now, nil, 2)
	mock.ExpectQuery(`FROM network_groups ng`).WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/network-groups", nil)
	w := httptest.NewRecorder()
	h.ListNetworkGroups(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"success":true`) {
		t.Errorf("missing success flag: %s", body)
	}
	if !strings.Contains(body, `"count":1`) {
		t.Errorf("expected count 1: %s", body)
	}
	if !strings.Contains(body, `"group_name":"ops"`) {
		t.Errorf("expected group data: %s", body)
	}
}

func TestHandleListNetworkGroups_DBError_500(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	mock.ExpectQuery(`FROM network_groups`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/network-groups", nil)
	w := httptest.NewRecorder()
	h.ListNetworkGroups(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Errorf("expected error envelope: %s", w.Body.String())
	}
}

// ============================================================================
// GetNetworkGroup (list-then-filter)
// ============================================================================

func TestHandleGetNetworkGroup_Found_200(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	now := time.Now()
	rows := sqlmock.NewRows(networkGroupColsWithCount).
		AddRow("g-1", "ops", "desc", "#fff", "icon", true, now, now, nil, 0).
		AddRow("g-2", "dev", "desc2", "#000", "icon2", true, now, now, nil, 1)
	mock.ExpectQuery(`FROM network_groups ng`).WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/network-groups/g-2", nil)
	req = mux.SetURLVars(req, map[string]string{"group_id": "g-2"})
	w := httptest.NewRecorder()
	h.GetNetworkGroup(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"group_name":"dev"`) {
		t.Errorf("expected matched group: %s", w.Body.String())
	}
}

func TestHandleGetNetworkGroup_NotFound_404(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	now := time.Now()
	rows := sqlmock.NewRows(networkGroupColsWithCount).
		AddRow("g-1", "ops", "desc", "#fff", "icon", true, now, now, nil, 0)
	mock.ExpectQuery(`FROM network_groups ng`).WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/network-groups/missing", nil)
	req = mux.SetURLVars(req, map[string]string{"group_id": "missing"})
	w := httptest.NewRecorder()
	h.GetNetworkGroup(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestHandleGetNetworkGroup_DBError_500(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	mock.ExpectQuery(`FROM network_groups`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/network-groups/g-1", nil)
	req = mux.SetURLVars(req, map[string]string{"group_id": "g-1"})
	w := httptest.NewRecorder()
	h.GetNetworkGroup(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ============================================================================
// DeleteNetworkGroup
// ============================================================================

func TestHandleDeleteNetworkGroup_Happy_200(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	// usage check: zero active grants -> deletable
	mock.ExpectQuery(`FROM access_control_matrix WHERE network_group_id`).
		WithArgs("g-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	// soft delete update
	mock.ExpectExec(`UPDATE network_groups SET is_active = false`).
		WithArgs("g-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/network-groups/g-1", nil)
	req = mux.SetURLVars(req, map[string]string{"group_id": "g-1"})
	w := httptest.NewRecorder()
	h.DeleteNetworkGroup(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "deleted successfully") {
		t.Errorf("expected success message: %s", w.Body.String())
	}
}

func TestHandleDeleteNetworkGroup_DBError_500(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	mock.ExpectQuery(`FROM access_control_matrix`).
		WithArgs("g-1").
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/network-groups/g-1", nil)
	req = mux.SetURLVars(req, map[string]string{"group_id": "g-1"})
	w := httptest.NewRecorder()
	h.DeleteNetworkGroup(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ============================================================================
// RemoveNetworkFromGroup
// ============================================================================

func TestHandleRemoveNetworkFromGroup_Happy_200(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	mock.ExpectExec(`DELETE FROM network_group_members`).
		WithArgs("g-1", "n-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/network-groups/g-1/members/n-1", nil)
	req = mux.SetURLVars(req, map[string]string{"group_id": "g-1", "network_id": "n-1"})
	w := httptest.NewRecorder()
	h.RemoveNetworkFromGroup(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "removed from group successfully") {
		t.Errorf("expected success message: %s", w.Body.String())
	}
}

func TestHandleRemoveNetworkFromGroup_DBError_500(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	mock.ExpectExec(`DELETE FROM network_group_members`).
		WithArgs("g-1", "n-1").
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/network-groups/g-1/members/n-1", nil)
	req = mux.SetURLVars(req, map[string]string{"group_id": "g-1", "network_id": "n-1"})
	w := httptest.NewRecorder()
	h.RemoveNetworkFromGroup(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ============================================================================
// GetNetworkGroupMembers
// ============================================================================

func TestHandleGetNetworkGroupMembers_Happy_200(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	rows := sqlmock.NewRows([]string{
		"id", "network_name", "network_cidr", "network_type",
		"location", "description", "is_active",
	}).AddRow("n-1", "lan", "10.0.0.0/24", "internal", "hq", "primary", true)
	mock.ExpectQuery(`FROM networks n`).
		WithArgs("g-1").
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/network-groups/g-1/members", nil)
	req = mux.SetURLVars(req, map[string]string{"group_id": "g-1"})
	w := httptest.NewRecorder()
	h.GetNetworkGroupMembers(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"network_name":"lan"`) {
		t.Errorf("expected member data: %s", w.Body.String())
	}
}

func TestHandleGetNetworkGroupMembers_DBError_500(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	mock.ExpectQuery(`FROM networks n`).
		WithArgs("g-1").
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/network-groups/g-1/members", nil)
	req = mux.SetURLVars(req, map[string]string{"group_id": "g-1"})
	w := httptest.NewRecorder()
	h.GetNetworkGroupMembers(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ============================================================================
// RevokeAccessFromMatrix
// ============================================================================

func TestHandleRevokeAccessFromMatrix_Happy_200(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	mock.ExpectExec(`DELETE FROM access_control_matrix`).
		WithArgs("grant-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/access-control/grant-1", nil)
	req = mux.SetURLVars(req, map[string]string{"grant_id": "grant-1"})
	w := httptest.NewRecorder()
	h.RevokeAccessFromMatrix(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Access revoked successfully") {
		t.Errorf("expected success message: %s", w.Body.String())
	}
}

func TestHandleRevokeAccessFromMatrix_NotFound_500(t *testing.T) {
	// RevokeAccess returns a plain error ("access grant not found") for zero rows;
	// the handler maps any repo error to 500.
	h, mock := newAccessHandlerWithMock(t)
	mock.ExpectExec(`DELETE FROM access_control_matrix`).
		WithArgs("grant-x").
		WillReturnResult(sqlmock.NewResult(0, 0))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/access-control/grant-x", nil)
	req = mux.SetURLVars(req, map[string]string{"grant_id": "grant-x"})
	w := httptest.NewRecorder()
	h.RevokeAccessFromMatrix(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ============================================================================
// CheckUserAccess (error branch only; happy path varies by ACL query plan)
// ============================================================================

func TestHandleCheckUserAccess_DBError_500(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	mock.ExpectQuery(`.*`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/access-control/check/u-1/n-1", nil)
	req = mux.SetURLVars(req, map[string]string{"user_id": "u-1", "network_id": "n-1"})
	w := httptest.NewRecorder()
	h.CheckUserAccess(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ============================================================================
// ListAllAccessFromMatrix (error branch)
// ============================================================================

func TestHandleListAllAccessFromMatrix_DBError_500(t *testing.T) {
	h, mock := newAccessHandlerWithMock(t)
	mock.ExpectQuery(`FROM access_control_matrix acm`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/access-control", nil)
	w := httptest.NewRecorder()
	h.ListAllAccessFromMatrix(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}
