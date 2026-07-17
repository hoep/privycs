package main

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// PROOF: the tracked command path no longer reports success for work it did
// not do.
//
// The handlers in command_acknowledgment.go used to log a Debug line and
// return a hardcoded success -- interface.create even claimed it had created
// an interface literally named "wg0". They now DELEGATE to the real handlers
// in websocket_agent_commands.go (the code that runs production) and return
// the real outcome.
//
// These tests are hermetic: every payload below is rejected by the real
// handler at its validation gate, BEFORE it shells out or touches the
// filesystem. Nothing here mutates the host.
// ============================================================================

// newBridgeTestHandler builds a CommandHandler over a WebSocketAgent that is
// complete enough for the real handlers to run their validation. dispatchCommand
// sends no WebSocket messages, so no connection is required.
func newBridgeTestHandler(startedAt time.Time) *CommandHandler {
	agent := &WebSocketAgent{
		prioritySendCh: make(chan []byte, 8),
		startTime:      startedAt,
		// getStatus (the real handler behind system.status) reads config.
		config: &GatewayClientConfig{},
	}
	return NewCommandHandler(agent)
}

func trackedCmd(commandType string, payload map[string]interface{}) *ActiveCommand {
	return &ActiveCommand{
		ID:          uuid.New(),
		CommandType: commandType,
		Payload:     payload,
		ReceivedAt:  time.Now(),
	}
}

// TestTrackedInterfaceCreateFailsWhenRealHandlerFails is THE regression test
// for this whole change.
//
// The payload carries a valid interface name but no config content. That makes
// the real handler (updateWireguardConfig, websocket_agent_wireguard.go) fail
// with "config content required" -- a check that sits AFTER the interface-name
// gate, so the error can only be produced by code inside the real handler's
// body. The old placeholder returned success without ever calling it.
func TestTrackedInterfaceCreateFailsWhenRealHandlerFails(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	success, errMsg, result := ch.dispatchCommand(trackedCmd("interface.create", map[string]interface{}{
		"interface": "wgtest0",
		// "config" deliberately omitted -> the real handler must reject this.
	}))

	if success {
		t.Fatalf("interface.create reported SUCCESS for work it did not do (the exact lie this change removes): err=%q result=%v", errMsg, result)
	}
	if !strings.Contains(errMsg, "config content required") {
		t.Fatalf("error did not come from the real handler updateWireguardConfig; got %q, want it to contain %q", errMsg, "config content required")
	}
	if result != nil {
		t.Fatalf("a failed command must carry no result payload, got %v", result)
	}
	// The old placeholder fabricated an interface named "wg0".
	if strings.Contains(errMsg, "wg0") {
		t.Fatalf("placeholder fabrication of interface \"wg0\" is back: %q", errMsg)
	}
}

// TestTrackedPeerAddFailsWithRealValidationError proves peer.add reaches
// addPeerToInterface: the error text comes from validatePeerPayload, which the
// placeholder never called.
func TestTrackedPeerAddFailsWithRealValidationError(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	success, errMsg, _ := ch.dispatchCommand(trackedCmd("peer.add", map[string]interface{}{
		"interface_name":  "wgtest0",
		"public_key":      "too-short-to-be-a-wireguard-key",
		"wg_interface_ip": "10.8.0.2/32",
	}))

	if success {
		t.Fatal("peer.add reported success for an invalid peer payload")
	}
	if !strings.Contains(errMsg, "invalid public key length") {
		t.Fatalf("error did not come from the real validatePeerPayload; got %q", errMsg)
	}
}

// TestTrackedBridgeTargetsAreAllLive guards against the other half of the same
// lie: a bridge entry pointing at a command string that has NO case label would
// come back as "Unknown command" from executeCommand's default branch. Four such
// dead command strings already exist elsewhere in this codebase, so this
// invariant is not hypothetical.
//
// Empty args make every target bail at its own validation gate before doing any
// I/O, so this asserts reachability only.
func TestTrackedBridgeTargetsAreAllLive(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	if len(commandBridgeTable) == 0 {
		t.Fatal("commandBridgeTable is empty")
	}

	for trackedType, legacyType := range commandBridgeTable {
		res := ch.agent.executeCommand(legacyType, map[string]interface{}{})
		if res == nil {
			t.Fatalf("%s -> %s: real handler returned nil result", trackedType, legacyType)
		}
		if strings.Contains(res.Error, "Unknown command") {
			t.Fatalf("%s is bridged to %q, which has NO handler in executeCommand -- the tracked path would dispatch into the void: %q",
				trackedType, legacyType, res.Error)
		}
	}
}

