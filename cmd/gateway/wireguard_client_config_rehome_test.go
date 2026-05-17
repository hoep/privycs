package main

import (
	"reflect"
	"testing"
)

// TestReHomePeerIPsToInterface covers the defense-in-depth re-homing of a
// client's tunnel Address into the parent interface subnet. The transform
// must be a no-op when prefixes already match and must preserve the host
// octet / IPv6 suffix when they do not (stranded clone addressing).
func TestReHomePeerIPsToInterface(t *testing.T) {
	tests := []struct {
		name       string
		peerIPs    []string
		ifaceAddr  string
		wantResult []string
	}{
		{
			name:       "aligned ipv4 is a no-op",
			peerIPs:    []string{"10.101.114.2/32"},
			ifaceAddr:  "10.101.114.254/24",
			wantResult: []string{"10.101.114.2/32"},
		},
		{
			name:       "stranded ipv4 is re-homed preserving host octet",
			peerIPs:    []string{"10.100.114.2/32"},
			ifaceAddr:  "10.101.114.254/24",
			wantResult: []string{"10.101.114.2/32"},
		},
		{
			name:       "stranded ipv6 is re-homed preserving suffix",
			peerIPs:    []string{"fd45:43:45::2/128"},
			ifaceAddr:  "fd55:43:45::ffff:ffff:ffff:ffff/64",
			wantResult: []string{"fd55:43:45::2/128"},
		},
		{
			name:       "mixed dual-stack stranded pair re-homed per family",
			peerIPs:    []string{"10.100.114.2/32", "fd45:43:45::2/128"},
			ifaceAddr:  "10.101.114.254/24,fd55:43:45::ffff:ffff:ffff:ffff/64",
			wantResult: []string{"10.101.114.2/32", "fd55:43:45::2/128"},
		},
		{
			name:       "aligned dual-stack is a no-op",
			peerIPs:    []string{"10.101.114.5/32", "fd55:43:45::5/128"},
			ifaceAddr:  "10.101.114.254/24,fd55:43:45::ffff:ffff:ffff:ffff/64",
			wantResult: []string{"10.101.114.5/32", "fd55:43:45::5/128"},
		},
		{
			name:       "empty interface address leaves peer IPs untouched",
			peerIPs:    []string{"10.100.114.2/32"},
			ifaceAddr:  "",
			wantResult: []string{"10.100.114.2/32"},
		},
		{
			name:       "interface without ipv6 leaves ipv6 peer ip untouched",
			peerIPs:    []string{"fd45:43:45::2/128"},
			ifaceAddr:  "10.101.114.254/24",
			wantResult: []string{"fd45:43:45::2/128"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := reHomePeerIPsToInterface(tc.peerIPs, tc.ifaceAddr, "test-peer")
			if !reflect.DeepEqual(got, tc.wantResult) {
				t.Fatalf("reHomePeerIPsToInterface() = %v, want %v", got, tc.wantResult)
			}
		})
	}
}
