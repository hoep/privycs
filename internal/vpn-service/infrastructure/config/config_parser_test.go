package config

import (
	"net"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/internal/vpn-service/test_helpers"
)

func TestDefaultConfigParser_ParseWireGuardConfig(t *testing.T) {
	parser := NewDefaultConfigParser()

	// Load test IPs dynamically for test config
	testIPs, err := test_helpers.LoadTestIPs()
	if err != nil {
		t.Fatalf("Failed to load test IPs: %v", err)
	}

	privateKey, _ := testIPs.GetKey("wg_private")
	pubKey1, _ := testIPs.GetKey("wg_public_1")
	pubKey2, _ := testIPs.GetKey("wg_public_2")
	interfaceAddr := testIPs.VPNNetworks["wg_interface_1"]
	peerAddr1 := testIPs.PeerIPs["peer_1"]
	peerAddr2 := testIPs.PeerIPs["peer_2"]
	interfaceAddr2 := testIPs.VPNNetworks["wg_interface_2"]
	endpoint1 := testIPs.Endpoints["server_2"]
	endpoint2 := testIPs.Endpoints["server_3"]

	// Dynamic DNS servers
	dnsServer1 := "1.1.1.1"
	dnsServer2 := "8.8.8.8"

	testConfig := `[Interface]
PrivateKey = ` + privateKey + `
Address = ` + interfaceAddr + `
ListenPort = 51820
DNS = ` + dnsServer1 + `, ` + dnsServer2 + `

[Peer]
PublicKey = ` + pubKey1 + `
AllowedIPs = ` + peerAddr1 + `
Endpoint = ` + endpoint1 + `

[Peer]
PublicKey = ` + pubKey2 + `
AllowedIPs = ` + peerAddr2 + `, ` + interfaceAddr2 + `
Endpoint = ` + endpoint2 + `
PersistentKeepalive = 25`

	config, err := parser.ParseWireGuardConfig(testConfig)
	if err != nil {
		t.Fatalf("Failed to parse WireGuard config: %v", err)
	}

	// Test Interface section
	if config.Interface.PrivateKey != privateKey {
		t.Errorf("Expected private key not found")
	}
	if len(config.Interface.Address) != 1 || config.Interface.Address[0] != interfaceAddr {
		t.Errorf("Expected address %s, got %v", interfaceAddr, config.Interface.Address)
	}
	if config.Interface.ListenPort != "51820" {
		t.Errorf("Expected listen port 51820, got %s", config.Interface.ListenPort)
	}
	if len(config.Interface.DNS) != 2 {
		t.Errorf("Expected 2 DNS servers, got %d", len(config.Interface.DNS))
	}

	// Test Peer sections
	if len(config.Peers) != 2 {
		t.Fatalf("Expected 2 peers, got %d", len(config.Peers))
	}

	peer1 := config.Peers[0]
	if peer1.PublicKey != pubKey1 {
		t.Errorf("Expected peer1 public key not found")
	}
	if len(peer1.AllowedIPs) != 1 || peer1.AllowedIPs[0] != peerAddr1 {
		t.Errorf("Expected peer1 allowed IP %s, got %v", peerAddr1, peer1.AllowedIPs)
	}

	peer2 := config.Peers[1]
	if peer2.PersistentKeepalive != "25" {
		t.Errorf("Expected peer2 keepalive 25, got %s", peer2.PersistentKeepalive)
	}
	if len(peer2.AllowedIPs) != 2 {
		t.Errorf("Expected peer2 to have 2 allowed IPs, got %d", len(peer2.AllowedIPs))
	}
}

