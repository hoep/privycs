package main

import (
	"context"
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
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
		logger.Error("Failed to unmarshal OpenVPN status update: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := repo.GetByName(ctx, agent.ID, statusUpdate.InterfaceName)
	if err != nil {
		logger.Warning("OpenVPN interface not found: %s on agent %s", statusUpdate.InterfaceName, agent.ID)
		return
	}

	if err := repo.UpdateStatus(ctx, iface.ID, statusUpdate.Status, statusUpdate.ProcessID); err != nil {
		logger.Error("Failed to update OpenVPN interface status: %v", err)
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
		logger.Error("Failed to unmarshal client connect event: %v", err)
		return
	}

	// Use common_name if client_name is empty
	clientName := connectEvent.ClientName
	if clientName == "" {
		clientName = connectEvent.CommonName
	}

	// Strip protocol prefix and port from real_address
	// OpenVPN sends formats like: "udp4:IP:PORT", "tcp4:IP:PORT", "udp6:[IPv6]:PORT", "IP:PORT"
	realAddress := connectEvent.RealAddress
	// 1. Remove protocol prefix (udp4:, tcp4:, udp6:, tcp6:, udp:, tcp:)
	if strings.HasPrefix(realAddress, "udp4:") || strings.HasPrefix(realAddress, "tcp4:") {
		realAddress = realAddress[5:]
	} else if strings.HasPrefix(realAddress, "udp6:") || strings.HasPrefix(realAddress, "tcp6:") {
		realAddress = realAddress[5:]
	} else if strings.HasPrefix(realAddress, "udp:") || strings.HasPrefix(realAddress, "tcp:") {
		realAddress = realAddress[4:]
	}
	// 2. Handle IPv6 in brackets: [IPv6]:port -> IPv6
	if strings.HasPrefix(realAddress, "[") {
		if endBracket := strings.Index(realAddress, "]"); endBracket != -1 {
			realAddress = realAddress[1:endBracket]
		}
	} else {
		// 3. Handle IPv4:port format (no brackets)
		if idx := strings.LastIndex(realAddress, ":"); idx > 0 {
			if !strings.Contains(realAddress[:idx], ":") {
				realAddress = realAddress[:idx]
			}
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
			logger.Error("Failed to update client connection status (all interfaces): %v", err)
		} else {
			logger.Info("OpenVPN client connected: %s (found via common_name search)", clientName)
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
		logger.Warning("OpenVPN interface not found: %s, trying common_name search", connectEvent.InterfaceName)
		// Fallback: try to find by common_name across all interfaces
		if err := clientRepo.UpdateConnectionStatusByCommonNameAllInterfaces(ctx, agent.ID, clientName, statusUpdate); err != nil {
			logger.Error("Failed to update client connection status (fallback): %v", err)
		} else {
			logger.Info("OpenVPN client connected: %s (found via fallback search)", clientName)
			// Broadcast to frontend with the interface name we received
			g.broadcastOpenVPNClientConnected(0, connectEvent.InterfaceName, clientName, connectEvent.CommonName, connectEvent.RealAddress, connectEvent.VirtualAddress)
			// Trigger auto-routing (will need to discover interface from DB)
			go g.processOpenVPNAutoRoutingByCommonName(agent.ID, clientName, realAddress, connectEvent.VirtualAddress)
		}
		return
	}

	if err := clientRepo.UpdateConnectionStatusByCommonName(ctx, iface.ID, clientName, statusUpdate); err != nil {
		logger.Error("Failed to update client connection status: %v", err)
	} else {
		logger.Info("OpenVPN client connected: %s on %s", clientName, connectEvent.InterfaceName)
	}

	// Store event audit record
	go func() {
		if err := g.storeOpenVPNClientEvent("connected", clientName, realAddress, connectEvent.VirtualAddress, connectEvent.InterfaceName, agent.ID); err != nil {
			logger.Warning("Failed to store OpenVPN client connect event: %v", err)
		}
	}()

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
		logger.Error("Failed to unmarshal client disconnect event: %v", err)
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
			logger.Error("Failed to update client disconnection status (all interfaces): %v", err)
		} else {
			logger.Info("OpenVPN client disconnected: %s (found via common_name search, RX: %d, TX: %d)",
				clientName, disconnectEvent.BytesReceived, disconnectEvent.BytesSent)
			// Broadcast to frontend
			g.broadcastOpenVPNClientDisconnected(0, "unknown", clientName, disconnectEvent.BytesReceived, disconnectEvent.BytesSent)
		}
		return
	}

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByName(ctx, agent.ID, disconnectEvent.InterfaceName)
	if err != nil {
		logger.Warning("OpenVPN interface not found: %s, trying common_name search", disconnectEvent.InterfaceName)
		// Fallback: try to find by common_name across all interfaces
		if err := clientRepo.UpdateConnectionStatusByCommonNameAllInterfaces(ctx, agent.ID, clientName, statusUpdate); err != nil {
			logger.Error("Failed to update client disconnection status (fallback): %v", err)
		} else {
			logger.Info("OpenVPN client disconnected: %s (found via fallback search, RX: %d, TX: %d)",
				clientName, disconnectEvent.BytesReceived, disconnectEvent.BytesSent)
			// Broadcast to frontend with the interface name we received
			g.broadcastOpenVPNClientDisconnected(0, disconnectEvent.InterfaceName, clientName, disconnectEvent.BytesReceived, disconnectEvent.BytesSent)
		}
		return
	}

	if err := clientRepo.UpdateConnectionStatusByCommonName(ctx, iface.ID, clientName, statusUpdate); err != nil {
		logger.Error("Failed to update client disconnection status: %v", err)
	}

	logger.Info("OpenVPN client disconnected: %s on %s (RX: %d, TX: %d)",
		clientName, disconnectEvent.InterfaceName,
		disconnectEvent.BytesReceived, disconnectEvent.BytesSent)

	// Store event audit record
	go func() {
		if err := g.storeOpenVPNClientEvent("disconnected", clientName, "", "", disconnectEvent.InterfaceName, agent.ID); err != nil {
			logger.Warning("Failed to store OpenVPN client disconnect event: %v", err)
		}
	}()

	// Broadcast client disconnected event to frontend
	g.broadcastOpenVPNClientDisconnected(iface.ID, disconnectEvent.InterfaceName, clientName, disconnectEvent.BytesReceived, disconnectEvent.BytesSent)
}

