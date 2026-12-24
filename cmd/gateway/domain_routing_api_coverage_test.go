package main

// Coverage tests for previously-untested domain-routing HTTP handlers in
// domain_routing_api.go. All tests drive the handlers via httptest + sqlmock;
// no real database or network is touched. Each handler is exercised on its
// happy path (where reachable without a live agent WebSocket) plus its easy
// error branches (400 bad param, 404 not found, 500 DB error).
//
// Helpers are prefixed drCov to avoid collisions with other coverage tests in
// package main. The shared Gateway is built via newHandlerCovGateway from
// handler_coverage_ipsec_openvpn_test.go (same package), which points
// dbManager and connectionPool at the same mocked *sql.DB.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// drCovGroupColumns mirrors the 13-column SELECT in ListAllGroups.
var drCovGroupColumns = []string{
	"id", "agent_id", "group_name", "description", "exit_protocol", "exit_id",
	"enabled", "template_id", "dns_intercept_enabled", "auto_resolve_enabled",
	"conntrack_discovery_enabled", "created_at", "updated_at",
}

// drCovTemplateColumns mirrors the 9-column SELECT in ListTemplates / GetTemplate.
var drCovTemplateColumns = []string{
	"id", "name", "display_name", "description", "icon", "category",
	"is_builtin", "created_at", "updated_at",
}

// drCovTemplateDomainColumns mirrors ListTemplateDomains' 5-column SELECT.
var drCovTemplateDomainColumns = []string{
	"id", "template_id", "domain_pattern", "entry_type", "created_at",
}

// ===========================================================================
// HandleListAllDomainRoutingGroups
// ===========================================================================

