package vpn

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/hoep/privycs/pkg/security"
)

// agentConfigDir returns the product config directory, env-overridable via
// PRIVYCS_CONFIG_DIR (default /etc/privycs) -- the same convention the agent's
// main package uses. Config files are resolved against this fixed, absolute
// base rather than cwd-relative paths: a systemd service has no dependable cwd,
// and security.ValidatePath rejects non-absolute paths (which silently defeated
// the previous relative-path lookups and forced the emergency fallback).
func agentConfigDir() string {
	if d := os.Getenv("PRIVYCS_CONFIG_DIR"); d != "" {
		return d
	}
	return "/etc/privycs"
}

// NetworkConstants represents network configuration structure
type NetworkConstants struct {
	LatencyGateways []string `json:"latency_gateways"`
}

// loadNetworkConstants loads network constants from configuration file
func loadNetworkConstants() ([]string, error) {
	path := filepath.Join(agentConfigDir(), "network-constants.json")
	if verr := security.ValidatePath(path); verr != nil {
		// Base path is not absolute/safe -> fall back rather than read.
		return loadFallbackGateways(), nil
	}

	data, err := os.ReadFile(path) // #nosec G304 -- fixed install path under PRIVYCS_CONFIG_DIR, validated above
	if err != nil {
		// No config file present -> fallback gateways from fallback_targets.json.
		return loadFallbackGateways(), nil
	}

	var networkConstants NetworkConstants
	if err := json.Unmarshal(data, &networkConstants); err != nil {
		// Unparseable config -> fallback gateways.
		return loadFallbackGateways(), nil
	}

	if len(networkConstants.LatencyGateways) == 0 {
		// Configured but empty -> fallback gateways.
		return loadFallbackGateways(), nil
	}

	return networkConstants.LatencyGateways, nil
}

// loadFallbackGateways loads fallback gateways from fallback_targets.json
func loadFallbackGateways() []string {
	path := filepath.Join(agentConfigDir(), "fallback_targets.json")
	if verr := security.ValidatePath(path); verr == nil {
		data, err := os.ReadFile(path) // #nosec G304 -- fixed install path under PRIVYCS_CONFIG_DIR, validated above
		if err == nil {
			var fallbackTargets FallbackTargets
			if uerr := json.Unmarshal(data, &fallbackTargets); uerr == nil && len(fallbackTargets.LatencyGateways) > 0 {
				return fallbackTargets.LatencyGateways
			}
		}
	}

	// Emergency fallback when no configuration file is present: public DNS,
	// which is universally reachable and adequate for latency probing.
	return []string{"8.8.8.8", "1.1.1.1"}
}
