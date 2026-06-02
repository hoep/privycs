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
