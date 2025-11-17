package config

import (
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
)

// Validator provides configuration validation functions
type Validator struct{}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateWireGuardKey validates a WireGuard base64 key (44 characters)
func (v *Validator) ValidateWireGuardKey(key string) error {
	if key == "" {
		return fmt.Errorf("key is empty")
	}

	if len(key) != 44 {
		return fmt.Errorf("invalid key length: expected 44, got %d", len(key))
	}

	// WireGuard keys are base64 encoded and end with = or ==
	keyPattern := regexp.MustCompile(`^[A-Za-z0-9+/]{42}[AEIMQUYcgkosw048]==$`)
	if !keyPattern.MatchString(key) {
		return fmt.Errorf("invalid base64 key format")
	}

	return nil
}

// ValidateEndpoint validates a WireGuard endpoint (hostname:port or IP:port)
func (v *Validator) ValidateEndpoint(endpoint string) error {
	if endpoint == "" {
		return fmt.Errorf("endpoint is empty")
	}

	parts := strings.Split(endpoint, ":")
	if len(parts) != 2 {
		return fmt.Errorf("invalid endpoint format (expected host:port)")
	}

	host := parts[0]
	portStr := parts[1]

	// Validate port
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return fmt.Errorf("invalid port: %w", err)
	}
	if port < 1 || port > 65535 {
		return fmt.Errorf("port out of range: %d (expected 1-65535)", port)
	}

	// Validate host (can be IP or hostname)
	if err := v.validateHost(host); err != nil {
		return fmt.Errorf("invalid host: %w", err)
	}

	return nil
}

// validateHost validates an IP address or hostname
func (v *Validator) validateHost(host string) error {
	// Try parsing as IP first
	if ip := net.ParseIP(host); ip != nil {
		return nil
	}

	// Validate as hostname
	hostnamePattern := regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)
	if !hostnamePattern.MatchString(host) {
		return fmt.Errorf("invalid hostname format")
	}

	return nil
}

// ValidateIPAddress validates an IP address with optional CIDR notation
func (v *Validator) ValidateIPAddress(ipAddr string) error {
	if ipAddr == "" {
		return fmt.Errorf("IP address is empty")
	}

	// Check if CIDR notation
	if strings.Contains(ipAddr, "/") {
		_, _, err := net.ParseCIDR(ipAddr)
		if err != nil {
			return fmt.Errorf("invalid CIDR notation: %w", err)
		}
		return nil
	}

	// Plain IP address
	if ip := net.ParseIP(ipAddr); ip == nil {
		return fmt.Errorf("invalid IP address")
	}

	return nil
}

// ValidateAllowedIPs validates a list of AllowedIPs
func (v *Validator) ValidateAllowedIPs(allowedIPs []string) error {
	if len(allowedIPs) == 0 {
		return fmt.Errorf("allowedIPs list is empty")
	}

	for i, ip := range allowedIPs {
		if err := v.ValidateIPAddress(ip); err != nil {
			return fmt.Errorf("allowedIPs[%d]: %w", i, err)
		}
	}

	return nil
}

// ValidatePersistentKeepalive validates keepalive interval
func (v *Validator) ValidatePersistentKeepalive(keepalive int) error {
	if keepalive < 0 || keepalive > 65535 {
		return fmt.Errorf("keepalive out of range: %d (expected 0-65535)", keepalive)
	}
	return nil
}

// ValidateListenPort validates a listening port number
func (v *Validator) ValidateListenPort(port int) error {
	if port < 0 || port > 65535 {
		return fmt.Errorf("port out of range: %d (expected 0-65535)", port)
	}
	return nil
}

// ValidateMTU validates MTU value
func (v *Validator) ValidateMTU(mtu int) error {
	if mtu < 576 || mtu > 9000 {
		return fmt.Errorf("MTU out of range: %d (expected 576-9000)", mtu)
	}
	return nil
}

// ValidatePeerConfig validates a complete peer configuration
func (v *Validator) ValidatePeerConfig(peer *PeerConfig) error {
	if peer == nil {
		return fmt.Errorf("peer config is nil")
	}

	if err := v.ValidateWireGuardKey(peer.PublicKey); err != nil {
		return fmt.Errorf("PublicKey: %w", err)
	}

	if peer.PresharedKey != "" {
		if err := v.ValidateWireGuardKey(peer.PresharedKey); err != nil {
			return fmt.Errorf("PresharedKey: %w", err)
		}
	}

	if err := v.ValidateEndpoint(peer.Endpoint); err != nil {
		return fmt.Errorf("Endpoint: %w", err)
	}

	if len(peer.AllowedIPs) > 0 {
		if err := v.ValidateAllowedIPs(peer.AllowedIPs); err != nil {
			return fmt.Errorf("AllowedIPs: %w", err)
		}
	}

	if peer.PersistentKeepalive != 0 {
		if err := v.ValidatePersistentKeepalive(peer.PersistentKeepalive); err != nil {
			return err
		}
	}

	return nil
}

// ValidateInterfaceConfig validates a complete interface configuration
func (v *Validator) ValidateInterfaceConfig(iface *InterfaceConfig) error {
	if iface == nil {
		return fmt.Errorf("interface config is nil")
	}

	// PrivateKey is optional for overlay provider imports
	if iface.PrivateKey != "" {
		if err := v.ValidateWireGuardKey(iface.PrivateKey); err != nil {
			return fmt.Errorf("PrivateKey: %w", err)
		}
	}

	if len(iface.Address) > 0 {
		for i, addr := range iface.Address {
			if err := v.ValidateIPAddress(addr); err != nil {
				return fmt.Errorf("Address[%d]: %w", i, err)
			}
		}
	}

	if iface.MTU != 0 {
		if err := v.ValidateMTU(iface.MTU); err != nil {
			return err
		}
	}

	if iface.ListenPort != 0 {
		if err := v.ValidateListenPort(iface.ListenPort); err != nil {
			return err
		}
	}

	return nil
}
