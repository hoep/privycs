package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/netip"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// WireGuard sends a packet to a peer only if the peer's AllowedIPs contain its
// destination. An assigned route through a tunnel therefore also needs its
// destination on the peer that is its next hop. What was added for a route is
// recorded in assigned_peer_networks, so that exactly this is taken away again
// and never a network somebody entered.

// syncAssignedPeerNetworks brings the peers of a site in line with the routes
// assigned to it.
func (g *Gateway) syncAssignedPeerNetworks(ctx context.Context, agentID string) {
	if g.connectionPool == nil || g.connectionPool.GetDB() == nil {
		return
	}
	g.assignedRoutes.peerMu.Lock()
	defer g.assignedRoutes.peerMu.Unlock()
	kept, reported := g.assignedRoutes.kept(agentID)
	if !reported {
		return
	}
	db := g.connectionPool.GetDB()
	assigned, err := (&RoutingRepository{connectionPool: g.connectionPool}).GetAssignedRoutesForAgent(ctx, agentID)
	if err != nil {
		logger.Error("Assigned routes of agent %s not readable: %v", agentID, err)
		return
	}
	// Where a site has its own route to a destination, the tunnel must not get
	// it: wg-quick would add a route for it that beats the site's own.
	routes := assigned[:0]
	for _, r := range assigned {
		if !kept[assignedRouteKey(r.AssignmentID.String(), r.DestinationCIDR)] {
			routes = append(routes, r)
		}
	}
	peers, err := listAssignedRoutePeers(ctx, db, agentID)
	if err != nil {
		logger.Error("Peers of agent %s not readable: %v", agentID, err)
		return
	}
	if len(routes) == 0 && !anyAssignedNetworks(peers) {
		g.assignedRoutes.setPeers(agentID, nil)
		return
	}

	wanted, problems := planAssignedPeerNetworks(routes, peers)
	for _, p := range peers {
		if len(wanted[p.id]) == 0 && len(p.assigned) == 0 {
			continue
		}
		if err := g.applyAssignedPeerNetworks(ctx, db, p, wanted[p.id]); err != nil {
			problem, known := "the tunnel does not accept this destination: "+err.Error(), len(wanted[p.id]) > 0
			for _, w := range wanted[p.id] {
				known = known && g.assignedRoutes.peerProblem(agentID, w.key) == problem
				problems[w.key] = problem
			}
			if !known { // tried again every minute; said once
				logger.Warning("Peer %d of agent %s: networks of its assigned routes not applied: %v", p.id, agentID, err)
			}
		}
	}
	g.assignedRoutes.setPeers(agentID, problems)
}

// assignedRoutePeer is a peer an assigned route can use as its next hop.
type assignedRoutePeer struct {
	id            int
	name          string
	interfaceName string
	hosts         []netip.Addr
	allowed       []string
	assigned      []string
}

type assignedPeerNetwork struct {
	key  string // of the route it is for
	cidr string
}

func anyAssignedNetworks(peers []assignedRoutePeer) bool {
	for _, p := range peers {
		if len(p.assigned) > 0 {
			return true
		}
	}
	return false
}

