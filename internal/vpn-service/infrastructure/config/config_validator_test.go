package config

import (
	"net"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/internal/vpn-service/test_helpers"
)

func TestConfigValidator_ValidatePeerConfig(t *testing.T) {
	validator := NewConfigValidator()

	// Load test IPs dynamically
	testIPs, err := test_helpers.LoadTestIPs()
	if err != nil {
		t.Fatalf("Failed to load test IPs: %v", err)
	}

	// Create valid peer
	ipnet, err := testIPs.GetPeerIP("peer_1")
	if err != nil {
		t.Fatalf("Failed to get peer IP: %v", err)
	}

	peerKey, _ := testIPs.GetKey("peer_key_1")
	validPeer, err := entities.NewPeer("test-interface", "Test Peer", peerKey, []net.IPNet{*ipnet})
	if err != nil {
		t.Fatalf("Failed to create valid peer: %v", err)
	}

	// Set endpoint using dynamic endpoint
	endpoint, err := testIPs.GetEndpoint("server_1")
	if err != nil {
		t.Fatalf("Failed to get endpoint: %v", err)
	}
	validPeer.Endpoint = endpoint

	t.Run("ValidPeer", func(t *testing.T) {
		err := validator.ValidatePeerConfig(validPeer)
		if err != nil {
			t.Errorf("Expected no error for valid peer, got: %v", err)
		}
	})

	t.Run("EmptyID", func(t *testing.T) {
		peer := *validPeer
		peer.ID = ""
		err := validator.ValidatePeerConfig(&peer)
		if err == nil {
			t.Error("Expected error for empty peer ID")
		}
		if err.Error() != "peer ID is required" {
			t.Errorf("Expected 'peer ID is required', got: %v", err)
		}
	})

	t.Run("EmptyName", func(t *testing.T) {
		peer := *validPeer
		peer.Name = ""
		err := validator.ValidatePeerConfig(&peer)
		if err == nil {
			t.Error("Expected error for empty peer name")
		}
		if err.Error() != "peer name is required" {
			t.Errorf("Expected 'peer name is required', got: %v", err)
		}
	})

	t.Run("EmptyPublicKey", func(t *testing.T) {
		peer := *validPeer
		peer.PublicKey = ""
		err := validator.ValidatePeerConfig(&peer)
		if err == nil {
			t.Error("Expected error for empty public key")
		}
		if err.Error() != "peer public key is required" {
			t.Errorf("Expected 'peer public key is required', got: %v", err)
		}
	})

	t.Run("InvalidPublicKeyLength", func(t *testing.T) {
		peer := *validPeer
		peer.PublicKey = "too-short"
		err := validator.ValidatePeerConfig(&peer)
		if err == nil {
			t.Error("Expected error for invalid public key length")
		}
		if err.Error() != "invalid public key length" {
			t.Errorf("Expected 'invalid public key length', got: %v", err)
		}
	})

	t.Run("EmptyAllowedIPs", func(t *testing.T) {
		peer := *validPeer
		peer.AllowedIPs = []net.IPNet{}
		err := validator.ValidatePeerConfig(&peer)
		if err == nil {
			t.Error("Expected error for empty allowed IPs")
		}
		if err.Error() != "peer must have at least one allowed IP" {
			t.Errorf("Expected 'peer must have at least one allowed IP', got: %v", err)
		}
	})

	t.Run("InvalidAllowedIP", func(t *testing.T) {
		peer := *validPeer
		peer.AllowedIPs = []net.IPNet{{IP: nil, Mask: net.CIDRMask(32, 32)}}
		err := validator.ValidatePeerConfig(&peer)
		if err == nil {
			t.Error("Expected error for invalid allowed IP")
		}
	})

	t.Run("InvalidEndpointPort", func(t *testing.T) {
		peer := *validPeer
		serverIP, _ := testIPs.GetEndpoint("server_1")
		invalidEndpoint := &net.UDPAddr{
			IP:   serverIP.IP,
			Port: 0,
		}
		peer.Endpoint = invalidEndpoint
		err := validator.ValidatePeerConfig(&peer)
		if err == nil {
			t.Error("Expected error for invalid endpoint port")
		}
		if err.Error() != "endpoint port must be between 1 and 65535" {
			t.Errorf("Expected port error, got: %v", err)
		}
	})

	t.Run("InvalidEndpointIP", func(t *testing.T) {
		peer := *validPeer
		invalidEndpoint := &net.UDPAddr{
			IP:   nil,
			Port: 51820,
		}
		peer.Endpoint = invalidEndpoint
		err := validator.ValidatePeerConfig(&peer)
		if err == nil {
			t.Error("Expected error for invalid endpoint IP")
		}
		if err.Error() != "endpoint IP is invalid" {
			t.Errorf("Expected IP error, got: %v", err)
		}
	})

	t.Run("NilEndpoint", func(t *testing.T) {
		peer := *validPeer
		peer.Endpoint = nil
		err := validator.ValidatePeerConfig(&peer)
		if err != nil {
			t.Errorf("Expected no error for nil endpoint, got: %v", err)
		}
	})
}

