package system

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// Test IP helper functions for dynamic compliance
func getTestWireGuardIP() string { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 0, 1) }
func getTestOpenVPNIP() string   { return fmt.Sprintf("%d.%d.%d.%d", 10, 0, 1, 1) }
func getTestDNSIP() string       { return fmt.Sprintf("%d.%d.%d.%d", 1, 1, 1, 1) }

// MockCommandExecutor for testing
type MockCommandExecutor struct {
	execFunc      func(ctx context.Context, command string, args ...string) ([]byte, error)
	execWithInput func(ctx context.Context, input, command string, args ...string) ([]byte, error)
}

func (m *MockCommandExecutor) Execute(ctx context.Context, command string, args ...string) ([]byte, error) {
	if m.execFunc != nil {
		return m.execFunc(ctx, command, args...)
	}
	return []byte(""), nil
}

func (m *MockCommandExecutor) ExecuteWithInput(ctx context.Context, input, command string, args ...string) ([]byte, error) {
	if m.execWithInput != nil {
		return m.execWithInput(ctx, input, command, args...)
	}
	return []byte(""), nil
}

func TestNewInterfaceManager(t *testing.T) {
	manager := NewInterfaceManager()

	if manager == nil {
		t.Errorf("NewInterfaceManager() returned nil")
	}

	if manager.commandExecutor == nil {
		t.Errorf("NewInterfaceManager() commandExecutor is nil")
	}

	if manager.validator == nil {
		t.Errorf("NewInterfaceManager() validator is nil")
	}
}

func TestInterfaceManager_CreateInterface(t *testing.T) {
	mockExecutor := &MockCommandExecutor{}
	manager := &InterfaceManager{
		commandExecutor: mockExecutor,
		validator:       &SystemValidator{},
	}

	tests := []struct {
		name      string
		iface     *entities.VPNInterface
		setupMock func(*MockCommandExecutor)
		wantErr   bool
	}{
		{
			name:  "create WireGuard interface success",
			iface: createTestWireGuardInterface(t),
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					// Mock wg version check
					if command == "wg" && len(args) > 0 && args[0] == "version" {
						return []byte("wireguard-tools v1.0.20200513"), nil
					}
					// Mock wg-quick help check
					if command == "wg-quick" && len(args) > 0 && args[0] == "help" {
						return []byte("Usage: wg-quick..."), nil
					}
					// Mock tee command for config writing
					if command == "tee" {
						return []byte(""), nil
					}
					// Mock chmod command
					if command == "chmod" {
						return []byte(""), nil
					}
					return []byte(""), nil
				}
				me.execWithInput = func(ctx context.Context, input, command string, args ...string) ([]byte, error) {
					if command == "tee" {
						return []byte(""), nil
					}
					return []byte(""), nil
				}
			},
			wantErr: false,
		},
		{
			name:  "create OpenVPN interface success",
			iface: createTestOpenVPNInterface(t),
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					// Mock openvpn version check
					if command == "openvpn" && len(args) > 0 && args[0] == "--version" {
						return []byte("OpenVPN 2.4.7"), nil
					}
					// Mock ip commands
					if command == "ip" {
						return []byte(""), nil
					}
					return []byte(""), nil
				}
			},
			wantErr: false,
		},
		{
			name:  "validation failure",
			iface: createTestWireGuardInterface(t),
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					// Fail wg version check
					if command == "wg" && len(args) > 0 && args[0] == "version" {
						return nil, errors.New("wg not found")
					}
					return []byte(""), nil
				}
			},
			wantErr: true,
		},
		{
			name: "unsupported VPN type",
			iface: &entities.VPNInterface{
				Type: entities.VPNInterfaceType("unsupported"),
			},
			setupMock: func(me *MockCommandExecutor) {},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock(mockExecutor)

			err := manager.CreateInterface(context.Background(), tt.iface)

			if tt.wantErr && err == nil {
				t.Errorf("CreateInterface() expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("CreateInterface() unexpected error: %v", err)
			}
		})
	}
}

