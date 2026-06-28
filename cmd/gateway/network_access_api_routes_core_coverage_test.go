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
)

// nacovHandler builds a NetworkAccessAPIHandler whose repo and groupsRepo are
// each backed by a dedicated sqlmock database. gateway is nil so triggerAccessSync
// performs no work (no goroutines spawned), keeping the tests deterministic.
func nacovHandler(t *testing.T) (*NetworkAccessAPIHandler, sqlmock.Sqlmock, sqlmock.Sqlmock) {
	t.Helper()
	netDB, netMock := testutil.NewSQLMock(t)
	groupsDB, groupsMock := testutil.NewSQLMock(t)
	h := &NetworkAccessAPIHandler{
		repo:       NewNetworkAccessRepository(netDB),
		groupsRepo: NewUserGroupsRepository(groupsDB),
	}
	return h, netMock, groupsMock
}

// nacovServe routes the request through a mux router on which only the handler
// under test is registered, populating path vars exactly as production routing
// would.
func nacovServe(method, path, body string, handler http.HandlerFunc, pattern string, userID string) *httptest.ResponseRecorder {
	router := mux.NewRouter()
	router.HandleFunc(pattern, handler).Methods(method)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if userID != "" {
		req = req.WithContext(context.WithValue(req.Context(), ctxKeyUserID, userID))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func nacovDecode(t *testing.T, rec *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode body: %v (body=%s)", err, rec.Body.String())
	}
	return m
}

// una* columns mirror the ListUserNetworkAccess / ListNetworkUsers scan order.
var nacovUNACols = []string{
	"id", "user_id", "network_id", "access_type", "allowed_protocols",
	"allowed_ports", "denied_ports", "is_active", "priority", "starts_at",
	"expires_at", "created_at", "updated_at", "created_by", "updated_by",
	"email", "network_name", "network_cidr",
}

// ===== ListUserNetworkAccess =====

func TestNACov_ListUserNetworkAccess_Success(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	now := time.Now()
	nm.ExpectQuery(`FROM user_network_access`).
		WithArgs("u-1").
		WillReturnRows(sqlmock.NewRows(nacovUNACols).
			AddRow("a-1", "u-1", "n-1", "full", nil, nil, nil, true, 100, nil, nil, now, now, nil, nil, "a@b.c", "lan", "10.0.0.0/24"))
	rec := nacovServe("GET", "/api/v1/users/u-1/network-access", "",
		h.ListUserNetworkAccess, "/api/v1/users/{user_id}/network-access", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	m := nacovDecode(t, rec)
	if m["count"].(float64) != 1 {
		t.Errorf("expected count 1, got %v", m["count"])
	}
}

func TestNACov_ListUserNetworkAccess_RepoError(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	nm.ExpectQuery(`FROM user_network_access`).WillReturnError(errors.New("boom"))
	rec := nacovServe("GET", "/api/v1/users/u-1/network-access", "",
		h.ListUserNetworkAccess, "/api/v1/users/{user_id}/network-access", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== RevokeUserNetworkAccess =====

func TestNACov_RevokeUserNetworkAccess_Success(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	nm.ExpectExec(`UPDATE user_network_access`).
		WithArgs("u-1", "n-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	rec := nacovServe("DELETE", "/api/v1/users/u-1/network-access/n-1", "",
		h.RevokeUserNetworkAccess, "/api/v1/users/{user_id}/network-access/{network_id}", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestNACov_RevokeUserNetworkAccess_NotFound(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	nm.ExpectExec(`UPDATE user_network_access`).
		WithArgs("u-1", "n-9").
		WillReturnResult(sqlmock.NewResult(0, 0))
	rec := nacovServe("DELETE", "/api/v1/users/u-1/network-access/n-9", "",
		h.RevokeUserNetworkAccess, "/api/v1/users/{user_id}/network-access/{network_id}", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== CheckUserNetworkAccess =====

func TestNACov_CheckUserNetworkAccess_HasAccess(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	now := time.Now()
	cols := []string{
		"id", "user_id", "network_id", "access_type", "allowed_protocols",
		"allowed_ports", "denied_ports", "is_active", "priority", "starts_at",
		"expires_at", "created_at", "updated_at", "network_name", "network_cidr",
	}
	nm.ExpectQuery(`FROM user_network_access`).
		WithArgs("u-1", "n-1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("a-1", "u-1", "n-1", "full", nil, nil, nil, true, 100, nil, nil, now, now, "lan", "10.0.0.0/24"))
	rec := nacovServe("GET", "/api/v1/users/u-1/network-access/n-1", "",
		h.CheckUserNetworkAccess, "/api/v1/users/{user_id}/network-access/{network_id}", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	m := nacovDecode(t, rec)
	if m["has_access"] != true {
		t.Errorf("expected has_access true, got %v", m["has_access"])
	}
}

func TestNACov_CheckUserNetworkAccess_NoRows(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	nm.ExpectQuery(`FROM user_network_access`).
		WithArgs("u-1", "n-2").
		WillReturnError(errors.New("sql: no rows in result set"))
	rec := nacovServe("GET", "/api/v1/users/u-1/network-access/n-2", "",
		h.CheckUserNetworkAccess, "/api/v1/users/{user_id}/network-access/{network_id}", "")
	// no-rows is wrapped into an error by sqlmock (not sql.ErrNoRows), so handler reports 500.
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== GetUserCombinedAccess =====

func TestNACov_GetUserCombinedAccess_RepoError(t *testing.T) {
	h, _, gm := nacovHandler(t)
	gm.ExpectQuery(`get_user_network_access_combined`).WillReturnError(errors.New("fn missing"))
	rec := nacovServe("GET", "/api/v1/users/u-1/network-access/combined", "",
		h.GetUserCombinedAccess, "/api/v1/users/{user_id}/network-access/combined", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== ListNetworkUsers =====

func TestNACov_ListNetworkUsers_Success(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	now := time.Now()
	cols := []string{
		"id", "user_id", "network_id", "access_type", "allowed_protocols",
		"allowed_ports", "denied_ports", "is_active", "priority", "starts_at",
		"expires_at", "created_at", "updated_at", "email", "network_name", "network_cidr",
	}
	nm.ExpectQuery(`FROM user_network_access`).
		WithArgs("n-1").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("a-1", "u-1", "n-1", "full", nil, nil, nil, true, 100, nil, nil, now, now, "a@b.c", "lan", "10.0.0.0/24"))
	rec := nacovServe("GET", "/api/v1/networks/n-1/users", "",
		h.ListNetworkUsers, "/api/v1/networks/{network_id}/users", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	m := nacovDecode(t, rec)
	if m["count"].(float64) != 1 {
		t.Errorf("expected count 1, got %v", m["count"])
	}
}

func TestNACov_ListNetworkUsers_RepoError(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	nm.ExpectQuery(`FROM user_network_access`).WillReturnError(errors.New("boom"))
	rec := nacovServe("GET", "/api/v1/networks/n-1/users", "",
		h.ListNetworkUsers, "/api/v1/networks/{network_id}/users", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== ListExpiringAccess =====

func TestNACov_ListExpiringAccess_RepoError(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	nm.ExpectQuery(`FROM user_network_access`).WillReturnError(errors.New("boom"))
	rec := nacovServe("GET", "/api/v1/network-access/expiring", "",
		h.ListExpiringAccess, "/api/v1/network-access/expiring", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== ListAllNetworkAccess =====

func TestNACov_ListAllNetworkAccess_Success(t *testing.T) {
	h, nm, gm := nacovHandler(t)
	now := time.Now()
	userCols := []string{
		"id", "user_id", "network_id", "access_type", "allowed_protocols",
		"allowed_ports", "denied_ports", "is_active", "priority", "starts_at",
		"expires_at", "created_at", "updated_at", "created_by", "updated_by",
		"user_email", "network_name", "network_cidr",
	}
	nm.ExpectQuery(`FROM user_network_access`).
		WillReturnRows(sqlmock.NewRows(userCols).
			AddRow("a-1", "u-1", "n-1", "full", nil, nil, nil, true, 100, nil, nil, now, now, nil, nil, "a@b.c", "lan", "10.0.0.0/24"))
	groupCols := []string{
		"id", "user_group_id", "network_id", "access_type", "allowed_protocols",
		"allowed_ports", "denied_ports", "is_active", "priority", "starts_at",
		"expires_at", "created_at", "updated_at", "created_by", "updated_by",
		"group_name", "network_name", "network_cidr",
	}
	gm.ExpectQuery(`FROM group_network_access`).
		WillReturnRows(sqlmock.NewRows(groupCols).
			AddRow("ga-1", "g-1", "n-1", "full", nil, nil, nil, true, 100, nil, nil, now, now, nil, nil, "devs", "lan", "10.0.0.0/24"))
	rec := nacovServe("GET", "/api/v1/network-access", "",
		h.ListAllNetworkAccess, "/api/v1/network-access", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	m := nacovDecode(t, rec)
	if m["total_count"].(float64) != 2 {
		t.Errorf("expected total_count 2, got %v", m["total_count"])
	}
}

func TestNACov_ListAllNetworkAccess_UserRepoError(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	nm.ExpectQuery(`FROM user_network_access`).WillReturnError(errors.New("boom"))
	rec := nacovServe("GET", "/api/v1/network-access", "",
		h.ListAllNetworkAccess, "/api/v1/network-access", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== ListNetworks =====

func TestNACov_ListNetworks_Success(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	now := time.Now()
	cols := []string{
		"id", "network_name", "network_cidr", "network_type", "location",
		"description", "tags", "is_active", "created_at", "updated_at", "vlan_id",
	}
	nm.ExpectQuery(`FROM networks`).
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("n-1", "lan", "10.0.0.0/24", "internal", nil, nil, nil, true, now, now, nil))
	rec := nacovServe("GET", "/api/v1/networks", "",
		h.ListNetworks, "/api/v1/networks", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	m := nacovDecode(t, rec)
	if m["count"].(float64) != 1 {
		t.Errorf("expected count 1, got %v", m["count"])
	}
}

func TestNACov_ListNetworks_RepoError(t *testing.T) {
	h, nm, _ := nacovHandler(t)
	nm.ExpectQuery(`FROM networks`).WillReturnError(errors.New("boom"))
	rec := nacovServe("GET", "/api/v1/networks", "",
		h.ListNetworks, "/api/v1/networks", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// ===== TriggerSyncAll =====

func TestNACov_TriggerSyncAll_NoGateway(t *testing.T) {
	h, _, _ := nacovHandler(t)
	// gateway is nil so triggerAccessSync is a no-op; the handler must still
	// respond 200 with the sync-triggered message.
	rec := nacovServe("POST", "/api/v1/network-access/sync", "",
		h.TriggerSyncAll, "/api/v1/network-access/sync", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rec.Code, rec.Body.String())
	}
	m := nacovDecode(t, rec)
	if m["message"] != "Network access sync triggered" {
		t.Errorf("unexpected message: %v", m["message"])
	}
}

// ===== RegisterNetworkAccessRoutes =====

func TestNACov_RegisterNetworkAccessRoutes_NoPanic(t *testing.T) {
	h, _, _ := nacovHandler(t)
	router := mux.NewRouter()
	// Should wire up all sub-route modules without dereferencing nil repos.
	h.RegisterNetworkAccessRoutes(router)
	// Confirm a representative registered route matches.
	req := httptest.NewRequest("POST", "/api/v1/network-access/sync", nil)
	var match mux.RouteMatch
	if !router.Match(req, &match) {
		t.Fatalf("expected /api/v1/network-access/sync to be registered")
	}
}
