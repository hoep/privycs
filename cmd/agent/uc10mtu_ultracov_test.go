package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/mtu_discovery.go
//
// Strategy: pure/validation branches first, then exec- and file-backed paths
// via package-level var swaps (execCommand, writeFileWithSudo). No collectors,
// tickers or background goroutines are started; every method that does work is
// invoked directly. Process-global swaps => never t.Parallel(); always restore
// via t.Cleanup.
// ============================================================================

// uc10mtuNewAgent builds a WebSocketAgent whose sendMessage() succeeds without a
// live connection by wiring a generously buffered priority send channel.
func uc10mtuNewAgent(buf int) *WebSocketAgent {
	return &WebSocketAgent{
		prioritySendCh: make(chan []byte, buf),
	}
}

// uc10mtuDrain collects all currently-buffered priority messages, decoding each
// into a GatewayMessage.
func uc10mtuDrain(w *WebSocketAgent) []GatewayMessage {
	var msgs []GatewayMessage
	for {
		select {
		case raw := <-w.prioritySendCh:
			var m GatewayMessage
			if err := json.Unmarshal(raw, &m); err == nil {
				msgs = append(msgs, m)
			}
		default:
			return msgs
		}
	}
}

// uc10mtuSwapExec swaps execCommand and restores it after the test.
func uc10mtuSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc10mtuTrue / uc10mtuFalse are deterministic exit-0 / exit-1 commands.
func uc10mtuTrue() *exec.Cmd  { return exec.Command("true") }
func uc10mtuFalse() *exec.Cmd { return exec.Command("false") }

// ---------------------------------------------------------------------------
// pingWithSize
// ---------------------------------------------------------------------------

func TestUc10MtuPingWithSizeSuccess(t *testing.T) {
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd { return uc10mtuTrue() })
	w := uc10mtuNewAgent(1)
	if !w.pingWithSize(MTUDiscoveryTarget{TargetIP: "10.0.0.1"}, 100) {
		t.Fatal("expected true on exit-0 ping")
	}
}

// One lost packet is not a packet that is too large.
func TestUc10MtuPingWithSizeRetriesALostPacket(t *testing.T) {
	calls := 0
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd {
		calls++
		if calls < mtuPingAttempts {
			return uc10mtuFalse()
		}
		return uc10mtuTrue()
	})
	w := uc10mtuNewAgent(1)
	if !w.pingWithSize(MTUDiscoveryTarget{TargetIP: "10.0.0.1"}, 100) || calls != mtuPingAttempts {
		t.Fatalf("lost packets counted as too large after %d pings", calls)
	}
}

func TestUc10MtuPingWithSizeGenericError(t *testing.T) {
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd { return uc10mtuFalse() })
	w := uc10mtuNewAgent(1)
	if w.pingWithSize(MTUDiscoveryTarget{TargetIP: "10.0.0.1"}, 100) {
		t.Fatal("expected false on exit-1 ping")
	}
}

func TestUc10MtuPingWithSizeFragNeeded(t *testing.T) {
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "echo 'Frag needed and DF set'; exit 1")
	})
	w := uc10mtuNewAgent(1)
	if w.pingWithSize(MTUDiscoveryTarget{TargetIP: "10.0.0.1"}, 1472) {
		t.Fatal("expected false when output reports frag needed")
	}
}

func TestUc10MtuPingWithSizeMessageTooLong(t *testing.T) {
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "echo 'Message too long'; exit 1")
	})
	w := uc10mtuNewAgent(1)
	if w.pingWithSize(MTUDiscoveryTarget{TargetIP: "10.0.0.1"}, 1472) {
		t.Fatal("expected false when output reports message too long")
	}
}

// Verify each cmd-construction branch (namespace / source-if / ipv6 / default)
// routes the correct argv to execCommand.
func TestUc10MtuPingWithSizeArgBranches(t *testing.T) {
	var gotName string
	var gotArgs []string
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd {
		gotName = name
		gotArgs = args
		return uc10mtuTrue()
	})
	w := uc10mtuNewAgent(1)

	// Namespace branch: `ip netns exec <ns> ping ...`
	w.pingWithSize(MTUDiscoveryTarget{TargetIP: "10.0.0.1", Namespace: "ns7"}, 100)
	joined := gotName + " " + strings.Join(gotArgs, " ")
	if !strings.HasPrefix(joined, "ip netns exec ns7 ping ") {
		t.Fatalf("namespace branch argv unexpected: %q", joined)
	}

	// Source-interface branch: ping -I <if> ...
	w.pingWithSize(MTUDiscoveryTarget{TargetIP: "10.0.0.1", SourceIF: "wg0"}, 100)
	if gotName != "ping" || gotArgs[0] != "-I" || gotArgs[1] != "wg0" {
		t.Fatalf("source-if branch argv unexpected: %s %v", gotName, gotArgs)
	}

	// IPv6 default branch: ping6 ...
	w.pingWithSize(MTUDiscoveryTarget{TargetIP: "fd00::1", IPv6: true}, 100)
	if gotName != "ping6" {
		t.Fatalf("ipv6 branch expected ping6, got %s", gotName)
	}
	if gotArgs[len(gotArgs)-1] != "fd00::1" {
		t.Fatalf("ipv6 branch target missing: %v", gotArgs)
	}

	// Plain default branch: ping ...
	w.pingWithSize(MTUDiscoveryTarget{TargetIP: "10.0.0.1"}, 100)
	if gotName != "ping" {
		t.Fatalf("default branch expected ping, got %s", gotName)
	}
}