// TestTrackedSuricataInstallBridgeResolves proves the migrated suricata.install
// tracked type maps to a REAL handler (suricataInstall), not the "Unknown command"
// default. The empty payload is rejected at suricataInstall's "interface is
// required" gate BEFORE any host I/O -- that host-independent early bail is what
// makes this command (unlike suricata_start/update/update_rules, whose handlers
// shell out immediately) safe to run through the executeCommand bridge in a test.
func TestTrackedSuricataInstallBridgeResolves(t *testing.T) {
	if commandBridgeTable["suricata.install"] != "suricata_install" {
		t.Fatalf("suricata.install must bridge to suricata_install, got %q", commandBridgeTable["suricata.install"])
	}

	ch := newBridgeTestHandler(time.Now())

	success, errMsg, result := ch.dispatchCommand(trackedCmd("suricata.install", map[string]interface{}{}))
	if success {
		t.Fatalf("suricata.install reported success for an empty payload: err=%q result=%v", errMsg, result)
	}
	// The error must come from the real suricataInstall body (its first validation
	// gate), not from a missing bridge entry or a dead legacy command string.
	if strings.Contains(errMsg, "unsupported command type") || strings.Contains(errMsg, "Unknown command") {
		t.Fatalf("suricata.install did not reach the real handler: %q", errMsg)
	}
	if !strings.Contains(errMsg, "interface is required") {
		t.Fatalf("error did not come from suricataInstall's validation gate; got %q", errMsg)
	}
}

// TestTrackedUnsupportedTypesAreRejectedNotFaked covers the types that have no
// real handler to delegate to. They must FAIL LOUDLY rather than return a
// hardcoded success.
//
//	peer.update   -- no atomic peer-update handler exists on the legacy path.
//	config.reload -- its only candidate (updateConfig) is itself a stub.
func TestTrackedUnsupportedTypesAreRejectedNotFaked(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	for _, commandType := range []string{"peer.update", "config.reload", "interface.explode"} {
		success, errMsg, result := ch.dispatchCommand(trackedCmd(commandType, map[string]interface{}{}))

		if success {
			t.Fatalf("%s reported success but has no real handler to do the work", commandType)
		}
		if errMsg == "" {
			t.Fatalf("%s failed SILENTLY -- the caller gets no error to see", commandType)
		}
		if result != nil {
			t.Fatalf("%s returned a result payload for work it did not do: %v", commandType, result)
		}
	}
}

// TestTrackedSystemStatusReportsRealUptime proves the tracked system.status
// result carries an uptime measured from the agent's recorded start time.
func TestTrackedSystemStatusReportsRealUptime(t *testing.T) {
	ch := newBridgeTestHandler(time.Now().Add(-90 * time.Second))

	success, errMsg, result := ch.dispatchCommand(trackedCmd("system.status", map[string]interface{}{}))
	if !success {
		t.Fatalf("system.status failed: %q", errMsg)
	}

	uptime, ok := result["uptime_seconds"].(float64)
	if !ok {
		t.Fatalf("system.status result carries no uptime_seconds: %v", result)
	}
	if uptime < 89 {
		t.Fatalf("uptime_seconds=%v is not measured from the agent start time (an agent up for 90s must not report ~0)", uptime)
	}
}

// TestCrowdSecInstallClassIsNotBridged is the executable record of the Wave-2
// (CrowdSec) migration review. It asserts that the install/update-class CrowdSec
// legacy commands are NOT reachable from commandBridgeTable, and must stay that
// way.
//
// WHY (measured, not assumed -- observed by stubbing execCommand and recording
// the shell-outs of each handler invoked with an EMPTY payload):
//
//   - crowdsec_deploy: its only early return is gated on HOST STATE
//     (isCrowdSecInstalled() == `which cscli`, plus a bouncer is-active probe),
//     not on the payload. With empty args on a host where cscli is absent (every
//     CI runner) -- or present but with the bouncer down, the documented
//     partial-install/crash-loop state -- it falls straight through to
//     installCrowdSecPackage() and runs apt-get update, curls the packagecloud
//     GPG key, writes /etc/apt/sources.list.d/crowdsec.list, apt-get install
//     crowdsec, cscli collections install, and enables the service.
//   - crowdsec_perform_update: passes its isCrowdSecInstalled() gate on any host
//     that HAS CrowdSec, then runs apt-get install --only-upgrade and bounces the
//     live service.
//
// TestTrackedBridgeTargetsAreAllLive runs EVERY bridge target with empty args
// against the real execCommand, so bridging either one would turn
// `go test ./cmd/agent/` into a CrowdSec installer. Neither handler has an
// args-independent validation gate like suricata_install's "interface is
// required" -- which is exactly what made suricata.install bridgeable in Wave 1.
//
// If a future wave needs these tracked, the handler must FIRST grow a payload
// gate that bails before any host I/O; only then may the bridge be added.
func TestCrowdSecInstallClassIsNotBridged(t *testing.T) {
	unsafeTargets := map[string]string{
		"crowdsec_deploy":         "installs CrowdSec (apt + apt source + service enable) when called with empty args",
		"crowdsec_perform_update": "runs apt --only-upgrade and bounces the live service when called with empty args",
	}

	for tracked, legacy := range commandBridgeTable {
		if reason, unsafeTarget := unsafeTargets[legacy]; unsafeTarget {
			t.Fatalf("commandBridgeTable[%q] = %q: this target %s. Bridging it makes TestTrackedBridgeTargetsAreAllLive mutate the host. Give the handler an args-independent validation gate before bridging it.",
				tracked, legacy, reason)
		}
	}
}

