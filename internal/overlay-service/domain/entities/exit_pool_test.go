package entities

import (
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

func TestNewExitPool(t *testing.T) {
	t.Parallel()
	pool, err := NewExitPool("vpn-pool-1", value_objects.PoolTypeCustom, value_objects.PoolRoutingRoundRobin)
	if err != nil {
		t.Fatal(err)
	}
	if !pool.Enabled || pool.HealthCheckInterval != 60 || !pool.EnableAutoFailover {
		t.Errorf("defaults wrong: %+v", pool)
	}

	bad := []struct {
		name, pn  string
		pt        value_objects.PoolType
		rs        value_objects.PoolRoutingStrategy
		expectMsg string
	}{
		{"empty name", "", value_objects.PoolTypeCustom, value_objects.PoolRoutingRoundRobin, "pool_name required"},
		{"bad name chars", "***", value_objects.PoolTypeCustom, value_objects.PoolRoutingRoundRobin, "invalid pool_name"},
		{"bad pooltype", "ok", value_objects.PoolType("z"), value_objects.PoolRoutingRoundRobin, "invalid pool_type"},
		{"bad strategy", "ok", value_objects.PoolTypeCustom, value_objects.PoolRoutingStrategy("z"), "invalid pool_routing_strategy"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewExitPool(tc.pn, tc.pt, tc.rs)
			if err == nil || !strings.Contains(err.Error(), tc.expectMsg) {
				t.Errorf("err = %v, want %q", err, tc.expectMsg)
			}
		})
	}
}

func TestNewRegionalExitPool(t *testing.T) {
	t.Parallel()
	p, err := NewRegionalExitPool("eu-pool", []string{"AT", "DE"}, value_objects.PoolRoutingLowestLatency)
	if err != nil {
		t.Fatal(err)
	}
	if p.PoolType != value_objects.PoolTypeRegional {
		t.Error("PoolType wrong")
	}
	if len(p.RegionCodes) != 2 {
		t.Error("region codes wrong")
	}

	if _, err := NewRegionalExitPool("bad", []string{"xx"}, value_objects.PoolRoutingLowestLatency); err == nil {
		t.Error("bad region code should fail")
	}
}

func TestNewProviderExitPool(t *testing.T) {
	t.Parallel()
	p, err := NewProviderExitPool("p1", 5, "wireguard", value_objects.PoolRoutingFailover)
	if err != nil {
		t.Fatal(err)
	}
	if p.ProviderInterfaceID == nil || *p.ProviderInterfaceID != 5 {
		t.Error("provider id not set")
	}
	if _, err := NewProviderExitPool("p2", 0, "wireguard", value_objects.PoolRoutingFailover); err == nil {
		t.Error("bad provider id should fail")
	}
	if _, err := NewProviderExitPool("p3", 5, "ipsec", value_objects.PoolRoutingFailover); err == nil {
		t.Error("bad provider type should fail")
	}
}

