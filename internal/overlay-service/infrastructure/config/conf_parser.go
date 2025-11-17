package config

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// WireGuardConfigParser parses WireGuard .conf files
type WireGuardConfigParser struct{}

// ParsedConfig represents a parsed WireGuard configuration
type ParsedConfig struct {
	InterfaceSection *InterfaceConfig
	Peers            []PeerConfig
}

// InterfaceConfig represents the [Interface] section
type InterfaceConfig struct {
	PrivateKey  string
	Address     []string
	DNS         []string
	MTU         int
	ListenPort  int
	PostUp      []string
	PostDown    []string
	PreUp       []string
	PreDown     []string
	Table       string
	SaveConfig  bool
}

// PeerConfig represents a [Peer] section
type PeerConfig struct {
	PublicKey           string
	PresharedKey        string
	Endpoint            string
	AllowedIPs          []string
	PersistentKeepalive int
}

// NewWireGuardConfigParser creates a new parser instance
func NewWireGuardConfigParser() *WireGuardConfigParser {
	return &WireGuardConfigParser{}
}

// Parse parses a WireGuard configuration file content
func (p *WireGuardConfigParser) Parse(configContent string) (*ParsedConfig, error) {
	if configContent == "" {
		return nil, fmt.Errorf("config content is empty")
	}

	result := &ParsedConfig{
		Peers: []PeerConfig{},
	}

	var currentSection string
	var currentPeer *PeerConfig

	scanner := bufio.NewScanner(strings.NewReader(configContent))
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		// Check for section headers
		if line == "[Interface]" {
			currentSection = "interface"
			result.InterfaceSection = &InterfaceConfig{
				PostUp:   []string{},
				PostDown: []string{},
				PreUp:    []string{},
				PreDown:  []string{},
			}
			continue
		}

		if line == "[Peer]" {
			currentSection = "peer"
			// Save previous peer if exists
			if currentPeer != nil {
				result.Peers = append(result.Peers, *currentPeer)
			}
			currentPeer = &PeerConfig{}
			continue
		}

		// Parse key-value pairs
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("line %d: invalid format (expected key = value)", lineNumber)
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Parse based on current section
		switch currentSection {
		case "interface":
			if err := p.parseInterfaceField(result.InterfaceSection, key, value); err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNumber, err)
			}
		case "peer":
			if err := p.parsePeerField(currentPeer, key, value); err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNumber, err)
			}
		default:
			return nil, fmt.Errorf("line %d: no section defined", lineNumber)
		}
	}

	// Add last peer if exists
	if currentPeer != nil && currentPeer.PublicKey != "" {
		result.Peers = append(result.Peers, *currentPeer)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error: %w", err)
	}

	// Validate parsed config
	if err := p.validate(result); err != nil {
		return nil, err
	}

	return result, nil
}

// parseInterfaceField parses a field in the [Interface] section
func (p *WireGuardConfigParser) parseInterfaceField(
	iface *InterfaceConfig,
	key, value string,
) error {
	switch key {
	case "PrivateKey":
		iface.PrivateKey = value
	case "Address":
		iface.Address = p.splitCommaList(value)
	case "DNS":
		iface.DNS = p.splitCommaList(value)
	case "MTU":
		mtu, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid MTU value: %w", err)
		}
		iface.MTU = mtu
	case "ListenPort":
		port, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid ListenPort value: %w", err)
		}
		iface.ListenPort = port
	case "PostUp":
		iface.PostUp = append(iface.PostUp, value)
	case "PostDown":
		iface.PostDown = append(iface.PostDown, value)
	case "PreUp":
		iface.PreUp = append(iface.PreUp, value)
	case "PreDown":
		iface.PreDown = append(iface.PreDown, value)
	case "Table":
		iface.Table = value
	case "SaveConfig":
		iface.SaveConfig = strings.ToLower(value) == "true"
	default:
		// Ignore unknown fields
	}
	return nil
}

// parsePeerField parses a field in the [Peer] section
func (p *WireGuardConfigParser) parsePeerField(
	peer *PeerConfig,
	key, value string,
) error {
	switch key {
	case "PublicKey":
		peer.PublicKey = value
	case "PresharedKey":
		peer.PresharedKey = value
	case "Endpoint":
		peer.Endpoint = value
	case "AllowedIPs":
		peer.AllowedIPs = p.splitCommaList(value)
	case "PersistentKeepalive":
		keepalive, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid PersistentKeepalive value: %w", err)
		}
		peer.PersistentKeepalive = keepalive
	default:
		// Ignore unknown fields
	}
	return nil
}

// splitCommaList splits a comma-separated list and trims whitespace
func (p *WireGuardConfigParser) splitCommaList(value string) []string {
	result := []string{}
	parts := strings.Split(value, ",")
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// validate performs validation of the parsed configuration
func (p *WireGuardConfigParser) validate(config *ParsedConfig) error {
	if config.InterfaceSection == nil {
		return fmt.Errorf("missing [Interface] section")
	}

	// For overlay provider import, PrivateKey is optional (will be generated)
	// But for full interface import, at least one peer is required

	if len(config.Peers) == 0 {
		return fmt.Errorf("at least one [Peer] section is required")
	}

	// Validate each peer
	for i, peer := range config.Peers {
		if peer.PublicKey == "" {
			return fmt.Errorf("peer %d: missing PublicKey", i+1)
		}
		if peer.Endpoint == "" {
			return fmt.Errorf("peer %d: missing Endpoint", i+1)
		}
	}

	return nil
}

// GetFirstPeer returns the first peer configuration (useful for overlay provider import)
func (pc *ParsedConfig) GetFirstPeer() *PeerConfig {
	if len(pc.Peers) > 0 {
		return &pc.Peers[0]
	}
	return nil
}

// HasMultiplePeers checks if config has multiple peers
func (pc *ParsedConfig) HasMultiplePeers() bool {
	return len(pc.Peers) > 1
}

// GetAllowedIPsString returns AllowedIPs as comma-separated string
func (peer *PeerConfig) GetAllowedIPsString() string {
	if len(peer.AllowedIPs) == 0 {
		return "0.0.0.0/0, ::/0"
	}
	return strings.Join(peer.AllowedIPs, ", ")
}
