package main

import (
	"encoding/base64"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/websocket_agent_overlay.go
// Every top-level identifier is prefixed "Uc8WsOverlay" to avoid collisions
// with the many other *_ultracov_test.go files in package main.
//
// Process-global var swaps (execCommand, readFileWithSudo) mean these tests
// MUST NOT run in parallel and MUST restore via t.Cleanup.
// ============================================================================

// Uc8WsOverlayFakeExec builds a swap for execCommand that returns a real
// short-lived process. ok=true -> exit 0 with the given stdout; ok=false ->
// exit non-zero.
func Uc8WsOverlayFakeExec(ok bool, stdout string) func(string, ...string) *exec.Cmd {
	return func(_ string, _ ...string) *exec.Cmd {
		if ok {
			return exec.Command("printf", "%s", stdout)
		}
		return exec.Command("false")
	}
}

func TestUc8WsOverlayParseOverlayConfigArgs(t *testing.T) {
	w := &WebSocketAgent{}

	valid := map[string]interface{}{
		"interface_name":     "wgexit0",
		"interface_config":   map[string]interface{}{"address": "10.0.0.2/32"},
		"providers":          []interface{}{map[string]interface{}{"provider_id": "p1"}},
		"active_provider_id": "p1",
	}
	name, cfg, provs, active, err := w.parseOverlayConfigArgs(valid)
	if err != nil {
		t.Fatalf("valid args returned error: %v", err)
	}
	if name != "wgexit0" || cfg == nil || len(provs) != 1 || active != "p1" {
		t.Fatalf("unexpected parse result: name=%q cfg=%v provs=%d active=%q", name, cfg, len(provs), active)
	}

	// Missing interface_name
	if _, _, _, _, err := w.parseOverlayConfigArgs(map[string]interface{}{}); err == nil {
		t.Error("expected error for missing interface_name")
	}
	// Missing interface_config
	if _, _, _, _, err := w.parseOverlayConfigArgs(map[string]interface{}{
		"interface_name": "wg0",
	}); err == nil {
		t.Error("expected error for missing interface_config")
	}
	// Missing providers
	if _, _, _, _, err := w.parseOverlayConfigArgs(map[string]interface{}{
		"interface_name":   "wg0",
		"interface_config": map[string]interface{}{},
	}); err == nil {
		t.Error("expected error for missing providers")
	}
	// providers present, active_provider_id absent -> ok, empty active
	_, _, _, active2, err := w.parseOverlayConfigArgs(map[string]interface{}{
		"interface_name":   "wg0",
		"interface_config": map[string]interface{}{},
		"providers":        []interface{}{},
	})
	if err != nil || active2 != "" {
		t.Errorf("expected no error and empty active, got err=%v active=%q", err, active2)
	}
}

func TestUc8WsOverlayParseSwitchEndpointArgs(t *testing.T) {
	w := &WebSocketAgent{}

	valid := map[string]interface{}{
		"interface_name": "wgexit0",
		"provider_id":    "p2",
		"provider":       map[string]interface{}{"public_key": "abc"},
	}
	name, pid, prov, err := w.parseSwitchEndpointArgs(valid)
	if err != nil {
		t.Fatalf("valid args returned error: %v", err)
	}
	if name != "wgexit0" || pid != "p2" || prov == nil {
		t.Fatalf("unexpected result name=%q pid=%q prov=%v", name, pid, prov)
	}

	if _, _, _, err := w.parseSwitchEndpointArgs(map[string]interface{}{}); err == nil {
		t.Error("expected error for missing interface_name")
	}
	if _, _, _, err := w.parseSwitchEndpointArgs(map[string]interface{}{
		"interface_name": "wg0",
	}); err == nil {
		t.Error("expected error for missing provider_id")
	}
	if _, _, _, err := w.parseSwitchEndpointArgs(map[string]interface{}{
		"interface_name": "wg0",
		"provider_id":    "p2",
	}); err == nil {
		t.Error("expected error for missing provider")
	}
}

func TestUc8WsOverlayGetOrGeneratePrivateKey(t *testing.T) {
	w := &WebSocketAgent{}

	// Provided key is returned verbatim.
	got, err := w.getOrGeneratePrivateKey(map[string]interface{}{"private_key": "PROVIDED"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "PROVIDED" {
		t.Errorf("expected PROVIDED, got %q", got)
	}

	// Generated key: base64 that decodes to 32 bytes.
	gen, err := w.getOrGeneratePrivateKey(map[string]interface{}{})
	if err != nil {
		t.Fatalf("unexpected error generating key: %v", err)
	}
	raw, err := base64.StdEncoding.DecodeString(gen)
	if err != nil {
		t.Fatalf("generated key is not valid base64: %v", err)
	}
	if len(raw) != 32 {
		t.Errorf("expected 32-byte key, got %d bytes", len(raw))
	}

	// Empty-string provided key falls through to generation.
	gen2, err := w.getOrGeneratePrivateKey(map[string]interface{}{"private_key": ""})
	if err != nil || gen2 == "" {
		t.Errorf("expected generated key for empty provided key, got %q err=%v", gen2, err)
	}
}

func TestUc8WsOverlayGenerateInterfaceSection(t *testing.T) {
	w := &WebSocketAgent{}
	var sb strings.Builder
	cfg := map[string]interface{}{
		"private_key": "KEY",
		"address":     "10.0.0.2/32",
		"dns":         "1.1.1.1",
		"mtu":         float64(1420),
	}
	if err := w.generateInterfaceSection(&sb, cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := sb.String()
	for _, want := range []string{
		"[Interface]",
		"PrivateKey = KEY",
		"Address = 10.0.0.2/32",
		"DNS = 1.1.1.1",
		"MTU = 1420",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("interface section missing %q in:\n%s", want, out)
		}
	}

	// Minimal config: only generated key, no optional fields.
	var sb2 strings.Builder
	if err := w.generateInterfaceSection(&sb2, map[string]interface{}{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out2 := sb2.String()
	if !strings.Contains(out2, "PrivateKey = ") {
		t.Errorf("expected generated PrivateKey line, got:\n%s", out2)
	}
	if strings.Contains(out2, "Address =") || strings.Contains(out2, "DNS =") || strings.Contains(out2, "MTU =") {
		t.Errorf("did not expect optional fields, got:\n%s", out2)
	}
}

func TestUc8WsOverlayGenerateOverlayConfig(t *testing.T) {
	w := &WebSocketAgent{}
	ifaceCfg := map[string]interface{}{"private_key": "KEY", "address": "10.0.0.2/32"}
	providers := []interface{}{
		map[string]interface{}{
			"provider_id":          "active1",
			"public_key":           "PUBA",
			"preshared_key":        "PSKA",
			"endpoint":             "1.2.3.4:51820",
			"allowed_ips":          "0.0.0.0/0",
			"persistent_keepalive": float64(25),
			"peer_type":            "relay",
		},
		map[string]interface{}{
			"provider_id": "inactive1",
			"public_key":  "PUBB",
			"endpoint":    "5.6.7.8:51820",
			"allowed_ips": "0.0.0.0/0",
		},
		"not-a-map", // exercises the type-assertion skip branch
	}

	conf, err := w.generateOverlayConfig(ifaceCfg, providers, "active1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(conf, "PublicKey = PUBA") {
		t.Errorf("active peer public key missing:\n%s", conf)
	}
	if !strings.Contains(conf, "PresharedKey = PSKA") {
		t.Errorf("active peer PSK missing:\n%s", conf)
	}
	if !strings.Contains(conf, "PersistentKeepalive = 25") {
		t.Errorf("keepalive missing:\n%s", conf)
	}
	// Inactive peer lines are commented out with "# " prefix.
	if !strings.Contains(conf, "# PublicKey = PUBB") {
		t.Errorf("inactive peer should be commented out:\n%s", conf)
	}
}

func TestUc8WsOverlayGeneratePeerSectionVPNExit(t *testing.T) {
	w := &WebSocketAgent{}
	var sb strings.Builder
	// peer_type vpn_exit triggers resolveEndpointToIP; localhost resolves
	// offline via /etc/hosts, so no network is required.
	provider := map[string]interface{}{
		"provider_id": "x",
		"public_key":  "PUBX",
		"endpoint":    "localhost:51820",
		"allowed_ips": "0.0.0.0/0",
		"peer_type":   "vpn_exit",
	}
	w.generatePeerSection(&sb, provider, "x") // active
	out := sb.String()
	if !strings.Contains(out, "[Peer]") || !strings.Contains(out, "PublicKey = PUBX") {
		t.Errorf("peer section malformed:\n%s", out)
	}
	if !strings.Contains(out, "Endpoint = 127.0.0.1:51820") {
		t.Errorf("expected resolved endpoint 127.0.0.1:51820, got:\n%s", out)
	}
}

func TestUc8WsOverlayCommentOutExistingPeers(t *testing.T) {
	w := &WebSocketAgent{}
	config := strings.Join([]string{
		"[Interface]",
		"PrivateKey = KEY",
		"",
		"[Peer]",
		"PublicKey = OLD",
		"Endpoint = 1.2.3.4:51820",
		"",
		"# [Peer]",
		"# PublicKey = ALREADY",
	}, "\n")

	lines := w.commentOutExistingPeers(config)
	joined := strings.Join(lines, "\n")

	if !strings.Contains(joined, "# [Peer]") {
		t.Errorf("expected [Peer] to be commented:\n%s", joined)
	}
	if !strings.Contains(joined, "# PublicKey = OLD") {
		t.Errorf("expected active peer key commented out:\n%s", joined)
	}
	// [Interface] section must stay untouched.
	if !strings.Contains(joined, "PrivateKey = KEY") || strings.Contains(joined, "# PrivateKey = KEY") {
		t.Errorf("interface section should not be commented:\n%s", joined)
	}
}

func TestUc8WsOverlayUpdateProviderInConfig(t *testing.T) {
	w := &WebSocketAgent{}
	config := strings.Join([]string{
		"[Interface]",
		"PrivateKey = KEY",
		"",
		"[Peer]",
		"PublicKey = OLD",
		"",
	}, "\n")

	provider := map[string]interface{}{
		"public_key":           "NEW",
		"preshared_key":        "PSK",
		"endpoint":             "9.9.9.9:51820",
		"allowed_ips":          "0.0.0.0/0",
		"persistent_keepalive": float64(15),
		"peer_type":            "relay",
	}

	out, err := w.updateProviderInConfig(config, "pid", provider)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "# PublicKey = OLD") {
		t.Errorf("old peer should be commented:\n%s", out)
	}
	if !strings.Contains(out, "PublicKey = NEW") {
		t.Errorf("new peer should be appended:\n%s", out)
	}
	if !strings.Contains(out, "PresharedKey = PSK") || !strings.Contains(out, "PersistentKeepalive = 15") {
		t.Errorf("new peer fields missing:\n%s", out)
	}
}

func TestUc8WsOverlayAppendNewPeerVPNExit(t *testing.T) {
	w := &WebSocketAgent{}
	provider := map[string]interface{}{
		"public_key":  "PUB",
		"endpoint":    "localhost:1234",
		"allowed_ips": "10.0.0.0/8",
		"peer_type":   "vpn_exit",
	}
	res := w.appendNewPeer([]string{"[Interface]"}, provider)
	joined := strings.Join(res, "\n")
	if !strings.Contains(joined, "Endpoint = 127.0.0.1:1234") {
		t.Errorf("expected resolved endpoint, got:\n%s", joined)
	}
	if !strings.Contains(joined, "AllowedIPs = 10.0.0.0/8") {
		t.Errorf("allowed ips missing:\n%s", joined)
	}
}

func TestUc8WsOverlayResolveEndpointToIP(t *testing.T) {
	w := &WebSocketAgent{}

	// No port -> returned as-is.
	if got := w.resolveEndpointToIP("nohostport"); got != "nohostport" {
		t.Errorf("no-colon endpoint should be returned as-is, got %q", got)
	}
	// Already an IP -> returned as-is.
	if got := w.resolveEndpointToIP("8.8.8.8:53"); got != "8.8.8.8:53" {
		t.Errorf("IP endpoint should be returned as-is, got %q", got)
	}
	// IPv6 literal already an IP (LastIndex(":") splits at last colon, host
	// remains a parseable IP after stripping the trailing group is not the
	// case here, so we only assert offline-resolvable hostname behaviour).
	if got := w.resolveEndpointToIP("localhost:51820"); got != "127.0.0.1:51820" {
		t.Errorf("localhost should resolve to 127.0.0.1, got %q", got)
	}
}

func TestUc8WsOverlayStartOverlayInterfaceGuard(t *testing.T) {
	// Guard trips when the config file contains a host default-route directive.
	origRead := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origRead })
	readFileWithSudo = func(_ string) ([]byte, error) {
		return []byte("[Interface]\nPostUp = ip route replace default dev wg0\n"), nil
	}
	// execCommand must never be reached; make it fatal if it is.
	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(_ string, _ ...string) *exec.Cmd {
		t.Error("execCommand should not be called when guard trips")
		return exec.Command("true")
	}

	w := &WebSocketAgent{}
	err := w.startOverlayInterface("wg0")
	if err == nil || !strings.Contains(err.Error(), "refusing to bring up overlay interface") {
		t.Fatalf("expected guard refusal error, got %v", err)
	}
}

func TestUc8WsOverlayStartOverlayInterfaceSuccess(t *testing.T) {
	// readFileWithSudo returns an error -> guard is skipped, wg-quick runs.
	origRead := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = origRead })
	readFileWithSudo = func(_ string) ([]byte, error) {
		return nil, exec.ErrNotFound
	}
	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = Uc8WsOverlayFakeExec(true, "")

	w := &WebSocketAgent{}
	if err := w.startOverlayInterface("wg0"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	// Failure branch: wg-quick exits non-zero.
	execCommand = Uc8WsOverlayFakeExec(false, "")
	if err := w.startOverlayInterface("wg0"); err == nil {
		t.Error("expected error when wg-quick up fails")
	}
}

func TestUc8WsOverlayEnableOverlayService(t *testing.T) {
	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })

	w := &WebSocketAgent{}

	execCommand = Uc8WsOverlayFakeExec(true, "")
	if err := w.enableOverlayService("wg0"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	execCommand = Uc8WsOverlayFakeExec(false, "")
	if err := w.enableOverlayService("wg0"); err == nil {
		t.Error("expected error when systemctl enable fails")
	}
}

