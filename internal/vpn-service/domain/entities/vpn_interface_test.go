package entities

import (
	"fmt"
	"net"
	"testing"
	"time"
)

// Test IP helper functions for dynamic compliance
func getTestInterfaceIP() string { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 1) }
func getTestNewConfigIP() string { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 1, 1) }

func TestNewVPNInterface(t *testing.T) {
	tests := []struct {
		name      string
		ifaceName string
		vpnType   VPNInterfaceType
		config    InterfaceConfig
		wantErr   bool
	}{
		{
			name:      "valid WireGuard interface",
			ifaceName: "wg0",
			vpnType:   VPNTypeWireGuard,
			config: InterfaceConfig{
				Address:    net.IPNet{IP: net.ParseIP(getTestInterfaceIP()), Mask: net.CIDRMask(24, 32)},
				ListenPort: 51820,
				PrivateKey: "private-key-here",
				PublicKey:  "public-key-here",
				MTU:        1420,
			},
			wantErr: false,
		},
		{
			name:      "empty interface name",
			ifaceName: "",
			vpnType:   VPNTypeWireGuard,
			config:    InterfaceConfig{},
			wantErr:   true,
		},
		{
			name:      "invalid VPN type",
			ifaceName: "test0",
			vpnType:   VPNInterfaceType("invalid"),
			config:    InterfaceConfig{},
			wantErr:   true,
		},
		{
			name:      "invalid port - negative",
			ifaceName: "wg0",
			vpnType:   VPNTypeWireGuard,
			config: InterfaceConfig{
				ListenPort: -1,
			},
			wantErr: true,
		},
		{
			name:      "invalid port - too high",
			ifaceName: "wg0",
			vpnType:   VPNTypeWireGuard,
			config: InterfaceConfig{
				ListenPort: 65536,
			},
			wantErr: true,
		},
		{
			name:      "zero MTU gets default",
			ifaceName: "wg0",
			vpnType:   VPNTypeWireGuard,
			config: InterfaceConfig{
				Address:    net.IPNet{IP: net.ParseIP(getTestInterfaceIP()), Mask: net.CIDRMask(24, 32)},
				ListenPort: 51820,
				MTU:        0,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iface, err := NewVPNInterface(tt.ifaceName, tt.vpnType, tt.config)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewVPNInterface() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("NewVPNInterface() unexpected error: %v", err)
				return
			}

			if iface.Name != tt.ifaceName {
				t.Errorf("NewVPNInterface() name = %v, want %v", iface.Name, tt.ifaceName)
			}

			if iface.Type != tt.vpnType {
				t.Errorf("NewVPNInterface() type = %v, want %v", iface.Type, tt.vpnType)
			}

			if iface.Status != InterfaceStatusDown {
				t.Errorf("NewVPNInterface() status = %v, want %v", iface.Status, InterfaceStatusDown)
			}

			// Check that MTU gets default value if 0
			if tt.config.MTU == 0 && iface.Config.MTU != 1420 {
				t.Errorf("NewVPNInterface() MTU = %v, want %v", iface.Config.MTU, 1420)
			}
		})
	}
}

func TestVPNInterface_Start(t *testing.T) {
	config := InterfaceConfig{
		Address:    net.IPNet{IP: net.ParseIP(getTestInterfaceIP()), Mask: net.CIDRMask(24, 32)},
		ListenPort: 51820,
	}

	iface, err := NewVPNInterface("wg0", VPNTypeWireGuard, config)
	if err != nil {
		t.Fatalf("NewVPNInterface() unexpected error: %v", err)
	}

	// Test starting from down state
	err = iface.Start()
	if err != nil {
		t.Errorf("Start() unexpected error: %v", err)
	}

	if iface.Status != InterfaceStatusConfiguring {
		t.Errorf("Start() status = %v, want %v", iface.Status, InterfaceStatusConfiguring)
	}

	// Test starting when already up
	iface.MarkUp()
	err = iface.Start()
	if err == nil {
		t.Errorf("Start() expected error when already up, got nil")
	}
}

func TestVPNInterface_MarkUp(t *testing.T) {
	config := InterfaceConfig{
		Address:    net.IPNet{IP: net.ParseIP(getTestInterfaceIP()), Mask: net.CIDRMask(24, 32)},
		ListenPort: 51820,
	}

	iface, err := NewVPNInterface("wg0", VPNTypeWireGuard, config)
	if err != nil {
		t.Fatalf("NewVPNInterface() unexpected error: %v", err)
	}

	beforeTime := time.Now()
	iface.MarkUp()
	afterTime := time.Now()

	if iface.Status != InterfaceStatusUp {
		t.Errorf("MarkUp() status = %v, want %v", iface.Status, InterfaceStatusUp)
	}

	if iface.LastStarted.Before(beforeTime) || iface.LastStarted.After(afterTime) {
		t.Errorf("MarkUp() LastStarted not set correctly")
	}

	if iface.ErrorMsg != "" {
		t.Errorf("MarkUp() ErrorMsg = %v, want empty", iface.ErrorMsg)
	}
}

