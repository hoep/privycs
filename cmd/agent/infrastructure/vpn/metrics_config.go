package vpn

import (
	"encoding/json"
	"io/ioutil"
	"os"

	"github.com/hoep/privycs/pkg/security"
)

// NetworkConstants represents network configuration structure
type NetworkConstants struct {
	LatencyGateways []string `json:"latency_gateways"`
}

// loadNetworkConstants loads network constants from configuration file
func loadNetworkConstants() ([]string, error) {
	configPaths := []string{
		"../../../config/network-constants.json",
		"../../config/network-constants.json",
		"../config/network-constants.json",
		"config/network-constants.json",
	}

	var data []byte
	var err error

	for _, path := range configPaths {
		if _, statErr := os.Stat(path); statErr == nil {
			// Validate path to prevent directory traversal
			if verr := security.ValidatePath(path); verr != nil {
				continue // Skip invalid paths
			}

			data, err = ioutil.ReadFile(path) // #nosec G304 -- path validated by security.ValidatePath above
			if err == nil {
				break
			}
		}
	}

	if err != nil {
		// Load fallback gateways from fallback_targets.json
		return loadFallbackGateways(), nil
	}

	var networkConstants NetworkConstants
	if err := json.Unmarshal(data, &networkConstants); err != nil {
		// Load fallback gateways from fallback_targets.json
		return loadFallbackGateways(), nil
	}

	if len(networkConstants.LatencyGateways) == 0 {
		// Load fallback gateways from fallback_targets.json
		return loadFallbackGateways(), nil
	}

	return networkConstants.LatencyGateways, nil
}

// loadFallbackGateways loads fallback gateways from fallback_targets.json
func loadFallbackGateways() []string {
	fallbackPaths := []string{
		"../../../config/fallback_targets.json",
		"../../config/fallback_targets.json",
		"../config/fallback_targets.json",
		"config/fallback_targets.json",
	}

	for _, path := range fallbackPaths {
		if _, statErr := os.Stat(path); statErr == nil {
			// Validate path to prevent directory traversal
			if verr := security.ValidatePath(path); verr != nil {
				continue // Skip invalid paths
			}

			// #nosec G304 -- Path validated by security.ValidatePath above
			if data, err := ioutil.ReadFile(path); err == nil {
				var fallbackTargets FallbackTargets
				if err := json.Unmarshal(data, &fallbackTargets); err == nil && len(fallbackTargets.LatencyGateways) > 0 {
					return fallbackTargets.LatencyGateways
				}
			}
		}
	}

	// Final fallback - should never reach here in a properly configured system
	// log.Printf("WARNING: No configuration files found, using emergency fallback")
	return []string{"8.8.8.8", "1.1.1.1"} // Public DNS as emergency fallback
}
