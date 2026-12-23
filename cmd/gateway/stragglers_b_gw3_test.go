package main

// Coverage stragglers (batch B, group 3) for previously 0%-covered functions in:
//   dead_letter_queue_api.go  -- NewDLQAPIHandlers, RegisterRoutes, logDLQAction
//                                 (with-claims branch)
//   ipsec_eap_users_api.go    -- HandleCreateIPSecEAPUser (all branches),
//                                 getIPSecEAPUsers, and the untested
//                                 DB-reaching branches of HandleListIPSecEAPUsers
//   disk_cleanup_api.go       -- HandleGetDiskCleanup (success path),
//                                 HandleUpdateDiskCleanup (success path)
//
// All handlers are driven via httptest + a sqlmock-backed *Gateway/manager; no
// real database, network, or agent traffic is involved. HandleRunDiskCleanup
// and runScheduledDiskCleanup are DELIBERATELY NOT exercised here: both invoke
// the real (non-DI) runDiskCleanup(), which performs actual filesystem
// deletions under hardcoded absolute paths (/var/log/suricata, /var/log/openvpn,
// /var/log/postgresql) -- unsafe to trigger from a unit test on a live host.
//
// Helper/test names use the "Gw3" prefix to avoid colliding with existing
// dead_letter_queue_api_coverage_test.go (dlqcov), ipsec handler coverage
// tests, and disk_cleanup_api_validation_test.go / ws5f_system_handlers_test.go.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/lib/pq"
)

// ============================================================================
// dead_letter_queue_api.go
// ============================================================================

func TestGw3DLQ_NewDLQAPIHandlers_FieldsWired(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	manager := NewDeadLetterQueueManager(db)
	authMiddle := &AuthMiddleware{}
	auditLogger := NewAuditLogger(db)

	h := NewDLQAPIHandlers(manager, authMiddle, auditLogger)
	if h == nil {
		t.Fatal("NewDLQAPIHandlers returned nil")
	}
	if h.manager != manager || h.authMiddle != authMiddle || h.auditLogger != auditLogger {
		t.Errorf("NewDLQAPIHandlers did not wire fields verbatim: %+v", h)
	}
}

func TestGw3DLQ_RegisterRoutes_NoPanic(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	h := NewDLQAPIHandlers(NewDeadLetterQueueManager(db), &AuthMiddleware{}, NewAuditLogger(db))
	router := mux.NewRouter()

	// Registration only wraps handlers in middleware closures; it must not
	// invoke any of them, so a zero-value AuthMiddleware is safe here.
	h.RegisterRoutes(router)

	// Sanity: at least one of the routes we expect actually got registered.
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/dlq/entries", nil)
	match := &mux.RouteMatch{}
	if !router.Match(req, match) {
		t.Errorf("expected /api/v1/dlq/entries route to be registered")
	}
}

func TestGw3DLQ_LogDLQAction_WithClaimsAndFullFilter(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// persistEvent's INSERT is allowed to fail; logDLQAction discards the
	// LogSystemEvent error, so no expectation match is required for
	// correctness -- but supplying one keeps the mock quiet.
	mock.ExpectExec("INSERT INTO audit_events").WillReturnResult(sqlmock.NewResult(1, 1))

	h := &DLQAPIHandlers{
		manager:     NewDeadLetterQueueManager(db),
		auditLogger: NewAuditLogger(db),
	}

	claims := &JWTClaims{UserID: "u-1", Email: "admin@example.com", Role: "admin"}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/dlq/entries", nil)
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, claims)
	req = req.WithContext(ctx)

	filter := &DLQFilter{
		CommandType: "wg_add_peer",
		AgentID:     "agent-1",
		UserID:      "u-1",
		Status:      DLQStatus("pending"),
	}

	// Must not panic; exercises every filterMap branch.
	h.logDLQAction(req.Context(), req, "list_entries", filter)
}

func TestGw3DLQ_LogDLQAction_WithClaimsNilFilter(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mock.ExpectExec("INSERT INTO audit_events").WillReturnError(sql.ErrConnDone)

	h := &DLQAPIHandlers{auditLogger: NewAuditLogger(db)}
	claims := &JWTClaims{UserID: "u-2", Email: "admin2@example.com", Role: "admin"}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/dlq/stats", nil)
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, claims)
	req = req.WithContext(ctx)

	// filter == nil skips the filterMap block entirely.
	h.logDLQAction(req.Context(), req, "get_statistics", nil)
}

