package main

import (
	"os"
	"os/exec"
	"testing"
)

// ============================================================================
// Test helpers for cmd/agent/websocket_agent_openvpn.go coverage.
//
// All primitive vars swapped here are PROCESS-GLOBAL, so these tests MUST NOT
// use t.Parallel() and MUST restore originals via t.Cleanup.
// ============================================================================

// uc4OvpnOKCmd returns an execCommand replacement that always exits 0 and emits
// the given stdout (for .Output()/.CombinedOutput() readers).
func uc4OvpnOKCmd(out string) func(string, ...string) *exec.Cmd {
	return func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("printf", "%s", out)
	}
}

// uc4OvpnFailCmd returns an execCommand replacement that always exits non-zero.
func uc4OvpnFailCmd() func(string, ...string) *exec.Cmd {
	return func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("false")
	}
}

// uc4OvpnSwapExec swaps execCommand for the duration of the test.
func uc4OvpnSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc4OvpnSwapRead swaps readFileWithSudo for the duration of the test.
func uc4OvpnSwapRead(t *testing.T, fn func(string) ([]byte, error)) {
	t.Helper()
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = fn
}

// uc4OvpnSwapWrite swaps writeFileWithSudo for the duration of the test.
func uc4OvpnSwapWrite(t *testing.T, fn func(string, []byte, os.FileMode) error) {
	t.Helper()
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = fn
}

// ============================================================================
// Pure helpers
// ============================================================================

func TestUc4OvpnIsValidInterfaceName(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"tun0", true},
		{"ovpn_server-1", true},
		{"UPPER123", true},
		{"", false},
		{"has space", false},
		{"bad!char", false},
		{"dot.name", false},
	}
	for _, c := range cases {
		if got := isValidInterfaceName(c.name); got != c.want {
			t.Errorf("isValidInterfaceName(%q)=%v want %v", c.name, got, c.want)
		}
	}
	// Length boundary: 65 chars is invalid.
	long := make([]byte, 65)
	for i := range long {
		long[i] = 'a'
	}
	if isValidInterfaceName(string(long)) {
		t.Errorf("expected 65-char name to be invalid")
	}
}

func TestUc4OvpnGetNetworkFromCIDR(t *testing.T) {
	got, err := getNetworkFromCIDR("10.100.120.254/24")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10.100.120.0/24" {
		t.Errorf("got %q want 10.100.120.0/24", got)
	}

	if _, err := getNetworkFromCIDR(""); err == nil {
		t.Errorf("expected error for empty CIDR")
	}
	if _, err := getNetworkFromCIDR("not-a-cidr"); err == nil {
		t.Errorf("expected error for invalid CIDR")
	}
}

func TestUc4OvpnValidateRoleMode(t *testing.T) {
	// Valid server+server needs a listen port.
	if err := validateOpenVPNRoleMode("server", "server", map[string]interface{}{"listen_port": float64(1194)}); err != nil {
		t.Errorf("unexpected error for server/server with port: %v", err)
	}
	// server mode without port fails.
	if err := validateOpenVPNRoleMode("server", "server", map[string]interface{}{}); err == nil {
		t.Errorf("expected error for server mode without listen_port")
	}
	// Invalid role.
	if err := validateOpenVPNRoleMode("bogus", "server", map[string]interface{}{"port": float64(1194)}); err == nil {
		t.Errorf("expected error for invalid role")
	}
	// Invalid mode.
	if err := validateOpenVPNRoleMode("server", "bogus", map[string]interface{}{"port": float64(1194)}); err == nil {
		t.Errorf("expected error for invalid mode")
	}
	// client mode with a port set is rejected.
	if err := validateOpenVPNRoleMode("routing", "client", map[string]interface{}{"listen_port": float64(1194)}); err == nil {
		t.Errorf("expected error for client mode with listen_port")
	}
	// client mode without a port is fine, and exercises the "port" key path.
	if err := validateOpenVPNRoleMode("routing", "client", map[string]interface{}{}); err != nil {
		t.Errorf("unexpected error for routing/client: %v", err)
	}
	// hybrid with port.
	if err := validateOpenVPNRoleMode("overlay", "hybrid", map[string]interface{}{"port": float64(1194)}); err != nil {
		t.Errorf("unexpected error for overlay/hybrid: %v", err)
	}
	// overlay/server and overlay/client log branches.
	if err := validateOpenVPNRoleMode("overlay", "server", map[string]interface{}{"port": float64(1194)}); err != nil {
		t.Errorf("unexpected error for overlay/server: %v", err)
	}
	if err := validateOpenVPNRoleMode("overlay", "client", map[string]interface{}{}); err != nil {
		t.Errorf("unexpected error for overlay/client: %v", err)
	}
}

