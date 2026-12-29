package main

import "testing"

// With EAP only the client uses EAP; the server proves itself by certificate.
func TestServerAuthWithEAP(t *testing.T) {
	for method, want := range map[string][2]string{
		"eap-tls": {"pubkey", "pubkey"}, "eap-mschapv2": {"pubkey", "eap-mschapv2"},
		"pubkey": {"pubkey", "pubkey"}, "psk": {"psk", "psk"},
	} {
		cfg := buildSwanctlConfigFromRequest(&IPSecCommandRequest{InterfaceName: "ips0", AuthMethod: method})
		conn := cfg.Connections["ips0"]
		if conn.Local.Auth != want[0] || conn.Remote.Auth != want[1] {
			t.Errorf("%s: local=%s remote=%s", method, conn.Local.Auth, conn.Remote.Auth)
		}
	}
}

// An EAP-TLS interface takes the client certificate with and without EAP, and
// in both cases only one issued by its own CA.
func TestEAPTLSCompanionConnection(t *testing.T) {
	cfg := buildSwanctlConfigFromRequest(&IPSecCommandRequest{
		InterfaceName: "ips0", AuthMethod: "eap-tls", RemoteCACerts: []string{"own-ca.pem"},
	})
	eap := cfg.Connections["ips0-eap"]
	if eap == nil {
		t.Fatal("no EAP-TLS connection")
	}
	if eap.Local.Auth != "pubkey" || eap.Remote.Auth != "eap-tls" {
		t.Errorf("local=%s remote=%s", eap.Local.Auth, eap.Remote.Auth)
	}
	for name, conn := range cfg.Connections {
		if len(conn.Remote.CACerts) != 1 || conn.Remote.CACerts[0] != "own-ca.pem" {
			t.Errorf("%s accepts certificates of %v", name, conn.Remote.CACerts)
		}
	}
	if len(cfg.Secrets) != 0 {
		t.Errorf("unexpected secrets: %d", len(cfg.Secrets))
	}
	if cfg := buildSwanctlConfigFromRequest(&IPSecCommandRequest{InterfaceName: "ips0", AuthMethod: "pubkey"}); len(cfg.Connections) != 1 {
		t.Errorf("certificate interface has %d connections", len(cfg.Connections))
	}
}
