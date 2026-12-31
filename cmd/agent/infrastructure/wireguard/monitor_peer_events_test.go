package wireguard

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// capturingWSAgent records every GatewayMessage sent through it so the
// peer-event emitters can be asserted on without a real WebSocket connection.
type capturingWSAgent struct {
	messages  []GatewayMessage
	loggedOut bool
}

func (c *capturingWSAgent) SendMessage(msg GatewayMessage) error {
	c.messages = append(c.messages, msg)
	return nil
}

func (c *capturingWSAgent) GetEncryptionKey() string {
	return "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"
}

func (c *capturingWSAgent) HasEncryptionKey() bool { return true }
func (c *capturingWSAgent) LoggedIn() bool         { return !c.loggedOut }

// dataMap returns a message's Data payload as a map for field assertions.
func dataMap(t *testing.T, msg GatewayMessage) map[string]interface{} {
	t.Helper()
	d, ok := msg.Data.(map[string]interface{})
	require.True(t, ok, "message Data is not a map[string]interface{}")
	return d
}

// typesSeen returns the set of message types observed, with counts.
func (c *capturingWSAgent) typesSeen() map[string]int {
	out := map[string]int{}
	for _, m := range c.messages {
		out[m.Type]++
	}
	return out
}

func newPeerEventMonitor() (*WireGuardMonitor, *capturingWSAgent) {
	m := &WireGuardMonitor{
		agentID:       "agent-pe",
		lastSeenPeers: make(map[string]*PeerConnectionState),
	}
	ws := &capturingWSAgent{}
	m.SetWebSocketAgent(ws)
	return m, ws
}

func freshHandshake() *time.Time {
	t := time.Now().Add(-10 * time.Second)
	return &t
}

func staleHandshake() *time.Time {
	t := time.Now().Add(-10 * time.Minute)
	return &t
}

func TestDetectPeerConnections_NewConnectionEmitsEvent(t *testing.T) {
	m, ws := newPeerEventMonitor()
	stats := &InterfaceStats{
		Peers: map[string]*PeerStats{
			"peerPubKeyAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=": {
				Endpoint:      "203.0.113.5:51820",
				ConnectedIP:   "203.0.113.5",
				LastHandshake: freshHandshake(),
				RxBytes:       1024,
			},
		},
	}

	require.NoError(t, m.detectPeerConnections("wg0", stats))

	// State is now tracked and marked connected.
	st := m.lastSeenPeers["wg0:peerPubKeyAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="]
	require.NotNil(t, st)
	assert.True(t, st.Connected)
	assert.Equal(t, "203.0.113.5", st.EndpointIP)

	// A peer_connected event was emitted exactly once.
	assert.Equal(t, 1, ws.typesSeen()["peer_connected"])
}

func TestDetectPeerConnections_SkipsPeersWithoutHandshake(t *testing.T) {
	m, ws := newPeerEventMonitor()
	stats := &InterfaceStats{
		Peers: map[string]*PeerStats{
			"noHandshakePeer": {Endpoint: "203.0.113.9:51820", LastHandshake: nil},
		},
	}

	require.NoError(t, m.detectPeerConnections("wg0", stats))
	assert.Empty(t, m.lastSeenPeers)
	assert.Empty(t, ws.messages)
}

func TestDetectPeerConnections_DisconnectEmitsEvent(t *testing.T) {
	m, ws := newPeerEventMonitor()
	pub := "peerDiscKeyBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB="

	// First poll: fresh handshake -> connected.
	require.NoError(t, m.detectPeerConnections("wg0", &InterfaceStats{
		Peers: map[string]*PeerStats{
			pub: {Endpoint: "203.0.113.5:51820", ConnectedIP: "203.0.113.5", LastHandshake: freshHandshake(), RxBytes: 100},
		},
	}))
	require.True(t, m.lastSeenPeers["wg0:"+pub].Connected)

	// Force the grace window to have already elapsed so the next poll detects
	// a disconnect deterministically (stale handshake + no RX growth).
	m.lastSeenPeers["wg0:"+pub].LastRxSignal = time.Now().Add(-10 * time.Minute)

	// Second poll: stale handshake, RX unchanged -> disconnect.
	require.NoError(t, m.detectPeerConnections("wg0", &InterfaceStats{
		Peers: map[string]*PeerStats{
			pub: {Endpoint: "203.0.113.5:51820", ConnectedIP: "203.0.113.5", LastHandshake: staleHandshake(), RxBytes: 100},
		},
	}))

	assert.False(t, m.lastSeenPeers["wg0:"+pub].Connected)
	assert.Equal(t, 1, ws.typesSeen()["peer_connected"])
	assert.Equal(t, 1, ws.typesSeen()["peer_disconnected"])
}

