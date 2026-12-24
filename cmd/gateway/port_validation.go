package main

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// validatePortAvailable checks that a listen port and management port are not
// already in use by another interface on the same agent. Checks across all
// three protocol tables (WireGuard, OpenVPN, IPSec) to prevent cross-protocol
// port conflicts.
//
// protocol names the table of the interface being checked ("wireguard",
// "openvpn", "ipsec"; "" when picking a port for nothing in particular).
// excludeID is that interface's own ID on updates (0 for creates). It only
// applies to the interface's own table: the three tables number their rows
// independently, so excluding the same ID from the other two tables hid a
// real conflict with an interface of another protocol that had the same ID.
//
// IPsec interfaces never conflict with each other: strongSwan (charon) owns
// the IKE and NAT-T sockets for all connections on the site, and the
// connections are told apart by their identities, not by port. Rejecting a
// second IPsec interface on port 500 made it impossible to create more than
// one IPsec interface per site.
func (g *Gateway) validatePortAvailable(ctx context.Context, agentID, protocol string, excludeID, listenPort int) error {
	portRepo := repository.NewPortValidationSQL(g.dbManager.GetDB())
	ownID := func(table string) int {
		if table == protocol {
			return excludeID
		}
		return 0
	}

	// Check WireGuard interfaces
	var wgConflict int
	err := portRepo.CountWGPortConflictRow(ctx, agentID, listenPort, ownID("wireguard")).Scan(&wgConflict)
	if err == nil && wgConflict > 0 {
		logger.Warning("Port %d already used by WireGuard interface on agent %s", listenPort, agentID)
		return fmt.Errorf("port %d is already in use by a WireGuard interface on this agent", listenPort)
	}

	// Check OpenVPN interfaces (listen_port AND management_port)
	var ovpnConflict int
	err = portRepo.CountOpenVPNPortConflictRow(ctx, agentID, listenPort, ownID("openvpn")).Scan(&ovpnConflict)
	if err == nil && ovpnConflict > 0 {
		logger.Warning("Port %d already used by OpenVPN interface on agent %s", listenPort, agentID)
		return fmt.Errorf("port %d is already in use by an OpenVPN interface on this agent", listenPort)
	}

	// Check published services: their redirect takes the packets before the
	// interface sees them.
	var published int
	err = portRepo.CountPublishedPortConflictRow(ctx, agentID, protocol, listenPort).Scan(&published)
	if err == nil && published > 0 {
		logger.Warning("Port %d already used by a published service on agent %s", listenPort, agentID)
		return fmt.Errorf("port %d is already in use by a published service on this site", listenPort)
	}

	// Check IPSec interfaces, unless the interface being checked is one.
	if protocol == "ipsec" {
		return nil
	}
	var ipsecConflict int
	err = portRepo.CountIPSecPortConflictRow(ctx, agentID, listenPort, 0).Scan(&ipsecConflict)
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
