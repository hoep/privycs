package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// ============================================================================
// Test helpers (all prefixed Uc6OvpnClient to avoid collisions with the many
// other *_ultracov_test.go files in package main).
// ============================================================================

// uc6OvpnClientOKCmd returns a *exec.Cmd that exits 0 and emits stdout.
func uc6OvpnClientOKCmd(stdout string) *exec.Cmd {
	return exec.Command("printf", "%s", stdout)
}

// uc6OvpnClientFailCmd returns a *exec.Cmd that exits non-zero.
func uc6OvpnClientFailCmd() *exec.Cmd {
	return exec.Command("false")
}

// uc6OvpnClientSwapExec swaps the package-level execCommand var for the test.
func uc6OvpnClientSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc6OvpnClientSwapReadFile swaps readFileWithSudo for the test.
func uc6OvpnClientSwapReadFile(t *testing.T, fn func(path string) ([]byte, error)) {
	t.Helper()
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = fn
}

// uc6OvpnClientGenCA generates a real self-signed CA (cert + key PEM) using the
// system openssl binary directly (NOT via the swappable vars). It is used to
// exercise the full success path of generateOpenVPNClientCertCommand, which
// signs a freshly generated client CSR against the supplied CA.
func uc6OvpnClientGenCA(t *testing.T) (caCert string, caKey string) {
	t.Helper()
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "ca.key")
	certPath := filepath.Join(dir, "ca.crt")

	if out, err := exec.Command("openssl", "genrsa", "-out", keyPath, "2048").CombinedOutput(); err != nil {
		t.Skipf("openssl genrsa unavailable: %v (%s)", err, out)
	}
	if out, err := exec.Command("openssl", "req", "-new", "-x509", "-key", keyPath,
		"-out", certPath, "-days", "3650", "-subj", "/CN=Uc6OvpnClientTestCA").CombinedOutput(); err != nil {
		t.Skipf("openssl req unavailable: %v (%s)", err, out)
	}

	certBytes, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatalf("read ca cert: %v", err)
	}
	keyBytes, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read ca key: %v", err)
	}
	return string(certBytes), string(keyBytes)
}

// ============================================================================
// Pure validators / formatters (no mocking).
// ============================================================================

func TestUc6OvpnClientValidateIPAddress(t *testing.T) {
	cases := []struct {
		ip      string
		wantErr bool
	}{
		{"10.0.0.1", false},
		{"192.168.1.254", false},
		{"fd47:42:42::2", false},
		{"::1", false},
		{"not-an-ip", true},
		{"", true},
		{"10.0.0.1\n", true},       // newline
		{"10.0.0.1\"; evil", true}, // quote + injection
		{"10.0.0.1\\rm -rf", true}, // backslash
		{"256.256.256.256", true},  // out of range
	}
	for _, c := range cases {
		err := validateIPAddress(c.ip)
		if (err != nil) != c.wantErr {
			t.Errorf("validateIPAddress(%q) err=%v wantErr=%v", c.ip, err, c.wantErr)
		}
	}
}

func TestUc6OvpnClientValidateCIDROrRoute(t *testing.T) {
	cases := []struct {
		route   string
		wantErr bool
	}{
		{"10.0.0.0/8", false},          // CIDR v4
		{"fd00::/64", false},           // CIDR v6
		{"2001:db8::1", false},         // bare v6 with colon
		{"10.0.0.0 255.0.0.0", false},  // OpenVPN dotted format
		{"10.0.0.0/33", true},          // invalid CIDR
		{"10.0.0.0 255.0.0.999", true}, // invalid netmask component
		{"nonsense", true},             // not an IP
		{"10.0.0.0\ninject", true},     // unsafe char
		{"::gg", true},                 // invalid v6
	}
	for _, c := range cases {
		err := validateCIDROrRoute(c.route)
		if (err != nil) != c.wantErr {
			t.Errorf("validateCIDROrRoute(%q) err=%v wantErr=%v", c.route, err, c.wantErr)
		}
	}
}

