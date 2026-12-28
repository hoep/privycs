package main

// Coverage tests for exit_recovery_worker.go (P3 batch).
//
// Covers:
//   Start / Stop -- lifecycle no-ops (goroutine started/stopped immediately,
//                   never reaches the 1-minute ticker tick)
//   recoverExit  -- asks the site of the exit and counts the attempts

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

// CONTRACT PIN: Start() must launch the recovery loop and Stop() must be
// able to shut it down promptly (closes stopChan, the loop's select picks
// it up immediately since the ticker only fires after 1 minute).
func TestP3ExitRecoWorkStartStop(t *testing.T) {
	w := NewExitRecoveryWorker(nil, nil)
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

// The restart is done by the site the exit runs on, never by the gateway itself.
func TestP3ExitRecoWorkRecoverExitAsksTheSite(t *testing.T) {
	var asked []string
	var answer error
	w := NewExitRecoveryWorker(nil, func(agentID, exitType, exitName string) error {
		asked = append(asked, agentID+"/"+exitType+"/"+exitName)
		return answer
	})
	attempt := &RecoveryAttempt{ExitType: "wireguard", AgentID: "site-b", PeerName: "EXIT-1"}

	answer = errors.New("no connectivity")
	w.recoverExit(attempt)
	if attempt.Attempts != 1 || attempt.LastAttempt.IsZero() || !attempt.LastSuccess.IsZero() {
		t.Errorf("after a failure: %+v", attempt)
	}

	// a site that is offline says nothing about the exit
	answer = fmt.Errorf("agent site-b not connected: %w", ErrAgentNotFound)
	w.recoverExit(attempt)
	if attempt.Attempts != 1 {
		t.Errorf("an offline site was counted: %d attempts", attempt.Attempts)
	}

	answer = nil
	w.recoverExit(attempt)
	if attempt.Attempts != 0 || attempt.LastSuccess.IsZero() {
		t.Errorf("after a success: %+v", attempt)
	}
	if len(asked) != 3 || asked[0] != "site-b/wireguard/EXIT-1" {
		t.Errorf("asked %v", asked)
	}
}
