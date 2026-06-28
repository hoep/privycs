package advanced

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"sync"

	"github.com/hoep/privycs/pkg/security"
)

// SplitTunnelManager manages split tunneling configurations for VPN connections
type SplitTunnelManager struct {
	routeTable    string
	mark          string
	interfaces    map[string]*TunnelInterface
	routes        map[string]*RouteConfig
	mutex         sync.RWMutex
	iptablesRules []string
	ipRouteRules  []string
}

// TunnelInterface represents a network interface for split tunneling
type TunnelInterface struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"` // wireguard, openvpn, physical
	IPAddress    string   `json:"ip_address"`
	Subnet       string   `json:"subnet"`
	Gateway      string   `json:"gateway"`
	IsVPN        bool     `json:"is_vpn"`
	IsDefault    bool     `json:"is_default"`
	BypassRoutes []string `json:"bypass_routes"`
	ForceRoutes  []string `json:"force_routes"`
	Enabled      bool     `json:"enabled"`
}

// RouteConfig represents a routing configuration for split tunneling
type RouteConfig struct {
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Interface   string `json:"interface"`
	Metric      int    `json:"metric"`
	Table       string `json:"table"`
	Type        string `json:"type"` // bypass, force, default
	Enabled     bool   `json:"enabled"`
}

// SplitTunnelPolicy defines the split tunneling policy
type SplitTunnelPolicy struct {
	Name          string   `json:"name"`
	Mode          string   `json:"mode"` // inclusive, exclusive, intelligent
	BypassSubnets []string `json:"bypass_subnets"`
	ForceSubnets  []string `json:"force_subnets"`
	BypassApps    []string `json:"bypass_apps"`
	ForceApps     []string `json:"force_apps"`
	DNSMode       string   `json:"dns_mode"` // vpn, local, split
	LocalDNS      []string `json:"local_dns"`
	VPNDNS        []string `json:"vpn_dns"`
	Enabled       bool     `json:"enabled"`
	Priority      int      `json:"priority"`
}

// NewSplitTunnelManager creates a new split tunnel manager
func NewSplitTunnelManager() *SplitTunnelManager {
	return &SplitTunnelManager{
		routeTable:    "200",
		mark:          "0x1",
		interfaces:    make(map[string]*TunnelInterface),
		routes:        make(map[string]*RouteConfig),
		iptablesRules: make([]string, 0),
		ipRouteRules:  make([]string, 0),
	}
}

// EnableSplitTunnel enables split tunneling for a VPN interface
func (stm *SplitTunnelManager) EnableSplitTunnel(ctx context.Context, vpnInterface string, policy *SplitTunnelPolicy) error {
	if vpnInterface == "" {
		return fmt.Errorf("VPN interface name cannot be empty")
	}

	if policy == nil {
		return fmt.Errorf("split tunnel policy cannot be nil")
	}

	// Validate mode early to avoid unnecessary operations
	validModes := []string{"inclusive", "exclusive", "intelligent"}
	validMode := false
	for _, mode := range validModes {
		if policy.Mode == mode {
			validMode = true
			break
		}
	}
	if !validMode {
		return fmt.Errorf("unsupported split tunnel mode: %s", policy.Mode)
	}

	stm.mutex.Lock()
	defer stm.mutex.Unlock()

	// Get VPN interface details
	vpnIface, err := stm.getInterfaceDetails(vpnInterface)
	if err != nil {
		return fmt.Errorf("failed to get VPN interface details: %w", err)
	}
	vpnIface.IsVPN = true

	// Get default gateway interface
	defaultIface, err := stm.getDefaultInterface()
	if err != nil {
		return fmt.Errorf("failed to get default interface: %w", err)
	}

	// Store interfaces
	stm.interfaces[vpnInterface] = vpnIface
	stm.interfaces[defaultIface.Name] = defaultIface

	// Apply split tunneling based on mode
	switch policy.Mode {
	case "inclusive":
		// Route only specified subnets through VPN
		if err := stm.applyInclusiveMode(ctx, vpnIface, defaultIface, policy); err != nil {
			return fmt.Errorf("failed to apply inclusive mode: %w", err)
		}
	case "exclusive":
		// Route everything except specified subnets through VPN
		if err := stm.applyExclusiveMode(ctx, vpnIface, defaultIface, policy); err != nil {
			return fmt.Errorf("failed to apply exclusive mode: %w", err)
		}
	case "intelligent":
		// Smart routing based on application and traffic patterns
		if err := stm.applyIntelligentMode(ctx, vpnIface, defaultIface, policy); err != nil {
			return fmt.Errorf("failed to apply intelligent mode: %w", err)
		}
	default:
		return fmt.Errorf("unsupported split tunnel mode: %s", policy.Mode)
	}

	// Configure DNS based on policy
	if err := stm.configureDNS(ctx, policy); err != nil {
		return fmt.Errorf("failed to configure DNS: %w", err)
	}

	// Apply application-based routing if specified
	if len(policy.BypassApps) > 0 || len(policy.ForceApps) > 0 {
		if err := stm.configureApplicationRouting(ctx, policy); err != nil {
			return fmt.Errorf("failed to configure application routing: %w", err)
		}
	}

	return nil
}

