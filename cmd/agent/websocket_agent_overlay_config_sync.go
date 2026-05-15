package main

import (
	"fmt"

	"github.com/hoep/privycs/pkg/logger"
)

// overlayConfigSyncCommand receives overlay configuration from Gateway DB
// This replaces the need for /var/lib/privycs/overlay-state.json file
// Gateway sends this command after agent authentication
func (w *WebSocketAgent) overlayConfigSyncCommand(args map[string]interface{}) *CommandResult {
	peers, ok := args["peers"].([]interface{})
	if !ok {
		return &CommandResult{Success: false, Error: "peers array required"}
	}

	logger.Info("Received overlay config sync from Gateway: %d VPN exit points", len(peers))

	// Update overlay state with configuration from Gateway DB
	updatedCount := 0
	for _, peerData := range peers {
		peerMap, ok := peerData.(map[string]interface{})
		if !ok {
			logger.Warning("Invalid peer data in overlay config sync, skipping")
			continue
		}

		// Extract peer information
		peerID, _ := peerMap["peer_id"].(float64)
		peerName, _ := peerMap["peer_name"].(string)
		interfaceID, _ := peerMap["interface_id"].(float64)
		autostart, _ := peerMap["autostart"].(bool)
		vethSubnet, _ := peerMap["veth_subnet"].(string)
		publicKey, _ := peerMap["public_key"].(string)
		endpoint, _ := peerMap["endpoint"].(string)
		allowedIPs, _ := peerMap["allowed_ips"].(string)
		presharedKey, _ := peerMap["preshared_key"].(string)
		privateKey, _ := peerMap["private_key"].(string)
		wgInterfaceIP, _ := peerMap["wg_interface_ip"].(string)
		keepalive := 25
		if ka, ok := peerMap["persistent_keepalive"].(float64); ok {
			keepalive = int(ka)
		}

		if peerName == "" || peerID == 0 {
			logger.Warning("Invalid peer data: peer_name or peer_id missing, skipping")
			continue
		}

		// Update or create entry in overlay state
		// Preserve existing runtime state (Status, LastStart, etc.) if entry already exists
		if existing, ok := w.overlayState.GetNamespace(peerName); ok {
			existing.PeerID = int(peerID)
			existing.InterfaceID = int(interfaceID)
			existing.Autostart = autostart
			existing.VethSubnet = vethSubnet
			existing.PublicKey = publicKey
			existing.Endpoint = endpoint
			existing.AllowedIPs = allowedIPs
			existing.PresharedKey = presharedKey
			existing.PrivateKey = privateKey
			existing.Keepalive = keepalive
			existing.WGInterfaceIP = wgInterfaceIP

			// Self-heal: a peer that previously failed to start ONLY because
			// its Gateway subnet was missing (the SetNamespace clobber race)
			// must be retried now that the sync delivered a valid subnet.
			// Without this reset the peer stays in Status="error" forever
			// because the startup retry loop already exhausted its attempts.
			if existing.Status == "error" && vethSubnet != "" {
				logger.Info("Config sync: healing stuck peer %s (was error, subnet %s now available)",
					peerName, vethSubnet)
				existing.Status = "inactive"
				existing.RetryCount = 0
				existing.LastError = ""
			}
		} else {
			entry := &OverlayNamespaceEntry{
				PeerName:      peerName,
				PeerID:        int(peerID),
				InterfaceID:   int(interfaceID),
				Autostart:     autostart,
				Status:        "inactive",
				VethSubnet:    vethSubnet,
				PublicKey:     publicKey,
				Endpoint:      endpoint,
				AllowedIPs:    allowedIPs,
				PresharedKey:  presharedKey,
				PrivateKey:    privateKey,
				Keepalive:     keepalive,
				WGInterfaceIP: wgInterfaceIP,
			}
			w.overlayState.SetNamespace(entry)
		}
		updatedCount++

		if vethSubnet == "" {
			logger.Warning("Config sync: peer %s (ID: %d) has EMPTY veth_subnet from Gateway", peerName, int(peerID))
		} else {
			logger.Debug("Updated overlay state for peer %s (ID: %d, autostart: %t, subnet: %s)",
				peerName, int(peerID), autostart, vethSubnet)
		}
	}

	// Save updated state to disk
	if err := w.overlayState.Save(); err != nil {
		logger.Error("Failed to save overlay state after config sync: %v", err)
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to save overlay state: %v", err),
		}
	}

	logger.Info("Overlay config sync completed: updated %d peers, saved to state", updatedCount)

	// Signal that config sync state is now populated (unblocks syncOverlayClientRouting)
	w.overlayState.MarkConfigSyncDone()

	// Trigger startup sequence to start autostart namespaces
	go func() {
		logger.Info("Starting overlay namespaces based on Gateway config...")
		if err := w.overlayStartup.RunStartupSequence(w.ctx); err != nil {
			logger.Error("Overlay startup sequence failed after config sync: %v", err)
		} else {
			logger.Info("Overlay startup sequence completed successfully")
		}
	}()

	return &CommandResult{
		Success: true,
		Result: fmt.Sprintf("Overlay config synced: %d peers updated, startup sequence triggered",
			updatedCount),
	}
}