func TestUc6OvpnClientValidateClientName(t *testing.T) {
	longName := strings.Repeat("a", 65)
	cases := []struct {
		name    string
		wantErr bool
	}{
		{"client1", false},
		{"my-client_01@host.local", false},
		{"", true},
		{longName, true},        // too long
		{"bad name", true},      // space not allowed
		{"../etc/passwd", true}, // path traversal chars
		{"good..bad", true},     // contains ".."
		{"-startdash", true},    // must start alnum
		{"ok.name", false},
	}
	for _, c := range cases {
		err := validateClientName(c.name)
		if (err != nil) != c.wantErr {
			t.Errorf("validateClientName(%q) err=%v wantErr=%v", c.name, err, c.wantErr)
		}
	}
}

func TestUc6OvpnClientCidrToOpenVPNRoute(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"10.0.0.0/8", "10.0.0.0 255.0.0.0"},
		{"192.168.1.0/24", "192.168.1.0 255.255.255.0"},
		{"10.0.0.0 255.0.0.0", "10.0.0.0 255.0.0.0"}, // already dotted -> unchanged
		{"garbage", "garbage"},                       // unparseable -> as-is
	}
	for _, c := range cases {
		if got := cidrToOpenVPNRoute(c.in); got != c.want {
			t.Errorf("cidrToOpenVPNRoute(%q)=%q want %q", c.in, got, c.want)
		}
	}
}

func TestUc6OvpnClientRoutePrefixLength(t *testing.T) {
	cases := []struct {
		route string
		want  int
	}{
		{"10.0.0.0/8", 8},
		{"192.168.1.0/24", 24},
		{"fd00::/64", 64},
		{"10.0.0.0 255.0.0.0", 8},
		{"10.0.0.0 255.255.255.0", 24},
		{"", -1},
		{"10.0.0.0/99", -1},         // invalid CIDR
		{"10.0.0.0 not-a-mask", -1}, // invalid mask
		{"10.0.0.0 fd00::", -1},     // v6 mask has no To4
		{"10.0.0.0", -1},            // single field, no mask
	}
	for _, c := range cases {
		if got := routePrefixLength(c.route); got != c.want {
			t.Errorf("routePrefixLength(%q)=%d want %d", c.route, got, c.want)
		}
	}
}

// ============================================================================
// generateOpenVPNClientCertCommand
// ============================================================================

func TestUc6OvpnClientGenerateCertMissingNames(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.generateOpenVPNClientCertCommand(map[string]interface{}{})
	if res.Success || !strings.Contains(res.Error, "required") {
		t.Fatalf("expected required-name error, got %+v", res)
	}
}

func TestUc6OvpnClientGenerateCertMissingCA(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.generateOpenVPNClientCertCommand(map[string]interface{}{
		"client_name":    "client1",
		"interface_name": "tun0",
	})
	if res.Success || !strings.Contains(res.Error, "ca_cert and ca_key") {
		t.Fatalf("expected ca error, got %+v", res)
	}
}

func TestUc6OvpnClientGenerateCertSuccess(t *testing.T) {
	caCert, caKey := uc6OvpnClientGenCA(t)
	w := &WebSocketAgent{}
	res := w.generateOpenVPNClientCertCommand(map[string]interface{}{
		"client_name":    "client-success",
		"interface_name": "tun0",
		"ca_cert":        caCert,
		"ca_key":         caKey,
		"ca_id":          float64(7),
		"days_valid":     float64(90),
	})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("result not a map: %T", res.Result)
	}
	if m["serial_number"] == "" || m["fingerprint"] == "" {
		t.Errorf("missing serial/fingerprint: %+v", m)
	}
	if m["ca_id"].(int) != 7 {
		t.Errorf("ca_id not propagated: %v", m["ca_id"])
	}
	if !strings.Contains(m["certificate_pem"].(string), "BEGIN CERTIFICATE") {
		t.Errorf("certificate_pem malformed")
	}
}

func TestUc6OvpnClientGenerateCertTLSCryptV2MissingKey(t *testing.T) {
	caCert, caKey := uc6OvpnClientGenCA(t)
	w := &WebSocketAgent{}
	res := w.generateOpenVPNClientCertCommand(map[string]interface{}{
		"client_name":    "client-tcv2",
		"interface_name": "tun0",
		"ca_cert":        caCert,
		"ca_key":         caKey,
		"tls_mode":       "tls-crypt-v2",
		// tls_crypt_v2_server_key intentionally omitted
	})
	if res.Success || !strings.Contains(res.Error, "tls_crypt_v2_server_key is required") {
		t.Fatalf("expected tls-crypt-v2 key required error, got %+v", res)
	}
}