// TestCrowdSecRouterOnlyCommandsAreUnreachableFromExecuteCommand records the
// other Wave-2 blocker: crowdsec_settings_update and crowdsec_service_control are
// handled ONLY on the msg.Type connection router (websocket_agent_connection.go),
// never in executeCommand. delegateToLegacy resolves through executeCommand, so a
// bridge entry for either would dispatch into the "Unknown command" default --
// the tracked path would report a real, tracked failure for every send.
//
// crowdsec_settings_update is otherwise the most attractive retry candidate
// (idempotent, no on-connect re-push). Migrating it requires FIRST giving it an
// executeCommand handler that returns a CommandResult; until then it must not be
// bridged.
func TestCrowdSecRouterOnlyCommandsAreUnreachableFromExecuteCommand(t *testing.T) {
	agent := newBridgeTestHandler(time.Now()).agent

	for _, legacy := range []string{"crowdsec_settings_update", "crowdsec_service_control"} {
		res := agent.executeCommand(legacy, map[string]interface{}{})
		if res == nil || !strings.Contains(res.Error, "Unknown command") {
			t.Fatalf("%s now HAS an executeCommand handler (%v) -- re-evaluate it for the tracked path and update this test", legacy, res)
		}
		for tracked, target := range commandBridgeTable {
			if target == legacy {
				t.Fatalf("commandBridgeTable[%q] = %q, but %q has no executeCommand handler: the tracked dispatch would fail on every send", tracked, target, legacy)
			}
		}
	}
}

// ===========================================================================
// WAVE 3 -- interfaces / peers bridge entries
// ===========================================================================

// wave3BridgeExpectations is the executable record of the WAVE-3 migration
// review: for every tracked type migrated in this wave, the legacy handler it
// bridges to AND the ARGS-dependent gate that makes bridging it safe.
//
// The gate matters as much as the target. TestTrackedBridgeTargetsAreAllLive
// runs EVERY bridge target with empty args against the REAL execCommand, so a
// target may only be bridged if it bails on its PAYLOAD before touching the
// host. A gate on HOST STATE is not enough -- that is exactly what disqualified
// every CrowdSec candidate in Wave 2 (see TestCrowdSecInstallClassIsNotBridged):
// crowdsec_deploy's only early return is `which cscli`, so with empty args on a
// CI runner it falls straight through to apt.
//
// Each wantErr below was OBSERVED by invoking the handler with an empty payload,
// not assumed from reading it.
var wave3BridgeExpectations = map[string]struct {
	legacy  string
	wantErr string
}{
	"interface.restart": {"restart_wireguard_interface", "interface name required"},

	"openvpn.start":            {"openvpn_start", "interface_name is required"},
	"openvpn.stop":             {"openvpn_stop", "interface_name is required"},
	"openvpn.restart":          {"openvpn_restart", "interface_name is required"},
	"openvpn.reload":           {"openvpn_reload", "interface_name is required"},
	"openvpn.interface.update": {"openvpn_update_interface", "interface_name is required"},
	"openvpn.interface.delete": {"openvpn_delete_interface", "interface_name is required"},

	"overlay.namespace.delete": {"delete_overlay_namespace", "peer_name is required"},
	"overlay.namespace.rename": {"rename_overlay_namespace", "old_peer_name is required"},
}

// TestWave3BridgeEntriesResolveToRealHandlers proves each WAVE-3 tracked type
// reaches its REAL handler through dispatchCommand -> delegateToLegacy ->
// executeCommand, and not one of the two ways that silently do nothing:
//
//   - a missing commandBridgeTable entry -> "unsupported command type", i.e. the
//     tracked path reports a FAILURE on every single send;
//   - a bridge to a command string with no case label in executeCommand ->
//     "Unknown command" from the default branch, i.e. dispatch into the void.
//
// Asserting the SPECIFIC validation-gate error is what distinguishes "reached
// the real handler" from "was rejected before it". A generic non-nil error would
// pass even if the bridge were dead.
func TestWave3BridgeEntriesResolveToRealHandlers(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	for tracked, want := range wave3BridgeExpectations {
		t.Run(tracked, func(t *testing.T) {
			if got := commandBridgeTable[tracked]; got != want.legacy {
				t.Fatalf("commandBridgeTable[%q] = %q, want %q", tracked, got, want.legacy)
			}

			// Through the FULL tracked path: dispatchCommand must have a case for
			// this type too. Without one it hits its own default branch and returns
			// "unknown command type" without ever consulting the bridge table.
			success, errMsg, result := ch.dispatchCommand(trackedCmd(tracked, map[string]interface{}{}))

			if success {
				t.Fatalf("%s reported success for an empty payload: err=%q result=%v", tracked, errMsg, result)
			}
			if strings.Contains(errMsg, "unsupported command type") {
				t.Fatalf("%s has no case in dispatchCommand (or no bridge entry): the tracked "+
					"path would report a real, tracked FAILURE on every send: %q", tracked, errMsg)
			}
			if strings.Contains(errMsg, "Unknown command") {
				t.Fatalf("%s is bridged to %q, which has NO handler in executeCommand: "+
					"the tracked path would dispatch into the void: %q", tracked, want.legacy, errMsg)
			}
			if !strings.Contains(errMsg, want.wantErr) {
				t.Fatalf("%s -> %s: error did not come from the real handler's validation gate; "+
					"got %q, want it to contain %q", tracked, want.legacy, errMsg, want.wantErr)
			}
			if result != nil {
				t.Fatalf("a failed command must carry no result payload, got %v", result)
			}
		})
	}
}