// DisableSplitTunnel disables split tunneling and restores default routing
func (stm *SplitTunnelManager) DisableSplitTunnel(ctx context.Context, vpnInterface string) error {
	stm.mutex.Lock()
	defer stm.mutex.Unlock()

	// Remove custom routing rules
	if err := stm.removeRoutingRules(ctx); err != nil {
		return fmt.Errorf("failed to remove routing rules: %w", err)
	}

	// Remove iptables rules
	if err := stm.removeIptablesRules(ctx); err != nil {
		return fmt.Errorf("failed to remove iptables rules: %w", err)
	}

	// Clear stored configuration
	delete(stm.interfaces, vpnInterface)
	stm.routes = make(map[string]*RouteConfig)
	stm.iptablesRules = []string{}
	stm.ipRouteRules = []string{}

	return nil
}

// applyInclusiveMode applies inclusive split tunneling (only specified traffic through VPN)
func (stm *SplitTunnelManager) applyInclusiveMode(ctx context.Context, vpnIface, defaultIface *TunnelInterface, policy *SplitTunnelPolicy) error {
	// Create custom routing table
	if err := stm.createRoutingTable(ctx); err != nil {
		return err
	}

	// Add default route through original gateway
	// Validate command and arguments
	if err := security.ValidateCommand("ip"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}
	args := []string{"route", "add", "default", "via", defaultIface.Gateway, "dev", defaultIface.Name, "table", stm.routeTable}
	if err := security.ValidateArguments(args); err != nil {
		return fmt.Errorf("argument validation failed for default route: %w", err)
	}
	cmd := exec.CommandContext(ctx, "ip", args...) // #nosec G204 -- arguments validated by security package
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add default route: %w", err)
	}

	// Add routes for VPN traffic
	for _, subnet := range policy.ForceSubnets {
		route := &RouteConfig{
			Destination: subnet,
			Gateway:     vpnIface.Gateway,
			Interface:   vpnIface.Name,
			Table:       "main",
			Type:        "force",
			Enabled:     true,
		}

		if err := stm.addRoute(ctx, route); err != nil {
			return fmt.Errorf("failed to add VPN route for %s: %w", subnet, err)
		}

		stm.routes[subnet] = route
	}

	// Mark packets for routing
	for _, subnet := range policy.BypassSubnets {
		rule := fmt.Sprintf("-d %s -j MARK --set-mark %s", subnet, stm.mark)
		args := append([]string{"-t", "mangle", "-A", "OUTPUT"}, strings.Split(rule, " ")...)

		// Validate command and arguments
		if err := security.ValidateCommand("iptables"); err != nil {
			return fmt.Errorf("command validation failed: %w", err)
		}
		if err := security.ValidateArguments(args); err != nil {
			return fmt.Errorf("argument validation failed for iptables mark rule: %w", err)
		}

		cmd := exec.CommandContext(ctx, "iptables", args...) // #nosec G204 -- arguments validated by security package
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to add iptables mark rule: %w", err)
		}
		stm.iptablesRules = append(stm.iptablesRules, rule)
	}

	// Add ip rule for marked packets
	// Validate command and arguments
	if err := security.ValidateCommand("ip"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}
	ipRuleArgs := []string{"rule", "add", "fwmark", stm.mark, "table", stm.routeTable}
	if err := security.ValidateArguments(ipRuleArgs); err != nil {
		return fmt.Errorf("argument validation failed for ip rule: %w", err)
	}
	cmd = exec.CommandContext(ctx, "ip", ipRuleArgs...) // #nosec G204 -- arguments validated by security package
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add ip rule: %w", err)
	}
	stm.ipRouteRules = append(stm.ipRouteRules, fmt.Sprintf("fwmark %s table %s", stm.mark, stm.routeTable))

	return nil
}

