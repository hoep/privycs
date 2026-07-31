package main

import (
	"errors"
	"fmt"
	"testing"
)

// A routing dispatch fails in one of three ways and only two of them may be
// retried. Getting that classification wrong is not cosmetic: treating a
// transport failure as final drops a client's routing silently, which is how a
// gateway restart left an OpenVPN client without its bypass networks while the
// client stayed connected and looked healthy.

func TestDispatchClassification_TransportFailuresRetry(t *testing.T) {
	t.Parallel()
	// Each of these is raised BEFORE the agent could act, so nothing ran and a
	// retry cannot do harm. The first case is the exact error from the incident.
	cases := []string{
		"agent agent-privycs-dev did not apply update_overlay_client_bypass_networks: failed to send command: connection closed",
		"agent agent-privycs-dev not connected",
		"failed to send command: use of closed network connection",
		"failed to send command: write tcp 127.0.0.1:8090->127.0.0.1:5000: broken pipe",
		"failed to send command: websocket: close sent",
	}
	for _, msg := range cases {
		err := errors.New(msg)
		if !isTransportFailure(err) {
			t.Errorf("not classified as transport failure: %q", msg)
		}
		if !isRetryableDispatchError(err) {
			t.Errorf("transport failure must be retried: %q", msg)
		}
	}
}

func TestDispatchClassification_TimeoutsStillRetry(t *testing.T) {
	t.Parallel()
	// The pre-existing behaviour must survive the change.
	err := fmt.Errorf("agent x did not apply cmd: command timeout after 30s")
	if !isCommandTimeout(err) {
		t.Error("timeout no longer recognised")
	}
	if !isRetryableDispatchError(err) {
		t.Error("timeout must stay retryable")
	}
	if isTransportFailure(err) {
		t.Error("a timeout means the agent DID receive the command -- not a transport failure")
	}
}

func TestDispatchClassification_ApplyFailuresDoNotRetry(t *testing.T) {
	t.Parallel()
	// The agent ran the command and said why it failed. Repeating it reproduces
	// the same failure and delays the alert the operator actually needs.
	cases := []string{
		"agent x did not apply cmd: agent command failed: client_ip required for overlay client bypass networks",
		"agent x did not apply cmd: agent command failed without error message",
		"agent x did not apply cmd: empty response from agent",
	}
	for _, msg := range cases {
		err := errors.New(msg)
		if isRetryableDispatchError(err) {
			t.Errorf("apply failure must not be retried: %q", msg)
		}
	}
}

func TestDispatchClassification_AgentErrorQuotingASocketMessageStaysFinal(t *testing.T) {
	t.Parallel()
	// The agent's own error text is attacker-adjacent free text: it can quote
	// anything, including the words we match transport failures on. The
	// "agent command failed" prefix is what the gateway controls, so it decides.
	err := errors.New("agent x did not apply cmd: agent command failed: iptables: connection closed by peer")
	if isTransportFailure(err) {
		t.Error("an agent-reported failure must never be reclassified as transport, whatever it quotes")
	}
	if isRetryableDispatchError(err) {
		t.Error("an agent-reported failure must stay final")
	}
}

func TestDispatchClassification_NilAndUnknownErrors(t *testing.T) {
	t.Parallel()
	if isRetryableDispatchError(nil) || isTransportFailure(nil) || isCommandTimeout(nil) {
		t.Error("a nil error is a success, not a retryable failure")
	}
	// An error nobody anticipated is treated as final: retrying an unknown
	// condition risks looping on something that will never succeed, and the
	// intent store plus reconnect reconciliation are the safety net for it.
	unknown := errors.New("something nobody has seen before")
	if isRetryableDispatchError(unknown) {
		t.Error("unknown errors must not be retried by default")
	}
}
