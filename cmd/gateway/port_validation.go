package main

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"
)

// validatePortAvailable checks that a listen port and management port are not
// already in use by another interface on the same agent. Checks across all
// three protocol tables (WireGuard, OpenVPN, IPSec) to prevent cross-protocol
// port conflicts.
//
// excludeID: interface ID to exclude from the check (for updates, 0 for creates)
func (g *Gateway) validatePortAvailable(ctx context.Context, agentID, protocol string, excludeID, listenPort int) error {
	db := g.dbManager.GetDB()

	// Check WireGuard interfaces
	var wgConflict int
	err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM wireguard_interfaces
		WHERE agent_id = $1 AND listen_port = $2 AND id != $3
	`, agentID, listenPort, excludeID).Scan(&wgConflict)
	if err == nil && wgConflict > 0 {
		logger.Warning("Port %d already used by WireGuard interface on agent %s", listenPort, agentID)
		return fmt.Errorf("port %d is already in use by a WireGuard interface on this agent", listenPort)
	}

	// Check OpenVPN interfaces (listen_port AND management_port)
	var ovpnConflict int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM openvpn_interfaces
		WHERE agent_id = $1 AND (listen_port = $2 OR management_port = $2) AND id != $3
	`, agentID, listenPort, excludeID).Scan(&ovpnConflict)
	if err == nil && ovpnConflict > 0 {
		logger.Warning("Port %d already used by OpenVPN interface on agent %s", listenPort, agentID)
		return fmt.Errorf("port %d is already in use by an OpenVPN interface on this agent", listenPort)
	}

	// Check IPSec interfaces
	var ipsecConflict int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM ipsec_interfaces
		WHERE agent_id = $1 AND listen_port = $2 AND id != $3
	`, agentID, listenPort, excludeID).Scan(&ipsecConflict)
	if err == nil && ipsecConflict > 0 {
		logger.Warning("Port %d already used by IPSec interface on agent %s", listenPort, agentID)
		return fmt.Errorf("port %d is already in use by an IPSec interface on this agent", listenPort)
	}

	return nil
}

// findNextFreeListenPort finds the next available port starting from startPort
// by checking all three protocol tables on the agent.
//
// The empty protocol arg is intentional: this helper just wants "any free
// port across all tables", with no self-exclusion needed (we're picking a
// brand-new port, not editing an existing interface). If validatePortAvailable
// ever grows protocol-specific behaviour that requires self-exclusion, this
// callsite would need to either pass the right protocol or accept that
// per-protocol exclusion is skipped here.
func (g *Gateway) findNextFreeListenPort(ctx context.Context, agentID string, startPort int) int {
	for port := startPort; port < startPort+100; port++ {
		if err := g.validatePortAvailable(ctx, agentID, "", 0, port); err == nil {
			return port
		}
	}
	return startPort + 100 // fallback
}
