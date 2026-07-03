package main

// Coverage tests for exit_recovery_worker.go (P3 batch).
//
// Covers:
//   Start / Stop -- lifecycle no-ops (goroutine started/stopped immediately,
//                   never reaches the 1-minute ticker tick)
//   recoverExit  -- the namespace=="" short-circuit in both the WireGuard
//                   and OpenVPN recovery branches, which returns false
//                   before any exec.Command/DB call

import (
	"testing"
	"time"
)

// CONTRACT PIN: Start() must launch the recovery loop and Stop() must be
// able to shut it down promptly (closes stopChan, the loop's select picks
// it up immediately since the ticker only fires after 1 minute).
func TestP3ExitRecoWorkStartStop(t *testing.T) {
	w := NewExitRecoveryWorker(nil)
	w.Start()

	done := make(chan struct{})
	go func() {
		w.Stop()
		close(done)
	}()

	select {
	case <-done:
		// stopped promptly, as expected
	case <-time.After(5 * time.Second):
		t.Fatal("Stop() did not return promptly after Start()")
	}
}

// CONTRACT PIN: recoverExit for a "wireguard" attempt with an empty
// namespace must short-circuit to failure without touching the network or
// filesystem (recoverWireGuardExit's `if namespace == "" { return false }`
// guard), and must still record the attempt bookkeeping fields.
func TestP3ExitRecoWorkRecoverExitWireGuardEmptyNamespace(t *testing.T) {
	w := NewExitRecoveryWorker(nil)
	attempt := &RecoveryAttempt{
		ExitType:  "wireguard",
		PeerName:  "test-peer",
		Namespace: "",
	}

	w.recoverExit(attempt)

	if attempt.Attempts != 1 {
		t.Errorf("want Attempts=1 after one failed recovery, got %d", attempt.Attempts)
	}
	if attempt.LastAttempt.IsZero() {
		t.Error("LastAttempt should be set after recoverExit runs")
	}
	if !attempt.LastSuccess.IsZero() {
		t.Error("LastSuccess should remain zero on a failed recovery")
	}
}

// Same guard, but for the OpenVPN branch (recoverOpenVPNExit's
// `if namespace == "" { return false }`).
func TestP3ExitRecoWorkRecoverExitOpenVPNEmptyNamespace(t *testing.T) {
	w := NewExitRecoveryWorker(nil)
	attempt := &RecoveryAttempt{
		ExitType:  "openvpn",
		PeerName:  "test-exit",
		Namespace: "",
	}

	w.recoverExit(attempt)

	if attempt.Attempts != 1 {
		t.Errorf("want Attempts=1 after one failed recovery, got %d", attempt.Attempts)
	}
	if !attempt.LastSuccess.IsZero() {
		t.Error("LastSuccess should remain zero on a failed recovery")
	}
}