// ---------------------------------------------------------------------------
// discoverMTU
// ---------------------------------------------------------------------------

func TestUc10MtuDiscoverUnreachableWithAltFallback(t *testing.T) {
	// Every ping fails -> primary tried, alt tried, then UNREACHABLE result.
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd { return uc10mtuFalse() })
	w := uc10mtuNewAgent(16)

	w.discoverMTU("req-1", MTUDiscoveryTarget{
		ID:          "t1",
		Name:        "peer-a",
		TargetIP:    "10.0.0.1",
		TargetIPAlt: "10.0.0.254",
		ConfigMTU:   1420,
	})

	msgs := uc10mtuDrain(w)
	if len(msgs) != 1 {
		t.Fatalf("expected exactly one result message, got %d", len(msgs))
	}
	m := msgs[0]
	if m.Type != "mtu_discovery_result" {
		t.Fatalf("unexpected message type: %s", m.Type)
	}
	if m.Data["status"] != "unreachable" {
		t.Fatalf("expected unreachable status, got %v", m.Data["status"])
	}
	if m.Data["target_id"] != "t1" {
		t.Fatalf("target_id mismatch: %v", m.Data["target_id"])
	}
}

func TestUc10MtuDiscoverSuccessProducesResult(t *testing.T) {
	// Every ping succeeds -> binary search converges to the high boundary and a
	// final result with an optimal status is emitted after several progress msgs.
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd { return uc10mtuTrue() })
	w := uc10mtuNewAgent(256)

	w.discoverMTU("req-2", MTUDiscoveryTarget{
		ID:        "t2",
		Name:      "peer-b",
		TargetIP:  "10.0.0.1",
		ConfigMTU: 1420,
	})

	msgs := uc10mtuDrain(w)
	if len(msgs) < 2 {
		t.Fatalf("expected progress + result messages, got %d", len(msgs))
	}
	var progress, result int
	for _, m := range msgs {
		switch m.Type {
		case "mtu_discovery_progress":
			progress++
		case "mtu_discovery_result":
			result++
			if m.Data["status"] != "optimal" {
				t.Fatalf("expected optimal status, got %v", m.Data["status"])
			}
			if _, ok := m.Data["discovered_mtu"]; !ok {
				t.Fatal("result missing discovered_mtu")
			}
		}
	}
	if progress == 0 {
		t.Fatal("expected at least one progress message")
	}
	if result != 1 {
		t.Fatalf("expected exactly one result message, got %d", result)
	}
}

func TestUc10MtuDiscoverIPv6ProblematicStatus(t *testing.T) {
	// IPv6 small ping (8) succeeds, but every sized probe fragments -> search
	// collapses to the low IPv6 bound (1280) which is < 1420 => acceptable.
	// Distinguish the pre-check (size 8) from sized probes by payload size.
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd {
		// args end with target; find "-s <size>"
		size := ""
		for i, a := range args {
			if a == "-s" && i+1 < len(args) {
				size = args[i+1]
			}
		}
		if size == "8" {
			return uc10mtuTrue()
		}
		return uc10mtuFalse()
	})
	w := uc10mtuNewAgent(256)

	w.discoverMTU("req-3", MTUDiscoveryTarget{
		ID:        "t3",
		Name:      "peer-v6",
		TargetIP:  "fd00::1",
		IPv6:      true,
		ConfigMTU: 1280,
	})

	msgs := uc10mtuDrain(w)
	var result *GatewayMessage
	for i := range msgs {
		if msgs[i].Type == "mtu_discovery_result" {
			result = &msgs[i]
		}
	}
	if result == nil {
		t.Fatal("no result message emitted")
	}
	// discoveredMTU == minMTU == 1280 => status "acceptable" (1280 < 1420).
	if result.Data["status"] != "acceptable" {
		t.Fatalf("expected acceptable status at 1280, got %v", result.Data["status"])
	}
}

