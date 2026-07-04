package services

// Regression tests for the CIDR decomposition used to build split-tunnel /
// excluded-network AllowedIPs. These pin a recurring VPN data-plane failure
// class (production plan §3.1):
//
//   "malformed overlapping server_networks AllowedIPs decomposition" — the
//   AppleTV / Apple-device no-internet bug, where subtracting excluded networks
//   from 0.0.0.0/0 produced a result set that still contained a CIDR swallowing
//   the whole default route (or dropped/duplicated address space), so the client
//   either lost all internet or leaked the excluded range.
//
// The decomposition (SubtractCIDRShared / SubtractMultipleCIDRs) is pure IP math,
// so we assert the three properties that make it CORRECT rather than a fixed
// golden string (which would be brittle to equivalent orderings):
//
//   1. EXCLUSION   — no result CIDR overlaps any excluded network.
//   2. DISJOINT    — result CIDRs do not overlap each other.
//   3. BALANCED    — the result covers exactly (parent minus excludes) address
//                    space, verified by counting IPv4 addresses. A CIDR that
//                    "swallows" 0.0.0.0/0 breaks EXCLUSION; a gap or duplicate
//                    breaks BALANCED.

import (
	"math/big"
	"net"
	"strings"
	"testing"
)

// ipv4Size returns the number of addresses covered by an IPv4 CIDR string.
func ipv4Size(t *testing.T, cidr string) *big.Int {
	t.Helper()
	_, n, err := net.ParseCIDR(strings.TrimSpace(cidr))
	if err != nil {
		t.Fatalf("parse %q: %v", cidr, err)
	}
	ones, bits := n.Mask.Size()
	if bits != 32 {
		t.Fatalf("expected IPv4 CIDR, got %q (bits=%d)", cidr, bits)
	}
	return new(big.Int).Lsh(big.NewInt(1), uint(bits-ones))
}

// cidrsOverlap reports whether two CIDRs share any address.
func cidrsOverlap(t *testing.T, a, b string) bool {
	t.Helper()
	_, na, err := net.ParseCIDR(strings.TrimSpace(a))
	if err != nil {
		t.Fatalf("parse %q: %v", a, err)
	}
	_, nb, err := net.ParseCIDR(strings.TrimSpace(b))
	if err != nil {
		t.Fatalf("parse %q: %v", b, err)
	}
	return na.Contains(nb.IP) || nb.Contains(na.IP)
}

// assertExactComplementV4 verifies that `result` is exactly the IPv4 address
// space of `parent` minus every CIDR in `excludes` (all assumed within parent
// and mutually non-overlapping).
func assertExactComplementV4(t *testing.T, parent string, excludes, result []string) {
	t.Helper()

	// 1. EXCLUSION: nothing in the result may overlap an excluded network.
	for _, r := range result {
		for _, e := range excludes {
			if cidrsOverlap(t, r, e) {
				t.Fatalf("EXCLUSION violated: result %q overlaps excluded %q (parent=%q, result=%v)",
					r, e, parent, result)
			}
		}
		// A result CIDR must never re-introduce the whole default route.
		if strings.TrimSpace(r) == "0.0.0.0/0" && len(excludes) > 0 {
			t.Fatalf("SWALLOW: result contains 0.0.0.0/0 while excludes %v were requested (result=%v)",
				excludes, result)
		}
	}

	// 2. DISJOINT: result CIDRs must not overlap each other.
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if cidrsOverlap(t, result[i], result[j]) {
				t.Fatalf("DISJOINT violated: %q overlaps %q (result=%v)", result[i], result[j], result)
			}
		}
	}

	// 3. BALANCED: |result| == |parent| - sum(|exclude|).
	want := ipv4Size(t, parent)
	for _, e := range excludes {
		want = new(big.Int).Sub(want, ipv4Size(t, e))
	}
	got := big.NewInt(0)
	for _, r := range result {
		got = new(big.Int).Add(got, ipv4Size(t, r))
	}
	if got.Cmp(want) != 0 {
		t.Fatalf("BALANCED violated: result covers %s addresses, want %s (parent=%q, excludes=%v, result=%v)",
			got, want, parent, excludes, result)
	}
}