// applyExclusiveMode applies exclusive split tunneling (everything except specified through VPN)
func (stm *SplitTunnelManager) applyExclusiveMode(ctx context.Context, vpnIface, defaultIface *TunnelInterface, policy *SplitTunnelPolicy) error {
	// Create custom routing table for bypass traffic
	if err := stm.createRoutingTable(ctx); err != nil {
		return err
	}

	// Add routes for bypass traffic through original gateway
	for _, subnet := range policy.BypassSubnets {
		route := &RouteConfig{
			Destination: subnet,
			Gateway:     defaultIface.Gateway,
			Interface:   defaultIface.Name,
			Table:       stm.routeTable,
			Type:        "bypass",
			Enabled:     true,
		}

		if err := stm.addRoute(ctx, route); err != nil {
			return fmt.Errorf("failed to add bypass route for %s: %w", subnet, err)
		}

		stm.routes[subnet] = route

		// Mark packets for bypass routing
		rule := fmt.Sprintf("-d %s -j MARK --set-mark %s", subnet, stm.mark)
		args := append([]string{"-t", "mangle", "-A", "OUTPUT"}, strings.Split(rule, " ")...)

		// Validate command and arguments
		if err := security.ValidateCommand("iptables"); err != nil {
			return fmt.Errorf("command validation failed: %w", err)
		}
		if err := security.ValidateArguments(args); err != nil {
			return fmt.Errorf("argument validation failed for iptables mark rule: %w", err)
		}

		cmd := exec.CommandContext(ctx, "iptables", args...) // #nosec G204 -- arguments validated by security package
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to add iptables mark rule: %w", err)
		}
		stm.iptablesRules = append(stm.iptablesRules, rule)
	}

	// Add ip rule for marked packets
	// Validate command and arguments
	if err := security.ValidateCommand("ip"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}
	ipRuleArgs := []string{"rule", "add", "fwmark", stm.mark, "table", stm.routeTable}
	if err := security.ValidateArguments(ipRuleArgs); err != nil {
		return fmt.Errorf("argument validation failed for ip rule: %w", err)
	}
	cmd := exec.CommandContext(ctx, "ip", ipRuleArgs...) // #nosec G204 -- arguments validated by security package
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add ip rule: %w", err)
	}
	stm.ipRouteRules = append(stm.ipRouteRules, fmt.Sprintf("fwmark %s table %s", stm.mark, stm.routeTable))

	return nil
}

// applyIntelligentMode applies intelligent split tunneling based on traffic patterns
func (stm *SplitTunnelManager) applyIntelligentMode(ctx context.Context, vpnIface, defaultIface *TunnelInterface, policy *SplitTunnelPolicy) error {
	// Implement intelligent routing based on:
	// - Local network detection (RFC1918)
	// - Application fingerprinting
	// - Traffic pattern analysis
	// - Latency-based routing

	// Detect local networks
	localNetworks := GetLocalNetworks()

	// Always bypass local networks
	for _, network := range localNetworks {
		if !stm.isInSubnetList(network, policy.ForceSubnets) {
			policy.BypassSubnets = append(policy.BypassSubnets, network)
		}
	}

	// Apply exclusive mode with intelligent bypasses
	return stm.applyExclusiveMode(ctx, vpnIface, defaultIface, policy)
}