func TestDetectPeerConnections_EndpointIPChangeResendsConnected(t *testing.T) {
	m, ws := newPeerEventMonitor()
	pub := "peerRoamKeyCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC="

	require.NoError(t, m.detectPeerConnections("wg0", &InterfaceStats{
		Peers: map[string]*PeerStats{
			pub: {Endpoint: "203.0.113.5:51820", ConnectedIP: "203.0.113.5", LastHandshake: freshHandshake(), RxBytes: 100},
		},
	}))

	// Same peer, fresh handshake, but a NEW endpoint IP -> resend peer_connected.
	require.NoError(t, m.detectPeerConnections("wg0", &InterfaceStats{
		Peers: map[string]*PeerStats{
			pub: {Endpoint: "198.51.100.7:51820", ConnectedIP: "198.51.100.7", LastHandshake: freshHandshake(), RxBytes: 200},
		},
	}))

	assert.Equal(t, 2, ws.typesSeen()["peer_connected"])
	assert.Equal(t, "198.51.100.7", m.lastSeenPeers["wg0:"+pub].EndpointIP)
}

func TestDetectPeerConnections_PortOnlyChangeDoesNotResend(t *testing.T) {
	m, ws := newPeerEventMonitor()
	pub := "peerPortKeyDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD="

	require.NoError(t, m.detectPeerConnections("wg0", &InterfaceStats{
		Peers: map[string]*PeerStats{
			pub: {Endpoint: "203.0.113.5:22826", ConnectedIP: "203.0.113.5", LastHandshake: freshHandshake(), RxBytes: 100},
		},
	}))

	// Same IP, different source port (carrier NAT) -> must NOT resend.
	require.NoError(t, m.detectPeerConnections("wg0", &InterfaceStats{
		Peers: map[string]*PeerStats{
			pub: {Endpoint: "203.0.113.5:22827", ConnectedIP: "203.0.113.5", LastHandshake: freshHandshake(), RxBytes: 150},
		},
	}))

	assert.Equal(t, 1, ws.typesSeen()["peer_connected"])
}

func TestDetectPeerConnections_StaleHandshakeButRxGrowthStaysConnected(t *testing.T) {
	m, ws := newPeerEventMonitor()
	pub := "peerRxKeyEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE="

	require.NoError(t, m.detectPeerConnections("wg0", &InterfaceStats{
		Peers: map[string]*PeerStats{
			pub: {Endpoint: "203.0.113.5:51820", ConnectedIP: "203.0.113.5", LastHandshake: freshHandshake(), RxBytes: 100},
		},
	}))

	// Stale handshake but RX grew -> still connected, no disconnect event.
	require.NoError(t, m.detectPeerConnections("wg0", &InterfaceStats{
		Peers: map[string]*PeerStats{
			pub: {Endpoint: "203.0.113.5:51820", ConnectedIP: "203.0.113.5", LastHandshake: staleHandshake(), RxBytes: 5000},
		},
	}))

	assert.True(t, m.lastSeenPeers["wg0:"+pub].Connected)
	assert.Equal(t, 0, ws.typesSeen()["peer_disconnected"])
}

func TestDetectPeerConnections_InitializesNilMap(t *testing.T) {
	m := &WireGuardMonitor{agentID: "agent-pe"} // lastSeenPeers deliberately nil
	m.SetWebSocketAgent(&capturingWSAgent{})

	require.NoError(t, m.detectPeerConnections("wg0", &InterfaceStats{
		Peers: map[string]*PeerStats{
			"k": {LastHandshake: freshHandshake(), ConnectedIP: "203.0.113.5"},
		},
	}))
	assert.NotNil(t, m.lastSeenPeers)
}

func TestSendPeerConnectedEvent_NoAgentIsNoop(t *testing.T) {
	m := &WireGuardMonitor{agentID: "agent-pe"}
	assert.NotPanics(t, func() {
		m.sendPeerConnectedEvent("wg0", "k", &PeerStats{Endpoint: "203.0.113.5:51820"})
	})
}

