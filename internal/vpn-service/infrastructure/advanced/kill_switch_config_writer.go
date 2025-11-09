package advanced

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// writeKillSwitchToConfig writes kill switch rules to WireGuard interface config file
// This is the CORRECT approach - rules belong in the .conf as PostUp/PreDown
func (ks *KillSwitch) writeKillSwitchToConfig(ctx context.Context, config *KillSwitchConfig) error {
	configPath := fmt.Sprintf("/etc/wireguard/%s.conf", config.VPNInterface)

	// Read current config
	content, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	// Remove any existing kill switch rules
	cleanedContent := removeKillSwitchRules(string(content))

	// Generate new kill switch rules based on mode
	var postUpRules, preDownRules []string

	switch config.Mode {
	case "strict":
		postUpRules, preDownRules = ks.generateStrictModeRules(config)
	case "relaxed":
		postUpRules, preDownRules = ks.generateRelaxedModeRules(config)
	case "custom":
		postUpRules, preDownRules = ks.generateCustomModeRules(config)
	default:
		return fmt.Errorf("unsupported mode: %s", config.Mode)
	}

	// Insert kill switch rules after [Interface] section
	newContent := insertKillSwitchRules(cleanedContent, postUpRules, preDownRules)

	// Write back to file with sudo
	if err := ks.writeConfigFile(ctx, configPath, newContent); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	// Reload interface
	if err := ks.reloadInterface(ctx, config.VPNInterface); err != nil {
		return fmt.Errorf("failed to reload interface: %w", err)
	}

	return nil
}

// generateStrictModeRules generates PostUp/PreDown rules for strict mode
func (ks *KillSwitch) generateStrictModeRules(config *KillSwitchConfig) ([]string, []string) {
	var postUp, preDown []string

	// CRITICAL: Flush OUTPUT/INPUT chains FIRST to ensure clean state (no conflicting rules)
	// NOTE: We do NOT flush FORWARD chain as it's needed for VPN routing
	postUp = append(postUp, "iptables -F OUTPUT")
	postUp = append(postUp, "iptables -F INPUT")

	// CRITICAL: Allow established connections FIRST (prevents SSH lockout)
	postUp = append(postUp, "iptables -I OUTPUT 1 -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT")
	postUp = append(postUp, "iptables -I INPUT 1 -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT")

	// Allow Gateway WebSocket (Agent ↔ Gateway communication)
	postUp = append(postUp, "iptables -A OUTPUT -p tcp --dport 8090 -j ACCEPT")
	postUp = append(postUp, "iptables -A INPUT -p tcp --sport 8090 -j ACCEPT")

	// Allow loopback
	if config.AllowLoopback {
		postUp = append(postUp, "iptables -A OUTPUT -o lo -j ACCEPT")
		postUp = append(postUp, "iptables -A INPUT -i lo -j ACCEPT")
	}

	// Allow VPN interface
	postUp = append(postUp, fmt.Sprintf("iptables -A OUTPUT -o %s -j ACCEPT", config.VPNInterface))
	postUp = append(postUp, fmt.Sprintf("iptables -A INPUT -i %s -j ACCEPT", config.VPNInterface))

	// Allow LAN
	if config.AllowLAN {
		postUp = append(postUp, "iptables -A OUTPUT -d 10.0.0.0/8 -j ACCEPT")
		postUp = append(postUp, "iptables -A OUTPUT -d 172.16.0.0/12 -j ACCEPT")
		postUp = append(postUp, "iptables -A OUTPUT -d 192.168.0.0/16 -j ACCEPT")
		postUp = append(postUp, "iptables -A INPUT -s 10.0.0.0/8 -j ACCEPT")
		postUp = append(postUp, "iptables -A INPUT -s 172.16.0.0/12 -j ACCEPT")
		postUp = append(postUp, "iptables -A INPUT -s 192.168.0.0/16 -j ACCEPT")
	}

	// DROP all other traffic (VPN Leak Protection)
	// NOTE: We only DROP OUTPUT/INPUT, not FORWARD (FORWARD is for VPN routing)
	postUp = append(postUp, "iptables -A OUTPUT -j DROP")
	postUp = append(postUp, "iptables -A INPUT -j DROP")

	// IPv6 Protection (block all IPv6 traffic)
	if config.IPv6Protection {
		postUp = append(postUp, "ip6tables -A OUTPUT -j DROP")
		postUp = append(postUp, "ip6tables -A INPUT -j DROP")
	}

	// PreDown: Flush OUTPUT/INPUT chains (clean removal)
	// NOTE: We do NOT flush FORWARD as it's used for VPN routing
	preDown = append(preDown, "iptables -F OUTPUT")
	preDown = append(preDown, "iptables -F INPUT")
	if config.IPv6Protection {
		preDown = append(preDown, "ip6tables -F OUTPUT")
		preDown = append(preDown, "ip6tables -F INPUT")
	}

	return postUp, preDown
}