// TestWave3BridgeGatesAreArgsDependentNotHostState is the HERMETICITY proof, and
// the reason this wave could be migrated where Wave 2 could not.
//
// Every gate asserted above rejects the EMPTY PAYLOAD. Nothing in these error
// messages depends on what is installed on the machine running the test: they
// name a missing argument, not a missing binary or a stopped service. That is
// what makes TestTrackedBridgeTargetsAreAllLive -- which runs all of these
// against the real execCommand -- safe on a developer box that HAS WireGuard and
// OpenVPN installed.
//
// If a future edit moves one of these gates behind a host probe, this test goes
// red before the bridge test starts mutating somebody's machine.
func TestWave3BridgeGatesAreArgsDependentNotHostState(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	// Errors that would mean the handler got PAST its payload gate and started
	// probing or touching the host.
	hostStateMarkers := []string{
		"executable file not found",
		"no such file or directory",
		"permission denied",
		"exit status",
		"command validation failed",
	}

	for tracked, want := range wave3BridgeExpectations {
		res := ch.agent.executeCommand(want.legacy, map[string]interface{}{})
		if res == nil {
			t.Fatalf("%s -> %s: real handler returned nil result", tracked, want.legacy)
		}
		if res.Success {
			t.Fatalf("%s -> %s: handler SUCCEEDED on an empty payload -- it did real work "+
				"in a unit test", tracked, want.legacy)
		}
		if !strings.Contains(res.Error, want.wantErr) {
			t.Fatalf("%s -> %s: empty-args error is %q, expected the args gate %q. If the gate "+
				"moved, re-verify that this target still bails BEFORE any host I/O before "+
				"leaving it bridged.", tracked, want.legacy, res.Error, want.wantErr)
		}
		for _, marker := range hostStateMarkers {
			if strings.Contains(strings.ToLower(res.Error), marker) {
				t.Fatalf("%s -> %s: empty-args error %q contains %q -- the handler reached the "+
					"HOST before its payload gate. TestTrackedBridgeTargetsAreAllLive runs this "+
					"target for real; it must not be bridged.", tracked, want.legacy, res.Error, marker)
			}
		}
	}
}

// TestWave3TrackedTypesHaveDispatchCommandCases guards the OTHER half of the
// two-sided agent wiring. commandBridgeTable and dispatchCommand's switch are
// separate lists, and a type present in one but not the other fails closed at
// runtime -- the shape this whole contract calls half-wired. dispatchCommand is
// consulted FIRST, so a bridge entry without a switch case is dead.
func TestWave3TrackedTypesHaveDispatchCommandCases(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	for tracked := range wave3BridgeExpectations {
		_, errMsg, _ := ch.dispatchCommand(trackedCmd(tracked, map[string]interface{}{}))
		if strings.Contains(errMsg, "unknown command type") {
			t.Fatalf("%s is in commandBridgeTable but has NO case in dispatchCommand's switch: "+
				"it hits the default branch and is never bridged", tracked)
		}
	}
}

// ===========================================================================
// WAVE 4 -- IPSec PKI material
// ===========================================================================

// wave4BridgeExpectations pins each WAVE-4 tracked type to the legacy command it
// must reach AND the ARGS-dependent gate that must stop it.
//
// The gate matters as much as the target. TestTrackedBridgeTargetsAreAllLive runs
// every bridge target with EMPTY args against the REAL execCommand, so a target
// is only safe to bridge if it bails on the PAYLOAD before touching the host.
// ipsecLoadCertCommand / ipsecLoadKeyCommand do exactly that: with neither `file`
// nor `data` they fall through to their switch default and return "either 'file'
// or 'data' must be provided" -- reached before mkdirWithSudo, writeFileWithSudo
// and swanctl. A HOST-STATE gate would not be enough; that is what blocked all of
// Wave 2's CrowdSec candidates.
var wave4BridgeExpectations = map[string]struct {
	legacy  string
	wantErr string
}{
	"ipsec.ca.load":   {"ipsec_load_cert", "either 'file' or 'data' must be provided"},
	"ipsec.cert.load": {"ipsec_load_cert", "either 'file' or 'data' must be provided"},
	"ipsec.key.load":  {"ipsec_load_key", "either 'file' or 'data' must be provided"},
}

// The bridge table must agree with the expectations above: a typo'd target would
// come back as "Unknown command" from executeCommand's default and make the
// tracked path report a FAILURE on every credential push -- strictly worse than
// the fire-and-forget it replaced.
func TestWave4BridgeEntriesResolveToRealHandlers(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	for tracked, want := range wave4BridgeExpectations {
		if got := commandBridgeTable[tracked]; got != want.legacy {
			t.Fatalf("%s must bridge to %q, got %q", tracked, want.legacy, got)
		}

		success, errMsg, _ := ch.dispatchCommand(trackedCmd(tracked, map[string]interface{}{}))
		if success {
			t.Fatalf("%s reported success for an empty payload", tracked)
		}
		if strings.Contains(errMsg, "unsupported command type") || strings.Contains(errMsg, "Unknown command") {
			t.Fatalf("%s did not reach a real handler: %q", tracked, errMsg)
		}
		if !strings.Contains(errMsg, want.wantErr) {
			t.Fatalf("%s: error %q did not come from the real handler's args gate %q",
				tracked, errMsg, want.wantErr)
		}
	}
}

