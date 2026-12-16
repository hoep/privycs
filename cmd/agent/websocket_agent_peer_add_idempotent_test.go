package main

import (
	"strings"
	"testing"
)

func TestConfigWithPeer_RepeatedAddReplaces(t *testing.T) {
	key := strings.Repeat("A", 43) + "="
	conf := "[Interface]\nPrivateKey = x\nListenPort = 51820\n\n[Peer]\nPublicKey = " + strings.Repeat("B", 43) + "=\nAllowedIPs = 10.0.0.9/32\n"
	p := &AddPeerPayload{PublicKey: key, AllowedIPs: []string{"10.0.0.2/32"}}

	once := configWithPeer(conf, p)
	twice := configWithPeer(once, p)
	if n := strings.Count(twice, "PublicKey = "+key); n != 1 {
		t.Fatalf("repeated add left %d sections for the key:\n%s", n, twice)
	}
	if twice != once {
		t.Fatalf("a repeated add must not change the config:\n--- once\n%s\n--- twice\n%s", once, twice)
	}
	if !strings.Contains(twice, strings.Repeat("B", 43)+"=") {
		t.Fatal("other peers must stay")
	}

	p.AllowedIPs = []string{"10.0.0.3/32"}
	changed := configWithPeer(twice, p)
	if strings.Count(changed, "PublicKey = "+key) != 1 || !strings.Contains(changed, "10.0.0.3/32") || strings.Contains(changed, "10.0.0.2/32") {
		t.Fatalf("an add with new values must replace the section:\n%s", changed)
	}
}
