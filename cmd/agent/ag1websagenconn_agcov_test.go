package main

import (
	"os/exec"
	"testing"
)

// ============================================================================
// Test helpers (execCommand stubs) - prefixed to avoid collisions
// ============================================================================

func AG1WebsAgenConnFakeExecOK(name string, args ...string) *exec.Cmd {
	return exec.Command("true")
}

func AG1WebsAgenConnFakeExecFail(name string, args ...string) *exec.Cmd {
	return exec.Command("false")
}

func AG1WebsAgenConnNewAgent() *WebSocketAgent {
	return &WebSocketAgent{
		config: &GatewayClientConfig{
			AgentID:    "test-agent-1",
			GatewayURL: "wss://gateway.invalid:8443/ws",
			Token:      "test-token",
			Location:   "test-loc",
		},
	}
}

// ============================================================================
// authenticate
// ============================================================================

func TestAG1WebsAgenConnAuthenticateNoConnection(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	// No conn set - sendMessageDirect must fail deterministically without
	// touching the network.
	err := w.authenticate()
	if err == nil {
		t.Fatal("expected error from authenticate() when conn is nil")
	}
}

// ============================================================================
// dispatchInboundMessage
// ============================================================================

func TestAG1WebsAgenConnDispatchInboundMessageUnknownType(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "totally_unknown_message_type_xyz", Data: map[string]interface{}{}}
	// Should hit the default branch and simply log - no panic expected.
	w.dispatchInboundMessage(msg)
}

func TestAG1WebsAgenConnDispatchInboundMessageGuardedSyncTypes(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	// These message types route synchronously (no "go" prefix in the
	// dispatch switch) to handlers that validate required args first and
	// return early on empty Data, never touching exec.
	for _, typ := range []string{"openvpn_status", "openvpn_create_interface"} {
		msg := GatewayMessage{Type: typ, Data: map[string]interface{}{}, RequestID: "req-1"}
		w.dispatchInboundMessage(msg)
	}
}

// ============================================================================
// Suricata handlers
// ============================================================================

func TestAG1WebsAgenConnHandleSuricataInstallMissingArgs(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	// Missing interface/home_net causes an early validation failure inside
	// suricataInstall before any exec call is made.
	msg := GatewayMessage{Type: "suricata_install", Data: map[string]interface{}{}}
	w.handleSuricataInstall(msg)
}

func TestAG1WebsAgenConnHandleSuricataServiceControl(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	w := AG1WebsAgenConnNewAgent()

	execCommand = AG1WebsAgenConnFakeExecOK
	for _, action := range []string{"suricata_start", "suricata_stop", "suricata_restart"} {
		msg := GatewayMessage{Type: action, Data: map[string]interface{}{}}
		w.handleSuricataServiceControl(msg)
	}

	execCommand = AG1WebsAgenConnFakeExecFail
	msg := GatewayMessage{Type: "suricata_start", Data: map[string]interface{}{}}
	w.handleSuricataServiceControl(msg)
}

func TestAG1WebsAgenConnHandleSuricataGetStatus(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = AG1WebsAgenConnFakeExecOK

	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "suricata_get_status", Data: map[string]interface{}{}}
	w.handleSuricataGetStatus(msg)
}

func TestAG1WebsAgenConnHandleSuricataGetAlerts(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = AG1WebsAgenConnFakeExecOK

	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "suricata_get_alerts", Data: map[string]interface{}{"limit": float64(10)}}
	w.handleSuricataGetAlerts(msg)
}

func TestAG1WebsAgenConnHandleSuricataReloadRules(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	w := AG1WebsAgenConnNewAgent()

	execCommand = AG1WebsAgenConnFakeExecOK
	msg := GatewayMessage{Type: "suricata_reload_rules", Data: map[string]interface{}{}}
	w.handleSuricataReloadRules(msg)

	execCommand = AG1WebsAgenConnFakeExecFail
	w.handleSuricataReloadRules(msg)
}

