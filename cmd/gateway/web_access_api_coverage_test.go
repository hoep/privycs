package main

// Coverage tests for the WebAccessAPIHandler HTTP handlers in web_access_api.go.
//
// These tests never touch a real database, network, certbot, nginx or
// Cloudflare. The handler's service layer is driven by an in-test fake that
// implements services.WebAccessResourceStore, so the happy paths (200/201) and
// the service-level error/validation paths (400/500) are exercised without any
// I/O. Handlers that reach for h.repo / Cloudflare / certbot / nginx are only
// exercised on their early validation return (invalid-ID 400), which fires
// before any of that machinery runs.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
)

// waCovStore is a fake WebAccessResourceStore. Each method returns the
// configured value/error so handler branches can be steered deterministically.
type waCovStore struct {
	listResErr   error
	listRes      []repository.WebAccessResource
	getResErr    error
	getRes       *repository.WebAccessResource
	createResID  int
	createResErr error
	updateResErr error
	deleteResErr error
	statsErr     error
	stats        *repository.WebAccessStats
	listDomErr   error
	listDom      []repository.WebAccessDomain
	getDomErr    error
	getDom       *repository.WebAccessDomain
	createDomID  int
	createDomErr error
	updateDomErr error
}

func (s *waCovStore) ListResources(ctx context.Context, search, status string) ([]repository.WebAccessResource, error) {
	return s.listRes, s.listResErr
}
func (s *waCovStore) GetResource(ctx context.Context, id int) (*repository.WebAccessResource, error) {
	return s.getRes, s.getResErr
}
func (s *waCovStore) CreateResource(ctx context.Context, res *repository.WebAccessResource) (int, error) {
	return s.createResID, s.createResErr
}
func (s *waCovStore) UpdateResource(ctx context.Context, id int, res *repository.WebAccessResource) error {
	return s.updateResErr
}
func (s *waCovStore) DeleteResource(ctx context.Context, id int) error { return s.deleteResErr }
func (s *waCovStore) GetStats(ctx context.Context) (*repository.WebAccessStats, error) {
	return s.stats, s.statsErr
}
func (s *waCovStore) ListDomains(ctx context.Context) ([]repository.WebAccessDomain, error) {
	return s.listDom, s.listDomErr
}
func (s *waCovStore) GetDomain(ctx context.Context, id int) (*repository.WebAccessDomain, error) {
	return s.getDom, s.getDomErr
}
func (s *waCovStore) CreateDomain(ctx context.Context, d *repository.WebAccessDomain) (int, error) {
	return s.createDomID, s.createDomErr
}
func (s *waCovStore) UpdateDomain(ctx context.Context, id int, d *repository.WebAccessDomain) error {
	return s.updateDomErr
}

// newWebAccHandler builds a WebAccessAPIHandler whose service wraps the supplied
// fake store. The concrete repo and gateway are left nil; the handlers tested
// against this helper either never dereference them or only do so after the
// fake-backed service path returns.
func newWebAccHandler(store *waCovStore) *WebAccessAPIHandler {
	return &WebAccessAPIHandler{
		repo:    nil,
		service: services.NewWebAccessService(store),
		gateway: nil,
	}
}

// waCovDecode decodes a recorded JSON body into a generic map.
func waCovDecode(t *testing.T, rr *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &m); err != nil {
		t.Fatalf("response body is not JSON: %v (body=%q)", err, rr.Body.String())
	}
	return m
}

// waCovReq builds a request with optional mux vars and JSON body.
func waCovReq(method, body string, vars map[string]string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, "/", nil)
	} else {
		r = httptest.NewRequest(method, "/", strings.NewReader(body))
	}
	if vars != nil {
		r = mux.SetURLVars(r, vars)
	}
	return r
}

// --- HandleListResources ---

