package main

import (
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// A site without CrowdSec: the whitelist sync writes nothing for CrowdSec,
// reloads nothing and answers success with crowdsec_installed=false (so the
// automatic sync on reconnect raises no alarm, and a manual sync can tell the
// operator). Every command is faked; anything but the two presence checks is
// an error.
func TestHandleWhitelistSync_CrowdSecNotInstalled(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		call := name + " " + strings.Join(args, " ")
		if call == "which cscli" || call == "which suricata" {
			return exec.Command("false")
		}
		t.Errorf("unexpected host command: %s", call)
		return exec.Command("false")
	}
	w := &WebSocketAgent{
		config:         &GatewayClientConfig{AgentID: "wl-agent"},
		prioritySendCh: make(chan []byte, 4),
	}
	err := w.handleWhitelistSync(map[string]interface{}{
		"sync_id": "s1",
		"entries": []interface{}{map[string]interface{}{"ip_address": "10.10.10.93", "cidr_notation": "10.10.10.93/32"}},
	})
	if !errors.Is(err, errWhitelistNoCrowdSec) {
		t.Fatalf("want errWhitelistNoCrowdSec, got %v", err)
	}
	if res := (&WebSocketAgent{}).whitelistCommandResult(err); !res.Success {
		t.Errorf("a site without CrowdSec is not a failed command: %+v", res)
	}
	select {
	case data := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			t.Fatal(err)
		}
		if msg.Type != "whitelist_sync_response" || msg.Data["success"] != true || msg.Data["crowdsec_installed"] != false {
			t.Errorf("response: %+v", msg.Data)
		}
	default:
		t.Fatal("no response sent")
	}
}

// With CrowdSec installed, a unit test must never reach the live parser
// write and the CrowdSec reload.
func TestHandleWhitelistSync_HostApplyDisabledInTests(t *testing.T) {
	if whitelistHostApplyEnabled {
		t.Fatal("whitelistHostApplyEnabled must be false in tests")
	}
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "which" {
			return exec.Command("true") // CrowdSec present
		}
		t.Errorf("unexpected host command: %s %v", name, args)
		return exec.Command("false")
	}
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "wl-agent"}, prioritySendCh: make(chan []byte, 4)}
	if err := w.handleWhitelistSync(map[string]interface{}{"sync_id": "s2", "entries": []interface{}{}}); err == nil {
		t.Fatal("expected the test lock to stop the host apply")
	}
}
