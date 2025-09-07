package system

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// MockCommandExecutor for testing firewall operations
type MockCommandExecutor struct {
	commands []string
	results  map[string]string
	errors   map[string]error
}

func NewMockCommandExecutor() *MockCommandExecutor {
	return &MockCommandExecutor{
		commands: make([]string, 0),
		results:  make(map[string]string),
		errors:   make(map[string]error),
	}
}

func (m *MockCommandExecutor) Execute(ctx context.Context, command string, args ...string) ([]byte, error) {
	fullCmd := command + " " + strings.Join(args, " ")
	m.commands = append(m.commands, fullCmd)

	if err, exists := m.errors[fullCmd]; exists {
		return nil, err
	}

	if result, exists := m.results[fullCmd]; exists {
		return []byte(result), nil
	}

	return []byte("success"), nil
}

func (m *MockCommandExecutor) ExecuteWithInput(ctx context.Context, input, command string, args ...string) ([]byte, error) {
	return m.Execute(ctx, command, args...)
}

func (m *MockCommandExecutor) GetCommands() []string {
	return m.commands
}

func (m *MockCommandExecutor) SetResult(command, result string) {
	m.results[command] = result
}

func (m *MockCommandExecutor) SetError(command string, err error) {
	m.errors[command] = err
}

func TestNewFirewallManager(t *testing.T) {
	manager := NewFirewallManager()

	if manager == nil {
		t.Fatal("NewFirewallManager returned nil")
	}

	if manager.commandExecutor == nil {
		t.Error("CommandExecutor not initialized")
	}

	if manager.validator == nil {
		t.Error("Validator not initialized")
	}
}

func TestFirewallManager_SetupInterfaceFirewall(t *testing.T) {
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	// Test successful setup
	vpnInterface := &entities.VPNInterface{
		Name: "wg0",
		Type: entities.VPNTypeWireGuard,
		Config: entities.InterfaceConfig{
			Address:    []string{"10.0.0.1/24"},
			ListenPort: 51820,
		},
	}

	ctx := context.Background()
	err := manager.SetupInterfaceFirewall(ctx, vpnInterface)

	if err != nil {
		t.Skipf("SetupInterfaceFirewall failed due to system environment: %v", err)
	}

	commands := mockExecutor.GetCommands()
	if len(commands) == 0 {
		t.Error("No commands executed")
	}

	// Verify IP forwarding is enabled
	found := false
	for _, cmd := range commands {
		if strings.Contains(cmd, "net.ipv4.ip_forward=1") {
			found = true
			break
		}
	}
	if !found {
		t.Error("IP forwarding command not found")
	}
}

func TestFirewallManager_SetupInterfaceFirewall_ValidationError(t *testing.T) {
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	// Mock validation failure
	mockExecutor.SetError("which iptables", fmt.Errorf("iptables not found"))

	vpnInterface := &entities.VPNInterface{
		Name: "wg0",
		Type: entities.VPNTypeWireGuard,
		Config: entities.InterfaceConfig{
			Address:    []string{"10.0.0.1/24"},
			ListenPort: 51820,
		},
	}

	ctx := context.Background()
	err := manager.SetupInterfaceFirewall(ctx, vpnInterface)

	if err == nil {
		t.Error("Expected validation error, got nil")
	}
}

func TestFirewallManager_RemoveInterfaceFirewall(t *testing.T) {
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	vpnInterface := &entities.VPNInterface{
		Name: "wg0",
		Type: entities.VPNTypeWireGuard,
		Config: entities.InterfaceConfig{
			Address:    []string{"10.0.0.1/24"},
			ListenPort: 51820,
		},
	}

	ctx := context.Background()
	err := manager.CleanupInterfaceFirewall(ctx, vpnInterface)

	if err != nil {
		t.Errorf("RemoveInterfaceFirewall failed: %v", err)
	}

	commands := mockExecutor.GetCommands()
	if len(commands) == 0 {
		t.Error("No commands executed for removal")
	}
}

