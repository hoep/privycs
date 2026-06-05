package services

import "testing"

func TestIsValidWGPeerType(t *testing.T) {
	valid := []string{"mobile", "laptop", "desktop", "server", "router", "iot", "vpn_exit", "connect_client", "other"}
	for _, v := range valid {
		if !IsValidWGPeerType(v) {
			t.Errorf("IsValidWGPeerType(%q) = false, want true", v)
		}
	}
	for _, inv := range []string{"", "Mobile", "gateway", "client", "unknown"} {
		if IsValidWGPeerType(inv) {
			t.Errorf("IsValidWGPeerType(%q) = true, want false", inv)
		}
	}
}

// Pins the exact HandleUpdatePeer normalization rule: empty stays empty (means
// "not provided"); a valid type is unchanged; an unknown non-empty type -> "other".
func TestNormalizeWGPeerType(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},                 // not provided -> unchanged (NOT "other")
		{"mobile", "mobile"},     // valid -> unchanged
		{"vpn_exit", "vpn_exit"}, // valid -> unchanged
		{"connect_client", "connect_client"},
		{"bogus", "other"},  // unknown non-empty -> other
		{"Mobile", "other"}, // case-sensitive: not the canonical lowercase
		{"gateway", "other"},
	}
	for _, c := range cases {
		if got := NormalizeWGPeerType(c.in); got != c.want {
			t.Errorf("NormalizeWGPeerType(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
