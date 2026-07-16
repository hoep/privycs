package main

import (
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
