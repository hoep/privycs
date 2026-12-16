package main

import (
	"strings"
	"testing"
	"time"
)

func peerAddCmdIn(state CommandState, errMsg string) *Command {
	cmd := NewCommand(CommandTypePeerAdd, CommandPayload{}, "site-1", "u", "admin")
	cmd.State = state
	cmd.ErrorMessage = errMsg
	return cmd
}

func TestWaitPeerAddOutcome(t *testing.T) {
	if o := waitPeerAddOutcome(peerAddCmdIn(CommandStateSuccess, ""), time.Second); !o.applied || o.warning != "" {
		t.Fatalf("confirmed: %+v", o)
	}
	o := waitPeerAddOutcome(peerAddCmdIn(CommandStateFailed, "invalid key"), time.Second)
	if o.applied || o.pending || !strings.Contains(o.warning, "invalid key") {
		t.Fatalf("refused: %+v", o)
	}
	o = waitPeerAddOutcome(peerAddCmdIn(CommandStateTimedOut, ""), time.Second)
	if o.applied || !o.pending || !strings.Contains(o.warning, "sent again") {
		t.Fatalf("timed out: %+v", o)
	}
	start := time.Now()
	o = waitPeerAddOutcome(peerAddCmdIn(CommandStatePending, ""), 300*time.Millisecond)
	if o.applied || !o.pending || time.Since(start) < 250*time.Millisecond {
		t.Fatalf("pending must wait and then report unconfirmed: %+v after %v", o, time.Since(start))
	}
	if o := waitPeerAddOutcome(nil, time.Second); o.applied || !o.pending {
		t.Fatalf("nil: %+v", o)
	}
}
