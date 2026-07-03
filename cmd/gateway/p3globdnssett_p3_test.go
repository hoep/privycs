package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p3globdnssettmkHandler builds a handler wired to a sqlmock DB (no
// expectations) and an empty Gateway, sufficient to exercise the
// malformed-body path of HandleUpdateGlobalDNSSettings without touching a real
// database or starting any background goroutine.
func p3globdnssettmkHandler(t *testing.T) *GlobalDNSSettingsAPIHandler {
	t.Helper()
	dbm := newSQLMockDBManager(t)
	gw := &Gateway{dbManager: dbm}
	return NewGlobalDNSSettingsAPIHandler(dbm.GetDB, gw)
}

func TestP3GlobDnsSett_HandleUpdateGlobalDNSSettings_InvalidBody(t *testing.T) {
	h := p3globdnssettmkHandler(t)
	req := httptest.NewRequest("PUT", "/api/v1/settings/dns", bytes.NewBufferString("{not-json"))
	rec := httptest.NewRecorder()

	h.HandleUpdateGlobalDNSSettings(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for malformed JSON body, got %d", rec.Code)
	}
}

func TestP3GlobDnsSett_TriggerDNSResyncToAllAgents_NoAgents(t *testing.T) {
	h := p3globdnssettmkHandler(t)

	// No agents connected -> the loop body never runs; this must complete
	// synchronously without touching the network or any agent connection.
	h.triggerDNSResyncToAllAgents()
}

func TestP3GlobDnsSett_RegisterGlobalDNSSettingsRoutes_Attaches(t *testing.T) {
	dbm := newSQLMockDBManager(t)
	gw := &Gateway{dbManager: dbm}
	am := &AuthMiddleware{}
	router := mux.NewRouter()

	RegisterGlobalDNSSettingsRoutes(router, dbm.GetDB, am, gw)

	found := false
	_ = router.Walk(func(route *mux.Route, r *mux.Router, ancestors []*mux.Route) error {
		if tmpl, err := route.GetPathTemplate(); err == nil && tmpl == "/api/v1/settings/dns" {
			found = true
		}
		return nil
	})
	if !found {
		t.Error("expected /api/v1/settings/dns route to be registered")
	}
}