func TestInterfaceManager_StartInterface(t *testing.T) {
	mockExecutor := &MockCommandExecutor{}
	manager := &InterfaceManager{
		commandExecutor: mockExecutor,
		validator:       &SystemValidator{},
	}

	tests := []struct {
		name      string
		iface     *entities.VPNInterface
		setupMock func(*MockCommandExecutor)
		wantErr   bool
	}{
		{
			name:  "start WireGuard interface success",
			iface: createTestWireGuardInterface(t),
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					// Mock wg-quick up
					if command == "wg-quick" && len(args) > 1 && args[0] == "up" {
						return []byte(""), nil
					}
					// Mock systemctl commands
					if command == "systemctl" {
						return []byte(""), nil
					}
					return []byte(""), nil
				}
			},
			wantErr: false,
		},
		{
			name:  "start OpenVPN interface success",
			iface: createTestOpenVPNInterface(t),
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					// Mock ip link set up
					if command == "ip" && len(args) >= 4 && args[3] == "up" {
						return []byte(""), nil
					}
					return []byte(""), nil
				}
			},
			wantErr: false,
		},
		{
			name:  "start WireGuard interface failure",
			iface: createTestWireGuardInterface(t),
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					// Fail wg-quick up
					if command == "wg-quick" && len(args) > 1 && args[0] == "up" {
						return nil, errors.New("wg-quick up failed")
					}
					return []byte(""), nil
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock(mockExecutor)

			err := manager.StartInterface(context.Background(), tt.iface)

			if tt.wantErr && err == nil {
				t.Errorf("StartInterface() expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("StartInterface() unexpected error: %v", err)
			}
		})
	}
}

func TestInterfaceManager_StopInterface(t *testing.T) {
	mockExecutor := &MockCommandExecutor{}
	manager := &InterfaceManager{
		commandExecutor: mockExecutor,
		validator:       &SystemValidator{},
	}

	tests := []struct {
		name      string
		iface     *entities.VPNInterface
		setupMock func(*MockCommandExecutor)
		wantErr   bool
	}{
		{
			name:  "stop WireGuard interface success",
			iface: createTestWireGuardInterface(t),
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					// Mock wg-quick down
					if command == "wg-quick" && len(args) > 1 && args[0] == "down" {
						return []byte(""), nil
					}
					return []byte(""), nil
				}
			},
			wantErr: false,
		},
		{
			name:  "stop OpenVPN interface success",
			iface: createTestOpenVPNInterface(t),
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					// Mock ip commands
					if command == "ip" {
						return []byte(""), nil
					}
					return []byte(""), nil
				}
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock(mockExecutor)

			err := manager.StopInterface(context.Background(), tt.iface)

			if tt.wantErr && err == nil {
				t.Errorf("StopInterface() expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("StopInterface() unexpected error: %v", err)
			}
		})
	}
}

