package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ----------------------------------------------------------------------------
// generateRoutePreservation (enroll.go)
// ----------------------------------------------------------------------------

func cn1EnrollFakeExecNoRoutesFail(name string, args ...string) *exec.Cmd {
	return exec.Command("false")
}

func cn1EnrollFakeExecNoDefaultGW(name string, args ...string) *exec.Cmd {
	out := "10.0.0.0/24 dev eth0 proto kernel scope link src 10.0.0.5\n"
	return exec.Command("printf", "%s", out)
}

func cn1EnrollFakeExecWithRoutes(name string, args ...string) *exec.Cmd {
	out := "default via 10.0.0.1 dev eth0\n" +
		"10.0.0.0/24 dev eth0 proto kernel scope link src 10.0.0.5\n"
	return exec.Command("printf", "%s", out)
}

func TestCN1EnrollGenerateRoutePreservation_DetectFails(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1EnrollFakeExecNoRoutesFail

	postUp, preDown := generateRoutePreservation("203.0.113.5:51820")
	if postUp != nil || preDown != nil {
		t.Fatalf("expected nil,nil when route detection fails; got %v, %v", postUp, preDown)
	}
}

func TestCN1EnrollGenerateRoutePreservation_NoDefaultGateway(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1EnrollFakeExecNoDefaultGW

	postUp, preDown := generateRoutePreservation("203.0.113.5:51820")
	if postUp != nil || preDown != nil {
		t.Fatalf("expected nil,nil when no default gateway present; got %v, %v", postUp, preDown)
	}
}

func TestCN1EnrollGenerateRoutePreservation_WithRoutes(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = cn1EnrollFakeExecWithRoutes

	// Use a literal IP endpoint so resolveEndpointIP short-circuits without a
	// real DNS lookup.
	postUp, preDown := generateRoutePreservation("203.0.113.5:51820")
	if len(postUp) == 0 || len(preDown) == 0 {
		t.Fatalf("expected non-empty postUp/preDown, got %v, %v", postUp, preDown)
	}
	joinedUp := strings.Join(postUp, "\n")
	if !strings.Contains(joinedUp, "203.0.113.5/32") {
		t.Errorf("expected endpoint host route in postUp, got %v", postUp)
	}
	if len(postUp) != len(preDown) {
		t.Errorf("expected symmetric postUp/preDown lengths, got %d vs %d", len(postUp), len(preDown))
	}
}

// ----------------------------------------------------------------------------
// RunEnroll (enroll.go)
// ----------------------------------------------------------------------------

func TestCN1EnrollRunEnroll_RequestFails(t *testing.T) {
	// Server is created then immediately closed so the URL is refused.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()

	log := NewLogger(false)
	err := RunEnroll(url, "tok", log)
	if err == nil {
		t.Fatal("expected error when gateway is unreachable")
	}
	if !strings.Contains(err.Error(), "enrollment request failed") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCN1EnrollRunEnroll_BadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("not json"))
	}))
	defer srv.Close()

	log := NewLogger(false)
	err := RunEnroll(srv.URL, "tok", log)
	if err == nil {
		t.Fatal("expected error decoding invalid JSON response")
	}
	if !strings.Contains(err.Error(), "failed to decode response") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCN1EnrollRunEnroll_RejectedWithError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		resp := enrollmentResponse{Success: false, Error: "invalid token"}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	log := NewLogger(false)
	err := RunEnroll(srv.URL, "bad-tok", log)
	if err == nil {
		t.Fatal("expected error for rejected enrollment")
	}
	if !strings.Contains(err.Error(), "invalid token") {
		t.Errorf("expected error to include gateway message, got: %v", err)
	}
}

func TestCN1EnrollRunEnroll_BadStatusNoErrorField(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		resp := enrollmentResponse{Success: false}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	log := NewLogger(false)
	err := RunEnroll(srv.URL, "tok", log)
	if err == nil {
		t.Fatal("expected error for HTTP 500 response")
	}
	if !strings.Contains(err.Error(), "HTTP 500") {
		t.Errorf("expected error to mention HTTP status, got: %v", err)
	}
}

func TestCN1EnrollRunEnroll_HappyPathSplitTunnel(t *testing.T) {
	// Use a split-tunnel AllowedIPs so WriteWireGuardConf does not invoke
	// generateRoutePreservation (which would shell out via execCommand).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody enrollmentRequest
		_ = json.NewDecoder(r.Body).Decode(&reqBody)
		if reqBody.Token != "good-tok" {
			t.Errorf("unexpected token sent: %q", reqBody.Token)
		}

		resp := enrollmentResponse{
			Success: true,
			PeerID:  7,
			AgentID: "agent-xyz",
		}
		resp.Config.Interface.PrivateKey = "privkey"
		resp.Config.Interface.Address = "10.8.0.2/32"
		resp.Config.Interface.DNS = "10.8.0.1"
		resp.Config.Peer.PublicKey = "pubkey"
		resp.Config.Peer.Endpoint = "vpn.example.com:51820"
		resp.Config.Peer.AllowedIPs = "10.8.0.0/24"
		resp.JWTToken = "jwt-abc"

		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	log := NewLogger(false)
	if err := RunEnroll(srv.URL, "good-tok", log); err != nil {
		t.Fatalf("RunEnroll failed: %v", err)
	}

	state, err := LoadState()
	if err != nil {
		t.Fatalf("LoadState after RunEnroll: %v", err)
	}
	if state.AgentID != "agent-xyz" || state.PeerID != 7 || state.JWTToken != "jwt-abc" {
		t.Errorf("unexpected saved state: %+v", state)
	}

	if _, err := os.Stat(statePath("privycs0.conf")); err != nil {
		t.Errorf("expected privycs0.conf to be written: %v", err)
	}
}

