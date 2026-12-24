package main

// Coverage tests for cmd/gateway/openvpn_pki_api.go -- the OpenVPN PKI HTTP
// handlers. All handlers are driven via httptest + sqlmock; no real database or
// network is touched and no live agent WebSocket is required. Each handler is
// exercised on the branches reachable without an agent connection: the happy
// list path, the bad-id (400), not-found (404), DB-error (500), no-CRL (404)
// and agent-not-connected (404) branches.
//
// Names are prefixed ovpkiCov to stay unique. The shared newHandlerCovGateway
// helper (handler_coverage_ipsec_openvpn_test.go) is reused.

import (
	"bytes"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ovpkiCovCAColumns mirrors the 25-column scanCA projection (openvpnCASelectQuery).
var ovpkiCovCAColumns = []string{
	"id", "name", "agent_id",
	"ca_cert", "ca_key_encrypted", "ca_serial",
	"key_size", "digest", "days_valid",
	"country", "state", "locality", "organization", "organizational_unit", "common_name", "email",
	"crl", "crl_updated_at", "crl_next_update",
	"created_at", "updated_at",
	"interface_count", "client_count",
	"certificates_issued", "certificates_revoked",
}

// ovpkiCovCARows returns a one-row sqlmock Rows for a CA with the supplied
// id/name/agent and an optional CRL value (nil -> NULL crl column).
func ovpkiCovCARows(id int, name, agentID string, crl driver.Value) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(ovpkiCovCAColumns).AddRow(
		id, name, agentID,
		"CERT", "ENCKEY", 1001,
		4096, "SHA256", 3650,
		nil, nil, nil, nil, nil, name+" CA", nil,
		crl, now, now,
		now, now,
		0, 0,
		0, 0,
	)
}

// ===========================================================================
// HandleGetOpenVPNCAs -- list (count + select), happy + DB error
// ===========================================================================

func TestOvpkiCovGetCAsHappy(t *testing.T) {
	g, mock := newHandlerCovGateway(t)

	// GetAll issues a COUNT(*) then the paginated SELECT.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_certificate_authorities`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnRows(ovpkiCovCARows(7, "ca-one", "agent-a", nil))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/cas", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNCAs(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		Total int `json:"total"`
		CAs   []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"cas"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Total != 1 || len(body.CAs) != 1 || body.CAs[0].ID != 7 || body.CAs[0].Name != "ca-one" {
		t.Errorf("unexpected body: %+v", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestOvpkiCovGetCAsWithAgentFilterHappy(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_certificate_authorities`).
		WithArgs("agent-a").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WithArgs("agent-a", 1000, 0).
		WillReturnRows(sqlmock.NewRows(ovpkiCovCAColumns))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/cas?agent_id=agent-a", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNCAs(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestOvpkiCovGetCAsDBError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_certificate_authorities`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/cas", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNCAs(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetOpenVPNCA -- bad id, not found, DB error, happy
// ===========================================================================

func TestOvpkiCovGetCABadID400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestOvpkiCovGetCANotFound404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNCA(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOvpkiCovGetCADBError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNCA(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOvpkiCovGetCAHappy(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnRows(ovpkiCovCARows(9, "ca-nine", "agent-b", nil))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNCA(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var body struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.ID != 9 || body.Name != "ca-nine" {
		t.Errorf("unexpected body: %+v", body)
	}
}

// ===========================================================================
// HandleDeleteOpenVPNCA -- bad id, not found, DB error
// ===========================================================================

func TestOvpkiCovDeleteCABadID400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestOvpkiCovDeleteCANotFound404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNCA(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOvpkiCovDeleteCADBError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNCA(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleRenameOpenVPNCA -- bad id, bad body, empty name (validation), not found
// ===========================================================================

func TestOvpkiCovRenameCABadID400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPatch, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestOvpkiCovRenameCABadBody400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPatch, "/x", bytes.NewBufferString("{not json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestOvpkiCovRenameCAEmptyName400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body, _ := json.Marshal(map[string]string{"name": ""})
	req := httptest.NewRequest(http.MethodPatch, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 from name validation, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOvpkiCovRenameCANotFound404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnError(sql.ErrNoRows)

	body, _ := json.Marshal(map[string]string{"name": "new-name"})
	req := httptest.NewRequest(http.MethodPatch, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNCA(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateOpenVPNCRL / HandleGenerateDHParams / HandleGenerateTLSAuth
// -- bad id + agent-not-connected (404). These share the GetByIDPublic +
// GetAgentByID precheck before any WebSocket call.
// ===========================================================================

func TestOvpkiCovUpdateCRLBadID400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNCRL(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestOvpkiCovUpdateCRLAgentNotConnected409(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	g.agents = map[string]*AgentConnection{} // no agent connected
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnRows(ovpkiCovCARows(2, "ca-two", "agent-x", nil))

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "2"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNCRL(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("want 409 (agent not connected), got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOvpkiCovGenerateDHBadKeySize400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body, _ := json.Marshal(map[string]int{"key_size": 1234})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleGenerateDHParams(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 (bad key size), got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOvpkiCovGenerateDHAgentNotConnected409(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	g.agents = map[string]*AgentConnection{}
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnRows(ovpkiCovCARows(4, "ca-four", "agent-y", nil))

	body, _ := json.Marshal(map[string]int{"key_size": 2048})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "4"})
	w := httptest.NewRecorder()
	g.HandleGenerateDHParams(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("want 409 (agent not connected), got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOvpkiCovGenerateTLSAuthAgentNotConnected409(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	g.agents = map[string]*AgentConnection{}
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnRows(ovpkiCovCARows(6, "ca-six", "agent-z", nil))

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "6"})
	w := httptest.NewRecorder()
	g.HandleGenerateTLSAuth(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("want 409 (agent not connected), got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetOpenVPNCRL -- bad id, not found, no-CRL-generated (404), pem happy
// ===========================================================================

func TestOvpkiCovGetCRLBadID400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNCRL(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestOvpkiCovGetCRLNotFound404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNCRL(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOvpkiCovGetCRLNotGenerated404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// CA exists but its crl column is NULL -> "CRL not yet generated" 404.
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnRows(ovpkiCovCARows(1, "ca-one", "agent-a", nil))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNCRL(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404 (CRL not generated), got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOvpkiCovGetCRLPEMHappy(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_certificate_authorities ca`).
		WillReturnRows(ovpkiCovCARows(1, "ca-one", "agent-a", "-----BEGIN X509 CRL-----"))

	req := httptest.NewRequest(http.MethodGet, "/x?format=pem", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNCRL(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/x-pem-file" {
		t.Errorf("want pem content type, got %q", ct)
	}
}

// ===========================================================================
// HandleRevokeOpenVPNClientCert -- bad id, not found, DB error
// ===========================================================================

func TestOvpkiCovRevokeBadID400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	g.HandleRevokeOpenVPNClientCert(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestOvpkiCovRevokeClientNotFound404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_clients`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRevokeOpenVPNClientCert(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOvpkiCovRevokeClientDBError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_clients`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRevokeOpenVPNClientCert(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}