func TestAG1WebsAgenConnHandleSuricataConfigUpdateMissingConfig(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	// No "config" key present -> early failure response, no engine update.
	msg := GatewayMessage{Type: "suricata_config_update", Data: map[string]interface{}{}, RequestID: "req-2"}
	w.handleSuricataConfigUpdate(msg)
}

func TestAG1WebsAgenConnHandleDNSBlocklistConfigNoRecognizedFields(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = AG1WebsAgenConnFakeExecFail // loadDNSBlocklistState() falls back to defaults

	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "dns_blocklist_config", Data: map[string]interface{}{}}
	w.handleDNSBlocklistConfig(msg)
}

// ============================================================================
// OpenVPN interface/service handlers - all guarded on empty interface_name,
// so no system command is ever reached.
// ============================================================================

func TestAG1WebsAgenConnHandleOpenvpnCreateInterfaceMissingName(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "openvpn_create_interface", Data: map[string]interface{}{}, RequestID: "r1"}
	w.handleOpenvpnCreateInterface(msg)
}

func TestAG1WebsAgenConnHandleOpenvpnUpdateInterfaceMissingName(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "openvpn_update_interface", Data: map[string]interface{}{}, RequestID: "r2"}
	w.handleOpenvpnUpdateInterface(msg)
}

func TestAG1WebsAgenConnHandleOpenvpnDeleteInterfaceMissingName(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "openvpn_delete_interface", Data: map[string]interface{}{}, RequestID: "r3"}
	w.handleOpenvpnDeleteInterface(msg)
}

func TestAG1WebsAgenConnHandleOpenvpnStartMissingName(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "openvpn_start", Data: map[string]interface{}{}, RequestID: "r4"}
	w.handleOpenvpnStart(msg)
}

func TestAG1WebsAgenConnHandleOpenvpnStopMissingName(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "openvpn_stop", Data: map[string]interface{}{}, RequestID: "r5"}
	w.handleOpenvpnStop(msg)
}

func TestAG1WebsAgenConnHandleOpenvpnRestartMissingName(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "openvpn_restart", Data: map[string]interface{}{}, RequestID: "r6"}
	w.handleOpenvpnRestart(msg)
}

func TestAG1WebsAgenConnHandleOpenvpnReloadMissingName(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "openvpn_reload", Data: map[string]interface{}{}, RequestID: "r7"}
	w.handleOpenvpnReload(msg)
}

func TestAG1WebsAgenConnHandleOpenvpnStatusMissingName(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "openvpn_status", Data: map[string]interface{}{}, RequestID: "r8"}
	w.handleOpenvpnStatus(msg)
}

func TestAG1WebsAgenConnHandleOpenvpnSetAutostartMissingName(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{Type: "openvpn_set_autostart", Data: map[string]interface{}{"request_id": "r9"}}
	w.handleOpenvpnSetAutostart(msg)
}

// handleOpenvpnClientCommand / handleIPSecCommand: use a synthetic command
// type that does not match any case in executeCommand's switch, so it hits
// the "Unknown command" default branch without ever touching a real system
// command or protocol-specific implementation.

func TestAG1WebsAgenConnHandleOpenvpnClientCommandUnknownCommand(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{
		Type:      "openvpn_create_client",
		Data:      map[string]interface{}{"request_id": "rc1"},
		RequestID: "rc1",
	}
	w.handleOpenvpnClientCommand(msg, "AG1WebsAgenConn_unknown_command_type")
}

func TestAG1WebsAgenConnHandleIPSecCommandUnknownCommand(t *testing.T) {
	w := AG1WebsAgenConnNewAgent()
	msg := GatewayMessage{
		Type:      "ipsec_get_status",
		Data:      map[string]interface{}{"request_id": "rc2"},
		RequestID: "rc2",
	}
	w.handleIPSecCommand(msg, "AG1WebsAgenConn_unknown_command_type")
}