// ============================================================================
// systemd/exec-backed helpers
// ============================================================================

func TestUc4OvpnServiceRunningEnabled(t *testing.T) {
	uc4OvpnSwapExec(t, uc4OvpnOKCmd("active"))
	if !isOpenVPNServiceRunning("tun0") {
		t.Errorf("expected running=true when systemctl reports active")
	}
	if isOpenVPNServiceEnabled("tun0") {
		t.Errorf("expected enabled=false when systemctl reports 'active' not 'enabled'")
	}

	uc4OvpnSwapExec(t, uc4OvpnOKCmd("enabled"))
	if !isOpenVPNServiceEnabled("tun0") {
		t.Errorf("expected enabled=true when systemctl reports enabled")
	}

	uc4OvpnSwapExec(t, uc4OvpnOKCmd("inactive"))
	if isOpenVPNServiceRunning("tun0") {
		t.Errorf("expected running=false when systemctl reports inactive")
	}
}

func TestUc4OvpnGetServicePID(t *testing.T) {
	uc4OvpnSwapExec(t, uc4OvpnOKCmd("MainPID=12345"))
	if pid := getOpenVPNServicePID("tun0"); pid != 12345 {
		t.Errorf("got pid %d want 12345", pid)
	}

	// Malformed (no '=') -> 0.
	uc4OvpnSwapExec(t, uc4OvpnOKCmd("garbage"))
	if pid := getOpenVPNServicePID("tun0"); pid != 0 {
		t.Errorf("got pid %d want 0 for malformed output", pid)
	}

	// Non-numeric PID -> 0.
	uc4OvpnSwapExec(t, uc4OvpnOKCmd("MainPID=abc"))
	if pid := getOpenVPNServicePID("tun0"); pid != 0 {
		t.Errorf("got pid %d want 0 for non-numeric pid", pid)
	}

	// Command failure -> 0.
	uc4OvpnSwapExec(t, uc4OvpnFailCmd())
	if pid := getOpenVPNServicePID("tun0"); pid != 0 {
		t.Errorf("got pid %d want 0 on command failure", pid)
	}
}

