package main

// Coverage tests for openvpn_client_templates_api.go validation
// branches (Phase F-262).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// HandleGetOpenVPNClientTemplate
// ---------------------------------------------------------------------------

func TestHandleGetOpenVPNClientTemplate_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleCreateOpenVPNClientTemplate
// ---------------------------------------------------------------------------

func TestHandleCreateOpenVPNClientTemplate_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateOpenVPNClientTemplate_MissingTemplateName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "template_name") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleCreateOpenVPNClientTemplate_MissingInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"template_name":"t1"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateOpenVPNClientTemplate_MissingTunnelType_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"template_name":"t1","interface_id":1}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: tunnel_type allow-list is exactly {full, split}.
// Any other value short-circuits before any DB work.
func TestHandleCreateOpenVPNClientTemplate_InvalidTunnelType_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"template_name":"t1","interface_id":1,"tunnel_type":"partial"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "full") ||
		!strings.Contains(w.Body.String(), "split") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// CONTRACT PIN: split tunnel requires at least one push_route or
// iroute. A split tunnel with no routes is functionally a black-hole
// route and must be rejected.
func TestHandleCreateOpenVPNClientTemplate_SplitWithoutRoutes_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"template_name":"t1","interface_id":1,"tunnel_type":"split"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateOpenVPNClientTemplate
// ---------------------------------------------------------------------------

func TestHandleUpdateOpenVPNClientTemplate_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateOpenVPNClientTemplate_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNClientTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
