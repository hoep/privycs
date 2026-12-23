package main

// Additional coverage for cmd/gateway/ipsec_interfaces_api.go.
//
// This file targets paths NOT already exercised by the sibling
// ipsec_interfaces_api_coverage_test.go / _validation_test.go:
//
//   1. buildIPSecStartPayload -- the large (~130-line) payload assembler
//      shared by HandleStartIPSecInterface and the digital-twin deploy
//      path. Driven directly with a mocked (no-expectation) DB so the DB
//      sub-lookups all take their tolerant error paths; asserts the
//      default-local_ts logic and the pool / lifetime / MOBIKE / Encap
//      field wiring.
//   2. The generic getIPSecInterfaceByID DB-error -> 500 branch of the
//      Update / Delete / Start / Stop / Restart lifecycle handlers, which
//      the existing suite only covers for the not-found (404) and
//      agent-offline (503) cases.
//   3. HandleUpdateIPSecInterface's bad-JSON 400 path exercised with a
//      LIVE mock DB (so the enforceNotManagedTwinClone twin guard runs
//      for real, instead of short-circuiting on a nil dbManager).
//
// Everything uses the shared newSQLMockDBManager(t) helper (no
// expectations => every query errors => the documented error path is
// taken). No live agent WebSocket, no goroutines.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// local pointer helpers (prefixed to avoid colliding with package helpers)
// ---------------------------------------------------------------------------

func gw1IpsecIfApiStrPtr(s string) *string { return &s }
func gw1IpsecIfApiBoolPtr(b bool) *bool    { return &b }

// gw1IpsecIfApiGateway builds a Gateway with a mocked DB (no registered
// expectations => all queries error) and an empty agents map.
func gw1IpsecIfApiGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

// ===========================================================================
// buildIPSecStartPayload -- direct unit coverage
// ===========================================================================

// Minimal interface: no VIP pool, no EAP, no PSK. Exercises the
// default-local_ts branch (full-tunnel v4 only, no v6 pool -> no ::/0).
func TestGw1IpsecIfApiBuildStartPayload_Minimal(t *testing.T) {
	g, mock := gwWithMockDB(t)
	expectNoIPSecTSOverrides(mock)

	iface := &IPSecInterface{
		IPSecInterfaceIdentity: IPSecInterfaceIdentity{
			ID:            1,
			AgentID:       "agent-min",
			InterfaceName: "ipsec0",
			InterfaceType: "roadwarrior",
			InterfaceRole: "server",
		},
		IPSecInterfaceAuth: IPSecInterfaceAuth{AuthMethod: "psk"},
	}

	data, err := g.buildIPSecStartPayload(context.Background(), iface, 1)
	if err != nil {
		t.Fatal(err)
	}

	if data["interface_name"] != "ipsec0" {
		t.Errorf("interface_name = %v, want ipsec0", data["interface_name"])
	}
	if data["create_config"] != true {
		t.Errorf("create_config = %v, want true", data["create_config"])
	}
	if data["auth_method"] != "psk" {
		t.Errorf("auth_method = %v, want psk", data["auth_method"])
	}
	if _, ok := data["pool_name"]; ok {
		t.Errorf("pool_name should be absent when no VirtualIPPool, got %v", data["pool_name"])
	}
	localTS, ok := data["local_ts"].([]string)
	if !ok {
		t.Fatalf("local_ts is not []string: %T", data["local_ts"])
	}
	if len(localTS) != 1 || localTS[0] != "0.0.0.0/0" {
		t.Errorf("default local_ts = %v, want [0.0.0.0/0]", localTS)
	}
}