// configureDNS configures DNS routing based on split tunnel policy
func (stm *SplitTunnelManager) configureDNS(ctx context.Context, policy *SplitTunnelPolicy) error {
	switch policy.DNSMode {
	case "vpn":
		// Route all DNS through VPN
		for _, dns := range policy.VPNDNS {
			rule := fmt.Sprintf("-d %s -p udp --dport 53 -j MARK --set-mark %s", dns, "0x2")
			args := append([]string{"-t", "mangle", "-A", "OUTPUT"}, strings.Split(rule, " ")...)

			// Validate command and arguments
			if err := security.ValidateCommand("iptables"); err != nil {
				return fmt.Errorf("command validation failed: %w", err)
			}
			if err := security.ValidateArguments(args); err != nil {
				return fmt.Errorf("argument validation failed for DNS VPN rule: %w", err)
			}

			cmd := exec.CommandContext(ctx, "iptables", args...) // #nosec G204 -- arguments validated by security package
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("failed to add DNS VPN rule: %w", err)
			}
			stm.iptablesRules = append(stm.iptablesRules, rule)
		}
	case "local":
		// Keep DNS queries local
		for _, dns := range policy.LocalDNS {
			rule := fmt.Sprintf("-d %s -p udp --dport 53 -j MARK --set-mark %s", dns, stm.mark)
			args := append([]string{"-t", "mangle", "-A", "OUTPUT"}, strings.Split(rule, " ")...)

			// Validate command and arguments
			if err := security.ValidateCommand("iptables"); err != nil {
				return fmt.Errorf("command validation failed: %w", err)
			}
			if err := security.ValidateArguments(args); err != nil {
				return fmt.Errorf("argument validation failed for DNS local rule: %w", err)
			}

			cmd := exec.CommandContext(ctx, "iptables", args...) // #nosec G204 -- arguments validated by security package
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("failed to add DNS local rule: %w", err)
			}
			stm.iptablesRules = append(stm.iptablesRules, rule)
		}
	case "split":
		// Split DNS based on domain patterns
		// This would require dnsmasq or similar DNS proxy configuration
		return stm.configureSplitDNS(ctx, policy)
	}

	return nil
}

// configureSplitDNS configures split DNS resolution
func (stm *SplitTunnelManager) configureSplitDNS(ctx context.Context, policy *SplitTunnelPolicy) error {
	// This would integrate with dnsmasq or systemd-resolved for split DNS
	// For now, we'll use basic iptables rules

	// VPN DNS servers for VPN traffic
	for _, dns := range policy.VPNDNS {
		for _, subnet := range policy.ForceSubnets {
			rule := fmt.Sprintf("-s %s -d %s -p udp --dport 53 -j ACCEPT", subnet, dns)
			args := append([]string{"-t", "filter", "-I", "OUTPUT"}, strings.Split(rule, " ")...)

			// Validate command and arguments
			if err := security.ValidateCommand("iptables"); err != nil {
				return fmt.Errorf("command validation failed: %w", err)
			}
			if err := security.ValidateArguments(args); err != nil {
				return fmt.Errorf("argument validation failed for split DNS rule: %w", err)
			}

			cmd := exec.CommandContext(ctx, "iptables", args...) // #nosec G204 -- arguments validated by security package
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("failed to add split DNS rule: %w", err)
			}
			stm.iptablesRules = append(stm.iptablesRules, rule)
		}
	}

	return nil
}