func TestUc6OvpnClientGenerateCertTLSCryptV2Success(t *testing.T) {
	caCert, caKey := uc6OvpnClientGenCA(t)
	// The tls-crypt-v2 derivation shells out via execCommand("openvpn"...) and
	// reads the result via readFileWithSudo — swap both so no real openvpn is
	// needed. The cert generation itself still uses real openssl via
	// execCommandWithoutSudo (left unswapped).
	uc6OvpnClientSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc6OvpnClientOKCmd("")
	})
	uc6OvpnClientSwapReadFile(t, func(path string) ([]byte, error) {
		return []byte("derived-client-key"), nil
	})
	w := &WebSocketAgent{}
	res := w.generateOpenVPNClientCertCommand(map[string]interface{}{
		"client_name":             "client-tcv2-ok",
		"interface_name":          "tun0",
		"ca_cert":                 caCert,
		"ca_key":                  caKey,
		"tls_mode":                "tls-crypt-v2",
		"tls_crypt_v2_server_key": "server-key-material",
	})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := res.Result.(map[string]interface{})
	if m["tls_crypt_v2_client_key"].(string) != "derived-client-key" {
		t.Errorf("client key not set: %v", m["tls_crypt_v2_client_key"])
	}
}

// ============================================================================
// regenerateOpenVPNClientCertCommand
// ============================================================================

func TestUc6OvpnClientRegenerateMissingFields(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.regenerateOpenVPNClientCertCommand(map[string]interface{}{
		"interface_name": "tun0",
		"client_name":    "c1",
		// missing ca_cert/ca_key
	})
	if res.Success || !strings.Contains(res.Error, "required") {
		t.Fatalf("expected required error, got %+v", res)
	}
}

func TestUc6OvpnClientRegenerateSuccess(t *testing.T) {
	caCert, caKey := uc6OvpnClientGenCA(t)
	w := &WebSocketAgent{}
	res := w.regenerateOpenVPNClientCertCommand(map[string]interface{}{
		"interface_name": "tun0",
		"client_name":    "regen-client",
		"ca_cert":        caCert,
		"ca_key":         caKey,
		"validity_days":  float64(365),
	})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
}

// ============================================================================
// revokeOpenVPNClientCommand
// ============================================================================

func TestUc6OvpnClientRevokeMissingFields(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.revokeOpenVPNClientCommand(map[string]interface{}{
		"client_name": "c1",
		// certificate_pem / ca_cert / ca_key missing
	})
	if res.Success || !strings.Contains(res.Error, "required") {
		t.Fatalf("expected required error, got %+v", res)
	}
}

func TestUc6OvpnClientRevokeSuccess(t *testing.T) {
	// Swap execCommand so the "openssl ca ... -gencrl -out <crlPath>" invocation
	// actually creates the CRL file (function then reads it with os.ReadFile).
	// The first "revoke" invocation's error is ignored by the code, so any exit
	// code is fine there. We honour the "-out" arg to write the file.
	uc6OvpnClientSwapExec(t, func(name string, args ...string) *exec.Cmd {
		for i := 0; i < len(args)-1; i++ {
			if args[i] == "-out" {
				outPath := args[i+1]
				return exec.Command("sh", "-c", "printf '%s' 'CRLDATA' > "+outPath)
			}
		}
		return uc6OvpnClientOKCmd("")
	})
	w := &WebSocketAgent{}
	res := w.revokeOpenVPNClientCommand(map[string]interface{}{
		"client_name":     "revoke-client",
		"certificate_pem": "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n",
		"ca_cert":         "ca-cert-pem",
		"ca_key":          "ca-key-pem",
	})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := res.Result.(map[string]interface{})
	if m["crl_pem"].(string) != "CRLDATA" {
		t.Errorf("crl_pem=%q want CRLDATA", m["crl_pem"])
	}
}

