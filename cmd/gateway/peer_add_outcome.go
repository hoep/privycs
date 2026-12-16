package main

import "time"

// The peer create endpoint answered "Peer created successfully" as soon as
// the command was sent, before the site had confirmed anything: during a
// network outage it said so in 76 ms for a peer the site never received. It
// now waits briefly for the site and says what it knows.

// peerAddConfirmWait is how long the create request waits for the site.
var peerAddConfirmWait = 8 * time.Second

type peerAddOutcome struct {
	applied bool   // the site confirmed the peer
	pending bool   // no answer yet; the gateway sends it again if needed
	warning string // what the console should tell the user when not applied
}

// waitPeerAddOutcome waits up to wait for the tracked peer.add to finish.
func waitPeerAddOutcome(cmd *Command, wait time.Duration) peerAddOutcome {
	if cmd == nil {
		return peerAddOutcome{pending: true, warning: "The site has not confirmed the peer yet. It is sent again automatically if needed."}
	}
	deadline := time.Now().Add(wait)
	for !cmd.IsTerminal() && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
	switch cmd.GetState() {
	case CommandStateSuccess:
		return peerAddOutcome{applied: true}
	case CommandStateFailed:
		cmd.mu.RLock()
		reason := cmd.ErrorMessage
		cmd.mu.RUnlock()
		if reason == "" {
			reason = "no reason given"
		}
		return peerAddOutcome{warning: "The site did not accept the peer (" + reason + "). It is saved in the console but not active on the site."}
	default:
		return peerAddOutcome{pending: true, warning: "The site has not confirmed the peer yet. It is sent again automatically if needed."}
	}
}
