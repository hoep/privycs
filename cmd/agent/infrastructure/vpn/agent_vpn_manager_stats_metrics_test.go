package vpn

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests target the AgentVPNManager metric/stat accessors. The
// globalMetricsService package var is left at its nil default (never mutated)
// so the deterministic fallback branches are exercised without touching shared
// state under -race. getRealWireGuardStats shells out to wg/awg show but
// returns an empty slice when neither tool produces output, which is the
// expected state in CI; we assert it never panics and yields a valid slice.

func newStatsManager() *AgentVPNManager {
	return NewAgentVPNManager("server-stats", "test-loc")
}

// mib converts a (possibly fractional) MiB value to bytes the same way
// parseDataSize does: float multiply then truncate to int64. Using a runtime
// expression avoids an illegal constant-to-int64 conversion for non-integers.
func mib(v float64) int64 { return int64(v * 1024 * 1024) }

func TestGetTrafficMetrics_FallbackWhenNoGlobalService(t *testing.T) {
	require.Nil(t, globalMetricsService, "test assumes the package default nil service")
	avm := newStatsManager()

	m := avm.GetTrafficMetrics()
	assert.Equal(t, "0 B/s", m["throughput_display"])
	assert.Equal(t, 0, m["rx_bytes"])
	assert.Equal(t, 0, m["tx_bytes"])
}

func TestGetPerformanceMetrics_FallbackWhenNoGlobalService(t *testing.T) {
	require.Nil(t, globalMetricsService, "test assumes the package default nil service")
	avm := newStatsManager()

	m := avm.GetPerformanceMetrics()
	assert.Equal(t, float64(GetLastVPNLatency()), m["latency"])
	assert.Equal(t, 0.0, m["packet_loss"])
	assert.Equal(t, 100.0, m["availability"])
}

func TestGetInterfaceStats_ReturnsSliceWithoutPanic(t *testing.T) {
	avm := newStatsManager()
	var stats []map[string]interface{}
	assert.NotPanics(t, func() { stats = avm.GetInterfaceStats() })
	// In CI there are no live wg/awg interfaces -> empty, non-nil slice.
	assert.NotNil(t, stats)
}

func TestGetLastVPNLatency_ReturnsGlobalCounter(t *testing.T) {
	// Pure accessor over a package-level int; never negative semantics asserted,
	// just that it returns the current global value type-correctly.
	got := GetLastVPNLatency()
	assert.Equal(t, lastVPNLatency, got)
}

func TestIsHandshakeActive_Classification(t *testing.T) {
	avm := newStatsManager()
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"now is active", "now", true},
		{"seconds ago active", "12 seconds ago", true},
		{"single second active", "1 second ago", true},
		{"within five minutes active", "4 minutes ago", true},
		{"exactly five minutes active", "5 minutes ago", true},
		{"single minute active", "1 minute ago", true},
		{"over five minutes inactive", "6 minutes ago", false},
		{"hours inactive", "2 hours ago", false},
		{"days inactive", "3 days ago", false},
		{"empty inactive", "", false},
		{"malformed minute count inactive", "abc minutes ago", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, avm.isHandshakeActive(tt.input))
		})
	}
}

func TestParseDataSize_Units(t *testing.T) {
	avm := newStatsManager()
	tests := []struct {
		name  string
		input string
		want  int64
	}{
		{"bytes", "512 B received", 512},
		{"kibibytes", "2 KiB sent", 2 * 1024},
		{"mebibytes", "1.47 MiB received", mib(1.47)},
		{"gibibytes", "1 GiB sent", 1024 * 1024 * 1024},
		{"decimal kb", "1 kB received", 1000},
		{"decimal mb", "1 MB sent", 1000 * 1000},
		{"decimal gb", "1 GB received", 1000 * 1000 * 1000},
		{"unknown unit", "5 PiB received", 0},
		{"missing unit", "1024", 0},
		{"non numeric", "abc MiB", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, avm.parseDataSize(tt.input))
		})
	}
}

func TestParseTransferLine_SplitsReceivedAndSent(t *testing.T) {
	avm := newStatsManager()

	rx, tx := avm.parseTransferLine("1.47 MiB received, 1.34 MiB sent")
	assert.Equal(t, mib(1.47), rx)
	assert.Equal(t, mib(1.34), tx)

	// Only one side present.
	rxOnly, txOnly := avm.parseTransferLine("512 B received")
	assert.Equal(t, int64(512), rxOnly)
	assert.Equal(t, int64(0), txOnly)

	// Garbage yields zeros, no panic.
	rz, tz := avm.parseTransferLine("no numbers here")
	assert.Equal(t, int64(0), rz)
	assert.Equal(t, int64(0), tz)
}

func TestNewAgentVPNManager_Defaults(t *testing.T) {
	avm := NewAgentVPNManager("srv-1", "eu-west")
	require.NotNil(t, avm)
	assert.True(t, avm.monitoringEnabled)
	assert.Equal(t, "inactive", avm.deploymentStatus.OverallState)
	assert.Contains(t, avm.capabilities, "wireguard")
	assert.NotNil(t, avm.healthCheck)
	// LastUpdated is stamped at construction.
	assert.WithinDuration(t, time.Now(), avm.deploymentStatus.LastUpdated, time.Minute)
}