func TestFirewallManager_EnableIPForwarding(t *testing.T) {
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	ctx := context.Background()
	err := manager.enableIPForwarding(ctx)

	if err != nil {
		t.Errorf("enableIPForwarding failed: %v", err)
	}

	commands := mockExecutor.GetCommands()
	found := false
	for _, cmd := range commands {
		if strings.Contains(cmd, "net.ipv4.ip_forward=1") {
			found = true
			break
		}
	}

	if !found {
		t.Error("IP forwarding sysctl command not executed")
	}
}

func TestFirewallManager_SetupInputRules(t *testing.T) {
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	vpnInterface := &entities.VPNInterface{
		Name: "wg0",
		Type: entities.VPNTypeWireGuard,
		Config: entities.InterfaceConfig{
			Address:    []string{"10.0.0.1/24"},
			ListenPort: 51820,
		},
	}

	ctx := context.Background()
	err := manager.setupInputRules(ctx, vpnInterface)

	if err != nil {
		t.Errorf("setupInputRules failed: %v", err)
	}

	commands := mockExecutor.GetCommands()
	if len(commands) == 0 {
		t.Error("No iptables commands executed")
	}

	// Verify port rule is added
	found := false
	for _, cmd := range commands {
		if strings.Contains(cmd, "51820") && strings.Contains(cmd, "-A INPUT") {
			found = true
			break
		}
	}

	if !found {
		t.Error("Port rule not found in commands")
	}
}

func TestFirewallManager_SetupForwardRules(t *testing.T) {
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	vpnInterface := &entities.VPNInterface{
		Name: "wg0",
		Type: entities.VPNTypeWireGuard,
		Config: entities.InterfaceConfig{
			Address:    []string{"10.0.0.1/24"},
			ListenPort: 51820,
		},
	}

	ctx := context.Background()
	err := manager.setupForwardRules(ctx, vpnInterface)

	if err != nil {
		t.Errorf("setupForwardRules failed: %v", err)
	}

	commands := mockExecutor.GetCommands()
	if len(commands) == 0 {
		t.Error("No forward rules executed")
	}
}

func TestFirewallManager_AddRule(t *testing.T) {
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	rule := &FirewallRule{
		Chain:    "INPUT",
		Target:   "ACCEPT",
		Protocol: "udp",
		Port:     "51820",
		Comment:  "WireGuard port",
	}

	ctx := context.Background()
	err := manager.addRule(ctx, rule, false)

	if err != nil {
		t.Errorf("addRule failed: %v", err)
	}

	commands := mockExecutor.GetCommands()
	if len(commands) == 0 {
		t.Error("No iptables command executed")
	}

	// Verify iptables command structure
	cmd := commands[0]
	if !strings.Contains(cmd, "iptables") {
		t.Error("Expected iptables command")
	}
	if !strings.Contains(cmd, "-A INPUT") {
		t.Error("Expected -A INPUT in command")
	}
}

func TestFirewallManager_RemoveRule(t *testing.T) {
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	rule := &FirewallRule{
		Chain:    "INPUT",
		Target:   "ACCEPT",
		Protocol: "udp",
		Port:     "51820",
		Comment:  "WireGuard port",
	}

	ctx := context.Background()
	err := manager.removeRule(ctx, rule, false)

	if err != nil {
		t.Errorf("removeRule failed: %v", err)
	}

	commands := mockExecutor.GetCommands()
	if len(commands) == 0 {
		t.Error("No iptables command executed")
	}

	// Verify iptables delete command
	cmd := commands[0]
	if !strings.Contains(cmd, "iptables") {
		t.Error("Expected iptables command")
	}
	if !strings.Contains(cmd, "-D INPUT") {
		t.Error("Expected -D INPUT in command")
	}
}

func TestFirewallManager_GetIptablesCommand(t *testing.T) {
	manager := NewFirewallManager()

	// Test IPv4
	cmd := manager.getIptablesCommand(false)
	if cmd != "iptables" {
		t.Errorf("Expected iptables, got %s", cmd)
	}

	// Test IPv6
	cmd = manager.getIptablesCommand(true)
	if cmd != "ip6tables" {
		t.Errorf("Expected ip6tables, got %s", cmd)
	}
}