func TestUc6OvpnClientRevokeCRLReadFailure(t *testing.T) {
	// gencrl "succeeds" but writes nothing -> os.ReadFile(crlPath) fails.
	uc6OvpnClientSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc6OvpnClientOKCmd("")
	})
	w := &WebSocketAgent{}
	res := w.revokeOpenVPNClientCommand(map[string]interface{}{
		"client_name":     "revoke-client2",
		"certificate_pem": "pem",
		"ca_cert":         "ca",
		"ca_key":          "key",
	})
	if res.Success || !strings.Contains(res.Error, "failed to read CRL") {
		t.Fatalf("expected CRL read failure, got %+v", res)
	}
}

func TestUc6OvpnClientRevokeGenCRLFailure(t *testing.T) {
	// gencrl invocation fails -> "failed to generate CRL".
	uc6OvpnClientSwapExec(t, func(name string, args ...string) *exec.Cmd {
		for _, a := range args {
			if a == "-gencrl" {
				return uc6OvpnClientFailCmd()
			}
		}
		return uc6OvpnClientOKCmd("")
	})
	w := &WebSocketAgent{}
	res := w.revokeOpenVPNClientCommand(map[string]interface{}{
		"client_name":     "revoke-client3",
		"certificate_pem": "pem",
		"ca_cert":         "ca",
		"ca_key":          "key",
	})
	if res.Success || !strings.Contains(res.Error, "failed to generate CRL") {
		t.Fatalf("expected gencrl failure, got %+v", res)
	}
}

// ============================================================================
// disconnectOpenVPNClientCommand
// ============================================================================

func TestUc6OvpnClientDisconnectMissingFields(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.disconnectOpenVPNClientCommand(map[string]interface{}{
		"interface_name": "tun0",
		// common_name missing
	})
	if res.Success || !strings.Contains(res.Error, "required") {
		t.Fatalf("expected required error, got %+v", res)
	}
}

func TestUc6OvpnClientDisconnectInvalidCommonName(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.disconnectOpenVPNClientCommand(map[string]interface{}{
		"interface_name": "tun0",
		"common_name":    "bad name; rm -rf /",
	})
	if res.Success || !strings.Contains(res.Error, "invalid common name") {
		t.Fatalf("expected invalid common name error, got %+v", res)
	}
}

// uc6OvpnServerConf makes the interface's server config name the given
// management port, the only place the port is known from.
func uc6OvpnServerConf(t *testing.T, port int) {
	t.Helper()
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = func(path string) ([]byte, error) {
		if path != "/etc/openvpn/server/ovn1.conf" {
			t.Errorf("read %s", path)
		}
		return []byte(fmt.Sprintf("dev tun\nmanagement 127.0.0.1 %d\n", port)), nil
	}
}

// uc6OvpnManagement answers one kill command exactly as OpenVPN does: a
// greeting, then a single SUCCESS or ERROR line and no END.
func uc6OvpnManagement(t *testing.T, answer string) (port int, got <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	ch := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = conn.Write([]byte(">INFO:OpenVPN Management Interface Version 5\r\n"))
		buf := make([]byte, 256)
		n, _ := conn.Read(buf)
		ch <- strings.TrimSpace(string(buf[:n]))
		_, _ = conn.Write([]byte(answer + "\r\n"))
		_, _ = conn.Read(buf)
	}()
	return ln.Addr().(*net.TCPAddr).Port, ch
}

func TestUc6OvpnClientDisconnectDialFailure(t *testing.T) {
	uc6OvpnServerConf(t, 1) // nothing listens there
	res := (&WebSocketAgent{}).disconnectOpenVPNClientCommand(map[string]interface{}{
		"interface_name": "ovn1", "common_name": "validclient",
	})
	if res.Success || !strings.Contains(res.Error, "unreachable") {
		t.Fatalf("expected dial failure, got %+v", res)
	}
}