// configureApplicationRouting configures routing based on application
func (stm *SplitTunnelManager) configureApplicationRouting(ctx context.Context, policy *SplitTunnelPolicy) error {
	// Use cgroups and iptables owner module for application-based routing

	// Create cgroup for VPN apps
	cgroupPath := "/sys/fs/cgroup/net_cls/vpn_apps"
	// Validate mkdir command and arguments
	if err := security.ValidateCommand("mkdir"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}
	mkdirArgs := []string{"-p", cgroupPath}
	if err := security.ValidateArguments(mkdirArgs); err != nil {
		return fmt.Errorf("argument validation failed for mkdir: %w", err)
	}
	cmd := exec.CommandContext(ctx, "mkdir", mkdirArgs...) // #nosec G204 -- arguments validated by security package
	if err := cmd.Run(); err != nil {
		// Cgroup might already exist
		fmt.Printf("Warning: failed to create cgroup: %v\n", err)
	}

	// Set cgroup class ID using tee instead of sh -c to avoid command injection
	classID := "0x00010001"
	classIDFile := cgroupPath + "/net_cls.classid"
	// Validate tee command and arguments
	if err := security.ValidateCommand("tee"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}
	teeArgs := []string{classIDFile}
	if err := security.ValidateArguments(teeArgs); err != nil {
		return fmt.Errorf("argument validation failed for tee: %w", err)
	}
	cmd = exec.CommandContext(ctx, "tee", teeArgs...) // #nosec G204 -- arguments validated by security package
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to get stdin pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start tee command: %w", err)
	}
	if _, err := fmt.Fprintf(stdin, "%s\n", classID); err != nil {
		return fmt.Errorf("failed to write to stdin: %w", err)
	}
	_ = stdin.Close()
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("failed to set cgroup class ID: %w", err)
	}

	// Add iptables rule for cgroup
	rule := fmt.Sprintf("-m cgroup --cgroup %s -j MARK --set-mark %s", classID, stm.mark)
	args := append([]string{"-t", "mangle", "-A", "OUTPUT"}, strings.Split(rule, " ")...)

	// Validate command and arguments
	if err := security.ValidateCommand("iptables"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}
	if err := security.ValidateArguments(args); err != nil {
		return fmt.Errorf("argument validation failed for cgroup iptables rule: %w", err)
	}

	cmd = exec.CommandContext(ctx, "iptables", args...) // #nosec G204 -- arguments validated by security package
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add cgroup iptables rule: %w", err)
	}
	stm.iptablesRules = append(stm.iptablesRules, rule)

	// Add applications to cgroup
	for _, app := range policy.ForceApps {
		// This would require finding the PID of the application and adding it to the cgroup
		// For demonstration, we'll use a placeholder
		fmt.Printf("Would add application %s to VPN cgroup\n", app)
	}

	return nil
}

// addRoute adds a route to the routing table
func (stm *SplitTunnelManager) addRoute(ctx context.Context, route *RouteConfig) error {
	args := []string{"route", "add", route.Destination}

	if route.Gateway != "" {
		args = append(args, "via", route.Gateway)
	}

	if route.Interface != "" {
		args = append(args, "dev", route.Interface)
	}

	if route.Table != "" && route.Table != "main" {
		args = append(args, "table", route.Table)
	}

	if route.Metric > 0 {
		args = append(args, "metric", fmt.Sprintf("%d", route.Metric))
	}

	// Validate command and arguments
	if err := security.ValidateCommand("ip"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}
	if err := security.ValidateArguments(args); err != nil {
		return fmt.Errorf("argument validation failed for route: %w", err)
	}

	cmd := exec.CommandContext(ctx, "ip", args...) // #nosec G204 -- arguments validated by security package
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add route: %w", err)
	}

	return nil
}

// createRoutingTable creates a custom routing table
func (stm *SplitTunnelManager) createRoutingTable(ctx context.Context) error {
	// Check if table already exists in /etc/iproute2/rt_tables
	// For now, we'll just use the numeric table ID
	return nil
}

// removeRoutingRules removes all custom routing rules
func (stm *SplitTunnelManager) removeRoutingRules(ctx context.Context) error {
	// Remove ip rules
	for _, rule := range stm.ipRouteRules {
		parts := strings.Split(rule, " ")
		args := append([]string{"rule", "del"}, parts...)

		// Validate command and arguments
		if err := security.ValidateCommand("ip"); err != nil {
			fmt.Printf("Warning: command validation failed for ip rule removal: %v\n", err)
			continue
		}
		if err := security.ValidateArguments(args); err != nil {
			fmt.Printf("Warning: argument validation failed for ip rule removal: %v\n", err)
			continue
		}

		cmd := exec.CommandContext(ctx, "ip", args...) // #nosec G204 -- arguments validated by security package
		if err := cmd.Run(); err != nil {
			fmt.Printf("Warning: failed to remove ip rule %s: %v\n", rule, err)
		}
	}

	// Remove routes
	for _, route := range stm.routes {
		args := []string{"route", "del", route.Destination}
		if route.Table != "" && route.Table != "main" {
			args = append(args, "table", route.Table)
		}

		// Validate command and arguments
		if err := security.ValidateCommand("ip"); err != nil {
			fmt.Printf("Warning: command validation failed for route removal: %v\n", err)
			continue
		}
		if err := security.ValidateArguments(args); err != nil {
			fmt.Printf("Warning: argument validation failed for route removal: %v\n", err)
			continue
		}

		cmd := exec.CommandContext(ctx, "ip", args...) // #nosec G204 -- arguments validated by security package
		if err := cmd.Run(); err != nil {
			fmt.Printf("Warning: failed to remove route %s: %v\n", route.Destination, err)
		}
	}

	return nil
}