// ---------------------------------------------------------------------------
// handleMTUDiscovery
// ---------------------------------------------------------------------------

func TestUc10MtuHandleEmptyTargets(t *testing.T) {
	w := uc10mtuNewAgent(8)
	w.handleMTUDiscovery(map[string]interface{}{
		"request_id": "req-empty",
		"targets":    []interface{}{},
	})
	msgs := uc10mtuDrain(w)
	if len(msgs) != 1 || msgs[0].Type != "mtu_discovery_complete" {
		t.Fatalf("expected single completion message, got %+v", msgs)
	}
	if msgs[0].Data["request_id"] != "req-empty" {
		t.Fatalf("request_id mismatch: %v", msgs[0].Data["request_id"])
	}
}

func TestUc10MtuHandleSingleTargetCompletes(t *testing.T) {
	// All pings fail (unreachable) but the handler must still drain its worker
	// goroutines and emit a completion message. Swap stays active for the whole
	// synchronous wait, so no goroutine leaks past return.
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd { return uc10mtuFalse() })
	w := uc10mtuNewAgent(64)

	w.handleMTUDiscovery(map[string]interface{}{
		"request_id": "req-one",
		"targets": []interface{}{
			map[string]interface{}{
				"id":         "tx",
				"name":       "peer-x",
				"target_ip":  "10.0.0.9",
				"config_mtu": float64(1420),
			},
		},
	})

	msgs := uc10mtuDrain(w)
	var haveResult, haveComplete bool
	for _, m := range msgs {
		if m.Type == "mtu_discovery_result" {
			haveResult = true
		}
		if m.Type == "mtu_discovery_complete" {
			haveComplete = true
		}
	}
	if !haveResult {
		t.Fatal("expected a per-target result message")
	}
	if !haveComplete {
		t.Fatal("expected a completion message")
	}
}

// ---------------------------------------------------------------------------
// readWireGuardPresharedKeysCommand
// ---------------------------------------------------------------------------

func TestUc10MtuReadPSKMissingInterface(t *testing.T) {
	w := uc10mtuNewAgent(1)
	res := w.readWireGuardPresharedKeysCommand(map[string]interface{}{})
	if res == nil || res.Success {
		t.Fatalf("expected failure for missing interface, got %+v", res)
	}
	if !strings.Contains(res.Error, "interface name required") {
		t.Fatalf("unexpected error: %s", res.Error)
	}
}

func TestUc10MtuReadPSKParsesOutput(t *testing.T) {
	// wgShowInterface -> runShowTool -> execCommand (.Output(), stdout only).
	// Emit one real PSK, one "(none)", one blank -> only the real one survives.
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "pubkeyA\tpskA\npubkeyB\t(none)\npubkeyC\t\n")
	})
	w := uc10mtuNewAgent(1)

	res := w.readWireGuardPresharedKeysCommand(map[string]interface{}{"interface": "wg0"})
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	resultMap, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("result not a map: %T", res.Result)
	}
	if resultMap["count"].(int) != 1 {
		t.Fatalf("expected count 1, got %v", resultMap["count"])
	}
	psks := resultMap["preshared_keys"].(map[string]interface{})
	if psks["pubkeyA"] != "pskA" {
		t.Fatalf("expected pubkeyA->pskA, got %v", psks["pubkeyA"])
	}
	if _, present := psks["pubkeyB"]; present {
		t.Fatal("(none) PSK should be filtered out")
	}
}

func TestUc10MtuReadPSKShowFails(t *testing.T) {
	// Both wg and awg attempts fail -> command returns failure.
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd { return uc10mtuFalse() })
	w := uc10mtuNewAgent(1)

	res := w.readWireGuardPresharedKeysCommand(map[string]interface{}{"interface": "wg0"})
	if res == nil || res.Success {
		t.Fatalf("expected failure when wg show fails, got %+v", res)
	}
	if !strings.Contains(res.Error, "wg show failed") {
		t.Fatalf("unexpected error: %s", res.Error)
	}
}

// ---------------------------------------------------------------------------
// updateInterfaceMTU
// ---------------------------------------------------------------------------

func TestUc10MtuUpdateInvalidInputs(t *testing.T) {
	w := uc10mtuNewAgent(1)

	cases := []map[string]interface{}{
		{"interface": "", "mtu": float64(1400)},    // empty name
		{"interface": "wg0", "mtu": float64(1000)}, // too small
		{"interface": "wg0", "mtu": float64(1600)}, // too large
	}
	for i, args := range cases {
		res := w.updateInterfaceMTU(args)
		if res == nil || res.Success {
			t.Fatalf("case %d: expected validation failure, got %+v", i, res)
		}
		if !strings.Contains(res.Error, "invalid interface name or MTU value") {
			t.Fatalf("case %d: unexpected error %s", i, res.Error)
		}
	}
}

