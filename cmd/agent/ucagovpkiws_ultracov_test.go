package main

import (
	"strings"
	"testing"
)

// UcAgOvPkiWs tests cover the pure helpers and the early validation/error
// branches of the OpenVPN PKI command handlers in
// websocket_agent_openvpn_pki.go. Functions that actually shell out to
// openssl/openvpn or write to system PKI paths are intentionally skipped;
// only branches that return BEFORE any un-injected execCommand/file I/O are
// exercised.

// UcAgOvPkiWsTestLeadingDigits exercises the pure leadingDigits parser.
func UcAgOvPkiWsTestLeadingDigits(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"7_rc3", 7},
		{"2", 2},
		{"4096", 4096},
		{"", 0},
		{"abc", 0},
		{"_5", 0},
		{"10beta", 10},
		{"0", 0},
		{"007", 7},
		{"123.456", 123},
	}
	for _, c := range cases {
		if got := leadingDigits(c.in); got != c.want {
			t.Errorf("leadingDigits(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// UcAgOvPkiWsTestCreateCAValidation verifies createOpenVPNCACommand rejects a
// missing ca name before touching openssl.
func UcAgOvPkiWsTestCreateCAValidation(t *testing.T) {
	w := &WebSocketAgent{}

	res := w.createOpenVPNCACommand(map[string]interface{}{})
	if res == nil || res.Success {
		t.Fatalf("expected failure for missing name, got %+v", res)
	}
	if !strings.Contains(res.Error, "ca name is required") {
		t.Errorf("unexpected error: %q", res.Error)
	}

	// Explicit empty name string must also fail.
	res = w.createOpenVPNCACommand(map[string]interface{}{"name": ""})
	if res == nil || res.Success {
		t.Fatalf("expected failure for empty name, got %+v", res)
	}
}

// UcAgOvPkiWsTestServerCertValidation covers the missing-argument branches of
// generateOpenVPNServerCertCommand.
func UcAgOvPkiWsTestServerCertValidation(t *testing.T) {
	w := &WebSocketAgent{}
	const wantErr = "server_name, ca_cert, and ca_key are required"

	cases := []map[string]interface{}{
		{},
		{"server_name": "srv"},
		{"server_name": "srv", "ca_cert": "CERT"},
		{"ca_cert": "CERT", "ca_key": "KEY"},
		{"server_name": "srv", "ca_key": "KEY"},
	}
	for i, args := range cases {
		res := w.generateOpenVPNServerCertCommand(args)
		if res == nil || res.Success {
			t.Fatalf("case %d: expected failure, got %+v", i, res)
		}
		if !strings.Contains(res.Error, wantErr) {
			t.Errorf("case %d: unexpected error: %q", i, res.Error)
		}
	}
}

// UcAgOvPkiWsTestDHKeySizeValidation covers the key_size validation branch of
// generateOpenVPNDHCommand for invalid sizes (avoids the slow openssl path
// that only runs for 2048/4096).
func UcAgOvPkiWsTestDHKeySizeValidation(t *testing.T) {
	w := &WebSocketAgent{}
	const wantErr = "key_size must be 2048 or 4096"

	// Default is 2048 (valid) which would invoke openssl, so only test the
	// explicit invalid sizes here.
	for _, ks := range []float64{512, 1024, 3072, 1, 8192} {
		res := w.generateOpenVPNDHCommand(map[string]interface{}{"key_size": ks})
		if res == nil || res.Success {
			t.Fatalf("key_size %v: expected failure, got %+v", ks, res)
		}
		if !strings.Contains(res.Error, wantErr) {
			t.Errorf("key_size %v: unexpected error: %q", ks, res.Error)
		}
	}
}

// UcAgOvPkiWsTestTLSCryptV2ClientValidation covers the required-argument branch
// of generateOpenVPNTLSCryptV2ClientCommand.
func UcAgOvPkiWsTestTLSCryptV2ClientValidation(t *testing.T) {
	w := &WebSocketAgent{}

	for _, args := range []map[string]interface{}{
		{},
		{"tls_crypt_v2_server_key": ""},
		{"tls_crypt_v2_server_key": 123}, // wrong type -> "" after assertion
	} {
		res := w.generateOpenVPNTLSCryptV2ClientCommand(args)
		if res == nil || res.Success {
			t.Fatalf("expected failure for %+v, got %+v", args, res)
		}
		if !strings.Contains(res.Error, "tls_crypt_v2_server_key is required") {
			t.Errorf("unexpected error: %q", res.Error)
		}
	}
}

// UcAgOvPkiWsTestDeployPKIValidation covers the early validation branches of
// deployOpenVPNPKICommand (all return before any file I/O or PKI path use).
func UcAgOvPkiWsTestDeployPKIValidation(t *testing.T) {
	w := &WebSocketAgent{}

	// Missing interface name.
	res := w.deployOpenVPNPKICommand(map[string]interface{}{})
	if res == nil || res.Success || !strings.Contains(res.Error, "interface_name is required") {
		t.Fatalf("expected interface_name required, got %+v", res)
	}

	// Invalid interface name (contains illegal char).
	res = w.deployOpenVPNPKICommand(map[string]interface{}{"interface_name": "bad name!"})
	if res == nil || res.Success || !strings.Contains(res.Error, "invalid interface name") {
		t.Fatalf("expected invalid interface name, got %+v", res)
	}

	// Valid name but missing required cert material.
	res = w.deployOpenVPNPKICommand(map[string]interface{}{
		"interface_name": "ovpn0",
		"ca_cert":        "CA",
		// server_cert / server_key missing
	})
	if res == nil || res.Success || !strings.Contains(res.Error, "ca_cert, server_cert and server_key are required") {
		t.Fatalf("expected missing cert material error, got %+v", res)
	}
}

// Register the tests under Go's TestUcAgOvPkiWs* naming so `go test -run
// UcAgOvPkiWs` discovers them.

func TestUcAgOvPkiWsLeadingDigits(t *testing.T)         { UcAgOvPkiWsTestLeadingDigits(t) }
func TestUcAgOvPkiWsCreateCAValidation(t *testing.T)    { UcAgOvPkiWsTestCreateCAValidation(t) }
func TestUcAgOvPkiWsServerCertValidation(t *testing.T)  { UcAgOvPkiWsTestServerCertValidation(t) }
func TestUcAgOvPkiWsDHKeySizeValidation(t *testing.T)   { UcAgOvPkiWsTestDHKeySizeValidation(t) }
func TestUcAgOvPkiWsTLSCryptV2ClientValid(t *testing.T) { UcAgOvPkiWsTestTLSCryptV2ClientValidation(t) }
func TestUcAgOvPkiWsDeployPKIValidation(t *testing.T)   { UcAgOvPkiWsTestDeployPKIValidation(t) }
