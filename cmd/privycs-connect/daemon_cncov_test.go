package main

import (
	"context"
	"encoding/json"
	"os"
	"testing"
)

// ----------------------------------------------------------------------------
// daemon.go
// ----------------------------------------------------------------------------

// cn1daemFakeProtocol is a minimal VPNProtocol implementation with no exec
// calls and no goroutines, used to exercise the success branches of the
// DaemonState command handlers.
type cn1daemFakeProtocol struct {
	name    string
	upErr   error
	downErr error
}

func (f *cn1daemFakeProtocol) Name() string                 { return f.name }
func (f *cn1daemFakeProtocol) Up(_ context.Context) error   { return f.upErr }
func (f *cn1daemFakeProtocol) Down(_ context.Context) error { return f.downErr }
func (f *cn1daemFakeProtocol) Status() ProtocolStatus       { return ProtocolStatus{Protocol: f.name} }
func (f *cn1daemFakeProtocol) IsAvailable() bool            { return true }
func (f *cn1daemFakeProtocol) Configure(_ []byte) error     { return nil }

func cn1daemNewDaemon() *DaemonState {
	log := NewLogger(false)
	return &DaemonState{
		protocolManager: NewProtocolManager(log),
		log:             log,
		killSwitch:      NewKillSwitch(log),
		autoConnect:     NewAutoConnectManager(log),
	}
}

// ----------------------------------------------------------------------------
// handleCommand dispatch
// ----------------------------------------------------------------------------

func TestCN1DaemHandleCommandStatus(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.handleCommand(context.Background(), &IPCRequest{Command: "status"})
	if resp == nil || !resp.Success {
		t.Fatalf("expected success response, got %+v", resp)
	}
}

func TestCN1DaemHandleCommandUnknown(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.handleCommand(context.Background(), &IPCRequest{Command: "does-not-exist"})
	if resp == nil || resp.Error == "" {
		t.Fatalf("expected error response for unknown command, got %+v", resp)
	}
}

func TestCN1DaemHandleCommandLogs(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.handleCommand(context.Background(), &IPCRequest{Command: "logs"})
	if resp == nil || !resp.Success {
		t.Fatalf("expected success response, got %+v", resp)
	}
}

// ----------------------------------------------------------------------------
// cmdDaemonStatus
// ----------------------------------------------------------------------------

func TestCN1DaemCmdDaemonStatusNotEnrolled(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdDaemonStatus()
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
	status, ok := resp.Data.(DaemonStatusResponse)
	if !ok {
		t.Fatalf("Data is %T, want DaemonStatusResponse", resp.Data)
	}
	if status.Enrolled {
		t.Error("expected Enrolled=false with nil enrollment")
	}
}

func TestCN1DaemCmdDaemonStatusEnrolled(t *testing.T) {
	d := cn1daemNewDaemon()
	d.enrollment = &ConnectState{GatewayURL: "https://gw.example.com", AgentID: "agent-1", PeerID: 7}

	resp := d.cmdDaemonStatus()
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
	status, ok := resp.Data.(DaemonStatusResponse)
	if !ok {
		t.Fatalf("Data is %T, want DaemonStatusResponse", resp.Data)
	}
	if !status.Enrolled {
		t.Error("expected Enrolled=true")
	}
	if status.GatewayURL != "https://gw.example.com" || status.AgentID != "agent-1" || status.PeerID != 7 {
		t.Errorf("unexpected status fields: %+v", status)
	}
}

// ----------------------------------------------------------------------------
// cmdConnect / cmdDisconnect
// ----------------------------------------------------------------------------

func TestCN1DaemCmdConnectNoActiveProtocol(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdConnect(context.Background(), nil)
	if resp.Success {
		t.Fatal("expected failure with no active protocol")
	}
}

func TestCN1DaemCmdConnectSuccess(t *testing.T) {
	d := cn1daemNewDaemon()
	fake := &cn1daemFakeProtocol{name: "fake"}
	d.protocolManager.Register(fake)
	if err := d.protocolManager.SetActive("fake"); err != nil {
		t.Fatalf("SetActive: %v", err)
	}

	resp := d.cmdConnect(context.Background(), nil)
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
}

func TestCN1DaemCmdDisconnectNoActiveProtocol(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdDisconnect(context.Background())
	if resp.Success {
		t.Fatal("expected failure with no active protocol")
	}
}

func TestCN1DaemCmdDisconnectSuccess(t *testing.T) {
	d := cn1daemNewDaemon()
	fake := &cn1daemFakeProtocol{name: "fake"}
	d.protocolManager.Register(fake)
	if err := d.protocolManager.SetActive("fake"); err != nil {
		t.Fatalf("SetActive: %v", err)
	}

	resp := d.cmdDisconnect(context.Background())
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
}

// ----------------------------------------------------------------------------
// cmdSetProtocol
// ----------------------------------------------------------------------------

func TestCN1DaemCmdSetProtocolMissingParam(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdSetProtocol(json.RawMessage(`{}`))
	if resp.Success {
		t.Fatal("expected failure when protocol is missing")
	}
}

func TestCN1DaemCmdSetProtocolUnregistered(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdSetProtocol(json.RawMessage(`{"protocol":"bogus"}`))
	if resp.Success {
		t.Fatal("expected failure for unregistered protocol")
	}
}

func TestCN1DaemCmdSetProtocolSuccess(t *testing.T) {
	d := cn1daemNewDaemon()
	d.protocolManager.Register(&cn1daemFakeProtocol{name: "fake"})
	t.Cleanup(func() { _ = os.Remove(statePath("active-protocol")) })

	resp := d.cmdSetProtocol(json.RawMessage(`{"protocol":"fake"}`))
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
	if d.protocolManager.ActiveName() != "fake" {
		t.Errorf("ActiveName() = %q, want fake", d.protocolManager.ActiveName())
	}
}

