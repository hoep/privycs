package main

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestGenerateWGKeyPair(t *testing.T) {
	priv, pub, err := generateWGKeyPair()
	if err != nil {
		t.Fatalf("keygen failed: %v", err)
	}
	// WireGuard base64 keys decode to exactly 32 bytes.
	for name, k := range map[string]string{"private": priv, "public": pub} {
		raw, derr := base64.StdEncoding.DecodeString(k)
		if derr != nil {
			t.Errorf("%s key not valid base64: %v", name, derr)
		}
		if len(raw) != 32 {
			t.Errorf("%s key decodes to %d bytes, want 32", name, len(raw))
		}
	}
	if priv == pub {
		t.Errorf("private and public key must differ")
	}
	// Two calls must produce different keypairs.
	priv2, _, _ := generateWGKeyPair()
	if priv == priv2 {
		t.Errorf("keygen is not random")
	}
	psk, err := generateWGPresharedKey()
	if err != nil {
		t.Fatalf("psk gen failed: %v", err)
	}
	if raw, _ := base64.StdEncoding.DecodeString(psk); len(raw) != 32 {
		t.Errorf("psk decodes to %d bytes, want 32", len(raw))
	}
}

func TestGenerateExternalWGConfig_Standard(t *testing.T) {
	cfg := generateExternalWGConfig(externalConfigParams{
		profile:             extProfileStandard,
		devicePrivateKey:    "DEVPRIV",
		deviceAddress:       "10.100.50.253/24",
		serverPublicKey:     "SRVPUB",
		serverEndpoint:      "vpn.example.com:51820",
		presharedKey:        "PSK",
		allowedIPs:          []string{"10.100.50.254/32", "10.10.10.0/24"},
		persistentKeepalive: 25,
	})

	for _, want := range []string{
		"[Interface]",
		"PrivateKey = DEVPRIV",
		"Address = 10.100.50.253/24",
		"[Peer]",
		"PublicKey = SRVPUB",
		"PresharedKey = PSK",
		"AllowedIPs = 10.100.50.254/32, 10.10.10.0/24",
		"Endpoint = vpn.example.com:51820",
		"PersistentKeepalive = 25",
	} {
		if !strings.Contains(cfg, want) {
			t.Errorf("standard config missing %q\n---\n%s", want, cfg)
		}
	}
	// Standard dial-out config must not advertise a ListenPort it didn't ask for.
	if strings.Contains(cfg, "ListenPort") {
		t.Errorf("unexpected ListenPort in dial-out config:\n%s", cfg)
	}
	// LF only — no CRLF.
	if strings.Contains(cfg, "\r") {
		t.Errorf("config must use LF line endings, found CR")
	}
}

func TestGenerateExternalWGConfig_FritzboxIsMinimal(t *testing.T) {
	// FRITZ!Box profile: the box's OWN LAN IP in Address (NAT-suppression trick),
	// only far-side destinations in AllowedIPs, no DNS/MTU/Table/hooks/comments.
	cfg := generateExternalWGConfig(externalConfigParams{
		profile:             extProfileFritzbox,
		devicePrivateKey:    "FBPRIV",
		deviceAddress:       "192.168.178.1/24", // the box LAN IP, NOT a tunnel /32
		serverPublicKey:     "SRVPUB",
		serverEndpoint:      "vpn.example.com:51820",
		presharedKey:        "PSK",
		allowedIPs:          []string{"10.100.50.254/32", "10.10.10.0/24"},
		persistentKeepalive: 25,
	})

	if !strings.Contains(cfg, "Address = 192.168.178.1/24") {
		t.Errorf("fritzbox Address should be the box LAN IP:\n%s", cfg)
	}
	for _, forbidden := range []string{"DNS", "MTU", "Table", "PreUp", "PostUp", "#", ";"} {
		if strings.Contains(cfg, forbidden) {
			t.Errorf("fritzbox config must not contain %q (FRITZ!OS rewrites/refuses it)\n%s", forbidden, cfg)
		}
	}
	if !strings.Contains(cfg, "PersistentKeepalive = 25") {
		t.Errorf("fritzbox config should keep PersistentKeepalive=25")
	}
}

func TestGenerateExternalWGConfig_ListenerOmitsEndpoint(t *testing.T) {
	// When the device LISTENS (we dial it) it has a ListenPort and no Endpoint/keepalive.
	cfg := generateExternalWGConfig(externalConfigParams{
		profile:          extProfileStandard,
		devicePrivateKey: "DEVPRIV",
		deviceAddress:    "10.100.50.253/24",
		deviceListenPort: 51820,
		serverPublicKey:  "SRVPUB",
		allowedIPs:       []string{"10.100.50.254/32"},
	})
	if !strings.Contains(cfg, "ListenPort = 51820") {
		t.Errorf("listener config should include ListenPort:\n%s", cfg)
	}
	if strings.Contains(cfg, "Endpoint =") {
		t.Errorf("listener config must not include Endpoint:\n%s", cfg)
	}
}

