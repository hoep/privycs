package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// A published service that keeps the address of the visitor and whose target is
// at another site needs a way back through the site that publishes it. The two
// sites set it up inside their site-to-site tunnel, see
// cmd/agent/port_forward_return_tunnel.go. This file tells them which.

// portForwardTunnel is one end of the way between two sites.
type portForwardTunnel struct {
	ID        int    `json:"id"` // of the site-to-site interface on this side
	Interface string `json:"interface"`
	Local     string `json:"local"`
	Remote    string `json:"remote"`
}

// portForwardReturn tells a site of a target that another site publishes.
type portForwardReturn struct {
	ID       int               `json:"id"`
	Protocol string            `json:"protocol"`
	DestIP   string            `json:"dest_ip"`
	DestPort int               `json:"dest_port"`
	Tunnel   portForwardTunnel `json:"tunnel"`
}

// portForwardLink is a site-to-site link seen from one of its sites.
type portForwardLink struct {
	Remote     string // agent id of the other site
	near, far  portForwardTunnel
	farAddress []net.IP
	farLANs    []*net.IPNet
}

// portForwardLinks returns the links of a site to other sites that run an agent.
func portForwardLinks(ctx context.Context, db *sql.DB, agentID string) ([]portForwardLink, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT other.agent_id, near.id, near.interface_name, COALESCE(near.address, ''),
		       far.id, far.interface_name, COALESCE(far.address, ''), s.far_lans
		FROM (
			SELECT id, site_a_interface_id AS near_id, site_b_agent_id AS far_agent,
			       site_b_interface_id AS far_id, COALESCE(site_b_lan_networks, '') AS far_lans
			FROM site_to_site_links WHERE site_a_agent_id = $1 AND status <> 'deleted'
			UNION ALL
			SELECT id, site_b_interface_id, site_a_agent_id, site_a_interface_id, COALESCE(site_a_lan_networks, '')
			FROM site_to_site_links WHERE site_b_agent_id = $1 AND status <> 'deleted'
		) s
		JOIN wireguard_interfaces near ON near.id = s.near_id AND near.agent_id = $1
		JOIN wireguard_interfaces far ON far.id = s.far_id AND far.agent_id = s.far_agent
		JOIN agent_configurations other ON other.agent_id = s.far_agent
		WHERE s.far_agent <> $1
		ORDER BY near.id, far.id`, agentID)
	links := []portForwardLink{}
	err = readRows(rows, err, func() error {
		var link portForwardLink
		var nearAddress, farAddress, lans string
		if err := rows.Scan(&link.Remote, &link.near.ID, &link.near.Interface, &nearAddress,
			&link.far.ID, &link.far.Interface, &farAddress, &lans); err != nil {
			return err
		}
		near, far := firstIPv4(nearAddress), firstIPv4(farAddress)
		if near == "" || far == "" {
			return nil // the way back runs over IPv4
		}
		link.near.Local, link.near.Remote = near, far
		link.far.Local, link.far.Remote = far, near
		for _, entry := range strings.Split(farAddress, ",") {
			if ip, _, err := net.ParseCIDR(strings.TrimSpace(entry)); err == nil {
				link.farAddress = append(link.farAddress, ip)
			}
		}
		for _, entry := range strings.Split(lans, ",") {
			if _, network, err := net.ParseCIDR(strings.TrimSpace(entry)); err == nil {
				link.farLANs = append(link.farLANs, network)
			}
		}
		links = append(links, link)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("site-to-site links of %s: %w", agentID, err)
	}
	return links, nil
}

// firstIPv4 returns the first IPv4 address of a list like "10.0.0.1/24, fd00::1/64".
func firstIPv4(addresses string) string {
	for _, entry := range strings.Split(addresses, ",") {
		entry, _, _ = strings.Cut(strings.TrimSpace(entry), "/")
		if ip := net.ParseIP(entry); ip != nil && ip.To4() != nil {
			return entry
		}
	}
	return ""
}

// linkToTarget returns the link behind which an address is. The smallest network
// wins, as it does in routing.
func linkToTarget(links []portForwardLink, address string) *portForwardLink {
	target := net.ParseIP(address)
	if target == nil {
		return nil
	}
	var best *portForwardLink
	bestSize := -1
	for i := range links {
		for _, ip := range links[i].farAddress {
			if ip.Equal(target) {
				return &links[i]
			}
		}
		for _, network := range links[i].farLANs {
			if size, _ := network.Mask.Size(); network.Contains(target) && size > bestSize {
				best, bestSize = &links[i], size
			}
		}
	}
	return best
}

// targets returns the addresses a forward leads to.
func (f AgentPortForward) targets() []string {
	targets := []string{f.DestIP}
	if f.DestIPv6 != nil && *f.DestIPv6 != "" {
		targets = append(targets, *f.DestIPv6)
	}
	return targets
}

// tunnelsOf returns, by target address, the ways a forward needs to other sites.
func tunnelsOf(f AgentPortForward, links []portForwardLink) map[string]*portForwardLink {
	if !f.PreserveSource || !f.Enabled {
		return nil
	}
	tunnels := map[string]*portForwardLink{}
	for _, target := range f.targets() {
		if link := linkToTarget(links, target); link != nil {
			tunnels[target] = link
		}
	}
	return tunnels
}

// portForwardReturns returns the targets at a site that other sites publish.
func portForwardReturns(ctx context.Context, db *sql.DB, repo *AgentPortForwardsRepository, agentID string, links []portForwardLink) ([]portForwardReturn, error) {
	returns := []portForwardReturn{}
	done := map[string]bool{}
	for _, link := range links {
		publisher := link.Remote
		if done[publisher] {
			continue
		}
		done[publisher] = true
		forwards, err := repo.ListForAgent(ctx, publisher, true)
		if err != nil {
			return nil, err
		}
		var theirs []portForwardLink // read only if one of the forwards asks for it
		for _, f := range forwards {
			if !f.PreserveSource {
				continue
			}
			if theirs == nil {
				if theirs, err = portForwardLinks(ctx, db, publisher); err != nil {
					return nil, err
				}
			}
			ways := tunnelsOf(f, theirs)
			for _, target := range f.targets() {
				if way := ways[target]; way != nil && way.Remote == agentID {
					returns = append(returns, portForwardReturn{
						ID: f.ID, Protocol: f.Protocol, DestIP: target, DestPort: f.DestPort, Tunnel: way.far,
					})
				}
			}
		}
	}
	return returns, nil
}

// pushPortForwardsToLinkedSites sends the forwards again to the sites a site is
// linked to: what it publishes may need, or no longer need, a way back from them.
func (g *Gateway) pushPortForwardsToLinkedSites(agentID string) {
	if g.connectionPool == nil || g.connectionPool.GetDB() == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	links, err := portForwardLinks(ctx, g.connectionPool.GetDB(), agentID)
	if err != nil {
		logger.Error("Port forwards: %v", err)
		return
	}
	done := map[string]bool{}
	for _, link := range links {
		if !done[link.Remote] {
			g.syncPortForwardsToAgent(link.Remote)
		}
		done[link.Remote] = true
	}
}

// syncPortForwardsOfLink sends the forwards to both sites of a new or changed
// link: services published before may have their way back through it.
func (g *Gateway) syncPortForwardsOfLink(ctx context.Context, linkID string) {
	if g.connectionPool == nil || g.connectionPool.GetDB() == nil {
		return
	}
	var siteA, siteB string
	if err := g.connectionPool.GetDB().QueryRowContext(ctx,
		`SELECT site_a_agent_id, site_b_agent_id FROM site_to_site_links WHERE id = $1`, linkID).Scan(&siteA, &siteB); err != nil {
		logger.Error("Port forwards of link %s: %v", linkID, err)
		return
	}
	for _, agentID := range uniqueStrings(siteA, siteB) {
		if agentID != "" {
			g.syncPortForwardsToAgent(agentID)
		}
	}
}

// addReturnState puts what the site of the target says into the state of a
// published service.
func (g *Gateway) addReturnState(state *portForwardState, f AgentPortForward, links []portForwardLink) *portForwardState {
	if state == nil || !state.Success {
		return state
	}
	merged := *state
	for _, link := range tunnelsOf(f, links) {
		switch answer := g.portForwards.get(link.Remote, f.ID); {
		case answer == nil:
			merged.Note = fmt.Sprintf("waiting for %s, the site of the target, to set up the way back", link.Remote)
		case !answer.Success:
			merged.Success = false
			merged.Error = fmt.Sprintf("%s, the site of the target: %s", link.Remote, answer.Error)
		}
	}
	return &merged
}
