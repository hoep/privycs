package services

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGenerateAndroidSSWANProfile(t *testing.T) {
	out, err := GenerateAndroidSSWANProfile(MobileProfileParams{
		ProfileDisplayName: "Corp VPN", RemoteAddress: "vpn.example.com", RemoteID: "vpn.example.com",
		LocalID: "client@example.com", PKCS12Base64: "UDEy", PKCS12Password: "pw",
		PPKID: "ppk1", PPKSecret: "deadbeef", MTU: 1400,
		BypassNetworks: []string{"192.168.0.0/16"}, DNSServers: []string{"10.0.0.53"},
	})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// Must be valid JSON with the expected shape.
	var m map[string]interface{}
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if m["name"] != "Corp VPN" || m["type"] != "ikev2-cert" {
		t.Errorf("unexpected top-level fields: %v", m["name"])
	}
	for _, want := range []string{"vpn.example.com", "client@example.com", "ppk1", "deadbeef", "192.168.0.0/16", "10.0.0.53"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("expected output to contain %q", want)
		}
	}
}

// The UUID is DETERMINISTIC (UUID v5 from remote addr + client identity): two
// calls with the same connection identity yield the SAME uuid (so re-downloads
// keep the Android KeyChain cert install), while a different connection identity
// yields a DIFFERENT uuid (so distinct profiles don't collide).
func TestGenerateAndroidSSWANProfile_DeterministicUUID(t *testing.T) {
	p := MobileProfileParams{ProfileDisplayName: "X", RemoteAddress: "h", RemoteID: "h", LocalID: "c", PKCS12Base64: "UA=="}
	a, _ := GenerateAndroidSSWANProfile(p)
	b, _ := GenerateAndroidSSWANProfile(p)
	var ma, mb map[string]interface{}
	_ = json.Unmarshal(a, &ma)
	_ = json.Unmarshal(b, &mb)
	if ma["uuid"] != mb["uuid"] {
		t.Error("uuid must be stable across re-downloads of the same connection")
	}
	if ma["uuid"] == "" || ma["uuid"] == nil {
		t.Error("uuid must be set")
	}
	if ma["name"] != mb["name"] || ma["remote"] == nil {
		t.Error("non-uuid fields should be stable")
	}

	// A different connection identity must produce a different UUID.
	p2 := p
	p2.LocalID = "different-client"
	c, _ := GenerateAndroidSSWANProfile(p2)
	var mc map[string]interface{}
	_ = json.Unmarshal(c, &mc)
	if mc["uuid"] == ma["uuid"] {
		t.Error("distinct connection identities must yield distinct uuids")
	}
}
