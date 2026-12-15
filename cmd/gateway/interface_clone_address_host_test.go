package main

import "testing"

func TestCloneAddressKeepHost(t *testing.T) {
	cases := []struct{ override, source, want string }{
		{"10.18.0.0/24", "10.8.0.1/24", "10.18.0.1/24"},     // bare subnet keeps the host number
		{"10.18.0.254/24", "10.8.0.1/24", "10.18.0.254/24"}, // a host is used as given
		{"fd42:18::/64", "fd42:8::1/64", "fd42:18::1/64"},   // IPv6
		{"10.18.0.0/16", "10.8.0.1/24", "10.18.0.1/16"},     // other prefix length
		{"10.18.0.0/24", "10.8.0.0/24", "10.18.0.0/24"},     // source has no host part
		{"10.18.0.0/24", "fd42:8::1/64", "10.18.0.0/24"},    // other family
		{"", "10.8.0.1/24", ""},                             // no override
		{"not-a-cidr", "10.8.0.1/24", "not-a-cidr"},         // unparsable: unchanged
		{"10.100.115.0/24", "10.100.110.254/24", "10.100.115.254/24"},
	}
	for _, c := range cases {
		if got := cloneAddressKeepHost(c.override, c.source); got != c.want {
			t.Errorf("cloneAddressKeepHost(%q, %q) = %q, want %q", c.override, c.source, got, c.want)
		}
	}
}

func TestSourceAddressOfFamily(t *testing.T) {
	list := "10.8.0.1/24, fd42:8::1/64"
	if got := sourceAddressOfFamily(list, true); got != "10.8.0.1/24" {
		t.Errorf("v4 = %q", got)
	}
	if got := sourceAddressOfFamily(list, false); got != "fd42:8::1/64" {
		t.Errorf("v6 = %q", got)
	}
}