func TestUc4OvpnStopService(t *testing.T) {
	uc4OvpnSwapExec(t, uc4OvpnOKCmd(""))
	if err := stopOpenVPNService("tun0"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	uc4OvpnSwapExec(t, uc4OvpnFailCmd())
	if err := stopOpenVPNService("tun0"); err == nil {
		t.Errorf("expected error when systemctl stop fails")
	}
}

func TestUc4OvpnStartService(t *testing.T) {
	// start succeeds and is-active reports "active" -> nil.
	uc4OvpnSwapExec(t, uc4OvpnOKCmd("active"))
	if err := startOpenVPNService("tun0"); err != nil {
		t.Errorf("unexpected error on start: %v", err)
	}

	// start command itself fails.
	uc4OvpnSwapExec(t, uc4OvpnFailCmd())
	if err := startOpenVPNService("tun0"); err == nil {
		t.Errorf("expected error when systemctl start fails")
	}
}

func TestUc4OvpnFileExistsWithSudo(t *testing.T) {
	uc4OvpnSwapExec(t, uc4OvpnOKCmd(""))
	if !fileExistsWithSudo("/etc/openvpn/whatever") {
		t.Errorf("expected true when test -f exits 0")
	}
	uc4OvpnSwapExec(t, uc4OvpnFailCmd())
	if fileExistsWithSudo("/etc/openvpn/whatever") {
		t.Errorf("expected false when test -f exits non-zero")
	}
}

// ============================================================================
// preservePKIFromExistingConfig
// ============================================================================

func TestUc4OvpnPreservePKIFromConfig(t *testing.T) {
	// readFileWithSudo returns a config with PKI directives.
	uc4OvpnSwapRead(t, func(_ string) ([]byte, error) {
		return []byte("# comment\n\nca /etc/openvpn/pki/x/ca.crt\ncert /etc/openvpn/pki/x/server.crt\nkey /etc/openvpn/pki/x/server.key\ndh /etc/openvpn/pki/x/dh.pem\ntls-auth /etc/openvpn/pki/x/ta.key\ncrl-verify /etc/openvpn/pki/x/crl.pem\n"), nil
	})
	// Fallback existence check should not be needed since config supplies all.
	uc4OvpnSwapExec(t, uc4OvpnFailCmd())

	args := map[string]interface{}{"interface_name": "tun0"}
	preservePKIFromExistingConfig("/etc/openvpn/server/tun0.conf", args)

	if args["ca_path"] != "/etc/openvpn/pki/x/ca.crt" {
		t.Errorf("ca_path not preserved: %v", args["ca_path"])
	}
	if args["server_cert_path"] != "/etc/openvpn/pki/x/server.crt" {
		t.Errorf("server_cert_path not preserved: %v", args["server_cert_path"])
	}
	if args["crl_path"] != "/etc/openvpn/pki/x/crl.pem" {
		t.Errorf("crl_path not preserved: %v", args["crl_path"])
	}
}

func TestUc4OvpnPreservePKIFallback(t *testing.T) {
	// Config read fails -> fall back to conventional paths, gated by
	// fileExistsWithSudo (execCommand test -f). Make all of them "exist".
	uc4OvpnSwapRead(t, func(_ string) ([]byte, error) {
		return nil, os.ErrNotExist
	})
	uc4OvpnSwapExec(t, uc4OvpnOKCmd(""))

	args := map[string]interface{}{"interface_name": "tun0"}
	preservePKIFromExistingConfig("/etc/openvpn/server/tun0.conf", args)

	if args["ca_path"] != "/etc/openvpn/pki/tun0/ca.crt" {
		t.Errorf("expected fallback ca_path, got %v", args["ca_path"])
	}
	if args["tls_auth_key_path"] != "/etc/openvpn/pki/tun0/ta.key" {
		t.Errorf("expected fallback ta.key, got %v", args["tls_auth_key_path"])
	}
	// The CRL cannot be read here, so crl-verify is not enabled: an
	// unusable CRL would make OpenVPN reject every client.
	if _, set := args["crl_path"]; set {
		t.Errorf("crl-verify must not be enabled for an unreadable CRL, got %v", args["crl_path"])
	}
}

// ============================================================================
// generateOpenVPNServerConfig / generateNATScripts
// ============================================================================

func TestUc4OvpnGenerateServerConfig(t *testing.T) {
	uc4OvpnSwapExec(t, uc4OvpnOKCmd(""))
	args := map[string]interface{}{
		"interface_name": "tun0",
		"server_network": "10.100.120.0/24",
		"listen_port":    float64(1194),
		"protocol":       "udp",
	}
	if err := generateOpenVPNServerConfig("/etc/openvpn/server/tun0.conf", args); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// tee (write) failure surfaces as error.
	uc4OvpnSwapExec(t, uc4OvpnFailCmd())
	if err := generateOpenVPNServerConfig("/etc/openvpn/server/tun0.conf", args); err == nil {
		t.Errorf("expected error when tee fails")
	}
}

func TestUc4OvpnGenerateNATScripts(t *testing.T) {
	uc4OvpnSwapExec(t, uc4OvpnOKCmd(""))
	if err := generateNATScripts("tun0", "10.100.120.254/24"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Invalid server network -> getNetworkFromCIDR error.
	if err := generateNATScripts("tun0", "bad"); err == nil {
		t.Errorf("expected error for invalid server network")
	}

	// mkdir failure path.
	uc4OvpnSwapExec(t, uc4OvpnFailCmd())
	if err := generateNATScripts("tun0", "10.100.120.254/24"); err == nil {
		t.Errorf("expected error when mkdir fails")
	}
}

// ============================================================================
// Command handlers (no live WebSocket: w.conn == nil short-circuits events)
// ============================================================================

func TestUc4OvpnCreateInterfaceValidation(t *testing.T) {
	w := &WebSocketAgent{}

	// Missing interface_name.
	if res := w.createOpenVPNInterfaceCommand(map[string]interface{}{}); res.Success {
		t.Errorf("expected failure for missing interface_name")
	}

	// Invalid interface name.
	if res := w.createOpenVPNInterfaceCommand(map[string]interface{}{"interface_name": "bad name!"}); res.Success {
		t.Errorf("expected failure for invalid interface name")
	}

	// Invalid role/mode combination (bogus role) — reached after name is valid.
	res := w.createOpenVPNInterfaceCommand(map[string]interface{}{
		"interface_name": "tun0",
		"interface_role": "bogus",
	})
	if res.Success {
		t.Errorf("expected failure for invalid role/mode")
	}
}

func TestUc4OvpnCreateInterfaceUseExistingCAMissing(t *testing.T) {
	uc4OvpnSwapExec(t, uc4OvpnOKCmd(""))
	w := &WebSocketAgent{}
	res := w.createOpenVPNInterfaceCommand(map[string]interface{}{
		"interface_name":  "tun0",
		"interface_role":  "server",
		"interface_mode":  "server",
		"listen_port":     float64(1194),
		"use_existing_ca": true,
	})
	// Existing CA path does not exist on the test host -> failure.
	if res.Success {
		t.Errorf("expected failure when existing CA is not present")
	}
}

func TestUc4OvpnUpdateInterface(t *testing.T) {
	// Missing name.
	w := &WebSocketAgent{}
	if res := w.updateOpenVPNInterfaceCommand(map[string]interface{}{}); res.Success {
		t.Errorf("expected failure for missing interface_name")
	}

	// Happy path: config read for PKI preservation, service reported inactive
	// (so no start/stop), config regenerated via tee.
	uc4OvpnSwapExec(t, uc4OvpnOKCmd("inactive"))
	uc4OvpnSwapRead(t, func(_ string) ([]byte, error) {
		return []byte("ca /etc/openvpn/pki/tun0/ca.crt\n"), nil
	})
	res := w.updateOpenVPNInterfaceCommand(map[string]interface{}{
		"interface_name": "tun0",
		"server_network": "10.100.120.0/24",
		"listen_port":    float64(1194),
	})
	if !res.Success {
		t.Errorf("expected success, got error: %s", res.Error)
	}
}

func TestUc4OvpnUpdateInterfaceTLSCryptV2(t *testing.T) {
	uc4OvpnSwapExec(t, uc4OvpnOKCmd("inactive"))
	uc4OvpnSwapRead(t, func(_ string) ([]byte, error) { return []byte(""), nil })

	// writeFileWithSudo failure while writing the TLS-Crypt-v2 key surfaces.
	uc4OvpnSwapWrite(t, func(_ string, _ []byte, _ os.FileMode) error { return os.ErrPermission })
	w := &WebSocketAgent{}
	res := w.updateOpenVPNInterfaceCommand(map[string]interface{}{
		"interface_name":          "tun0",
		"tls_mode":                "tls-crypt-v2",
		"tls_crypt_v2_server_key": "SECRETKEY",
	})
	if res.Success {
		t.Errorf("expected failure when TLS-Crypt-v2 key write fails")
	}
}

func TestUc4OvpnDeleteInterface(t *testing.T) {
	w := &WebSocketAgent{}
	if res := w.deleteOpenVPNInterfaceCommand(map[string]interface{}{}); res.Success {
		t.Errorf("expected failure for missing interface_name")
	}

	// is-active reports inactive -> no stop attempt; disable/rm/rm all succeed.
	uc4OvpnSwapExec(t, uc4OvpnOKCmd("inactive"))
	res := w.deleteOpenVPNInterfaceCommand(map[string]interface{}{"interface_name": "tun0"})
	if !res.Success {
		t.Errorf("expected success, got error: %s", res.Error)
	}
}

func TestUc4OvpnStopInterface(t *testing.T) {
	w := &WebSocketAgent{}
	if res := w.stopOpenVPNInterfaceCommand(map[string]interface{}{}); res.Success {
		t.Errorf("expected failure for missing interface_name")
	}

	uc4OvpnSwapExec(t, uc4OvpnOKCmd(""))
	res := w.stopOpenVPNInterfaceCommand(map[string]interface{}{"interface_name": "tun0"})
	if !res.Success {
		t.Errorf("expected success, got error: %s", res.Error)
	}

	uc4OvpnSwapExec(t, uc4OvpnFailCmd())
	if res := w.stopOpenVPNInterfaceCommand(map[string]interface{}{"interface_name": "tun0"}); res.Success {
		t.Errorf("expected failure when stop fails")
	}
}

func TestUc4OvpnReloadInterface(t *testing.T) {
	w := &WebSocketAgent{}
	if res := w.reloadOpenVPNInterfaceCommand(map[string]interface{}{}); res.Success {
		t.Errorf("expected failure for missing interface_name")
	}

	// systemctl reload succeeds.
	uc4OvpnSwapExec(t, uc4OvpnOKCmd(""))
	res := w.reloadOpenVPNInterfaceCommand(map[string]interface{}{"interface_name": "tun0"})
	if !res.Success {
		t.Errorf("expected success, got error: %s", res.Error)
	}

	// systemctl reload fails and PID lookup returns 0 -> failure.
	uc4OvpnSwapExec(t, uc4OvpnFailCmd())
	if res := w.reloadOpenVPNInterfaceCommand(map[string]interface{}{"interface_name": "tun0"}); res.Success {
		t.Errorf("expected failure when reload fails and no PID")
	}
}

func TestUc4OvpnGetStatus(t *testing.T) {
	w := &WebSocketAgent{}
	if res := w.getOpenVPNStatusCommand(map[string]interface{}{}); res.Success {
		t.Errorf("expected failure for missing interface_name")
	}

	uc4OvpnSwapExec(t, uc4OvpnOKCmd("inactive"))
	res := w.getOpenVPNStatusCommand(map[string]interface{}{"interface_name": "tun0"})
	if !res.Success {
		t.Errorf("expected success, got error: %s", res.Error)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("unexpected result type %T", res.Result)
	}
	if m["status"] != "inactive" {
		t.Errorf("expected inactive status, got %v", m["status"])
	}
}

func TestUc4OvpnSetAutostart(t *testing.T) {
	w := &WebSocketAgent{}

	// Missing interface_name.
	if res := w.setOpenVPNAutostartCommand(map[string]interface{}{}); res.Success {
		t.Errorf("expected failure for missing interface_name")
	}

	// Missing autostart boolean.
	if res := w.setOpenVPNAutostartCommand(map[string]interface{}{"interface_name": "tun0"}); res.Success {
		t.Errorf("expected failure for missing autostart bool")
	}

	// systemctl enable fails (CombinedOutput non-zero).
	uc4OvpnSwapExec(t, uc4OvpnFailCmd())
	if res := w.setOpenVPNAutostartCommand(map[string]interface{}{
		"interface_name": "tun0",
		"autostart":      true,
	}); res.Success {
		t.Errorf("expected failure when systemctl enable fails")
	}

	// enable succeeds and verification reports "enabled" -> success.
	uc4OvpnSwapExec(t, uc4OvpnOKCmd("enabled"))
	res := w.setOpenVPNAutostartCommand(map[string]interface{}{
		"interface_name": "tun0",
		"autostart":      true,
	})
	if !res.Success {
		t.Errorf("expected success, got error: %s", res.Error)
	}
}

func TestUc4OvpnGetPKIDataMissingDir(t *testing.T) {
	w := &WebSocketAgent{}
	if res := w.getOpenVPNPKIDataCommand(map[string]interface{}{}); res.Success {
		t.Errorf("expected failure for missing interface_name")
	}

	// PKI directory does not exist on the test host -> failure.
	res := w.getOpenVPNPKIDataCommand(map[string]interface{}{"interface_name": "uc4ovpn-nonexistent-xyz"})
	if res.Success {
		t.Errorf("expected failure when PKI directory is absent")
	}
}