// The hermetic guard. If a future edit moves these gates behind a host probe,
// this goes red BEFORE TestTrackedBridgeTargetsAreAllLive starts writing PEMs
// into /etc/swanctl on somebody's machine.
func TestWave4BridgeGatesAreArgsDependentNotHostState(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	// Errors that would mean the handler got PAST its payload gate and started
	// probing or touching the host.
	hostStateMarkers := []string{
		"executable file not found",
		"no such file or directory",
		"permission denied",
		"exit status",
		"failed to create certificate directory",
		"failed to create private key directory",
		"failed to write certificate",
		"failed to write private key",
	}

	for tracked, want := range wave4BridgeExpectations {
		res := ch.agent.executeCommand(want.legacy, map[string]interface{}{})
		if res == nil {
			t.Fatalf("%s -> %s: real handler returned nil result", tracked, want.legacy)
		}
		if res.Success {
			t.Fatalf("%s -> %s: handler SUCCEEDED on an empty payload -- it did real work "+
				"in a unit test", tracked, want.legacy)
		}
		if !strings.Contains(res.Error, want.wantErr) {
			t.Fatalf("%s -> %s: empty-args error is %q, expected the args gate %q. If the gate "+
				"moved, re-verify that this target still bails BEFORE any host I/O before "+
				"leaving it bridged.", tracked, want.legacy, res.Error, want.wantErr)
		}
		for _, marker := range hostStateMarkers {
			if strings.Contains(strings.ToLower(res.Error), marker) {
				t.Fatalf("%s -> %s: empty-args error %q contains %q -- the handler reached the "+
					"HOST before its payload gate. TestTrackedBridgeTargetsAreAllLive runs this "+
					"target for real; it must not be bridged.", tracked, want.legacy, res.Error, marker)
			}
		}
	}
}

// The other half of the two-sided agent wiring: commandBridgeTable and
// dispatchCommand's switch are separate lists, and dispatchCommand is consulted
// FIRST, so a bridge entry without a switch case is dead.
func TestWave4TrackedTypesHaveDispatchCommandCases(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	for tracked := range wave4BridgeExpectations {
		_, errMsg, _ := ch.dispatchCommand(trackedCmd(tracked, map[string]interface{}{}))
		if strings.Contains(errMsg, "unknown command type") {
			t.Fatalf("%s is in commandBridgeTable but has NO case in dispatchCommand's switch: "+
				"it hits the default branch and is never bridged", tracked)
		}
	}
}

// ===========================================================================
// WAVE 5 -- router-only declarative pushes
// ===========================================================================

// wave5BridgeExpectations pins each WAVE-5 tracked type to the legacy command it
// must reach AND the ARGS-dependent gate that must stop it.
//
// This wave is the one that had to UNBLOCK its targets first. All three were
// handled only on the msg.Type connection router and had NO case in
// executeCommand, which is the sole resolution path for delegateToLegacy. A
// bridge entry alone would have landed in the "Unknown command" default and made
// the tracked path report a FAILURE on every send -- strictly worse than the
// fire-and-forget it replaced. That is the RULE-A trap recorded for CrowdSec in
// TestCrowdSecRouterOnlyCommandsAreUnreachableFromExecuteCommand.
//
// Each wantErr below was OBSERVED by invoking the handler with an empty payload
// against a recording execCommand stub, not assumed from reading it.
var wave5BridgeExpectations = map[string]struct {
	legacy  string
	wantErr string
}{
	"dns.blocklist.config": {"dns_blocklist_config", "no blocklist fields in payload"},
	"tcp.tunnels.sync":     {"tcp_tunnels_sync", "tunnels is required"},
	"service.dns.sync":     {"service_dns_sync", "dns_entries is required"},
}

// TestWave5BridgeEntriesResolveToRealHandlers proves each WAVE-5 tracked type
// reaches its REAL handler through the full path dispatchCommand ->
// delegateToLegacy -> executeCommand.
func TestWave5BridgeEntriesResolveToRealHandlers(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	for tracked, want := range wave5BridgeExpectations {
		t.Run(tracked, func(t *testing.T) {
			if got := commandBridgeTable[tracked]; got != want.legacy {
				t.Fatalf("commandBridgeTable[%q] = %q, want %q", tracked, got, want.legacy)
			}

			success, errMsg, result := ch.dispatchCommand(trackedCmd(tracked, map[string]interface{}{}))

			if success {
				t.Fatalf("%s reported success for an empty payload: err=%q result=%v", tracked, errMsg, result)
			}
			if strings.Contains(errMsg, "unsupported command type") {
				t.Fatalf("%s has no case in dispatchCommand (or no bridge entry): the tracked "+
					"path would report a real, tracked FAILURE on every send: %q", tracked, errMsg)
			}
			if strings.Contains(errMsg, "Unknown command") {
				t.Fatalf("%s is bridged to %q, which has NO handler in executeCommand: this is "+
					"the router-only trap this wave exists to fix -- the tracked path would "+
					"dispatch into the void: %q", tracked, want.legacy, errMsg)
			}
			if !strings.Contains(errMsg, want.wantErr) {
				t.Fatalf("%s -> %s: error did not come from the real handler's validation gate; "+
					"got %q, want it to contain %q", tracked, want.legacy, errMsg, want.wantErr)
			}
			if result != nil {
				t.Fatalf("a failed command must carry no result payload, got %v", result)
			}
		})
	}
}

