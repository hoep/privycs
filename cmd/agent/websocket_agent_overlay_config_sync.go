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
		vethSubnet, _ := peerMap["veth_subnet"].(string) // Allocated subnet from Gateway

		if peerName == "" || peerID == 0 {
			logger.Warning("Invalid peer data: peer_name or peer_id missing, skipping")
			continue
		}

		// Update or create entry in overlay state
		// CRITICAL: Preserve existing runtime state (Status, LastStart, etc.) if entry already exists
		// Otherwise config sync would overwrite "active" status with "inactive", losing runtime state
		if existing, ok := w.overlayState.GetNamespace(peerName); ok {
			// Update Gateway-controlled fields but preserve runtime state
			existing.PeerID = int(peerID)
			existing.InterfaceID = int(interfaceID)
			existing.Autostart = autostart
			existing.VethSubnet = vethSubnet
			// Do NOT overwrite Status, LastStart, LastError, RetryCount, ConfigHash
		} else {
			// New entry - create with inactive status
			entry := &OverlayNamespaceEntry{
				PeerName:    peerName,
				PeerID:      int(peerID),
				InterfaceID: int(interfaceID),
				Autostart:   autostart,
				Status:      "inactive", // Will be updated by startup sequence
				VethSubnet:  vethSubnet, // Use Gateway-allocated subnet to avoid collisions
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
