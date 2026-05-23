package entities

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestNewInterfacePoolAssignment(t *testing.T) {
	t.Parallel()
	pid := uuid.New()
	a, err := NewInterfacePoolAssignment(5, "wireguard", pid)
	if err != nil {
		t.Fatal(err)
	}
	if a.Priority != 1 || a.Weight != 100 || a.TrafficPercent != 100 || !a.Enabled {
		t.Errorf("defaults wrong: %+v", a)
	}

	bad := []struct {
		name    string
		iface   int
		vpnType string
		poolID  uuid.UUID
		expect  string
	}{
		{"bad iface", 0, "wireguard", pid, "interface_id"},
		{"bad vpntype", 1, "x", pid, "interface_vpn_type"},
		{"nil pool", 1, "wireguard", uuid.Nil, "pool_id"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewInterfacePoolAssignment(tc.iface, tc.vpnType, tc.poolID)
			if err == nil || !strings.Contains(err.Error(), tc.expect) {
				t.Errorf("err = %v, want %q", err, tc.expect)
			}
		})
	}
}

func TestInterfacePoolAssignment_Validate(t *testing.T) {
	t.Parallel()
	pid := uuid.New()
	mk := func(modify func(*InterfacePoolAssignment)) *InterfacePoolAssignment {
		a := &InterfacePoolAssignment{
			InterfaceID: 1, InterfaceVPNType: "wireguard", PoolID: pid,
			Priority: 1, Weight: 100, TrafficPercent: 100,
		}
		if modify != nil {
			modify(a)
		}
		return a
	}
	cases := map[string]struct {
		a   *InterfacePoolAssignment
		msg string
	}{
		"happy":        {mk(nil), ""},
		"bad iface":    {mk(func(a *InterfacePoolAssignment) { a.InterfaceID = 0 }), "interface_id"},
		"bad vpntype":  {mk(func(a *InterfacePoolAssignment) { a.InterfaceVPNType = "x" }), "interface_vpn_type"},
		"nil pool":     {mk(func(a *InterfacePoolAssignment) { a.PoolID = uuid.Nil }), "pool_id"},
		"prio zero":    {mk(func(a *InterfacePoolAssignment) { a.Priority = 0 }), "priority"},
		"weight low":   {mk(func(a *InterfacePoolAssignment) { a.Weight = 0 }), "weight"},
		"weight high":  {mk(func(a *InterfacePoolAssignment) { a.Weight = 101 }), "weight"},
		"traffic neg":  {mk(func(a *InterfacePoolAssignment) { a.TrafficPercent = -1 }), "traffic_percent"},
		"traffic high": {mk(func(a *InterfacePoolAssignment) { a.TrafficPercent = 101 }), "traffic_percent"},
		"bad src CIDR": {mk(func(a *InterfacePoolAssignment) { a.MatchSourceNets = []string{"bad"} }), "match_source_net"},
		"bad dst CIDR": {mk(func(a *InterfacePoolAssignment) { a.MatchDestNets = []string{"bad"} }), "match_dest_net"},
		"bad protocol": {mk(func(a *InterfacePoolAssignment) { a.MatchProtocols = []string{"smtp"} }), "match_protocol"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := tc.a.Validate()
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

func TestInterfacePoolAssignment_Setters(t *testing.T) {
	t.Parallel()
	a := &InterfacePoolAssignment{}
	if err := a.SetPriority(2); err != nil {
		t.Fatal(err)
	}
	if a.Priority != 2 {
		t.Error("priority not set")
	}
	if err := a.SetPriority(0); err == nil {
		t.Error("0 priority should reject")
	}

	if err := a.SetWeight(50); err != nil {
		t.Fatal(err)
	}
	if a.Weight != 50 {
		t.Error("weight not set")
	}
	if err := a.SetWeight(101); err == nil {
		t.Error("101 weight should reject")
	}

	if err := a.SetTrafficPercent(75); err != nil {
		t.Fatal(err)
	}
	if a.TrafficPercent != 75 {
		t.Error("traffic % not set")
	}
	if err := a.SetTrafficPercent(150); err == nil {
		t.Error("150% should reject")
	}

	a.Enable()
	if !a.Enabled {
		t.Error("enable")
	}
	a.Disable()
	if a.Enabled {
		t.Error("disable")
	}
}

func TestInterfacePoolAssignment_MatchRulesAndMarkUsed(t *testing.T) {
	t.Parallel()
	a := &InterfacePoolAssignment{}
	if a.HasMatchRules() {
		t.Error("fresh assignment has no rules")
	}

	if err := a.SetMatchRules([]string{"10.0.0.0/8"}, []string{"192.168.0.0/16"}, []string{"tcp", "udp"}, "office traffic"); err != nil {
		t.Fatal(err)
	}
	if !a.HasMatchRules() {
		t.Error("HasMatchRules should be true after SetMatchRules")
	}
	if a.MatchDescription != "office traffic" {
		t.Error("description not stored")
	}

	if err := a.SetMatchRules([]string{"bad"}, nil, nil, ""); err == nil {
		t.Error("bad source CIDR should reject")
	}
	if err := a.SetMatchRules(nil, []string{"bad"}, nil, ""); err == nil {
		t.Error("bad dest CIDR should reject")
	}
	if err := a.SetMatchRules(nil, nil, []string{"smtp"}, ""); err == nil {
		t.Error("bad protocol should reject")
	}

	a.ClearMatchRules()
	if a.HasMatchRules() {
		t.Error("after Clear, no rules")
	}

	a.MarkUsed(1024)
	if a.SelectionCount != 1 || a.TotalTrafficBytes != 1024 || a.LastUsedAt == nil {
		t.Error("MarkUsed wrong")
	}
}

func TestInterfacePoolAssignment_IsPrimary(t *testing.T) {
	t.Parallel()
	a := &InterfacePoolAssignment{Priority: 1, Enabled: true}
	if !a.IsPrimary() {
		t.Error("Priority=1 + Enabled should be primary")
	}
	a.Enabled = false
	if a.IsPrimary() {
		t.Error("disabled is not primary")
	}
	a.Enabled = true
	a.Priority = 2
	if a.IsPrimary() {
		t.Error("Priority=2 is not primary")
	}
}

func TestValidateCIDR(t *testing.T) {
	t.Parallel()
	if err := validateCIDR("10.0.0.0/8"); err != nil {
		t.Error("valid CIDR should pass")
	}
	if err := validateCIDR("not a cidr"); err == nil {
		t.Error("invalid CIDR should fail")
	}
}
