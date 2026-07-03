package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// p4ipseoverapiGateway builds a Gateway whose dbManager resolves to a sqlmock
// DB with no expectations registered, so any query issued against it errors
// out and the handler returns its documented error status without ever
// reaching agent/websocket communication.
func p4ipseoverapiGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func p4ipseoverapiReq(method, url, body string, vars map[string]string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, url, nil)
	} else {
		r = httptest.NewRequest(method, url, strings.NewReader(body))
	}
	if vars != nil {
		r = mux.SetURLVars(r, vars)
	}
	return r
}

// TestP4IpseOverApiHandleCreateInvalidJSON verifies a malformed JSON body
// yields a 400 before any DB access.
func TestP4IpseOverApiHandleCreateInvalidJSON(t *testing.T) {
	g := p4ipseoverapiGateway(t)
	req := p4ipseoverapiReq(http.MethodPost, "/api/v1/ipsec/overlay/exits", "{not-json", nil)
	rec := httptest.NewRecorder()

	g.HandleCreateIPSecOverlayExit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseOverApiHandleCreateMissingRequiredFields verifies the
// request-validation branch (missing required fields) yields a 400 before
// any DB access.
func TestP4IpseOverApiHandleCreateMissingRequiredFields(t *testing.T) {
	g := p4ipseoverapiGateway(t)
	req := p4ipseoverapiReq(http.MethodPost, "/api/v1/ipsec/overlay/exits", `{}`, nil)
	rec := httptest.NewRecorder()

	g.HandleCreateIPSecOverlayExit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseOverApiHandleCreateProviderLookupDBError verifies a valid request
// body with a failing provider lookup query yields a 500 (not 404, since
// sqlmock's generic "unexpected query" error is not sql.ErrNoRows).
func TestP4IpseOverApiHandleCreateProviderLookupDBError(t *testing.T) {
	g := p4ipseoverapiGateway(t)
	body := `{"provider_id":1,"exit_name":"exit-a","server_hostname":"vpn.example.com"}`
	req := p4ipseoverapiReq(http.MethodPost, "/api/v1/ipsec/overlay/exits", body, nil)
	rec := httptest.NewRecorder()

	g.HandleCreateIPSecOverlayExit(rec, req)

	if rec.Code != http.StatusInternalServerError && rec.Code != http.StatusNotFound {
		t.Errorf("expected 500 or 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseOverApiHandleConnectInvalidID verifies a non-numeric id path var
// yields a 400 before any DB access.
func TestP4IpseOverApiHandleConnectInvalidID(t *testing.T) {
	g := p4ipseoverapiGateway(t)
	req := p4ipseoverapiReq(http.MethodPost, "/api/v1/ipsec/overlay/exits/abc/connect", "", map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleConnectIPSecOverlayExit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseOverApiHandleConnectExitLookupDBError verifies a valid numeric ID
// with a failing exit lookup query yields a 500 or 404.
func TestP4IpseOverApiHandleConnectExitLookupDBError(t *testing.T) {
	g := p4ipseoverapiGateway(t)
	req := p4ipseoverapiReq(http.MethodPost, "/api/v1/ipsec/overlay/exits/1/connect", "", map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleConnectIPSecOverlayExit(rec, req)

	if rec.Code != http.StatusInternalServerError && rec.Code != http.StatusNotFound {
		t.Errorf("expected 500 or 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseOverApiHandleDisconnectInvalidID verifies a non-numeric id path
// var yields a 400 before any DB access.
func TestP4IpseOverApiHandleDisconnectInvalidID(t *testing.T) {
	g := p4ipseoverapiGateway(t)
	req := p4ipseoverapiReq(http.MethodPost, "/api/v1/ipsec/overlay/exits/abc/disconnect", "", map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleDisconnectIPSecOverlayExit(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseOverApiHandleDisconnectExitLookupDBError verifies a valid numeric
// ID with a failing exit lookup query yields a 500 or 404.
func TestP4IpseOverApiHandleDisconnectExitLookupDBError(t *testing.T) {
	g := p4ipseoverapiGateway(t)
	req := p4ipseoverapiReq(http.MethodPost, "/api/v1/ipsec/overlay/exits/1/disconnect", "", map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleDisconnectIPSecOverlayExit(rec, req)

	if rec.Code != http.StatusInternalServerError && rec.Code != http.StatusNotFound {
		t.Errorf("expected 500 or 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}
