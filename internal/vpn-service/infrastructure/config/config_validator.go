package config

import (
	"fmt"
	"net"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// ConfigValidator validates peer configurations
type ConfigValidator struct{}

// NewConfigValidator creates a new config validator
func NewConfigValidator() *ConfigValidator {
	return &ConfigValidator{}
}

// ValidatePeerConfig validates a peer configuration
func (v *ConfigValidator) ValidatePeerConfig(peer *entities.Peer) error {
	if peer.ID == "" {
		return fmt.Errorf("peer ID is required")
	}

	if peer.Name == "" {
		return fmt.Errorf("peer name is required")
	}

	if peer.PublicKey == "" {
		return fmt.Errorf("peer public key is required")
	}

	if len(peer.PublicKey) != 44 { // Base64 encoded 32-byte key
		return fmt.Errorf("invalid public key length")
	}

	if len(peer.AllowedIPs) == 0 {
		return fmt.Errorf("peer must have at least one allowed IP")
	}

	for i, allowedIP := range peer.AllowedIPs {
		if allowedIP.IP == nil {
			return fmt.Errorf("allowed IP %d is invalid", i)
		}
	}

	if peer.Endpoint != nil {
		if peer.Endpoint.IP == nil {
			return fmt.Errorf("endpoint IP is invalid")
		}
		if peer.Endpoint.Port <= 0 || peer.Endpoint.Port > 65535 {
			return fmt.Errorf("endpoint port must be between 1 and 65535")
		}
	}

	return nil
}

// ValidateWireGuardConfig validates a WireGuard configuration
func (v *ConfigValidator) ValidateWireGuardConfig(config *WireGuardConfig) error {
	if config.Interface.PrivateKey == "" {
		return fmt.Errorf("interface private key is required")
	}

	if len(config.Interface.Address) == 0 {
		return fmt.Errorf("interface must have at least one address")
	}

	for i, addr := range config.Interface.Address {
		_, _, err := net.ParseCIDR(addr)
		if err != nil {
			return fmt.Errorf("invalid interface address %d: %w", i, err)
		}
	}

	for i, peer := range config.Peers {
		if peer.PublicKey == "" {
			return fmt.Errorf("peer %d public key is required", i)
		}

		if len(peer.AllowedIPs) == 0 {
			return fmt.Errorf("peer %d must have at least one allowed IP", i)
		}

		for j, allowedIP := range peer.AllowedIPs {
			_, _, err := net.ParseCIDR(allowedIP)
			if err != nil {
				return fmt.Errorf("invalid allowed IP %d for peer %d: %w", j, i, err)
			}
		}
	}

	return nil
}

// ValidateOpenVPNConfig validates an OpenVPN configuration
func (v *ConfigValidator) ValidateOpenVPNConfig(config *OpenVPNConfig) error {
	if config.Directives == nil {
		return fmt.Errorf("configuration directives are required")
	}

	// Check for required directives
	requiredDirectives := []string{"dev", "proto"}
	for _, directive := range requiredDirectives {
		if _, exists := config.Directives[directive]; !exists {
			return fmt.Errorf("required directive '%s' is missing", directive)
		}
	}

	// Validate device type
	if devs, exists := config.Directives["dev"]; exists && len(devs) > 0 {
		dev := devs[0]
		if dev != "tun" && dev != "tap" {
			return fmt.Errorf("invalid device type: %s", dev)
		}
	}

	// Validate protocol
	if protos, exists := config.Directives["proto"]; exists && len(protos) > 0 {
		proto := protos[0]
		if proto != "udp" && proto != "tcp" && proto != "tcp-client" && proto != "tcp-server" {
			return fmt.Errorf("invalid protocol: %s", proto)
		}
	}

	return nil
}