func TestSendPeerConnectedEvent_StripsNamespacePrefix(t *testing.T) {
	m, ws := newPeerEventMonitor()
	m.sendPeerConnectedEvent("ns-exit:wg0", "peerKey", &PeerStats{
		Endpoint:      "203.0.113.5:51820",
		ConnectedIP:   "203.0.113.5",
		LastHandshake: freshHandshake(),
		AllowedIPs:    []string{"10.0.0.2/32"},
	})

	require.Len(t, ws.messages, 1)
	msg := ws.messages[0]
	assert.Equal(t, "peer_connected", msg.Type)
	assert.Equal(t, "agent-pe", msg.AgentID)
	d := dataMap(t, msg)
	// Namespace prefix stripped to the bare interface name.
	assert.Equal(t, "wg0", d["interface_name"])
	assert.Equal(t, "peerKey", d["peer_public_key"])
	assert.Equal(t, "203.0.113.5", d["endpoint_ip"])
}

func TestSendPeerDisconnectedEvent_NoAgentIsNoop(t *testing.T) {
	m := &WireGuardMonitor{agentID: "agent-pe"}
	assert.NotPanics(t, func() {
		m.sendPeerDisconnectedEvent("wg0", "k", &PeerConnectionState{EndpointIP: "203.0.113.5"})
	})
}

func TestSendPeerDisconnectedEvent_PopulatesMessage(t *testing.T) {
	m, ws := newPeerEventMonitor()
	prev := &PeerConnectionState{
		Endpoint:      "203.0.113.5:51820",
		EndpointIP:    "203.0.113.5",
		LastHandshake: time.Now().Add(-time.Minute),
	}
	m.sendPeerDisconnectedEvent("ns-exit:wg0", "peerKey", prev)

	require.Len(t, ws.messages, 1)
	msg := ws.messages[0]
	assert.Equal(t, "peer_disconnected", msg.Type)
	d := dataMap(t, msg)
	assert.Equal(t, "wg0", d["interface_name"])
	assert.Equal(t, "203.0.113.5", d["last_endpoint_ip"])
}

func TestSendInterfaceStateChange_NoAgentIsNoop(t *testing.T) {
	m := &WireGuardMonitor{agentID: "agent-pe"}
	assert.NotPanics(t, func() { m.sendInterfaceStateChange("wg0", "up") })
}

// TestSendInterfaceStateChange_EmitsMessage covers the main-namespace case.
//
// This test previously passed "ns-exit:wg0" and asserted that the gateway was
// told about "wg0" -- it pinned the namespace-stripping the sender used to do,
// with no rationale for why that was right. It was not: those names identify
// virtual overlay-provider exits, which are tracked as peers and have no row in
// wireguard_interfaces, so every such event produced a gateway error line, and a
// stripped name matching a real interface would have flipped the wrong one.
// sendInterfaceSnapshot had always excluded namespaced interfaces for exactly
// that reason. The namespaced case now lives in
// monitor_namespaced_state_test.go, which asserts that nothing is sent.
func TestSendInterfaceStateChange_EmitsMessage(t *testing.T) {
	m, ws := newPeerEventMonitor()
	m.sendInterfaceStateChange("wg0", "down")

	require.Len(t, ws.messages, 1)
	msg := ws.messages[0]
	assert.Equal(t, "interface_state_change", msg.Type)
	d := dataMap(t, msg)
	assert.Equal(t, "wg0", d["interface_name"])
	assert.Equal(t, "down", d["state"])
}

func TestUpdatePeerMetrics_IsNoopWebSocketMode(t *testing.T) {
	m := &WireGuardMonitor{agentID: "agent-pe"}
	assert.NoError(t, m.updatePeerMetrics("wg0", &InterfaceStats{}))
}

func TestMeasurePeerLatency_IsNoopWebSocketMode(t *testing.T) {
	m := &WireGuardMonitor{agentID: "agent-pe"}
	assert.NoError(t, m.measurePeerLatency("wg0"))
}

func TestNothingIsSentWithoutALogin(t *testing.T) {
	m := &WireGuardMonitor{}
	if m.canSend() {
		t.Error("can send without a connection to the gateway")
	}
	agent := &capturingWSAgent{loggedOut: true}
	m.SetWebSocketAgent(agent)
	if m.canSend() {
		t.Error("can send before the login")
	}
	agent.loggedOut = false
	if !m.canSend() {
		t.Error("cannot send after the login")
	}
}
