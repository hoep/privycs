package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// CN2StateRoundTrip exercises SaveState/LoadState/SaveEnrolledConfig/HasEnrollment
// against the hermetic PRIVYCS_CONNECT_STATE_DIR set up by TestMain.
func TestCN2StateRoundTrip(t *testing.T) {
	connectPath := statePath("connect.json")
	wgConfigPath := statePath("wg-config.json")

	// Start from a clean slate.
	_ = os.Remove(connectPath)
	_ = os.Remove(wgConfigPath)

	if HasEnrollment() {
		t.Fatal("expected HasEnrollment()==false before any state is saved")
	}
	if _, err := LoadState(); err == nil {
		t.Error("expected error loading missing connect.json")
	}

	s := &ConnectState{
		GatewayURL: "https://gw.example.com",
		AgentID:    "agent-cn2",
		PeerID:     7,
		JWTToken:   "tok-123",
		InterfName: "privycs0",
		EnrolledAt: time.Now().Truncate(time.Second),
	}
	if err := SaveState(s); err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}
	if !HasEnrollment() {
		t.Fatal("expected HasEnrollment()==true after SaveState")
	}

	loaded, err := LoadState()
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}
	if loaded.GatewayURL != s.GatewayURL || loaded.AgentID != s.AgentID || loaded.PeerID != s.PeerID || loaded.JWTToken != s.JWTToken {
		t.Errorf("loaded state mismatch: got %+v, want %+v", loaded, s)
	}

	cfg := &EnrolledConfig{}
	cfg.Interface.PrivateKey = "priv-key"
	cfg.Interface.Address = "10.9.0.2/32"
	cfg.Interface.DNS = "10.9.0.1"
	cfg.Peer.PublicKey = "pub-key"
	cfg.Peer.Endpoint = "gw.example.com:51820"
	cfg.Peer.AllowedIPs = "0.0.0.0/0"
	if err := SaveEnrolledConfig(cfg); err != nil {
		t.Fatalf("SaveEnrolledConfig failed: %v", err)
	}

	loadedCfg, err := LoadEnrolledConfig()
	if err != nil {
		t.Fatalf("LoadEnrolledConfig failed: %v", err)
	}
	if loadedCfg.Interface.Address != cfg.Interface.Address || loadedCfg.Peer.PublicKey != cfg.Peer.PublicKey {
		t.Errorf("loaded config mismatch: got %+v, want %+v", loadedCfg, cfg)
	}

	// Clean up so subsequent tests in this file/package start fresh.
	_ = os.Remove(connectPath)
	_ = os.Remove(wgConfigPath)
}

// CN2LoadStateMissingFile verifies LoadState surfaces the underlying error
// when connect.json does not exist.
func TestCN2LoadStateMissingFile(t *testing.T) {
	_ = os.Remove(statePath("connect.json"))
	if _, err := LoadState(); err == nil {
		t.Fatal("expected error loading nonexistent connect.json")
	}
}

// CN2HasEnrollmentFalseWithoutFile verifies HasEnrollment reports false when
// no connect.json is present.
func TestCN2HasEnrollmentFalseWithoutFile(t *testing.T) {
	_ = os.Remove(statePath("connect.json"))
	if HasEnrollment() {
		t.Fatal("expected HasEnrollment()==false without connect.json")
	}
}

// CN2SaveEnrolledConfigThenHasEnrollmentUnaffected verifies that saving only
// the enrolled config (without SaveState) does not itself satisfy HasEnrollment,
// since HasEnrollment checks connect.json specifically.
func TestCN2SaveEnrolledConfigThenHasEnrollmentUnaffected(t *testing.T) {
	_ = os.Remove(statePath("connect.json"))
	_ = os.Remove(statePath("wg-config.json"))

	cfg := &EnrolledConfig{}
	cfg.Interface.Address = "10.9.0.3/32"
	if err := SaveEnrolledConfig(cfg); err != nil {
		t.Fatalf("SaveEnrolledConfig failed: %v", err)
	}
	if HasEnrollment() {
		t.Error("expected HasEnrollment()==false when only wg-config.json exists")
	}

	loadedCfg, err := LoadEnrolledConfig()
	if err != nil {
		t.Fatalf("LoadEnrolledConfig failed: %v", err)
	}
	if loadedCfg.Interface.Address != cfg.Interface.Address {
		t.Errorf("loaded config mismatch: got %+v, want %+v", loadedCfg, cfg)
	}

	_ = os.Remove(statePath("wg-config.json"))
}