// generateRelaxedModeRules generates PostUp/PreDown rules for relaxed mode
func (ks *KillSwitch) generateRelaxedModeRules(config *KillSwitchConfig) ([]string, []string) {
	var postUp, preDown []string

	// Relaxed mode: Allow most traffic, only block when VPN is down
	// We'll implement this with connection tracking

	postUp = append(postUp, "iptables -A OUTPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT")
	postUp = append(postUp, "iptables -A OUTPUT -o lo -j ACCEPT")
	postUp = append(postUp, fmt.Sprintf("iptables -A OUTPUT -o %s -j ACCEPT", config.VPNInterface))

	// Allow LAN always
	postUp = append(postUp, "iptables -A OUTPUT -d 10.0.0.0/8 -j ACCEPT")
	postUp = append(postUp, "iptables -A OUTPUT -d 172.16.0.0/12 -j ACCEPT")
	postUp = append(postUp, "iptables -A OUTPUT -d 192.168.0.0/16 -j ACCEPT")

	// In relaxed mode, we ACCEPT by default (no DROP rule)
	// Traffic only blocked if VPN interface goes down (handled by WireGuard)

	// PreDown: Flush OUTPUT/INPUT chains only
	preDown = append(preDown, "iptables -F OUTPUT")
	preDown = append(preDown, "iptables -F INPUT")

	return postUp, preDown
}

// generateCustomModeRules generates PostUp/PreDown rules for custom mode
func (ks *KillSwitch) generateCustomModeRules(config *KillSwitchConfig) ([]string, []string) {
	var postUp, preDown []string

	// Custom mode: User-defined subnets and ports
	postUp = append(postUp, "iptables -A OUTPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT")
	postUp = append(postUp, "iptables -A OUTPUT -o lo -j ACCEPT")
	postUp = append(postUp, fmt.Sprintf("iptables -A OUTPUT -o %s -j ACCEPT", config.VPNInterface))

	// Allowed subnets
	for _, subnet := range config.AllowedSubnets {
		postUp = append(postUp, fmt.Sprintf("iptables -A OUTPUT -d %s -j ACCEPT", subnet))
	}

	// Allowed ports
	for _, port := range config.AllowedPorts {
		postUp = append(postUp, fmt.Sprintf("iptables -A OUTPUT -p tcp --dport %d -j ACCEPT", port))
		postUp = append(postUp, fmt.Sprintf("iptables -A OUTPUT -p udp --dport %d -j ACCEPT", port))
	}

	// Blocked subnets
	for _, subnet := range config.BlockedSubnets {
		postUp = append(postUp, fmt.Sprintf("iptables -A OUTPUT -d %s -j DROP", subnet))
	}

	// Blocked ports
	for _, port := range config.BlockedPorts {
		postUp = append(postUp, fmt.Sprintf("iptables -A OUTPUT -p tcp --dport %d -j DROP", port))
		postUp = append(postUp, fmt.Sprintf("iptables -A OUTPUT -p udp --dport %d -j DROP", port))
	}

	// DROP all other traffic
	postUp = append(postUp, "iptables -A OUTPUT -j DROP")

	// PreDown: Flush OUTPUT/INPUT chains only
	preDown = append(preDown, "iptables -F OUTPUT")
	preDown = append(preDown, "iptables -F INPUT")

	return postUp, preDown
}