func TestDefaultConfigParser_ParseOpenVPNConfig(t *testing.T) {
	parser := NewDefaultConfigParser()

	// Load dynamic values for OpenVPN test
	ovpnTestIPs, _ := test_helpers.LoadTestIPs()
	ovpnNetwork := ovpnTestIPs.VPNNetworks["ovpn_interface_1"]
	ovpnRouteNetwork := ovpnTestIPs.IPPools["pool_1"]
	ovpnDNS := "8.8.8.8"

	// Convert CIDR to OpenVPN format
	ovpnNetworkParts := strings.Split(ovpnNetwork, "/")
	ovpnRouteNetworkParts := strings.Split(ovpnRouteNetwork, "/")

	testConfig := `# OpenVPN Server Configuration
port 1194
proto udp
dev tun
ca ca.crt
cert server.crt
key server.key
dh dh2048.pem
server ` + ovpnNetworkParts[0] + ` 255.255.255.0
push "route ` + ovpnRouteNetworkParts[0] + ` 255.255.255.0"
push "dhcp-option DNS ` + ovpnDNS + `"
client-to-client
duplicate-cn
keepalive 10 120
comp-lzo
user nobody
group nogroup
persist-key
persist-tun
status openvpn-status.log
verb 3`

	config, err := parser.ParseOpenVPNConfig(testConfig)
	if err != nil {
		t.Fatalf("Failed to parse OpenVPN config: %v", err)
	}

	// Test directive parsing
	if ports, exists := config.Directives["port"]; !exists || len(ports) != 1 || ports[0] != "1194" {
		t.Errorf("Expected port 1194, got %v", config.Directives["port"])
	}

	if protos, exists := config.Directives["proto"]; !exists || len(protos) != 1 || protos[0] != "udp" {
		t.Errorf("Expected proto udp, got %v", config.Directives["proto"])
	}

	if devs, exists := config.Directives["dev"]; !exists || len(devs) != 1 || devs[0] != "tun" {
		t.Errorf("Expected dev tun, got %v", config.Directives["dev"])
	}

	if pushes, exists := config.Directives["push"]; !exists || len(pushes) != 2 {
		t.Errorf("Expected 2 push directives, got %v", config.Directives["push"])
	}
}

func TestDefaultConfigParser_GenerateWireGuardPeerConfig(t *testing.T) {
	parser := NewDefaultConfigParser()

	// Load test IPs dynamically
	testIPs, err := test_helpers.LoadTestIPs()
	if err != nil {
		t.Fatalf("Failed to load test IPs: %v", err)
	}

	// Create test interface
	network, err := testIPs.GetNetwork("wg_interface_1")
	if err != nil {
		t.Fatalf("Failed to get network: %v", err)
	}

	// Create interface config
	interfaceConfig := entities.InterfaceConfig{
		Address:    *network,
		ListenPort: 51820,
		MTU:        1420,
	}

	iface, err := entities.NewVPNInterface("wg0", entities.VPNTypeWireGuard, interfaceConfig)
	if err != nil {
		t.Fatalf("Failed to create interface: %v", err)
	}

	// Set interface config with dynamic key
	serverKey, _ := testIPs.GetKey("server_key")
	iface.Config.PublicKey = serverKey
	// Set DNS servers dynamically
	dnsServer1 := "1.1.1.1"
	dnsServer2 := "8.8.8.8"
	iface.Config.DNS = []net.IP{net.ParseIP(dnsServer1), net.ParseIP(dnsServer2)}

	// Create test peer with dynamic IP
	peerNet, err := testIPs.GetPeerIP("peer_1")
	if err != nil {
		t.Fatalf("Failed to get peer network: %v", err)
	}

	peerKey, _ := testIPs.GetKey("peer_key_1")
	peer, err := entities.NewPeer("test-interface", "Test Peer", peerKey, []net.IPNet{*peerNet})
	if err != nil {
		t.Fatalf("Failed to create peer: %v", err)
	}

	// Set peer endpoint with dynamic endpoint
	endpoint, err := testIPs.GetEndpoint("server_1")
	if err != nil {
		t.Fatalf("Failed to get endpoint: %v", err)
	}
	peer.Endpoint = endpoint
	peer.PersistentKeepalive = 25

	// Generate config
	config, err := parser.GenerateWireGuardPeerConfig(iface, peer)
	if err != nil {
		t.Fatalf("Failed to generate peer config: %v", err)
	}

	// Verify generated config
	if !strings.Contains(config, "[Interface]") {
		t.Errorf("Generated config missing [Interface] section")
	}
	if !strings.Contains(config, "[Peer]") {
		t.Errorf("Generated config missing [Peer] section")
	}
	expectedPeerAddr := testIPs.PeerIPs["peer_1"]
	expectedServerKey, _ := testIPs.GetKey("server_key")
	expectedEndpoint := testIPs.Endpoints["server_1"]

	if !strings.Contains(config, "Address = "+expectedPeerAddr) {
		t.Errorf("Generated config missing peer address")
	}
	dnsExpected := dnsServer1 + ", " + dnsServer2
	if !strings.Contains(config, "DNS = "+dnsExpected) {
		t.Errorf("Generated config missing DNS servers")
	}
	if !strings.Contains(config, "PublicKey = "+expectedServerKey) {
		t.Errorf("Generated config missing server public key")
	}
	if !strings.Contains(config, "Endpoint = "+expectedEndpoint) {
		t.Errorf("Generated config missing endpoint")
	}
	if !strings.Contains(config, "PersistentKeepalive = 25") {
		t.Errorf("Generated config missing keepalive")
	}
}

