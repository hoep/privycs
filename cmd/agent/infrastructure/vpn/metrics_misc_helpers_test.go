package vpn

import (
	"errors"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// This file covers small, deterministic helpers that previously had only
// partial coverage:
//   - respondJSON (success + encode-error branches)
//   - getAgentLocation (hostname success path)
//   - loadNetworkConstants / loadFallbackGateways (emergency-fallback path,
//     since the relative config files do not exist from the package test dir)
//   - calculatePacketLossPerInterface (parses the real /proc/net/dev, which is
//     always present on Linux test runners; returns a map without exec/root)
// No DB, network, or root privileges are required.

// errResponseWriter is an http.ResponseWriter whose Write always fails, used to
// drive the encode-error branch of respondJSON.
type errResponseWriter struct {
	*httptest.ResponseRecorder
}

func (e errResponseWriter) Write([]byte) (int, error) {
	return 0, errors.New("forced write failure")
}

func TestRespondJSON_SuccessEncodesBody(t *testing.T) {
	rds := &RemoteDeploymentService{}
	rec := httptest.NewRecorder()

	rds.respondJSON(rec, map[string]string{"status": "ok"})

	assert.Contains(t, rec.Body.String(), `"status":"ok"`)
}

func TestRespondJSON_EncodeErrorIsHandled(t *testing.T) {
	rds := &RemoteDeploymentService{}
	w := errResponseWriter{httptest.NewRecorder()}

	// The encoder write fails; respondJSON must log and not panic.
	assert.NotPanics(t, func() {
		rds.respondJSON(w, map[string]string{"status": "ok"})
	})
}

func TestGetAgentLocation_UsesHostname(t *testing.T) {
	ws := &MetricsWebSocketService{agentID: "agent-1234567890"}

	got := ws.getAgentLocation()

	// os.Hostname succeeds on the test host, so the value is "Agent-<hostname>".
	host, err := os.Hostname()
	require.NoError(t, err)
	assert.Equal(t, "Agent-"+host, got)
	assert.True(t, strings.HasPrefix(got, "Agent-"))
}

func TestLoadNetworkConstants_FallsBackToEmergencyGateways(t *testing.T) {
	// From the package test working directory the relative config paths do not
	// resolve, so the loader walks all candidates, misses, and returns the
	// emergency fallback gateways.
	gateways, err := loadNetworkConstants()
	require.NoError(t, err)
	require.NotEmpty(t, gateways)
	for _, gw := range gateways {
		assert.NotEmpty(t, gw)
	}
}

func TestLoadFallbackGateways_EmergencyDefault(t *testing.T) {
	gateways := loadFallbackGateways()
	require.NotEmpty(t, gateways)
	// Emergency fallback is the two public DNS resolvers when no config exists.
	assert.Contains(t, gateways, "8.8.8.8")
	assert.Contains(t, gateways, "1.1.1.1")
}

func TestCalculatePacketLossPerInterface_ParsesProcNetDev(t *testing.T) {
	ws := &MetricsWebSocketService{}

	// Reads the real /proc/net/dev. There may be no wg* interfaces on the test
	// host, so the map can be empty; the contract is that every reported value
	// is a sane percentage and the call never panics.
	result := ws.calculatePacketLossPerInterface()
	assert.NotNil(t, result)
	for iface, loss := range result {
		assert.True(t, strings.HasPrefix(iface, "wg"), "only wg* interfaces reported, got %q", iface)
		assert.GreaterOrEqual(t, loss, 0.0)
		assert.LessOrEqual(t, loss, 100.0)
	}
}