// TestRegressionSubtractMultipleCIDRs_ExactComplement is the core AppleTV pin:
// subtracting excluded networks from a base range must yield the exact
// complement, never a set that swallows the default route or leaks the exclude.
func TestRegressionSubtractMultipleCIDRs_ExactComplement(t *testing.T) {
	cases := []struct {
		name     string
		base     string
		excludes []string
	}{
		{"full tunnel minus one /24", "0.0.0.0/0", []string{"10.0.0.0/24"}},
		{"full tunnel minus RFC1918-ish set", "0.0.0.0/0", []string{"10.0.0.0/8", "192.168.0.0/16"}},
		{"full tunnel minus single host /32", "0.0.0.0/0", []string{"8.8.8.8/32"}},
		{"subnet minus inner subnet", "10.0.0.0/8", []string{"10.100.0.0/16"}},
		{"multiple disjoint excludes", "10.0.0.0/8", []string{"10.1.0.0/16", "10.9.0.0/16", "10.255.0.0/16"}},
		{"exclude at range start", "10.0.0.0/16", []string{"10.0.0.0/24"}},
		{"exclude at range end", "10.0.0.0/16", []string{"10.0.255.0/24"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SubtractMultipleCIDRs(tc.base, tc.excludes)
			assertExactComplementV4(t, tc.base, tc.excludes, got)
		})
	}
}

// TestRegressionSubtractCIDRShared_BoundaryCases pins the guard branches that,
// when wrong, produced the swallow/leak bugs.
func TestRegressionSubtractCIDRShared_BoundaryCases(t *testing.T) {
	mustNet := func(s string) *net.IPNet {
		_, n, err := net.ParseCIDR(s)
		if err != nil {
			t.Fatalf("parse %q: %v", s, err)
		}
		if n.IP.To4() != nil {
			n.IP = n.IP.To4()
		}
		return n
	}

	t.Run("exclude equals parent -> empty (no leftover default route)", func(t *testing.T) {
		if got := SubtractCIDRShared(mustNet("10.0.0.0/24"), mustNet("10.0.0.0/24")); len(got) != 0 {
			t.Fatalf("want empty, got %v", got)
		}
	})
	t.Run("exclude broader than parent -> empty", func(t *testing.T) {
		if got := SubtractCIDRShared(mustNet("10.0.0.0/24"), mustNet("10.0.0.0/8")); len(got) != 0 {
			t.Fatalf("want empty, got %v", got)
		}
	})
	t.Run("no overlap -> parent kept intact", func(t *testing.T) {
		got := SubtractCIDRShared(mustNet("10.0.0.0/24"), mustNet("192.168.0.0/24"))
		if len(got) != 1 || got[0].String() != "10.0.0.0/24" {
			t.Fatalf("want [10.0.0.0/24], got %v", got)
		}
	})
	t.Run("host /32 exclude splits parent exactly", func(t *testing.T) {
		got := SubtractCIDRShared(mustNet("10.0.0.0/30"), mustNet("10.0.0.1/32"))
		var strs []string
		for _, n := range got {
			strs = append(strs, n.String())
		}
		assertExactComplementV4(t, "10.0.0.0/30", []string{"10.0.0.1/32"}, strs)
	})
}

// TestRegressionCalculateExcludedAllowedIPs_NoDefaultRouteSwallow pins the
// full-tunnel-minus-excluded builder (the exact call path for excluded-network
// peers): the v4 and v6 halves must each exclude their networks and must not
// leave a bare 0.0.0.0/0 or ::/0 that swallows everything.
func TestRegressionCalculateExcludedAllowedIPs_NoDefaultRouteSwallow(t *testing.T) {
	out := CalculateExcludedAllowedIPs([]string{"10.0.0.0/24", "fd00::/64"})
	parts := strings.Split(out, ",")
	var v4 []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if p == "0.0.0.0/0" {
			t.Fatalf("SWALLOW: bare 0.0.0.0/0 present in %q", out)
		}
		if p == "::/0" {
			t.Fatalf("SWALLOW: bare ::/0 present in %q", out)
		}
		if !strings.Contains(p, ":") {
			v4 = append(v4, p)
		}
	}
	// The v4 half must be the exact complement of 0.0.0.0/0 minus 10.0.0.0/24.
	assertExactComplementV4(t, "0.0.0.0/0", []string{"10.0.0.0/24"}, v4)

	// Empty excludes must keep the default routes (unchanged behavior).
	if got := CalculateExcludedAllowedIPs(nil); got != "0.0.0.0/0, ::/0" {
		t.Fatalf("empty excludes: want full default routes, got %q", got)
	}
}
