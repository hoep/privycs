package entities

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

func TestNewExitPoolMember(t *testing.T) {
	t.Parallel()
	pid := uuid.New()
	m, err := NewExitPoolMember(pid, 5, "wireguard", 7, "openvpn")
	if err != nil {
		t.Fatal(err)
	}
	if m.Weight != 100 || m.Priority != 1 || !m.Enabled || m.HealthStatus != value_objects.Unknown {
		t.Errorf("defaults wrong: %+v", m)
	}

	bad := []struct {
		name                       string
		poolID                     uuid.UUID
		exitID                     int
		exitVPN, provInterfaceType string
		provInterfaceID            int
		expect                     string
	}{
		{"nil pool", uuid.Nil, 1, "wireguard", "wireguard", 1, "pool_id required"},
		{"bad exit", pid, 0, "wireguard", "wireguard", 1, "exit_id"},
		{"bad type", pid, 1, "xxx", "wireguard", 1, "exit_vpn_type"},
		{"bad provid", pid, 1, "wireguard", "wireguard", 0, "provider_interface_id"},
		{"bad provtype", pid, 1, "wireguard", "zzz", 1, "provider_interface_type"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewExitPoolMember(tc.poolID, tc.exitID, tc.exitVPN, tc.provInterfaceID, tc.provInterfaceType)
			if err == nil || !strings.Contains(err.Error(), tc.expect) {
				t.Errorf("err = %v want %q", err, tc.expect)
			}
		})
	}
}

