package main

import (
	"context"
	"net"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// clientSubnetsForAgent returns the client networks (IPv4 and IPv6) of the
// agent's client-facing interfaces, normalised to network addresses and
// deduplicated. A lookup error yields an empty list: the agent then keeps its
// per-client rules only, as before this list existed.
func (g *Gateway) clientSubnetsForAgent(ctx context.Context, agentID string) []string {
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return []string{}
	}
	rows, err := repository.NewNetworkAccessSyncSQL(g.dbManager.GetDB()).ListClientSubnetSourcesRows(ctx, agentID)
	if err != nil {
		logger.Warning("Failed to list client subnets for agent %s: %v", agentID, err)
		return []string{}
	}
	defer func() { _ = rows.Close() }()

	var raw []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			logger.Warning("Failed to scan client subnet for agent %s: %v", agentID, err)
			return []string{}
		}
		raw = append(raw, v)
	}
	if err := rows.Err(); err != nil {
		logger.Warning("Failed to read client subnets for agent %s: %v", agentID, err)
		return []string{}
	}
	return normalizeClientSubnets(raw)
}

// normalizeClientSubnets parses comma-separated CIDR lists such as
// "10.8.0.1/24,fd42:8::1/64" into network CIDRs ("10.8.0.0/24",
// "fd42:8::/64"). Entries that are not CIDRs, and host routes (/32, /128,
// which name a single address, not a client pool), are skipped.
func normalizeClientSubnets(values []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			_, ipNet, err := net.ParseCIDR(strings.TrimSpace(part))
			if err != nil {
				continue
			}
			ones, bits := ipNet.Mask.Size()
			if ones == bits {
				continue
			}
			if s := ipNet.String(); !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}
