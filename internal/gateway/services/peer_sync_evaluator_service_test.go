package services

import (
	"testing"
)

func findField(plan []SyncFieldPlan, field string) *SyncFieldPlan {
	for i := range plan {
		if plan[i].Field == field {
			return &plan[i]
		}
	}
	return nil
}

// A perfect twin (host identity preserved, only subnet prefix differs,
// identical network definitions) must yield an EMPTY plan -- proving a
// pure subnet-shift is never a sync action (the core guardrail).
func TestBuildPeerSyncPlan_PerfectTwinIsNoOp(t *testing.T) {
	base := PeerSyncShape{
		AllowedIPs: []string{"10.100.114.7/32", "fd45:43:45::7/128"},
		Bypass:     []string{"10.10.10.0/24"},
	}
	target := PeerSyncShape{
		AllowedIPs: []string{"10.101.114.7/32", "fd55:43:45::7/128"},
		Bypass:     []string{"10.10.10.0/24"},
	}
	plan := BuildPeerSyncPlan(base, target, "10.101.114.254/24", "fd55:43:45::ffff:ffff:ffff:ffff/64")
	if len(plan) != 0 {
		t.Fatalf("perfect twin must be a no-op, got %+v", plan)
	}
}

// Host octet drift + subnet drift: target must be re-homed to the
// base's host octet within the TARGET interface subnet (never verbatim).
func TestBuildPeerSyncPlan_ReHomesVIP(t *testing.T) {
	base := PeerSyncShape{AllowedIPs: []string{"10.100.114.7/32", "fd45:43:45::7/128"}}
	target := PeerSyncShape{AllowedIPs: []string{"10.100.114.9/32", "fd45:43:45::9/128"}}

	plan := BuildPeerSyncPlan(base, target, "10.101.114.254/24", "fd55:43:45::ffff:ffff:ffff:ffff/64")

	v4 := findField(plan, "vip_ipv4")
	if v4 == nil || v4.Action != SyncReHome || v4.NewValue != "10.101.114.7" {
		t.Fatalf("vip_ipv4 = %+v, want rehome -> 10.101.114.7", v4)
	}
	v6 := findField(plan, "vip_ipv6")
	if v6 == nil || v6.Action != SyncReHome || v6.NewValue != "fd55:43:45::7" {
		t.Fatalf("vip_ipv6 = %+v, want rehome -> fd55:43:45::7", v6)
	}
}

// Stranded clone (target VIP in the SOURCE subnet) must be re-homed
// into its own interface subnet, host preserved.
func TestBuildPeerSyncPlan_ReHomesStrandedClone(t *testing.T) {
	base := PeerSyncShape{AllowedIPs: []string{"10.100.114.2/32"}}
	target := PeerSyncShape{AllowedIPs: []string{"10.100.114.2/32"}} // stranded: still source subnet
	plan := BuildPeerSyncPlan(base, target, "10.101.114.254/24", "")
	v4 := findField(plan, "vip_ipv4")
	if v4 == nil || v4.NewValue != "10.101.114.2" {
		t.Fatalf("stranded clone vip_ipv4 = %+v, want -> 10.101.114.2", v4)
	}
}

// Absolute network definitions copy verbatim; routed AllowedIPs ignore
// the /32,/128 host entries.
func TestBuildPeerSyncPlan_VerbatimNetworkDefs(t *testing.T) {
	base := PeerSyncShape{
		AllowedIPs:     []string{"10.100.114.7/32", "10.10.10.0/24"},
		PeerNetworks:   "192.168.5.0/24",
		ServerNetworks: "10.0.0.0/8",
		Bypass:         []string{"10.20.0.0/16", "10.30.0.0/16"},
		Excluded:       []string{"1.1.1.1/32"},
	}
	target := PeerSyncShape{
		AllowedIPs:     []string{"10.101.114.7/32", "10.99.99.0/24"},
		PeerNetworks:   "",
		ServerNetworks: "10.0.0.0/8",
		Bypass:         []string{"10.20.0.0/16"},
		Excluded:       []string{"1.1.1.1/32"},
	}
	plan := BuildPeerSyncPlan(base, target, "10.101.114.254/24", "")

	if r := findField(plan, "allowed_ips_routed"); r == nil || r.Action != SyncVerbatim || r.NewValue != "10.10.10.0/24" {
		t.Fatalf("allowed_ips_routed = %+v, want verbatim -> 10.10.10.0/24", r)
	}
	if p := findField(plan, "peer_networks"); p == nil || p.NewValue != "192.168.5.0/24" {
		t.Fatalf("peer_networks = %+v, want -> 192.168.5.0/24", p)
	}
	if findField(plan, "server_networks") != nil {
		t.Fatalf("server_networks identical -> must be omitted from plan")
	}
	if b := findField(plan, "bypass_networks"); b == nil || b.Action != SyncVerbatim {
		t.Fatalf("bypass_networks must be a verbatim diff, got %+v", b)
	}
	if findField(plan, "excluded_networks") != nil {
		t.Fatalf("excluded identical -> must be omitted from plan")
	}
	// vip must NOT be flagged: base .7 re-homed into target subnet == target's current .7
	if findField(plan, "vip_ipv4") != nil {
		t.Fatalf("vip_ipv4 already aligned (.7 in target subnet) -> must be omitted")
	}
}
