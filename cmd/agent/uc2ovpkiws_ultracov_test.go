package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/websocket_agent_openvpn_pki.go via swappable
// package-level exec/file primitives (execCommand, readFileWithSudo,
// writeFileWithSudo). Every top-level identifier is prefixed "Uc2OvPkiWs" to
// avoid collisions with other *_ultracov_test.go files.
//
// These tests swap package-level vars, so they MUST NOT run in parallel.
// Every swap is restored via t.Cleanup.
// ============================================================================

// uc2OvPkiWsInstallExec swaps execCommand with a mock that:
//   - answers "openvpn --version" with the supplied version line (printf),
//   - when fail==true, makes every OTHER command exit non-zero (exec false),
//   - otherwise creates any "-out <path>" target and (for openvpn --genkey)
//     the trailing path argument, so downstream os.ReadFile calls succeed,
//     then returns a zero-exit command.
func uc2OvPkiWsInstallExec(t *testing.T, version string, fail bool) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	routeNoSudoThroughExecCommand(t)
	execCommand = func(name string, args ...string) *exec.Cmd {
		for _, a := range args {
			if a == "--version" {
				return exec.Command("printf", "%s\n", version)
			}
		}
		if fail {
			return exec.Command("false")
		}
		for i, a := range args {
			if a == "-out" && i+1 < len(args) {
				_ = os.WriteFile(args[i+1], []byte("MOCKPEM\n"), 0600)
			}
		}
		if name == "openvpn" && len(args) > 0 {
			last := args[len(args)-1]
			if strings.Contains(last, "/") {
				_ = os.WriteFile(last, []byte("MOCKKEY\n"), 0600)
			}
		}
		return exec.Command("true")
	}
}

// uc2OvPkiWsSwapReadFile stubs readFileWithSudo to return canned bytes.
func uc2OvPkiWsSwapReadFile(t *testing.T, data []byte) {
	t.Helper()
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = func(path string) ([]byte, error) { return data, nil }
}

// uc2OvPkiWsSwapWriteFile stubs writeFileWithSudo to return the given error.
func uc2OvPkiWsSwapWriteFile(t *testing.T, err error) {
	t.Helper()
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = func(path string, data []byte, perm os.FileMode) error { return err }
}

func uc2OvPkiWsResult(t *testing.T, r *CommandResult) map[string]interface{} {
	t.Helper()
	if r == nil {
		t.Fatal("nil CommandResult")
	}
	m, ok := r.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("Result is not a map: %#v", r.Result)
	}
	return m
}

// ---------------------------------------------------------------------------
// leadingDigits (pure function - no mocking)
// ---------------------------------------------------------------------------

