package main

import (
	"strings"
	"testing"
)

func TestWithoutRouteLifetime(t *testing.T) {
	for in, want := range map[string]string{
		"2001:db8::/64 dev eth0 proto ra metric 1024 expires 86391sec pref medium": "2001:db8::/64 dev eth0 proto ra metric 1024 pref medium",
		"10.1.0.0/24 dev wgRouter1 scope link":                                     "10.1.0.0/24 dev wgRouter1 scope link",
		"2001:db8::/64 dev eth0 expires":                                           "2001:db8::/64 dev eth0",
	} {
		if got := strings.Join(withoutRouteLifetime(strings.Fields(in)), " "); got != want {
			t.Errorf("%q -> %q", in, got)
		}
	}
}
