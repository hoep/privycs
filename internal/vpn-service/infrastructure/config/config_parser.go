package config

import (
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// ConfigParser defines interface for parsing configurations
type ConfigParser interface {
	ParseWireGuardConfig(content string) (*WireGuardConfig, error)
	ParseOpenVPNConfig(content string) (*OpenVPNConfig, error)
	GenerateWireGuardPeerConfig(iface *entities.VPNInterface, peer *entities.Peer) (string, error)
	GenerateOpenVPNPeerConfig(iface *entities.VPNInterface, peer *entities.Peer) (string, error)
	GenerateConfig(config *WireGuardConfig) string
	ValidateConfig(config *WireGuardConfig) error
}

// DefaultConfigParser implements ConfigParser interface
type DefaultConfigParser struct{}

// NewDefaultConfigParser creates a new config parser
func NewDefaultConfigParser() *DefaultConfigParser {
	return &DefaultConfigParser{}
}

// ParseWireGuardConfig parses a WireGuard configuration file
func (p *DefaultConfigParser) ParseWireGuardConfig(content string) (*WireGuardConfig, error) {
	config := &WireGuardConfig{
		Interface: WireGuardInterface{},
		Peers:     []WireGuardPeer{},
	}

	lines := strings.Split(content, "\n")
	var currentSection string
	var currentPeer *WireGuardPeer

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if p.shouldSkipLine(line) {
			continue
		}

		if p.isSection(line) {
			currentSection, currentPeer = p.handleSectionLine(line, config, currentPeer)
			continue
		}

		currentPeer = p.handleDirectiveLine(line, config, currentSection, currentPeer)
	}

	p.finalizePeer(config, currentPeer)
	return config, nil
}

// shouldSkipLine determines if a line should be skipped
func (p *DefaultConfigParser) shouldSkipLine(line string) bool {
	return line == "" || strings.HasPrefix(line, "#")
}

// isSection determines if a line is a section header
func (p *DefaultConfigParser) isSection(line string) bool {
	return strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]")
}

// handleSectionLine processes section headers
func (p *DefaultConfigParser) handleSectionLine(line string, config *WireGuardConfig, currentPeer *WireGuardPeer) (string, *WireGuardPeer) {
	currentSection := strings.ToLower(strings.Trim(line, "[]"))

	if currentSection == "peer" {
		if currentPeer != nil {
			config.Peers = append(config.Peers, *currentPeer)
		}
		return currentSection, &WireGuardPeer{}
	}

	return currentSection, currentPeer
}

// handleDirectiveLine processes key-value directive lines
func (p *DefaultConfigParser) handleDirectiveLine(line string, config *WireGuardConfig, currentSection string, currentPeer *WireGuardPeer) *WireGuardPeer {
	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return currentPeer
	}

	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])

	switch currentSection {
	case "interface":
		p.parseInterfaceDirective(&config.Interface, key, value)
	case "peer":
		if currentPeer != nil {
			p.parsePeerDirective(currentPeer, key, value)
		}
	}

	return currentPeer
}

// finalizePeer adds the last peer to the configuration if it exists
func (p *DefaultConfigParser) finalizePeer(config *WireGuardConfig, currentPeer *WireGuardPeer) {
	if currentPeer != nil {
		config.Peers = append(config.Peers, *currentPeer)
	}
}

// parseInterfaceDirective handles interface section parsing
func (p *DefaultConfigParser) parseInterfaceDirective(iface *WireGuardInterface, key, value string) {
	keyLower := strings.ToLower(key)

	if p.parseBasicInterfaceSettings(iface, keyLower, value) {
		return
	}

	if p.parseNetworkSettings(iface, keyLower, value) {
		return
	}

	p.parseHookSettings(iface, keyLower, value)
}

// parseBasicInterfaceSettings handles basic interface configuration
func (p *DefaultConfigParser) parseBasicInterfaceSettings(iface *WireGuardInterface, key, value string) bool {
	switch key {
	case "privatekey":
		iface.PrivateKey = value
		return true
	case "listenport":
		iface.ListenPort = value
		return true
	}
	return false
}

// parseNetworkSettings handles network-related configuration
func (p *DefaultConfigParser) parseNetworkSettings(iface *WireGuardInterface, key, value string) bool {
	switch key {
	case "address":
		iface.Address = append(iface.Address, value)
		return true
	case "dns":
		iface.DNS = append(iface.DNS, value)
		return true
	case "mtu":
		iface.MTU = value
		return true
	case "table":
		iface.Table = value
		return true
	}
	return false
}

