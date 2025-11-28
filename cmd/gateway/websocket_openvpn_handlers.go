package main

import (
	"context"
	"encoding/json"
	"log"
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
}

// handleOpenVPNClientConnect processes client connection events
func (g *Gateway) handleOpenVPNClientConnect(agent *AgentConnection, msg GatewayMessage) {
	var connectEvent struct {
		InterfaceName  string `json:"interface_name"`
		ClientName     string `json:"client_name"`
		RealAddress    string `json:"real_address"`
		VirtualAddress string `json:"virtual_address"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &connectEvent); err != nil {
		log.Printf("ERROR: Failed to unmarshal client connect event: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByName(ctx, agent.ID, connectEvent.InterfaceName)
	if err != nil {
		log.Printf("WARN: OpenVPN interface not found: %s", connectEvent.InterfaceName)
		return
	}

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	statusUpdate := &ConnectionStatusUpdate{
		IsConnected:    true,
		RealAddress:    connectEvent.RealAddress,
		VirtualAddress: connectEvent.VirtualAddress,
	}

	if err := clientRepo.UpdateConnectionStatusByCommonName(ctx, iface.ID, connectEvent.ClientName, statusUpdate); err != nil {
		log.Printf("ERROR: Failed to update client connection status: %v", err)
	}

	log.Printf("INFO: OpenVPN client connected: %s on %s", connectEvent.ClientName, connectEvent.InterfaceName)
}

// handleOpenVPNClientDisconnect processes client disconnection events
func (g *Gateway) handleOpenVPNClientDisconnect(agent *AgentConnection, msg GatewayMessage) {
	var disconnectEvent struct {
		InterfaceName string `json:"interface_name"`
		ClientName    string `json:"client_name"`
		BytesReceived int64  `json:"bytes_received"`
		BytesSent     int64  `json:"bytes_sent"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &disconnectEvent); err != nil {
		log.Printf("ERROR: Failed to unmarshal client disconnect event: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByName(ctx, agent.ID, disconnectEvent.InterfaceName)
	if err != nil {
		log.Printf("WARN: OpenVPN interface not found: %s", disconnectEvent.InterfaceName)
		return
	}

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())
	statusUpdate := &ConnectionStatusUpdate{
		IsConnected:    false,
		RealAddress:    "",
		VirtualAddress: "",
		BytesReceived:  disconnectEvent.BytesReceived,
		BytesSent:      disconnectEvent.BytesSent,
	}

	if err := clientRepo.UpdateConnectionStatusByCommonName(ctx, iface.ID, disconnectEvent.ClientName, statusUpdate); err != nil {
		log.Printf("ERROR: Failed to update client disconnection status: %v", err)
	}

	log.Printf("INFO: OpenVPN client disconnected: %s on %s (RX: %d, TX: %d)",
		disconnectEvent.ClientName, disconnectEvent.InterfaceName,
		disconnectEvent.BytesReceived, disconnectEvent.BytesSent)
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