func TestUc6OvpnClientDisconnect_RealAnswers(t *testing.T) {
	for _, tc := range []struct {
		name, answer string
		key          string
		success      bool
	}{
		{"killed", "SUCCESS: common name 'validclient' found, 1 client(s) killed", "common_name", true},
		{"name given as client_name", "SUCCESS: common name 'validclient' found, 1 client(s) killed", "client_name", true},
		{"not connected is the wanted state", "ERROR: common name 'validclient' not found", "common_name", true},
		{"refused", "ERROR: command failed", "common_name", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			port, got := uc6OvpnManagement(t, tc.answer)
			uc6OvpnServerConf(t, port)
			res := (&WebSocketAgent{}).disconnectOpenVPNClientCommand(map[string]interface{}{
				"interface_name": "ovn1", tc.key: "validclient",
			})
			if res.Success != tc.success {
				t.Fatalf("success = %v, want %v: %+v", res.Success, tc.success, res)
			}
			if cmd := <-got; cmd != "kill validclient" {
				t.Errorf("server got %q", cmd)
			}
		})
	}
}

// ============================================================================
// deleteOpenVPNClientCommand
// ============================================================================

func TestUc6OvpnClientDeleteInvalidInterface(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.deleteOpenVPNClientCommand(map[string]interface{}{
		"interface_name": "../etc",
		"client_name":    "c1",
	})
	if res.Success || !strings.Contains(res.Error, "invalid interface name") {
		t.Fatalf("expected invalid interface error, got %+v", res)
	}
}

func TestUc6OvpnClientDeleteInvalidClient(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.deleteOpenVPNClientCommand(map[string]interface{}{
		"interface_name": "tun0",
		"client_name":    "bad/name",
	})
	if res.Success || !strings.Contains(res.Error, "invalid client name") {
		t.Fatalf("expected invalid client error, got %+v", res)
	}
}

func TestUc6OvpnClientDeleteSuccess(t *testing.T) {
	// All removals go through execCommand("rm", ...) -> mock as successful.
	uc6OvpnClientSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc6OvpnClientOKCmd("")
	})
	w := &WebSocketAgent{}
	res := w.deleteOpenVPNClientCommand(map[string]interface{}{
		"interface_name": "tun0",
		"client_name":    "delete-me",
	})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := res.Result.(map[string]interface{})
	if m["client_name"].(string) != "delete-me" {
		t.Errorf("client_name mismatch: %v", m["client_name"])
	}
	if _, ok := m["deleted_at"]; !ok {
		t.Errorf("deleted_at missing")
	}
}

func TestUc6OvpnClientDeleteSuccessWithRmErrors(t *testing.T) {
	// Even when the underlying rm fails, the handler logs warnings but still
	// reports overall success (best-effort cleanup).
	uc6OvpnClientSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc6OvpnClientFailCmd()
	})
	w := &WebSocketAgent{}
	res := w.deleteOpenVPNClientCommand(map[string]interface{}{
		"interface_name": "tun0",
		"client_name":    "delete-me2",
	})
	if !res.Success {
		t.Fatalf("expected success despite rm errors, got %+v", res)
	}
}

// ============================================================================
// updateOpenVPNCRLCommand
// ============================================================================

func TestUc6OvpnClientUpdateCRLMissingFields(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.updateOpenVPNCRLCommand(map[string]interface{}{
		"interface_name": "tun0",
		// crl_pem missing
	})
	if res.Success || !strings.Contains(res.Error, "required") {
		t.Fatalf("expected required error, got %+v", res)
	}
}

func TestUc6OvpnClientUpdateCRLSuccess(t *testing.T) {
	// mkdir/mv/chmod all go through execCommand -> mock success. os.CreateTemp
	// runs for real in the system temp dir.
	uc6OvpnClientSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "openssl" {
			return uc6OvpnClientOKCmd("verify OK") // signed by the server's CA
		}
		return uc6OvpnClientOKCmd("")
	})
	w := &WebSocketAgent{}
	res := w.updateOpenVPNCRLCommand(map[string]interface{}{
		"interface_name": "tun0",
		"crl_pem":        "-----BEGIN X509 CRL-----\nMIIB\n-----END X509 CRL-----\n",
	})
	if !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	m := res.Result.(map[string]interface{})
	if !strings.Contains(m["crl_path"].(string), "crl.pem") {
		t.Errorf("crl_path unexpected: %v", m["crl_path"])
	}
}

