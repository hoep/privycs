package main

import "testing"

func ovpnMergeExisting() *OpenVPNInterface {
	v6 := "fd00:1::1/64"
	empty := ""
	net := "10.8.0.1/24"
	e := &OpenVPNInterface{}
	e.Description = "old"
	e.PushDNS = []string{"1.1.1.1"}
	e.PushRoutes = []string{"192.168.1.0/24"}
	e.ServerNetworkIPv6 = &v6
	e.ServerNetwork = &net
	e.Compress = &empty
	e.LogVerbosity = 3
	e.ClientToClient = true
	e.Autostart = true
	e.ListenPort = 1194
	e.Protocol = "udp"
	e.Cipher = "AES-256-GCM"
	e.AuthDigest = "SHA256"
	e.KeepaliveInterval = 10
	e.KeepaliveTimeout = 120
	e.MaxClients = 100
	e.TunMTU = 1420
	e.TLSMode = "tls-auth"
	e.InterfaceRole = "server"
	e.InterfaceMode = "server"
	e.InterfaceType = "server"
	return e
}

func sentKeys(keys ...string) func(string) bool {
	m := map[string]bool{}
	for _, k := range keys {
		m[k] = true
	}
	return func(k string) bool { return m[k] }
}

// Sent keys win even when empty/false/0: switching off and clearing works.
func TestMergeOpenVPNUpdate_SentKeysClear(t *testing.T) {
	ex := ovpnMergeExisting()
	req := OpenVPNInterfaceCreateRequest{}
	eff := mergeOpenVPNUpdate(req, ex, sentKeys("description", "push_dns", "push_routes",
		"server_network_ipv6", "log_verbosity", "client_to_client", "autostart"))
	if eff.Description != "" || len(eff.PushDNS) != 0 || len(eff.PushRoutes) != 0 {
		t.Fatalf("description/dns/routes not cleared: %+v", eff)
	}
	if eff.ServerNetworkIPv6 != nil {
		t.Fatal("IPv6 pool must be disabled by an empty value")
	}
	if eff.LogVerbosity != 0 || eff.ClientToClient || eff.Autostart {
		t.Fatalf("verbosity 0 / client-to-client off / autostart off not kept: %+v", eff)
	}
}

// Keys not sent keep the stored values (partial API updates stay safe).
func TestMergeOpenVPNUpdate_UnsentKeysKeep(t *testing.T) {
	ex := ovpnMergeExisting()
	eff := mergeOpenVPNUpdate(OpenVPNInterfaceCreateRequest{}, ex, sentKeys())
	if eff.Description != "old" || len(eff.PushDNS) != 1 || eff.ServerNetworkIPv6 == nil ||
		eff.LogVerbosity != 3 || !eff.ClientToClient || !eff.Autostart {
		t.Fatalf("unsent keys must keep stored values: %+v", eff)
	}
}

func ovpnChanged(ex *OpenVPNInterface, eff openvpnUpdateEffective) bool {
	return openvpnServerConfigChanged(ex, eff, ex.ListenPort, ex.Protocol, ptrToString(ex.ServerNetwork),
		ex.Cipher, ex.AuthDigest, ex.KeepaliveInterval, ex.KeepaliveTimeout, ex.MaxClients,
		ex.TunMTU, ex.TLSMode, ex.InterfaceRole, ex.InterfaceMode, ex.InterfaceType)
}

// A description/autostart-only save is not a server config change (no
// restart, no dropped clients); "none" compression equals the stored ”.
func TestOpenVPNServerConfigChanged_DescriptionOnly(t *testing.T) {
	ex := ovpnMergeExisting()
	req := OpenVPNInterfaceCreateRequest{}
	req.Description = "new"
	req.Compress = "none"
	req.PushDNS = []string{"1.1.1.1"}
	req.PushRoutes = []string{"192.168.1.0/24"}
	req.ServerNetworkIPv6 = "fd00:1::1/64"
	req.LogVerbosity = 3
	req.ClientToClient = true
	eff := mergeOpenVPNUpdate(req, ex, sentKeys("description", "compress", "push_dns", "push_routes",
		"server_network_ipv6", "log_verbosity", "client_to_client", "autostart"))
	if ovpnChanged(ex, eff) {
		t.Fatal("description-only save must not count as a server config change")
	}
	eff.PushDNS = nil
	if !ovpnChanged(ex, eff) {
		t.Fatal("removing the DNS servers is a config change")
	}
}
