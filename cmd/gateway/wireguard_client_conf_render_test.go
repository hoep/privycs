package main

import (
	"strings"
	"testing"
)

func TestRenderWireGuardClientConf_FullClient(t *testing.T) {
	psk := "PSKPSKPSK="
	cfg := &ClientConfigData{
		PeerPrivateKey: "PRIV=", PeerAddress: "10.8.0.2/32, fd42:8::2/128", DNS: "10.8.0.1",
		MTU: 1420, ServerPublicKey: "SRV=", PresharedKey: &psk,
		AllowedIPs: "0.0.0.0/0, ::/0", ServerEndpoint: "vpn.example.org", ServerPort: 51820,
		PersistentKeepalive: 25,
	}
	got := renderWireGuardClientConf(cfg, "Anna laptop")
	want := "[Interface]\n# Anna laptop\nPrivateKey = PRIV=\nAddress = 10.8.0.2/32, fd42:8::2/128\nDNS = 10.8.0.1\nMTU = 1420\n" +
		"\n[Peer]\nPublicKey = SRV=\nPresharedKey = PSKPSKPSK=\nAllowedIPs = 0.0.0.0/0, ::/0\nEndpoint = vpn.example.org:51820\nPersistentKeepalive = 25\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderWireGuardClientConf_IPv6EndpointBracketsAndAWG(t *testing.T) {
	cfg := &ClientConfigData{
		PeerPrivateKey: "PRIV=", ServerPublicKey: "SRV=", AllowedIPs: "10.0.0.0/24",
		ServerEndpoint: "2001:db8::1", ServerPort: 51821,
		ObfuscationEnabled: true, ObfuscationConfigLines: "Jc = 7\nJmin = 16\n",
	}
	got := renderWireGuardClientConf(cfg, "")
	for _, line := range []string{"Endpoint = [2001:db8::1]:51821\n", "Jc = 7\nJmin = 16\n"} {
		if !strings.Contains(got, line) {
			t.Errorf("missing %q in:\n%s", line, got)
		}
	}
	// A router peer without a tunnel address gets no Address line, and no
	// keepalive line when none is set.
	for _, absent := range []string{"Address =", "PersistentKeepalive", "PresharedKey", "# "} {
		if strings.Contains(got, absent) {
			t.Errorf("unexpected %q in:\n%s", absent, got)
		}
	}
}