// uc10mtuUpdateSwapWrite swaps writeFileWithSudo to capture written bytes.
func uc10mtuUpdateSwapWrite(t *testing.T, sink *[]byte, path *string) {
	t.Helper()
	orig := writeFileWithSudo
	t.Cleanup(func() { writeFileWithSudo = orig })
	writeFileWithSudo = func(p string, data []byte, perm os.FileMode) error {
		*path = p
		*sink = append([]byte(nil), data...)
		return nil
	}
}

// uc10mtuUpdateExec routes `cat <conf>` to a printf of the supplied conf body,
// and wg-quick/awg-quick up/down to exit-0.
func uc10mtuUpdateExec(t *testing.T, confBody string) {
	t.Helper()
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "cat" {
			return exec.Command("printf", "%s", confBody)
		}
		return uc10mtuTrue()
	})
}

func TestUc10MtuUpdateReplacesExistingMTU(t *testing.T) {
	// Unique interface name so os.Stat on /etc/wireguard and /etc/amnezia both
	// miss -> isAWG=false, confPath stays the vanilla path.
	conf := "[Interface]\nPrivateKey = xxx\nMTU = 1380\nAddress = 10.8.0.1/24\n\n[Peer]\nPublicKey = yyy\n"
	uc10mtuUpdateExec(t, conf)
	var written []byte
	var path string
	uc10mtuUpdateSwapWrite(t, &written, &path)
	w := uc10mtuNewAgent(1)

	res := w.updateInterfaceMTU(map[string]interface{}{
		"interface": "uc10mtuVanillaIf0",
		"mtu":       float64(1400),
	})
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	body := string(written)
	if !strings.Contains(body, "MTU = 1400") {
		t.Fatalf("new MTU not written: %s", body)
	}
	if strings.Contains(body, "MTU = 1380") {
		t.Fatalf("old MTU not replaced: %s", body)
	}
	if !strings.Contains(path, "uc10mtuVanillaIf0.conf") {
		t.Fatalf("unexpected conf path: %s", path)
	}
}

func TestUc10MtuUpdateInsertsBeforePeerSection(t *testing.T) {
	// No MTU line present; a [Peer] section follows -> MTU inserted before [Peer].
	conf := "[Interface]\nPrivateKey = xxx\nAddress = 10.8.0.1/24\n\n[Peer]\nPublicKey = yyy\n"
	uc10mtuUpdateExec(t, conf)
	var written []byte
	var path string
	uc10mtuUpdateSwapWrite(t, &written, &path)
	w := uc10mtuNewAgent(1)

	res := w.updateInterfaceMTU(map[string]interface{}{
		"interface": "uc10mtuVanillaIf1",
		"mtu":       float64(1420),
	})
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	body := string(written)
	if !strings.Contains(body, "MTU = 1420") {
		t.Fatalf("MTU not inserted: %s", body)
	}
	// MTU must appear before the [Peer] header.
	if strings.Index(body, "MTU = 1420") > strings.Index(body, "[Peer]") {
		t.Fatalf("MTU inserted after [Peer]: %s", body)
	}
}

func TestUc10MtuUpdateInsertsAfterInterfaceAtEOF(t *testing.T) {
	// [Interface] only, no peer, no existing MTU -> inserted right after header.
	conf := "[Interface]\nPrivateKey = xxx\nAddress = 10.8.0.1/24\n"
	uc10mtuUpdateExec(t, conf)
	var written []byte
	var path string
	uc10mtuUpdateSwapWrite(t, &written, &path)
	w := uc10mtuNewAgent(1)

	res := w.updateInterfaceMTU(map[string]interface{}{
		"interface": "uc10mtuVanillaIf2",
		"mtu":       float64(1400),
	})
	if res == nil || !res.Success {
		t.Fatalf("expected success, got %+v", res)
	}
	lines := strings.Split(string(written), "\n")
	if lines[0] != "[Interface]" || lines[1] != "MTU = 1400" {
		t.Fatalf("MTU not inserted directly after [Interface]: %v", lines)
	}
}

func TestUc10MtuUpdateCatFails(t *testing.T) {
	// cat fails -> read-config error path.
	uc10mtuSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "cat" {
			return uc10mtuFalse()
		}
		return uc10mtuTrue()
	})
	w := uc10mtuNewAgent(1)
	res := w.updateInterfaceMTU(map[string]interface{}{
		"interface": "uc10mtuVanillaIf3",
		"mtu":       float64(1400),
	})
	if res == nil || res.Success {
		t.Fatalf("expected read failure, got %+v", res)
	}
	if !strings.Contains(res.Error, "failed to read config") {
		t.Fatalf("unexpected error: %s", res.Error)
	}
}
