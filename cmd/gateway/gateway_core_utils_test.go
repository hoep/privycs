package main

// Tests for gateway_core_utils.go -- 4 funcs 0%% -> ~85-100%%.
//
// configureTLS, checkOrigin, extractDatabaseConfigFromURL, generateID.
// All pure helpers (checkOrigin uses a package-level var; we
// save/restore it). No DB, no network.

import (
	"crypto/tls"
	"net/http"
	"strings"
	"testing"
)

// ============================================================================
// configureTLS -- two branches (mTLS on/off)
// ============================================================================

// REGRESSION GUARD -- MinVersion is TLS 1.3 (Tier 0 §0.3 hardening).
// Any future downgrade would be a real security regression; pin it.
func TestConfigureTLS_MinVersionIsTLS13(t *testing.T) {
	t.Parallel()
	cfg := configureTLS(&GatewayConfig{})
	if cfg.MinVersion != tls.VersionTLS13 {
		t.Errorf("MinVersion = %#x, want %#x (tls.VersionTLS13)", cfg.MinVersion, tls.VersionTLS13)
	}
}

// REGRESSION GUARD -- only the 3 modern AEAD suites are enabled.
// A refactor that added CBC-mode or RSA-key-exchange suites would
// break this loudly.
func TestConfigureTLS_CipherSuitesAEADonly(t *testing.T) {
	t.Parallel()
	cfg := configureTLS(&GatewayConfig{})
	want := map[uint16]bool{
		tls.TLS_AES_256_GCM_SHA384:       true,
		tls.TLS_AES_128_GCM_SHA256:       true,
		tls.TLS_CHACHA20_POLY1305_SHA256: true,
	}
	if len(cfg.CipherSuites) != len(want) {
		t.Fatalf("got %d cipher suites, want %d", len(cfg.CipherSuites), len(want))
	}
	for _, c := range cfg.CipherSuites {
		if !want[c] {
			t.Errorf("unexpected cipher suite %#x", c)
		}
	}
}

func TestConfigureTLS_MTLSDisabled_NoClientAuth(t *testing.T) {
	t.Parallel()
	cfg := configureTLS(&GatewayConfig{EnableMTLS: false})
	if cfg.ClientAuth != tls.NoClientCert {
		t.Errorf("ClientAuth = %v, want NoClientCert (mTLS off)", cfg.ClientAuth)
	}
}

func TestConfigureTLS_MTLSEnabledWithCA_RequiresClientCert(t *testing.T) {
	t.Parallel()
	cfg := configureTLS(&GatewayConfig{EnableMTLS: true, CAFile: "/etc/privycs/ca.pem"})
	if cfg.ClientAuth != tls.RequireAndVerifyClientCert {
		t.Errorf("ClientAuth = %v, want RequireAndVerifyClientCert", cfg.ClientAuth)
	}
}

// REGRESSION GUARD -- mTLS configured WITHOUT a CAFile must NOT enable
// client-cert enforcement (the verifier would have no roots to validate
// against). Pin the AND semantic.
func TestConfigureTLS_MTLSEnabledWithoutCAFile_NoEnforcement(t *testing.T) {
	t.Parallel()
	cfg := configureTLS(&GatewayConfig{EnableMTLS: true, CAFile: ""})
	if cfg.ClientAuth != tls.NoClientCert {
		t.Errorf("ClientAuth = %v, want NoClientCert when CAFile empty", cfg.ClientAuth)
	}
}

// ============================================================================
// checkOrigin -- agent allowance + CORS allowlist
// ============================================================================

func withAllowedOrigins(t *testing.T, origins []string) {
	t.Helper()
	saved := allowedWSOrigins
	allowedWSOrigins = origins
	t.Cleanup(func() { allowedWSOrigins = saved })
}

// REGRESSION GUARD -- requests with NO Origin header (agent WS, curl)
// are allowed unconditionally. This is the entire reason
// agent<->gateway WS connections work at all. Pin.
func TestCheckOrigin_NoOriginHeader_Allowed(t *testing.T) {
	withAllowedOrigins(t, []string{"https://app.privycs.com"})
	r, _ := http.NewRequest("GET", "/ws", nil)
	if !checkOrigin(r) {
		t.Error("request without Origin header must be allowed (agent path)")
	}
}

func TestCheckOrigin_MatchingOriginAllowed(t *testing.T) {
	withAllowedOrigins(t, []string{"https://app.privycs.com", "https://dev.privycs.com"})
	r, _ := http.NewRequest("GET", "/ws", nil)
	r.Header.Set("Origin", "https://dev.privycs.com")
	if !checkOrigin(r) {
		t.Error("origin in allowlist must be allowed")
	}
}

