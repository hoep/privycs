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

	// disconnectGrace: keep a peer connected for this long after its last RX
	// growth even when the handshake is stale. Must exceed the keepalive interval
	// (typically 25s) with margin for jitter/loss so an idle-but-keepalived peer
	// never flaps. Time-based, so independent of the poll interval.
	disconnectGrace = 2 * time.Minute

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
// handshake (zero if never); now is the evaluation time.
func (t *peerConnectionTracker) evaluatePeerConnected(key string, rxBytes uint64, handshake time.Time, now time.Time) bool {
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

	// No RX growth this poll. A fresh handshake still means connected (covers a
	// reconnect). Otherwise hold the peer connected until the grace since its
	// last real RX signal elapses — this bridges the gaps between keepalives.
	// NOTE: a fresh handshake intentionally does NOT refresh lastRxSignal, so a
	// genuinely gone peer disconnects ~handshakeActiveWindow after its last
	// activity rather than stacking the two windows.
	if handshakeFresh {
		return true
	}
	return !st.lastRxSignal.IsZero() && now.Sub(st.lastRxSignal) < disconnectGrace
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
