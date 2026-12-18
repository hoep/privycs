package main

import (
	"strings"
	"testing"
)

func TestValidateOverlayConfig(t *testing.T) {
	ok := []struct {
		base   string
		prefix int
	}{{"10.200.0.0/16", 30}, {"10.200.0.0/16", 28}, {"172.20.16.0/20", 29}, {"192.168.50.0/24", 30}}
	for _, c := range ok {
		if err := validateOverlayConfig(c.base, c.prefix); err != nil {
			t.Errorf("%s /%d: %v", c.base, c.prefix, err)
		}
	}
	bad := []struct {
		base   string
		prefix int
		want   string
	}{
		{"", 30, "required"},
		{"abc", 30, "not an IPv4 CIDR"},
		{"fd00::/64", 30, "not an IPv4 CIDR"},
		{"10.200.5.0/16", 30, "network address"},
		{"8.8.0.0/16", 30, "not a private range"},
		{"10.0.0.0/7", 30, "between /8 and /24"},
		{"10.200.0.0/16", 31, "between /24 and /30"},
		{"10.200.0.0/16", 32, "between /24 and /30"},
		{"10.200.0.0/16", 20, "between /24 and /30"},
		{"192.168.50.0/24", 24, "smaller than the base"},
	}
	for _, b := range bad {
		err := validateOverlayConfig(b.base, b.prefix)
		if err == nil || !strings.Contains(err.Error(), b.want) {
			t.Errorf("%q /%d: want %q, got %v", b.base, b.prefix, b.want, err)
		}
	}
}

func TestBaseThirdOctetRange(t *testing.T) {
	cases := map[string][2]int{
		"10.200.0.0/16":   {0, 256},
		"10.0.0.0/8":      {0, 256},
		"172.20.16.0/20":  {16, 16},
		"192.168.50.0/24": {50, 1},
		"garbage":         {0, 256},
	}
	for in, want := range cases {
		if s, c := baseThirdOctetRange(in); s != want[0] || c != want[1] {
			t.Errorf("%s: got %d/%d want %d/%d", in, s, c, want[0], want[1])
		}
	}
}
