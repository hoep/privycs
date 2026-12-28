package main

import "testing"

// With EAP only the client uses EAP; the server proves itself by certificate.
func TestServerAuthWithEAP(t *testing.T) {
	for method, want := range map[string]string{"eap-tls": "pubkey", "eap-mschapv2": "pubkey", "pubkey": "pubkey", "psk": "psk"} {
		cfg := buildSwanctlConfigFromRequest(&IPSecCommandRequest{InterfaceName: "ips0", AuthMethod: method})
		conn := cfg.Connections["ips0"]
		if conn.Local.Auth != want || conn.Remote.Auth != method {
			t.Errorf("%s: local=%s remote=%s", method, conn.Local.Auth, conn.Remote.Auth)
		}
	}
}
