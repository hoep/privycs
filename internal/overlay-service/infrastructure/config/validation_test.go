package config

import "testing"

const wgKey = "QH/U6gXmL3wL+T0/y4P5wTtZc8KqMAlOd9p1H9z7AAA="

func TestValidator_ValidateWireGuardKey(t *testing.T) {
	t.Parallel()
	v := NewValidator()
	if err := v.ValidateWireGuardKey(wgKey); err != nil {
		t.Errorf("valid key: %v", err)
	}
	if err := v.ValidateWireGuardKey(""); err == nil {
		t.Error("empty should fail")
	}
	if err := v.ValidateWireGuardKey("short"); err == nil {
		t.Error("short should fail")
	}
	if err := v.ValidateWireGuardKey("not_base64_!!!_44_characters_long_xxxxxxxxxx"); err == nil {
		t.Error("invalid b64 should fail")
	}
}

func TestValidator_ValidateEndpoint(t *testing.T) {
	t.Parallel()
	v := NewValidator()
	tests := []struct {
		ep      string
		wantErr bool
	}{
		{"", true},
		{"1.2.3.4:51820", false},
		{"1.2.3.4", false}, // no port allowed
		{"vpn.example.com:443", false},
		{"[::1]:51820", false},
		{"[::1", true},       // missing ]
		{"[::1]51820", true}, // missing :
		{"1.2.3.4:notaport", true},
		{"1.2.3.4:99999", true},
		{"$bad$:443", true},
	}
	for _, tc := range tests {
		t.Run(tc.ep, func(t *testing.T) {
			err := v.ValidateEndpoint(tc.ep)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateEndpoint(%q): err=%v wantErr=%v", tc.ep, err, tc.wantErr)
			}
		})
	}
}

func TestValidator_ValidateIPAddress(t *testing.T) {
	t.Parallel()
	v := NewValidator()
	if err := v.ValidateIPAddress("10.0.0.1"); err != nil {
		t.Error("IPv4")
	}
	if err := v.ValidateIPAddress("10.0.0.0/24"); err != nil {
		t.Error("CIDR")
	}
	if err := v.ValidateIPAddress("::1"); err != nil {
		t.Error("IPv6")
	}
	if err := v.ValidateIPAddress(""); err == nil {
		t.Error("empty")
	}
	if err := v.ValidateIPAddress("999.999.999.999"); err == nil {
		t.Error("invalid IP")
	}
	if err := v.ValidateIPAddress("10.0.0.0/zz"); err == nil {
		t.Error("invalid CIDR")
	}
}

func TestValidator_ValidateAllowedIPs(t *testing.T) {
	t.Parallel()
	v := NewValidator()
	if err := v.ValidateAllowedIPs([]string{"10.0.0.0/8", "192.168.0.0/16"}); err != nil {
		t.Fatal(err)
	}
	if err := v.ValidateAllowedIPs([]string{}); err == nil {
		t.Error("empty list rejected")
	}
	if err := v.ValidateAllowedIPs([]string{"10.0.0.0/8", "bad"}); err == nil {
		t.Error("bad entry rejected")
	}
}

func TestValidator_NumericRanges(t *testing.T) {
	t.Parallel()
	v := NewValidator()
	if v.ValidatePersistentKeepalive(0) != nil || v.ValidatePersistentKeepalive(60) != nil {
		t.Error("valid keepalive")
	}
	if v.ValidatePersistentKeepalive(-1) == nil || v.ValidatePersistentKeepalive(99999) == nil {
		t.Error("out-of-range keepalive")
	}
	if v.ValidateListenPort(51820) != nil {
		t.Error("valid port")
	}
	if v.ValidateListenPort(-1) == nil || v.ValidateListenPort(99999) == nil {
		t.Error("out-of-range port")
	}
	if v.ValidateMTU(1420) != nil {
		t.Error("valid MTU")
	}
	if v.ValidateMTU(100) == nil || v.ValidateMTU(99999) == nil {
		t.Error("out-of-range MTU")
	}
}

func TestValidator_ValidatePeerConfig(t *testing.T) {
	t.Parallel()
	v := NewValidator()
	good := &PeerConfig{PublicKey: wgKey, Endpoint: "1.2.3.4:51820", AllowedIPs: []string{"10.0.0.0/24"}}
	if err := v.ValidatePeerConfig(good); err != nil {
		t.Errorf("valid peer: %v", err)
	}
	if err := v.ValidatePeerConfig(nil); err == nil {
		t.Error("nil peer rejected")
	}
	if err := v.ValidatePeerConfig(&PeerConfig{}); err == nil {
		t.Error("empty peer rejected (no PublicKey)")
	}
	if err := v.ValidatePeerConfig(&PeerConfig{PublicKey: wgKey, PresharedKey: "bad", Endpoint: "1:1"}); err == nil {
		t.Error("bad PSK rejected")
	}
	if err := v.ValidatePeerConfig(&PeerConfig{PublicKey: wgKey, Endpoint: ""}); err == nil {
		t.Error("empty endpoint rejected")
	}
	if err := v.ValidatePeerConfig(&PeerConfig{PublicKey: wgKey, Endpoint: "1:1", AllowedIPs: []string{"bad"}}); err == nil {
		t.Error("bad AllowedIP rejected")
	}
	if err := v.ValidatePeerConfig(&PeerConfig{PublicKey: wgKey, Endpoint: "1:1", PersistentKeepalive: -1}); err == nil {
		t.Error("bad keepalive rejected")
	}
}

func TestValidator_ValidateInterfaceConfig(t *testing.T) {
	t.Parallel()
	v := NewValidator()
	if err := v.ValidateInterfaceConfig(nil); err == nil {
		t.Error("nil rejected")
	}
	if err := v.ValidateInterfaceConfig(&InterfaceConfig{}); err != nil {
		t.Error("empty (privKey optional) should pass")
	}
	if err := v.ValidateInterfaceConfig(&InterfaceConfig{PrivateKey: "short"}); err == nil {
		t.Error("bad privKey rejected")
	}
	if err := v.ValidateInterfaceConfig(&InterfaceConfig{Address: []string{"bad"}}); err == nil {
		t.Error("bad address rejected")
	}
	if err := v.ValidateInterfaceConfig(&InterfaceConfig{MTU: 100}); err == nil {
		t.Error("bad MTU rejected")
	}
	if err := v.ValidateInterfaceConfig(&InterfaceConfig{ListenPort: 99999}); err == nil {
		t.Error("bad port rejected")
	}
	if err := v.ValidateInterfaceConfig(&InterfaceConfig{PrivateKey: wgKey, Address: []string{"10.0.0.1/24"}, MTU: 1420, ListenPort: 51820}); err != nil {
		t.Errorf("valid config: %v", err)
	}
}