// removeKillSwitchRules removes existing kill switch PostUp/PreDown lines from config
func removeKillSwitchRules(content string) string {
	var result []string
	scanner := bufio.NewScanner(strings.NewReader(content))
	inKillSwitchSection := false

	for scanner.Scan() {
		line := scanner.Text()

		// Detect start of kill switch section
		if strings.Contains(line, "# KILL SWITCH RULES - AUTO-GENERATED") {
			inKillSwitchSection = true
			continue
		}

		// Detect end of kill switch section (empty line or [Peer])
		if inKillSwitchSection && (strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "[")) {
			inKillSwitchSection = false
			// Don't skip this line, add it back
		}

		// Skip lines inside kill switch section
		if inKillSwitchSection {
			continue
		}

		result = append(result, line)
	}

	return strings.Join(result, "\n")
}

// insertKillSwitchRules inserts PostUp/PreDown rules after [Interface] section
func insertKillSwitchRules(content string, postUp, preDown []string) string {
	var result []string
	scanner := bufio.NewScanner(strings.NewReader(content))
	inInterfaceSection := false
	rulesInserted := false

	for scanner.Scan() {
		line := scanner.Text()
		result = append(result, line)

		// Detect [Interface] section
		if strings.TrimSpace(line) == "[Interface]" {
			inInterfaceSection = true
			continue
		}

		// Detect end of Interface section (start of [Peer])
		if inInterfaceSection && strings.HasPrefix(strings.TrimSpace(line), "[Peer]") && !rulesInserted {
			// Insert kill switch rules before [Peer]
			result = insertRulesBeforePeer(result, postUp, preDown)
			rulesInserted = true
			inInterfaceSection = false
		}
	}

	// If no [Peer] section found, add rules at the end
	if inInterfaceSection && !rulesInserted {
		result = append(result, "")
		result = append(result, "# KILL SWITCH RULES - AUTO-GENERATED")
		for _, rule := range postUp {
			result = append(result, fmt.Sprintf("PostUp = %s", rule))
		}
		for _, rule := range preDown {
			result = append(result, fmt.Sprintf("PreDown = %s", rule))
		}
	}

	return strings.Join(result, "\n")
}

// insertRulesBeforePeer inserts kill switch rules before the [Peer] section
func insertRulesBeforePeer(lines []string, postUp, preDown []string) []string {
	// Remove last line (the [Peer] line we just added)
	lines = lines[:len(lines)-1]

	// Add kill switch rules
	lines = append(lines, "")
	lines = append(lines, "# KILL SWITCH RULES - AUTO-GENERATED")
	for _, rule := range postUp {
		lines = append(lines, fmt.Sprintf("PostUp = %s", rule))
	}
	for _, rule := range preDown {
		lines = append(lines, fmt.Sprintf("PreDown = %s", rule))
	}
	lines = append(lines, "")

	// Re-add the [Peer] line
	lines = append(lines, "[Peer]")

	return lines
}

// writeConfigFile writes config content to file using sudo
func (ks *KillSwitch) writeConfigFile(ctx context.Context, path, content string) error {
	// Create temporary file
	tmpFile, err := os.CreateTemp("", "wg-config-*.conf")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())

	// Write content to temp file
	if _, err := tmpFile.WriteString(content); err != nil {
		return fmt.Errorf("failed to write to temp file: %w", err)
	}
	tmpFile.Close()

	// Copy temp file to actual location with sudo
	cmd := exec.CommandContext(ctx, "sudo", "cp", tmpFile.Name(), path)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to copy config: %w", err)
	}

	// Set proper permissions
	cmd = exec.CommandContext(ctx, "sudo", "chmod", "600", path)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set permissions: %w", err)
	}

	return nil
}

// reloadInterface reloads WireGuard interface to apply new config
func (ks *KillSwitch) reloadInterface(ctx context.Context, interfaceName string) error {
	// Bring interface down
	cmd := exec.CommandContext(ctx, "sudo", "wg-quick", "down", interfaceName)
	if err := cmd.Run(); err != nil {
		// Interface might not be up, continue anyway
		fmt.Printf("Warning: failed to bring interface down: %v\n", err)
	}

	// Bring interface up with new config
	cmd = exec.CommandContext(ctx, "sudo", "wg-quick", "up", interfaceName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to bring interface up: %w", err)
	}

	return nil
}
