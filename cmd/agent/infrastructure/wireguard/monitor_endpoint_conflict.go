package wireguard

import (
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Detection of one peer config used by two devices at the same time.
//
// WireGuard keeps exactly one endpoint per public key and sends to the
// address it last received an authenticated packet from. When two devices use
// the same key, the endpoint alternates between them (A -> B -> A -> B) and
// each device receives part of the other's traffic, which it drops. The user
// sees heavy packet loss on both devices; a single `wg show` looks normal.
//
// Carrier NAT also changes the endpoint, but it moves to NEW ports and rarely
// returns to an earlier one. The signal is therefore a RETURN to an endpoint
// already seen within the window, not a change as such. Wi-Fi <-> cellular
// switching produces at most one or two returns; endpointConflictReturns
// returns inside endpointConflictWindow does not happen without a second
// device.
const (
	endpointConflictWindow   = 10 * time.Minute
	endpointConflictReturns  = 3
	endpointConflictCooldown = 30 * time.Minute
)

// endpointFlapTracker holds the recent endpoint history of one peer.
type endpointFlapTracker struct {
	current      string
	seen         map[string]time.Time // endpoint -> last time it was current
	returns      []time.Time          // times the endpoint went back to a seen one
	lastReported time.Time
}

// observe records the peer's endpoint at time now and reports whether an
// endpoint conflict must be sent (threshold reached, outside the cooldown).
// The returned endpoints are the distinct ones in the window, for the report.
func (t *endpointFlapTracker) observe(endpoint string, now time.Time) (bool, []string) {
	if endpoint == "" || endpoint == "(none)" {
		return false, nil
	}
	if t.seen == nil {
		t.seen = make(map[string]time.Time)
	}
	cutoff := now.Add(-endpointConflictWindow)
	for ep, at := range t.seen {
		if at.Before(cutoff) {
			delete(t.seen, ep)
		}
	}
	kept := t.returns[:0]
	for _, at := range t.returns {
		if !at.Before(cutoff) {
			kept = append(kept, at)
		}
	}
	t.returns = kept

	if t.current != "" && endpoint != t.current {
		if _, seenBefore := t.seen[endpoint]; seenBefore {
			t.returns = append(t.returns, now)
		}
		t.seen[t.current] = now
	}
	t.current = endpoint
	t.seen[endpoint] = now

	if len(t.returns) < endpointConflictReturns || now.Sub(t.lastReported) < endpointConflictCooldown {
		return false, nil
	}
	t.lastReported = now
	endpoints := make([]string, 0, len(t.seen))
	for ep := range t.seen {
		endpoints = append(endpoints, ep)
	}
	return true, endpoints
}

// checkEndpointConflict feeds one poll result into the peer's tracker and
// returns the endpoints to report, or nil. Caller holds m.mu.
func (m *WireGuardMonitor) checkEndpointConflict(peerKey, endpoint string, now time.Time) []string {
	if m.endpointFlaps == nil {
		m.endpointFlaps = make(map[string]*endpointFlapTracker)
	}
	t, ok := m.endpointFlaps[peerKey]
	if !ok {
		t = &endpointFlapTracker{}
		m.endpointFlaps[peerKey] = t
	}
	if report, endpoints := t.observe(endpoint, now); report {
		return endpoints
	}
	return nil
}

// sendEndpointConflictEvent tells the gateway that a peer config is very likely
// in use on two devices at once.
func (m *WireGuardMonitor) sendEndpointConflictEvent(interfaceName, peerPublicKey string, endpoints []string, returns int) {
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		return
	}
	actualInterfaceName := interfaceName
	if strings.Contains(interfaceName, ":") {
		actualInterfaceName = strings.SplitN(interfaceName, ":", 2)[1]
	}
	message := GatewayMessage{
		Type:      "peer_endpoint_conflict",
		AgentID:   m.agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"interface_name":  actualInterfaceName,
			"peer_public_key": peerPublicKey,
			"endpoints":       endpoints,
			"returns":         returns,
			"window_seconds":  int(endpointConflictWindow.Seconds()),
		},
	}
	if err := wsAgent.SendMessage(message); err != nil {
		logger.Error("Failed to send peer_endpoint_conflict event: %v", err)
		return
	}
	logger.Warning("Peer on %s alternates between endpoints %v: config probably used by two devices",
		actualInterfaceName, endpoints)
}