// Fully-populated interface (v4+v6 pool, proposals, lifetimes, MOBIKE,
// Encap, explicit push_dns). Exercises the pool + proposal + lifetime +
// flag wiring and the v6-pool -> ::/0 local_ts branch.
func TestGw1IpsecIfApiBuildStartPayload_FullConfig(t *testing.T) {
	g, mock := gwWithMockDB(t)
	expectNoIPSecTSOverrides(mock)

	iface := &IPSecInterface{
		IPSecInterfaceIdentity: IPSecInterfaceIdentity{
			ID:            2,
			AgentID:       "agent-full",
			InterfaceName: "ipsec1",
			InterfaceType: "roadwarrior",
			InterfaceRole: "server",
		},
		IPSecInterfaceNetwork: IPSecInterfaceNetwork{
			ListenPort:        500,
			LocalAddrs:        []string{"1.2.3.4"},
			RemoteAddrs:       []string{"%any"},
			VirtualIPPool:     gw1IpsecIfApiStrPtr("10.9.0.0/24"),
			VirtualIPPoolIPv6: gw1IpsecIfApiStrPtr("fd00::/64"),
			PushDNS:           []string{"9.9.9.9"},
		},
		IPSecInterfaceIKE: IPSecInterfaceIKE{
			IKEProposals: []string{"aes256-sha256-modp2048"},
			IKELifetime:  gw1IpsecIfApiStrPtr("3h"),
			DPDDelay:     gw1IpsecIfApiStrPtr("30s"),
			DPDTimeout:   gw1IpsecIfApiStrPtr("150s"),
			MobIKE:       gw1IpsecIfApiBoolPtr(true),
			Encap:        gw1IpsecIfApiBoolPtr(true),
		},
		IPSecInterfaceESP: IPSecInterfaceESP{
			ESPProposals: []string{"aes256-sha256"},
			ESPLifetime:  gw1IpsecIfApiStrPtr("1h"),
			RemoteTS:     []string{"10.0.0.0/8"},
			StartAction:  gw1IpsecIfApiStrPtr("trap"),
			Mode:         gw1IpsecIfApiStrPtr("tunnel"),
		},
		IPSecInterfaceAuth: IPSecInterfaceAuth{AuthMethod: "pubkey"},
	}

	data, err := g.buildIPSecStartPayload(context.Background(), iface, 2)
	if err != nil {
		t.Fatal(err)
	}

	if data["pool_name"] != "ipsec1-pool" {
		t.Errorf("pool_name = %v, want ipsec1-pool", data["pool_name"])
	}
	if data["pool_addrs"] != "10.9.0.0/24" {
		t.Errorf("pool_addrs = %v, want 10.9.0.0/24", data["pool_addrs"])
	}
	if data["pool_addrs_ipv6"] != "fd00::/64" {
		t.Errorf("pool_addrs_ipv6 = %v, want fd00::/64", data["pool_addrs_ipv6"])
	}
	if data["ike_lifetime"] != "3h" {
		t.Errorf("ike_lifetime = %v, want 3h", data["ike_lifetime"])
	}
	if data["esp_lifetime"] != "1h" {
		t.Errorf("esp_lifetime = %v, want 1h", data["esp_lifetime"])
	}
	if data["dpd_delay"] != "30s" || data["dpd_timeout"] != "150s" {
		t.Errorf("dpd fields = %v/%v, want 30s/150s", data["dpd_delay"], data["dpd_timeout"])
	}
	if data["mobike"] != true {
		t.Errorf("mobike = %v, want true", data["mobike"])
	}
	if data["encap"] != true {
		t.Errorf("encap = %v, want true", data["encap"])
	}
	if data["start_action"] != "trap" || data["mode"] != "tunnel" {
		t.Errorf("start_action/mode = %v/%v, want trap/tunnel", data["start_action"], data["mode"])
	}
	// v6 pool present => default local_ts must include ::/0.
	localTS, ok := data["local_ts"].([]string)
	if !ok {
		t.Fatalf("local_ts is not []string: %T", data["local_ts"])
	}
	foundV6 := false
	for _, ts := range localTS {
		if ts == "::/0" {
			foundV6 = true
		}
	}
	if !foundV6 {
		t.Errorf("local_ts = %v, want to include ::/0 (v6 pool configured)", localTS)
	}
	// explicit push_dns should propagate as pool_dns.
	poolDNS, ok := data["pool_dns"].([]string)
	if !ok || len(poolDNS) == 0 || poolDNS[len(poolDNS)-1] != "9.9.9.9" {
		t.Errorf("pool_dns = %v, want to include 9.9.9.9", data["pool_dns"])
	}
}

