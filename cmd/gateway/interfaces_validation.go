package main

import (
	"fmt"
	"net/http"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// validateRoleModeCombination validates the interface role and mode combination
// Returns error message if validation fails, empty string if valid
func validateRoleModeCombination(req InterfaceCreateRequest) (int, string) {
	// If both Role and Mode are provided, validate the combination
	if req.InterfaceRole != "" && req.InterfaceMode != "" {
		// Validate Role
		role := entities.InterfaceRole(req.InterfaceRole)
		if err := entities.ValidateInterfaceRole(role); err != nil {
			return http.StatusBadRequest, fmt.Sprintf("invalid interface_role: %s (must be: server, routing, overlay, overlay_providers, overlay_clients)", req.InterfaceRole)
		}

		// Validate Mode
		mode := entities.InterfaceMode(req.InterfaceMode)
		if err := entities.ValidateInterfaceMode(mode); err != nil {
			return http.StatusBadRequest, fmt.Sprintf("invalid interface_mode: %s (must be: server, client, hybrid)", req.InterfaceMode)
		}

		// Validate Role×Mode combination
		hasEndpoints := false
		for _, peer := range req.Peers {
			if peer.Endpoint != "" {
				hasEndpoints = true
				break
			}
		}

		err := entities.ValidateRoleModeCombination(role, mode, req.ListenPort, hasEndpoints)
		if err != nil {
			return http.StatusBadRequest, fmt.Sprintf("invalid role+mode combination: %s", err.Error())
		}
	} else if req.InterfaceRole != "" || req.InterfaceMode != "" {
		// If only one is provided, that's invalid
		return http.StatusBadRequest, "both interface_role and interface_mode must be provided together, or neither"
	}

	// If neither Role nor Mode provided, use legacy InterfaceType (backward compatibility)
	if req.InterfaceRole == "" && req.InterfaceMode == "" {
		// Legacy validation: ensure InterfaceType is valid
		validTypes := []string{"server", "client", "routing"}
		isValid := false
		for _, t := range validTypes {
			if req.InterfaceType == t {
				isValid = true
				break
			}
		}
		if !isValid {
			return http.StatusBadRequest, fmt.Sprintf("invalid interface_type: %s (must be: server, client, routing)", req.InterfaceType)
		}
	}

	return 0, ""
}

// detectInterfaceMode automatically detects the interface mode based on configuration
func detectInterfaceMode(listenPort int, hasEndpoints bool) string {
	mode := entities.DetectInterfaceMode(listenPort, hasEndpoints)
	return string(mode)
}

// getRoleModeDisplayName returns user-friendly display name for Role+Mode combination
func getRoleModeDisplayName(role, mode string) string {
	r := entities.InterfaceRole(role)
	m := entities.InterfaceMode(mode)
	return entities.GetRoleModeDisplayName(r, m)
}

// getRoleModeDescription returns detailed description for Role+Mode combination
func getRoleModeDescription(role, mode string) string {
	r := entities.InterfaceRole(role)
	m := entities.InterfaceMode(mode)
	return entities.GetRoleModeDescription(r, m)
}

// requiresNATForRoleMode checks if NAT is required for the given Role+Mode combination
func requiresNATForRoleMode(role, mode string) bool {
	r := entities.InterfaceRole(role)
	m := entities.InterfaceMode(mode)
	return entities.RequiresNATForRoleMode(r, m)
}

// RoleModeCombination represents a valid Role×Mode combination with metadata
type RoleModeCombination struct {
	Role               string `json:"role"`
	Mode               string `json:"mode"`
	DisplayName        string `json:"display_name"`
	Description        string `json:"description"`
	RequiresNAT        bool   `json:"requires_nat"`
	RequiresListenPort bool   `json:"requires_listen_port"`
	RequiresEndpoints  bool   `json:"requires_endpoints"`
	UseCase            string `json:"use_case"`
}

// getAllRoleModeCombinations returns all valid Role×Mode combinations with metadata
func getAllRoleModeCombinations() []RoleModeCombination {
	roles := []entities.InterfaceRole{
		entities.InterfaceRoleServer,
		entities.InterfaceRoleRouting,
		entities.InterfaceRoleOverlay,
	}

	modes := []entities.InterfaceMode{
		entities.InterfaceModeServer,
		entities.InterfaceModeClient,
		entities.InterfaceModeHybrid,
	}

	useCases := map[string]map[string]string{
		"server": {
			"server": "VPN Server with NAT - Remote access VPN endpoint",
			"client": "VPN Client with NAT - Connect to remote VPN server",
			"hybrid": "Cascaded VPN with NAT - Server + Client hybrid",
		},
		"routing": {
			"server": "Site Hub - Site-to-site VPN hub without NAT",
			"client": "Site Spoke - Site-to-site VPN spoke without NAT",
			"hybrid": "Site Mesh (Router1) - Mesh routing node without NAT",
		},
		"overlay": {
			"server": "Chain Entry - VPN chain entry point without NAT",
			"client": "Chain Exit - VPN chain exit point with NAT",
			"hybrid": "Chain Bridge - VPN chain bridge without NAT",
		},
	}

	combinations := []RoleModeCombination{}

	for _, role := range roles {
		for _, mode := range modes {
			// Determine listen port and endpoints requirements based on mode
			requiresListenPort := mode == entities.InterfaceModeServer || mode == entities.InterfaceModeHybrid
			requiresEndpoints := mode == entities.InterfaceModeClient || mode == entities.InterfaceModeHybrid

			combo := RoleModeCombination{
				Role:               string(role),
				Mode:               string(mode),
				DisplayName:        entities.GetRoleModeDisplayName(role, mode),
				Description:        entities.GetRoleModeDescription(role, mode),
				RequiresNAT:        entities.RequiresNATForRoleMode(role, mode),
				RequiresListenPort: requiresListenPort,
				RequiresEndpoints:  requiresEndpoints,
				UseCase:            useCases[string(role)][string(mode)],
			}

			combinations = append(combinations, combo)
		}
	}

	return combinations
}
