package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"strings"
	"time"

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

	db := g.dbManager.GetDB()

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

	// Upsert interface using existing table schema
	_, err := db.ExecContext(context.Background(), `
		INSERT INTO openvpn_interfaces (
			agent_id, interface_name, config_file_path, config_file_mtime,
			status, listen_port, protocol, device_type,
			server_network, management_port, max_clients,
			cipher, auth_digest, keepalive_interval, keepalive_timeout,
			push_dns, push_routes, client_to_client, duplicate_cn,
			persist_key, persist_tun, compress, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24)
		ON CONFLICT (agent_id, interface_name) DO UPDATE SET
			config_file_path = EXCLUDED.config_file_path,
			config_file_mtime = EXCLUDED.config_file_mtime,
			status = EXCLUDED.status,
			listen_port = EXCLUDED.listen_port,
			protocol = EXCLUDED.protocol,
			device_type = EXCLUDED.device_type,
			server_network = EXCLUDED.server_network,
			management_port = EXCLUDED.management_port,
			max_clients = EXCLUDED.max_clients,
			cipher = EXCLUDED.cipher,
			auth_digest = EXCLUDED.auth_digest,
			keepalive_interval = EXCLUDED.keepalive_interval,
			keepalive_timeout = EXCLUDED.keepalive_timeout,
			push_dns = EXCLUDED.push_dns,
			push_routes = EXCLUDED.push_routes,
			client_to_client = EXCLUDED.client_to_client,
			duplicate_cn = EXCLUDED.duplicate_cn,
			persist_key = EXCLUDED.persist_key,
			persist_tun = EXCLUDED.persist_tun,
			compress = EXCLUDED.compress,
			updated_at = EXCLUDED.updated_at`,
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
