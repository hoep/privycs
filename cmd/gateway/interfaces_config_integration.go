package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/hoep/privycs/internal/vpn-service/application/usecases"
	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/internal/vpn-service/infrastructure/config"
)

// buildWireGuardConfigWithRoleMode generates WireGuard config with automatic PostUp/PostDown based on Role+Mode
func (g *Gateway) buildWireGuardConfigWithRoleMode(req InterfaceCreateRequest) (string, error) {
	// If Role+Mode provided, use ConfigGenerator for PostUp/PostDown
	if req.InterfaceRole != "" && req.InterfaceMode != "" {
		return g.generateConfigWithGenerator(req)
	}

	// Fallback to legacy config building (backward compatibility)
	return g.buildWireGuardConfig(req), nil
}

// generateConfigWithGenerator uses InterfaceConfigGenerator for Role+Mode aware config
func (g *Gateway) generateConfigWithGenerator(req InterfaceCreateRequest) (string, error) {
	// Parse NAT config if provided
	var natConfig *entities.NATConfig
	if req.NATConfig != nil {
		natConfig = &entities.NATConfig{
			ExternalInterface: req.NATConfig.ExternalInterface,
			EnableIPv4NAT:     req.NATConfig.EnableIPv4NAT,
			EnableIPv6NAT:     req.NATConfig.EnableIPv6NAT,
		}
	} else {
		// Auto-generate NAT config based on Role+Mode
		role := entities.InterfaceRole(req.InterfaceRole)
		mode := entities.InterfaceMode(req.InterfaceMode)
		requiresNAT := entities.RequiresNATForRoleMode(role, mode)

		natConfig = &entities.NATConfig{
			ExternalInterface: "", // Auto-detect
			EnableIPv4NAT:     requiresNAT,
			EnableIPv6NAT:     false, // Default to IPv4 only
		}
	}

	// Build PreUp/PostUp/PreDown/PostDown slices if provided (override auto-generation)
	var preUp, postUp, preDown, postDown []string
	if req.PreUp != "" {
		preUp = []string{req.PreUp}
	}
	if req.PostUp != "" {
		postUp = []string{req.PostUp}
	}
	if req.PreDown != "" {
		preDown = []string{req.PreDown}
	}
	if req.PostDown != "" {
		postDown = []string{req.PostDown}
	}

	// Create VPNInterface entity from request
	// Note: Keypair is already generated in HandleCreateInterface if not provided
	vpnInterface := &entities.VPNInterface{
		ID:        "", // Will be set by database
		Name:      req.InterfaceName,
		Type:      entities.VPNTypeWireGuard,
		Role:      entities.InterfaceRole(req.InterfaceRole),
		Mode:      entities.InterfaceMode(req.InterfaceMode),
		Status:    entities.InterfaceStatusDown,
		NATConfig: natConfig,
		Config: entities.InterfaceConfig{
			PrivateKey: req.PrivateKey,
			Address:    req.Address,
			ListenPort: req.ListenPort,
			DNS:        req.DNS,
			MTU:        req.MTU,
			PreUp:      preUp,
			PostUp:     postUp,
			PreDown:    preDown,
			PostDown:   postDown,
		},
	}

	// Initialize config generator
	generator := config.NewInterfaceConfigGenerator(nil) // Uses default external interface detector

	// Generate complete interface config (includes automatic PostUp/PostDown)
	wgConfig, err := generator.GenerateInterfaceConfig(vpnInterface)
	if err != nil {
		log.Printf("ERROR: Failed to generate interface config: %v", err)
		return "", fmt.Errorf("failed to generate interface config: %w", err)
	}

	// Add peers to config with Access Control enforcement
	if len(req.Peers) > 0 {
		// Initialize AllowedIPs calculator with access control repository
		accessRepo := NewAccessControlRepository(g.dbManager.connectionPool.GetDB())
		calculator := usecases.NewAllowedIPsCalculator(accessRepo)

		for _, peer := range req.Peers {
			// Determine peer owner for access control
			// If OwnerUserID not provided, use creator's user ID (from request context)
			ownerUserID := peer.OwnerUserID
			if ownerUserID == "" {
				// TODO: Get from request context when available
				// For now, allow admins to create peers without ownership restriction
				log.Printf("WARNING: Peer %s has no OwnerUserID, skipping access control enforcement", peer.PeerName)
			}

			// Enforce Access Control if we have an owner
			enforcedAllowedIPs := peer.AllowedIPs
			if ownerUserID != "" {
				// Calculate enforced AllowedIPs based on user's permissions
				ctx := context.Background() // TODO: Pass actual request context when available
				result, err := calculator.CalculateAllowedIPsForPeer(
					ctx,
					ownerUserID,
					peer.AllowedIPs,
				)
				if err != nil {
					log.Printf("ERROR: Access control enforcement failed for peer %s (owner: %s): %v",
						peer.PeerName, ownerUserID, err)
					return "", fmt.Errorf("access control check failed for peer %s: %w", peer.PeerName, err)
				}

				enforcedAllowedIPs = result.CalculatedIPs

				// Log restriction if AllowedIPs were modified
				if result.WasRestricted {
					log.Printf("INFO: Peer %s AllowedIPs restricted by access control: %s -> %s (Reason: %s)",
						peer.PeerName,
						strings.Join(peer.AllowedIPs, ", "),
						strings.Join(enforcedAllowedIPs, ", "),
						result.RestrictionReason)
				}
			}

			wgPeer := config.WireGuardPeer{
				PublicKey:           peer.PublicKey,
				PresharedKey:        peer.PresharedKey,
				AllowedIPs:          enforcedAllowedIPs, // Use enforced IPs instead of requested
				Endpoint:            peer.Endpoint,
				PersistentKeepalive: "",
			}
			if peer.PersistentKeepalive != nil && *peer.PersistentKeepalive > 0 {
				wgPeer.PersistentKeepalive = fmt.Sprintf("%d", *peer.PersistentKeepalive)
			}
			wgConfig.Peers = append(wgConfig.Peers, wgPeer)
		}
	}

	// Convert WireGuardConfig struct to string format
	configContent := generator.GenerateWireGuardConfig(wgConfig)

	return configContent, nil
}