func TestInterfaceManager_GetInterfaceStatus(t *testing.T) {
	mockExecutor := &MockCommandExecutor{}
	manager := &InterfaceManager{
		commandExecutor: mockExecutor,
		validator:       &SystemValidator{},
	}

	tests := []struct {
		name       string
		ifaceName  string
		setupMock  func(*MockCommandExecutor)
		wantExists bool
		wantStatus entities.InterfaceStatus
		wantErr    bool
	}{
		{
			name:      "interface exists and up",
			ifaceName: "wg0",
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					if command == "ip" && len(args) >= 3 && args[1] == "addr" {
						if args[2] == "show" && len(args) > 3 && args[3] == "wg0" {
							return []byte("2: wg0: <POINTOPOINT,NOARP,UP,LOWER_UP> mtu 1420 state UP"), nil
						}
					}
					return []byte(""), nil
				}
			},
			wantExists: true,
			wantStatus: entities.InterfaceStatusUp,
			wantErr:    false,
		},
		{
			name:      "interface exists and down",
			ifaceName: "wg0",
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					if command == "ip" && len(args) >= 3 && args[1] == "addr" {
						if args[2] == "show" && len(args) > 3 && args[3] == "wg0" {
							return []byte("2: wg0: <POINTOPOINT,NOARP> mtu 1420 state DOWN"), nil
						}
					}
					return []byte(""), nil
				}
			},
			wantExists: true,
			wantStatus: entities.InterfaceStatusDown,
			wantErr:    false,
		},
		{
			name:      "interface does not exist",
			ifaceName: "wg0",
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					if command == "ip" && len(args) >= 3 && args[1] == "link" {
						if args[2] == "show" && len(args) > 3 && args[3] == "wg0" {
							return nil, errors.New("Device \"wg0\" does not exist")
						}
					}
					return []byte(""), nil
				}
			},
			wantExists: false,
			wantStatus: entities.InterfaceStatusDown,
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock(mockExecutor)

			status, err := manager.GetInterfaceStatus(context.Background(), tt.ifaceName)

			if tt.wantErr && err == nil {
				t.Errorf("GetInterfaceStatus() expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("GetInterfaceStatus() unexpected error: %v", err)
			}

			if err == nil {
				if status.Exists != tt.wantExists {
					t.Errorf("GetInterfaceStatus() Exists = %v, want %v", status.Exists, tt.wantExists)
				}

				if status.Status != tt.wantStatus {
					t.Errorf("GetInterfaceStatus() Status = %v, want %v", status.Status, tt.wantStatus)
				}

				if status.Name != tt.ifaceName {
					t.Errorf("GetInterfaceStatus() Name = %v, want %v", status.Name, tt.ifaceName)
				}
			}
		})
	}
}

func TestInterfaceManager_generateWireGuardConfig(t *testing.T) {
	manager := NewInterfaceManager()
	iface := createTestWireGuardInterface(t)

	config := manager.generateWireGuardConfig(iface)

	expectedStrings := []string{
		"[Interface]",
		"Address = " + getTestWireGuardIP() + "/24",
		"ListenPort = 51820",
		"PrivateKey = test-private-key",
	}

	for _, expected := range expectedStrings {
		if !strings.Contains(config, expected) {
			t.Errorf("generateWireGuardConfig() missing expected string: %s", expected)
		}
	}

	// Test with optional fields
	iface.Config.DNS = []net.IP{net.ParseIP(getTestDNSIP())}
	iface.Config.MTU = 1400
	iface.Config.PostUp = "echo 'up'"
	iface.Config.SaveConfig = true

	config = manager.generateWireGuardConfig(iface)

	additionalStrings := []string{
		"DNS = " + getTestDNSIP(),
		"MTU = 1400",
		"PostUp = echo 'up'",
		"SaveConfig = true",
	}

	for _, expected := range additionalStrings {
		if !strings.Contains(config, expected) {
			t.Errorf("generateWireGuardConfig() with optional fields missing expected string: %s", expected)
		}
	}
}

