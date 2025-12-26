package main

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"
)

// ============================================================================
// WebSocket OpenVPN Message Handlers
// ============================================================================

// handleOpenVPNStatusUpdate processes OpenVPN status updates from agents
func (g *Gateway) handleOpenVPNStatusUpdate(agent *AgentConnection, msg GatewayMessage) {
	var statusUpdate struct {
		InterfaceName        string `json:"interface_name"`
		Status               string `json:"status"`
		ProcessID            *int   `json:"process_id,omitempty"`
		ConnectedClientCount int    `json:"connected_client_count"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &statusUpdate); err != nil {
		log.Printf("ERROR: Failed to unmarshal OpenVPN status update: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByName(ctx, agent.ID, statusUpdate.InterfaceName)
	if err != nil {
		log.Printf("WARN: OpenVPN interface not found: %s on agent %s", statusUpdate.InterfaceName, agent.ID)
		return
	}

	if err := repo.UpdateStatus(ctx, iface.ID, statusUpdate.Status, statusUpdate.ProcessID); err != nil {
		log.Printf("ERROR: Failed to update OpenVPN interface status: %v", err)
	}

	// Broadcast status update to frontend clients
	g.broadcastOpenVPNInterfaceStatus(iface.ID, statusUpdate.InterfaceName, agent.ID, statusUpdate.Status, statusUpdate.ProcessID, statusUpdate.ConnectedClientCount)
}

// handleOpenVPNClientConnect processes client connection events
func (g *Gateway) handleOpenVPNClientConnect(agent *AgentConnection, msg GatewayMessage) {
	var connectEvent struct {
		InterfaceName  string `json:"interface_name"`
		ClientName     string `json:"client_name"`
		CommonName     string `json:"common_name"`
		RealAddress    string `json:"real_address"`
		VirtualAddress string `json:"virtual_address"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &connectEvent); err != nil {
		log.Printf("ERROR: Failed to unmarshal client connect event: %v", err)
		return
	}

	// Use common_name if client_name is empty
	clientName := connectEvent.ClientName
	if clientName == "" {
		clientName = connectEvent.CommonName
	}

	// Strip port from real_address if present (OpenVPN sends IP:port format)
	realAddress := connectEvent.RealAddress
	if idx := strings.LastIndex(realAddress, ":"); idx != -1 {
		// Check if this looks like an IPv6 address or IP:port
		if !strings.Contains(realAddress[:idx], ":") {
			// It's IPv4:port format, strip the port
			realAddress = realAddress[:idx]
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	now := time.Now()
	statusUpdate := &ConnectionStatusUpdate{
		IsConnected:    true,
		RealAddress:    realAddress,
		VirtualAddress: connectEvent.VirtualAddress,
		ConnectedSince: &now,
	}

	// If interface_name is unknown, try to find the client across all interfaces for this agent
	if connectEvent.InterfaceName == "" || connectEvent.InterfaceName == "unknown" {
		// Update by common_name across all interfaces for this agent
		if err := clientRepo.UpdateConnectionStatusByCommonNameAllInterfaces(ctx, agent.ID, clientName, statusUpdate); err != nil {
			log.Printf("ERROR: Failed to update client connection status (all interfaces): %v", err)
		} else {
			log.Printf("INFO: OpenVPN client connected: %s (found via common_name search)", clientName)
			// Broadcast to frontend even without specific interface info
			g.broadcastOpenVPNClientConnected(0, "unknown", clientName, connectEvent.CommonName, connectEvent.RealAddress, connectEvent.VirtualAddress)
			// Trigger auto-routing (will need to discover interface from DB)
			go g.processOpenVPNAutoRoutingByCommonName(agent.ID, clientName, realAddress, connectEvent.VirtualAddress)
		}
		return
	}

	// If interface_name is known, use the original logic
	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByName(ctx, agent.ID, connectEvent.InterfaceName)
	if err != nil {
		log.Printf("WARN: OpenVPN interface not found: %s, trying common_name search", connectEvent.InterfaceName)
		// Fallback: try to find by common_name across all interfaces
		if err := clientRepo.UpdateConnectionStatusByCommonNameAllInterfaces(ctx, agent.ID, clientName, statusUpdate); err != nil {
			log.Printf("ERROR: Failed to update client connection status (fallback): %v", err)
		} else {
			log.Printf("INFO: OpenVPN client connected: %s (found via fallback search)", clientName)
			// Broadcast to frontend with the interface name we received
			g.broadcastOpenVPNClientConnected(0, connectEvent.InterfaceName, clientName, connectEvent.CommonName, connectEvent.RealAddress, connectEvent.VirtualAddress)
			// Trigger auto-routing (will need to discover interface from DB)
			go g.processOpenVPNAutoRoutingByCommonName(agent.ID, clientName, realAddress, connectEvent.VirtualAddress)
		}
		return
	}

	if err := clientRepo.UpdateConnectionStatusByCommonName(ctx, iface.ID, clientName, statusUpdate); err != nil {
		log.Printf("ERROR: Failed to update client connection status: %v", err)
	} else {
		log.Printf("INFO: OpenVPN client connected: %s on %s", clientName, connectEvent.InterfaceName)
	}

	// Broadcast client connected event to frontend
	g.broadcastOpenVPNClientConnected(iface.ID, connectEvent.InterfaceName, clientName, connectEvent.CommonName, connectEvent.RealAddress, connectEvent.VirtualAddress)

	// Trigger cross-protocol auto-routing for overlay clients (Phase 7.2)
	// This uses the UnifiedRoutingEngine to select and apply optimal exit routing
	go g.processOpenVPNAutoRouting(agent.ID, connectEvent.InterfaceName, clientName, realAddress, connectEvent.VirtualAddress)
}

// handleOpenVPNClientDisconnect processes client disconnection events
func (g *Gateway) handleOpenVPNClientDisconnect(agent *AgentConnection, msg GatewayMessage) {
	var disconnectEvent struct {
		InterfaceName string `json:"interface_name"`
		ClientName    string `json:"client_name"`
		CommonName    string `json:"common_name"`
		BytesReceived int64  `json:"bytes_received"`
		BytesSent     int64  `json:"bytes_sent"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &disconnectEvent); err != nil {
		log.Printf("ERROR: Failed to unmarshal client disconnect event: %v", err)
		return
	}

	// Use common_name if client_name is empty
	clientName := disconnectEvent.ClientName
	if clientName == "" {
		clientName = disconnectEvent.CommonName
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	statusUpdate := &ConnectionStatusUpdate{
		IsConnected:    false,
		RealAddress:    "",
		VirtualAddress: "",
		BytesReceived:  disconnectEvent.BytesReceived,
		BytesSent:      disconnectEvent.BytesSent,
	}

	// If interface_name is unknown, try to find the client across all interfaces
	if disconnectEvent.InterfaceName == "" || disconnectEvent.InterfaceName == "unknown" {
		if err := clientRepo.UpdateConnectionStatusByCommonNameAllInterfaces(ctx, agent.ID, clientName, statusUpdate); err != nil {
			log.Printf("ERROR: Failed to update client disconnection status (all interfaces): %v", err)
		} else {
			log.Printf("INFO: OpenVPN client disconnected: %s (found via common_name search, RX: %d, TX: %d)",
				clientName, disconnectEvent.BytesReceived, disconnectEvent.BytesSent)
			// Broadcast to frontend
			g.broadcastOpenVPNClientDisconnected(0, "unknown", clientName, disconnectEvent.BytesReceived, disconnectEvent.BytesSent)
		}
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByName(ctx, agent.ID, disconnectEvent.InterfaceName)
	if err != nil {
		log.Printf("WARN: OpenVPN interface not found: %s, trying common_name search", disconnectEvent.InterfaceName)
		// Fallback: try to find by common_name across all interfaces
		if err := clientRepo.UpdateConnectionStatusByCommonNameAllInterfaces(ctx, agent.ID, clientName, statusUpdate); err != nil {
			log.Printf("ERROR: Failed to update client disconnection status (fallback): %v", err)
		} else {
			log.Printf("INFO: OpenVPN client disconnected: %s (found via fallback search, RX: %d, TX: %d)",
				clientName, disconnectEvent.BytesReceived, disconnectEvent.BytesSent)
			// Broadcast to frontend with the interface name we received
			g.broadcastOpenVPNClientDisconnected(0, disconnectEvent.InterfaceName, clientName, disconnectEvent.BytesReceived, disconnectEvent.BytesSent)
		}
		return
	}

	if err := clientRepo.UpdateConnectionStatusByCommonName(ctx, iface.ID, clientName, statusUpdate); err != nil {
		log.Printf("ERROR: Failed to update client disconnection status: %v", err)
	}

	log.Printf("INFO: OpenVPN client disconnected: %s on %s (RX: %d, TX: %d)",
		clientName, disconnectEvent.InterfaceName,
		disconnectEvent.BytesReceived, disconnectEvent.BytesSent)

	// Broadcast client disconnected event to frontend
	g.broadcastOpenVPNClientDisconnected(iface.ID, disconnectEvent.InterfaceName, clientName, disconnectEvent.BytesReceived, disconnectEvent.BytesSent)
}

// handleOpenVPNClientStats processes client statistics updates
func (g *Gateway) handleOpenVPNClientStats(agent *AgentConnection, msg GatewayMessage) {
	var statsUpdate struct {
		InterfaceName string `json:"interface_name"`
		Clients       []struct {
			ClientName    string `json:"client_name"`
			BytesReceived int64  `json:"bytes_received"`
			BytesSent     int64  `json:"bytes_sent"`
		} `json:"clients"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &statsUpdate); err != nil {
		log.Printf("ERROR: Failed to unmarshal client stats update: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByName(ctx, agent.ID, statsUpdate.InterfaceName)
	if err != nil {
		log.Printf("WARN: OpenVPN interface not found: %s", statsUpdate.InterfaceName)
		return
	}

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	for _, clientStat := range statsUpdate.Clients {
		statusUpdate := &ConnectionStatusUpdate{
			BytesReceived: clientStat.BytesReceived,
			BytesSent:     clientStat.BytesSent,
		}

		if err := clientRepo.UpdateConnectionStatusByCommonName(ctx, iface.ID, clientStat.ClientName, statusUpdate); err != nil {
			log.Printf("ERROR: Failed to update client stats for %s: %v", clientStat.ClientName, err)
		}
	}
}

// handleOpenVPNStatusSync processes periodic status sync from agents
// This reconciles the database with the actual OpenVPN status, marking
// clients as disconnected if they're no longer in the status file.
func (g *Gateway) handleOpenVPNStatusSync(agent *AgentConnection, msg GatewayMessage) {
	var syncData struct {
		ConnectedClients []string `json:"connected_clients"`
		Timestamp        int64    `json:"timestamp"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &syncData); err != nil {
		log.Printf("ERROR: Failed to unmarshal OpenVPN status sync: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())

	// Create a set of connected client names for fast lookup
	connectedSet := make(map[string]bool)
	for _, clientName := range syncData.ConnectedClients {
		connectedSet[clientName] = true
	}

	// Get all clients currently marked as connected in the database for this agent
	filters := &OpenVPNClientListFilters{
		IsConnected: boolPtr(true),
		Limit:       1000,
	}

	// Get all OpenVPN interfaces for this agent
	ifaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	interfaces, _, err := ifaceRepo.GetAll(ctx, &OpenVPNInterfaceListFilters{
		AgentID: &agent.ID,
		Limit:   100,
	})
	if err != nil {
		log.Printf("ERROR: Failed to get interfaces for agent %s: %v", agent.ID, err)
		return
	}

	// For each interface, check connected clients
	disconnectedCount := 0
	for _, iface := range interfaces {
		filters.InterfaceID = &iface.ID
		clients, _, err := clientRepo.GetAll(ctx, filters)
		if err != nil {
			log.Printf("ERROR: Failed to get connected clients for interface %d: %v", iface.ID, err)
			continue
		}

		// Check each client - if not in connectedSet, mark as disconnected
		// But apply a grace period for recently connected clients (race condition protection)
		gracePeriod := 60 * time.Second
		now := time.Now()

		for _, client := range clients {
			clientName := client.ClientName
			if client.CertificateCN != nil && *client.CertificateCN != "" {
				clientName = *client.CertificateCN
			}

			if !connectedSet[clientName] {
				// Check grace period - don't disconnect clients that just connected
				if client.ConnectedSince != nil {
					timeSinceConnect := now.Sub(*client.ConnectedSince)
					if timeSinceConnect < gracePeriod {
						log.Printf("DEBUG: OpenVPN status sync - skipping %s (connected %v ago, within grace period)",
							clientName, timeSinceConnect.Round(time.Second))
						continue
					}
				}

				// Client is no longer connected - update database
				statusUpdate := &ConnectionStatusUpdate{
					IsConnected:    false,
					ConnectedSince: nil,
				}

				if err := clientRepo.UpdateConnectionStatus(ctx, client.ID, statusUpdate); err != nil {
					log.Printf("ERROR: Failed to mark client %s as disconnected: %v", clientName, err)
				} else {
					log.Printf("INFO: OpenVPN status sync - marked client %s as disconnected", clientName)
					disconnectedCount++
				}
			}
		}
	}

	if disconnectedCount > 0 {
		log.Printf("INFO: OpenVPN status sync for agent %s: marked %d clients as disconnected", agent.ID, disconnectedCount)
	}
}

// boolPtr returns a pointer to a bool value
func boolPtr(b bool) *bool {
	return &b
}

// ============================================================================
// FRONTEND BROADCAST FUNCTIONS
// ============================================================================

// broadcastOpenVPNInterfaceStatus broadcasts interface status change to frontend clients
func (g *Gateway) broadcastOpenVPNInterfaceStatus(interfaceID int, interfaceName, agentID, status string, processID *int, connectedClients int) {
	message := map[string]interface{}{
		"type": "openvpn_interface_status",
		"data": map[string]interface{}{
			"interface_id":           interfaceID,
			"interface_name":         interfaceName,
			"agent_id":               agentID,
			"status":                 status,
			"process_id":             processID,
			"connected_client_count": connectedClients,
			"timestamp":              time.Now().UTC().Format(time.RFC3339),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[OpenVPN] Broadcast interface status: %s -> %s", interfaceName, status)
}

// broadcastOpenVPNClientConnected broadcasts client connection event to frontend clients
func (g *Gateway) broadcastOpenVPNClientConnected(interfaceID int, interfaceName, clientName, commonName, realAddress, virtualAddress string) {
	message := map[string]interface{}{
		"type": "openvpn_client_connected",
		"data": map[string]interface{}{
			"interface_id":    interfaceID,
			"interface_name":  interfaceName,
			"client_name":     clientName,
			"common_name":     commonName,
			"real_address":    realAddress,
			"virtual_address": virtualAddress,
			"timestamp":       time.Now().UTC().Format(time.RFC3339),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[OpenVPN] Broadcast client connected: %s on %s", clientName, interfaceName)
}

// broadcastOpenVPNClientDisconnected broadcasts client disconnection event to frontend clients
func (g *Gateway) broadcastOpenVPNClientDisconnected(interfaceID int, interfaceName, clientName string, bytesReceived, bytesSent int64) {
	message := map[string]interface{}{
		"type": "openvpn_client_disconnected",
		"data": map[string]interface{}{
			"interface_id":   interfaceID,
			"interface_name": interfaceName,
			"client_name":    clientName,
			"bytes_received": bytesReceived,
			"bytes_sent":     bytesSent,
			"timestamp":      time.Now().UTC().Format(time.RFC3339),
		},
	}

	g.BroadcastToFrontendClients(message)
	log.Printf("[OpenVPN] Broadcast client disconnected: %s from %s", clientName, interfaceName)
}

// broadcastOpenVPNClientStats broadcasts client statistics to frontend clients
func (g *Gateway) broadcastOpenVPNClientStats(interfaceID int, interfaceName string, clients []map[string]interface{}) {
	message := map[string]interface{}{
		"type": "openvpn_client_stats",
		"data": map[string]interface{}{
			"interface_id":   interfaceID,
			"interface_name": interfaceName,
			"clients":        clients,
			"timestamp":      time.Now().UTC().Format(time.RFC3339),
		},
	}

	g.BroadcastToFrontendClients(message)
}

// broadcastOpenVPNStatusSync broadcasts full status sync to frontend clients
func (g *Gateway) broadcastOpenVPNStatusSync(agentID string, connectedClients []string) {
	message := map[string]interface{}{
		"type": "openvpn_status_sync",
		"data": map[string]interface{}{
			"agent_id":          agentID,
			"connected_clients": connectedClients,
			"timestamp":         time.Now().UTC().Format(time.RFC3339),
		},
	}

	g.BroadcastToFrontendClients(message)
}

// broadcastOpenVPNMetrics broadcasts interface metrics to frontend clients
func (g *Gateway) broadcastOpenVPNMetrics(interfaceID int, interfaceName string, metrics map[string]interface{}) {
	message := map[string]interface{}{
		"type": "openvpn_metrics",
		"data": map[string]interface{}{
			"interface_id":   interfaceID,
			"interface_name": interfaceName,
			"metrics":        metrics,
			"timestamp":      time.Now().UTC().Format(time.RFC3339),
		},
	}

	g.BroadcastToFrontendClients(message)
}

// registerOpenVPNWebSocketHandlers registers all OpenVPN WebSocket message handlers
func (g *Gateway) registerOpenVPNWebSocketHandlers() {
	// Note: These would be called from the main WebSocket message router
	// based on message type. Implementation depends on existing WebSocket infrastructure.

	// Example usage (to be integrated in main WebSocket handler):
	// switch msg.Type {
	// case "openvpn_status_update":
	//     g.handleOpenVPNStatusUpdate(agent, msg)
	// case "openvpn_client_connect":
	//     g.handleOpenVPNClientConnect(agent, msg)
	// case "openvpn_client_disconnect":
	//     g.handleOpenVPNClientDisconnect(agent, msg)
	// case "openvpn_client_stats":
	//     g.handleOpenVPNClientStats(agent, msg)
	// }
}
