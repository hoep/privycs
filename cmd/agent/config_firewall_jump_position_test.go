package main

import "testing"

// The Firewall page's jump must sit below the ban rules: at position 1 an
// ACCEPT on that page let a banned address through.
func TestUserChainJumpPosition(t *testing.T) {
	listing := `-P INPUT ACCEPT
-A INPUT -j PRIVYCS-USER-INPUT
-A INPUT -m set --match-set crowdsec-blacklists src -j DROP
-A INPUT -m set --match-set crowdsec6-blacklists src -j DROP
-A INPUT -i lo -j ACCEPT`
	insertAt, jumpAt := userChainJumpPosition(listing, "PRIVYCS-USER-INPUT")
	if insertAt != 4 || jumpAt != 1 {
		t.Fatalf("got insertAt=%d jumpAt=%d, want 4 and 1", insertAt, jumpAt)
	}

	noBans := "-P INPUT ACCEPT\n-A INPUT -i lo -j ACCEPT\n"
	if insertAt, jumpAt := userChainJumpPosition(noBans, "PRIVYCS-USER-INPUT"); insertAt != 1 || jumpAt != 0 {
		t.Fatalf("no bans: got %d/%d, want 1/0", insertAt, jumpAt)
	}

	below := "-A INPUT -m set --match-set crowdsec-blacklists src -j DROP\n-A INPUT -j PRIVYCS-USER-INPUT\n"
	if insertAt, jumpAt := userChainJumpPosition(below, "PRIVYCS-USER-INPUT"); insertAt != 2 || jumpAt != 2 {
		t.Fatalf("already below: got %d/%d, want 2/2", insertAt, jumpAt)
	}
}