func TestParseExternalWGConfig_FritzboxExport(t *testing.T) {
	// A real-shaped FRITZ!Box "share connection" export: MyFRITZ FQDN endpoint,
	// PresharedKey, PersistentKeepalive=25.
	raw := "[Interface]\n" +
		"PrivateKey = aaaa\n" +
		"Address = 192.168.178.201/24\n" +
		"ListenPort = 57062\n" +
		"DNS = 192.168.178.1\n" +
		"\n" +
		"[Peer]\n" +
		"PublicKey = FBPUBKEY\n" +
		"PresharedKey = FBPSK\n" +
		"AllowedIPs = 192.168.178.0/24\n" +
		"Endpoint = abcdef.myfritz.net:57062\n" +
		"PersistentKeepalive = 25\n"

	got, err := parseExternalWGConfig(raw)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if got.peerPublicKey != "FBPUBKEY" {
		t.Errorf("peerPublicKey = %q", got.peerPublicKey)
	}
	if got.peerPresharedKey != "FBPSK" {
		t.Errorf("peerPresharedKey = %q", got.peerPresharedKey)
	}
	if got.peerEndpoint != "abcdef.myfritz.net:57062" {
		t.Errorf("peerEndpoint = %q", got.peerEndpoint)
	}
	if len(got.peerAllowedIPs) != 1 || got.peerAllowedIPs[0] != "192.168.178.0/24" {
		t.Errorf("peerAllowedIPs = %v", got.peerAllowedIPs)
	}
	if got.persistentKeepalive != 25 {
		t.Errorf("persistentKeepalive = %d", got.persistentKeepalive)
	}
	if len(got.interfaceAddress) != 1 || got.interfaceAddress[0] != "192.168.178.201/24" {
		t.Errorf("interfaceAddress = %v", got.interfaceAddress)
	}
}

func TestParseExternalWGConfig_LenientWhitespaceCommentsCaseCRLF(t *testing.T) {
	// CRLF line endings, full-line + inline comments, lower-case section names,
	// multi-CIDR AllowedIPs — all must parse.
	raw := "# exported by some router\r\n" +
		"[interface]\r\n" +
		"  privatekey = pk \r\n" +
		"address = 10.0.0.2/32\r\n" +
		"\r\n" +
		"[peer] ; the server\r\n" +
		"PublicKey=SRVPUB  # inline\r\n" +
		"AllowedIPs = 10.0.0.1/32 , 192.168.1.0/24\r\n" +
		"Endpoint = 203.0.113.5:51820\r\n"

	got, err := parseExternalWGConfig(raw)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if got.peerPublicKey != "SRVPUB" {
		t.Errorf("peerPublicKey = %q (inline comment not stripped?)", got.peerPublicKey)
	}
	if len(got.peerAllowedIPs) != 2 || got.peerAllowedIPs[1] != "192.168.1.0/24" {
		t.Errorf("peerAllowedIPs = %v", got.peerAllowedIPs)
	}
	if got.peerEndpoint != "203.0.113.5:51820" {
		t.Errorf("peerEndpoint = %q", got.peerEndpoint)
	}
}

func TestParseExternalWGConfig_NoPeerKeyErrors(t *testing.T) {
	_, err := parseExternalWGConfig("[Interface]\nPrivateKey = x\nAddress = 10.0.0.2/32\n")
	if err == nil {
		t.Fatalf("expected error when [Peer] PublicKey is missing")
	}
}

func TestParseGenerateRoundTrip(t *testing.T) {
	// Generating then parsing should recover the peer fields.
	cfg := generateExternalWGConfig(externalConfigParams{
		profile:             extProfileStandard,
		devicePrivateKey:    "DEVPRIV",
		deviceAddress:       "10.100.50.253/24",
		serverPublicKey:     "SRVPUB",
		serverEndpoint:      "vpn.example.com:51820",
		allowedIPs:          []string{"10.100.50.254/32", "10.10.10.0/24"},
		persistentKeepalive: 25,
	})
	got, err := parseExternalWGConfig(cfg)
	if err != nil {
		t.Fatalf("round-trip parse failed: %v", err)
	}
	if got.peerPublicKey != "SRVPUB" || got.peerEndpoint != "vpn.example.com:51820" {
		t.Errorf("round-trip mismatch: %+v", got)
	}
	if len(got.peerAllowedIPs) != 2 {
		t.Errorf("round-trip AllowedIPs = %v", got.peerAllowedIPs)
	}
}