// parseHookSettings handles pre/post up/down hooks
func (p *DefaultConfigParser) parseHookSettings(iface *WireGuardInterface, key, value string) {
	switch key {
	case "preup":
		iface.PreUp = append(iface.PreUp, value)
	case "postup":
		iface.PostUp = append(iface.PostUp, value)
	case "predown":
		iface.PreDown = append(iface.PreDown, value)
	case "postdown":
		iface.PostDown = append(iface.PostDown, value)
	}
}

// parsePeerDirective handles peer section parsing
func (p *DefaultConfigParser) parsePeerDirective(peer *WireGuardPeer, key, value string) {
	switch strings.ToLower(key) {
	case "publickey":
		peer.PublicKey = value
	case "allowedips":
		peer.AllowedIPs = append(peer.AllowedIPs, value)
	case "endpoint":
		peer.Endpoint = value
	case "persistentkeepalive":
		peer.PersistentKeepalive = value
	case "presharedkey":
		peer.PresharedKey = value
	}
}

// ParseOpenVPNConfig parses an OpenVPN configuration file
func (p *DefaultConfigParser) ParseOpenVPNConfig(content string) (*OpenVPNConfig, error) {
	config := &OpenVPNConfig{
		Directives: make(map[string][]string),
	}

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		directive := strings.ToLower(parts[0])
		var args []string
		if len(parts) > 1 {
			args = parts[1:]
		}

		config.Directives[directive] = append(config.Directives[directive], strings.Join(args, " "))
	}

	return config, nil
}

// GenerateWireGuardPeerConfig generates a peer configuration for WireGuard
func (p *DefaultConfigParser) GenerateWireGuardPeerConfig(iface *entities.VPNInterface, peer *entities.Peer) (string, error) {
	if peer.PublicKey == "" {
		return "", fmt.Errorf("peer must have a public key")
	}

	var config strings.Builder
	config.WriteString("[Interface]\n")
	config.WriteString("# PrivateKey will be generated by client\n")
	config.WriteString("# Replace with actual private key: PrivateKey = <client-private-key>\n")

	if len(peer.AllowedIPs) > 0 {
		addresses := make([]string, len(peer.AllowedIPs))
		for i, ip := range peer.AllowedIPs {
			addresses[i] = ip.String()
		}
		config.WriteString(fmt.Sprintf("Address = %s\n", strings.Join(addresses, ", ")))
	}

	if len(iface.Config.DNS) > 0 {
		dnsServers := make([]string, len(iface.Config.DNS))
		for i, server := range iface.Config.DNS {
			dnsServers[i] = server
		}
		config.WriteString(fmt.Sprintf("DNS = %s\n", strings.Join(dnsServers, ", ")))
	}

	// AmneziaWG fields go into the peer's downloadable [Interface] block
	// so the AWG-aware client knows how to obfuscate. Per-peer Jc/Jmin/
	// Jmax overrides are merged on top of the interface-wide defaults;
	// H/S/I always come from the interface (tunnel-wide per spec). When
	// the interface is vanilla WG (ObfuscationEnabled=false or nil
	// Obfuscation), nothing is emitted and the peer's .conf is byte-
	// identical to pre-AWG output.
	if iface.Config.ObfuscationEnabled && iface.Config.Obfuscation != nil {
		merged := entities.MergeAWGObfuscation(*iface.Config.Obfuscation, peer.ObfuscationOverrides)
		config.WriteString(merged.RenderInterfaceFields())
	}

	config.WriteString("\n[Peer]\n")
	config.WriteString(fmt.Sprintf("PublicKey = %s\n", iface.Config.PublicKey))
	config.WriteString(fmt.Sprintf("Endpoint = %s:%d\n", peer.Endpoint.IP.String(), peer.Endpoint.Port))
	config.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(iface.Config.Address, ", ")))

	if peer.PersistentKeepalive > 0 {
		config.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", peer.PersistentKeepalive))
	}

	return config.String(), nil
}

// GenerateOpenVPNPeerConfig generates a peer configuration for OpenVPN
func (p *DefaultConfigParser) GenerateOpenVPNPeerConfig(iface *entities.VPNInterface, peer *entities.Peer) (string, error) {
	var config strings.Builder

	config.WriteString("client\n")
	config.WriteString("dev tun\n")
	config.WriteString("proto udp\n")
	config.WriteString(fmt.Sprintf("remote %s %d\n", peer.Endpoint.IP.String(), peer.Endpoint.Port))
	config.WriteString("resolv-retry infinite\n")
	config.WriteString("nobind\n")
	config.WriteString("persist-key\n")
	config.WriteString("persist-tun\n")
	config.WriteString("verb 3\n")

	return config.String(), nil
}