// ===========================================================================
// convertIPSecInterfaceToResponse -- pointer / slice field mapping
// ===========================================================================

func TestGw1IpsecIfApiConvertResponse_PointerFields(t *testing.T) {
	t.Parallel()
	caID := 7
	iface := IPSecInterface{
		IPSecInterfaceIdentity: IPSecInterfaceIdentity{
			ID:            9,
			AgentID:       "agent-z",
			InterfaceName: "ipsec9",
		},
		IPSecInterfaceNetwork: IPSecInterfaceNetwork{
			LocalID:       gw1IpsecIfApiStrPtr("vpn.example.com"),
			VirtualIPPool: gw1IpsecIfApiStrPtr("10.5.0.0/24"),
		},
		IPSecInterfaceAuth: IPSecInterfaceAuth{
			AuthMethod: "pubkey",
			CAID:       &caID,
		},
	}
	resp := convertIPSecInterfaceToResponse(iface)

	if resp.LocalID == nil || *resp.LocalID != "vpn.example.com" {
		t.Errorf("LocalID not mapped: %v", resp.LocalID)
	}
	if resp.VirtualIPPool == nil || *resp.VirtualIPPool != "10.5.0.0/24" {
		t.Errorf("VirtualIPPool not mapped: %v", resp.VirtualIPPool)
	}
	if resp.CAID == nil || *resp.CAID != 7 {
		t.Errorf("CAID not mapped: %v", resp.CAID)
	}
}

// ===========================================================================
// Lifecycle handlers -- getIPSecInterfaceByID DB-error -> 500 branch
//
// With a no-expectation mock DB the load query errors with a generic
// (non sql.ErrNoRows) error, so each handler takes its 500 path. These
// complement the existing 404 / 503 coverage.
// ===========================================================================

func gw1IpsecIfApiReqWithID(method, target, id, body string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	return mux.SetURLVars(r, map[string]string{"id": id})
}

func TestGw1IpsecIfApiUpdate_DBErrorReturns500(t *testing.T) {
	g := gw1IpsecIfApiGateway(t)
	req := gw1IpsecIfApiReqWithID(http.MethodPut, "/api/v1/ipsec/interfaces/5", "5", `{}`)
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestGw1IpsecIfApiUpdate_BadJSONWithLiveDBReturns400(t *testing.T) {
	// Live mock DB means enforceNotManagedTwinClone runs for real (queries
	// error -> not a clone -> guard passes) before the JSON decode fails.
	g := gw1IpsecIfApiGateway(t)
	req := gw1IpsecIfApiReqWithID(http.MethodPut, "/api/v1/ipsec/interfaces/5", "5", `{not-json`)
	w := httptest.NewRecorder()

	g.HandleUpdateIPSecInterface(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on malformed JSON, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("want 'Invalid request body' msg, got %s", w.Body.String())
	}
}

func TestGw1IpsecIfApiDelete_DBErrorReturns500(t *testing.T) {
	g := gw1IpsecIfApiGateway(t)
	req := gw1IpsecIfApiReqWithID(http.MethodDelete, "/api/v1/ipsec/interfaces/5", "5", "")
	w := httptest.NewRecorder()

	g.HandleDeleteIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestGw1IpsecIfApiStart_DBErrorReturns500(t *testing.T) {
	g := gw1IpsecIfApiGateway(t)
	req := gw1IpsecIfApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/5/start", "5", "")
	w := httptest.NewRecorder()

	g.HandleStartIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestGw1IpsecIfApiStop_DBErrorReturns500(t *testing.T) {
	g := gw1IpsecIfApiGateway(t)
	req := gw1IpsecIfApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/5/stop", "5", "")
	w := httptest.NewRecorder()

	g.HandleStopIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestGw1IpsecIfApiRestart_DBErrorReturns500(t *testing.T) {
	g := gw1IpsecIfApiGateway(t)
	req := gw1IpsecIfApiReqWithID(http.MethodPost, "/api/v1/ipsec/interfaces/5/restart", "5", "")
	w := httptest.NewRecorder()

	g.HandleRestartIPSecInterface(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}
