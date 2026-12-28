package main

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// newRecoverAgent has one exit of each protocol, and one of each switched off.
func newRecoverAgent(t *testing.T) (*WebSocketAgent, *[]string) {
	t.Helper()
	wg := NewOverlayState("site-r")
	wg.Namespaces["WG-1"] = &OverlayNamespaceEntry{PeerName: "WG-1", PeerID: 5, Autostart: true}
	wg.Namespaces["WG-OFF"] = &OverlayNamespaceEntry{PeerName: "WG-OFF", PeerID: 6}
	ovpn := NewOvpnOverlayState("site-r")
	ovpn.SetExit(&OvpnOverlayExitEntry{ExitName: "OV-1", ExitID: 7, Autostart: true, RetryCount: 4})
	ovpn.SetExit(&OvpnOverlayExitEntry{ExitName: "OV-OFF", ExitID: 8})

	w := &WebSocketAgent{}
	w.overlayHealthRecovery = NewOverlayHealthRecovery(wg, &OverlayStartupManager{state: wg}, time.Hour)
	w.ovpnOverlayHealthRecovery = NewOvpnOverlayHealthRecovery(ovpn, nil, time.Hour)

	var ran []string
	uc5OvlHealthSwapExec(t, func(joined, _ string, _ []string) *exec.Cmd {
		ran = append(ran, joined)
		return uc5OvlHealthOK() // "ip netns list" is empty: no namespace exists
	})
	return w, &ran
}

func TestRecoverOverlayExit_RefusesWhatItMustNotTouch(t *testing.T) {
	w, ran := newRecoverAgent(t)
	for _, c := range []struct{ exitType, name, want string }{
		{"wireguard", "", "exit_name is required"},
		{"ipsec", "X", "cannot recover"},
		{"wireguard", "GONE", "not known"},
		{"openvpn", "GONE", "not known"},
		{"wireguard", "WG-OFF", "switched off"},
		{"openvpn", "OV-OFF", "switched off"},
	} {
		res := w.executeCommand("recover_overlay_exit", map[string]interface{}{"exit_type": c.exitType, "exit_name": c.name})
		if res.Success || !strings.Contains(res.Error, c.want) {
			t.Errorf("%s %q: %+v, want an error with %q", c.exitType, c.name, res, c.want)
		}
	}

	// the periodic check works on the exits right now
	w.overlayHealthRecovery.cycle.Lock()
	w.ovpnOverlayHealthRecovery.cycle.Lock()
	if err := w.overlayHealthRecovery.RecoverOne("WG-1"); err != errRecoveryRunning {
		t.Errorf("wireguard: %v", err)
	}
	if err := w.ovpnOverlayHealthRecovery.RecoverOne("OV-1"); err != errRecoveryRunning {
		t.Errorf("openvpn: %v", err)
	}
	if len(*ran) != 0 {
		t.Errorf("commands were run: %v", *ran)
	}
}

// An exit that carries traffic again must not be restarted: that would
// disconnect every device on it.
func TestRecoverOverlayExit_LeavesAHealthyExitAlone(t *testing.T) {
	w, ran := newRecoverAgent(t)
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = func(context.Context, string, ...string) *exec.Cmd { return uc5OvlHealthOK() }

	if err := w.ovpnOverlayHealthRecovery.RecoverOne("OV-1"); err != nil {
		t.Fatal(err)
	}
	if e, _ := w.ovpnOverlayHealthRecovery.state.GetExit("OV-1"); e.Status != "active" || e.RetryCount != 0 {
		t.Errorf("entry: %+v", e)
	}
	if len(*ran) != 0 {
		t.Errorf("restarted: %v", *ran)
	}
}

// Without its namespace "wg-quick up" can never work: the exit is started from
// scratch. Here that fails too, for lack of a subnet from the gateway.
func TestRecoverOverlayExit_RebuildsAMissingNamespace(t *testing.T) {
	w, ran := newRecoverAgent(t)
	err := w.overlayHealthRecovery.RecoverOne("WG-1")
	if err == nil || !strings.Contains(err.Error(), "no Gateway subnet") {
		t.Errorf("err = %v", err)
	}
	if e, _ := w.overlayHealthRecovery.state.GetNamespace("WG-1"); e.RetryCount != 1 || e.LastStart.IsZero() {
		t.Errorf("entry: %+v", e)
	}
	for _, c := range *ran {
		if strings.Contains(c, "wg-quick") {
			t.Errorf("tried a restart without a namespace: %s", c)
		}
	}
}
