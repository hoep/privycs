package main

import (
	"testing"
	"time"
)

// A new exit is reported once, as soon as it carries traffic, and only when the
// command that started it worked.
func TestCheckNewExit(t *testing.T) {
	pause, probe := newExitCheckPause, newExitProbe
	t.Cleanup(func() { newExitCheckPause, newExitProbe = pause, probe })
	newExitCheckPause = time.Millisecond

	type call struct {
		kind, name string
		id         int
	}
	calls := make(chan call, 50)
	healthyAfter := 3
	n := 0
	newExitProbe = func(_ *PeerHealthReporter, kind, name string, id int) PeerHealthEntry {
		n++
		calls <- call{kind, name, id}
		if n >= healthyAfter {
			return PeerHealthEntry{PeerName: name, HealthStatus: "healthy"}
		}
		return PeerHealthEntry{PeerName: name, HealthStatus: "offline"}
	}
	w := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "a"}}
	w.peerHealthReporter = NewPeerHealthReporter(w, time.Hour)

	w.peerHealthReporter.reportNewExit("wireguard", "VIENNA", 7)
	// The fourth one takes the latency without the setup of the tunnel.
	if len(calls) != 4 {
		t.Fatalf("%d checks, want 4: stop when healthy", len(calls))
	}
	if c := <-calls; c != (call{"wireguard", "VIENNA", 7}) {
		t.Errorf("checked %+v", c)
	}

	for len(calls) > 0 {
		<-calls
	}
	n, healthyAfter = 0, 1000
	w.peerHealthReporter.reportNewExit("openvpn", "PARIS", 8)
	if len(calls) != newExitCheckAttempts {
		t.Errorf("%d checks of an exit that stays offline", len(calls))
	}

	for len(calls) > 0 {
		<-calls
	}
	n, healthyAfter = 0, 1
	failed := &CommandResult{Success: false}
	if got := w.checkNewExit("wireguard", map[string]interface{}{"peer_name": "X"}, failed); got != failed {
		t.Error("the command's result was changed")
	}
	w.checkNewExit("openvpn", map[string]interface{}{"exit_name": "PARIS", "exit_id": 8.0}, &CommandResult{Success: true})
	for i := 0; i < 2; i++ { // healthy at once, then the latency
		select {
		case c := <-calls:
			if c != (call{"openvpn", "PARIS", 8}) {
				t.Errorf("checked %+v", c)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the started exit was not checked")
		}
	}
	close(w.peerHealthReporter.stopCh)
}
