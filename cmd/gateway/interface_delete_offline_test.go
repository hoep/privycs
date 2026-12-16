package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func decodeOfflineAnswer(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v (%s)", err, w.Body.String())
	}
	return body
}

func TestInterfaceDeleteBlockedOffline_RefusesOfflineSite(t *testing.T) {
	g := &Gateway{agents: map[string]*AgentConnection{}}
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/interfaces/4", nil)
	w := httptest.NewRecorder()

	if !g.interfaceDeleteBlockedOffline(w, req, "agent-branch", "ips-office") {
		t.Fatal("offline site without force must be refused")
	}
	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d", w.Code)
	}
	body := decodeOfflineAnswer(t, w)
	if body["code"] != siteOfflineCode {
		t.Errorf("want code %q, got %v", siteOfflineCode, body["code"])
	}
	msg, _ := body["message"].(string)
	if !strings.Contains(msg, "agent-branch") || !strings.Contains(msg, "ips-office") {
		t.Errorf("message must name site and interface, got %q", msg)
	}
}

func TestInterfaceDeleteBlockedOffline_ForceGoesThrough(t *testing.T) {
	g := &Gateway{agents: map[string]*AgentConnection{}}
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/interfaces/4?force=true", nil)
	w := httptest.NewRecorder()

	if g.interfaceDeleteBlockedOffline(w, req, "agent-branch", "ips-office") {
		t.Fatal("force must let the delete through")
	}
	if w.Body.Len() != 0 {
		t.Errorf("nothing may be written when not blocked, got %s", w.Body.String())
	}
}

func TestInterfaceDeleteBlockedOffline_ConnectedSiteGoesThrough(t *testing.T) {
	g := &Gateway{agents: map[string]*AgentConnection{"c1": {ID: "agent-branch"}}}
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/interfaces/4", nil)
	w := httptest.NewRecorder()

	if g.interfaceDeleteBlockedOffline(w, req, "agent-branch", "ips-office") {
		t.Fatal("a connected site must not be refused")
	}
}

// The unified handler must refuse before it touches the database: no DELETE
// is expected on the mock, so any statement would fail the test.
func TestUnifiedDelete_OfflineSite_409WithoutDBDelete(t *testing.T) {
	g, mock := UcUvpnIfGateway(t)
	mock.ExpectQuery(`FROM unified_vpn_interfaces`).
		WithArgs("wireguard", 3).
		WillReturnRows(UcUvpnIfIfaceRow("wireguard", 3))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/vpn/interfaces/wireguard/3", nil)
	req = mux.SetURLVars(req, UcUvpnIfVars("wireguard", "3"))
	w := httptest.NewRecorder()
	g.HandleDeleteUnifiedInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
	if body := decodeOfflineAnswer(t, w); body["code"] != siteOfflineCode {
		t.Errorf("want code %q, got %v", siteOfflineCode, body["code"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestOpenVPNDelete_OfflineSite_409WithoutDBDelete(t *testing.T) {
	g, mock := t12OvIfacesGateway(t)
	mock.ExpectQuery(`FROM openvpn_interfaces oi`).
		WillReturnRows(openvpnInterfaceFullRow(7))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/openvpn/interfaces/7", nil)
	req = req.WithContext(WithTwinEngineWriter(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNInterface(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