func listAssignedRoutePeers(ctx context.Context, db *sql.DB, agentID string) ([]assignedRoutePeer, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT p.id, COALESCE(NULLIF(p.peer_name, ''), 'peer ' || p.id), i.interface_name,
		       COALESCE(p.allowed_ips, ''), COALESCE(p.wg_interface_ip, ''),
		       COALESCE((SELECT string_agg(a.network_cidr::text, ',') FROM assigned_peer_networks a WHERE a.peer_id = p.id), '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE i.agent_id = $1 AND COALESCE(i.interface_role, '') <> 'overlay_providers'
		ORDER BY p.id`, agentID)
	var peers []assignedRoutePeer
	err = readRows(rows, err, func() error {
		var p assignedRoutePeer
		var allowed, tunnelIP, assigned string
		if err := rows.Scan(&p.id, &p.name, &p.interfaceName, &allowed, &tunnelIP, &assigned); err != nil {
			return err
		}
		p.allowed, p.assigned = splitCommaList(allowed), splitCommaList(assigned)
		hosts, _ := splitWGEntries(p.allowed)
		for _, h := range append(splitCommaList(tunnelIP), hosts...) {
			if a, err := parseWGPrefix(h); err == nil {
				p.hosts = append(p.hosts, a.Addr())
			}
		}
		peers = append(peers, p)
		return nil
	})
	return peers, err
}

// planAssignedPeerNetworks finds the peer behind each route. A route whose
// interface is no WireGuard interface of the site, or whose next hop is no
// peer while no interface is named, does not go through a tunnel.
func planAssignedPeerNetworks(routes []AgentRouteExpanded, peers []assignedRoutePeer) (map[int][]assignedPeerNetwork, map[string]string) {
	wanted, problems := map[int][]assignedPeerNetwork{}, map[string]string{}
	for _, r := range routes {
		key := assignedRouteKey(r.AssignmentID.String(), r.DestinationCIDR)
		iface := derefString(r.InterfaceName)
		var hop netip.Addr
		if p, err := parseWGPrefix(derefString(r.Gateway)); err == nil {
			hop = p.Addr()
		}
		var onInterface, match []assignedRoutePeer
		for _, p := range peers {
			if iface != "" && p.interfaceName != iface {
				continue
			}
			if iface != "" {
				onInterface = append(onInterface, p)
			}
			for _, h := range p.hosts {
				if hop.IsValid() && h == hop {
					match = append(match, p)
					break
				}
			}
		}
		if len(match) == 0 && !hop.IsValid() && len(onInterface) == 1 {
			match = onInterface
		}
		if len(match) == 0 {
			if len(onInterface) > 0 {
				problems[key] = "no peer on " + iface + " has the next hop as its address, so the tunnel does not accept this destination"
			}
			continue
		}
		peer, owner := match[0], ""
		for _, p := range peers {
			if p.interfaceName != peer.interfaceName || p.id == peer.id {
				continue
			}
			for _, e := range withoutWGEntries(p.allowed, p.assigned) {
				if wgEntryKey(e) == wgEntryKey(r.DestinationCIDR) {
					owner = p.name
				}
			}
		}
		if owner != "" {
			problems[key] = fmt.Sprintf("the tunnel sends this destination to %s", owner)
			continue
		}
		wanted[peer.id] = append(wanted[peer.id], assignedPeerNetwork{key: key, cidr: wgEntryKey(r.DestinationCIDR)})
	}
	return wanted, problems
}

// applyAssignedPeerNetworks changes one peer, first on its site, then in the
// database.
func (g *Gateway) applyAssignedPeerNetworks(ctx context.Context, db *sql.DB, p assignedRoutePeer, wanted []assignedPeerNetwork) error {
	defer lockWGPeer(p.id)()
	cur, err := loadWGPeerTunnel(ctx, db, p.id)
	if err != nil {
		return err
	}
	var want []string
	for _, w := range wanted {
		want = append(want, w.cidr)
	}
	// Entered by hand in the meantime: not ours to take away.
	obsolete := withoutWGEntries(withoutWGEntries(p.assigned, want), splitCommaList(cur.peerNetworks))
	missing := withoutWGEntries(want, cur.allowedIPs)

	next := cur
	next.allowedIPs = append(withoutWGEntries(cur.allowedIPs, obsolete), missing...)
	if len(next.allowedIPs) == 0 {
		return fmt.Errorf("the peer would be left without any address")
	}
	if !sameWGEntries(next.allowedIPs, cur.allowedIPs) {
		if _, err := g.changeWGPeerOnSite(cur, next); err != nil {
			return err
		}
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE wireguard_peers SET allowed_ips = $1, updated_at = now() WHERE id = $2 AND allowed_ips IS DISTINCT FROM $1`,
		strings.Join(next.allowedIPs, ","), p.id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM assigned_peer_networks WHERE peer_id = $1 AND NOT (network_cidr = ANY(string_to_array($2, ',')::cidr[]))`,
		p.id, strings.Join(want, ",")); err != nil {
		return err
	}
	for _, cidr := range missing {
		if _, err := tx.ExecContext(ctx, `INSERT INTO assigned_peer_networks (peer_id, network_cidr) VALUES ($1, $2) ON CONFLICT DO NOTHING`, p.id, cidr); err != nil {
			return err
		}
	}
	return tx.Commit()
}