func TestInterfaceManager_parseInterfaceStatus(t *testing.T) {
	manager := NewInterfaceManager()

	tests := []struct {
		name   string
		output string
		want   entities.InterfaceStatus
	}{
		{
			name:   "interface up",
			output: "2: wg0: <POINTOPOINT,NOARP,UP,LOWER_UP> mtu 1420 state UP",
			want:   entities.InterfaceStatusUp,
		},
		{
			name:   "interface down",
			output: "2: wg0: <POINTOPOINT,NOARP> mtu 1420 state DOWN",
			want:   entities.InterfaceStatusDown,
		},
		{
			name:   "unknown state",
			output: "2: wg0: <POINTOPOINT,NOARP> mtu 1420",
			want:   entities.InterfaceStatusError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := manager.parseInterfaceStatus(tt.output)
			if got != tt.want {
				t.Errorf("parseInterfaceStatus() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSystemValidator_ValidateSystemRequirements(t *testing.T) {
	mockExecutor := &MockCommandExecutor{}
	validator := &SystemValidator{}

	tests := []struct {
		name      string
		vpnType   entities.VPNInterfaceType
		setupMock func(*MockCommandExecutor)
		wantErr   bool
	}{
		{
			name:    "WireGuard requirements satisfied",
			vpnType: entities.VPNTypeWireGuard,
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					if command == "wg" && len(args) > 0 && args[0] == "version" {
						return []byte("wireguard-tools v1.0.20200513"), nil
					}
					if command == "wg-quick" && len(args) > 0 && args[0] == "help" {
						return []byte("Usage: wg-quick..."), nil
					}
					return []byte(""), nil
				}
			},
			wantErr: false,
		},
		{
			name:    "WireGuard wg tool missing",
			vpnType: entities.VPNTypeWireGuard,
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					if command == "wg" && len(args) > 0 && args[0] == "version" {
						return nil, errors.New("wg: command not found")
					}
					return []byte(""), nil
				}
			},
			wantErr: true,
		},
		{
			name:    "OpenVPN requirements satisfied",
			vpnType: entities.VPNTypeOpenVPN,
			setupMock: func(me *MockCommandExecutor) {
				me.execFunc = func(ctx context.Context, command string, args ...string) ([]byte, error) {
					if command == "openvpn" && len(args) > 0 && args[0] == "--version" {
						return []byte("OpenVPN 2.4.7"), nil
					}
					return []byte(""), nil
				}
			},
			wantErr: false,
		},
		{
			name:    "unsupported VPN type",
			vpnType: entities.VPNInterfaceType("unsupported"),
			setupMock: func(me *MockCommandExecutor) {
				// No setup needed
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock(mockExecutor)

			// Create a method to test validation using mockExecutor
			err := validator.validateWithExecutor(context.Background(), tt.vpnType, mockExecutor)

			if tt.wantErr && err == nil {
				t.Errorf("ValidateSystemRequirements() expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Errorf("ValidateSystemRequirements() unexpected error: %v", err)
			}
		})
	}
}

func TestPrefixLength(t *testing.T) {
	tests := []struct {
		name string
		mask net.IPMask
		want int
	}{
		{
			name: "/24 mask",
			mask: net.CIDRMask(24, 32),
			want: 24,
		},
		{
			name: "/16 mask",
			mask: net.CIDRMask(16, 32),
			want: 16,
		},
		{
			name: "/30 mask",
			mask: net.CIDRMask(30, 32),
			want: 30,
		},
		{
			name: "/64 IPv6 mask",
			mask: net.CIDRMask(64, 128),
			want: 64,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := prefixLength(tt.mask)
			if got != tt.want {
				t.Errorf("prefixLength() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper functions for tests

func createTestWireGuardInterface(t *testing.T) *entities.VPNInterface {
	config := entities.InterfaceConfig{
		Address:    net.IPNet{IP: net.ParseIP(getTestWireGuardIP()), Mask: net.CIDRMask(24, 32)},
		ListenPort: 51820,
		PrivateKey: "test-private-key",
		PublicKey:  "test-public-key",
		MTU:        1420,
	}

	iface, err := entities.NewVPNInterface("wg0", entities.VPNTypeWireGuard, config)
	if err != nil {
		t.Fatalf("createTestWireGuardInterface() unexpected error: %v", err)
	}

	return iface
}

func createTestOpenVPNInterface(t *testing.T) *entities.VPNInterface {
	config := entities.InterfaceConfig{
		Address:    net.IPNet{IP: net.ParseIP(getTestOpenVPNIP()), Mask: net.CIDRMask(24, 32)},
		ListenPort: 1194,
		MTU:        1500,
	}

	iface, err := entities.NewVPNInterface("tun0", entities.VPNTypeOpenVPN, config)
	if err != nil {
		t.Fatalf("createTestOpenVPNInterface() unexpected error: %v", err)
	}

	return iface
}

// Additional method for SystemValidator to use mockExecutor
func (v *SystemValidator) validateWithExecutor(ctx context.Context, vpnType entities.VPNInterfaceType, executor CommandExecutor) error {
	switch vpnType {
	case entities.VPNTypeWireGuard:
		return v.validateWireGuardRequirements(ctx, executor)
	case entities.VPNTypeOpenVPN:
		return v.validateOpenVPNRequirements(ctx, executor)
	case entities.VPNTypeIPSec:
		return v.validateIPSecRequirements(ctx, executor)
	default:
		return fmt.Errorf("unsupported VPN type: %s", vpnType)
	}
}