// ----------------------------------------------------------------------------
// cmdUnenroll
// ----------------------------------------------------------------------------

func TestCN1DaemCmdUnenroll(t *testing.T) {
	d := cn1daemNewDaemon()
	d.enrollment = &ConnectState{GatewayURL: "https://gw"}

	resp := d.cmdUnenroll(context.Background())
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
	if d.enrollment != nil {
		t.Error("expected enrollment to be cleared")
	}
}

// ----------------------------------------------------------------------------
// cmdKillSwitch
// ----------------------------------------------------------------------------

func TestCN1DaemCmdKillSwitchInvalidParams(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdKillSwitch(json.RawMessage(`not-json`))
	if resp.Success {
		t.Fatal("expected failure for invalid params")
	}
}

func TestCN1DaemCmdKillSwitchEnableDisable(t *testing.T) {
	d := cn1daemNewDaemon()
	t.Cleanup(func() { _ = os.Remove(statePath("killswitch")) })

	resp := d.cmdKillSwitch(json.RawMessage(`{"enabled":true}`))
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
	if !d.killSwitch.IsEnabled() {
		t.Error("expected kill switch to be enabled")
	}

	resp = d.cmdKillSwitch(json.RawMessage(`{"enabled":false}`))
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
	if d.killSwitch.IsEnabled() {
		t.Error("expected kill switch to be disabled")
	}
}

// ----------------------------------------------------------------------------
// cmdAutoConnect (only the Enabled=false / Stop() branch is exercised here;
// Enabled=true spawns a monitor goroutine and must not be triggered in tests)
// ----------------------------------------------------------------------------

func TestCN1DaemCmdAutoConnectInvalidParams(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdAutoConnect(json.RawMessage(`not-json`))
	if resp.Success {
		t.Fatal("expected failure for invalid params")
	}
}

func TestCN1DaemCmdAutoConnectDisabled(t *testing.T) {
	d := cn1daemNewDaemon()
	t.Cleanup(func() { _ = os.Remove(statePath("autoconnect.json")) })

	resp := d.cmdAutoConnect(json.RawMessage(`{"enabled":false}`))
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
	if d.autoConnect.IsRunning() {
		t.Error("expected auto-connect monitor to not be running")
	}
}

// ----------------------------------------------------------------------------
// cmdImportConfig
// ----------------------------------------------------------------------------

func TestCN1DaemCmdImportConfigMissingContent(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdImportConfig(json.RawMessage(`{"protocol":"wireguard"}`))
	if resp.Success {
		t.Fatal("expected failure when content is missing")
	}
}

func TestCN1DaemCmdImportConfigCannotDetectProtocol(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdImportConfig(json.RawMessage(`{"content":"not a recognizable vpn config"}`))
	if resp.Success {
		t.Fatal("expected failure when protocol cannot be detected")
	}
}

func TestCN1DaemCmdImportConfigWireGuardExplicitProtocol(t *testing.T) {
	d := cn1daemNewDaemon()
	t.Cleanup(func() {
		_ = os.Remove(statePath("privycs0.conf"))
		_ = os.Remove(statePath("active-protocol"))
		_ = os.Remove(statePath("connect.json"))
	})

	params := json.RawMessage(`{"protocol":"wireguard","content":"[Interface]\nPrivateKey=abc\n","filename":"test.conf"}`)
	resp := d.cmdImportConfig(params)
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
	if d.enrollment == nil {
		t.Error("expected enrollment state to be created")
	}
}

func TestCN1DaemCmdImportConfigAutoDetectOpenVPN(t *testing.T) {
	d := cn1daemNewDaemon()
	t.Cleanup(func() {
		_ = os.Remove(statePath("privycs0.ovpn"))
		_ = os.Remove(statePath("active-protocol"))
		_ = os.Remove(statePath("connect.json"))
	})

	params := json.RawMessage(`{"content":"remote vpn.example.com 1194\n<ca>\n</ca>\n","filename":"test.ovpn"}`)
	resp := d.cmdImportConfig(params)
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
}

// ----------------------------------------------------------------------------
// cmdGetLogs / cmdGetGateways
// ----------------------------------------------------------------------------

func TestCN1DaemCmdGetLogsNoFile(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdGetLogs()
	if !resp.Success {
		t.Fatalf("expected success, got error %q", resp.Error)
	}
	if resp.Data == nil {
		t.Error("expected non-nil Data")
	}
}

func TestCN1DaemCmdGetGatewaysNotEnrolled(t *testing.T) {
	d := cn1daemNewDaemon()
	resp := d.cmdGetGateways(context.Background())
	if resp.Success {
		t.Fatal("expected failure when not enrolled")
	}
}

// ----------------------------------------------------------------------------
// loadActiveProtocol / saveActiveProtocol
// ----------------------------------------------------------------------------

func TestCN1DaemLoadActiveProtocolMissing(t *testing.T) {
	_ = os.Remove(statePath("active-protocol"))
	if got := loadActiveProtocol(); got != "" {
		t.Errorf("loadActiveProtocol() = %q, want empty", got)
	}
}

func TestCN1DaemSaveAndLoadActiveProtocol(t *testing.T) {
	t.Cleanup(func() { _ = os.Remove(statePath("active-protocol")) })

	saveActiveProtocol("wireguard")
	if got := loadActiveProtocol(); got != "wireguard" {
		t.Errorf("loadActiveProtocol() = %q, want wireguard", got)
	}

	saveActiveProtocol("openvpn")
	if got := loadActiveProtocol(); got != "openvpn" {
		t.Errorf("loadActiveProtocol() = %q, want openvpn", got)
	}
}
