package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestLimitIPSecSelectors(t *testing.T) {
	list := func(v4, v6 int) (out []string) {
		for i := 0; i < v4; i++ {
			out = append(out, fmt.Sprintf("10.%d.%d.0/25", i/256, i%256))
		}
		for i := 0; i < v6; i++ {
			out = append(out, fmt.Sprintf("2001:db8:%x::/64", i))
		}
		return out
	}
	for _, tc := range []struct {
		name   string
		in     []string
		hasV6  bool
		expect []string
	}{
		{"at the limit nothing changes", list(119, 136), true, list(119, 136)},
		{"one more sends IPv6 as a whole", list(119, 137), true, append(list(119, 0), "::/0")},
		{"no IPv6 on the interface", list(119, 186), false, list(119, 0)},
		{"254 IPv4 still fit", list(254, 10), true, append(list(254, 0), "::/0")},
		{"IPv4 alone too many", list(255, 1), true, []string{"0.0.0.0/0", "::/0"}},
		{"IPv4 alone too many, no IPv6", list(300, 0), false, []string{"0.0.0.0/0"}},
	} {
		if got := limitIPSecSelectors(tc.in, tc.hasV6); !reflect.DeepEqual(got, tc.expect) {
			t.Errorf("%s: got %d entries %v", tc.name, len(got), got)
		}
	}
}
