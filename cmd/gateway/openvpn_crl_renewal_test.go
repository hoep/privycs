package main

import (
	"testing"
	"time"
)

func TestOpenVPNCRLNeedsRenewal(t *testing.T) {
	now := time.Now()
	crl := "-----BEGIN X509 CRL-----"
	ca := func(interfaces int, stored bool, next *time.Time) OpenVPNCA {
		c := OpenVPNCA{}
		c.InterfaceCount = interfaces
		if stored {
			c.CRL = &crl
		}
		c.CRLNextUpdate = next
		return c
	}
	soon, later := now.Add(10*24*time.Hour), now.Add(200*24*time.Hour)
	cases := []struct {
		name string
		ca   OpenVPNCA
		want bool
	}{
		{"no interfaces: nothing to keep current", ca(0, false, nil), false},
		{"never published by the gateway (a site's own CRL)", ca(1, false, nil), true},
		{"expires within 30 days", ca(2, true, &soon), true},
		{"valid for months", ca(2, true, &later), false},
	}
	for _, tc := range cases {
		if got := openvpnCRLNeedsRenewal(tc.ca, now); got != tc.want {
			t.Errorf("%s: want %v, got %v", tc.name, tc.want, got)
		}
	}
}

// The worker changes sites; in tests it must return at once.
func TestOpenVPNCRLRenewalWorkerSkippedInTests(t *testing.T) {
	done := make(chan struct{})
	go func() { (&Gateway{}).startOpenVPNCRLRenewalWorker(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the renewal worker must not run inside tests")
	}
}