// buildPeerConfig builds peer section for WireGuard config
func (g *Gateway) buildPeerConfig(peer PeerCreateRequest) string {
	var peerConfig strings.Builder

	peerConfig.WriteString("\n[Peer]\n")

	if peer.PeerName != "" {
		peerConfig.WriteString(fmt.Sprintf("# Name: %s\n", peer.PeerName))
	}

	peerConfig.WriteString(fmt.Sprintf("PublicKey = %s\n", peer.PublicKey))

	if peer.PresharedKey != "" {
		peerConfig.WriteString(fmt.Sprintf("PresharedKey = %s\n", peer.PresharedKey))
	}

	if peer.Endpoint != "" {
		peerConfig.WriteString(fmt.Sprintf("Endpoint = %s\n", peer.Endpoint))
	}

	if len(peer.AllowedIPs) > 0 {
		peerConfig.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(peer.AllowedIPs, ", ")))
	}

	if peer.PersistentKeepalive != nil && *peer.PersistentKeepalive > 0 {
		peerConfig.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", *peer.PersistentKeepalive))
	}

	return peerConfig.String()
}

// getExternalInterfaceForAgent attempts to detect external interface for agent
func (g *Gateway) getExternalInterfaceForAgent(agentID string) string {
	// Use external interface detector
	detector := config.NewDefaultExternalInterfaceDetector()
	externalIf, err := detector.DetectExternalInterface()
	if err != nil {
		log.Printf("WARNING: Failed to detect external interface for agent %s: %v, using default 'eth0'", agentID, err)
		return "eth0"
	}
	return externalIf
}
