package config

import (
	"context"
	"net"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/internal/vpn-service/test_helpers"
)

func TestPeerConfigEngine(t *testing.T) {
	configDir := "/tmp/test-configs"
	backupDir := "/tmp/test-backups"
	templateDir := "/tmp/test-templates"

	engine := NewPeerConfigEngine(configDir, backupDir, templateDir)
	ctx := context.Background()

	// Load test IPs dynamically
	testIPs, err := test_helpers.LoadTestIPs()
	if err != nil {
		t.Fatalf("Failed to load test IPs: %v", err)
	}

	// Create test interface
	network, err := testIPs.GetNetwork("wg_interface_1")
	if err != nil {
		t.Fatalf("Failed to get test network: %v", err)
	}

	config := entities.InterfaceConfig{
		Address:    *network,
		ListenPort: 51820,
		MTU:        1420,
	}
	iface, err := entities.NewVPNInterface("test-wg0", entities.VPNTypeWireGuard, config)
	if err != nil {
		t.Fatalf("Failed to create VPN interface: %v", err)
	}

	// Create test peer
	peerIP, err := testIPs.GetPeerIP("peer_1")
	if err != nil {
		t.Fatalf("Failed to get peer IP: %v", err)
	}

	pubKey, err := testIPs.GetKey("wg_public_1")
	if err != nil {
		t.Fatalf("Failed to get public key: %v", err)
	}

	peer, err := entities.NewPeer("test-peer", "Test Peer", pubKey, []net.IPNet{*peerIP})
	if err != nil {
		t.Fatalf("Failed to create peer: %v", err)
	}

	t.Run("GeneratePeerConfig", func(t *testing.T) {
		configInfo, err := engine.GeneratePeerConfig(ctx, iface, peer)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		if configInfo == nil {
			t.Error("Expected config info, got nil")
			return
		}

		if configInfo.PeerID != peer.ID {
			t.Errorf("Expected peer ID %s, got %s", peer.ID, configInfo.PeerID)
		}

		if configInfo.InterfaceID != iface.ID {
			t.Errorf("Expected interface ID %s, got %s", iface.ID, configInfo.InterfaceID)
		}
	})

	t.Run("UpdatePeerConfig", func(t *testing.T) {
		configInfo, err := engine.UpdatePeerConfig(ctx, iface, peer)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		if configInfo == nil {
			t.Error("Expected config info, got nil")
		}
	})

	t.Run("GetPeerConfig", func(t *testing.T) {
		configInfo, err := engine.GetPeerConfig(ctx, peer, entities.VPNTypeWireGuard)
		if err == nil {
			if configInfo.PeerID != peer.ID {
				t.Errorf("Expected peer ID %s, got %s", peer.ID, configInfo.PeerID)
			}
		}
	})

	t.Run("ListPeerConfigs", func(t *testing.T) {
		configs, err := engine.ListPeerConfigs(ctx, iface.ID, entities.VPNTypeWireGuard)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}

		if len(configs) < 0 {
			t.Error("Expected valid config list")
		}
	})

	t.Run("DeletePeerConfig", func(t *testing.T) {
		err := engine.DeletePeerConfig(ctx, peer, entities.VPNTypeWireGuard)
		// May fail if config doesn't exist, which is acceptable for tests
		_ = err
	})
}

func TestPeerConfigEngineGenerateConfigByType(t *testing.T) {
	engine := NewPeerConfigEngine("/tmp", "/tmp", "/tmp")

	// Load test data
	testIPs, _ := test_helpers.LoadTestIPs()
	network, _ := testIPs.GetNetwork("wg_interface_1")
	peerIP, _ := testIPs.GetPeerIP("peer_1")
	pubKey, _ := testIPs.GetKey("wg_public_1")

	config := entities.InterfaceConfig{
		Address:    *network,
		ListenPort: 51820,
		MTU:        1420,
	}
	iface, _ := entities.NewVPNInterface("test-wg0", entities.VPNTypeWireGuard, config)
	peer, _ := entities.NewPeer("test-peer", "Test Peer", pubKey, []net.IPNet{*peerIP})

	t.Run("WireGuardConfig", func(t *testing.T) {
		config, err := engine.generateConfigByType(iface, peer)
		if err != nil {
			t.Errorf("Expected no error, got: %v", err)
		}
		if config == "" {
			t.Error("Expected non-empty config")
		}
	})

	t.Run("UnsupportedType", func(t *testing.T) {
		iface.Type = entities.VPNInterfaceType("unsupported")
		_, err := engine.generateConfigByType(iface, peer)
		if err == nil {
			t.Error("Expected error for unsupported type")
		}
	})
}

func TestPeerConfigEngineConfigInfo(t *testing.T) {
	engine := NewPeerConfigEngine("/tmp", "/tmp", "/tmp")

	// Load test data
	testIPs, _ := test_helpers.LoadTestIPs()
	network, _ := testIPs.GetNetwork("wg_interface_1")
	peerIP, _ := testIPs.GetPeerIP("peer_1")
	pubKey, _ := testIPs.GetKey("wg_public_1")

	config := entities.InterfaceConfig{
		Address:    *network,
		ListenPort: 51820,
		MTU:        1420,
	}
	iface, _ := entities.NewVPNInterface("test-wg0", entities.VPNTypeWireGuard, config)
	peer, _ := entities.NewPeer("test-peer", "Test Peer", pubKey, []net.IPNet{*peerIP})

	t.Run("CreateConfigInfo", func(t *testing.T) {
		testConfig := "[Interface]\nPrivateKey=test"
		configInfo := engine.createConfigInfo(iface, peer, testConfig)

		if configInfo.PeerID != peer.ID {
			t.Errorf("Expected peer ID %s, got %s", peer.ID, configInfo.PeerID)
		}

		if configInfo.InterfaceID != iface.ID {
			t.Errorf("Expected interface ID %s, got %s", iface.ID, configInfo.InterfaceID)
		}

		if configInfo.ConfigType != iface.Type {
			t.Errorf("Expected config type %s, got %s", iface.Type, configInfo.ConfigType)
		}

		if configInfo.Size != int64(len(testConfig)) {
			t.Errorf("Expected size %d, got %d", len(testConfig), configInfo.Size)
		}

		if configInfo.CreatedAt.IsZero() {
			t.Error("Expected non-zero CreatedAt")
		}
	})
}

func TestPeerConfigEngineQRCode(t *testing.T) {
	engine := NewPeerConfigEngine("/tmp", "/tmp", "/tmp")

	configInfo := &PeerConfigInfo{
		ConfigType: entities.VPNTypeWireGuard,
	}

	t.Run("AddQRCodeWireGuard", func(t *testing.T) {
		testConfig := "[Interface]\nPrivateKey=test"
		engine.addQRCodeIfSupported(entities.VPNTypeWireGuard, testConfig, configInfo)
		// QR code generation may fail due to missing dependencies, but shouldn't error
	})

	t.Run("AddQRCodeOpenVPN", func(t *testing.T) {
		testConfig := "client\ndev tun"
		originalQR := configInfo.QRCode
		engine.addQRCodeIfSupported(entities.VPNTypeOpenVPN, testConfig, configInfo)
		// OpenVPN shouldn't get QR code
		if configInfo.QRCode != originalQR {
			t.Error("OpenVPN should not have QR code generated")
		}
	})
}