func TestExitPool_Validate(t *testing.T) {
	t.Parallel()
	mk := func(modify func(*ExitPool)) *ExitPool {
		p := &ExitPool{
			PoolName:            "valid-name",
			PoolType:            value_objects.PoolTypeCustom,
			RoutingStrategy:     value_objects.PoolRoutingRoundRobin,
			HealthCheckInterval: 60,
		}
		if modify != nil {
			modify(p)
		}
		return p
	}
	cases := map[string]struct {
		p   *ExitPool
		msg string
	}{
		"happy":        {mk(nil), ""},
		"empty name":   {mk(func(p *ExitPool) { p.PoolName = "" }), "pool_name required"},
		"bad name":     {mk(func(p *ExitPool) { p.PoolName = "***" }), "invalid pool_name"},
		"bad type":     {mk(func(p *ExitPool) { p.PoolType = "x" }), "invalid pool_type"},
		"bad strategy": {mk(func(p *ExitPool) { p.RoutingStrategy = "x" }), "invalid pool_routing_strategy"},
		"regional empty": {
			mk(func(p *ExitPool) { p.PoolType = value_objects.PoolTypeRegional; p.RegionCodes = nil }),
			"region_code",
		},
		"provider no id": {
			mk(func(p *ExitPool) { p.PoolType = value_objects.PoolTypeProvider }),
			"provider_interface_id",
		},
		"hc too small": {mk(func(p *ExitPool) { p.HealthCheckInterval = 5 }), "health_check_interval"},
		"bad region": {
			mk(func(p *ExitPool) { p.RegionCodes = []string{"de"} }),
			"invalid region_code",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.p.Validate()
			if tc.msg == "" {
				if err != nil {
					t.Errorf("unexpected: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.msg) {
				t.Errorf("err = %v, want %q", err, tc.msg)
			}
		})
	}
}

func TestExitPool_RegionCodeOps(t *testing.T) {
	t.Parallel()
	p := &ExitPool{}
	if err := p.SetRegionCodes([]string{"AT", "DE"}); err != nil {
		t.Fatal(err)
	}
	if !p.HasRegionCode("AT") || p.HasRegionCode("FR") {
		t.Error("HasRegionCode wrong")
	}
	if err := p.AddRegionCode("FR"); err != nil {
		t.Fatal(err)
	}
	if !p.HasRegionCode("FR") {
		t.Error("AddRegionCode didn't add")
	}
	// Adding existing is a no-op
	if err := p.AddRegionCode("AT"); err != nil {
		t.Error("idempotent add should succeed")
	}
	if len(p.RegionCodes) != 3 {
		t.Errorf("after dup add, want 3, got %d", len(p.RegionCodes))
	}
	if err := p.AddRegionCode("xxx"); err == nil {
		t.Error("bad code should reject")
	}
	p.RemoveRegionCode("AT")
	if p.HasRegionCode("AT") {
		t.Error("RemoveRegionCode failed")
	}
	if err := p.SetRegionCodes([]string{"bad"}); err == nil {
		t.Error("bad code in SetRegionCodes should reject")
	}
}

func TestExitPool_Mutations(t *testing.T) {
	t.Parallel()
	p := &ExitPool{Enabled: false}
	p.Enable()
	if !p.Enabled {
		t.Error("Enable should set true")
	}
	p.Disable()
	if p.Enabled {
		t.Error("Disable should set false")
	}

	if err := p.SetRoutingStrategy(value_objects.PoolRoutingWeighted); err != nil {
		t.Fatal(err)
	}
	if p.RoutingStrategy != value_objects.PoolRoutingWeighted {
		t.Error("strategy not updated")
	}
	if err := p.SetRoutingStrategy(value_objects.PoolRoutingStrategy("bad")); err == nil {
		t.Error("bad strategy should reject")
	}

	avgLat := 100
	p.UpdateHealthStats(5, 2, 1, &avgLat)
	if p.HealthyExitCount != 5 || p.DegradedExitCount != 2 || p.OfflineExitCount != 1 {
		t.Error("health stats not stored")
	}
	if p.AverageLatencyMs == nil || *p.AverageLatencyMs != 100 {
		t.Error("avg latency not stored")
	}
	if p.LastHealthCheckTime == nil {
		t.Error("LastHealthCheckTime should be set")
	}

	p.UpdateMemberCount(8)
	if p.MemberCount != 8 {
		t.Error("MemberCount wrong")
	}
}

func TestExitPool_Predicates(t *testing.T) {
	t.Parallel()
	p := &ExitPool{HealthyExitCount: 3, DegradedExitCount: 1, OfflineExitCount: 0}
	if p.GetTotalExitCount() != 4 {
		t.Errorf("total = %d, want 4", p.GetTotalExitCount())
	}
	if got := p.GetHealthPercentage(); got != 75 {
		t.Errorf("pct = %g, want 75", got)
	}
	p.Enabled = true
	if !p.IsHealthy() {
		t.Error("should be healthy")
	}
	p.HealthyExitCount = 0
	if p.IsHealthy() {
		t.Error("0 healthy should not be healthy")
	}

	// GetHealthPercentage on zero total
	empty := &ExitPool{}
	if empty.GetHealthPercentage() != 0 {
		t.Error("empty pool should be 0%")
	}
}

func TestExitPool_NeedsHealthCheck(t *testing.T) {
	t.Parallel()
	p := &ExitPool{HealthCheckInterval: 60}
	if !p.NeedsHealthCheck() {
		t.Error("never-checked pool should need a check")
	}
	now := time.Now()
	p.LastHealthCheckTime = &now
	if p.NeedsHealthCheck() {
		t.Error("just-checked should NOT need a check")
	}
	old := time.Now().Add(-2 * time.Minute)
	p.LastHealthCheckTime = &old
	if !p.NeedsHealthCheck() {
		t.Error("2-minute-old check should need refresh")
	}
}

func TestExitPool_ShouldFailover(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		p    *ExitPool
		lat  int
		want bool
	}{
		{"disabled", &ExitPool{EnableAutoFailover: false, FailoverThresholdMs: 100}, 1000, false},
		{"no threshold", &ExitPool{EnableAutoFailover: true, FailoverThresholdMs: 0}, 1000, false},
		{"under threshold", &ExitPool{EnableAutoFailover: true, FailoverThresholdMs: 500}, 200, false},
		{"over threshold", &ExitPool{EnableAutoFailover: true, FailoverThresholdMs: 500}, 600, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.p.ShouldFailover(tc.lat); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