// A CRL the server's CA did not sign is not installed: with crl-verify,
// OpenVPN would reject every client. Nothing is moved into place.
func TestUc6OvpnClientUpdateCRLWrongCARefused(t *testing.T) {
	moved := false
	uc6OvpnClientSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch name {
		case "openssl":
			return exec.Command("sh", "-c", "echo 'Error getting CRL issuer certificate' >&2; exit 1")
		case "mv":
			moved = true
		}
		return uc6OvpnClientOKCmd("")
	})
	w := &WebSocketAgent{}
	res := w.updateOpenVPNCRLCommand(map[string]interface{}{
		"interface_name": "tun0",
		"crl_pem":        "-----BEGIN X509 CRL-----\nMIIB\n-----END X509 CRL-----\n",
	})
	if res.Success || !strings.Contains(res.Error, "not signed by the CA this server trusts") {
		t.Fatalf("want refusal, got %+v", res)
	}
	if moved {
		t.Fatal("a CRL with the wrong signature must not be moved into place")
	}
}

func TestUc6OvpnClientUpdateCRLMkdirFailure(t *testing.T) {
	// mkdir invocation fails -> "failed to create CRL directory".
	uc6OvpnClientSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "mkdir" {
			return uc6OvpnClientFailCmd()
		}
		return uc6OvpnClientOKCmd("")
	})
	w := &WebSocketAgent{}
	res := w.updateOpenVPNCRLCommand(map[string]interface{}{
		"interface_name": "tun0",
		"crl_pem":        "-----BEGIN X509 CRL-----\nMIIB\n-----END X509 CRL-----\n",
	})
	if res.Success || !strings.Contains(res.Error, "failed to create CRL directory") {
		t.Fatalf("expected mkdir failure, got %+v", res)
	}
}

func TestUc6OvpnClientUpdateCRLMoveFailure(t *testing.T) {
	// mv invocation fails -> "failed to install CRL".
	uc6OvpnClientSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "mv" {
			return uc6OvpnClientFailCmd()
		}
		if name == "openssl" {
			return uc6OvpnClientOKCmd("verify OK")
		}
		return uc6OvpnClientOKCmd("")
	})
	w := &WebSocketAgent{}
	res := w.updateOpenVPNCRLCommand(map[string]interface{}{
		"interface_name": "tun0",
		"crl_pem":        "-----BEGIN X509 CRL-----\nMIIB\n-----END X509 CRL-----\n",
	})
	if res.Success || !strings.Contains(res.Error, "failed to install CRL") {
		t.Fatalf("expected mv failure, got %+v", res)
	}
}

// ============================================================================
// updateOpenVPNClientCCDCommand — reachable branches without root:
// input validation and the (deterministic) mkdir-permission failure into the
// const /etc/openvpn/server path for a non-existent interface subdir.
// ============================================================================

func TestUc6OvpnClientUpdateCCDMissingFields(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.updateOpenVPNClientCCDCommand(map[string]interface{}{
		"client_name": "c1",
		// interface_name missing
	})
	if res.Success || !strings.Contains(res.Error, "required") {
		t.Fatalf("expected required error, got %+v", res)
	}
}

func TestUc6OvpnClientUpdateCCDMkdirDenied(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: /etc/openvpn/server mkdir would succeed")
	}
	// Being non-root is not sufficient: some runners hand out a writable
	// /etc/openvpn, and then the mkdir this test expects to fail succeeds and the
	// assertion below reports a false negative. Probe first and skip unless the
	// directory really is out of reach.
	probe := "/etc/openvpn/uc6ovpnclient-writability-probe"
	if err := os.MkdirAll(probe, 0o755); err == nil {
		_ = os.Remove(probe)
		t.Skip("/etc/openvpn is writable here: the permission-denied path cannot be exercised")
	}
	// Unique interface name so the subdir does not already exist; MkdirAll into
	// the root-owned const dir then fails with permission denied.
	w := &WebSocketAgent{}
	res := w.updateOpenVPNClientCCDCommand(map[string]interface{}{
		"client_name":    "ccd-client",
		"interface_name": "uc6ovpnclienttestifacexyz",
	})
	if res.Success || !strings.Contains(res.Error, "ccd directory") {
		t.Fatalf("expected ccd directory error, got %+v", res)
	}
}
