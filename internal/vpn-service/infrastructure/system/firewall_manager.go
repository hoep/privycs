package system

import (
	"context"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// FirewallManager handles iptables and firewall operations for VPN interfaces
type FirewallManager struct {
	commandExecutor CommandExecutor
	validator       *FirewallValidator
}

// FirewallValidator validates firewall requirements
type FirewallValidator struct{}

// FirewallRule represents an iptables rule
type FirewallRule struct {
	Chain       string
	Target      string
	Protocol    string
	Source      string
	Destination string
	Port        string
	Interface   string
	Comment     string
}

// NewFirewallManager creates a new firewall manager
func NewFirewallManager() *FirewallManager {
	return &FirewallManager{
		commandExecutor: &DefaultCommandExecutor{},
		validator:       &FirewallValidator{},
	}
}

// SetupInterfaceFirewall configures firewall rules for a VPN interface
func (m *FirewallManager) SetupInterfaceFirewall(ctx context.Context, iface *entities.VPNInterface) error {
	if err := m.validator.ValidateFirewallRequirements(ctx); err != nil {
		return fmt.Errorf("firewall validation failed: %w", err)
	}

	// Enable IP forwarding
	if err := m.enableIPForwarding(ctx); err != nil {
		return fmt.Errorf("failed to enable IP forwarding: %w", err)
	}

	// Setup NAT rules
	if err := m.setupNATRules(ctx, iface); err != nil {
		return fmt.Errorf("failed to setup NAT rules: %w", err)
	}

	// Setup input rules for VPN traffic
	if err := m.setupInputRules(ctx, iface); err != nil {
		return fmt.Errorf("failed to setup input rules: %w", err)
	}

	// Setup forward rules
	if err := m.setupForwardRules(ctx, iface); err != nil {
		return fmt.Errorf("failed to setup forward rules: %w", err)
	}

	return nil
}

// CleanupInterfaceFirewall removes firewall rules for a VPN interface
func (m *FirewallManager) CleanupInterfaceFirewall(ctx context.Context, iface *entities.VPNInterface) error {
	// Remove NAT rules
	if err := m.removeNATRules(ctx, iface); err != nil {
		// Log but don't fail - rules might not exist
	}

	// Remove input rules
	if err := m.removeInputRules(ctx, iface); err != nil {
		// Log but don't fail - rules might not exist
	}

	// Remove forward rules
	if err := m.removeForwardRules(ctx, iface); err != nil {
		// Log but don't fail - rules might not exist
	}

	return nil
}

// SetupPeerFirewall configures firewall rules for a specific peer
func (m *FirewallManager) SetupPeerFirewall(ctx context.Context, peer *entities.Peer) error {
	// Allow traffic from peer's allowed IPs
	for _, allowedIP := range peer.AllowedIPs {
		rule := &FirewallRule{
			Chain:    "INPUT",
			Target:   "ACCEPT",
			Protocol: "all",
			Source:   allowedIP.String(),
			Comment:  fmt.Sprintf("Allow peer %s", peer.Name),
		}

		if err := m.addRule(ctx, rule, false); err != nil {
			return fmt.Errorf("failed to add peer input rule: %w", err)
		}
	}

	return nil
}

// RemovePeerFirewall removes firewall rules for a specific peer
func (m *FirewallManager) RemovePeerFirewall(ctx context.Context, peer *entities.Peer) error {
	// Remove rules for peer's allowed IPs
	for _, allowedIP := range peer.AllowedIPs {
		rule := &FirewallRule{
			Chain:    "INPUT",
			Target:   "ACCEPT",
			Protocol: "all",
			Source:   allowedIP.String(),
			Comment:  fmt.Sprintf("Allow peer %s", peer.Name),
		}

		if err := m.removeRule(ctx, rule, false); err != nil {
			// Log but don't fail - rule might not exist
		}
	}

	return nil
}

// enableIPForwarding enables IP forwarding via sysctl
func (m *FirewallManager) enableIPForwarding(ctx context.Context) error {
	// Enable IPv4 forwarding
	if _, err := m.commandExecutor.Execute(ctx, "sysctl", "-w", "net.ipv4.ip_forward=1"); err != nil {
		return fmt.Errorf("failed to enable IPv4 forwarding: %w", err)
	}

	// Enable IPv6 forwarding
	if _, err := m.commandExecutor.Execute(ctx, "sysctl", "-w", "net.ipv6.conf.all.forwarding=1"); err != nil {
		// IPv6 might not be available, log but continue
	}

	// Make changes persistent
	forwardingConfig := "net.ipv4.ip_forward=1\nnet.ipv6.conf.all.forwarding=1\n"
	if _, err := m.commandExecutor.ExecuteWithInput(ctx, forwardingConfig, "tee", "-a", "/etc/sysctl.conf"); err != nil {
		// Log but don't fail - might already be configured
	}

	return nil
}

// setupNATRules configures NAT/MASQUERADE rules for the interface
func (m *FirewallManager) setupNATRules(ctx context.Context, iface *entities.VPNInterface) error {
	// Get the default route interface
	defaultIface, err := m.getDefaultInterface(ctx)
	if err != nil {
		return fmt.Errorf("failed to get default interface: %w", err)
	}

	// MASQUERADE rule for outgoing traffic from VPN network
	rule := &FirewallRule{
		Chain:     "POSTROUTING",
		Target:    "MASQUERADE",
		Source:    strings.Join(iface.Config.Address, ","),
		Interface: defaultIface,
		Comment:   fmt.Sprintf("VPN %s masquerade", iface.Name),
	}

	if err := m.addNATRule(ctx, rule); err != nil {
		return fmt.Errorf("failed to add MASQUERADE rule: %w", err)
	}

	return nil
}

// removeNATRules removes NAT/MASQUERADE rules for the interface
func (m *FirewallManager) removeNATRules(ctx context.Context, iface *entities.VPNInterface) error {
	// Get the default route interface
	defaultIface, err := m.getDefaultInterface(ctx)
	if err != nil {
		return fmt.Errorf("failed to get default interface: %w", err)
	}

	// Remove MASQUERADE rule
	rule := &FirewallRule{
		Chain:     "POSTROUTING",
		Target:    "MASQUERADE",
		Source:    strings.Join(iface.Config.Address, ","),
		Interface: defaultIface,
		Comment:   fmt.Sprintf("VPN %s masquerade", iface.Name),
	}

	return m.removeNATRule(ctx, rule)
}

// setupInputRules configures input rules for VPN traffic
func (m *FirewallManager) setupInputRules(ctx context.Context, iface *entities.VPNInterface) error {
	// Allow VPN port
	if iface.Config.ListenPort > 0 {
		protocol := "udp"
		if iface.Type == entities.VPNTypeOpenVPN {
			protocol = "tcp" // OpenVPN can use TCP
		}

		rule := &FirewallRule{
			Chain:    "INPUT",
			Target:   "ACCEPT",
			Protocol: protocol,
			Port:     fmt.Sprintf("%d", iface.Config.ListenPort),
			Comment:  fmt.Sprintf("VPN %s port", iface.Name),
		}

		if err := m.addRule(ctx, rule, false); err != nil {
			return fmt.Errorf("failed to add VPN port rule: %w", err)
		}
	}

	// Allow traffic on VPN interface
	rule := &FirewallRule{
		Chain:     "INPUT",
		Target:    "ACCEPT",
		Interface: iface.Name,
		Comment:   fmt.Sprintf("VPN %s interface", iface.Name),
	}

	if err := m.addRule(ctx, rule, false); err != nil {
		return fmt.Errorf("failed to add VPN interface rule: %w", err)
	}

	return nil
}

// removeInputRules removes input rules for VPN traffic
func (m *FirewallManager) removeInputRules(ctx context.Context, iface *entities.VPNInterface) error {
	// Remove VPN port rule
	if iface.Config.ListenPort > 0 {
		protocol := "udp"
		if iface.Type == entities.VPNTypeOpenVPN {
			protocol = "tcp"
		}

		rule := &FirewallRule{
			Chain:    "INPUT",
			Target:   "ACCEPT",
			Protocol: protocol,
			Port:     fmt.Sprintf("%d", iface.Config.ListenPort),
			Comment:  fmt.Sprintf("VPN %s port", iface.Name),
		}

		if err := m.removeRule(ctx, rule, false); err != nil {
			// Log but continue
		}
	}

	// Remove VPN interface rule
	rule := &FirewallRule{
		Chain:     "INPUT",
		Target:    "ACCEPT",
		Interface: iface.Name,
		Comment:   fmt.Sprintf("VPN %s interface", iface.Name),
	}

	return m.removeRule(ctx, rule, false)
}

// setupForwardRules configures forward rules for VPN traffic
func (m *FirewallManager) setupForwardRules(ctx context.Context, iface *entities.VPNInterface) error {
	// Allow forwarding from VPN interface
	rule1 := &FirewallRule{
		Chain:     "FORWARD",
		Target:    "ACCEPT",
		Interface: iface.Name,
		Comment:   fmt.Sprintf("VPN %s forward out", iface.Name),
	}

	if err := m.addRule(ctx, rule1, false); err != nil {
		return fmt.Errorf("failed to add forward out rule: %w", err)
	}

	// Allow forwarding to VPN interface (established/related)
	rule2 := &FirewallRule{
		Chain:       "FORWARD",
		Target:      "ACCEPT",
		Destination: strings.Join(iface.Config.Address, ","),
		Comment:     fmt.Sprintf("VPN %s forward in", iface.Name),
	}

	if err := m.addRule(ctx, rule2, false); err != nil {
		return fmt.Errorf("failed to add forward in rule: %w", err)
	}

	return nil
}

// removeForwardRules removes forward rules for VPN traffic
func (m *FirewallManager) removeForwardRules(ctx context.Context, iface *entities.VPNInterface) error {
	// Remove forward out rule
	rule1 := &FirewallRule{
		Chain:     "FORWARD",
		Target:    "ACCEPT",
		Interface: iface.Name,
		Comment:   fmt.Sprintf("VPN %s forward out", iface.Name),
	}

	if err := m.removeRule(ctx, rule1, false); err != nil {
		// Log but continue
	}

	// Remove forward in rule
	rule2 := &FirewallRule{
		Chain:       "FORWARD",
		Target:      "ACCEPT",
		Destination: strings.Join(iface.Config.Address, ","),
		Comment:     fmt.Sprintf("VPN %s forward in", iface.Name),
	}

	return m.removeRule(ctx, rule2, false)
}

// addRule adds an iptables rule
func (m *FirewallManager) addRule(ctx context.Context, rule *FirewallRule, ipv6 bool) error {
	return m.executeRule(ctx, rule, ipv6, "-A")
}

// removeRule removes an iptables rule
func (m *FirewallManager) removeRule(ctx context.Context, rule *FirewallRule, ipv6 bool) error {
	return m.executeRule(ctx, rule, ipv6, "-D")
}

// executeRule executes an iptables rule with the specified operation
func (m *FirewallManager) executeRule(ctx context.Context, rule *FirewallRule, ipv6 bool, operation string) error {
	iptablesCmd := m.getIptablesCommand(ipv6)
	args := m.buildRuleArguments(rule, operation)
	_, err := m.commandExecutor.Execute(ctx, iptablesCmd, args...)
	return err
}

// getIptablesCommand returns the appropriate iptables command
func (m *FirewallManager) getIptablesCommand(ipv6 bool) string {
	if ipv6 {
		return "ip6tables"
	}
	return "iptables"
}

// buildRuleArguments builds the argument list for an iptables rule
func (m *FirewallManager) buildRuleArguments(rule *FirewallRule, operation string) []string {
	args := []string{operation, rule.Chain}

	args = m.appendProtocolArgs(args, rule)
	args = m.appendNetworkArgs(args, rule)
	args = m.appendInterfaceArgs(args, rule)
	args = m.appendPortArgs(args, rule)
	args = m.appendTargetArgs(args, rule)
	args = m.appendCommentArgs(args, rule)

	return args
}

// appendProtocolArgs adds protocol arguments to the rule
func (m *FirewallManager) appendProtocolArgs(args []string, rule *FirewallRule) []string {
	if rule.Protocol != "" && rule.Protocol != "all" {
		args = append(args, "-p", rule.Protocol)
	}
	return args
}

// appendNetworkArgs adds source and destination arguments to the rule
func (m *FirewallManager) appendNetworkArgs(args []string, rule *FirewallRule) []string {
	if rule.Source != "" {
		args = append(args, "-s", rule.Source)
	}
	if rule.Destination != "" {
		args = append(args, "-d", rule.Destination)
	}
	return args
}

// appendInterfaceArgs adds interface arguments to the rule
func (m *FirewallManager) appendInterfaceArgs(args []string, rule *FirewallRule) []string {
	if rule.Interface != "" {
		if rule.Chain == "INPUT" || rule.Chain == "FORWARD" {
			args = append(args, "-i", rule.Interface)
		} else if rule.Chain == "OUTPUT" || rule.Chain == "POSTROUTING" {
			args = append(args, "-o", rule.Interface)
		}
	}
	return args
}

// appendPortArgs adds port arguments to the rule
func (m *FirewallManager) appendPortArgs(args []string, rule *FirewallRule) []string {
	if rule.Port != "" && rule.Protocol != "" && rule.Protocol != "all" {
		args = append(args, "--dport", rule.Port)
	}
	return args
}

// appendTargetArgs adds target arguments to the rule
func (m *FirewallManager) appendTargetArgs(args []string, rule *FirewallRule) []string {
	return append(args, "-j", rule.Target)
}

// appendCommentArgs adds comment arguments to the rule
func (m *FirewallManager) appendCommentArgs(args []string, rule *FirewallRule) []string {
	if rule.Comment != "" {
		args = append(args, "-m", "comment", "--comment", rule.Comment)
	}
	return args
}

// addNATRule adds an iptables NAT rule
func (m *FirewallManager) addNATRule(ctx context.Context, rule *FirewallRule) error {
	args := []string{"-t", "nat", "-A", rule.Chain}

	if rule.Source != "" {
		args = append(args, "-s", rule.Source)
	}

	if rule.Interface != "" {
		args = append(args, "-o", rule.Interface)
	}

	args = append(args, "-j", rule.Target)

	if rule.Comment != "" {
		args = append(args, "-m", "comment", "--comment", rule.Comment)
	}

	_, err := m.commandExecutor.Execute(ctx, "iptables", args...)
	return err
}

// removeNATRule removes an iptables NAT rule
func (m *FirewallManager) removeNATRule(ctx context.Context, rule *FirewallRule) error {
	args := []string{"-t", "nat", "-D", rule.Chain}

	if rule.Source != "" {
		args = append(args, "-s", rule.Source)
	}

	if rule.Interface != "" {
		args = append(args, "-o", rule.Interface)
	}

	args = append(args, "-j", rule.Target)

	if rule.Comment != "" {
		args = append(args, "-m", "comment", "--comment", rule.Comment)
	}

	_, err := m.commandExecutor.Execute(ctx, "iptables", args...)
	return err
}

// getDefaultInterface gets the default route interface
func (m *FirewallManager) getDefaultInterface(ctx context.Context) (string, error) {
	output, err := m.commandExecutor.Execute(ctx, "ip", "route", "show", "default")
	if err != nil {
		return "", fmt.Errorf("failed to get default route: %w", err)
	}

	// Parse output: "default via X.X.X.X dev interfacename"
	parts := strings.Fields(string(output))
	for i, part := range parts {
		if part == "dev" && i+1 < len(parts) {
			return parts[i+1], nil
		}
	}

	return "", fmt.Errorf("could not determine default interface")
}

// ValidateFirewallRequirements validates that iptables is available
func (v *FirewallValidator) ValidateFirewallRequirements(ctx context.Context) error {
	executor := &DefaultCommandExecutor{}

	// Check if iptables is available
	if _, err := executor.Execute(ctx, "iptables", "--version"); err != nil {
		return fmt.Errorf("iptables not found: %w", err)
	}

	// Check if sysctl is available for IP forwarding
	if _, err := executor.Execute(ctx, "sysctl", "--version"); err != nil {
		return fmt.Errorf("sysctl not found: %w", err)
	}

	return nil
}