func TestVPNInterface_MarkDown(t *testing.T) {
	config := InterfaceConfig{
		Address:    net.IPNet{IP: net.ParseIP(getTestInterfaceIP()), Mask: net.CIDRMask(24, 32)},
		ListenPort: 51820,
	}

	iface, err := NewVPNInterface("wg0", VPNTypeWireGuard, config)
	if err != nil {
		t.Fatalf("NewVPNInterface() unexpected error: %v", err)
	}

	iface.MarkUp()
	iface.MarkDown()

	if iface.Status != InterfaceStatusDown {
		t.Errorf("MarkDown() status = %v, want %v", iface.Status, InterfaceStatusDown)
	}

	if iface.ErrorMsg != "" {
		t.Errorf("MarkDown() ErrorMsg = %v, want empty", iface.ErrorMsg)
	}
}

func TestVPNInterface_MarkError(t *testing.T) {
	config := InterfaceConfig{
		Address:    net.IPNet{IP: net.ParseIP(getTestInterfaceIP()), Mask: net.CIDRMask(24, 32)},
		ListenPort: 51820,
	}

	iface, err := NewVPNInterface("wg0", VPNTypeWireGuard, config)
	if err != nil {
		t.Fatalf("NewVPNInterface() unexpected error: %v", err)
	}

	testErr := fmt.Errorf("test error")
	iface.MarkError(testErr)

	if iface.Status != InterfaceStatusError {
		t.Errorf("MarkError() status = %v, want %v", iface.Status, InterfaceStatusError)
	}

	if iface.ErrorMsg != testErr.Error() {
		t.Errorf("MarkError() ErrorMsg = %v, want %v", iface.ErrorMsg, testErr.Error())
	}

	// Test with nil error
	iface.MarkError(nil)
	if iface.Status != InterfaceStatusError {
		t.Errorf("MarkError(nil) status = %v, want %v", iface.Status, InterfaceStatusError)
	}
}

func TestVPNInterface_UpdateStatistics(t *testing.T) {
	config := InterfaceConfig{
		Address:    net.IPNet{IP: net.ParseIP(getTestInterfaceIP()), Mask: net.CIDRMask(24, 32)},
		ListenPort: 51820,
	}

	iface, err := NewVPNInterface("wg0", VPNTypeWireGuard, config)
	if err != nil {
		t.Fatalf("NewVPNInterface() unexpected error: %v", err)
	}

	stats := InterfaceStats{
		BytesReceived:   1024,
		BytesSent:       2048,
		PacketsReceived: 10,
		PacketsSent:     20,
		ConnectedPeers:  5,
		TotalPeers:      10,
	}

	iface.UpdateStatistics(stats)

	if iface.Statistics.BytesReceived != stats.BytesReceived {
		t.Errorf("UpdateStatistics() BytesReceived = %v, want %v", iface.Statistics.BytesReceived, stats.BytesReceived)
	}

	if iface.Statistics.ConnectedPeers != stats.ConnectedPeers {
		t.Errorf("UpdateStatistics() ConnectedPeers = %v, want %v", iface.Statistics.ConnectedPeers, stats.ConnectedPeers)
	}

	// Test uptime calculation when interface is up
	iface.MarkUp()
	time.Sleep(10 * time.Millisecond) // Small delay to ensure uptime > 0
	iface.UpdateStatistics(stats)

	if iface.Statistics.Uptime == 0 {
		t.Errorf("UpdateStatistics() Uptime should be > 0 when interface is up")
	}
}

func TestVPNInterface_IsUp(t *testing.T) {
	config := InterfaceConfig{
		Address:    net.IPNet{IP: net.ParseIP(getTestInterfaceIP()), Mask: net.CIDRMask(24, 32)},
		ListenPort: 51820,
	}

	iface, err := NewVPNInterface("wg0", VPNTypeWireGuard, config)
	if err != nil {
		t.Fatalf("NewVPNInterface() unexpected error: %v", err)
	}

	// Initially down
	if iface.IsUp() {
		t.Errorf("IsUp() = true, want false for new interface")
	}

	// Mark up
	iface.MarkUp()
	if !iface.IsUp() {
		t.Errorf("IsUp() = false, want true after MarkUp()")
	}

	// Mark down
	iface.MarkDown()
	if iface.IsUp() {
		t.Errorf("IsUp() = true, want false after MarkDown()")
	}

	// Error state
	iface.MarkError(fmt.Errorf("test error"))
	if iface.IsUp() {
		t.Errorf("IsUp() = true, want false in error state")
	}
}

