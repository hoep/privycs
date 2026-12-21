package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"

	"github.com/gorilla/mux"
	"github.com/lib/pq"
)

// ugcovHandler builds a NetworkAccessAPIHandler whose groupsRepo and repo are
// backed by separate sqlmock databases. gateway is left nil so triggerAccessSync
// is a no-op (it spawns goroutines only when gateway != nil), keeping tests
// deterministic and race-free.
func ugcovHandler(t *testing.T) (*NetworkAccessAPIHandler, sqlmock.Sqlmock, sqlmock.Sqlmock) {
	t.Helper()
	groupsDB, groupsMock := testutil.NewSQLMock(t)
	netDB, netMock := testutil.NewSQLMock(t)
	h := &NetworkAccessAPIHandler{
		repo:       NewNetworkAccessRepository(netDB),
		groupsRepo: NewUserGroupsRepository(groupsDB),
	}
	return h, groupsMock, netMock
}

// ugcovDo dispatches a request through a mux router so {group_id} / {user_id} /
// {network_id} path vars are populated exactly as in production.
func ugcovDo(h *NetworkAccessAPIHandler, method, path, body string, userID string) *httptest.ResponseRecorder {
	router := ugcovRouter(h)
	var rdr *strings.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	} else {
		rdr = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, rdr)
	if userID != "" {
		req = req.WithContext(context.WithValue(req.Context(), ctxKeyUserID, userID))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// ugcovRouter maps the user-group paths of registerNetworkAccessRoutes to
// their handlers, without the auth middleware.
func ugcovRouter(h *NetworkAccessAPIHandler) *mux.Router {
	router := mux.NewRouter()
	router.HandleFunc("/api/v1/user-groups", h.CreateUserGroup).Methods("POST")
	router.HandleFunc("/api/v1/user-groups", h.ListUserGroups).Methods("GET")
	router.HandleFunc("/api/v1/user-groups/{group_id}", h.GetUserGroup).Methods("GET")
	router.HandleFunc("/api/v1/user-groups/{group_id}", h.UpdateUserGroup).Methods("PUT")
	router.HandleFunc("/api/v1/user-groups/{group_id}", h.DeleteUserGroup).Methods("DELETE")
	router.HandleFunc("/api/v1/user-groups/{group_id}/members", h.AddGroupMember).Methods("POST")
	router.HandleFunc("/api/v1/user-groups/{group_id}/members", h.ListGroupMembers).Methods("GET")
	router.HandleFunc("/api/v1/user-groups/{group_id}/members/{user_id}", h.RemoveGroupMember).Methods("DELETE")
	router.HandleFunc("/api/v1/user-groups/{group_id}/network-access", h.GrantGroupNetworkAccess).Methods("POST")
	router.HandleFunc("/api/v1/user-groups/{group_id}/network-access", h.ListGroupNetworkAccess).Methods("GET")
	router.HandleFunc("/api/v1/user-groups/{group_id}/network-access/{network_id}", h.RevokeGroupNetworkAccess).Methods("DELETE")
	return router
}

func ugcovDecode(t *testing.T, rec *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode body: %v (body=%s)", err, rec.Body.String())
	}
	return m
}

var ugcovGroupCols = []string{
	"id", "group_name", "description", "is_active",
	"created_at", "updated_at", "created_by", "updated_by",
}

// ===== CreateUserGroup =====