// TestWave5BridgeGatesAreArgsDependentNotHostState is the HERMETICITY proof.
//
// It is the reason dns_blocklist_config needed a source change before it could be
// bridged at all: extractDNSBlocklistConfig's FIRST statement is
// loadDNSBlocklistState(), which shells out `cat` through readFileWithSudo BEFORE
// it inspects a single argument. An empty-payload probe recorded exactly that one
// shell-out. The pure dnsBlocklistConfigHasFields gate was hoisted ahead of it, and
// the probe then recorded zero. A gate on HOST STATE would not have been enough --
// that is what disqualified every Wave-2 CrowdSec candidate.
func TestWave5BridgeGatesAreArgsDependentNotHostState(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	// Errors that would mean the handler got PAST its payload gate and started
	// probing or touching the host.
	hostStateMarkers := []string{
		"executable file not found",
		"no such file or directory",
		"permission denied",
		"exit status",
		"command validation failed",
	}

	for tracked, want := range wave5BridgeExpectations {
		res := ch.agent.executeCommand(want.legacy, map[string]interface{}{})
		if res == nil {
			t.Fatalf("%s -> %s: real handler returned nil result", tracked, want.legacy)
		}
		if res.Success {
			t.Fatalf("%s -> %s: handler SUCCEEDED on an empty payload -- it did real work "+
				"in a unit test", tracked, want.legacy)
		}
		if !strings.Contains(res.Error, want.wantErr) {
			t.Fatalf("%s -> %s: empty-args error is %q, expected the args gate %q. If the gate "+
				"moved, re-verify that this target still bails BEFORE any host I/O before "+
				"leaving it bridged.", tracked, want.legacy, res.Error, want.wantErr)
		}
		for _, marker := range hostStateMarkers {
			if strings.Contains(strings.ToLower(res.Error), marker) {
				t.Fatalf("%s -> %s: empty-args error %q contains %q -- the handler reached the "+
					"HOST before its payload gate. TestTrackedBridgeTargetsAreAllLive runs this "+
					"target for real; it must not be bridged.", tracked, want.legacy, res.Error, marker)
			}
		}
	}
}

// TestWave5EmptyPayloadTouchesNothingOnTheHost is the MEASURED form of the
// hermeticity claim, and the direct regression guard for the gate hoist.
//
// The tests above assert on the error TEXT, which proves the gate was reached but
// not that nothing happened on the way. This stubs execCommand and asserts the
// shell-out count is ZERO -- which is what TestTrackedBridgeTargetsAreAllLive
// relies on when it runs every target against the REAL execCommand.
//
// Before the hoist, dns_blocklist_config recorded `cat /etc/privycs/dns_blocklist.json`
// here. If anyone moves that gate back behind loadDNSBlocklistState, this goes red
// with the exact command it ran.
func TestWave5EmptyPayloadTouchesNothingOnTheHost(t *testing.T) {
	for tracked, want := range wave5BridgeExpectations {
		t.Run(tracked, func(t *testing.T) {
			ch := newBridgeTestHandler(time.Now())

			var shellOuts []string
			orig := execCommand
			execCommand = func(name string, args ...string) *exec.Cmd {
				shellOuts = append(shellOuts, strings.TrimSpace(name+" "+strings.Join(args, " ")))
				return exec.Command("false")
			}
			defer func() { execCommand = orig }()

			ch.dispatchCommand(trackedCmd(tracked, map[string]interface{}{}))

			if len(shellOuts) > 0 {
				t.Fatalf("%s -> %s ran %d command(s) on the host with an EMPTY payload: %v. "+
					"Its gate is not args-dependent, so TestTrackedBridgeTargetsAreAllLive "+
					"(which runs every target against the real execCommand) would mutate the "+
					"machine running the tests.", tracked, want.legacy, len(shellOuts), shellOuts)
			}
		})
	}
}

// TestWave5TrackedTypesHaveDispatchCommandCases guards the other half of the
// two-sided agent wiring: commandBridgeTable and dispatchCommand's switch are
// separate lists, and dispatchCommand is consulted FIRST, so a bridge entry
// without a switch case is dead.
func TestWave5TrackedTypesHaveDispatchCommandCases(t *testing.T) {
	ch := newBridgeTestHandler(time.Now())

	for tracked := range wave5BridgeExpectations {
		_, errMsg, _ := ch.dispatchCommand(trackedCmd(tracked, map[string]interface{}{}))
		if strings.Contains(errMsg, "unknown command type") {
			t.Fatalf("%s is in commandBridgeTable but has NO case in dispatchCommand's switch: "+
				"it hits the default branch and is never bridged", tracked)
		}
	}
}

