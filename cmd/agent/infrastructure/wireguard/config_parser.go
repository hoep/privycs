package wireguard

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
)

// WireGuardConfig represents parsed WireGuard configuration
type WireGuardConfig struct {
	Interface InterfaceSection
	Peers     []PeerSection
}

// InterfaceSection represents [Interface] section
type InterfaceSection struct {
	ListenPort int
	Address    []string
	DNS        []string
	PostUp     []string
	PostDown   []string
	PrivateKey string
}

// PeerSection represents [Peer] section
type PeerSection struct {
	PublicKey  string
	AllowedIPs []string
	Endpoint   string
}

// NATDetection represents NAT configuration analysis
type NATDetection struct {
	HasIPv4NAT bool
	HasIPv6NAT bool
	NATType    string // "none", "ipv4", "ipv6", "both"
}

// ParseWireGuardConfig parses a WireGuard configuration file using sudo
func ParseWireGuardConfig(configPath string) (*WireGuardConfig, error) {
	// Use sudo cat to read the file since WireGuard configs are root-only
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("sudo", "cat", configPath)
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	reader := strings.NewReader(string(output))

	config := &WireGuardConfig{
		Interface: InterfaceSection{},
		Peers:     []PeerSection{},
	}

	var currentSection string
	var currentPeer *PeerSection

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Section headers
		if line == "[Interface]" {
			currentSection = "interface"
			continue
		}
		if line == "[Peer]" {
			currentSection = "peer"
			currentPeer = &PeerSection{}
			config.Peers = append(config.Peers, *currentPeer)
			continue
		}

		// Parse key-value pairs
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if currentSection == "interface" {
			switch key {
			case "ListenPort":
				// Parse listen port (ignore errors, keep as 0)
				var port int
				_, _ = fmt.Sscanf(value, "%d", &port)
				config.Interface.ListenPort = port
			case "Address":
				config.Interface.Address = append(config.Interface.Address, value)
			case "DNS":
				config.Interface.DNS = append(config.Interface.DNS, value)
			case "PostUp":
				config.Interface.PostUp = append(config.Interface.PostUp, value)
			case "PostDown":
				config.Interface.PostDown = append(config.Interface.PostDown, value)
			case "PrivateKey":
				config.Interface.PrivateKey = value
			}
		} else if currentSection == "peer" && len(config.Peers) > 0 {
			idx := len(config.Peers) - 1
			switch key {
			case "PublicKey":
				config.Peers[idx].PublicKey = value
			case "AllowedIPs":
				config.Peers[idx].AllowedIPs = append(config.Peers[idx].AllowedIPs, value)
			case "Endpoint":
				config.Peers[idx].Endpoint = value
			}
		}
	}

	return config, scanner.Err()
}

// DetectNAT analyzes PostUp rules to detect NAT configuration
func DetectNAT(postUpRules []string) NATDetection {
	nat := NATDetection{
		HasIPv4NAT: false,
		HasIPv6NAT: false,
		NATType:    "none",
	}

	for _, rule := range postUpRules {
		// Check for IPv4 NAT/MASQUERADE
		if strings.Contains(rule, "iptables") && strings.Contains(rule, "-t nat") &&
			(strings.Contains(rule, "MASQUERADE") || strings.Contains(rule, "SNAT")) {
			nat.HasIPv4NAT = true
		}

		// Check for IPv6 NAT/MASQUERADE
		if strings.Contains(rule, "ip6tables") && strings.Contains(rule, "-t nat") &&
			(strings.Contains(rule, "MASQUERADE") || strings.Contains(rule, "SNAT")) {
			nat.HasIPv6NAT = true
		}
	}

	if nat.HasIPv4NAT && nat.HasIPv6NAT {
		nat.NATType = "both"
	} else if nat.HasIPv4NAT {
		nat.NATType = "ipv4"
	} else if nat.HasIPv6NAT {
		nat.NATType = "ipv6"
	}

	return nat
}

// DetectMode determines interface mode based on ListenPort and peer endpoints
func DetectMode(config *WireGuardConfig) string {
	hasListenPort := config.Interface.ListenPort > 0
	hasEndpoints := false

	for _, peer := range config.Peers {
		if peer.Endpoint != "" {
			hasEndpoints = true
			break
		}
	}

	if hasListenPort && hasEndpoints {
		return "hybrid" // Both listens and connects
	} else if hasListenPort && !hasEndpoints {
		return "server" // Only listens
	} else if !hasListenPort && hasEndpoints {
		return "client" // Only connects
	}

	return "server" // Default fallback
}

// DetectRole determines interface role based on NAT and peer patterns
func DetectRole(config *WireGuardConfig, nat NATDetection) string {
	hasNAT := nat.HasIPv4NAT || nat.HasIPv6NAT

	// Analyze peer AllowedIPs patterns
	allSingleHosts := true
	hasNetworks := false
	hasEndpoints := false

	for _, peer := range config.Peers {
		if peer.Endpoint != "" {
			hasEndpoints = true
		}

		for _, allowedIP := range peer.AllowedIPs {
			// Check if it's a single host (/32 or /128)
			isSingleHost := strings.Contains(allowedIP, "/32") || strings.Contains(allowedIP, "/128")
			if !isSingleHost {
				allSingleHosts = false
			}

			// Check if it's a network (/24, /16, /8, /64)
			isNetwork := strings.Contains(allowedIP, "/24") || strings.Contains(allowedIP, "/16") ||
				strings.Contains(allowedIP, "/8") || strings.Contains(allowedIP, "/64")
			if isNetwork {
				hasNetworks = true
			}
		}
	}

	// Decision logic for role detection
	if hasNAT && allSingleHosts && !hasEndpoints {
		// Classic VPN server with NAT: individual clients, no site-to-site
		return "server"
	} else if !hasNAT && hasNetworks && hasEndpoints {
		// Site-to-site routing: networks, endpoints, no NAT
		return "routing"
	} else if hasNAT && hasNetworks {
		// Mixed: site-to-site with NAT (usually IPv6 only for specific use cases)
		if nat.HasIPv4NAT {
			// IPv4 NAT suggests server role
			return "server"
		}
		// IPv6 only NAT for site-to-site is more routing-like
		return "routing"
	} else if hasEndpoints && !hasNAT {
		// Mesh/overlay: connects to peers, no NAT
		return "overlay"
	}

	// Default fallback based on NAT
	if hasNAT {
		return "server"
	}
	return "routing"
}

// DetectRoleAndMode analyzes a WireGuard config and returns detected role and mode
func DetectRoleAndMode(configPath string) (role string, mode string, err error) {
	config, err := ParseWireGuardConfig(configPath)
	if err != nil {
		return "", "", err
	}

	nat := DetectNAT(config.Interface.PostUp)
	mode = DetectMode(config)
	role = DetectRole(config, nat)

	return role, mode, nil
}
