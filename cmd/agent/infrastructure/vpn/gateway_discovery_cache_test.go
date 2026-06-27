package vpn

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// These tests exercise the in-memory gateway cache helpers and the nil-db
// early-return guards. They use unique cache keys per test and never run in
// parallel, so the package-level gatewayCache/lastGatewayCheck maps are touched
// serially and deterministically. The ping/exec and DB branches are not invoked.

func TestUpdateGatewayCache_WritesEntry(t *testing.T) {
	ws := &MetricsWebSocketService{}
	key := "wg-uc:10.10.0.0/24"
	now := time.Now()

	ws.updateGatewayCache(key, "10.10.0.1", 4.2, now)

	got, ok := gatewayCache[key]
	assert.True(t, ok)
	assert.Equal(t, "10.10.0.1", got.ip)
	assert.Equal(t, 4.2, got.latency)
	assert.Equal(t, now, got.lastSeen)
}

func TestTryGetCachedGateway_MissReturnsEmpty(t *testing.T) {
	ws := &MetricsWebSocketService{}
	// A key never written -> cache miss -> empty string, no exec.
	got := ws.tryGetCachedGateway("wg-miss:192.0.2.0/24", "192.0.2.0/24", time.Now())
	assert.Equal(t, "", got)
}

func TestTryGetCachedGateway_HitWithinIntervalSkipsValidation(t *testing.T) {
	ws := &MetricsWebSocketService{}
	key := "wg-hit:172.16.0.0/24"
	now := time.Now()

	// Seed both the cache entry and a recent check timestamp so the within-
	// interval branch returns the cached IP without pinging.
	ws.updateGatewayCache(key, "172.16.0.1", 1.0, now)
	lastGatewayCheck[key] = now

	got := ws.tryGetCachedGateway(key, "172.16.0.0/24", now.Add(time.Second))
	assert.Equal(t, "172.16.0.1", got)
}

func TestShouldValidateCache_IntervalBoundary(t *testing.T) {
	ws := &MetricsWebSocketService{}
	key := "wg-sv:10.20.0.0/24"
	base := time.Now()

	// No prior check recorded -> must validate.
	delete(lastGatewayCheck, key)
	assert.True(t, ws.shouldValidateCache(key, base))

	// Recent check, still within interval -> no validation.
	lastGatewayCheck[key] = base
	assert.False(t, ws.shouldValidateCache(key, base.Add(gatewayCheckInterval/2)))

	// Check older than the interval -> validate again.
	lastGatewayCheck[key] = base
	assert.True(t, ws.shouldValidateCache(key, base.Add(gatewayCheckInterval+time.Minute)))
}

func TestGetCachedGateway_NilDBReturnsEmpty(t *testing.T) {
	ws := &MetricsWebSocketService{db: nil, agentID: "agent-x"}
	assert.Equal(t, "", ws.getCachedGateway("wg0", "10.0.0.0/24"))
}

func TestCacheGateway_NilDBIsNoop(t *testing.T) {
	ws := &MetricsWebSocketService{db: nil, agentID: "agent-x"}
	// nil db short-circuits before any ping/exec.
	assert.NotPanics(t, func() { ws.cacheGateway("wg0", "10.0.0.0/24", "10.0.0.1") })
}

func TestUpdateGatewayStats_NilDBIsNoop(t *testing.T) {
	ws := &MetricsWebSocketService{db: nil, agentID: "agent-x"}
	assert.NotPanics(t, func() {
		ws.updateGatewayStats("wg0", "10.0.0.0/24", "10.0.0.1", 12, true)
	})
}

func TestShouldProcessSubnet_SkipsHostRoutes(t *testing.T) {
	ws := &MetricsWebSocketService{}
	assert.False(t, ws.shouldProcessSubnet("10.0.0.5/32"))
	assert.True(t, ws.shouldProcessSubnet("10.0.0.0/24"))
	assert.True(t, ws.shouldProcessSubnet("192.168.0.0/16"))
}
