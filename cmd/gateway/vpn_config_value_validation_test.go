package main

import "testing"

func validOpenVPNValues() openvpnConfigValues {
	// Mirrors the production interfaces (all must keep validating).
	return openvpnConfigValues{
		ListenPort: 1194, Protocol: "udp6", Cipher: "AES-256-GCM", AuthDigest: "SHA256",
		Compress: "", TLSMode: "tls-auth", KeepaliveInterval: 10, KeepaliveTimeout: 120,
		PushDNS: []string{"10.100.10.150", "127.0.0.1"},
		// CIDR from the form, OpenVPN syntax as stored by the config sync.
		PushRoutes: []string{"192.168.1.0/24", "fd00::/64", "10.100.10.150 255.255.255.255 vpn_gateway",
			"127.0.0.1 255.255.255.255 vpn_gateway", "10.0.0.0 255.0.0.0"},
	}
}

func TestValidateOpenVPNConfigValues(t *testing.T) {
	if err := validateOpenVPNConfigValues(validOpenVPNValues()); err != nil {
		t.Fatalf("production-like values rejected: %v", err)
	}
	bad := map[string]func(*openvpnConfigValues){
		"newline injection in DNS": func(v *openvpnConfigValues) { v.PushDNS = []string{"1.1.1.1\nroute-up /bin/sh"} },
		"route bad netmask":        func(v *openvpnConfigValues) { v.PushRoutes = []string{"192.168.1.0 255.0.255.0"} },
		"route bad gateway":        func(v *openvpnConfigValues) { v.PushRoutes = []string{"10.0.0.0 255.0.0.0 evil"} },
		"route newline":            func(v *openvpnConfigValues) { v.PushRoutes = []string{"10.0.0.0/8\nup /bin/sh"} },
		"port out of range":        func(v *openvpnConfigValues) { v.ListenPort = 70000 },
		"unknown protocol":         func(v *openvpnConfigValues) { v.Protocol = "sctp" },
		"cipher with space":        func(v *openvpnConfigValues) { v.Cipher = "AES-256-GCM\npush x" },
		"keepalive timeout short":  func(v *openvpnConfigValues) { v.KeepaliveInterval, v.KeepaliveTimeout = 60, 100 },
		"unknown compress":         func(v *openvpnConfigValues) { v.Compress = "zstd" },
		"unknown tls mode":         func(v *openvpnConfigValues) { v.TLSMode = "none" },
		"description newline":      func(v *openvpnConfigValues) { v.Description = "a\nb" },
	}
	for name, mutate := range bad {
		v := validOpenVPNValues()
		mutate(&v)
		if err := validateOpenVPNConfigValues(v); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}

func TestValidateIPSecConfigValues(t *testing.T) {
	ok := ipsecConfigValues{
		InterfaceName: "ipsShield1", LocalID: "vpn.example.test", RemoteID: "%any",
		IKEProposals: []string{"aes256gcm16-prfsha384-ecp384", "default"},
		LocalTS:      []string{"0.0.0.0/0", "::/0", "dynamic", "10.0.0.0/24[udp/53]"},
		PushDNS:      []string{"10.100.10.150"}, RemoteAddrs: []string{"%any"},
	}
	if err := validateIPSecConfigValues(ok); err != nil {
		t.Fatalf("valid values rejected: %v", err)
	}
	bad := map[string]func(*ipsecConfigValues){
		"name with space":      func(v *ipsecConfigValues) { v.InterfaceName = "ips 1" },
		"name too long":        func(v *ipsecConfigValues) { v.InterfaceName = "ipsecinterface12" },
		"brace in local id":    func(v *ipsecConfigValues) { v.LocalID = "a}\nconnections {" },
		"proposal injection":   func(v *ipsecConfigValues) { v.ESPProposals = []string{"aes256\n}"} },
		"dns not ip":           func(v *ipsecConfigValues) { v.PushDNS = []string{"1.1.1.1\n}"} },
		"ts garbage":           func(v *ipsecConfigValues) { v.RemoteTS = []string{"anything"} },
		"ts bad suffix":        func(v *ipsecConfigValues) { v.RemoteTS = []string{"10.0.0.0/8[x\n]"} },
		"quote in remote addr": func(v *ipsecConfigValues) { v.RemoteAddrs = []string{`a"b`} },
	}
	for name, mutate := range bad {
		v := ok
		mutate(&v)
		if err := validateIPSecConfigValues(v); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}

func TestValidateWireGuardConfigValues(t *testing.T) {
	if err := validateWireGuardConfigValues(51820, 1280, []string{"10.100.10.150", "fd00::1", "corp.example.test"}); err != nil {
		t.Fatalf("valid values rejected: %v", err)
	}
	if err := validateWireGuardConfigValues(0, 0, nil); err != nil {
		t.Fatalf("0 = keep must pass: %v", err)
	}
	for name, args := range map[string][3]interface{}{
		"port":     {70000, 1420, []string(nil)},
		"mtu":      {51820, 100, []string(nil)},
		"dns line": {51820, 1420, []string{"1.1.1.1\nPostUp = x"}},
	} {
		if err := validateWireGuardConfigValues(args[0].(int), args[1].(int), args[2].([]string)); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}
