package openvpn

import (
	"fmt"
	"net"
	"regexp"
)

// validateServerConfig validates a server configuration
func (sm *ServerManager) validateServerConfig(config *ServerConfig) error {
	// Validate server name
	if !isValidServerName(config.ServerName) {
		return fmt.Errorf("invalid server name: %s", config.ServerName)
	}

	// Validate port
	if config.Port < 1 || config.Port > 65535 {
		return fmt.Errorf("invalid port: %d", config.Port)
	}

	// Validate protocol
	if config.Protocol != "udp" && config.Protocol != "tcp" {
		return fmt.Errorf("invalid protocol: %s", config.Protocol)
	}

	// Validate network and netmask
	if config.Network != "" && config.Netmask != "" {
		// Convert netmask to CIDR notation for validation
		if net.ParseIP(config.Network) == nil {
			return fmt.Errorf("invalid network address: %s", config.Network)
		}
		if net.ParseIP(config.Netmask) == nil {
			return fmt.Errorf("invalid netmask: %s", config.Netmask)
		}
	}

	// Validate DNS
	if config.DNS1 != "" && net.ParseIP(config.DNS1) == nil {
		return fmt.Errorf("invalid DNS1 address: %s", config.DNS1)
	}
	if config.DNS2 != "" && net.ParseIP(config.DNS2) == nil {
		return fmt.Errorf("invalid DNS2 address: %s", config.DNS2)
	}

	return nil
}

// isValidServerName validates a server name
func isValidServerName(name string) bool {
	if len(name) == 0 || len(name) > 32 {
		return false
	}

	// Server name should contain only alphanumeric characters, hyphens, and underscores
	matched, _ := regexp.MatchString("^[a-zA-Z0-9_-]+$", name)
	return matched
}
