package main

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p2DnsSyncApiNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestP2DnsSyncApiErrDNSSync(t *testing.T) {
	err := errDNSSync("boom")
	if err == nil {
		t.Fatal("expected non-nil error")
	}
	if err.Error() != "boom" {
		t.Errorf("expected message %q, got %q", "boom", err.Error())
	}
}

func TestP2DnsSyncApiHandleCreateDNSSyncSource_MissingAgentID(t *testing.T) {
	g := p2DnsSyncApiNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/agents//dns/sync-sources", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	rec := httptest.NewRecorder()

	g.HandleCreateDNSSyncSource(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for missing agent id, got %d", rec.Code)
	}
}

func TestP2DnsSyncApiHandleCreateDNSSyncSource_InvalidBody(t *testing.T) {
	g := p2DnsSyncApiNewGateway(t)
	req := httptest.NewRequest("POST", "/api/v1/agents/agent-1/dns/sync-sources", bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	rec := httptest.NewRecorder()

	g.HandleCreateDNSSyncSource(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid body, got %d", rec.Code)
	}
}

func TestP2DnsSyncApiHandleCreateDNSSyncSource_ValidationFailure(t *testing.T) {
	g := p2DnsSyncApiNewGateway(t)
	body := `{"type":"unsupported","url":""}`
	req := httptest.NewRequest("POST", "/api/v1/agents/agent-1/dns/sync-sources", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	rec := httptest.NewRecorder()

	g.HandleCreateDNSSyncSource(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for validation failure, got %d", rec.Code)
	}
}

func TestP2DnsSyncApiHandleCreateDNSSyncSource_DBError(t *testing.T) {
	g := p2DnsSyncApiNewGateway(t)
	body := `{"type":"adguard","url":"http://10.0.0.1"}`
	req := httptest.NewRequest("POST", "/api/v1/agents/agent-1/dns/sync-sources", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	rec := httptest.NewRecorder()

	g.HandleCreateDNSSyncSource(rec, req)

	if rec.Code < 400 {
		t.Errorf("expected error status on DB failure, got %d", rec.Code)
	}
}

func TestP2DnsSyncApiHandleUpdateDNSSyncSource_InvalidID(t *testing.T) {
	g := p2DnsSyncApiNewGateway(t)
	req := httptest.NewRequest("PUT", "/api/v1/agents/agent-1/dns/sync-sources/abc", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleUpdateDNSSyncSource(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid id, got %d", rec.Code)
	}
}

func TestP2DnsSyncApiHandleUpdateDNSSyncSource_InvalidBody(t *testing.T) {
	g := p2DnsSyncApiNewGateway(t)
	req := httptest.NewRequest("PUT", "/api/v1/agents/agent-1/dns/sync-sources/1", bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateDNSSyncSource(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid body, got %d", rec.Code)
	}
}

func TestP2DnsSyncApiHandleUpdateDNSSyncSource_ValidationFailure(t *testing.T) {
	g := p2DnsSyncApiNewGateway(t)
	body := `{"type":"bogus","url":""}`
	req := httptest.NewRequest("PUT", "/api/v1/agents/agent-1/dns/sync-sources/1", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateDNSSyncSource(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for validation failure, got %d", rec.Code)
	}
}

func TestP2DnsSyncApiHandleUpdateDNSSyncSource_DBError(t *testing.T) {
	g := p2DnsSyncApiNewGateway(t)
	body := `{"type":"adguard","url":"http://10.0.0.1"}`
	req := httptest.NewRequest("PUT", "/api/v1/agents/agent-1/dns/sync-sources/1", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1", "id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateDNSSyncSource(rec, req)

	if rec.Code < 400 {
		t.Errorf("expected error status on DB failure (GetSource), got %d", rec.Code)
	}
}
