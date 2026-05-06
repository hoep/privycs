package main

import (
	"sync"
)

// overlayAppliedState tracks the most recently dispatched overlay routing
// configuration per shielded client. Lets the connect/auto-routing handlers
// no-op when nothing has actually changed since the last setup.
//
// The cache lives in process memory only (no DB persistence). Trade-off:
//   - Gateway restart resets the cache, so the first peer_connected after
//     restart always re-runs setup. That's correct — agent state may have
//     changed during downtime, and re-running idempotent setup is cheap.
//   - Agent disconnect intentionally does NOT clear the cache: when the
//     agent reconnects and replays peer_connected events, we want to skip
//     the setup commands if state matches, not blindly re-issue them.
//   - Single-process gateway only. If we ever shard, this needs DB-backed
//     state (peer_routing_rules.last_applied_*).
//
// Why this exists: each setup_*_overlay_client_routing the gateway sends to
// the agent triggers a `flush + replace` on the per-client routing table.
// During the 2–10 s rebuild window the table is half-built and active TCP
// connections see SYN/ACK drops. Mobile carrier NAT churns endpoint ports
// every 30–90 s, the agent reported each as "peer reconnected", the gateway
// re-ran auto-routing with the *same* exit decision, and the user saw
// repeated 2–10 s "no internet" outages. Observed 2026-05-06 with Alice-
// Android-Shielded.
type overlayAppliedState struct {
	mu sync.Mutex
	// Keyed by stable client identity. WireGuard: "wg:<peer_id>". IPSec:
	// "ipsec:<connection_id>". OpenVPN: "ovpn:<client_id>". Cross-protocol
	// is keyed by the client side, not the exit.
	state map[string]appliedRoutingDecision
}

type appliedRoutingDecision struct {
	// ExitProtocol identifies which exit type was chosen (wireguard, ipsec,
	// openvpn). Different protocols use different exit-ID namespaces, so we
	// must include the protocol to disambiguate.
	ExitProtocol string
	ExitID       int
	// VIPv4 / VIPv6 are the client-side virtual IPs the agent installs source
	// rules for. A VIP change MUST force a re-apply (the source rule itself
	// has to be torn down and re-added with the new IP).
	VIPv4 string
	VIPv6 string
}

func newOverlayAppliedState() *overlayAppliedState {
	return &overlayAppliedState{state: make(map[string]appliedRoutingDecision)}
}

// Process-wide singleton. Lifetime = gateway process lifetime; reset on
// process restart, which is the desired behavior (after restart, agent
// state is unknown so we should re-apply the first time).
var globalOverlayAppliedState = newOverlayAppliedState()

// matchesAndApply returns true when the proposed decision matches the last
// applied one for this client (caller can safely skip the agent command).
// When it returns false, it stores the proposed decision as the new "last
// applied" — the caller is committing to dispatch the setup command.
func (c *overlayAppliedState) matchesAndApply(key string, proposed appliedRoutingDecision) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	prev, exists := c.state[key]
	if exists && prev == proposed {
		return true
	}
	c.state[key] = proposed
	return false
}

// invalidate clears the cached state for a client. Called when we know the
// agent-side state has been torn down (peer_disconnected, ipsec_client_
// disconnected, manual remove via API), so the next setup must run fresh.
func (c *overlayAppliedState) invalidate(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.state, key)
}
