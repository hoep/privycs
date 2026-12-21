package main

// Handler-level coverage tests for user_management_handlers.go. The handlers
// delegate to *UserManagementService, which only needs a *sql.DB; we back that
// with a sqlmock database so query/exec calls fail deterministically (driving
// the documented error branches) or return canned rows (happy paths). No real
// database, network, JWT manager or auth manager is required for the branches
// exercised here.
//
// All helpers/tests are prefixed `umCov` so they never collide with existing
// helpers (newSQLMockDBManager, covWithClaims, newHandlerCovGateway, bks*).

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// umCovNewHandlers builds a UserManagementHandlers whose service is backed by a
// sqlmock-backed *sql.DB. authManager / jwtManager are left nil; the branches
// tested here (validation, self-account guards, DB errors, ErrNoRows) never
// reach those dependencies.
func umCovNewHandlers(t *testing.T) (*UserManagementHandlers, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	svc := NewUserManagementService(db, nil, nil)
	return &UserManagementHandlers{service: svc}, mock
}

// umCovWithClaims attaches a minimal authenticated JWTClaims so handlers that
// dereference GetUserClaims(r) (UpdateUserRole/ToggleUserActive/DeleteUser) do
// not panic on a nil claims pointer.
func umCovWithClaims(r *http.Request, userID string) *http.Request {
	claims := &JWTClaims{UserID: userID, Role: "admin", Email: "admin@test.com"}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, claims))
}

// --- GetUser -----------------------------------------------------------------

func TestUmCovGetUser_NotFound_404(t *testing.T) {
	t.Parallel()
	h, mock := umCovNewHandlers(t)
	mock.ExpectQuery(`FROM users`).WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/u1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "u1"})
	w := httptest.NewRecorder()
	h.GetUser(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "User not found") {
		t.Errorf("expected not-found message: %s", w.Body.String())
	}
}

func TestUmCovGetUser_DBError_500(t *testing.T) {
	t.Parallel()
	h, mock := umCovNewHandlers(t)
	mock.ExpectQuery(`FROM users`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/u1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "u1"})
	w := httptest.NewRecorder()
	h.GetUser(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Errorf("expected error envelope: %s", w.Body.String())
	}
}

// --- GetUsers ----------------------------------------------------------------

func TestUmCovGetUsers_DBError_500(t *testing.T) {
	t.Parallel()
	h, mock := umCovNewHandlers(t)
	// First query in GetUsers is the user list SELECT; failing it returns 500.
	mock.ExpectQuery(`FROM users`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users?page=2&page_size=10&search=foo&role=admin&active=true&sort=email&order=asc", nil)
	w := httptest.NewRecorder()
	h.GetUsers(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to retrieve users") {
		t.Errorf("expected failure message: %s", w.Body.String())
	}
}

// --- GetUserStats ------------------------------------------------------------

func TestUmCovGetUserStats_Happy_200(t *testing.T) {
	t.Parallel()
	h, mock := umCovNewHandlers(t)
	// GetUserStats issues several COUNT queries but ignores per-query errors
	// (logs only) and always returns a non-nil stats struct -> 200. With no
	// expectations registered every query errors, exercising the error-tolerant
	// path while still producing a 200 response.
	_ = mock

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/stats", nil)
	w := httptest.NewRecorder()
	h.GetUserStats(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total_users"`) {
		t.Errorf("expected stats payload: %s", w.Body.String())
	}
}

// --- UpdateUser --------------------------------------------------------------

func TestUmCovUpdateUser_BadJSON_400(t *testing.T) {
	t.Parallel()
	h, _ := umCovNewHandlers(t)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/u1", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "u1"})
	w := httptest.NewRecorder()
	h.UpdateUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("expected bad-body message: %s", w.Body.String())
	}
}

func TestUmCovUpdateUser_InvalidRole_400(t *testing.T) {
	t.Parallel()
	h, _ := umCovNewHandlers(t)

	// Role "superuser" is invalid -> service returns "invalid role: superuser"
	// before any DB call.
	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/u1", bytes.NewBufferString(`{"role":"superuser"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "u1"})
	w := httptest.NewRecorder()
	h.UpdateUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid role") {
		t.Errorf("expected invalid-role message: %s", w.Body.String())
	}
}

func TestUmCovUpdateUser_Happy_200(t *testing.T) {
	t.Parallel()
	h, mock := umCovNewHandlers(t)
	mock.ExpectQuery(`SELECT role FROM users`).WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow("user"))
	mock.ExpectExec(`UPDATE users SET`).WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/u1", bytes.NewBufferString(`{"first_name":"Jane","role":"user"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "u1"})
	w := httptest.NewRecorder()
	h.UpdateUser(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "User updated successfully") {
		t.Errorf("expected success message: %s", w.Body.String())
	}
}

