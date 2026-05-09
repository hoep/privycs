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
//   - Agent reconnect (WS-disconnect → reconnect) ALSO invalidates the
//     cache for that agent's entries. Earlier versions kept the cache
//     across agent reconnects under the assumption that agent state is
//     persistent, but that turned out to be wrong: a setup command sent
//     to an agent whose WS dies before delivery never reaches the
//     iptables / ip rule installer, the agent reconnects with no
//     overlay-routing for that client, the gateway's cache says "already
//     sent, skip", and the client traffic falls back to the gateway's
//     main table — exits via the gateway's own public IP instead of the
//     overlay exit. Observed 2026-05-09 with a MacBook IPSec client. The
//     hook lives in RegisterAgent (agent_manager.go); InvalidateForAgent
//     is the entry point.
//   - Single-process gateway only. If we ever shard, this needs DB-backed
//     state (peer_routing_rules.last_applied_*).
//
// Why this exists at all: each setup_*_overlay_client_routing the gateway
// sends to the agent triggers a `flush + replace` on the per-client
// routing table. During the 2–10 s rebuild window the table is half-
// built and active TCP connections see SYN/ACK drops. Mobile carrier NAT
// churns endpoint ports every 30–90 s, the agent reported each as "peer
// reconnected", the gateway re-ran auto-routing with the *same* exit
// decision, and the user saw repeated 2–10 s "no internet" outages.
// Observed 2026-05-06 with an Android client. The same dedup property
// has to be kept; we just additionally honour agent-state-loss now.
type overlayAppliedState struct {
	mu sync.Mutex
	// Keyed by stable client identity. WireGuard: "wg:<peer_id>". IPSec:
	// "ipsec:<connection_id>". OpenVPN: "ovpn:<client_id>". Cross-protocol
	// is keyed by the client side, not the exit.
	state map[string]appliedRoutingDecision
}

type appliedRoutingDecision struct {
	// AgentID identifies the agent process the setup was dispatched to.
	// Used by InvalidateForAgent to clear all entries for an agent that
	// has just reconnected — the agent's iptables/route state is unknown
	// after a fresh WS connect, so any prior "applied" cache entry for
	// it must be re-evaluated. Empty value means "legacy entry from a
	// pre-this-feature dispatch"; InvalidateForAgent treats those as
	// agent-unscoped and leaves them (they'll be replaced on the next
	// matchesAndApply with the same key).
	AgentID string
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

// InvalidateForAgent clears every cache entry that was last dispatched to
// the given agent. Called from RegisterAgent on every WS connect (whether
// genuinely new or a re-auth) — the assumption is that an agent's
// iptables / ip rule / per-client-table state is unknown after a fresh
// WS connect, so any prior "applied" decision must be re-evaluated and
// re-sent. Idempotent: walks the map once, drops matches.
//
// Entries with empty AgentID are pre-feature legacy entries and are
// LEFT alone — they have no agent context, and forcing them to be
// invalidated for every agent's reconnect would defeat the dedup
// purpose. Such entries are short-lived in practice: the next
// matchesAndApply call with the same key replaces the value with one
// that DOES carry AgentID.
//
// O(N) over N = process-wide number of cached client decisions. Even
// in large deployments this is a few thousand at most; the lock is
// held for under a millisecond.
func (c *overlayAppliedState) InvalidateForAgent(agentID string) int {
	if agentID == "" {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	dropped := 0
	for key, value := range c.state {
		if value.AgentID == agentID {
			delete(c.state, key)
			dropped++
		}
	}
	return dropped
}
