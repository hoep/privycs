package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// findIPSecConnectionOfClient finds the stored connection of a client the site
// names by interface and IKE identity. sql.ErrNoRows: there is none.
func (g *Gateway) findIPSecConnectionOfClient(ctx context.Context, agentID, interfaceName, remoteID string) (int, sql.NullString, error) {
	var id int
	var storedVIP sql.NullString
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())

	// Strategy 1: interface name + remote_id (most precise)
	err := repo.FindConnectionForDisconnectByRemoteIDRow(ctx, interfaceName, agentID, remoteID).Scan(&id, &storedVIP)

	if errors.Is(err, sql.ErrNoRows) && remoteID != "" {
		// Strategy 2: connection_name containing the remote_id prefix
		remoteUser := remoteID
		if atIdx := strings.Index(remoteID, "@"); atIdx > 0 {
			remoteUser = remoteID[:atIdx]
		}
		err = repo.FindConnectionForDisconnectByConnectionNameRow(ctx, interfaceName, agentID, remoteUser).Scan(&id, &storedVIP)
	}
	if errors.Is(err, sql.ErrNoRows) && remoteID != "" {
		// Strategy 2b: certificate CN from the DN. See the connect handler.
		if cn := services.ExtractCNFromDN(remoteID); cn != "" {
			err = repo.FindConnectionForDisconnectByCertCNRow(ctx, interfaceName, agentID, cn).Scan(&id, &storedVIP)
		}
	}
	if errors.Is(err, sql.ErrNoRows) {
		// Strategy 3: the interface's only connection (single-client case)
		err = repo.FindOnlyConnectionForDisconnectOnInterfaceRow(ctx, interfaceName, agentID, remoteID).Scan(&id, &storedVIP)
	}
	return id, storedVIP, err
}

// handleIPSecLiveClients takes the list of connected clients a site sends once
// after each login. A client that left while the site had no connection to the
// gateway is reported nowhere else: it stayed "connected", with its routing.
func (g *Gateway) handleIPSecLiveClients(agent *AgentConnection, msg GatewayMessage) {
	clients, ok := msg.Data["clients"].([]interface{})
	if !ok || g.dbManager == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	live := make(map[int]bool, len(clients))
	for _, raw := range clients {
		c, _ := raw.(map[string]interface{})
		name, _ := c["connection_name"].(string)
		remoteID, _ := c["remote_id"].(string)
		id, _, err := g.findIPSecConnectionOfClient(ctx, agent.ID, g.ipsecInterfaceOfConnection(ctx, agent.ID, name), remoteID)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			logger.Error("IPSec clients of %s not compared: %v", agent.ID, err)
			return
		}
		live[id] = true
	}

	stored, err := repository.NewIPSecSQL(g.dbManager.GetDB()).ConnectedClientsOfAgent(ctx, agent.ID)
	if err != nil {
		logger.Error("IPSec clients of %s not compared: %v", agent.ID, err)
		return
	}
	for _, c := range stored {
		if live[c.ID] {
			continue
		}
		logger.Info("IPSec client %s on %s left while the site was not connected", c.RemoteID, c.InterfaceName)
		g.handleIPSecClientDisconnected(agent, GatewayMessage{
			Type: "ipsec_client_disconnected",
			Data: map[string]interface{}{
				"connection_name":        c.InterfaceName,
				"remote_id":              c.RemoteID,
				"client_virtual_ip":      stripHostPrefix(c.VirtualIP),
				"client_virtual_ip_ipv6": stripHostPrefix(c.VirtualIPv6),
			},
		})
	}
}