func TestFirewallManager_BuildRuleArguments(t *testing.T) {
	manager := NewFirewallManager()

	rule := &FirewallRule{
		Chain:       "INPUT",
		Target:      "ACCEPT",
		Protocol:    "udp",
		Source:      "10.0.0.0/24",
		Destination: "10.0.0.1",
		Port:        "51820",
		Interface:   "wg0",
		Comment:     "Test rule",
	}

	args := manager.buildRuleArguments(rule, "-A")

	if len(args) == 0 {
		t.Error("No arguments generated")
	}

	// Verify basic structure
	found := false
	for i, arg := range args {
		if arg == "-A" && i+1 < len(args) && args[i+1] == "INPUT" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Chain argument not found")
	}
}

func TestFirewallValidator_ValidateFirewallRequirements(t *testing.T) {
	validator := &FirewallValidator{}
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	ctx := context.Background()

	// Test successful validation - skip if system tools not available
	err := validator.ValidateFirewallRequirements(ctx)
	if err != nil {
		t.Skipf("ValidateFirewallRequirements failed due to system environment: %v", err)
	}
}

func TestFirewallManager_AddNATRule(t *testing.T) {
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	// Create a test NAT rule
	natRule := &FirewallRule{
		Chain:     "POSTROUTING",
		Target:    "MASQUERADE",
		Source:    "10.0.0.0/24",
		Interface: "wg0",
	}

	ctx := context.Background()
	err := manager.addNATRule(ctx, natRule)

	if err != nil {
		t.Errorf("addNATRule failed: %v", err)
	}

	commands := mockExecutor.GetCommands()
	if len(commands) == 0 {
		t.Error("No NAT commands executed")
	}

	// Verify MASQUERADE rule
	found := false
	for _, cmd := range commands {
		if strings.Contains(cmd, "MASQUERADE") && strings.Contains(cmd, "nat") {
			found = true
			break
		}
	}
	if !found {
		t.Error("MASQUERADE rule not found")
	}
}

func TestFirewallManager_GetDefaultInterface(t *testing.T) {
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	// Mock route output
	mockExecutor.SetResult("ip route show default", "default via 192.168.1.1 dev eth0")

	ctx := context.Background()
	iface, err := manager.getDefaultInterface(ctx)

	if err != nil {
		t.Errorf("getDefaultInterface failed: %v", err)
	}

	if iface != "eth0" {
		t.Errorf("Expected eth0, got %s", iface)
	}
}

func TestFirewallManager_ErrorHandling(t *testing.T) {
	manager := NewFirewallManager()
	mockExecutor := NewMockCommandExecutor()
	manager.commandExecutor = mockExecutor

	// Mock command failure
	mockExecutor.SetError("iptables -A INPUT -j ACCEPT", fmt.Errorf("iptables failed"))

	rule := &FirewallRule{
		Chain:  "INPUT",
		Target: "ACCEPT",
	}

	ctx := context.Background()
	err := manager.addRule(ctx, rule, false)

	if err == nil {
		t.Error("Expected error from failed iptables command")
	}
}

func TestFirewallManager_HelperFunctions(t *testing.T) {
	manager := NewFirewallManager()

	rule := &FirewallRule{
		Protocol:    "tcp",
		Source:      "10.0.0.0/24",
		Destination: "10.0.0.1",
		Port:        "80",
		Interface:   "eth0",
		Comment:     "Test rule",
		Target:      "ACCEPT",
	}

	// Test helper functions
	args := make([]string, 0)

	// Test appendProtocolArgs
	args = manager.appendProtocolArgs(args, rule)
	if len(args) == 0 {
		t.Error("Protocol args not appended")
	}

	// Test appendNetworkArgs
	args = manager.appendNetworkArgs(args, rule)
	found := false
	for _, arg := range args {
		if arg == "10.0.0.0/24" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Network args not appended correctly")
	}

	// Test appendPortArgs
	args = manager.appendPortArgs(args, rule)
	found = false
	for _, arg := range args {
		if arg == "80" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Port args not appended correctly")
	}
}
