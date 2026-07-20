package main

import (
	"sync"
	"time"
)

// Peer connection detection for WireGuard / AmneziaWG.
//
// WireGuard is connectionless: the kernel exposes only a per-peer latest
// handshake time and cumulative rx/tx counters (via the wg/awg netlink dump) —
// there are NO connect/disconnect events to subscribe to. The previous logic
// derived "connected" purely from `handshake age < 3m`, which FLAPS: an active
// peer's handshake is only refreshed every couple of minutes, so its age
// repeatedly crosses the 3-minute line even while traffic flows.
//
// This tracker makes the RX counter the primary signal: a peer whose cumulative
// RX grew since the previous poll has demonstrably sent us traffic (data or a
// keepalive). Crucially the hysteresis is TIME-based, not poll-count-based: a
// peer with persistent-keepalive=25s only grows RX about every 25s, so between
// keepalives several fast polls see no RX delta. A consecutive-miss counter
// would flap there; a grace window longer than the keepalive interval does not,
// regardless of how often the collector polls. The handshake age is kept as a
// secondary signal so a freshly (re)connected peer is shown connected at once.

const (
	// handshakeActiveWindow: a handshake newer than this counts as connected on
	// its own — covers a fresh (re)connect and the first poll of a peer.
	handshakeActiveWindow = 3 * time.Minute

	// disconnectGrace: the FLOOR for how long a keepalive peer stays connected
	// after its last RX growth. The effective grace scales with the peer's own
	// keepalive interval (see keepaliveGrace) but never drops below this, so
	// jitter/loss cannot flap a peer. Kept well under handshakeActiveWindow so a
	// keepalive peer's disconnect is detected fast (D2) instead of waiting out the
	// 3-minute handshake window.
	disconnectGrace = 90 * time.Second

	// peerStatePruneAfter / peerStatePruneSize: bound the state map as peers come
	// and go.
	peerStatePruneAfter = time.Hour
	peerStatePruneSize  = 512
)

type peerConnState struct {
	prevRx       uint64
	lastRxSignal time.Time // last poll where cumulative RX grew
	lastTouch    time.Time
}

// peerConnectionTracker holds per-peer state across polls. Keyed by a caller-
// supplied identity (e.g. "<iface>|<pubkey>"). Safe for concurrent use.
type peerConnectionTracker struct {
	mu    sync.Mutex
	peers map[string]*peerConnState
}

var peerConnTracker = &peerConnectionTracker{peers: make(map[string]*peerConnState)}

// evaluatePeerConnected reports whether a peer is currently connected using the
// RX-counter-primary heuristic with a time-based grace. key uniquely identifies
// the peer; rxBytes is the current cumulative RX; handshake is the latest
// handshake (zero if never); keepaliveSeconds is the peer's persistent-keepalive
// interval (0 = none); now is the evaluation time.
//
// The keepalive setting is what makes fast disconnect detection possible without
// false positives:
//   - A peer WITH keepalive grows RX at least every keepaliveSeconds. Prolonged RX
//     silence therefore means it is gone, and we say so after keepaliveGrace --
//     NOT after the 3-minute handshake window (D2). A handshake newer than our last
//     RX signal is a genuine (re)connect and reconnects it immediately.
//   - A peer WITHOUT keepalive only grows RX on real traffic, so RX silence is not
//     a disconnect signal at all. Its handshake age is the only reliable indicator
//     -- slow, but physically unavoidable for an idle no-keepalive peer, so we keep
//     the handshake window for it and never mark an idle-but-up peer disconnected.
func (t *peerConnectionTracker) evaluatePeerConnected(key string, rxBytes uint64, handshake time.Time, keepaliveSeconds int, now time.Time) bool {
	handshakeFresh := !handshake.IsZero() && now.Sub(handshake) < handshakeActiveWindow

	t.mu.Lock()
	defer t.mu.Unlock()

	st, ok := t.peers[key]
	if !ok {
		// First observation: no previous RX to diff against, fall back to the
		// handshake recency for this one poll.
		st = &peerConnState{prevRx: rxBytes, lastTouch: now}
		if handshakeFresh {
			st.lastRxSignal = now
		}
		t.peers[key] = st
		t.pruneLocked(now)
		return handshakeFresh
	}

	st.lastTouch = now
	rxGrew := rxBytes > st.prevRx
	st.prevRx = rxBytes
	if rxGrew {
		st.lastRxSignal = now
		return true
	}

	// No RX growth this poll.
	if keepaliveSeconds <= 0 {
		// No keepalive: RX absence is not a disconnect signal; only handshake age is.
		return handshakeFresh
	}
	if st.lastRxSignal.IsZero() {
		// Keepalive peer we have not yet seen send RX (first polls after connect):
		// fall back to handshake recency until the first keepalive arrives.
		return handshakeFresh
	}
	// A handshake strictly newer than our last RX signal is a genuine (re)connect
	// (a dead peer's handshake is frozen at or before its last RX, so this stays
	// false for it). Treat the reconnect as a fresh signal.
	if handshakeFresh && handshake.After(st.lastRxSignal) {
		st.lastRxSignal = now
		return true
	}
	return now.Sub(st.lastRxSignal) < keepaliveGrace(keepaliveSeconds)
}

// keepaliveGrace bounds how long a keepalive peer stays connected without an RX
// signal: enough to bridge a few missed keepalives (jitter/loss) at the peer's own
// interval, floored at disconnectGrace, and always far below handshakeActiveWindow.
func keepaliveGrace(keepaliveSeconds int) time.Duration {
	g := time.Duration(keepaliveSeconds) * 3 * time.Second
	if g < disconnectGrace {
		g = disconnectGrace
	}
	return g
}

// pruneLocked removes long-unseen entries. Caller must hold t.mu.
func (t *peerConnectionTracker) pruneLocked(now time.Time) {
	if len(t.peers) < peerStatePruneSize {
		return
	}
	for k, st := range t.peers {
		if now.Sub(st.lastTouch) > peerStatePruneAfter {
			delete(t.peers, k)
		}
	}
}
