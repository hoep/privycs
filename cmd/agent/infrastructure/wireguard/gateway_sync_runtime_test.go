package wireguard

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// These tests cover the runtime-stat merge and namespace-detection helpers in
// gateway_sync.go. They rely only on the deterministic "interface/namespace
// does not exist" branches: getInterfaceStats fails for a fabricated interface
// name (wg show returns an error) and "ip netns list" never contains our
// random namespace name, so no real WireGuard state or root privileges are
// required.

func newTestMonitor() *WireGuardMonitor {
	return &WireGuardMonitor{
		agentID:          "test-agent",
		configDir:        "/etc/wireguard",
		configTimestamps: map[string]int64{},
	}
}

// TestMergeRuntimeStats_UnknownInterfaceLeavesPeersUntouched verifies that when
// `wg show` fails for a non-existent interface, mergeRuntimeStats returns early
// and does not mutate the parsed peer data.
func TestMergeRuntimeStats_UnknownInterfaceLeavesPeersUntouched(t *testing.T) {
	m := newTestMonitor()

	iface := &Interface{
		Name: "wg-does-not-exist-xyz",
		Peers: []Peer{
			{PublicKey: "pk-1", RxBytes: 111, TxBytes: 222, IsConnected: true},
		},
	}

	// Snapshot the values that must remain unchanged on the error path.
	before := iface.Peers[0]

	assert.NotPanics(t, func() { m.mergeRuntimeStats(iface) })

	got := iface.Peers[0]
	assert.Equal(t, before.PublicKey, got.PublicKey)
	assert.Equal(t, before.RxBytes, got.RxBytes)
	assert.Equal(t, before.TxBytes, got.TxBytes)
	assert.Equal(t, before.IsConnected, got.IsConnected)
}

// TestMergeRuntimeStats_NoPeersIsNoop ensures the empty-peer case is handled
// without panicking even though the stats lookup fails.
func TestMergeRuntimeStats_NoPeersIsNoop(t *testing.T) {
	m := newTestMonitor()
	iface := &Interface{Name: "wg-empty-xyz"}
	assert.NotPanics(t, func() { m.mergeRuntimeStats(iface) })
	assert.Empty(t, iface.Peers)
}

// TestDerivePublicKey_LengthGuards covers the pure validation guard in
// derivePublicKey that rejects empty and over-long private keys before any
// `wg pubkey` exec is attempted.
func TestDerivePublicKey_LengthGuards(t *testing.T) {
	m := newTestMonitor()

	t.Run("empty key", func(t *testing.T) {
		_, err := m.derivePublicKey("")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid private key length")
	})

	t.Run("whitespace-only trims to empty", func(t *testing.T) {
		_, err := m.derivePublicKey("   \n\t ")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid private key length")
	})

	t.Run("over-long key", func(t *testing.T) {
		long := make([]byte, 65)
		for i := range long {
			long[i] = 'A'
		}
		_, err := m.derivePublicKey(string(long))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid private key length")
	})
}

// TestIsNamespaceConfig_NonexistentNamespace verifies the negative branch:
// `ip netns list` will not contain the ns-<random> name, so the helper reports
// the interface as not namespaced. If `ip` itself is unavailable the command
// errors and the helper also returns false, so this assertion holds either way.
func TestIsNamespaceConfig_NonexistentNamespace(t *testing.T) {
	m := newTestMonitor()
	assert.False(t, m.isNamespaceConfig("wg-no-such-ns-abc123"))
}