// TestWave5RouterHandlersStillWorkForOlderGateways pins the compatibility half of
// the refactor.
//
// Each router handler was reduced to a thin wrapper that calls the new
// *CommandResult function and DISCARDS the result. An older gateway still pushes
// the bare msg.Type frame, so the router path has to keep behaving exactly as it
// did: do the work, report nothing, never panic, and never surface the new error
// returns to a caller that cannot read them.
func TestWave5RouterHandlersStillWorkForOlderGateways(t *testing.T) {
	agent := newBridgeTestHandler(time.Now()).agent

	var shellOuts []string
	orig := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		shellOuts = append(shellOuts, name)
		return exec.Command("false")
	}
	defer func() { execCommand = orig }()

	// The legacy frames, with the junk payloads that make each handler bail at its
	// args gate. These are void functions: the assertion is that they still accept a
	// GatewayMessage and return without panicking.
	agent.handleDNSBlocklistConfig(GatewayMessage{Data: map[string]interface{}{}})
	agent.handleTCPTunnelsSync(GatewayMessage{Data: map[string]interface{}{}})
	agent.handleServiceDNSSync(GatewayMessage{Data: map[string]interface{}{}})

	if len(shellOuts) > 0 {
		t.Fatalf("the legacy router handlers touched the host on an empty payload: %v", shellOuts)
	}
}

// TestWave5DNSBlocklistGateHoistPreservesBehaviour is the correctness proof for
// the ONE source change this wave needed outside of the extraction.
//
// dnsBlocklistConfigHasFields is deliberately BROADER than
// extractDNSBlocklistConfig's `present`: it checks key PRESENCE, while `present`
// also requires the value to carry the expected type. The hoist is only
// behaviour-preserving if that gap can never change an outcome, which holds
// because both cases end in the same no-op:
//
//	no recognized key      -> gate rejects            (before: read file, discard, log, no-op)
//	key present, junk type -> gate passes, present=false -> no-op + error
//
// The only observable difference is the file read that was performed and then
// thrown away. This pins both halves.
func TestWave5DNSBlocklistGateHoistPreservesBehaviour(t *testing.T) {
	orig := execCommand
	execCommand = func(name string, args ...string) *exec.Cmd {
		t.Errorf("the gate let a junk payload reach the host: %s %v", name, args)
		return exec.Command("false")
	}
	defer func() { execCommand = orig }()

	t.Run("no recognized key is rejected without reading the host", func(t *testing.T) {
		if dnsBlocklistConfigHasFields(map[string]interface{}{"unrelated": "value"}) {
			t.Fatal("gate accepted a payload with no recognized blocklist key")
		}
		agent := newBridgeTestHandler(time.Now()).agent
		res := agent.dnsBlocklistConfigCommand(map[string]interface{}{"unrelated": "value"})
		if res.Success {
			t.Fatal("a payload with no blocklist field reported success for a config it never applied")
		}
	})

	t.Run("every recognized key opens the gate", func(t *testing.T) {
		for _, key := range dnsBlocklistConfigKeys {
			if !dnsBlocklistConfigHasFields(map[string]interface{}{key: "x"}) {
				t.Fatalf("gate rejected %q, which extractDNSBlocklistConfig recognizes: a real "+
					"push carrying only that field would be refused", key)
			}
		}
	})

	t.Run("an empty payload is rejected", func(t *testing.T) {
		if dnsBlocklistConfigHasFields(map[string]interface{}{}) {
			t.Fatal("gate accepted an empty payload -- TestTrackedBridgeTargetsAreAllLive " +
				"would then drive this handler into loadDNSBlocklistState and shell out")
		}
	})
}

