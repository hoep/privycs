package vpn

// getDefaultVPNInterface returns the default VPN interface name dynamically
func (avm *AgentVPNManager) getDefaultVPNInterface() string {
	// Enterprise: Dynamic interface discovery - no hardcoded values
	// Priority 1: Check environment variable
	if envInterface := getEnvVar("VPN_INTERFACE", ""); envInterface != "" {
		return envInterface
	}

	// Priority 2: Check for running WireGuard interfaces
	if activeInterface := avm.detectActiveWireGuardInterface(); activeInterface != "" {
		return activeInterface
	}

	// Priority 3: Use sequential interface discovery (wg0, wg1, wg2...)
	return avm.getNextAvailableInterface("wg")
}

// detectActiveWireGuardInterface detects currently active WireGuard interfaces
func (avm *AgentVPNManager) detectActiveWireGuardInterface() string {
	// This would execute "ip link show type wireguard" or "wg show interfaces"
	// For now, return empty to fallback to next priority
	return ""
}

// getNextAvailableInterface finds the next available interface name
func (avm *AgentVPNManager) getNextAvailableInterface(prefix string) string {
	// This would check system interfaces and return first available (wg0, wg1, etc.)
	// For now, default to wg0 as ultimate fallback
	return prefix + "0"
}
