package main

import (
	"testing"
	"time"

	"github.com/hoep/privycs/cmd/gateway/workers"
)

// TestP2GateCoreConsDeriveMasterKeyFromMachineIDIsStableAndHex verifies the
// derived master key is deterministic across calls (same machine -> same
// key) and is a valid 64-character (SHA-256) hex string.
func TestP2GateCoreConsDeriveMasterKeyFromMachineIDIsStableAndHex(t *testing.T) {
	k1 := deriveMasterKeyFromMachineID()
	k2 := deriveMasterKeyFromMachineID()

	if k1 == "" {
		t.Fatal("expected a non-empty derived key")
	}
	if k1 != k2 {
		t.Fatalf("expected deterministic key, got %q then %q", k1, k2)
	}
	if len(k1) != 64 {
		t.Fatalf("expected a 64-character hex-encoded sha256 sum, got length %d", len(k1))
	}
	for _, c := range k1 {
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')
		if !isHex {
			t.Fatalf("expected lowercase hex output, got char %q in %q", c, k1)
		}
	}
}

// TestP2GateCoreConsRegisterExitHealthChangeCallbackNoDBManager verifies
// registerExitHealthChangeCallback wires up the MTU fragmentation handler
// and does not panic when dbManager is nil (the DatabaseManager-specific
// registration branch is simply skipped).
func TestP2GateCoreConsRegisterExitHealthChangeCallbackNoDBManager(t *testing.T) {
	g := &Gateway{}

	g.registerExitHealthChangeCallback()

	if g.mtuFragHandler == nil {
		t.Fatal("expected mtuFragHandler to be initialized")
	}
}

// TestP2GateCoreConsSetExitHealthRerouterWrongTypeIsIgnored verifies passing
// a value that isn't *workers.OverlayExitHealthRerouter is a safe no-op.
func TestP2GateCoreConsSetExitHealthRerouterWrongTypeIsIgnored(t *testing.T) {
	g := &Gateway{}

	g.SetExitHealthRerouter("not-a-rerouter")

	if g.exitHealthRerouter != nil {
		t.Fatal("expected exitHealthRerouter to remain nil for a wrong-typed argument")
	}
}

// TestP2GateCoreConsSetExitHealthRerouterCorrectTypeIsStored verifies the
// rerouter field is set when given the correct concrete type.
func TestP2GateCoreConsSetExitHealthRerouterCorrectTypeIsStored(t *testing.T) {
	g := &Gateway{}
	r := workers.NewOverlayExitHealthRerouter(nil, nil)

	g.SetExitHealthRerouter(r)

	if g.exitHealthRerouter != r {
		t.Fatal("expected exitHealthRerouter to be set to the provided rerouter")
	}
}

// TestP2GateCoreConsBroadcastExitHealthChangeNoDBManagerNoPanic verifies
// broadcastExitHealthChange completes without panicking when there are no
// frontend/browser clients and dbManager is nil (logExitHealthChangeEvent's
// DB write is skipped in that case).
func TestP2GateCoreConsBroadcastExitHealthChangeNoDBManagerNoPanic(t *testing.T) {
	g := &Gateway{}
	event := ExitHealthChangeEvent{
		PeerName:  "NL-Test-Exit",
		PeerID:    1,
		OldStatus: "healthy",
		NewStatus: "unhealthy",
		LatencyMs: 12.5,
		Timestamp: time.Now(),
	}

	g.broadcastExitHealthChange(event)
}