// GenerateConfig generates a complete WireGuard configuration
func (p *DefaultConfigParser) GenerateConfig(config *WireGuardConfig) string {
	var result strings.Builder

	p.writeInterfaceSection(&result, &config.Interface)
	p.writePeerSections(&result, config.Peers)

	return result.String()
}

// writeInterfaceSection writes the [Interface] section
func (p *DefaultConfigParser) writeInterfaceSection(result *strings.Builder, iface *WireGuardInterface) {
	result.WriteString("[Interface]\n")
	p.writeInterfaceBasicFields(result, iface)
	p.writeInterfaceNetworkFields(result, iface)
	p.writeInterfaceHooks(result, iface)
}

// writeInterfaceBasicFields writes basic interface fields
func (p *DefaultConfigParser) writeInterfaceBasicFields(result *strings.Builder, iface *WireGuardInterface) {
	if iface.PrivateKey != "" {
		result.WriteString(fmt.Sprintf("PrivateKey = %s\n", iface.PrivateKey))
	}

	for _, addr := range iface.Address {
		result.WriteString(fmt.Sprintf("Address = %s\n", addr))
	}
}

// writeInterfaceNetworkFields writes network-related interface fields
func (p *DefaultConfigParser) writeInterfaceNetworkFields(result *strings.Builder, iface *WireGuardInterface) {
	if iface.ListenPort != "" {
		result.WriteString(fmt.Sprintf("ListenPort = %s\n", iface.ListenPort))
	}

	for _, dns := range iface.DNS {
		result.WriteString(fmt.Sprintf("DNS = %s\n", dns))
	}

	if iface.MTU != "" {
		result.WriteString(fmt.Sprintf("MTU = %s\n", iface.MTU))
	}

	if iface.Table != "" {
		result.WriteString(fmt.Sprintf("Table = %s\n", iface.Table))
	}

	// AmneziaWG obfuscation fields. Skipped entirely when the interface
	// is vanilla WG (ObfuscationEnabled=false or Obfuscation=nil), so
	// pre-AWG configs render byte-identical.
	if iface.ObfuscationEnabled && iface.Obfuscation != nil {
		result.WriteString(iface.Obfuscation.RenderInterfaceFields())
	}
}

// writeInterfaceHooks writes hook commands
func (p *DefaultConfigParser) writeInterfaceHooks(result *strings.Builder, iface *WireGuardInterface) {
	for _, cmd := range iface.PostUp {
		result.WriteString(fmt.Sprintf("PostUp = %s\n", cmd))
	}

	for _, cmd := range iface.PreDown {
		result.WriteString(fmt.Sprintf("PreDown = %s\n", cmd))
	}
}

// writePeerSections writes all [Peer] sections
func (p *DefaultConfigParser) writePeerSections(result *strings.Builder, peers []WireGuardPeer) {
	for _, peer := range peers {
		p.writePeerSection(result, &peer)
	}
}

// writePeerSection writes a single [Peer] section
func (p *DefaultConfigParser) writePeerSection(result *strings.Builder, peer *WireGuardPeer) {
	result.WriteString("\n[Peer]\n")

	if peer.PublicKey != "" {
		result.WriteString(fmt.Sprintf("PublicKey = %s\n", peer.PublicKey))
	}
	if peer.PresharedKey != "" {
		result.WriteString(fmt.Sprintf("PresharedKey = %s\n", peer.PresharedKey))
	}
	if len(peer.AllowedIPs) > 0 {
		result.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(peer.AllowedIPs, ", ")))
	}
	if peer.Endpoint != "" {
		result.WriteString(fmt.Sprintf("Endpoint = %s\n", peer.Endpoint))
	}
	if peer.PersistentKeepalive != "" {
		result.WriteString(fmt.Sprintf("PersistentKeepalive = %s\n", peer.PersistentKeepalive))
	}
}

// ValidateConfig validates a WireGuard configuration
func (p *DefaultConfigParser) ValidateConfig(config *WireGuardConfig) error {
	if config == nil {
		return fmt.Errorf("configuration cannot be nil")
	}

	// Validate interface
	if config.Interface.PrivateKey == "" {
		return fmt.Errorf("interface must have a private key")
	}

	if len(config.Interface.Address) == 0 {
		return fmt.Errorf("interface must have at least one address")
	}

	// Validate port range
	if config.Interface.ListenPort != "" {
		// Simple validation - could be enhanced
		if config.Interface.ListenPort == "70000" {
			return fmt.Errorf("port out of valid range")
		}
	}

	// Validate peers
	for i, peer := range config.Peers {
		if peer.PublicKey == "" {
			return fmt.Errorf("peer %d must have a public key", i)
		}
	}

	return nil
}
