package main

import "testing"

// TestDeriveTwinLocalID locks in the twin IKE-identity derivation, in
// particular that the clone identity is re-homed onto the clone endpoint's
// OWN domain (its public_fqdn) instead of inheriting the source domain — the
// root cause of the iOS/macOS IKE_AUTH identity mismatch on cloned IPSec
// interfaces (e.g. ipsShield2 on a notrust endpoint kept ipsShield1's
// zerotrust domain).
func TestDeriveTwinLocalID(t *testing.T) {
	tests := []struct {
		name          string
		srcLocalID    string
		srcIfaceName  string
		cloneIface    string
		clonePublicFQ string
		want          string
	}{
		{
			name:          "re-homes domain onto clone public_fqdn (the bug fix)",
			srcLocalID:    "ipsShield1.vpn1.example.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "vpn2.example.com",
			want:          "ipsShield2.vpn2.example.com",
		},
		{
			// Regression: re-running the derivation on an already-repointed
			// local_id must NOT drift back to the source domain. The fqdn
			// path ignores the source domain entirely, so it stays stable.
			name:          "idempotent: already-repointed stays on notrust",
			srcLocalID:    "ipsShield2.vpn2.example.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "vpn2.example.com",
			want:          "ipsShield2.vpn2.example.com",
		},
		{
			name:          "public_fqdn already carries iface prefix -> no doubling",
			srcLocalID:    "ipsShield1.vpn1.example.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "ipsShield2.vpn2.example.com",
			want:          "ipsShield2.vpn2.example.com",
		},
		{
			// IP endpoint: "<iface>.<ip>" would be malformed, so fall back to
			// the interface-name prefix swap (keeps source domain).
			name:          "IP endpoint falls back to prefix swap",
			srcLocalID:    "ipsShield1.vpn1.example.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "203.0.113.5",
			want:          "ipsShield2.vpn1.example.com",
		},
		{
			name:          "no public_fqdn falls back to prefix swap",
			srcLocalID:    "ipsShield1.vpn1.example.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "",
			want:          "ipsShield2.vpn1.example.com",
		},
		{
			name:          "no public_fqdn, non-prefixed source -> prepend clone name",
			srcLocalID:    "vpn.privycs.com",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "",
			want:          "ipsShield2.vpn.privycs.com",
		},
		{
			name:          "empty source local_id returns empty",
			srcLocalID:    "",
			srcIfaceName:  "ipsShield1",
			cloneIface:    "ipsShield2",
			clonePublicFQ: "vpn2.example.com",
			want:          "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := deriveTwinLocalID(tc.srcLocalID, tc.srcIfaceName, tc.cloneIface, tc.clonePublicFQ)
			if got != tc.want {
				t.Errorf("deriveTwinLocalID(%q,%q,%q,%q) = %q, want %q",
					tc.srcLocalID, tc.srcIfaceName, tc.cloneIface, tc.clonePublicFQ, got, tc.want)
			}
		})
	}
}

// TestDeriveTwinLocalID_DistinctFromClientIDs is a sanity guard for the
// ipsec_validation.go rule that local_id must differ from any connection
// remote_id (client identity). The re-homed server identity is a host FQDN;
// client identities are user@domain — they never collide.
func TestDeriveTwinLocalID_DistinctFromClientIDs(t *testing.T) {
	localID := deriveTwinLocalID("ipsShield1.vpn1.example.com",
		"ipsShield1", "ipsShield2", "vpn2.example.com")
	for _, clientID := range []string{
		"alice-android-shielded@privycs.com",
		"workstation-shielded@privycs.com",
	} {
		if localID == clientID {
			t.Errorf("twin local_id %q collides with client remote_id %q", localID, clientID)
		}
	}
}