// REGRESSION GUARD -- prefix-match would be wrong (allowing
// "https://evil.privycs.com.attacker.io"). Pin exact-match by
// rejecting a near-match.
func TestCheckOrigin_NearMatchRejected(t *testing.T) {
	withAllowedOrigins(t, []string{"https://app.privycs.com"})
	r, _ := http.NewRequest("GET", "/ws", nil)
	r.Header.Set("Origin", "https://app.privycs.com.attacker.io")
	if checkOrigin(r) {
		t.Error("near-match origin must be rejected (exact-match only)")
	}
}

func TestCheckOrigin_UnknownOriginRejected(t *testing.T) {
	withAllowedOrigins(t, []string{"https://app.privycs.com"})
	r, _ := http.NewRequest("GET", "/ws", nil)
	r.Header.Set("Origin", "https://evil.com")
	if checkOrigin(r) {
		t.Error("unknown origin must be rejected")
	}
}

// ============================================================================
// extractDatabaseConfigFromURL -- URL parsing
// ============================================================================

func TestExtractDatabaseConfigFromURL_Happy(t *testing.T) {
	t.Parallel()
	cfg, err := extractDatabaseConfigFromURL("postgres://user1:pass1@host1.example.com:5432/dbX?sslmode=require")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Username != "user1" || cfg.Password != "pass1" {
		t.Errorf("auth mismatch: user=%q pass=%q", cfg.Username, cfg.Password)
	}
	if cfg.Host != "host1.example.com" || cfg.Port != 5432 {
		t.Errorf("host/port mismatch: host=%q port=%d", cfg.Host, cfg.Port)
	}
	if cfg.Name != "dbX" {
		t.Errorf("dbname = %q, want dbX", cfg.Name)
	}
	if cfg.SSLMode != "require" {
		t.Errorf("sslmode = %q, want require", cfg.SSLMode)
	}
}

// REGRESSION GUARD -- when sslmode query param is absent, default
// is "disable". A future "secure-by-default" refactor to "require"
// would break dev-loopback connections; pin the existing default.
func TestExtractDatabaseConfigFromURL_DefaultSSLModeDisable(t *testing.T) {
	t.Parallel()
	cfg, err := extractDatabaseConfigFromURL("postgres://u:p@h:5432/db")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SSLMode != "disable" {
		t.Errorf("default SSLMode = %q, want disable", cfg.SSLMode)
	}
}

// REGRESSION GUARD -- when port is omitted, default 5432 is used.
func TestExtractDatabaseConfigFromURL_DefaultPort5432(t *testing.T) {
	t.Parallel()
	cfg, err := extractDatabaseConfigFromURL("postgres://u:p@h/db")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 5432 {
		t.Errorf("default port = %d, want 5432", cfg.Port)
	}
	if cfg.Host != "h" {
		t.Errorf("host without port = %q, want h", cfg.Host)
	}
}

// Error path table -- pin each "invalid URL" error message; future
// refactor that swallows or changes wording breaks the test.
func TestExtractDatabaseConfigFromURL_ErrorPaths(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		input    string
		wantSubs string
	}{
		{"empty", "", "empty"},
		{"missing_scheme", "mysql://u:p@h/db", "must start with postgres://"},
		{"missing_at", "postgres://userhostdb", "missing @ separator"},
		{"missing_password", "postgres://user@h/db", "missing password"},
		{"missing_dbname", "postgres://u:p@h", "missing database name"},
		{"missing_host", "postgres://u:p@/db", "host must be specified"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := extractDatabaseConfigFromURL(c.input)
			if err == nil {
				t.Fatalf("expected error for %q, got nil", c.input)
			}
			if !strings.Contains(err.Error(), c.wantSubs) {
				t.Errorf("error for %q = %v, want substring %q", c.input, err, c.wantSubs)
			}
		})
	}
}

// REGRESSION GUARD -- invalid port string falls back to default
// 5432 (silently, via Atoi error). Pin the existing fallback so a
// future "reject invalid port" change is a deliberate decision.
func TestExtractDatabaseConfigFromURL_InvalidPortFallsBackTo5432(t *testing.T) {
	t.Parallel()
	cfg, err := extractDatabaseConfigFromURL("postgres://u:p@h:not-a-number/db")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 5432 {
		t.Errorf("invalid port string should fall back to 5432, got %d", cfg.Port)
	}
}

// ============================================================================
// generateID -- UUID smoke
// ============================================================================

func TestGenerateID_FormatAndEntropy(t *testing.T) {
	t.Parallel()
	seen := make(map[string]struct{}, 50)
	for i := 0; i < 50; i++ {
		id := generateID()
		// UUID v4 string is 36 chars (8-4-4-4-12 plus 4 dashes).
		if len(id) != 36 {
			t.Errorf("iter %d: UUID length = %d, want 36 (%q)", i, len(id), id)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("iter %d: duplicate UUID %q", i, id)
		}
		seen[id] = struct{}{}
	}
}
