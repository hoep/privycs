package wireguard

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newStateChangeMonitor builds a monitor wired to a capturing WebSocket agent.
func newStateChangeMonitor() (*WireGuardMonitor, *capturingWSAgent) {
	m := &WireGuardMonitor{agentID: "agent-sc"}
	ws := &capturingWSAgent{}
	m.SetWebSocketAgent(ws)
	return m, ws
}

// TestNamespacedInterfaceIsNotReportedAsStateChange pins the fix for the error
// flood described in sendInterfaceStateChange.
//
// enumerateActiveInterfaces returns per-namespace entries as "ns-<peer>:<iface>".
// This path used to strip the prefix and report the bare name, which the gateway
// looked up in wireguard_interfaces. Overlay provider exits are tracked as
// PEERS and have no row there, so every event produced an Error line -- and a
// stripped name colliding with a real main-namespace interface would have
// flipped the wrong interface's status.
func TestNamespacedInterfaceIsNotReportedAsStateChange(t *testing.T) {
	for _, name := range []string{
		"ns-peer-42:FI-HEL-WG-V001",
		"ns-3120897:JP-OSA-WG-V001",
	} {
		m, ws := newStateChangeMonitor()
		m.sendInterfaceStateChange(name, "up")
		assert.Empty(t, ws.messages,
			"namespaced interface %q must not be reported through the state-change "+
				"path; it has no row in wireguard_interfaces and the gateway logs an "+
				"error for every such event", name)
	}
}

// TestMainNamespaceInterfaceIsStillReported is the control: the fix must not
// silence the interfaces this path exists for.
func TestMainNamespaceInterfaceIsStillReported(t *testing.T) {
	m, ws := newStateChangeMonitor()
	m.sendInterfaceStateChange("wg0", "up")

	require.Len(t, ws.messages, 1, "a main-namespace interface must still be reported")
	msg := ws.messages[0]
	assert.Equal(t, "interface_state_change", msg.Type)
	d := dataMap(t, msg)
	assert.Equal(t, "wg0", d["interface_name"])
	assert.Equal(t, "up", d["state"])

	m2, ws2 := newStateChangeMonitor()
	m2.sendInterfaceStateChange("wg0", "down")
	require.Len(t, ws2.messages, 1)
	assert.Equal(t, "down", dataMap(t, ws2.messages[0])["state"])
}