func TestConfigValidator_ValidateWireGuardConfig(t *testing.T) {
	validator := NewConfigValidator()

	// Load test IPs dynamically
	testIPs, _ := test_helpers.LoadTestIPs()

	privateKey, _ := testIPs.GetKey("wg_private")
	publicKey, _ := testIPs.GetKey("wg_public_1")

	validConfig := &WireGuardConfig{
		Interface: WireGuardInterface{
			PrivateKey: privateKey,
			Address:    []string{testIPs.VPNNetworks["wg_interface_1"]},
			ListenPort: "51820",
		},
		Peers: []WireGuardPeer{
			{
				PublicKey:  publicKey,
				AllowedIPs: []string{testIPs.PeerIPs["peer_1"]},
				Endpoint:   testIPs.Endpoints["server_1"],
			},
		},
	}

	t.Run("ValidConfig", func(t *testing.T) {
		err := validator.ValidateWireGuardConfig(validConfig)
		if err != nil {
			t.Errorf("Expected no error for valid config, got: %v", err)
		}
	})

	t.Run("EmptyPrivateKey", func(t *testing.T) {
		config := *validConfig
		config.Interface.PrivateKey = ""
		err := validator.ValidateWireGuardConfig(&config)
		if err == nil {
			t.Error("Expected error for empty private key")
		}
		if err.Error() != "interface private key is required" {
			t.Errorf("Expected private key error, got: %v", err)
		}
	})

	t.Run("EmptyAddress", func(t *testing.T) {
		config := *validConfig
		config.Interface.Address = []string{}
		err := validator.ValidateWireGuardConfig(&config)
		if err == nil {
			t.Error("Expected error for empty address")
		}
		if err.Error() != "interface must have at least one address" {
			t.Errorf("Expected address error, got: %v", err)
		}
	})

	t.Run("InvalidAddress", func(t *testing.T) {
		config := *validConfig
		config.Interface.Address = []string{"invalid-address"}
		err := validator.ValidateWireGuardConfig(&config)
		if err == nil {
			t.Error("Expected error for invalid address")
		}
	})

	t.Run("EmptyPeerPublicKey", func(t *testing.T) {
		config := *validConfig
		config.Peers[0].PublicKey = ""
		err := validator.ValidateWireGuardConfig(&config)
		if err == nil {
			t.Error("Expected error for empty peer public key")
		}
		if err.Error() != "peer 0 public key is required" {
			t.Errorf("Expected peer public key error, got: %v", err)
		}
	})

	t.Run("EmptyPeerAllowedIPs", func(t *testing.T) {
		config := *validConfig
		// Ensure publicKey is valid but AllowedIPs is empty
		config.Peers[0].PublicKey = publicKey // Keep valid public key
		config.Peers[0].AllowedIPs = []string{}
		err := validator.ValidateWireGuardConfig(&config)
		if err == nil {
			t.Error("Expected error for empty peer allowed IPs")
		}
		if err.Error() != "peer 0 must have at least one allowed IP" {
			t.Errorf("Expected peer allowed IPs error, got: %v", err)
		}
	})

	t.Run("InvalidPeerAllowedIP", func(t *testing.T) {
		config := *validConfig
		config.Peers[0].AllowedIPs = []string{"invalid-cidr"}
		err := validator.ValidateWireGuardConfig(&config)
		if err == nil {
			t.Error("Expected error for invalid peer allowed IP")
		}
	})

	t.Run("MultiplePeers", func(t *testing.T) {
		config := *validConfig
		// Make sure first peer is valid
		config.Peers[0].PublicKey = publicKey
		config.Peers[0].AllowedIPs = []string{testIPs.PeerIPs["peer_1"]}

		pubKey3, _ := testIPs.GetKey("wg_public_2")
		peerAddr3 := testIPs.PeerIPs["peer_3"]
		config.Peers = append(config.Peers, WireGuardPeer{
			PublicKey:  pubKey3,
			AllowedIPs: []string{peerAddr3},
		})
		err := validator.ValidateWireGuardConfig(&config)
		if err != nil {
			t.Errorf("Expected no error for multiple valid peers, got: %v", err)
		}
	})
}

