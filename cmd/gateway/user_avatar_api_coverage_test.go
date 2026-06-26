package main

// Coverage tests for user_avatar_api.go.
//
// The avatar handler is a single mux endpoint multiplexed by HTTP method
// (GET/POST/DELETE/OPTIONS). It reads the authenticated user id from the JWT
// claims in the request context and persists base64 avatar data through
// repository.NewUserAvatarSQL against the `users` table. These tests drive the
// validation branches and the sqlmock-backed DB round-trips. No real DB, no
// network, no exec.
//
// Unique prefix: uav* / ucov*. Reuses no existing helpers.

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// uavHandler builds a UserAvatarAPIHandler whose getDB returns the sqlmock DB.
func uavHandler(t *testing.T) (*UserAvatarAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewUserAvatarAPIHandler(func() *sql.DB { return db }), mock
}

// uavReqWithUser attaches a JWTClaims carrying the given UserID so getUserID
// returns it past the empty-claims branch.
func uavReqWithUser(r *http.Request, userID string) *http.Request {
	return reqWithClaims(r, &JWTClaims{UserID: userID, Role: "user"})
}

func uavDecode(t *testing.T, body []byte) AvatarResponse {
	t.Helper()
	var resp AvatarResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, string(body))
	}
	return resp
}

// ---------------------------------------------------------------------------
// handleAvatar method dispatch
// ---------------------------------------------------------------------------

