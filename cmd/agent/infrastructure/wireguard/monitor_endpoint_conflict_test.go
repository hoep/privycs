package wireguard

import (
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// GUARANTEE: two devices on one key (endpoint alternates A/B) are reported
// once the endpoint returned endpointConflictReturns times in the window.
func TestEndpointFlapTracker_AlternationReported(t *testing.T) {
	var tr endpointFlapTracker
	t0 := time.Unix(1_000_000, 0)
	seq := []string{"198.51.100.7:62726", "198.51.100.7:53283", "198.51.100.7:62726", "198.51.100.7:53283"}
	for i, ep := range seq {
		report, _ := tr.observe(ep, t0.Add(time.Duration(i)*30*time.Second))
		assert.False(t, report, "step %d reported too early", i)
	}
	report, eps := tr.observe("198.51.100.7:62726", t0.Add(150*time.Second))
	require.True(t, report)
	sort.Strings(eps)
	assert.Equal(t, []string{"198.51.100.7:53283", "198.51.100.7:62726"}, eps)
}

// GUARANTEE: carrier NAT moving to ever new ports is never reported.
func TestEndpointFlapTracker_NewPortsNotReported(t *testing.T) {
	var tr endpointFlapTracker
	t0 := time.Unix(1_000_000, 0)
	for i := 0; i < 50; i++ {
		ep := "198.51.100.7:" + string(rune('a'+i%26)) + string(rune('a'+i/26))
		report, _ := tr.observe(ep, t0.Add(time.Duration(i)*10*time.Second))
		assert.False(t, report, "step %d", i)
	}
}

// GUARANTEE: Wi-Fi <-> cellular switching back once or twice is not reported.
func TestEndpointFlapTracker_FewReturnsNotReported(t *testing.T) {
	var tr endpointFlapTracker
	t0 := time.Unix(1_000_000, 0)
	for i, ep := range []string{"wifi:1", "cell:2", "wifi:1", "cell:2"} {
		report, _ := tr.observe(ep, t0.Add(time.Duration(i)*time.Minute))
		assert.False(t, report)
	}
}

// GUARANTEE: returns spread wider than the window do not add up.
func TestEndpointFlapTracker_ReturnsExpireWithWindow(t *testing.T) {
	var tr endpointFlapTracker
	t0 := time.Unix(1_000_000, 0)
	for i, ep := range []string{"a:1", "b:2", "a:1", "b:2", "a:1"} {
		report, _ := tr.observe(ep, t0.Add(time.Duration(i)*6*time.Minute))
		assert.False(t, report, "step %d", i)
	}
}

// GUARANTEE: an ongoing conflict is reported once per cooldown, not every poll.
func TestEndpointFlapTracker_Cooldown(t *testing.T) {
	var tr endpointFlapTracker
	t0 := time.Unix(1_000_000, 0)
	reports := 0
	for i := 0; i < 40; i++ { // 20 minutes of alternation every 30 s
		ep := "a:1"
		if i%2 == 1 {
			ep = "b:2"
		}
		if r, _ := tr.observe(ep, t0.Add(time.Duration(i)*30*time.Second)); r {
			reports++
		}
	}
	assert.Equal(t, 1, reports)
}

// GUARANTEE: detectPeerConnections sends peer_endpoint_conflict for an
// alternating connected peer, with interface and key.
func TestDetectPeerConnections_EndpointConflictEvent(t *testing.T) {
	m, ws := newPeerEventMonitor()
	key := "peerPubKeyAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	rx := int64(1000)
	for i := 0; i < 6; i++ {
		ep := "198.51.100.7:62726"
		if i%2 == 1 {
			ep = "198.51.100.7:53283"
		}
		rx += 100
		stats := &InterfaceStats{Peers: map[string]*PeerStats{key: {
			Endpoint: ep, ConnectedIP: "198.51.100.7", LastHandshake: freshHandshake(), RxBytes: rx,
		}}}
		require.NoError(t, m.detectPeerConnections("wgShield1", stats))
	}
	require.Equal(t, 1, ws.typesSeen()["peer_endpoint_conflict"])
	for _, msg := range ws.messages {
		if msg.Type == "peer_endpoint_conflict" {
			d := dataMap(t, msg)
			assert.Equal(t, "wgShield1", d["interface_name"])
			assert.Equal(t, key, d["peer_public_key"])
		}
	}
}