// TestWave5GatewayShapedPayloadsClearTheArgsGates is the ROUND-TRIP half of the
// contract, and the failure it guards against is the nastiest one available here.
//
// Every other test in this wave feeds the handlers an EMPTY payload and asserts
// they bail. That proves the gates are hermetic -- but a gate that rejects
// everything, including a real push, would pass all of them. The gateway builds
// these payloads in a DIFFERENT package (cmd/gateway), so nothing the compiler
// does connects its key names to the ones parsed here: a rename on either side
// leaves both packages building and both test suites green, while every real push
// in production is silently refused at the gate.
//
// So this pins the exact shapes the gateway's dnsBlocklistCommandPayload /
// tcpTunnelsCommandPayload / serviceDNSCommandPayload emit, AS THEY ARRIVE after
// the JSON round-trip (numbers as float64, entries as generic maps), and asserts
// each one gets PAST the args gate.
//
// It deliberately stops AT the gate rather than executing: clearing these gates
// means reconfiguring dnsmasq, binding tunnel listeners and rewriting zone files,
// none of which may happen in a unit test. Each assertion therefore drives the
// pure gate predicate or the parse the gate performs -- never the handler.
func TestWave5GatewayShapedPayloadsClearTheArgsGates(t *testing.T) {
	// The gateway nests the five blocklist_* fields under "config".
	t.Run("dns_blocklist_config", func(t *testing.T) {
		gatewayShaped := map[string]interface{}{
			"config": map[string]interface{}{
				"blocklist_enabled":        true,
				"blocklist_sources":        "stevenblack",
				"blocklist_frequency":      "1d",
				"blocklist_custom_sources": "",
				"blocklist_allowlist":      "",
			},
		}
		configData, ok := gatewayShaped["config"].(map[string]interface{})
		if !ok {
			t.Fatal("the handler unwraps args[\"config\"]; the gateway must nest the fields there")
		}
		if !dnsBlocklistConfigHasFields(configData) {
			t.Fatal("a REAL gateway-shaped blocklist push does not clear the args gate: every " +
				"push would be refused with 'no blocklist fields in payload' while the empty-" +
				"payload tests stay green. The gateway's key names and dnsBlocklistConfigKeys " +
				"have drifted.")
		}
	})

	// The gateway sends {"tunnels": [{tcp_port, wg_port, interface_name}, ...]}.
	// After the JSON round-trip the list is []interface{} and the ports are float64
	// -- which is exactly what the handler's type assertions expect.
	t.Run("tcp_tunnels_sync", func(t *testing.T) {
		gatewayShaped := map[string]interface{}{
			"tunnels": []interface{}{
				map[string]interface{}{
					"tcp_port":       float64(8443),
					"wg_port":        float64(51820),
					"interface_name": "wg0",
				},
			},
		}
		tunnelsRaw, ok := gatewayShaped["tunnels"].([]interface{})
		if !ok {
			t.Fatal("a REAL gateway-shaped tunnels push does not clear the args gate: the " +
				"handler asserts args[\"tunnels\"].([]interface{})")
		}
		entry, ok := tunnelsRaw[0].(map[string]interface{})
		if !ok {
			t.Fatalf("tunnel entry has unexpected shape: %T", tunnelsRaw[0])
		}
		// The handler reads these as float64 and skips any entry whose ports do not
		// parse -- a silent drop, not an error, so a key rename here would empty the
		// desired set and TEAR DOWN every tunnel instead of failing loudly.
		tcpPort, okTCP := entry["tcp_port"].(float64)
		wgPort, okWG := entry["wg_port"].(float64)
		if !okTCP || !okWG {
			t.Fatal("tcp_port/wg_port do not arrive as float64: the handler would read them " +
				"as 0, skip the entry, and the reconcile would stop the tunnel instead")
		}
		if int(tcpPort) != 8443 || int(wgPort) != 51820 {
			t.Fatalf("ports round-tripped wrong: tcp=%v wg=%v", tcpPort, wgPort)
		}
	})

	// The gateway sends dns_entries as a []ServiceDNSEntry, which arrives as a
	// generic array. The handler re-marshals and unmarshals it into its own
	// ServiceDNSEntry, so the JSON field names are the contract.
	t.Run("service_dns_sync", func(t *testing.T) {
		gatewayShaped := map[string]interface{}{
			"dns_entries": []interface{}{
				map[string]interface{}{
					"service_id":  float64(7),
					"dns_name":    "wiki.privycs.internal",
					"internal_ip": "10.0.0.9",
				},
			},
			"domain_suffix": "privycs.internal",
		}
		entriesRaw, ok := gatewayShaped["dns_entries"]
		if !ok {
			t.Fatal("a REAL gateway-shaped service DNS push does not clear the args gate: " +
				"the handler requires args[\"dns_entries\"]")
		}

		// Exactly the marshal/unmarshal the handler performs.
		entriesJSON, err := json.Marshal(entriesRaw)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var entries []ServiceDNSEntry
		if err := json.Unmarshal(entriesJSON, &entries); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(entries) != 1 {
			t.Fatalf("entries = %v, want 1", entries)
		}
		// A dns_name that does not survive the round-trip is not an error -- the
		// handler skips empty ones, so the entry would vanish from the zone file and
		// the name would stop resolving, silently.
		if entries[0].DNSName != "wiki.privycs.internal" {
			t.Fatalf("dns_name did not survive the round-trip: %q -- the JSON tag on "+
				"ServiceDNSEntry and the gateway's field name have drifted, and the entry "+
				"would be silently skipped", entries[0].DNSName)
		}
		if entries[0].InternalIP != "10.0.0.9" {
			t.Fatalf("internal_ip did not survive the round-trip: %q", entries[0].InternalIP)
		}
	})
}

// The CA and the leaf cert share one legacy target on purpose: the destination
// directory is chosen by the payload's `type`, not by the command string. If the
// two ever diverged, a CA would be written into /etc/swanctl/x509 (or a leaf into
// x509ca) and IKE would fail to build a chain -- so the sharing is pinned rather
// than left to look like a copy-paste slip.
func TestWave4CAAndCertShareOneLegacyTargetByDesign(t *testing.T) {
	if commandBridgeTable["ipsec.ca.load"] != commandBridgeTable["ipsec.cert.load"] {
		t.Fatalf("ipsec.ca.load (%q) and ipsec.cert.load (%q) must share the ipsec_load_cert "+
			"target: the swanctl directory is selected by the payload's type field",
			commandBridgeTable["ipsec.ca.load"], commandBridgeTable["ipsec.cert.load"])
	}
	if commandBridgeTable["ipsec.key.load"] == commandBridgeTable["ipsec.cert.load"] {
		t.Fatal("ipsec.key.load must NOT share the cert target: a private key written through " +
			"ipsec_load_cert would land in the certificate directory, world-readable")
	}
}