func TestUav_HandleAvatar_Options(t *testing.T) {
	h, _ := uavHandler(t)
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/user/avatar", nil)
	rr := httptest.NewRecorder()
	h.handleAvatar(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("OPTIONS status = %d, want 200", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
}

func TestUav_HandleAvatar_MethodNotAllowed(t *testing.T) {
	h, _ := uavHandler(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/user/avatar", nil)
	rr := httptest.NewRecorder()
	h.handleAvatar(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT status = %d, want 405", rr.Code)
	}
	if resp := uavDecode(t, rr.Body.Bytes()); resp.Success {
		t.Errorf("Success should be false for 405")
	}
}

// ---------------------------------------------------------------------------
// getAvatar
// ---------------------------------------------------------------------------

func TestUav_GetAvatar_Found(t *testing.T) {
	h, mock := uavHandler(t)
	mock.ExpectQuery(`SELECT avatar, mime_type FROM users WHERE id = \$1`).
		WithArgs("u-1").
		WillReturnRows(sqlmock.NewRows([]string{"avatar", "mime_type"}).
			AddRow("data:image/png;base64,AAAA", "image/png"))

	req := uavReqWithUser(httptest.NewRequest(http.MethodGet, "/api/v1/user/avatar", nil), "u-1")
	rr := httptest.NewRecorder()
	h.getAvatar(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d", rr.Code)
	}
	resp := uavDecode(t, rr.Body.Bytes())
	if !resp.Success || resp.Avatar != "data:image/png;base64,AAAA" {
		t.Errorf("resp = %+v", resp)
	}
}

func TestUav_GetAvatar_NoRows(t *testing.T) {
	h, mock := uavHandler(t)
	mock.ExpectQuery(`SELECT avatar, mime_type FROM users WHERE id = \$1`).
		WithArgs("u-2").
		WillReturnError(sql.ErrNoRows)

	req := uavReqWithUser(httptest.NewRequest(http.MethodGet, "/api/v1/user/avatar", nil), "u-2")
	rr := httptest.NewRecorder()
	h.getAvatar(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (graceful no-avatar)", rr.Code)
	}
	resp := uavDecode(t, rr.Body.Bytes())
	if !resp.Success || resp.Avatar != "" || resp.Message != "No avatar found" {
		t.Errorf("resp = %+v", resp)
	}
}

func TestUav_GetAvatar_DBError(t *testing.T) {
	h, mock := uavHandler(t)
	mock.ExpectQuery(`SELECT avatar, mime_type FROM users WHERE id = \$1`).
		WithArgs("u-3").
		WillReturnError(errors.New("connection reset"))

	req := uavReqWithUser(httptest.NewRequest(http.MethodGet, "/api/v1/user/avatar", nil), "u-3")
	rr := httptest.NewRecorder()
	h.getAvatar(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

// ---------------------------------------------------------------------------
// uploadAvatar
// ---------------------------------------------------------------------------

func TestUav_UploadAvatar_InvalidJSON(t *testing.T) {
	h, _ := uavHandler(t)
	req := uavReqWithUser(httptest.NewRequest(http.MethodPost, "/api/v1/user/avatar",
		strings.NewReader("{not-json")), "u-1")
	rr := httptest.NewRecorder()
	h.uploadAvatar(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if resp := uavDecode(t, rr.Body.Bytes()); resp.Message != "Invalid JSON format" {
		t.Errorf("message = %q", resp.Message)
	}
}

func TestUav_UploadAvatar_MissingAvatarData(t *testing.T) {
	h, _ := uavHandler(t)
	body := `{"avatar":"","mimeType":"image/png"}`
	req := uavReqWithUser(httptest.NewRequest(http.MethodPost, "/api/v1/user/avatar",
		strings.NewReader(body)), "u-1")
	rr := httptest.NewRecorder()
	h.uploadAvatar(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if resp := uavDecode(t, rr.Body.Bytes()); resp.Message != "Avatar data is required" {
		t.Errorf("message = %q", resp.Message)
	}
}

func TestUav_UploadAvatar_MissingMimeType(t *testing.T) {
	h, _ := uavHandler(t)
	body := `{"avatar":"data:...","mimeType":""}`
	req := uavReqWithUser(httptest.NewRequest(http.MethodPost, "/api/v1/user/avatar",
		strings.NewReader(body)), "u-1")
	rr := httptest.NewRecorder()
	h.uploadAvatar(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if resp := uavDecode(t, rr.Body.Bytes()); resp.Message != "MIME type is required" {
		t.Errorf("message = %q", resp.Message)
	}
}

func TestUav_UploadAvatar_InvalidMimeType(t *testing.T) {
	h, _ := uavHandler(t)
	body := `{"avatar":"data:...","mimeType":"image/bmp"}`
	req := uavReqWithUser(httptest.NewRequest(http.MethodPost, "/api/v1/user/avatar",
		strings.NewReader(body)), "u-1")
	rr := httptest.NewRecorder()
	h.uploadAvatar(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
	if resp := uavDecode(t, rr.Body.Bytes()); !strings.Contains(resp.Message, "Invalid image type") {
		t.Errorf("message = %q", resp.Message)
	}
}

func TestUav_UploadAvatar_Unauthorized(t *testing.T) {
	h, _ := uavHandler(t)
	body := `{"avatar":"data:...","mimeType":"image/png"}`
	// No claims attached -> getUserID returns "" -> 401.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/avatar", strings.NewReader(body))
	rr := httptest.NewRecorder()
	h.uploadAvatar(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rr.Code)
	}
}

func TestUav_UploadAvatar_Success(t *testing.T) {
	h, mock := uavHandler(t)
	mock.ExpectExec(`UPDATE users\s+SET avatar = \$2, mime_type = \$3, updated_at = \$4\s+WHERE id = \$1`).
		WithArgs("u-9", "data:image/png;base64,BBBB", "image/png", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	body := `{"avatar":"data:image/png;base64,BBBB","mimeType":"image/png"}`
	req := uavReqWithUser(httptest.NewRequest(http.MethodPost, "/api/v1/user/avatar",
		strings.NewReader(body)), "u-9")
	rr := httptest.NewRecorder()
	h.uploadAvatar(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	resp := uavDecode(t, rr.Body.Bytes())
	if !resp.Success || resp.Avatar != "data:image/png;base64,BBBB" {
		t.Errorf("resp = %+v", resp)
	}
}

func TestUav_UploadAvatar_UserNotFound(t *testing.T) {
	h, mock := uavHandler(t)
	mock.ExpectExec(`UPDATE users`).
		WithArgs("ghost", "data:image/png;base64,CCCC", "image/png", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 0)) // zero rows affected

	body := `{"avatar":"data:image/png;base64,CCCC","mimeType":"image/png"}`
	req := uavReqWithUser(httptest.NewRequest(http.MethodPost, "/api/v1/user/avatar",
		strings.NewReader(body)), "ghost")
	rr := httptest.NewRecorder()
	h.uploadAvatar(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rr.Code)
	}
}

func TestUav_UploadAvatar_DBError(t *testing.T) {
	h, mock := uavHandler(t)
	mock.ExpectExec(`UPDATE users`).
		WithArgs("u-1", "data:image/jpeg;base64,DDDD", "image/jpeg", sqlmock.AnyArg()).
		WillReturnError(errors.New("write failed"))

	body := `{"avatar":"data:image/jpeg;base64,DDDD","mimeType":"image/jpeg"}`
	req := uavReqWithUser(httptest.NewRequest(http.MethodPost, "/api/v1/user/avatar",
		strings.NewReader(body)), "u-1")
	rr := httptest.NewRecorder()
	h.uploadAvatar(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

// ---------------------------------------------------------------------------
// removeAvatar
// ---------------------------------------------------------------------------

func TestUav_RemoveAvatar_Success(t *testing.T) {
	h, mock := uavHandler(t)
	mock.ExpectExec(`UPDATE users SET avatar = NULL, mime_type = NULL, updated_at = \$1 WHERE id = \$2`).
		WithArgs(sqlmock.AnyArg(), "u-7").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := uavReqWithUser(httptest.NewRequest(http.MethodDelete, "/api/v1/user/avatar", nil), "u-7")
	rr := httptest.NewRecorder()
	h.removeAvatar(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	if resp := uavDecode(t, rr.Body.Bytes()); !resp.Success {
		t.Errorf("Success should be true, got %+v", resp)
	}
}

func TestUav_RemoveAvatar_DBError(t *testing.T) {
	h, mock := uavHandler(t)
	mock.ExpectExec(`UPDATE users SET avatar = NULL`).
		WithArgs(sqlmock.AnyArg(), "u-7").
		WillReturnError(errors.New("delete failed"))

	req := uavReqWithUser(httptest.NewRequest(http.MethodDelete, "/api/v1/user/avatar", nil), "u-7")
	rr := httptest.NewRecorder()
	h.removeAvatar(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

// ---------------------------------------------------------------------------
// getUserID
// ---------------------------------------------------------------------------

func TestUav_GetUserID_NoClaims(t *testing.T) {
	h, _ := uavHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/user/avatar", nil)
	if id := h.getUserID(req); id != "" {
		t.Errorf("getUserID without claims = %q, want empty", id)
	}
}

func TestUav_GetUserID_WithClaims(t *testing.T) {
	h, _ := uavHandler(t)
	req := uavReqWithUser(httptest.NewRequest(http.MethodGet, "/api/v1/user/avatar", nil), "user-42")
	if id := h.getUserID(req); id != "user-42" {
		t.Errorf("getUserID = %q, want user-42", id)
	}
}