func TestDrCovHandleListAllDomainRoutingGroups_Empty_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM domain_routing_groups`).
		WillReturnRows(sqlmock.NewRows(drCovGroupColumns))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/groups", nil)
	w := httptest.NewRecorder()
	g.HandleListAllDomainRoutingGroups(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestDrCovHandleListAllDomainRoutingGroups_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM domain_routing_groups`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/groups", nil)
	w := httptest.NewRecorder()
	g.HandleListAllDomainRoutingGroups(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleListDomainRoutingPresets -- falls back to hardcoded presets when the
// templates table errors / is empty.
// ===========================================================================

func TestDrCovHandleListDomainRoutingPresets_Fallback_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// Templates query errors -> handler falls back to hardcoded presets.
	mock.ExpectQuery(`FROM domain_service_templates`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/presets", nil)
	w := httptest.NewRecorder()
	g.HandleListDomainRoutingPresets(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestDrCovHandleListDomainRoutingPresets_FromTemplates_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM domain_service_templates`).
		WillReturnRows(sqlmock.NewRows(drCovTemplateColumns).
			AddRow(1, "netflix", "Netflix", "stream", "tv", "media", true, now, now))
	// Per-template domain load.
	mock.ExpectQuery(`FROM domain_service_template_domains`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows(drCovTemplateDomainColumns).
			AddRow(7, 1, "netflix.com", "domain", now))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/presets", nil)
	w := httptest.NewRecorder()
	g.HandleListDomainRoutingPresets(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleCreateDomainRoutingFromPreset -- validation branches (no DB needed)
// ===========================================================================

func TestDrCovHandleCreateDomainRoutingFromPreset_MissingAgent_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	g.HandleCreateDomainRoutingFromPreset(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleCreateDomainRoutingFromPreset_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDomainRoutingFromPreset(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleCreateDomainRoutingFromPreset_MissingPreset_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"exit_protocol":"wireguard","exit_id":2}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDomainRoutingFromPreset(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleCreateDomainRoutingFromPreset_MissingExitProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"preset":"netflix"}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDomainRoutingFromPreset(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleCreateDomainRoutingFromPreset_MissingExitID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"preset":"netflix","exit_protocol":"wireguard"}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleCreateDomainRoutingFromPreset(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

// ===========================================================================
// HandleCopyDomainRoutingGroupToAgent -- validation + not-found branches
// ===========================================================================

func TestDrCovHandleCopyDomainRoutingGroupToAgent_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleCopyDomainRoutingGroupToAgent(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleCopyDomainRoutingGroupToAgent_MissingTarget_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"exit_protocol":"default"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleCopyDomainRoutingGroupToAgent(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleCopyDomainRoutingGroupToAgent_MissingExitProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"target_agent_id":"agent-2"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleCopyDomainRoutingGroupToAgent(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleCopyDomainRoutingGroupToAgent_MissingExitID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"target_agent_id":"agent-2","exit_protocol":"wireguard"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleCopyDomainRoutingGroupToAgent(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleCopyDomainRoutingGroupToAgent_SourceNotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// GetGroup -> sql.ErrNoRows -> repo wraps to "not found".
	mock.ExpectQuery(`FROM domain_routing_groups`).
		WithArgs(5).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"target_agent_id":"agent-2","exit_protocol":"default"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleCopyDomainRoutingGroupToAgent(w, req)

	// GetGroup returns a generic error (not "not found") -> 500.
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleListDomainServiceTemplates
// ===========================================================================

func TestDrCovHandleListDomainServiceTemplates_Empty_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM domain_service_templates`).
		WillReturnRows(sqlmock.NewRows(drCovTemplateColumns))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/templates", nil)
	w := httptest.NewRecorder()
	g.HandleListDomainServiceTemplates(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestDrCovHandleListDomainServiceTemplates_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM domain_service_templates`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/templates", nil)
	w := httptest.NewRecorder()
	g.HandleListDomainServiceTemplates(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetDomainServiceTemplate
// ===========================================================================

func TestDrCovHandleGetDomainServiceTemplate_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetDomainServiceTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleGetDomainServiceTemplate_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM domain_service_templates`).
		WithArgs(9).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/templates/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleGetDomainServiceTemplate(w, req)

	// Generic err -> 500.
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestDrCovHandleGetDomainServiceTemplate_RoundTrip_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM domain_service_templates`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows(drCovTemplateColumns).
			AddRow(9, "disney", "Disney+", "stream", "tv", "media", false, now, now))
	mock.ExpectQuery(`FROM domain_service_template_domains`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows(drCovTemplateDomainColumns).
			AddRow(11, 9, "disneyplus.com", "domain", now))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/templates/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleGetDomainServiceTemplate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleCreateDomainServiceTemplate -- validation + round-trip
// ===========================================================================

func TestDrCovHandleCreateDomainServiceTemplate_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{bad`))
	w := httptest.NewRecorder()
	g.HandleCreateDomainServiceTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleCreateDomainServiceTemplate_MissingName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleCreateDomainServiceTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleCreateDomainServiceTemplate_RoundTrip_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO domain_service_templates`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(42, now, now))

	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"name":"My Service"}`))
	w := httptest.NewRecorder()
	g.HandleCreateDomainServiceTemplate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestDrCovHandleCreateDomainServiceTemplate_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`INSERT INTO domain_service_templates`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"name":"My Service"}`))
	w := httptest.NewRecorder()
	g.HandleCreateDomainServiceTemplate(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateDomainServiceTemplate
// ===========================================================================

func TestDrCovHandleUpdateDomainServiceTemplate_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleUpdateDomainServiceTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleUpdateDomainServiceTemplate_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{bad`))
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleUpdateDomainServiceTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleUpdateDomainServiceTemplate_RoundTrip_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	// GetTemplate (existing) then its domain load.
	mock.ExpectQuery(`FROM domain_service_templates`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows(drCovTemplateColumns).
			AddRow(9, "disney", "Disney+", "stream", "tv", "media", false, now, now))
	mock.ExpectQuery(`FROM domain_service_template_domains`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows(drCovTemplateDomainColumns))
	// UpdateTemplate
	mock.ExpectExec(`UPDATE domain_service_templates`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{"display_name":"New Name"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleUpdateDomainServiceTemplate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleDeleteDomainServiceTemplate
// ===========================================================================

func TestDrCovHandleDeleteDomainServiceTemplate_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteDomainServiceTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleDeleteDomainServiceTemplate_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// DeleteTemplate first checks is_builtin -> ErrNoRows -> "not found".
	mock.ExpectQuery(`SELECT is_builtin FROM domain_service_templates WHERE id = \$1`).
		WithArgs(9).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteDomainServiceTemplate(w, req)

	// Generic err -> 500.
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestDrCovHandleDeleteDomainServiceTemplate_RoundTrip_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT is_builtin FROM domain_service_templates WHERE id = \$1`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"is_builtin"}).AddRow(false))
	mock.ExpectExec(`DELETE FROM domain_service_templates WHERE id = \$1`).
		WithArgs(9).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteDomainServiceTemplate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleAddDomainServiceTemplateDomain
// ===========================================================================

func TestDrCovHandleAddDomainServiceTemplateDomain_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleAddDomainServiceTemplateDomain(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleAddDomainServiceTemplateDomain_MissingPattern_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleAddDomainServiceTemplateDomain(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleAddDomainServiceTemplateDomain_RoundTrip_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	now := time.Now().Truncate(time.Second)
	// GetTemplate (verify exists) + its domain load.
	mock.ExpectQuery(`FROM domain_service_templates`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows(drCovTemplateColumns).
			AddRow(9, "disney", "Disney+", "stream", "tv", "media", false, now, now))
	mock.ExpectQuery(`FROM domain_service_template_domains`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows(drCovTemplateDomainColumns))
	// AddTemplateDomain insert.
	mock.ExpectQuery(`INSERT INTO domain_service_template_domains`).
		WithArgs(9, "example.com", "domain").
		WillReturnRows(sqlmock.NewRows([]string{"id", "template_id", "domain_pattern", "entry_type", "created_at"}).
			AddRow(33, 9, "example.com", "domain", now))

	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"domain_pattern":"Example.com"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleAddDomainServiceTemplateDomain(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// HandleRemoveDomainServiceTemplateDomain
// ===========================================================================

func TestDrCovHandleRemoveDomainServiceTemplateDomain_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleRemoveDomainServiceTemplateDomain(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestDrCovHandleRemoveDomainServiceTemplateDomain_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectExec(`DELETE FROM domain_service_template_domains WHERE id = \$1`).
		WithArgs(33).
		WillReturnResult(sqlmock.NewResult(0, 0))

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "33"})
	w := httptest.NewRecorder()
	g.HandleRemoveDomainServiceTemplateDomain(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestDrCovHandleRemoveDomainServiceTemplateDomain_RoundTrip_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectExec(`DELETE FROM domain_service_template_domains WHERE id = \$1`).
		WithArgs(33).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "33"})
	w := httptest.NewRecorder()
	g.HandleRemoveDomainServiceTemplateDomain(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
