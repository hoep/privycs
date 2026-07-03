package main

// Coverage for cmd/gateway/access_control_api_routes.go HTTP handlers:
//   CreateNetworkGroup, GrantAccessFromMatrix, ResolveUserAccess.
//
// CreateNetworkGroup/GrantAccessFromMatrix's malformed-JSON and missing-field
// branches return before NewAccessControlRepository(h.repo.db) is ever
// called, so a zero-value *NetworkAccessAPIHandler is safe there. All three
// handlers' DB-error branches are exercised via a sqlmock-backed
// *NetworkAccessRepository whose queries fail with no expectations
// registered.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

func p3AcceContApiNewHandler(t *testing.T) *NetworkAccessAPIHandler {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &NetworkAccessAPIHandler{repo: &NetworkAccessRepository{db: db}}
}

// --- CreateNetworkGroup ---

func TestP3AcceContApiCreateNetworkGroupBadJSON(t *testing.T) {
	h := &NetworkAccessAPIHandler{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/network-groups", bytes.NewBufferString("not-json"))
	rec := httptest.NewRecorder()

	h.CreateNetworkGroup(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestP3AcceContApiCreateNetworkGroupMissingName(t *testing.T) {
	h := &NetworkAccessAPIHandler{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/network-groups", bytes.NewBufferString(`{}`))
	rec := httptest.NewRecorder()

	h.CreateNetworkGroup(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestP3AcceContApiCreateNetworkGroupDBError(t *testing.T) {
	h := p3AcceContApiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/network-groups",
		bytes.NewBufferString(`{"group_name":"engineering"}`))
	rec := httptest.NewRecorder()

	h.CreateNetworkGroup(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

// --- GrantAccessFromMatrix ---

func TestP3AcceContApiGrantAccessFromMatrixBadJSON(t *testing.T) {
	h := &NetworkAccessAPIHandler{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/access-control", bytes.NewBufferString("not-json"))
	rec := httptest.NewRecorder()

	h.GrantAccessFromMatrix(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestP3AcceContApiGrantAccessFromMatrixDBError(t *testing.T) {
	h := p3AcceContApiNewHandler(t)
	body := `{"user_id":"u1","network_id":"n1","access_type":"full"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/access-control", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()

	h.GrantAccessFromMatrix(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

// --- ResolveUserAccess ---

func TestP3AcceContApiResolveUserAccessDBError(t *testing.T) {
	h := p3AcceContApiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/access-control/resolve/u1/n1", nil)
	req = mux.SetURLVars(req, map[string]string{"user_id": "u1", "network_id": "n1"})
	rec := httptest.NewRecorder()

	h.ResolveUserAccess(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
