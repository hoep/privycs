package main

import (
	"testing"
	"time"
)

// A peer that reports more often than the debounce time must still commit a
// confirmed change: confirming reports keep the timer running.
func TestHandleStatusChange_ConfirmingReportsDoNotRestartTimer(t *testing.T) {
	psm := psmCovNew()
	psm.connectionDebounceTime = 150 * time.Millisecond
	psm.healthDebounceTime = 150 * time.Millisecond
	key := "peer:agent-1|wgRouter1|KEY"
	psm.peerStates[key] = &PeerStatusState{IsConnected: false, HealthStatus: "offline"}
	cur := &PeerStatusState{IsConnected: false, HealthStatus: "offline"}

	deadline := time.Now().Add(600 * time.Millisecond)
	committed := false
	for time.Now().Before(deadline) {
		psm.handleStatusChange(key, cur, true, "healthy", nil, nil, true, true)
		time.Sleep(40 * time.Millisecond) // faster than the debounce
		psm.peerStatesMu.RLock()
		committed = psm.peerStates[key].IsConnected
		psm.peerStatesMu.RUnlock()
		if committed {
			break
		}
	}
	if !committed {
		t.Fatal("return to online never committed while reports kept confirming it")
	}
}

// A report with a DIFFERENT target restarts the debounce for the new target.
func TestHandleStatusChange_NewTargetRestartsTimer(t *testing.T) {
	psm := psmCovNew()
	psm.connectionDebounceTime = time.Hour
	psm.healthDebounceTime = time.Hour
	key := "peer:agent-1|wg0|KEY"
	cur := &PeerStatusState{IsConnected: true, HealthStatus: "healthy"}
	psm.handleStatusChange(key, cur, true, "degraded", nil, nil, false, true)
	first := psm.pendingChanges[key].StabilizeTimer
	lat := 12.5
	psm.handleStatusChange(key, cur, true, "degraded", &lat, nil, false, true)
	if psm.pendingChanges[key].StabilizeTimer != first || psm.pendingChanges[key].LatencyMs != 12.5 {
		t.Error("a confirming report must keep the timer and only refresh latency")
	}
	psm.handleStatusChange(key, cur, false, "offline", nil, nil, true, true)
	p := psm.pendingChanges[key]
	if p.StabilizeTimer == first || p.NewConnected || p.NewHealth != "offline" {
		t.Errorf("a new target must restart the timer: %+v", p)
	}
	p.StabilizeTimer.Stop()
}

// One report without a handshake, followed by a normal one, is no outage: the
// waiting change is withdrawn. An outage that lasts is still committed.
func TestUpdatePeerStatus_ShortInterruptionIsNotCommitted(t *testing.T) {
	psm := psmCovNew()
	psm.connectionDebounceTime = 50 * time.Millisecond
	psm.healthDebounceTime = 50 * time.Millisecond
	lost := make(chan string, 2)
	psm.onConnectionLost = func(_, name string) { lost <- name }
	key := psm.getPeerKey("site-1", "VIENNA", "KEY", "", false)
	psm.peerStates[key] = &PeerStatusState{AgentID: "site-1", InterfaceName: "VIENNA", IsConnected: true, HealthStatus: "healthy"}
	report := func(connected bool) {
		now := time.Now()
		psm.UpdatePeerStatus(SourceTrafficHandler, "site-1", "VIENNA", "KEY", "", false, connected, "", nil, &now, true)
	}

	report(false)
	report(true)
	select {
	case <-lost:
		t.Fatal("a short interruption was reported as a lost connection")
	case <-time.After(300 * time.Millisecond):
	}

	report(false)
	report(false)
	select {
	case <-lost:
	case <-time.After(5 * time.Second):
		t.Fatal("a lasting outage was not reported")
	}
}
