package main

import (
	"regexp"
	"strings"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// NATDetection represents detected NAT configuration from PostUp commands
type NATDetection struct {
	HasIPv4NAT        bool
	HasIPv6NAT        bool
	ExternalInterface string
	IPv4NATRules      []string
	IPv6NATRules      []string
}

// InterfaceUpdateRequest represents request to update an interface
type InterfaceUpdateRequest struct {
	ListenPort *int              `json:"listen_port,omitempty"`
	Address    []string          `json:"address,omitempty"`
	DNS        []string          `json:"dns,omitempty"`
	MTU        *int              `json:"mtu,omitempty"`
	NATConfig  *NATConfigRequest `json:"nat_config,omitempty"`
}

// NATPreservationService handles NAT configuration detection and preservation
type NATPreservationService struct {
	ipv4NATRegex   *regexp.Regexp
	ipv6NATRegex   *regexp.Regexp
	interfaceRegex *regexp.Regexp
}

// NewNATPreservationService creates a new NAT preservation service
func NewNATPreservationService() *NATPreservationService {
	return &NATPreservationService{
		// Match: iptables -t nat ... -o <interface> -j MASQUERADE
		// Match: iptables -t nat ... -j SNAT --to-source ...
		ipv4NATRegex: regexp.MustCompile(`iptables\s+-t\s+nat.*(?:MASQUERADE|SNAT)`),

		// Match: ip6tables -t nat ... -o <interface> -j MASQUERADE
		// Match: ip6tables -t nat ... -j SNAT --to-source ...
		ipv6NATRegex: regexp.MustCompile(`ip6tables\s+-t\s+nat.*(?:MASQUERADE|SNAT)`),

		// Extract interface from: -o <interface>
		interfaceRegex: regexp.MustCompile(`-o\s+(\S+)`),
	}
}

// DetectNATFromPostUp analyzes PostUp commands and detects NAT configuration
//
// This function parses iptables/ip6tables commands to determine:
// - Whether IPv4 NAT is configured (iptables -t nat ... MASQUERADE/SNAT)
// - Whether IPv6 NAT is configured (ip6tables -t nat ... MASQUERADE/SNAT)
// - Which external interface is used for NAT (-o <interface>)
//
// Parameters:
//   - postUpCommands: List of PostUp commands from interface configuration
//
// Returns:
//   - *NATDetection: Detected NAT configuration details
//
// Example:
//
//	PostUp = [
//	  "iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
//	  "ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j MASQUERADE"
//	]
//	Returns: NATDetection{HasIPv4NAT: true, HasIPv6NAT: true, ExternalInterface: "eth0"}
func (s *NATPreservationService) DetectNATFromPostUp(postUpCommands []string) *NATDetection {
	detection := &NATDetection{
		IPv4NATRules: []string{},
		IPv6NATRules: []string{},
	}

	for _, cmd := range postUpCommands {
		cmd = strings.TrimSpace(cmd)
		if cmd == "" {
			continue
		}

		// Check for IPv4 NAT
		if s.ipv4NATRegex.MatchString(cmd) {
			detection.HasIPv4NAT = true
			detection.IPv4NATRules = append(detection.IPv4NATRules, cmd)

			// Extract external interface if not already set
			if detection.ExternalInterface == "" {
				if matches := s.interfaceRegex.FindStringSubmatch(cmd); len(matches) > 1 {
					detection.ExternalInterface = matches[1]
				}
			}
		}

		// Check for IPv6 NAT
		if s.ipv6NATRegex.MatchString(cmd) {
			detection.HasIPv6NAT = true
			detection.IPv6NATRules = append(detection.IPv6NATRules, cmd)

			// Extract external interface if not already set
			if detection.ExternalInterface == "" {
				if matches := s.interfaceRegex.FindStringSubmatch(cmd); len(matches) > 1 {
					detection.ExternalInterface = matches[1]
				}
			}
		}
	}

	return detection
}

// PreserveNATConfig preserves NAT configuration during interface updates
//
// This function implements the following logic:
// 1. If updateRequest contains explicit NAT config → Use it (user override)
// 2. Otherwise → Detect NAT from existing PostUp commands and preserve it
// 3. If no NAT config exists → Create from detection
//
// This ensures IPv6 NAT configuration is not lost when users update
// other interface properties (e.g., listen port, DNS servers).
//
// Parameters:
//   - existingPostUp: Current PostUp commands from database
//   - updateRequest: API request with potential NAT configuration override
//
// Returns:
//   - *NATConfigRequest: Preserved or explicit NAT configuration
func (s *NATPreservationService) PreserveNATConfig(
	existingPostUp []string,
	updateRequest *InterfaceUpdateRequest,
) *NATConfigRequest {
	// If user explicitly provides NAT config, use it (user override)
	if updateRequest != nil && updateRequest.NATConfig != nil {
		return updateRequest.NATConfig
	}

	// Detect NAT from existing PostUp commands
	detection := s.DetectNATFromPostUp(existingPostUp)

	// If no NAT detected, return nil (no preservation needed)
	if !detection.HasIPv4NAT && !detection.HasIPv6NAT {
		return nil
	}

	// Create preserved NAT config from detection
	preservedConfig := &NATConfigRequest{
		EnableIPv4NAT:     detection.HasIPv4NAT,
		EnableIPv6NAT:     detection.HasIPv6NAT,
		ExternalInterface: detection.ExternalInterface,
	}

	return preservedConfig
}

// UpdateNATConfigFromDetection updates NATConfig entity with detected values
//
// This helper function applies detected NAT configuration to an existing
// or new NATConfig struct, ensuring proper initialization.
//
// Parameters:
//   - natConfig: Existing NATConfig (can be nil)
//   - detection: Detected NAT configuration
//
// Returns:
//   - *entities.NATConfig: Updated NAT configuration
func (s *NATPreservationService) UpdateNATConfigFromDetection(
	natConfig *entities.NATConfig,
	detection *NATDetection,
) *entities.NATConfig {
	if natConfig == nil {
		natConfig = &entities.NATConfig{}
	}

	natConfig.EnableIPv4NAT = detection.HasIPv4NAT
	natConfig.EnableIPv6NAT = detection.HasIPv6NAT

	if detection.ExternalInterface != "" {
		natConfig.ExternalInterface = detection.ExternalInterface
	}

	return natConfig
}

// GetNATDetectionResponse creates API response with detected NAT info
//
// This function is used in GET /api/v1/interfaces/{id} responses to
// show users what NAT configuration was detected from their PostUp commands.
//
// Parameters:
//   - postUpCommands: Current PostUp commands
//
// Returns:
//   - map[string]interface{}: JSON-serializable detection result
func (s *NATPreservationService) GetNATDetectionResponse(postUpCommands []string) map[string]interface{} {
	detection := s.DetectNATFromPostUp(postUpCommands)

	return map[string]interface{}{
		"hasIPv4NAT":        detection.HasIPv4NAT,
		"hasIPv6NAT":        detection.HasIPv6NAT,
		"externalInterface": detection.ExternalInterface,
		"ipv4NATRules":      detection.IPv4NATRules,
		"ipv6NATRules":      detection.IPv6NATRules,
	}
}