// handleOpenVPNClientStats processes client statistics updates
func (g *Gateway) handleOpenVPNClientStats(agent *AgentConnection, msg GatewayMessage) {
	// This handler processes client stats from the OpenVPNMetricsCollector
	// which uses the management interface (like 'wg show' for WireGuard)
	// to get real-time client status. If a client appears in stats, they're connected.
	var statsUpdate struct {
		InterfaceName string `json:"interface_name"`
		Clients       []struct {
			CommonName     string  `json:"common_name"`     // Agent sends common_name
			RealAddress    string  `json:"real_address"`    // e.g., "udp4:1.2.3.4:12345"
			VirtualAddress string  `json:"virtual_address"` // VPN IP assigned to client
			BytesReceived  int64   `json:"bytes_received"`
			BytesSent      int64   `json:"bytes_sent"`
			ConnectedSince int64   `json:"connected_since"` // Unix timestamp from agent
			LatencyMs      float64 `json:"latency_ms"`
		} `json:"clients"`
		NumClients        int     `json:"num_clients"`
		BytesIn           int64   `json:"bytes_in"`
		BytesOut          int64   `json:"bytes_out"`
		PacketLossPercent float64 `json:"packet_loss_percent"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &statsUpdate); err != nil {
		logger.Error("Failed to unmarshal client stats update: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	interfaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	iface, err := interfaceRepo.GetByName(ctx, agent.ID, statsUpdate.InterfaceName)
	if err != nil {
		logger.Warning("OpenVPN interface not found: %s", statsUpdate.InterfaceName)
		return
	}

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())

	// Track which clients are connected for reconciliation
	connectedClients := make(map[string]bool)

	for _, clientStat := range statsUpdate.Clients {
		connectedClients[clientStat.CommonName] = true

		// Parse real_address to extract IP (format: "udp4:IP:PORT", "udp6:[IPv6]:PORT", or "IP:PORT")
		realAddr := clientStat.RealAddress
		// Strip protocol prefix (udp4:, tcp4:, udp6:, tcp6:)
		if strings.HasPrefix(realAddr, "udp4:") || strings.HasPrefix(realAddr, "tcp4:") {
			realAddr = realAddr[5:]
		} else if strings.HasPrefix(realAddr, "udp6:") || strings.HasPrefix(realAddr, "tcp6:") {
			realAddr = realAddr[5:]
		}
		// Strip port suffix (for IPv4 or IPv6 with brackets)
		if idx := strings.LastIndex(realAddr, ":"); idx > 0 {
			realAddr = realAddr[:idx]
		}
		// Strip brackets from IPv6 addresses (e.g., [2001:db8::1] -> 2001:db8::1)
		realAddr = strings.Trim(realAddr, "[]")

		// If client appears in management status, they're CONNECTED
		// Convert Unix timestamp to time.Time pointer
		var connectedSince *time.Time
		if clientStat.ConnectedSince > 0 {
			t := time.Unix(clientStat.ConnectedSince, 0)
			connectedSince = &t
		}

		statusUpdate := &ConnectionStatusUpdate{
			IsConnected:    true, // Client in status = connected
			RealAddress:    realAddr,
			VirtualAddress: clientStat.VirtualAddress,
			BytesReceived:  clientStat.BytesReceived,
			BytesSent:      clientStat.BytesSent,
			ConnectedSince: connectedSince,
		}

		if err := clientRepo.UpdateConnectionStatusByCommonName(ctx, iface.ID, clientStat.CommonName, statusUpdate); err != nil {
			logger.Debug("Client stats update for %s: %v (may not exist in DB)", clientStat.CommonName, err)
		}

		// Write to timeseries table for aggregation
		_, err := g.dbManager.GetDB().ExecContext(ctx, `
			INSERT INTO openvpn_traffic_timeseries (
				time, agent_id, interface_name, common_name,
				bytes_received, bytes_sent, real_address, virtual_address,
				is_connected, connected_since,
				latency_ms, packet_loss_percent
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			ON CONFLICT (time, agent_id, interface_name, common_name) DO UPDATE SET
				bytes_received = EXCLUDED.bytes_received,
				bytes_sent = EXCLUDED.bytes_sent,
				real_address = EXCLUDED.real_address,
				virtual_address = EXCLUDED.virtual_address,
				is_connected = EXCLUDED.is_connected,
				latency_ms = EXCLUDED.latency_ms,
				packet_loss_percent = EXCLUDED.packet_loss_percent
		`,
			time.Now().Truncate(time.Minute), // Truncate to minute for aggregation
			agent.ID,
			statsUpdate.InterfaceName,
			clientStat.CommonName,
			clientStat.BytesReceived,
			clientStat.BytesSent,
			realAddr,
			clientStat.VirtualAddress,
			true,
			connectedSince,
			nilIfZeroFloat(clientStat.LatencyMs),
			nilIfZeroFloat(statsUpdate.PacketLossPercent),
		)
		if err != nil {
			logger.Warning("Failed to write OpenVPN traffic timeseries for %s: %v", clientStat.CommonName, err)
		}
	}

	// Mark clients NOT in the current stats as disconnected (reconciliation)
	if err := clientRepo.ReconcileConnectionStatus(ctx, iface.ID, connectedClients); err != nil {
		logger.Warning("Failed to reconcile OpenVPN client status: %v", err)
	}

	logger.Debug("OpenVPN stats for %s: %d clients connected", statsUpdate.InterfaceName, len(connectedClients))
}

// OpenVPNClientInfo contains detailed client information from agent status sync
type OpenVPNClientInfo struct {
	CommonName         string `json:"common_name"`
	RealAddress        string `json:"real_address"`
	VirtualAddress     string `json:"virtual_address"`
	VirtualAddressIPv6 string `json:"virtual_address_ipv6,omitempty"` // Filled by agent from OpenVPN 2.5+ status column
	BytesReceived      string `json:"bytes_received"`
	BytesSent          string `json:"bytes_sent"`
	ConnectedSince     string `json:"connected_since"`
}

// handleOpenVPNStatusSync processes periodic status sync from agents
// This reconciles the database with the actual OpenVPN status, marking
// clients as disconnected if they're no longer in the status file.
func (g *Gateway) handleOpenVPNStatusSync(agent *AgentConnection, msg GatewayMessage) {
	var syncData struct {
		ConnectedClients  []string                          `json:"connected_clients"`
		ClientDetails     []OpenVPNClientInfo               `json:"client_details"`
		InterfaceNetworks []openvpnInterfaceNetworkSnapshot `json:"interface_networks"`
		Timestamp         int64                             `json:"timestamp"`
	}

	data, _ := json.Marshal(msg.Data)
	if err := json.Unmarshal(data, &syncData); err != nil {
		logger.Error("Failed to unmarshal OpenVPN status sync: %v", err)
		return
	}

	// Backfill server_network / server_network_ipv6 from the agent's view
	// of its own config files. Only fills empty DB columns — never
	// overwrites a non-empty value. Older Privycs versions created
	// openvpn_interfaces rows without these fields; this reconciliation
	// closes that gap over time as agents report their status.
	if len(syncData.InterfaceNetworks) > 0 {
		g.backfillOpenVPNInterfaceNetworks(agent.ID, syncData.InterfaceNetworks)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())

	// Create a set of connected client names for fast lookup
	connectedSet := make(map[string]bool)
	for _, clientName := range syncData.ConnectedClients {
		connectedSet[clientName] = true
	}

	// Create a map of client details for fast lookup by common name
	clientDetailsMap := make(map[string]OpenVPNClientInfo)
	for _, detail := range syncData.ClientDetails {
		clientDetailsMap[detail.CommonName] = detail
	}

	// Backfill openvpn_clients.assigned_ipv6 from agent-reported status.
	// Same self-healing pattern as v0.8.1.117 for server_network: the agent
	// observes the actual IPv6 assignment in the OpenVPN status file and
	// reports it back. Gateway only writes the column when currently empty
	// so a deliberate UI-driven assignment is never overwritten.
	for _, detail := range syncData.ClientDetails {
		if detail.CommonName == "" || detail.VirtualAddressIPv6 == "" {
			continue
		}
		res, err := g.dbManager.GetDB().ExecContext(ctx, `
			UPDATE openvpn_clients
			SET assigned_ipv6 = $1, updated_at = NOW()
			WHERE certificate_cn = $2
			  AND (assigned_ipv6 IS NULL OR assigned_ipv6 = '')
		`, detail.VirtualAddressIPv6, detail.CommonName)
		if err != nil {
			continue
		}
		if n, _ := res.RowsAffected(); n > 0 {
			logger.Info("Backfilled assigned_ipv6 for OpenVPN client %s -> %s",
				detail.CommonName, detail.VirtualAddressIPv6)
		}
	}

	// Get all OpenVPN interfaces for this agent
	ifaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())
	interfaces, _, err := ifaceRepo.GetAll(ctx, &OpenVPNInterfaceListFilters{
		AgentID: &agent.ID,
		Limit:   100,
	})
	if err != nil {
		logger.Error("Failed to get interfaces for agent %s: %v", agent.ID, err)
		return
	}

	disconnectedCount := 0
	connectedCount := 0
	// Increased grace period to prevent flapping during mobile client reconnects
	// Mobile clients (iPhone, etc.) often briefly disconnect during network switches
	gracePeriodConnect := 90 * time.Second  // Grace period since connected_since
	gracePeriodActivity := 45 * time.Second // Grace period since last_ref (activity)
	now := time.Now()

	for _, iface := range interfaces {
		// PART 1: Mark disconnected clients that are no longer in the agent's list
		connectedFilters := &OpenVPNClientListFilters{
			IsConnected: boolPtr(true),
			InterfaceID: &iface.ID,
			Limit:       1000,
		}
		connectedClients, _, err := clientRepo.GetAll(ctx, connectedFilters)
		if err != nil {
			logger.Error("Failed to get connected clients for interface %d: %v", iface.ID, err)
			continue
		}

		for _, client := range connectedClients {
			clientName := client.ClientName
			if client.CertificateCN != nil && *client.CertificateCN != "" {
				clientName = *client.CertificateCN
			}

			// Create unique key for missed sync tracking
			missedSyncKey := agent.ID + ":" + clientName

			if !connectedSet[clientName] {
				// Client missing from this sync - increment missed sync counter
				g.openvpnMissedSyncsMutex.Lock()
				g.openvpnMissedSyncs[missedSyncKey]++
				missedCount := g.openvpnMissedSyncs[missedSyncKey]
				g.openvpnMissedSyncsMutex.Unlock()

				// Require 3 consecutive missed syncs before marking as disconnected
				// With 30s sync interval, this means client must be missing for ~90 seconds
				const requiredMissedSyncs = 3
				if missedCount < requiredMissedSyncs {
					logger.Debug("OpenVPN status sync - client %s missing (%d/%d syncs), waiting for confirmation",
						clientName, missedCount, requiredMissedSyncs)
					continue
				}

				// Check grace period based on connected_since - don't disconnect clients that just connected
				if client.ConnectedSince != nil {
					timeSinceConnect := now.Sub(*client.ConnectedSince)
					if timeSinceConnect < gracePeriodConnect {
						logger.Debug("OpenVPN status sync - skipping disconnect %s (connected %v ago, within connect grace period)",
							clientName, timeSinceConnect.Round(time.Second))
						continue
					}
				}

				// Also check grace period based on last_ref (activity) - prevents flapping during quick reconnects
				// This catches cases where the client reconnected but connected_since was not updated yet
				if client.LastRef != nil {
					timeSinceActivity := now.Sub(*client.LastRef)
					if timeSinceActivity < gracePeriodActivity {
						logger.Debug("OpenVPN status sync - skipping disconnect %s (last activity %v ago, within activity grace period)",
							clientName, timeSinceActivity.Round(time.Second))
						continue
					}
				}

				// Client confirmed disconnected after 3 missed syncs - update database
				statusUpdate := &ConnectionStatusUpdate{
					IsConnected:    false,
					ConnectedSince: nil,
				}

				if err := clientRepo.UpdateConnectionStatus(ctx, client.ID, statusUpdate); err != nil {
					logger.Error("Failed to mark client %s as disconnected: %v", clientName, err)
				} else {
					logger.Info("OpenVPN status sync - marked client %s as disconnected (after %d missed syncs)", clientName, missedCount)
					disconnectedCount++

					// Clear the missed sync counter after successful disconnect
					g.openvpnMissedSyncsMutex.Lock()
					delete(g.openvpnMissedSyncs, missedSyncKey)
					g.openvpnMissedSyncsMutex.Unlock()
				}
			} else {
				// Client is present in sync - reset missed sync counter
				g.openvpnMissedSyncsMutex.Lock()
				if _, exists := g.openvpnMissedSyncs[missedSyncKey]; exists {
					logger.Debug("OpenVPN status sync - client %s reconnected, resetting missed sync counter", clientName)
					delete(g.openvpnMissedSyncs, missedSyncKey)
				}
				g.openvpnMissedSyncsMutex.Unlock()
			}
		}

		// PART 2: Mark disconnected clients as connected if they appear in the agent's list
		disconnectedFilters := &OpenVPNClientListFilters{
			IsConnected: boolPtr(false),
			InterfaceID: &iface.ID,
			Limit:       1000,
		}
		disconnectedClients, _, err := clientRepo.GetAll(ctx, disconnectedFilters)
		if err != nil {
			logger.Error("Failed to get disconnected clients for interface %d: %v", iface.ID, err)
			continue
		}

		for _, client := range disconnectedClients {
			clientName := client.ClientName
			if client.CertificateCN != nil && *client.CertificateCN != "" {
				clientName = *client.CertificateCN
			}

			if connectedSet[clientName] {
				// Client is connected according to agent - update database with full details
				connectedSince := now
				statusUpdate := &ConnectionStatusUpdate{
					IsConnected:    true,
					ConnectedSince: &connectedSince,
				}

				// Get detailed client info if available
				realAddress := ""
				virtualAddress := ""
				if details, ok := clientDetailsMap[clientName]; ok {
					// Extract IP from real_address (format: udp4:IP:port or tcp4:IP:port or IP:port)
					realAddress = details.RealAddress
					// Strip protocol prefix (udp4:, tcp4:, udp6:, tcp6:)
					if strings.HasPrefix(realAddress, "udp4:") || strings.HasPrefix(realAddress, "tcp4:") {
						realAddress = realAddress[5:]
					} else if strings.HasPrefix(realAddress, "udp6:") || strings.HasPrefix(realAddress, "tcp6:") {
						realAddress = realAddress[5:]
					}
					// Strip port suffix
					if idx := strings.LastIndex(realAddress, ":"); idx > 0 {
						realAddress = realAddress[:idx]
					}
					// Strip brackets from IPv6 addresses (e.g., [2001:db8::1] -> 2001:db8::1)
					realAddress = strings.Trim(realAddress, "[]")
					virtualAddress = details.VirtualAddress
					statusUpdate.RealAddress = realAddress
					statusUpdate.VirtualAddress = virtualAddress

					logger.Debug("OpenVPN status sync - client %s details: realAddr=%s, virtAddr=%s",
						clientName, realAddress, virtualAddress)
				}

				if err := clientRepo.UpdateConnectionStatus(ctx, client.ID, statusUpdate); err != nil {
					logger.Error("Failed to mark client %s as connected: %v", clientName, err)
				} else {
					logger.Info("OpenVPN status sync - marked client %s as connected (realAddr=%s)", clientName, realAddress)
					connectedCount++

					// Broadcast connection to frontend
					g.broadcastOpenVPNClientConnected(iface.ID, iface.InterfaceName, clientName, clientName, realAddress, virtualAddress)
				}
			}
		}

		// PART 3: Update last_ref for clients that are already connected and still in the agent's list
		// This prevents the grace period timeout from marking them as disconnected
		for _, client := range connectedClients {
			clientName := client.ClientName
			if client.CertificateCN != nil && *client.CertificateCN != "" {
				clientName = *client.CertificateCN
			}

			if connectedSet[clientName] {
				// Client is still connected - update last_ref to keep it alive
				if err := clientRepo.UpdateLastRef(ctx, client.ID); err != nil {
					logger.Error("Failed to update last_ref for client %s: %v", clientName, err)
				}
			}
		}
	}

	if disconnectedCount > 0 || connectedCount > 0 {
		logger.Info("OpenVPN status sync for agent %s: %d connected, %d disconnected", agent.ID, connectedCount, disconnectedCount)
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
	logger.Info("[OpenVPN] Broadcast interface status: %s -> %s", interfaceName, status)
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
	logger.Info("[OpenVPN] Broadcast client connected: %s on %s", clientName, interfaceName)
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
	logger.Info("[OpenVPN] Broadcast client disconnected: %s from %s", clientName, interfaceName)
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

// parseConnectedSince parses OpenVPN connected_since timestamp string to *time.Time
// OpenVPN format is typically: "2025-12-28 17:05:30"
func parseConnectedSince(s string) *time.Time {
	if s == "" {
		return nil
	}

	// Try common OpenVPN formats
	formats := []string{
		"2006-01-02 15:04:05",     // OpenVPN default
		"Mon Jan 2 15:04:05 2006", // ctime format
		time.RFC3339,              // ISO 8601
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return &t
		}
	}

	return nil
}

// nilIfZeroFloat returns nil for zero-value floats (to store NULL in DB),
// or a pointer to the value for non-zero latency/packet_loss measurements.
func nilIfZeroFloat(v float64) interface{} {
	if v == 0 {
		return nil
	}
	return v
}
