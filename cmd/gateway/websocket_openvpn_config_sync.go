package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// OpenVPNInterfaceSyncPayload represents OpenVPN interface config sync data from agent
type OpenVPNInterfaceSyncPayload struct {
	Name            string   `json:"name"`
	ConfigFilePath  string   `json:"config_file_path"`
	ConfigFileMTime int64    `json:"config_file_mtime"`
	Status          string   `json:"status"`
	Port            int      `json:"port"`
	Protocol        string   `json:"protocol"`
	Device          string   `json:"device"`
	DeviceName      string   `json:"device_name"`
	ServerNetwork   string   `json:"server_network"`
	ServerNetmask   string   `json:"server_netmask"`
	ManagementPort  int      `json:"management_port"`
	MaxClients      int      `json:"max_clients"`
	Cipher          string   `json:"cipher"`
	Auth            string   `json:"auth"`
	TLSAuth         bool     `json:"tls_auth"`
	CompLZO         bool     `json:"comp_lzo"`
	PersistKey      bool     `json:"persist_key"`
	PersistTun      bool     `json:"persist_tun"`
	Keepalive       string   `json:"keepalive"`
	DNSServers      []string `json:"dns_servers"`
	Routes          []string `json:"routes"`
	ClientToClient  bool     `json:"client_to_client"`
	DuplicateCN     bool     `json:"duplicate_cn"`
}

// handleOpenVPNConfigSync processes OpenVPN config sync from agent
func (g *Gateway) handleOpenVPNConfigSync(agent *AgentConnection, msg GatewayMessage) {
	// Extract interfaces array from message data
	interfacesRaw, ok := msg.Data["interfaces"]
	if !ok {
		logger.Error("OpenVPN config sync from agent %s missing interfaces field", agent.ID)
		return
	}

	interfacesList, ok := interfacesRaw.([]interface{})
	if !ok {
		logger.Error("OpenVPN config sync interfaces field is not an array from agent %s", agent.ID)
		return
	}

	count := 0
	for _, ifaceRaw := range interfacesList {
		ifaceMap, ok := ifaceRaw.(map[string]interface{})
		if !ok {
			continue
		}

		payload, err := convertToOpenVPNSyncPayload(ifaceMap)
		if err != nil {
			logger.Error("Failed to parse OpenVPN interface: %v", err)
			continue
		}

		// Store interface in database
		if err := g.storeOpenVPNInterface(agent.ID, payload); err != nil {
			logger.Error("Failed to store OpenVPN interface %s from agent %s: %v",
				payload.Name, agent.ID, err)
			continue
		}

		count++
	}

	logger.Info("Synced %d OpenVPN interfaces from agent %s", count, agent.ID)
}

// convertToOpenVPNSyncPayload converts map data to OpenVPNInterfaceSyncPayload
func convertToOpenVPNSyncPayload(data map[string]interface{}) (*OpenVPNInterfaceSyncPayload, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal data: %w", err)
	}

	var payload OpenVPNInterfaceSyncPayload
	if err := json.Unmarshal(jsonData, &payload); err != nil {
		return nil, fmt.Errorf("failed to unmarshal to OpenVPNInterfaceSyncPayload: %w", err)
	}

	return &payload, nil
}

// storeOpenVPNInterface stores OpenVPN interface configuration in database
func (g *Gateway) storeOpenVPNInterface(agentID string, payload *OpenVPNInterfaceSyncPayload) error {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return fmt.Errorf("database manager not available")
	}

	// Parse keepalive into interval and timeout (format: "10 120")
	var keepaliveInterval, keepaliveTimeout int
	if payload.Keepalive != "" {
		parts := strings.Fields(payload.Keepalive)
		if len(parts) >= 2 {
			_, _ = fmt.Sscanf(parts[0], "%d", &keepaliveInterval)
			_, _ = fmt.Sscanf(parts[1], "%d", &keepaliveTimeout)
		}
	}

	// Determine compress setting from comp_lzo
	compress := ""
	if payload.CompLZO {
		compress = "lzo"
	}

	// A sync the agent sent before it processed a delete still lists the
	// interface. Its upsert re-inserted the row the delete had just removed,
	// and no later sync removes it (syncs never delete), so the deleted
	// interface came back as an inactive leftover. Do not re-create a row
	// while a delete of that interface is in flight or just completed.
	if g.openvpnDeleteRecentlyRequested(agentID, payload.Name) {
		exists, existsErr := repository.NewOpenVPNSQL(g.dbManager.GetDB()).InterfaceExists(context.Background(), agentID, payload.Name)
		if existsErr == nil && !exists {
			logger.Info("OpenVPN config sync: not re-creating %s on %s, a delete of it is in progress", payload.Name, agentID)
			return nil
		}
	}

	// Upsert interface using existing table schema
	err := repository.NewOpenVPNSQL(g.dbManager.GetDB()).UpsertInterfaceFromSync(context.Background(),
		agentID, payload.Name, payload.ConfigFilePath, payload.ConfigFileMTime,
		payload.Status, payload.Port, payload.Protocol, payload.Device,
		payload.ServerNetwork, payload.ManagementPort, payload.MaxClients,
		payload.Cipher, payload.Auth, keepaliveInterval, keepaliveTimeout,
		pq.Array(payload.DNSServers), pq.Array(payload.Routes), payload.ClientToClient, payload.DuplicateCN,
		payload.PersistKey, payload.PersistTun, compress, time.Now(), time.Now(),
	)

	if err != nil {
		return fmt.Errorf("failed to upsert OpenVPN interface: %w", err)
	}

	// Ensure VPN network entry exists for this interface's server_network
	if payload.ServerNetwork != "" {
		go g.ensureVPNNetwork(context.Background(), "OpenVPN", payload.Name, payload.ServerNetwork, agentID)
	}

	return nil
}

// openvpnDeleteRecentWindow is how long after a delete request a config sync
// may still carry the deleted interface (it was sent before the agent acted).
const openvpnDeleteRecentWindow = time.Minute

// openvpnDeleteRecentlyRequested reports whether a delete of this OpenVPN
// interface is in flight on the agent, or was requested within the window.
func (g *Gateway) openvpnDeleteRecentlyRequested(agentID, interfaceName string) bool {
	if g.commandTracker == nil {
		return false
	}
	for _, cmd := range g.commandTracker.GetAgentCommands(agentID) {
		if cmd.CommandType != CommandTypeOpenVPNInterfaceDelete {
			continue
		}
		if name, _ := cmd.Payload["interface_name"].(string); name != interfaceName {
			continue
		}
		if !cmd.IsTerminal() || time.Since(cmd.CreatedAt) < openvpnDeleteRecentWindow {
			return true
		}
	}
	return false
}
