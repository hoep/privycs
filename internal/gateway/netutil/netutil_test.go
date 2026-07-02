package netutil

import (
	"reflect"
	"strings"
	"testing"
)

func TestCIDRToSubnet(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"host to network /24", "10.100.130.254/24", "10.100.130.0/24"},
		{"already network", "10.0.0.0/24", "10.0.0.0/24"},
		{"host /16", "192.168.5.10/16", "192.168.0.0/16"},
		{"host /8", "10.9.8.7/8", "10.0.0.0/8"},
		{"single host /32", "172.16.0.5/32", "172.16.0.5/32"},
		{"slash 30", "10.255.0.2/30", "10.255.0.0/30"},
		{"ipv6 host /64", "2001:db8::42/64", "2001:db8::/64"},
		{"ipv6 /128", "2001:db8::1/128", "2001:db8::1/128"},
		{"empty string", "", ""},
		{"no prefix", "10.0.0.1", ""},
		{"garbage", "not-a-cidr", ""},
		{"bare ip with junk", "10.0.0.1/abc", ""},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := CIDRToSubnet(c.in); got != c.want {
				t.Fatalf("CIDRToSubnet(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestValidateTunnelAddresses(t *testing.T) {
	t.Parallel()

	// Success path: shared /24, distinct hosts.
	got, err := ValidateTunnelAddresses("10.100.50.254/24", "10.100.50.1/24")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "10.100.50.0/24" {
		t.Fatalf("network = %q, want 10.100.50.0/24", got)
	}

	// Success path with surrounding whitespace (TrimSpace).
	if got, err := ValidateTunnelAddresses("  10.0.0.1/30 ", "10.0.0.2/30"); err != nil || got != "10.0.0.0/30" {
		t.Fatalf("whitespace case: got %q err %v", got, err)
	}

	// IPv6 success.
	if got, err := ValidateTunnelAddresses("2001:db8::1/64", "2001:db8::2/64"); err != nil || got != "2001:db8::/64" {
		t.Fatalf("ipv6 case: got %q err %v", got, err)
	}

	errCases := []struct {
		name, a, b, wantSub string
	}{
		{"invalid A", "bad", "10.0.0.1/24", "invalid site A"},
		{"invalid B", "10.0.0.1/24", "bad", "invalid site B"},
		{"different family", "10.0.0.1/24", "2001:db8::1/24", "same IP family"},
		{"different prefix len", "10.0.0.1/24", "10.0.0.2/25", "prefix lengths differ"},
		{"different network", "10.0.0.1/24", "10.0.1.2/24", "not in the same network"},
		{"same ip", "10.0.0.5/24", "10.0.0.5/24", "same tunnel IP"},
	}
	for _, c := range errCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := ValidateTunnelAddresses(c.a, c.b)
			if err == nil {
				t.Fatalf("expected error for (%q,%q)", c.a, c.b)
			}
			if !strings.Contains(err.Error(), c.wantSub) {
				t.Fatalf("error %q does not contain %q", err.Error(), c.wantSub)
			}
		})
	}
}

func TestPeerHostFromTransit(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		want string
	}{
		{"slash30 first", "10.255.0.1/30", "10.255.0.2/32"},
		{"slash30 second", "10.255.0.2/30", "10.255.0.1/32"},
		{"slash31 low", "10.255.0.0/31", "10.255.0.1/32"},
		{"slash31 high", "10.255.0.1/31", "10.255.0.0/32"},
		{"whitespace", "  10.255.0.1/30 ", "10.255.0.2/32"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, err := PeerHostFromTransit(c.in)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Fatalf("PeerHostFromTransit(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}

	errCases := []struct {
		name, in, wantSub string
	}{
		{"invalid cidr", "not-a-cidr", "invalid transit CIDR"},
		{"no peer host /32", "10.255.0.1/32", "no peer host available"},
	}
	for _, c := range errCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, err := PeerHostFromTransit(c.in)
			if err == nil {
				t.Fatalf("expected error for %q", c.in)
			}
			if !strings.Contains(err.Error(), c.wantSub) {
				t.Fatalf("error %q does not contain %q", err.Error(), c.wantSub)
			}
		})
	}
}

func TestS2SPeerName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, link, remote, want string
	}{
		{"both present", "DC1-DC2", "nbg", "DC1-DC2 → nbg"},
		{"strip agent-privycs prefix", "L1", "agent-privycs-nbg", "L1 → nbg"},
		{"strip agent prefix", "L1", "agent-fsn", "L1 → fsn"},
		{"only link", "just-link", "", "just-link"},
		{"only remote", "", "nbg", "S2S → nbg"},
		{"only remote prefixed", "", "agent-privycs-x", "S2S → x"},
		{"both empty", "", "", "Site-to-Site Peer"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := S2SPeerName(c.link, c.remote); got != c.want {
				t.Fatalf("S2SPeerName(%q,%q) = %q, want %q", c.link, c.remote, got, c.want)
			}
		})
	}
}

func TestSplitCommaSpace(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"whitespace only", "   \t\n", nil},
		{"comma separated", "1.1.1.1,9.9.9.9,8.8.8.8", []string{"1.1.1.1", "9.9.9.9", "8.8.8.8"}},
		{"space separated", "1.1.1.1 8.8.8.8", []string{"1.1.1.1", "8.8.8.8"}},
		{"mixed comma space", "1.1.1.1, 9.9.9.9  8.8.8.8", []string{"1.1.1.1", "9.9.9.9", "8.8.8.8"}},
		{"tabs and newlines", "1.1.1.1\t2.2.2.2\n3.3.3.3", []string{"1.1.1.1", "2.2.2.2", "3.3.3.3"}},
		{"single element", "1.1.1.1", []string{"1.1.1.1"}},
		{"trailing separators", "1.1.1.1,,  ,", []string{"1.1.1.1"}},
		{"leading separators", ",  1.1.1.1", []string{"1.1.1.1"}},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := SplitCommaSpace(c.in)
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("SplitCommaSpace(%q) = %#v, want %#v", c.in, got, c.want)
			}
		})
	}
}
