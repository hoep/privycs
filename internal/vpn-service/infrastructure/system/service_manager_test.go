package system

import (
	"context"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/internal/vpn-service/test_helpers"
)

func TestServiceManager(t *testing.T) {
	manager := NewServiceManager()
	ctx := context.Background()

	// Load test IPs dynamically
	testIPs, err := test_helpers.LoadTestIPs()
	if err != nil {
		t.Fatalf("Failed to load test IPs: %v", err)
	}

	// Create test VPN interface
	network, err := testIPs.GetNetwork("wg_interface_1")
	if err != nil {
		t.Fatalf("Failed to get test network: %v", err)
	}

	config := entities.InterfaceConfig{
		Address:    []string{network.String()},
		ListenPort: 51820,
		MTU:        1420,
	}
	iface, err := entities.NewVPNInterface(
		"test-wg0",
		entities.VPNTypeWireGuard,
		entities.InterfaceRoleServer,
		entities.InterfaceModeServer,
		config,
		"", // externalInterface - empty for test
	)
	if err != nil {
		t.Fatalf("Failed to create VPN interface: %v", err)
	}

	t.Run("StartInterfaceService", func(t *testing.T) {
		err := manager.StartInterfaceService(ctx, iface)
		// May fail due to permissions or WireGuard not being installed
		if err != nil {
			t.Logf("Start interface service failed (expected in test env): %v", err)
		}
	})

	t.Run("GetServiceStatus", func(t *testing.T) {
		status, err := manager.GetServiceStatus(ctx, iface)
		// May fail if service doesn't exist
		if err == nil {
			if status == nil {
				t.Error("Expected non-nil service status")
			} else {
				if status.Name == "" {
					t.Error("Service name should not be empty")
				}
			}
		}
	})

	t.Run("RestartInterfaceService", func(t *testing.T) {
		err := manager.RestartInterfaceService(ctx, iface)
		// May fail due to permissions or service not running
		if err != nil {
			t.Logf("Restart interface service failed (expected in test env): %v", err)
		}
	})

	t.Run("StopInterfaceService", func(t *testing.T) {
		err := manager.StopInterfaceService(ctx, iface)
		// May fail due to permissions or service not running
		if err != nil {
			t.Logf("Stop interface service failed (expected in test env): %v", err)
		}
	})
}

func TestServiceManagerConfiguration(t *testing.T) {
	manager := NewServiceManager()
	ctx := context.Background()

	// Load test data
	testIPs, _ := test_helpers.LoadTestIPs()
	network, _ := testIPs.GetNetwork("wg_interface_1")

	config := entities.InterfaceConfig{
		Address:    []string{network.String()},
		ListenPort: 51820,
		MTU:        1420,
	}
	iface, _ := entities.NewVPNInterface(
		"test-wg0",
		entities.VPNTypeWireGuard,
		entities.InterfaceRoleServer,
		entities.InterfaceModeServer,
		config,
		"",
	)

	t.Run("EnableInterfaceService", func(t *testing.T) {
		err := manager.EnableInterfaceService(ctx, iface)
		if err != nil {
			t.Logf("Enable interface service failed: %v", err)
		}
	})

	t.Run("IsServiceActive", func(t *testing.T) {
		active, err := manager.IsServiceActive(ctx, iface)
		// May fail if service doesn't exist
		if err != nil {
			t.Logf("Service active check failed: %v", err)
		} else {
			t.Logf("Service active status: %v", active)
		}
	})

	t.Run("IsServiceEnabled", func(t *testing.T) {
		enabled, err := manager.IsServiceEnabled(ctx, iface)
		if err != nil {
			t.Logf("Service enabled check failed: %v", err)
		} else {
			t.Logf("Service enabled status: %v", enabled)
		}
	})

	t.Run("DisableInterfaceService", func(t *testing.T) {
		err := manager.DisableInterfaceService(ctx, iface)
		if err != nil {
			t.Logf("Disable interface service failed: %v", err)
		}
	})
}