// ============================================================================
// ipsec_eap_users_api.go -- HandleCreateIPSecEAPUser
// ============================================================================

func TestGw3EAP_CreateUser_BadInterfaceID_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "notanint"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecEAPUser(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestGw3EAP_CreateUser_BadJSON_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader("{not json"))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecEAPUser(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestGw3EAP_CreateUser_ValidationEmptyUsername_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	body := `{"username":"","password":"longenough"}`
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecEAPUser(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Username is required") {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestGw3EAP_CreateUser_ValidationShortPassword_400(t *testing.T) {
	g, _ := newReadHandlerGateway(t)
	body := `{"username":"alice","password":"short"}`
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecEAPUser(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "at least 6 characters") {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestGw3EAP_CreateUser_InterfaceNotFound_404(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(3).
		WillReturnError(sql.ErrNoRows)

	body := `{"username":"alice","password":"longenough"}`
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecEAPUser(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGw3EAP_CreateUser_InterfaceLookupError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(3).
		WillReturnError(sqlmock.ErrCancelled)

	body := `{"username":"alice","password":"longenough"}`
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecEAPUser(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGw3EAP_CreateUser_InsertConflict_409(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 3, "agent-1", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(3).
		WillReturnRows(rows)
	mock.ExpectQuery(`INSERT INTO ipsec_eap_users`).
		WillReturnError(&pq.Error{Code: "23505"})

	body := `{"username":"alice","password":"longenough"}`
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecEAPUser(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGw3EAP_CreateUser_InsertGenericError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 3, "agent-1", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(3).
		WillReturnRows(rows)
	mock.ExpectQuery(`INSERT INTO ipsec_eap_users`).
		WillReturnError(sqlmock.ErrCancelled)

	body := `{"username":"alice","password":"longenough"}`
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecEAPUser(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGw3EAP_CreateUser_Success_201(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 3, "agent-1", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(3).
		WillReturnRows(rows)
	mock.ExpectQuery(`INSERT INTO ipsec_eap_users`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))

	body := `{"username":"alice","password":"longenough"}`
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleCreateIPSecEAPUser(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["username"] != "alice" {
		t.Errorf("body = %s", w.Body.String())
	}
}

// ============================================================================
// ipsec_eap_users_api.go -- HandleListIPSecEAPUsers (DB-reaching branches)
// ============================================================================

func TestGw3EAP_ListUsers_InterfaceNotFound_404(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(5).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleListIPSecEAPUsers(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGw3EAP_ListUsers_InterfaceLookupError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(5).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleListIPSecEAPUsers(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGw3EAP_ListUsers_ListQueryError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(rows, 5, "agent-1", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(5).
		WillReturnRows(rows)
	mock.ExpectQuery(`FROM ipsec_eap_users`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleListIPSecEAPUsers(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestGw3EAP_ListUsers_Success_200(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	ifaceRows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(ifaceRows, 5, "agent-1", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(5).
		WillReturnRows(ifaceRows)

	userRows := sqlmock.NewRows([]string{
		"id", "interface_id", "username", "enabled", "created_at", "updated_at",
	}).AddRow(1, 5, "bob", true, ipifCovFixedTime, ipifCovFixedTime)
	mock.ExpectQuery(`FROM ipsec_eap_users`).WillReturnRows(userRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleListIPSecEAPUsers(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"bob"`) {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestGw3EAP_ListUsers_Success_EmptyList200(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	ifaceRows := sqlmock.NewRows(ipifCovInterfaceColumns)
	ipifCovAddInterfaceRow(ifaceRows, 5, "agent-1", "ipsec0")
	mock.ExpectQuery(`FROM ipsec_interfaces i`).
		WithArgs(5).
		WillReturnRows(ifaceRows)
	mock.ExpectQuery(`FROM ipsec_eap_users`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "interface_id", "username", "enabled", "created_at", "updated_at",
		}))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleListIPSecEAPUsers(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"total":0`) {
		t.Errorf("body = %s", w.Body.String())
	}
}

// ============================================================================
// ipsec_eap_users_api.go -- getIPSecEAPUsers (internal helper)
// ============================================================================

func TestGw3EAP_GetIPSecEAPUsers_Success(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	rows := sqlmock.NewRows([]string{
		"id", "interface_id", "username", "password_encrypted", "enabled", "created_at", "updated_at",
	}).AddRow(1, 9, "carol", "s3cr3t!", true, ipifCovFixedTime, ipifCovFixedTime)
	mock.ExpectQuery(`FROM ipsec_eap_users`).WithArgs(9).WillReturnRows(rows)

	users, _ := g.getIPSecEAPUsers(context.Background(), 9)
	if len(users) != 1 {
		t.Fatalf("want 1 user, got %d", len(users))
	}
	if users[0].Username != "carol" || users[0].PasswordEncrypted != "s3cr3t!" {
		t.Errorf("unexpected user: %+v", users[0])
	}
}

func TestGw3EAP_GetIPSecEAPUsers_QueryError_ReturnsNil(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery(`FROM ipsec_eap_users`).WithArgs(9).WillReturnError(sqlmock.ErrCancelled)

	users, _ := g.getIPSecEAPUsers(context.Background(), 9)
	if users != nil {
		t.Errorf("want nil on query error, got %+v", users)
	}
}

// ============================================================================
// disk_cleanup_api.go -- HandleGetDiskCleanup / HandleUpdateDiskCleanup
// ============================================================================

func diskCleanupFullConfigRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"suricata_days", "openvpn_days", "postgresql_days", "web_backups_keep",
		"suricata_stats_max_mb", "disk_warning_percent",
		"postgresql_max_mb", "openvpn_max_mb", "journal_max_mb",
		"auto_enabled", "auto_hour",
		"last_run", "last_result",
	}).AddRow(3, 7, 7, 3, 500, 80, 200, 100, 200, true, 4, nil, nil)
}

func TestGw3Disk_HandleGetDiskCleanup_Success_200(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectQuery("FROM server_settings WHERE id = 1").WillReturnRows(diskCleanupFullConfigRows())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/disk/cleanup", nil)
	w := httptest.NewRecorder()
	g.HandleGetDiskCleanup(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["success"] != true {
		t.Errorf("body = %s", w.Body.String())
	}
	if _, ok := resp["disk"]; !ok {
		t.Errorf("expected disk usage in body: %s", w.Body.String())
	}
}

func TestGw3Disk_HandleUpdateDiskCleanup_BodyEmpty_Success_200(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectExec(`UPDATE server_settings SET`).WillReturnResult(sqlmock.NewResult(0, 1))
	req := httptest.NewRequest(http.MethodPut, "/api/v1/disk/cleanup", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// A failed write must be reported; the handler used to answer 200 for it.
func TestGw3Disk_HandleUpdateDiskCleanup_DBError_500(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	mock.ExpectExec(`UPDATE server_settings SET`).WillReturnError(fmt.Errorf("db down"))
	req := httptest.NewRequest(http.MethodPut, "/api/v1/disk/cleanup", strings.NewReader(`{"suricata_days": 5}`))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// An invalid field rejects the request before anything is written.
func TestGw3Disk_HandleUpdateDiskCleanup_InvalidLaterField_NoWrite(t *testing.T) {
	g, mock := newReadHandlerGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/disk/cleanup",
		strings.NewReader(`{"suricata_days": 5, "auto_hour": 30}`))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGw3Disk_HandleUpdateDiskCleanup_AllFieldsValid_Success_200(t *testing.T) {
	// One UPDATE stores every provided field; nil fields keep their value.
	g, mock := newReadHandlerGateway(t)
	mock.ExpectExec(`UPDATE server_settings SET`).
		WithArgs(5, 10, 14, 5, 250, nil, nil, nil, 90, true, 3).
		WillReturnResult(sqlmock.NewResult(0, 1))
	body := `{
		"suricata_days": 5,
		"openvpn_days": 10,
		"postgresql_days": 14,
		"web_backups_keep": 5,
		"suricata_stats_max_mb": 250,
		"disk_warning_percent": 90,
		"auto_enabled": true,
		"auto_hour": 3
	}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/disk/cleanup", strings.NewReader(body))
	w := httptest.NewRecorder()
	g.HandleUpdateDiskCleanup(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("body = %s", w.Body.String())
	}
}