// ----------------------------------------------------------------------------
// RunEnrollV2 (enroll_v2.go)
// ----------------------------------------------------------------------------

func TestCN1EnrollV2_ContactFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()

	log := NewLogger(false)
	err := RunEnrollV2(url, "tok", log)
	if err == nil {
		t.Fatal("expected error when gateway is unreachable")
	}
	if !strings.Contains(err.Error(), "failed to contact gateway") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCN1EnrollV2_BadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer srv.Close()

	log := NewLogger(false)
	err := RunEnrollV2(srv.URL, "tok", log)
	if err == nil {
		t.Fatal("expected error for HTTP 500 response")
	}
	if !strings.Contains(err.Error(), "HTTP 500") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCN1EnrollV2_BadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{not valid json"))
	}))
	defer srv.Close()

	log := NewLogger(false)
	err := RunEnrollV2(srv.URL, "tok", log)
	if err == nil {
		t.Fatal("expected error parsing invalid JSON response")
	}
	if !strings.Contains(err.Error(), "failed to parse enrollment response") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCN1EnrollV2_Rejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"success":false,"error":"token expired"}`))
	}))
	defer srv.Close()

	log := NewLogger(false)
	err := RunEnrollV2(srv.URL, "tok", log)
	if err == nil {
		t.Fatal("expected error for rejected enrollment")
	}
	if !strings.Contains(err.Error(), "token expired") {
		t.Errorf("expected error to include gateway message, got: %v", err)
	}
}

func TestCN1EnrollV2_HappyPathMinimal(t *testing.T) {
	// No wireguard/openvpn/ipsec sections and no available_protocols -- exercises
	// the "everything absent" branch plus the default-protocol fallback.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&reqBody)
		if reqBody["token"] != "v2-tok" {
			t.Errorf("unexpected token sent: %v", reqBody["token"])
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"success":true,"peer_id":9,"agent_id":"agent-v2","connect_token":"jwt-v2"}`))
	}))
	defer srv.Close()

	log := NewLogger(false)
	if err := RunEnrollV2(srv.URL, "v2-tok", log); err != nil {
		t.Fatalf("RunEnrollV2 failed: %v", err)
	}

	state, err := LoadState()
	if err != nil {
		t.Fatalf("LoadState after RunEnrollV2: %v", err)
	}
	if state.AgentID != "agent-v2" || state.PeerID != 9 || state.JWTToken != "jwt-v2" {
		t.Errorf("unexpected saved state: %+v", state)
	}

	data, err := os.ReadFile(statePath("active-protocol"))
	if err != nil {
		t.Fatalf("expected active-protocol file to be written: %v", err)
	}
	if string(data) != "wireguard" {
		t.Errorf("expected default protocol 'wireguard', got %q", string(data))
	}
}

func TestCN1EnrollV2_HappyPathFullProtocols(t *testing.T) {
	// Exercises the WireGuard/OpenVPN/IPSec/protocols-list/explicit-default-protocol
	// save branches. WireGuard AllowedIPs is split-tunnel so WriteWireGuardConf
	// never calls generateRoutePreservation (no execCommand needed).
	body := `{
		"success": true,
		"peer_id": 11,
		"agent_id": "agent-full",
		"available_protocols": ["wireguard", "openvpn", "ipsec"],
		"default_protocol": "openvpn",
		"connect_token": "jwt-full",
		"wireguard": {
			"interface": {"private_key": "pk", "address": "10.8.0.5/32", "dns": "10.8.0.1"},
			"peer": {"public_key": "pub", "endpoint": "vpn.example.com:51820", "allowed_ips": "10.8.0.0/24"}
		},
		"openvpn": {
			"client_id": 3,
			"config_file": "client\ndev tun\n",
			"protocol": "udp",
			"port": 1194,
			"endpoint": "vpn.example.com"
		},
		"ipsec": {
			"connection_id": 5,
			"remote_address": "vpn.example.com",
			"remote_id": "remote-id"
		}
	}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	log := NewLogger(false)
	if err := RunEnrollV2(srv.URL, "tok", log); err != nil {
		t.Fatalf("RunEnrollV2 failed: %v", err)
	}

	if _, err := os.Stat(statePath("privycs0.conf")); err != nil {
		t.Errorf("expected privycs0.conf written: %v", err)
	}
	ovpn, err := os.ReadFile(statePath("privycs0.ovpn"))
	if err != nil || !strings.Contains(string(ovpn), "dev tun") {
		t.Errorf("expected openvpn config written, err=%v content=%q", err, string(ovpn))
	}
	if _, err := os.Stat(statePath("ipsec-config.json")); err != nil {
		t.Errorf("expected ipsec-config.json written: %v", err)
	}
	protocolsJSON, err := os.ReadFile(statePath("protocols.json"))
	if err != nil || !strings.Contains(string(protocolsJSON), "openvpn") {
		t.Errorf("expected protocols.json written, err=%v content=%q", err, string(protocolsJSON))
	}
	proto, err := os.ReadFile(statePath("active-protocol"))
	if err != nil || string(proto) != "openvpn" {
		t.Errorf("expected active-protocol 'openvpn', err=%v got=%q", err, string(proto))
	}
}