func TestWebAcc_ListResources_OK(t *testing.T) {
	h := newWebAccHandler(&waCovStore{listRes: []repository.WebAccessResource{{ID: 1, Name: "r"}}})
	rr := httptest.NewRecorder()
	h.HandleListResources(rr, httptest.NewRequest(http.MethodGet, "/?search=a&status=active", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	if m := waCovDecode(t, rr); m["success"] != true {
		t.Fatalf("success != true: %v", m)
	}
}

func TestWebAcc_ListResources_DBError(t *testing.T) {
	h := newWebAccHandler(&waCovStore{listResErr: errors.New("boom")})
	rr := httptest.NewRecorder()
	h.HandleListResources(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

// --- HandleCreateResource ---

func TestWebAcc_CreateResource_Created(t *testing.T) {
	h := newWebAccHandler(&waCovStore{createResID: 7, getRes: &repository.WebAccessResource{ID: 7, Name: "ok"}})
	body := `{"name":"ok","subdomain":"app","target_host":"10.0.0.1","domain_id":1}`
	rr := httptest.NewRecorder()
	h.HandleCreateResource(rr, waCovReq(http.MethodPost, body, nil))
	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body=%s)", rr.Code, rr.Body.String())
	}
}

func TestWebAcc_CreateResource_BadJSON(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.HandleCreateResource(rr, waCovReq(http.MethodPost, `{not-json`, nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestWebAcc_CreateResource_ValidationError(t *testing.T) {
	// Missing required fields -> service returns *ValidationError -> 400.
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.HandleCreateResource(rr, waCovReq(http.MethodPost, `{"name":""}`, nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (validation)", rr.Code)
	}
}

func TestWebAcc_CreateResource_DBError(t *testing.T) {
	h := newWebAccHandler(&waCovStore{createResErr: errors.New("insert failed")})
	body := `{"name":"ok","subdomain":"app","target_host":"10.0.0.1","domain_id":1}`
	rr := httptest.NewRecorder()
	h.HandleCreateResource(rr, waCovReq(http.MethodPost, body, nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

// --- HandleGetResource ---

func TestWebAcc_GetResource_OK(t *testing.T) {
	h := newWebAccHandler(&waCovStore{getRes: &repository.WebAccessResource{ID: 3}})
	rr := httptest.NewRecorder()
	h.HandleGetResource(rr, waCovReq(http.MethodGet, "", map[string]string{"id": "3"}))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
}

func TestWebAcc_GetResource_BadID(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.HandleGetResource(rr, waCovReq(http.MethodGet, "", map[string]string{"id": "abc"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestWebAcc_GetResource_NotFound(t *testing.T) {
	h := newWebAccHandler(&waCovStore{getResErr: errors.New("no rows")})
	rr := httptest.NewRecorder()
	h.HandleGetResource(rr, waCovReq(http.MethodGet, "", map[string]string{"id": "9"}))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rr.Code)
	}
}

// --- HandleUpdateResource ---

func TestWebAcc_UpdateResource_OK(t *testing.T) {
	h := newWebAccHandler(&waCovStore{getRes: &repository.WebAccessResource{ID: 4}})
	rr := httptest.NewRecorder()
	h.HandleUpdateResource(rr, waCovReq(http.MethodPut, `{"name":"App","subdomain":"app","domain_id":1,"target_host":"10.0.0.5","target_port":8080,"target_protocol":"http","path_mode":"rewrite"}`, map[string]string{"id": "4"}))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rr.Code, rr.Body.String())
	}
}

// The update replaces every column: a partial body is refused instead of
// blanking the fields it leaves out.
func TestWebAcc_UpdateResource_PartialBodyRefused(t *testing.T) {
	h := newWebAccHandler(&waCovStore{getRes: &repository.WebAccessResource{ID: 4}})
	rr := httptest.NewRecorder()
	h.HandleUpdateResource(rr, waCovReq(http.MethodPut, `{"path_mode":"rewrite"}`, map[string]string{"id": "4"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestWebAcc_UpdateResource_BadID(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.HandleUpdateResource(rr, waCovReq(http.MethodPut, `{}`, map[string]string{"id": "x"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestWebAcc_UpdateResource_BadJSON(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.HandleUpdateResource(rr, waCovReq(http.MethodPut, `{bad`, map[string]string{"id": "4"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestWebAcc_UpdateResource_DBError(t *testing.T) {
	h := newWebAccHandler(&waCovStore{updateResErr: errors.New("update failed")})
	rr := httptest.NewRecorder()
	h.HandleUpdateResource(rr, waCovReq(http.MethodPut, `{"name":"App","subdomain":"app","domain_id":1,"target_host":"10.0.0.5","target_port":8080,"target_protocol":"http","path_mode":"none"}`, map[string]string{"id": "4"}))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

// --- HandleDeleteResource ---

func TestWebAcc_DeleteResource_OK(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.HandleDeleteResource(rr, waCovReq(http.MethodDelete, "", map[string]string{"id": "5"}))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
}

func TestWebAcc_DeleteResource_BadID(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.HandleDeleteResource(rr, waCovReq(http.MethodDelete, "", map[string]string{"id": "nope"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestWebAcc_DeleteResource_DBError(t *testing.T) {
	h := newWebAccHandler(&waCovStore{deleteResErr: errors.New("delete failed")})
	rr := httptest.NewRecorder()
	h.HandleDeleteResource(rr, waCovReq(http.MethodDelete, "", map[string]string{"id": "5"}))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

// --- HandleGetStats ---

func TestWebAcc_GetStats_OK(t *testing.T) {
	h := newWebAccHandler(&waCovStore{stats: &repository.WebAccessStats{Total: 2, Active: 1}})
	rr := httptest.NewRecorder()
	h.HandleGetStats(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
}

func TestWebAcc_GetStats_DBError(t *testing.T) {
	h := newWebAccHandler(&waCovStore{statsErr: errors.New("agg failed")})
	rr := httptest.NewRecorder()
	h.HandleGetStats(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

// --- HandleListDomains ---

func TestWebAcc_ListDomains_OK(t *testing.T) {
	h := newWebAccHandler(&waCovStore{listDom: []repository.WebAccessDomain{{ID: 1, BaseDomain: "example.com"}}})
	rr := httptest.NewRecorder()
	h.HandleListDomains(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
}

func TestWebAcc_ListDomains_DBError(t *testing.T) {
	h := newWebAccHandler(&waCovStore{listDomErr: errors.New("boom")})
	rr := httptest.NewRecorder()
	h.HandleListDomains(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

// --- HandleCreateDomain ---

func TestWebAcc_CreateDomain_Created(t *testing.T) {
	h := newWebAccHandler(&waCovStore{createDomID: 2, getDom: &repository.WebAccessDomain{ID: 2, BaseDomain: "x.com"}})
	rr := httptest.NewRecorder()
	h.HandleCreateDomain(rr, waCovReq(http.MethodPost, `{"base_domain":"x.com"}`, nil))
	if rr.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body=%s)", rr.Code, rr.Body.String())
	}
}

func TestWebAcc_CreateDomain_BadJSON(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.HandleCreateDomain(rr, waCovReq(http.MethodPost, `{bad`, nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestWebAcc_CreateDomain_ValidationError(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.HandleCreateDomain(rr, waCovReq(http.MethodPost, `{"base_domain":""}`, nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (validation)", rr.Code)
	}
}

func TestWebAcc_CreateDomain_DBError(t *testing.T) {
	h := newWebAccHandler(&waCovStore{createDomErr: errors.New("insert failed")})
	rr := httptest.NewRecorder()
	h.HandleCreateDomain(rr, waCovReq(http.MethodPost, `{"base_domain":"x.com"}`, nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

// --- HandleUpdateDomain ---

func TestWebAcc_UpdateDomain_OK(t *testing.T) {
	h := newWebAccHandler(&waCovStore{getDom: &repository.WebAccessDomain{ID: 6, BaseDomain: "y.com"}})
	rr := httptest.NewRecorder()
	h.HandleUpdateDomain(rr, waCovReq(http.MethodPut, `{"base_domain":"y.com"}`, map[string]string{"id": "6"}))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
}

// The certificate, nginx block and DNS records belong to the name: a rename
// of the row alone is refused.
func TestWebAcc_UpdateDomain_RenameRefused(t *testing.T) {
	h := newWebAccHandler(&waCovStore{getDom: &repository.WebAccessDomain{ID: 6, BaseDomain: "y.com"}})
	rr := httptest.NewRecorder()
	h.HandleUpdateDomain(rr, waCovReq(http.MethodPut, `{"base_domain":"z.com"}`, map[string]string{"id": "6"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestWebAcc_UpdateDomain_BadID(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.HandleUpdateDomain(rr, waCovReq(http.MethodPut, `{}`, map[string]string{"id": "z"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestWebAcc_UpdateDomain_BadJSON(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.HandleUpdateDomain(rr, waCovReq(http.MethodPut, `{bad`, map[string]string{"id": "6"}))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

func TestWebAcc_UpdateDomain_DBError(t *testing.T) {
	h := newWebAccHandler(&waCovStore{getDom: &repository.WebAccessDomain{ID: 6, BaseDomain: "y.com"}, updateDomErr: errors.New("update failed")})
	rr := httptest.NewRecorder()
	h.HandleUpdateDomain(rr, waCovReq(http.MethodPut, `{"base_domain":"y.com"}`, map[string]string{"id": "6"}))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rr.Code)
	}
}

// --- Repo/Cloudflare/certbot handlers: early invalid-ID 400 only ---
// These handlers reach for h.repo / Cloudflare / certbot once past the ID
// parse; the bad-ID branch returns 400 before any of that runs, so it is the
// only branch safe to exercise without external dependencies.

func TestWebAcc_RepoBackedHandlers_BadID(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	cases := []struct {
		name string
		fn   func(http.ResponseWriter, *http.Request)
	}{
		{"TriggerHealthCheck", h.HandleTriggerHealthCheck},
		{"DeleteDomain", h.HandleDeleteDomain},
		{"GenerateCert", h.HandleGenerateCert},
		{"GetCertStatus", h.HandleGetCertStatus},
		{"GetHealthHistory", h.HandleGetHealthHistory},
		{"CheckDNS", h.HandleCheckDNS},
		{"SetupDNS", h.HandleSetupDNS},
		{"RemoveDNS", h.HandleRemoveDNS},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			c.fn(rr, waCovReq(http.MethodGet, "", map[string]string{"id": "not-an-int"}))
			if rr.Code != http.StatusBadRequest {
				t.Fatalf("%s: status = %d, want 400", c.name, rr.Code)
			}
			if m := waCovDecode(t, rr); m["success"] != false {
				t.Fatalf("%s: expected success=false, got %v", c.name, m)
			}
		})
	}
}

// --- sendJSON / sendError helper coverage ---

func TestWebAcc_SendHelpers(t *testing.T) {
	h := newWebAccHandler(&waCovStore{})
	rr := httptest.NewRecorder()
	h.sendJSON(rr, http.StatusTeapot, map[string]string{"k": "v"})
	if rr.Code != http.StatusTeapot {
		t.Fatalf("sendJSON status = %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content-type = %q", ct)
	}

	rr2 := httptest.NewRecorder()
	h.sendError(rr2, http.StatusForbidden, "nope")
	if rr2.Code != http.StatusForbidden {
		t.Fatalf("sendError status = %d", rr2.Code)
	}
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]interface{}{"success": false, "error": "nope"})
	if m := waCovDecode(t, rr2); m["error"] != "nope" {
		t.Fatalf("sendError body = %v", m)
	}
}
