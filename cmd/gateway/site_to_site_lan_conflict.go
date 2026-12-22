package main

import (
	"context"
	"fmt"
	"strings"
)

// checkS2SLANsFreeOnPeerSites rejects a link whose LAN networks for one site
// are already in use on the other site. Each site routes the other site's LAN
// networks into the tunnel, so a network the receiving site already has (a
// VPN interface network or a host network it reported) is never reached over
// the link: the site keeps sending that traffic to its own interface while
// the link still shows as connected.
//
// An agent ID of "" (external device side) skips that side. excludeA/excludeB
// are the link's own WireGuard interface IDs on edit (0 on create): a site
// may list the link's own tunnel network among its LAN networks.
func (h *SiteToSiteWizardHandler) checkS2SLANsFreeOnPeerSites(ctx context.Context, a, b quickLinkSide, agentA, agentB string, excludeA, excludeB int) error {
	if err := h.checkS2SLANsFreeOnSite(ctx, "Site A", "Site B", a.LANNetworks, agentB, excludeB); err != nil {
		return err
	}
	return h.checkS2SLANsFreeOnSite(ctx, "Site B", "Site A", b.LANNetworks, agentA, excludeA)
}

func (h *SiteToSiteWizardHandler) checkS2SLANsFreeOnSite(ctx context.Context, from, to string, lans []string, agentID string, excludeIfaceID int) error {
	if agentID == "" || h.gateway == nil || h.gateway.dbManager == nil {
		return nil
	}
	for _, n := range lans {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		err := h.gateway.validateSubnetAvailable(ctx, agentID, "wireguard", excludeIfaceID, n)
		if err == nil {
			err = h.gateway.checkSubnetAgainstAgentHostNetworks(ctx, agentID, n)
		}
		if err != nil {
			return fmt.Errorf("%s network %s is already in use on %s (%v); %s would not reach it over this link", from, n, to, err, to)
		}
	}
	return nil
}