func TestUGCov_CreateUserGroup_Success(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	now := time.Now()
	gm.ExpectQuery(`INSERT INTO user_groups`).
		WithArgs("devs", "dev team", "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21").
		WillReturnRows(sqlmock.NewRows(ugcovGroupCols).
			AddRow("g-1", "devs", "dev team", true, now, now, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21", "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21"))

	rec := ugcovDo(h, "POST", "/api/v1/user-groups", `{"group_name":"devs","description":"dev team"}`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21")
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	m := ugcovDecode(t, rec)
	if m["success"] != true {
		t.Errorf("expected success true, got %v", m["success"])
	}
}

func TestUGCov_CreateUserGroup_BadJSON(t *testing.T) {
	h, _, _ := ugcovHandler(t)
	rec := ugcovDo(h, "POST", "/api/v1/user-groups", `{not-json`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUGCov_CreateUserGroup_MissingName(t *testing.T) {
	h, _, _ := ugcovHandler(t)
	rec := ugcovDo(h, "POST", "/api/v1/user-groups", `{"group_name":"","description":"x"}`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	m := ugcovDecode(t, rec)
	if m["message"] != "group_name is required" {
		t.Errorf("unexpected message: %v", m["message"])
	}
}

func TestUGCov_CreateUserGroup_RepoError(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectQuery(`INSERT INTO user_groups`).
		WillReturnError(errors.New("db down"))
	rec := ugcovDo(h, "POST", "/api/v1/user-groups", `{"group_name":"x"}`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== ListUserGroups =====

func TestUGCov_ListUserGroups_Success(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	now := time.Now()
	cols := []string{"id", "group_name", "description", "is_active", "created_at", "updated_at", "member_count", "network_count"}
	gm.ExpectQuery(`FROM user_groups`).
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("g-1", "devs", "team", true, now, now, 2, 1).
			AddRow("g-2", "ops", "", true, now, now, 0, 0))
	rec := ugcovDo(h, "GET", "/api/v1/user-groups", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	m := ugcovDecode(t, rec)
	if m["count"].(float64) != 2 {
		t.Errorf("expected count 2, got %v", m["count"])
	}
}

func TestUGCov_ListUserGroups_RepoError(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectQuery(`FROM user_groups`).WillReturnError(errors.New("boom"))
	rec := ugcovDo(h, "GET", "/api/v1/user-groups?active_only=true", "", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== GetUserGroup =====

func TestUGCov_GetUserGroup_Success(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	now := time.Now()
	cols := []string{"id", "group_name", "description", "is_active", "created_at", "updated_at", "created_by", "updated_by", "member_count", "network_count"}
	gm.ExpectQuery(`FROM user_groups`).
		WithArgs("g-1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("g-1", "devs", "team", true, now, now, nil, nil, 3, 2))
	rec := ugcovDo(h, "GET", "/api/v1/user-groups/g-1", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestUGCov_GetUserGroup_NotFound(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectQuery(`FROM user_groups`).
		WithArgs("missing").
		WillReturnError(errors.New("no rows"))
	rec := ugcovDo(h, "GET", "/api/v1/user-groups/missing", "", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

// ===== UpdateUserGroup =====

func TestUGCov_UpdateUserGroup_Success(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	now := time.Now()
	gm.ExpectQuery(`UPDATE user_groups`).
		WithArgs("renamed", "newdesc", "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b29", "g-1").
		WillReturnRows(sqlmock.NewRows(ugcovGroupCols).
			AddRow("g-1", "renamed", "newdesc", true, now, now, nil, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b29"))
	rec := ugcovDo(h, "PUT", "/api/v1/user-groups/g-1", `{"group_name":"renamed","description":"newdesc"}`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b29")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

// The Active switch is stored (it was ignored before 0.9.6.53).
func TestUGCov_UpdateUserGroup_SwitchOffIsStored(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	now := time.Now()
	gm.ExpectQuery(`UPDATE user_groups`).
		WillReturnRows(sqlmock.NewRows(ugcovGroupCols).
			AddRow("g-1", "staff", "", true, now, now, nil, nil))
	gm.ExpectExec(`UPDATE user_groups SET is_active = \$1`).
		WithArgs(false, sqlmock.AnyArg(), "g-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	rec := ugcovDo(h, "PUT", "/api/v1/user-groups/g-1", `{"group_name":"staff","is_active":false}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"is_active":false`) {
		t.Errorf("response must show the group switched off: %s", rec.Body.String())
	}
	if err := gm.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// An unchanged Active value writes nothing extra.
func TestUGCov_UpdateUserGroup_UnchangedActiveWritesNothing(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	now := time.Now()
	gm.ExpectQuery(`UPDATE user_groups`).
		WillReturnRows(sqlmock.NewRows(ugcovGroupCols).
			AddRow("g-1", "staff", "", true, now, now, nil, nil))
	rec := ugcovDo(h, "PUT", "/api/v1/user-groups/g-1", `{"group_name":"staff","is_active":true}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if err := gm.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestUGCov_UpdateUserGroup_DuplicateNameIs409(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectQuery(`UPDATE user_groups`).WillReturnError(&pq.Error{Code: "23505"})
	rec := ugcovDo(h, "PUT", "/api/v1/user-groups/g-1", `{"group_name":"taken"}`, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}
}

func TestUGCov_UpdateUserGroup_BadJSON(t *testing.T) {
	h, _, _ := ugcovHandler(t)
	rec := ugcovDo(h, "PUT", "/api/v1/user-groups/g-1", `bad`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b29")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUGCov_UpdateUserGroup_RepoError(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectQuery(`UPDATE user_groups`).WillReturnError(errors.New("fail"))
	rec := ugcovDo(h, "PUT", "/api/v1/user-groups/g-1", `{"group_name":"x"}`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b29")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== DeleteUserGroup =====

func TestUGCov_DeleteUserGroup_Success(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectExec(`DELETE FROM user_groups`).
		WithArgs("g-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	rec := ugcovDo(h, "DELETE", "/api/v1/user-groups/g-1", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestUGCov_DeleteUserGroup_NotFound(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectExec(`DELETE FROM user_groups`).
		WithArgs("g-x").
		WillReturnResult(sqlmock.NewResult(0, 0))
	rec := ugcovDo(h, "DELETE", "/api/v1/user-groups/g-x", "", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== AddGroupMember =====

func TestUGCov_AddGroupMember_Success(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	now := time.Now()
	cols := []string{"id", "user_group_id", "user_id", "is_active", "added_at", "added_by"}
	gm.ExpectQuery(`INSERT INTO user_group_members`).
		WithArgs("g-1", "u-1", "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21").
		WillReturnRows(sqlmock.NewRows(cols).AddRow("m-1", "g-1", "u-1", true, now, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21"))
	rec := ugcovDo(h, "POST", "/api/v1/user-groups/g-1/members", `{"user_id":"u-1"}`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestUGCov_AddGroupMember_MissingUserID(t *testing.T) {
	h, _, _ := ugcovHandler(t)
	rec := ugcovDo(h, "POST", "/api/v1/user-groups/g-1/members", `{"user_id":""}`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// ===== ListGroupMembers =====

func TestUGCov_ListGroupMembers_Success(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	now := time.Now()
	cols := []string{"id", "user_group_id", "user_id", "is_active", "added_at", "added_by", "email", "first_name", "last_name", "full_name", "group_name"}
	gm.ExpectQuery(`FROM user_group_members`).
		WithArgs("g-1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("m-1", "g-1", "u-1", true, now, nil, "a@b.c", "A", "B", "A B", "devs"))
	rec := ugcovDo(h, "GET", "/api/v1/user-groups/g-1/members", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	m := ugcovDecode(t, rec)
	if m["count"].(float64) != 1 {
		t.Errorf("expected count 1, got %v", m["count"])
	}
}

func TestUGCov_ListGroupMembers_RepoError(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectQuery(`FROM user_group_members`).WillReturnError(errors.New("oops"))
	rec := ugcovDo(h, "GET", "/api/v1/user-groups/g-1/members", "", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== RemoveGroupMember =====

func TestUGCov_RemoveGroupMember_Success(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectExec(`UPDATE user_group_members`).
		WithArgs("g-1", "u-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	rec := ugcovDo(h, "DELETE", "/api/v1/user-groups/g-1/members/u-1", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestUGCov_RemoveGroupMember_NotFound(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectExec(`UPDATE user_group_members`).
		WithArgs("g-1", "u-2").
		WillReturnResult(sqlmock.NewResult(0, 0))
	rec := ugcovDo(h, "DELETE", "/api/v1/user-groups/g-1/members/u-2", "", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== GrantGroupNetworkAccess =====

func TestUGCov_GrantGroupNetworkAccess_Single(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	now := time.Now()
	cols := []string{
		"id", "user_group_id", "network_id", "access_type", "allowed_protocols",
		"allowed_ports", "denied_ports", "is_active", "priority", "starts_at",
		"expires_at", "created_at", "updated_at", "created_by", "updated_by",
	}
	gm.ExpectQuery(`INSERT INTO group_network_access`).
		WithArgs("g-1", "n-1", "full", "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("ga-1", "g-1", "n-1", "full", nil, nil, nil, true, 100, nil, nil, now, now, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21", "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21"))
	rec := ugcovDo(h, "POST", "/api/v1/user-groups/g-1/network-access", `{"network_id":"n-1","access_type":"full"}`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestUGCov_GrantGroupNetworkAccess_MissingNetwork(t *testing.T) {
	h, _, _ := ugcovHandler(t)
	rec := ugcovDo(h, "POST", "/api/v1/user-groups/g-1/network-access", `{"network_id":"","access_type":"full"}`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUGCov_GrantGroupNetworkAccess_MissingAccessType(t *testing.T) {
	h, _, _ := ugcovHandler(t)
	rec := ugcovDo(h, "POST", "/api/v1/user-groups/g-1/network-access", `{"network_id":"n-1","access_type":""}`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestUGCov_GrantGroupNetworkAccess_All(t *testing.T) {
	h, gm, nm := ugcovHandler(t)
	now := time.Now()
	netCols := []string{
		"id", "network_name", "network_cidr", "network_type", "location",
		"description", "tags", "is_active", "created_at", "updated_at", "vlan_id",
	}
	nm.ExpectQuery(`FROM networks`).
		WillReturnRows(sqlmock.NewRows(netCols).
			AddRow("n-1", "lan", "10.0.0.0/24", "internal", nil, nil, nil, true, now, now, nil))
	gaCols := []string{
		"id", "user_group_id", "network_id", "access_type", "allowed_protocols",
		"allowed_ports", "denied_ports", "is_active", "priority", "starts_at",
		"expires_at", "created_at", "updated_at", "created_by", "updated_by",
	}
	gm.ExpectQuery(`INSERT INTO group_network_access`).
		WithArgs("g-1", "n-1", "full", "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21").
		WillReturnRows(sqlmock.NewRows(gaCols).
			AddRow("ga-1", "g-1", "n-1", "full", nil, nil, nil, true, 100, nil, nil, now, now, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21", "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21"))
	rec := ugcovDo(h, "POST", "/api/v1/user-groups/g-1/network-access", `{"network_id":"all","access_type":"full"}`, "0b6f3c2a-1d4e-4f5a-9b8c-7d6e5f4a3b21")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	m := ugcovDecode(t, rec)
	if m["granted_count"].(float64) != 1 {
		t.Errorf("expected granted_count 1, got %v", m["granted_count"])
	}
}

// ===== ListGroupNetworkAccess =====

func TestUGCov_ListGroupNetworkAccess_Success(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	now := time.Now()
	cols := []string{
		"id", "user_group_id", "network_id", "access_type", "allowed_protocols",
		"allowed_ports", "denied_ports", "is_active", "priority", "starts_at",
		"expires_at", "created_at", "updated_at", "group_name", "network_name", "network_cidr",
	}
	gm.ExpectQuery(`FROM group_network_access`).
		WithArgs("g-1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("ga-1", "g-1", "n-1", "full", nil, nil, nil, true, 100, nil, nil, now, now, "devs", "lan", "10.0.0.0/24"))
	rec := ugcovDo(h, "GET", "/api/v1/user-groups/g-1/network-access", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestUGCov_ListGroupNetworkAccess_RepoError(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectQuery(`FROM group_network_access`).WillReturnError(errors.New("nope"))
	rec := ugcovDo(h, "GET", "/api/v1/user-groups/g-1/network-access", "", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== RevokeGroupNetworkAccess =====

func TestUGCov_RevokeGroupNetworkAccess_Success(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectExec(`UPDATE group_network_access`).
		WithArgs("g-1", "n-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	rec := ugcovDo(h, "DELETE", "/api/v1/user-groups/g-1/network-access/n-1", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestUGCov_RevokeGroupNetworkAccess_NotFound(t *testing.T) {
	h, gm, _ := ugcovHandler(t)
	gm.ExpectExec(`UPDATE group_network_access`).
		WithArgs("g-1", "n-2").
		WillReturnResult(sqlmock.NewResult(0, 0))
	rec := ugcovDo(h, "DELETE", "/api/v1/user-groups/g-1/network-access/n-2", "", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