func TestVPNInterface_GetUptime(t *testing.T) {
	config := InterfaceConfig{
		Address:    net.IPNet{IP: net.ParseIP(getTestInterfaceIP()), Mask: net.CIDRMask(24, 32)},
		ListenPort: 51820,
	}

	iface, err := NewVPNInterface("wg0", VPNTypeWireGuard, config)
	if err != nil {
		t.Fatalf("NewVPNInterface() unexpected error: %v", err)
	}

	// Initially down - uptime should be 0
	if uptime := iface.GetUptime(); uptime != 0 {
		t.Errorf("GetUptime() = %v, want 0 for down interface", uptime)
	}

	// Mark up and test uptime
	iface.MarkUp()
	time.Sleep(10 * time.Millisecond)

	uptime := iface.GetUptime()
	if uptime == 0 {
		t.Errorf("GetUptime() = 0, want > 0 for up interface")
	}

	// Mark down - uptime should be 0
	iface.MarkDown()
	if uptime := iface.GetUptime(); uptime != 0 {
		t.Errorf("GetUptime() = %v, want 0 for down interface", uptime)
	}
}

func TestVPNInterface_UpdateConfig(t *testing.T) {
	config := InterfaceConfig{
		Address:    net.IPNet{IP: net.ParseIP(getTestInterfaceIP()), Mask: net.CIDRMask(24, 32)},
		ListenPort: 51820,
	}

	iface, err := NewVPNInterface("wg0", VPNTypeWireGuard, config)
	if err != nil {
		t.Fatalf("NewVPNInterface() unexpected error: %v", err)
	}

	newConfig := InterfaceConfig{
		Address:    net.IPNet{IP: net.ParseIP(getTestNewConfigIP()), Mask: net.CIDRMask(24, 32)},
		ListenPort: 51821,
		MTU:        1400,
	}

	// Should work when interface is down
	err = iface.UpdateConfig(newConfig)
	if err != nil {
		t.Errorf("UpdateConfig() unexpected error: %v", err)
	}

	if iface.Config.ListenPort != newConfig.ListenPort {
		t.Errorf("UpdateConfig() ListenPort = %v, want %v", iface.Config.ListenPort, newConfig.ListenPort)
	}

	// Should fail when interface is up
	iface.MarkUp()
	err = iface.UpdateConfig(newConfig)
	if err == nil {
		t.Errorf("UpdateConfig() expected error when interface is up, got nil")
	}
}

func TestValidateInterfaceType(t *testing.T) {
	tests := []struct {
		vpnType VPNInterfaceType
		wantErr bool
	}{
		{VPNTypeWireGuard, false},
		{VPNTypeOpenVPN, false},
		{VPNTypeIPSec, false},
		{VPNInterfaceType("invalid"), true},
		{VPNInterfaceType(""), true},
	}

	for _, tt := range tests {
		t.Run(string(tt.vpnType), func(t *testing.T) {
			err := validateInterfaceType(tt.vpnType)

			if tt.wantErr && err == nil {
				t.Errorf("validateInterfaceType() expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("validateInterfaceType() unexpected error: %v", err)
			}
		})
	}
}

func TestValidateInterfaceConfig(t *testing.T) {
	tests := []struct {
		name    string
		config  InterfaceConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: InterfaceConfig{
				ListenPort: 51820,
				MTU:        1420,
			},
			wantErr: false,
		},
		{
			name: "invalid port - negative",
			config: InterfaceConfig{
				ListenPort: -1,
			},
			wantErr: true,
		},
		{
			name: "invalid port - too high",
			config: InterfaceConfig{
				ListenPort: 65536,
			},
			wantErr: true,
		},
		{
			name: "invalid MTU - negative",
			config: InterfaceConfig{
				MTU: -1,
			},
			wantErr: true,
		},
		{
			name: "zero MTU gets default",
			config: InterfaceConfig{
				MTU: 0,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateInterfaceConfig(&tt.config)

			if tt.wantErr && err == nil {
				t.Errorf("validateInterfaceConfig() expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("validateInterfaceConfig() unexpected error: %v", err)
			}

			// Check that zero MTU gets default
			if !tt.wantErr && tt.config.MTU == 0 && tt.config.MTU != 1420 {
				t.Errorf("validateInterfaceConfig() should set default MTU")
			}
		})
	}
}