func TestUmCovUpdateUser_DBError_500(t *testing.T) {
	t.Parallel()
	h, mock := umCovNewHandlers(t)
	mock.ExpectExec(`UPDATE users SET`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/u1", bytes.NewBufferString(`{"first_name":"Jane"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "u1"})
	w := httptest.NewRecorder()
	h.UpdateUser(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- UpdateUserRole ----------------------------------------------------------

func TestUmCovUpdateUserRole_BadJSON_400(t *testing.T) {
	t.Parallel()
	h, _ := umCovNewHandlers(t)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/u1/role", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "u1"})
	req = umCovWithClaims(req, "admin1")
	w := httptest.NewRecorder()
	h.UpdateUserRole(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUmCovUpdateUserRole_InvalidRole_400(t *testing.T) {
	t.Parallel()
	h, _ := umCovNewHandlers(t)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/u1/role", bytes.NewBufferString(`{"role":"wizard"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "u1"})
	req = umCovWithClaims(req, "admin1")
	w := httptest.NewRecorder()
	h.UpdateUserRole(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid role") {
		t.Errorf("expected invalid-role message: %s", w.Body.String())
	}
}

func TestUmCovUpdateUserRole_SelfDemote_403(t *testing.T) {
	t.Parallel()
	h, _ := umCovNewHandlers(t)

	// currentUserID == userID and role != admin -> "cannot remove admin role
	// from yourself" -> 403.
	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/me/role", bytes.NewBufferString(`{"role":"user"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "me"})
	req = umCovWithClaims(req, "me")
	w := httptest.NewRecorder()
	h.UpdateUserRole(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Cannot remove admin role from yourself") {
		t.Errorf("expected self-demote message: %s", w.Body.String())
	}
}

func TestUmCovUpdateUserRole_NotFound_404(t *testing.T) {
	t.Parallel()
	h, mock := umCovNewHandlers(t)
	// 0 rows affected -> sql.ErrNoRows -> 404.
	mock.ExpectExec(`UPDATE users SET role`).WillReturnResult(sqlmock.NewResult(0, 0))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/u1/role", bytes.NewBufferString(`{"role":"user"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "u1"})
	req = umCovWithClaims(req, "admin1")
	w := httptest.NewRecorder()
	h.UpdateUserRole(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- ToggleUserActive --------------------------------------------------------

func TestUmCovToggleUserActive_SelfDeactivate_403(t *testing.T) {
	t.Parallel()
	h, _ := umCovNewHandlers(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/me/toggle-active", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "me"})
	req = umCovWithClaims(req, "me")
	w := httptest.NewRecorder()
	h.ToggleUserActive(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Cannot deactivate your own account") {
		t.Errorf("expected self-deactivate message: %s", w.Body.String())
	}
}

func TestUmCovToggleUserActive_NotFound_404(t *testing.T) {
	t.Parallel()
	h, mock := umCovNewHandlers(t)
	mock.ExpectQuery(`UPDATE users SET is_active`).WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/u1/toggle-active", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "u1"})
	req = umCovWithClaims(req, "admin1")
	w := httptest.NewRecorder()
	h.ToggleUserActive(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
}

// --- DeleteUser --------------------------------------------------------------

func TestUmCovDeleteUser_SelfDelete_403(t *testing.T) {
	t.Parallel()
	h, _ := umCovNewHandlers(t)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/users/me", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "me"})
	req = umCovWithClaims(req, "me")
	w := httptest.NewRecorder()
	h.DeleteUser(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Cannot delete your own account") {
		t.Errorf("expected self-delete message: %s", w.Body.String())
	}
}

// --- CreateUser --------------------------------------------------------------

func TestUmCovCreateUser_BadJSON_400(t *testing.T) {
	t.Parallel()
	h, _ := umCovNewHandlers(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.CreateUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestUmCovCreateUser_MissingFields_400(t *testing.T) {
	t.Parallel()
	h, _ := umCovNewHandlers(t)

	// Missing required fields -> service returns the required-fields error.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBufferString(`{"email":"a@b.test"}`))
	w := httptest.NewRecorder()
	h.CreateUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Missing required fields") {
		t.Errorf("expected missing-fields message: %s", w.Body.String())
	}
}

func TestUmCovCreateUser_InvalidRole_400(t *testing.T) {
	t.Parallel()
	h, _ := umCovNewHandlers(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users",
		bytes.NewBufferString(`{"email":"a@b.test","password":"Str0ng-Passphrase!42","first_name":"A","last_name":"B","role":"wizard"}`))
	w := httptest.NewRecorder()
	h.CreateUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid role") {
		t.Errorf("expected invalid-role message: %s", w.Body.String())
	}
}

func TestUmCovCreateUser_EmailExists_409(t *testing.T) {
	t.Parallel()
	h, mock := umCovNewHandlers(t)
	// Existing-email count query returns 1 -> "user with this email already
	// exists" -> 409.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users WHERE email`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users",
		bytes.NewBufferString(`{"email":"a@b.test","password":"Str0ng-Passphrase!42","first_name":"A","last_name":"B","role":"user"}`))
	w := httptest.NewRecorder()
	h.CreateUser(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "already exists") {
		t.Errorf("expected conflict message: %s", w.Body.String())
	}
}