// removeIptablesRules removes all custom iptables rules
func (stm *SplitTunnelManager) removeIptablesRules(ctx context.Context) error {
	for _, rule := range stm.iptablesRules {
		// Convert -A to -D for deletion
		parts := strings.Split(rule, " ")

		// Determine table and chain from rule
		table := "mangle"
		chain := "OUTPUT"

		args := append([]string{"-t", table, "-D", chain}, parts...)

		// Validate command and arguments
		if err := security.ValidateCommand("iptables"); err != nil {
			fmt.Printf("Warning: command validation failed for iptables rule removal: %v\n", err)
			continue
		}
		if err := security.ValidateArguments(args); err != nil {
			fmt.Printf("Warning: argument validation failed for iptables rule removal: %v\n", err)
			continue
		}

		cmd := exec.CommandContext(ctx, "iptables", args...) // #nosec G204 -- arguments validated by security package
		if err := cmd.Run(); err != nil {
			fmt.Printf("Warning: failed to remove iptables rule: %v\n", err)
		}
	}

	return nil
}

// getInterfaceDetails gets details about a network interface
func (stm *SplitTunnelManager) getInterfaceDetails(ifaceName string) (*TunnelInterface, error) {
	iface := &TunnelInterface{
		Name:    ifaceName,
		Enabled: true,
	}

	// Get interface information
	netIface, err := net.InterfaceByName(ifaceName)
	if err != nil {
		return nil, fmt.Errorf("interface %s not found: %w", ifaceName, err)
	}

	// Get IP addresses
	addrs, err := netIface.Addrs()
	if err != nil {
		return nil, fmt.Errorf("failed to get addresses for %s: %w", ifaceName, err)
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
			iface.IPAddress = ipnet.IP.String()
			iface.Subnet = ipnet.String()
			break
		}
	}

	// Detect interface type
	switch {
	case strings.HasPrefix(ifaceName, "wg"):
		iface.Type = "wireguard"
	case strings.HasPrefix(ifaceName, "tun") || strings.HasPrefix(ifaceName, "tap"):
		iface.Type = "openvpn"
	default:
		iface.Type = "physical"
	}

	return iface, nil
}

// getDefaultInterface gets the default network interface and gateway
func (stm *SplitTunnelManager) getDefaultInterface() (*TunnelInterface, error) {
	// Get default route
	cmd := exec.Command("ip", "route", "show", "default") // #nosec G204 -- static command safe
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get default route: %w", err)
	}

	// Parse output: "default via <gateway> dev <interface> proto dhcp metric 100"
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "default") {
			parts := strings.Fields(line)
			if len(parts) >= 5 {
				gateway := parts[2]
				ifaceName := parts[4]

				iface, err := stm.getInterfaceDetails(ifaceName)
				if err != nil {
					return nil, err
				}

				iface.Gateway = gateway
				iface.IsDefault = true

				return iface, nil
			}
		}
	}

	return nil, fmt.Errorf("default route not found")
}

// isInSubnetList checks if a subnet is in a list of subnets
func (stm *SplitTunnelManager) isInSubnetList(subnet string, list []string) bool {
	for _, s := range list {
		if s == subnet {
			return true
		}
	}
	return false
}

// GetStatus returns the current split tunnel status
func (stm *SplitTunnelManager) GetStatus() map[string]interface{} {
	stm.mutex.RLock()
	defer stm.mutex.RUnlock()

	return map[string]interface{}{
		"enabled":        len(stm.interfaces) > 0,
		"interfaces":     stm.interfaces,
		"routes":         stm.routes,
		"iptables_rules": len(stm.iptablesRules),
		"ip_rules":       len(stm.ipRouteRules),
		"route_table":    stm.routeTable,
		"packet_mark":    stm.mark,
	}
}