func TestUc2OvPkiWsLeadingDigits(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"7_rc3", 7},
		{"2", 2},
		{"456xyz", 456},
		{"", 0},
		{"abc", 0},
		{"0", 0},
		{"12", 12},
	}
	for _, c := range cases {
		if got := leadingDigits(c.in); got != c.want {
			t.Errorf("leadingDigits(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

// ---------------------------------------------------------------------------
// openvpnTLSCryptV2Supported (parses `openvpn --version` output)
// ---------------------------------------------------------------------------

func TestUc2OvPkiWsOpenvpnTLSCryptV2Supported(t *testing.T) {
	cases := []struct {
		name    string
		version string
		wantOK  bool
	}{
		{"v2.4-unsupported", "OpenVPN 2.4.7 x86_64-pc-linux-gnu", false},
		{"v2.5-supported", "OpenVPN 2.5.0 x86_64-pc-linux-gnu", true},
		{"v2.6-supported", "OpenVPN 2.6.3 x86_64-pc-linux-gnu", true},
		{"v2.7rc-supported", "OpenVPN 2.7_rc3 x86_64-pc-linux-gnu", true},
		{"v3.0-supported", "OpenVPN 3.0.1 x86_64-pc-linux-gnu", true},
		{"single-field", "OpenVPN", false},
		{"no-openvpn-line", "totally unrelated output", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			uc2OvPkiWsInstallExec(t, c.version, false)
			ok, ver := openvpnTLSCryptV2Supported()
			if ok != c.wantOK {
				t.Errorf("supported=%v want %v (verLine=%q)", ok, c.wantOK, ver)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// createOpenVPNCACommand
// ---------------------------------------------------------------------------

func TestUc2OvPkiWsCreateCAMissingName(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.createOpenVPNCACommand(map[string]interface{}{})
	if res.Success || !strings.Contains(res.Error, "ca name is required") {
		t.Fatalf("expected missing-name error, got %+v", res)
	}
}

func TestUc2OvPkiWsCreateCASuccess(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", false)
	w := &WebSocketAgent{}
	res := w.createOpenVPNCACommand(map[string]interface{}{
		"name":         "TestCA",
		"key_size":     float64(4096),
		"days_valid":   float64(1000),
		"country":      "DE",
		"state":        "Bavaria",
		"locality":     "Munich",
		"organization": "Acme",
	})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := uc2OvPkiWsResult(t, res)
	if m["ca_name"] != "TestCA" {
		t.Errorf("ca_name=%v", m["ca_name"])
	}
	if m["key_size"] != 4096 || m["days_valid"] != 1000 {
		t.Errorf("key_size/days = %v/%v", m["key_size"], m["days_valid"])
	}
	if s, _ := m["ca_cert"].(string); s == "" {
		t.Error("ca_cert empty")
	}
	if s, _ := m["ca_key"].(string); s == "" {
		t.Error("ca_key empty")
	}
}

func TestUc2OvPkiWsCreateCACommandFailure(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", true) // genrsa exits non-zero
	w := &WebSocketAgent{}
	res := w.createOpenVPNCACommand(map[string]interface{}{"name": "TestCA"})
	if res.Success || !strings.Contains(res.Error, "failed to generate CA key") {
		t.Fatalf("expected CA key failure, got %+v", res)
	}
}

// ---------------------------------------------------------------------------
// generateOpenVPNServerCertCommand
// ---------------------------------------------------------------------------

func TestUc2OvPkiWsServerCertMissingArgs(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.generateOpenVPNServerCertCommand(map[string]interface{}{"server_name": "srv"})
	if res.Success || !strings.Contains(res.Error, "are required") {
		t.Fatalf("expected required-args error, got %+v", res)
	}
}

func TestUc2OvPkiWsServerCertSuccess(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", false)
	w := &WebSocketAgent{}
	res := w.generateOpenVPNServerCertCommand(map[string]interface{}{
		"server_name": "srv1",
		"ca_cert":     "CACERT",
		"ca_key":      "CAKEY",
		"days_valid":  float64(400),
	})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := uc2OvPkiWsResult(t, res)
	if m["server_name"] != "srv1" {
		t.Errorf("server_name=%v", m["server_name"])
	}
	if s, _ := m["server_cert"].(string); s == "" {
		t.Error("server_cert empty")
	}
	if s, _ := m["server_key"].(string); s == "" {
		t.Error("server_key empty")
	}
}

func TestUc2OvPkiWsServerCertCommandFailure(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", true) // genrsa (server key) fails
	w := &WebSocketAgent{}
	res := w.generateOpenVPNServerCertCommand(map[string]interface{}{
		"server_name": "srv1",
		"ca_cert":     "CACERT",
		"ca_key":      "CAKEY",
	})
	if res.Success || !strings.Contains(res.Error, "failed to generate server key") {
		t.Fatalf("expected server key failure, got %+v", res)
	}
}

// ---------------------------------------------------------------------------
// generateOpenVPNDHCommand
// ---------------------------------------------------------------------------

func TestUc2OvPkiWsDHInvalidKeySize(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.generateOpenVPNDHCommand(map[string]interface{}{"key_size": float64(1024)})
	if res.Success || !strings.Contains(res.Error, "must be 2048 or 4096") {
		t.Fatalf("expected key_size validation error, got %+v", res)
	}
}

func TestUc2OvPkiWsDHSuccess(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", false)
	w := &WebSocketAgent{}
	res := w.generateOpenVPNDHCommand(map[string]interface{}{"key_size": float64(4096)})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := uc2OvPkiWsResult(t, res)
	if m["key_size"] != 4096 {
		t.Errorf("key_size=%v", m["key_size"])
	}
	if s, _ := m["dh_params"].(string); s == "" {
		t.Error("dh_params empty")
	}
}

func TestUc2OvPkiWsDHCommandFailure(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", true) // dhparam fails
	w := &WebSocketAgent{}
	res := w.generateOpenVPNDHCommand(map[string]interface{}{}) // default 2048
	if res.Success || !strings.Contains(res.Error, "failed to generate DH parameters") {
		t.Fatalf("expected DH failure, got %+v", res)
	}
}

// ---------------------------------------------------------------------------
// generateOpenVPNTLSAuthCommand
// ---------------------------------------------------------------------------

func TestUc2OvPkiWsTLSAuthSuccess(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", false)
	w := &WebSocketAgent{}
	res := w.generateOpenVPNTLSAuthCommand(map[string]interface{}{})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := uc2OvPkiWsResult(t, res)
	if s, _ := m["tls_auth_key"].(string); s == "" {
		t.Error("tls_auth_key empty")
	}
}

func TestUc2OvPkiWsTLSAuthCommandFailure(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", true) // openvpn --genkey fails
	w := &WebSocketAgent{}
	res := w.generateOpenVPNTLSAuthCommand(map[string]interface{}{})
	if res.Success || !strings.Contains(res.Error, "failed to generate TLS-Auth key") {
		t.Fatalf("expected TLS-Auth failure, got %+v", res)
	}
}

// ---------------------------------------------------------------------------
// generateOpenVPNTLSCryptV2ServerCommand
// ---------------------------------------------------------------------------

func TestUc2OvPkiWsTLSCryptV2ServerUnsupported(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "OpenVPN 2.4.7 x86_64-pc-linux-gnu", false)
	w := &WebSocketAgent{}
	res := w.generateOpenVPNTLSCryptV2ServerCommand(map[string]interface{}{})
	if res.Success || !strings.Contains(res.Error, "does not support tls-crypt-v2") {
		t.Fatalf("expected unsupported error, got %+v", res)
	}
}

func TestUc2OvPkiWsTLSCryptV2ServerSuccess(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "OpenVPN 2.6.3 x86_64-pc-linux-gnu", false)
	uc2OvPkiWsSwapReadFile(t, []byte("TLSCRYPTV2SERVERKEY\n"))
	w := &WebSocketAgent{}
	res := w.generateOpenVPNTLSCryptV2ServerCommand(map[string]interface{}{})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := uc2OvPkiWsResult(t, res)
	if !strings.Contains(m["tls_crypt_v2_server_key"].(string), "TLSCRYPTV2SERVERKEY") {
		t.Errorf("server key=%v", m["tls_crypt_v2_server_key"])
	}
}

func TestUc2OvPkiWsTLSCryptV2ServerGenkeyFailure(t *testing.T) {
	// Version supported (guard passes) but the genkey command exits non-zero.
	uc2OvPkiWsInstallExec(t, "OpenVPN 2.6.3 x86_64-pc-linux-gnu", true)
	w := &WebSocketAgent{}
	res := w.generateOpenVPNTLSCryptV2ServerCommand(map[string]interface{}{})
	if res.Success || !strings.Contains(res.Error, "failed to generate TLS-Crypt-v2 server key") {
		t.Fatalf("expected genkey failure, got %+v", res)
	}
}

// ---------------------------------------------------------------------------
// generateOpenVPNTLSCryptV2ClientCommand / generateTLSCryptV2ClientKey
// ---------------------------------------------------------------------------

func TestUc2OvPkiWsTLSCryptV2ClientMissingServerKey(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.generateOpenVPNTLSCryptV2ClientCommand(map[string]interface{}{})
	if res.Success || !strings.Contains(res.Error, "tls_crypt_v2_server_key is required") {
		t.Fatalf("expected required error, got %+v", res)
	}
}

func TestUc2OvPkiWsTLSCryptV2ClientSuccess(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", false)
	uc2OvPkiWsSwapReadFile(t, []byte("TLSCRYPTV2CLIENTKEY\n"))
	w := &WebSocketAgent{}
	res := w.generateOpenVPNTLSCryptV2ClientCommand(map[string]interface{}{
		"tls_crypt_v2_server_key": "SERVERKEYDATA",
	})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := uc2OvPkiWsResult(t, res)
	if !strings.Contains(m["tls_crypt_v2_client_key"].(string), "TLSCRYPTV2CLIENTKEY") {
		t.Errorf("client key=%v", m["tls_crypt_v2_client_key"])
	}
}

func TestUc2OvPkiWsTLSCryptV2ClientGenkeyFailure(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", true) // client genkey exits non-zero
	w := &WebSocketAgent{}
	res := w.generateOpenVPNTLSCryptV2ClientCommand(map[string]interface{}{
		"tls_crypt_v2_server_key": "SERVERKEYDATA",
	})
	if res.Success || !strings.Contains(res.Error, "failed to generate TLS-Crypt-v2 client key") {
		t.Fatalf("expected genkey failure, got %+v", res)
	}
}

// ---------------------------------------------------------------------------
// deployOpenVPNPKICommand
// ---------------------------------------------------------------------------

func TestUc2OvPkiWsDeployMissingInterface(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.deployOpenVPNPKICommand(map[string]interface{}{})
	if res.Success || !strings.Contains(res.Error, "interface_name is required") {
		t.Fatalf("expected missing interface error, got %+v", res)
	}
}

func TestUc2OvPkiWsDeployInvalidInterface(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.deployOpenVPNPKICommand(map[string]interface{}{"interface_name": "bad/name"})
	if res.Success || !strings.Contains(res.Error, "invalid interface name") {
		t.Fatalf("expected invalid interface error, got %+v", res)
	}
}

func TestUc2OvPkiWsDeployMissingMaterial(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.deployOpenVPNPKICommand(map[string]interface{}{
		"interface_name": "tun0",
		"ca_cert":        "CACERT",
		// server_cert / server_key missing
	})
	if res.Success || !strings.Contains(res.Error, "are required") {
		t.Fatalf("expected required-material error, got %+v", res)
	}
}

func TestUc2OvPkiWsDeploySuccess(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", false) // createPKIDirectory mkdir/chmod succeed
	uc2OvPkiWsSwapWriteFile(t, nil)     // all writes succeed
	w := &WebSocketAgent{}
	res := w.deployOpenVPNPKICommand(map[string]interface{}{
		"interface_name": "tun0",
		"ca_cert":        "CACERT",
		"server_cert":    "SRVCERT",
		"server_key":     "SRVKEY",
		"dh_params":      "DH",
		"tls_auth_key":   "TA",
		"crl":            "CRLDATA", // supplied -> CRL generation path skipped
	})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := uc2OvPkiWsResult(t, res)
	if m["interface_name"] != "tun0" {
		t.Errorf("interface_name=%v", m["interface_name"])
	}
}

func TestUc2OvPkiWsDeployWriteFailure(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", false) // dir creation succeeds
	uc2OvPkiWsSwapWriteFile(t, os.ErrPermission)
	w := &WebSocketAgent{}
	res := w.deployOpenVPNPKICommand(map[string]interface{}{
		"interface_name": "tun0",
		"ca_cert":        "CACERT",
		"server_cert":    "SRVCERT",
		"server_key":     "SRVKEY",
	})
	if res.Success || !strings.Contains(res.Error, "failed to write") {
		t.Fatalf("expected write failure, got %+v", res)
	}
}

func TestUc2OvPkiWsDeployDirFailure(t *testing.T) {
	uc2OvPkiWsInstallExec(t, "", true) // mkdir exits non-zero
	uc2OvPkiWsSwapWriteFile(t, nil)
	w := &WebSocketAgent{}
	res := w.deployOpenVPNPKICommand(map[string]interface{}{
		"interface_name": "tun0",
		"ca_cert":        "CACERT",
		"server_cert":    "SRVCERT",
		"server_key":     "SRVKEY",
	})
	if res.Success || !strings.Contains(res.Error, "failed to create PKI directory") {
		t.Fatalf("expected dir-create failure, got %+v", res)
	}
}