func TestDefaultConfigParser_GenerateOpenVPNPeerConfig(t *testing.T) {
	parser := NewDefaultConfigParser()

	// Load test IPs dynamically
	testIPs, err := test_helpers.LoadTestIPs()
	if err != nil {
		t.Fatalf("Failed to load test IPs: %v", err)
	}

	// Create test interface
	network, err := testIPs.GetNetwork("ovpn_interface_1")
	if err != nil {
		t.Fatalf("Failed to get network: %v", err)
	}

	// Create interface config for OpenVPN
	ovpnInterfaceConfig := entities.InterfaceConfig{
		Address:    *network,
		ListenPort: 1194,
		MTU:        1500,
	}

	iface, err := entities.NewVPNInterface("ovpn0", entities.VPNTypeOpenVPN, ovpnInterfaceConfig)
	if err != nil {
		t.Fatalf("Failed to create interface: %v", err)
	}

	// Create test peer with dynamic IP
	peerNet, err := testIPs.GetPeerIP("peer_2")
	if err != nil {
		t.Fatalf("Failed to get peer network: %v", err)
	}

	peerKey, _ := testIPs.GetKey("peer_key_2")
	peer, err := entities.NewPeer("test-interface", "Test Client", peerKey, []net.IPNet{*peerNet})
	if err != nil {
		t.Fatalf("Failed to create peer: %v", err)
	}

	// Set peer endpoint with dynamic endpoint
	endpoint, err := testIPs.GetEndpoint("ovpn_server")
	if err != nil {
		t.Fatalf("Failed to get endpoint: %v", err)
	}
	peer.Endpoint = endpoint

	// Generate config
	config, err := parser.GenerateOpenVPNPeerConfig(iface, peer)
	if err != nil {
		t.Fatalf("Failed to generate OpenVPN peer config: %v", err)
	}

	// Verify generated config
	expectedDirectives := []string{
		"client",
		"dev tun",
		"proto udp",
		"remote vpn.example.com 1194",
		"resolv-retry infinite",
		"nobind",
		"persist-key",
		"persist-tun",
		"verb 3",
	}

	for _, directive := range expectedDirectives {
		if !strings.Contains(config, directive) {
			t.Errorf("Generated OpenVPN config missing directive: %s", directive)
		}
	}
}