func TestUc8WsOverlaySyncWireGuardConfig(t *testing.T) {
	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })

	w := &WebSocketAgent{}

	// Both strip and syncconf succeed.
	execCommand = Uc8WsOverlayFakeExec(true, "[Peer]\nPublicKey = X\n")
	if err := w.syncWireGuardConfig("wg0"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	// strip fails -> error surfaces before syncconf.
	execCommand = func(_ string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "strip" {
			return exec.Command("false")
		}
		return exec.Command("true")
	}
	if err := w.syncWireGuardConfig("wg0"); err == nil {
		t.Error("expected error when wg-quick strip fails")
	}
}

func TestUc8WsOverlayCommandErrorPaths(t *testing.T) {
	w := &WebSocketAgent{}

	// overlayConfigureCommand with invalid args short-circuits to an error result.
	res := w.overlayConfigureCommand(map[string]interface{}{})
	if res == nil || res.Success {
		t.Errorf("expected failure result for empty overlay configure args, got %+v", res)
	}
	if res.Error == "" {
		t.Error("expected non-empty error message")
	}

	// overlaySwitchEndpointCommand with invalid args short-circuits too.
	res2 := w.overlaySwitchEndpointCommand(map[string]interface{}{})
	if res2 == nil || res2.Success {
		t.Errorf("expected failure result for empty switch args, got %+v", res2)
	}
	if res2.Error == "" {
		t.Error("expected non-empty error message")
	}
}
