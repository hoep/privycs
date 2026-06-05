package services

import (
	"reflect"
	"testing"
)

func sp(s string) *string { return &s }

func TestComputeEffectiveIPSecConfig_AllKeptFromExisting(t *testing.T) {
	ex := IPSecExistingConfig{
		VirtualIPPool:     sp("10.0.0.0/24"),
		VirtualIPPoolIPv6: sp("fd00::/64"),
		LocalID:           sp("local@ex"),
		RemoteID:          sp("remote@ex"),
		IKELifetime:       sp("8h"),
		ESPLifetime:       sp("1h"),
		DPDDelay:          sp("30"),
		DPDTimeout:        sp("120"),
		PushDNS:           []string{"10.0.0.53"},
		IKEProposals:      []string{"aes256-sha256-modp2048"},
		ESPProposals:      []string{"aes256-sha256"},
		LocalAddrs:        []string{"1.1.1.1"},
		RemoteAddrs:       []string{"2.2.2.2"},
		LocalTS:           []string{"10.0.0.0/24"},
		RemoteTS:          []string{"10.1.0.0/24"},
	}
	// Empty request -> everything comes from existing.
	got := ComputeEffectiveIPSecConfig(IPSecUpdateInput{}, ex)
	want := IPSecEffectiveConfig{
		PoolAddrs: "10.0.0.0/24", PoolAddrsIPv6: "fd00::/64",
		LocalID: "local@ex", RemoteID: "remote@ex",
		IKELifetime: "8h", ESPLifetime: "1h", DPDDelay: "30", DPDTimeout: "120",
		DNS: []string{"10.0.0.53"}, IKEProposals: []string{"aes256-sha256-modp2048"},
		ESPProposals: []string{"aes256-sha256"}, LocalAddrs: []string{"1.1.1.1"},
		RemoteAddrs: []string{"2.2.2.2"}, LocalTS: []string{"10.0.0.0/24"}, RemoteTS: []string{"10.1.0.0/24"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("all-kept mismatch:\n got %+v\n want %+v", got, want)
	}
}

func TestComputeEffectiveIPSecConfig_RequestWins(t *testing.T) {
	ex := IPSecExistingConfig{
		VirtualIPPool: sp("10.0.0.0/24"), VirtualIPPoolIPv6: sp("fd00::/64"),
		LocalID: sp("ex"), RemoteID: sp("ex"), IKELifetime: sp("8h"), ESPLifetime: sp("1h"),
		DPDDelay: sp("30"), DPDTimeout: sp("120"), PushDNS: []string{"ex"}, IKEProposals: []string{"ex"},
		ESPProposals: []string{"ex"}, LocalAddrs: []string{"ex"}, RemoteAddrs: []string{"ex"},
		LocalTS: []string{"ex"}, RemoteTS: []string{"ex"},
	}
	in := IPSecUpdateInput{
		VirtualIPPool: sp("192.168.0.0/24"), VirtualIPPoolIPv6: sp("fd99::/64"),
		LocalID: sp("rq"), RemoteID: sp("rq"), IKELifetime: sp("4h"), ESPLifetime: sp("2h"),
		DPDDelay: sp("10"), DPDTimeout: sp("60"), PushDNS: []string{"rq"}, IKEProposals: []string{"rq"},
		ESPProposals: []string{"rq"}, LocalAddrs: []string{"rq"}, RemoteAddrs: []string{"rq"},
		LocalTS: []string{"rq"}, RemoteTS: []string{"rq"},
	}
	got := ComputeEffectiveIPSecConfig(in, ex)
	want := IPSecEffectiveConfig{
		PoolAddrs: "192.168.0.0/24", PoolAddrsIPv6: "fd99::/64", LocalID: "rq", RemoteID: "rq",
		IKELifetime: "4h", ESPLifetime: "2h", DPDDelay: "10", DPDTimeout: "60",
		DNS: []string{"rq"}, IKEProposals: []string{"rq"}, ESPProposals: []string{"rq"},
		LocalAddrs: []string{"rq"}, RemoteAddrs: []string{"rq"}, LocalTS: []string{"rq"}, RemoteTS: []string{"rq"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("request-wins mismatch:\n got %+v\n want %+v", got, want)
	}
}

func TestComputeEffectiveIPSecConfig_IPv6PoolBranches(t *testing.T) {
	t.Run("explicit req IPv6 wins", func(t *testing.T) {
		got := ComputeEffectiveIPSecConfig(
			IPSecUpdateInput{VirtualIPPoolIPv6: sp("fd99::/64")},
			IPSecExistingConfig{VirtualIPPool: sp("10.0.0.0/24"), VirtualIPPoolIPv6: sp("fd00::/64")})
		if got.PoolAddrsIPv6 != "fd99::/64" {
			t.Errorf("got %q", got.PoolAddrsIPv6)
		}
	})
	t.Run("existing IPv6 kept when req nil", func(t *testing.T) {
		got := ComputeEffectiveIPSecConfig(
			IPSecUpdateInput{},
			IPSecExistingConfig{VirtualIPPool: sp("10.0.0.0/24"), VirtualIPPoolIPv6: sp("fd00::/64")})
		if got.PoolAddrsIPv6 != "fd00::/64" {
			t.Errorf("got %q", got.PoolAddrsIPv6)
		}
	})
	t.Run("auto-derive from effective IPv4 when both IPv6 unset", func(t *testing.T) {
		// existing IPv6 nil, req IPv6 nil, effective IPv4 = 10.100.126.0/24
		got := ComputeEffectiveIPSecConfig(
			IPSecUpdateInput{},
			IPSecExistingConfig{VirtualIPPool: sp("10.100.126.0/24")})
		if got.PoolAddrsIPv6 != "fd0a:647e:0000::/112" {
			t.Errorf("auto-derive: got %q, want fd0a:647e:0000::/112", got.PoolAddrsIPv6)
		}
	})
	t.Run("auto-derive uses REQUEST IPv4 (effective) not existing", func(t *testing.T) {
		got := ComputeEffectiveIPSecConfig(
			IPSecUpdateInput{VirtualIPPool: sp("10.100.126.0/24")},
			IPSecExistingConfig{VirtualIPPool: sp("10.0.0.0/24")})
		if got.PoolAddrsIPv6 != "fd0a:647e:0000::/112" {
			t.Errorf("auto-derive from req IPv4: got %q", got.PoolAddrsIPv6)
		}
	})
	t.Run("no IPv4 at all -> IPv6 stays empty", func(t *testing.T) {
		got := ComputeEffectiveIPSecConfig(IPSecUpdateInput{}, IPSecExistingConfig{})
		if got.PoolAddrsIPv6 != "" || got.PoolAddrs != "" {
			t.Errorf("expected empty pools, got v4=%q v6=%q", got.PoolAddrs, got.PoolAddrsIPv6)
		}
	})
}

func TestComputeEffectiveIPSecConfig_SliceEmptyVsNilQuirks(t *testing.T) {
	// An EMPTY (non-nil) request slice has len 0 -> treated as unset, existing kept.
	got := ComputeEffectiveIPSecConfig(
		IPSecUpdateInput{PushDNS: []string{}},
		IPSecExistingConfig{PushDNS: []string{"keep"}})
	if !reflect.DeepEqual(got.DNS, []string{"keep"}) {
		t.Errorf("empty req slice must keep existing, got %#v", got.DNS)
	}
	// nil pointer string -> "" from existing nil.
	got2 := ComputeEffectiveIPSecConfig(IPSecUpdateInput{}, IPSecExistingConfig{})
	if got2.LocalID != "" || got2.DPDDelay != "" {
		t.Errorf("nil existing pointers must yield empty strings")
	}
}