func TestExitPoolMember_Validate(t *testing.T) {
	t.Parallel()
	pid := uuid.New()
	mk := func(modify func(*ExitPoolMember)) *ExitPoolMember {
		m := &ExitPoolMember{
			PoolID: pid, ExitID: 1, ExitVPNType: "wireguard",
			ProviderInterfaceID: 1, Weight: 100, Priority: 1,
		}
		if modify != nil {
			modify(m)
		}
		return m
	}
	cases := map[string]struct {
		m   *ExitPoolMember
		msg string
	}{
		"happy":         {mk(nil), ""},
		"nil pool":      {mk(func(m *ExitPoolMember) { m.PoolID = uuid.Nil }), "pool_id"},
		"bad exit":      {mk(func(m *ExitPoolMember) { m.ExitID = 0 }), "exit_id"},
		"bad type":      {mk(func(m *ExitPoolMember) { m.ExitVPNType = "x" }), "exit_vpn_type"},
		"bad provid":    {mk(func(m *ExitPoolMember) { m.ProviderInterfaceID = 0 }), "provider_interface_id"},
		"weight low":    {mk(func(m *ExitPoolMember) { m.Weight = 0 }), "weight"},
		"weight high":   {mk(func(m *ExitPoolMember) { m.Weight = 101 }), "weight"},
		"priority zero": {mk(func(m *ExitPoolMember) { m.Priority = 0 }), "priority"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.m.Validate()
			if tc.msg == "" {
				if err != nil {
					t.Errorf("unexpected: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.msg) {
				t.Errorf("err=%v want %q", err, tc.msg)
			}
		})
	}
}

func TestExitPoolMember_Mutations(t *testing.T) {
	t.Parallel()
	m := &ExitPoolMember{Enabled: false}
	cc := "AT"
	city := "Vienna"
	m.SetExitMetadata("test-exit", &cc, &city, "1.2.3.4:1194")
	if m.ExitName != "test-exit" || *m.CountryCode != "AT" || *m.City != "Vienna" {
		t.Error("metadata not stored")
	}

	lat := 50
	now := time.Now()
	m.UpdateHealthStatus(value_objects.Healthy, &lat, &now)
	if m.HealthStatus != value_objects.Healthy || *m.LatencyMs != 50 {
		t.Error("health not stored")
	}

	m.UpdateTrafficStats(1000, 500)
	if m.TransferRxBytes != 1000 || m.TotalTrafficBytes != 1500 {
		t.Error("traffic stats wrong")
	}

	if err := m.SetWeight(50); err != nil {
		t.Fatal(err)
	}
	if m.Weight != 50 {
		t.Error("weight not set")
	}
	if err := m.SetWeight(0); err == nil {
		t.Error("weight 0 should reject")
	}
	if err := m.SetWeight(101); err == nil {
		t.Error("weight 101 should reject")
	}

	if err := m.SetPriority(5); err != nil {
		t.Fatal(err)
	}
	if err := m.SetPriority(0); err == nil {
		t.Error("priority 0 should reject")
	}

	m.Enable()
	if !m.Enabled {
		t.Error("Enable should set true")
	}
	m.Disable()
	if m.Enabled {
		t.Error("Disable should set false")
	}

	m.MarkSelected()
	if m.SelectionCount != 1 || m.LastSelectedAt == nil {
		t.Error("MarkSelected wrong")
	}
	m.MarkFailure()
	if m.FailureCount != 1 || m.LastFailureAt == nil {
		t.Error("MarkFailure wrong")
	}
	m.ResetFailures()
	if m.FailureCount != 0 || m.LastFailureAt != nil {
		t.Error("ResetFailures should clear")
	}
}

func TestExitPoolMember_Predicates(t *testing.T) {
	t.Parallel()
	m := &ExitPoolMember{Enabled: true, HealthStatus: value_objects.Healthy}
	if !m.IsHealthy() {
		t.Error("Healthy+enabled should be healthy")
	}
	m.Enabled = false
	if m.IsHealthy() {
		t.Error("disabled is not healthy")
	}

	m2 := &ExitPoolMember{Enabled: true, HealthStatus: value_objects.Healthy}
	if !m2.IsAvailable() {
		t.Error("Healthy+enabled should be available")
	}
	m2.HealthStatus = value_objects.Degraded
	if !m2.IsAvailable() {
		t.Error("Degraded+enabled should be available")
	}
	m2.HealthStatus = value_objects.Unreachable
	if m2.IsAvailable() {
		t.Error("Unreachable should NOT be available")
	}

	m3 := &ExitPoolMember{ExitVPNType: "wireguard", ProviderInterfaceType: "wireguard"}
	if m3.IsCrossProtocol() {
		t.Error("same protocols not cross-protocol")
	}
	m3.ProviderInterfaceType = "openvpn"
	if !m3.IsCrossProtocol() {
		t.Error("different protocols ARE cross-protocol")
	}
}

func TestExitPoolMember_GetEffectiveWeightAndLatencyScore(t *testing.T) {
	t.Parallel()
	m := &ExitPoolMember{Enabled: true, Weight: 80, HealthStatus: value_objects.Healthy}
	if m.GetEffectiveWeight() != 80 {
		t.Errorf("healthy weight = %d, want 80", m.GetEffectiveWeight())
	}
	m.HealthStatus = value_objects.Degraded
	if m.GetEffectiveWeight() != 40 {
		t.Errorf("degraded weight = %d, want 40 (half)", m.GetEffectiveWeight())
	}
	m.Enabled = false
	if m.GetEffectiveWeight() != 0 {
		t.Error("disabled effective-weight should be 0")
	}

	// Latency score
	m2 := &ExitPoolMember{}
	if m2.GetLatencyScore() != 9999 {
		t.Error("nil latency should yield 9999")
	}
	lat := 42
	m2.LatencyMs = &lat
	if m2.GetLatencyScore() != 42 {
		t.Error("latency score should equal LatencyMs")
	}
}

func TestExitPoolMember_GetDisplayName(t *testing.T) {
	t.Parallel()
	m := &ExitPoolMember{ExitName: "Custom Name"}
	if m.GetDisplayName() != "Custom Name" {
		t.Error("display should prefer ExitName")
	}
	m2 := &ExitPoolMember{ExitVPNType: "wireguard", ExitID: 7}
	if m2.GetDisplayName() != "wireguard-7" {
		t.Errorf("fallback display = %q, want wireguard-7", m2.GetDisplayName())
	}
}