// CN2FetchFromAPI_Success verifies FetchFromAPI parses a valid 200 JSON
// response into a ConnectionConfig, including NAT traversal info.
func TestCN2FetchFromAPI_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("expected Authorization header, got %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"config": map[string]interface{}{
				"server_endpoint": "203.0.113.10",
				"server_port":     51820,
			},
			"nat_traversal": map[string]interface{}{
				"stun_server": "stun.example.com:3478",
			},
		})
	}))
	defer srv.Close()

	cfg, err := FetchFromAPI(srv.URL, "test-token", "42")
	if err != nil {
		t.Fatalf("FetchFromAPI failed: %v", err)
	}
	if cfg.ServerEndpoint != "203.0.113.10:51820" {
		t.Errorf("expected endpoint with port appended, got %q", cfg.ServerEndpoint)
	}
	if cfg.ServerPort != 51820 {
		t.Errorf("expected server port 51820, got %d", cfg.ServerPort)
	}
	if cfg.NATTraversal == nil || cfg.NATTraversal.STUNServer != "stun.example.com:3478" {
		t.Errorf("expected NAT traversal info to be populated, got %+v", cfg.NATTraversal)
	}
}

// CN2FetchFromAPI_NoToken verifies FetchFromAPI succeeds without setting an
// Authorization header when no token is supplied.
func TestCN2FetchFromAPI_NoToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("expected no Authorization header, got %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"config": map[string]interface{}{
				"server_endpoint": "203.0.113.20",
				"server_port":     0,
			},
		})
	}))
	defer srv.Close()

	cfg, err := FetchFromAPI(srv.URL, "", "7")
	if err != nil {
		t.Fatalf("FetchFromAPI failed: %v", err)
	}
	if cfg.ServerEndpoint != "203.0.113.20" {
		t.Errorf("expected endpoint without port suffix, got %q", cfg.ServerEndpoint)
	}
}

// CN2FetchFromAPI_NonOKStatus verifies FetchFromAPI returns an error when the
// server responds with a non-200 status code.
func TestCN2FetchFromAPI_NonOKStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	if _, err := FetchFromAPI(srv.URL, "tok", "1"); err == nil {
		t.Fatal("expected error for non-200 status")
	}
}

// CN2FetchFromAPI_BadJSON verifies FetchFromAPI returns an error when the
// response body is not valid JSON.
func TestCN2FetchFromAPI_BadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{not valid json"))
	}))
	defer srv.Close()

	if _, err := FetchFromAPI(srv.URL, "tok", "1"); err == nil {
		t.Fatal("expected error decoding invalid JSON")
	}
}

// CN2FetchFromAPI_SuccessFalse verifies FetchFromAPI returns an error when
// the API responds 200 but with success=false.
func TestCN2FetchFromAPI_SuccessFalse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
		})
	}))
	defer srv.Close()

	if _, err := FetchFromAPI(srv.URL, "tok", "1"); err == nil {
		t.Fatal("expected error for success=false response")
	}
}

// CN2FetchFromAPI_Unreachable verifies FetchFromAPI returns an error when the
// gateway URL cannot be reached at all.
func TestCN2FetchFromAPI_Unreachable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	unreachableURL := srv.URL
	srv.Close() // close immediately so the address becomes unreachable

	if _, err := FetchFromAPI(unreachableURL, "tok", "1"); err == nil {
		t.Fatal("expected error for unreachable gateway")
	}
}