func TestConfigValidator_ValidateOpenVPNConfig(t *testing.T) {
	validator := NewConfigValidator()

	validConfig := &OpenVPNConfig{
		Directives: map[string][]string{
			"dev":   {"tun"},
			"proto": {"udp"},
			"port":  {"1194"},
			"ca":    {"ca.crt"},
		},
	}

	t.Run("ValidConfig", func(t *testing.T) {
		err := validator.ValidateOpenVPNConfig(validConfig)
		if err != nil {
			t.Errorf("Expected no error for valid config, got: %v", err)
		}
	})

	t.Run("NilDirectives", func(t *testing.T) {
		config := &OpenVPNConfig{Directives: nil}
		err := validator.ValidateOpenVPNConfig(config)
		if err == nil {
			t.Error("Expected error for nil directives")
		}
		if err.Error() != "configuration directives are required" {
			t.Errorf("Expected directives error, got: %v", err)
		}
	})

	t.Run("MissingRequiredDirective", func(t *testing.T) {
		config := &OpenVPNConfig{
			Directives: map[string][]string{
				"dev": {"tun"},
				// missing proto
			},
		}
		err := validator.ValidateOpenVPNConfig(config)
		if err == nil {
			t.Error("Expected error for missing required directive")
		}
		if err.Error() != "required directive 'proto' is missing" {
			t.Errorf("Expected proto missing error, got: %v", err)
		}
	})

	t.Run("InvalidDevice", func(t *testing.T) {
		config := *validConfig
		config.Directives["dev"] = []string{"invalid-device"}
		err := validator.ValidateOpenVPNConfig(&config)
		if err == nil {
			t.Error("Expected error for invalid device")
		}
		if err.Error() != "invalid device type: invalid-device" {
			t.Errorf("Expected device error, got: %v", err)
		}
	})

	t.Run("InvalidProtocol", func(t *testing.T) {
		config := *validConfig
		// Keep device valid but set invalid protocol
		config.Directives["dev"] = []string{"tun"}
		config.Directives["proto"] = []string{"invalid-proto"}
		err := validator.ValidateOpenVPNConfig(&config)
		if err == nil {
			t.Error("Expected error for invalid protocol")
		}
		if err.Error() != "invalid protocol: invalid-proto" {
			t.Errorf("Expected protocol error, got: %v", err)
		}
	})

	t.Run("ValidDeviceTypes", func(t *testing.T) {
		validDevices := []string{"tun", "tap"}
		for _, device := range validDevices {
			config := *validConfig
			config.Directives["dev"] = []string{device}
			// Ensure protocol is also valid
			config.Directives["proto"] = []string{"udp"}
			err := validator.ValidateOpenVPNConfig(&config)
			if err != nil {
				t.Errorf("Expected no error for device %s, got: %v", device, err)
			}
		}
	})

	t.Run("ValidProtocols", func(t *testing.T) {
		validProtocols := []string{"udp", "tcp", "tcp-client", "tcp-server"}
		for _, proto := range validProtocols {
			config := *validConfig
			config.Directives["proto"] = []string{proto}
			err := validator.ValidateOpenVPNConfig(&config)
			if err != nil {
				t.Errorf("Expected no error for protocol %s, got: %v", proto, err)
			}
		}
	})

	t.Run("EmptyDirectiveValue", func(t *testing.T) {
		config := *validConfig
		config.Directives["dev"] = []string{}
		err := validator.ValidateOpenVPNConfig(&config)
		// Empty slice should not cause error - only missing directive should
		// The validator currently only validates when values exist
		if err != nil {
			t.Errorf("Unexpected error for empty directive slice: %v", err)
		}
	})
}

// Benchmark tests
func BenchmarkValidatePeerConfig(b *testing.B) {
	validator := NewConfigValidator()

	// Load test IPs dynamically
	testIPs, _ := test_helpers.LoadTestIPs()
	ipnet, _ := testIPs.GetPeerIP("peer_1")
	peerKey, _ := testIPs.GetKey("peer_key_1")
	peer, _ := entities.NewPeer("test", "Test", peerKey, []net.IPNet{*ipnet})
	endpoint, _ := testIPs.GetEndpoint("server_1")
	peer.Endpoint = endpoint

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := validator.ValidatePeerConfig(peer)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidateWireGuardConfig(b *testing.B) {
	validator := NewConfigValidator()

	// Load test IPs dynamically
	testIPs, _ := test_helpers.LoadTestIPs()
	privateKey, _ := testIPs.GetKey("wg_private")
	publicKey, _ := testIPs.GetKey("wg_public_1")

	config := &WireGuardConfig{
		Interface: WireGuardInterface{
			PrivateKey: privateKey,
			Address:    []string{testIPs.VPNNetworks["wg_interface_1"]},
			ListenPort: "51820",
		},
		Peers: []WireGuardPeer{
			{
				PublicKey:  publicKey,
				AllowedIPs: []string{testIPs.PeerIPs["peer_1"]},
				Endpoint:   testIPs.Endpoints["server_1"],
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := validator.ValidateWireGuardConfig(config)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidateOpenVPNConfig(b *testing.B) {
	validator := NewConfigValidator()
	config := &OpenVPNConfig{
		Directives: map[string][]string{
			"dev":   {"tun"},
			"proto": {"udp"},
			"port":  {"1194"},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := validator.ValidateOpenVPNConfig(config)
		if err != nil {
			b.Fatal(err)
		}
	}
}