func TestDefaultConfigParser_EmptyConfig(t *testing.T) {
	parser := NewDefaultConfigParser()

	// Test empty WireGuard config
	wgConfig, err := parser.ParseWireGuardConfig("")
	if err != nil {
		t.Errorf("Expected no error for empty config, got: %v", err)
	}
	if len(wgConfig.Peers) != 0 {
		t.Errorf("Expected 0 peers for empty config, got %d", len(wgConfig.Peers))
	}

	// Test empty OpenVPN config
	ovpnConfig, err := parser.ParseOpenVPNConfig("")
	if err != nil {
		t.Errorf("Expected no error for empty config, got: %v", err)
	}
	if len(ovpnConfig.Directives) != 0 {
		t.Errorf("Expected 0 directives for empty config, got %d", len(ovpnConfig.Directives))
	}
}

func TestDefaultConfigParser_InvalidConfig(t *testing.T) {
	parser := NewDefaultConfigParser()

	// Test WireGuard config with invalid format
	invalidWgConfig := `[Interface
PrivateKey = invalid-format
[Peer
PublicKey = also-invalid`

	wgConfig, err := parser.ParseWireGuardConfig(invalidWgConfig)
	if err != nil {
		t.Errorf("Parser should handle invalid format gracefully, got: %v", err)
	}
	// Should still create a config object, even if malformed
	if wgConfig == nil {
		t.Error("Expected config object, got nil")
	}
}

func TestDefaultConfigParser_CommentsAndWhitespace(t *testing.T) {
	parser := NewDefaultConfigParser()

	configWithComments := `# This is a comment
[Interface]
# Another comment
PrivateKey = TEST_KEY

# Comment between sections
[Peer]
# Peer comment
PublicKey = PEER_KEY
# Final comment`

	config, err := parser.ParseWireGuardConfig(configWithComments)
	if err != nil {
		t.Fatalf("Failed to parse config with comments: %v", err)
	}

	if config.Interface.PrivateKey != "TEST_KEY" {
		t.Errorf("Expected private key TEST_KEY, got %s", config.Interface.PrivateKey)
	}
	if len(config.Peers) != 1 || config.Peers[0].PublicKey != "PEER_KEY" {
		t.Errorf("Expected peer with public key PEER_KEY")
	}
}

// Benchmark tests
func BenchmarkParseWireGuardConfig(b *testing.B) {
	parser := NewDefaultConfigParser()
	// Load test IPs dynamically for benchmark
	testIPs, _ := test_helpers.LoadTestIPs()
	privateKey, _ := testIPs.GetKey("wg_private")
	pubKey1, _ := testIPs.GetKey("wg_public_1")
	interfaceAddr := testIPs.VPNNetworks["wg_interface_1"]
	peerAddr1 := testIPs.PeerIPs["peer_1"]
	endpoint1 := testIPs.Endpoints["server_2"]

	testConfig := `[Interface]
PrivateKey = ` + privateKey + `
Address = ` + interfaceAddr + `
ListenPort = 51820

[Peer]
PublicKey = ` + pubKey1 + `
AllowedIPs = ` + peerAddr1 + `
Endpoint = ` + endpoint1 + `
`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.ParseWireGuardConfig(testConfig)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGenerateWireGuardConfig(b *testing.B) {
	parser := NewDefaultConfigParser()

	// Load test IPs dynamically
	testIPs, _ := test_helpers.LoadTestIPs()
	network, _ := testIPs.GetNetwork("wg_interface_1")
	// Create interface config for benchmark
	benchInterfaceConfig := entities.InterfaceConfig{
		Address:    *network,
		ListenPort: 51820,
		MTU:        1420,
	}
	iface, _ := entities.NewVPNInterface("wg0", entities.VPNTypeWireGuard, benchInterfaceConfig)
	serverKey, _ := testIPs.GetKey("server_key")
	iface.Config.PublicKey = serverKey

	peerNet, _ := testIPs.GetPeerIP("peer_1")
	peerKey, _ := testIPs.GetKey("peer_key_1")
	peer, _ := entities.NewPeer("test", "Test", peerKey, []net.IPNet{*peerNet})
	endpoint, _ := testIPs.GetEndpoint("server_1")
	peer.Endpoint = endpoint

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.GenerateWireGuardPeerConfig(iface, peer)
		if err != nil {
			b.Fatal(err)
		}
	}
}
