package main

import (
	"context"
	"encoding/json"
	"net"
	"net/url"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// handleAgentPublicEndpointsReport stores the public addresses an agent
// reports over its authenticated WebSocket.
//
// The agent only knows the addresses on its own uplink. Behind NAT it has no
// public IPv4, so the gateway takes the address the connection arrives from.
// When that is private too (the agent runs on the gateway host or in its LAN),
// the console host name from the config is resolved: clients reach the site
// through the same address.
//
// An endpoint configuration an admin set (managed_by_gateway) is never
// overwritten, and only the IP fields are written.
func (g *Gateway) handleAgentPublicEndpointsReport(agent *AgentConnection, msg GatewayMessage) {
	if agent == nil || !agent.Authenticated || agent.ID == "" {
		logger.Warning("public_endpoints_report from unauthenticated connection %s ignored", agentRemote(agent))
		return
	}
	reported4, _ := msg.Data["public_ipv4"].(string)
	reported6, _ := msg.Data["public_ipv6"].(string)

	consoleIPs := resolveConsoleHostIPs(consoleBaseURLFromConfig(privycsConfigPath()))
	ipv4, ipv6 := choosePublicEndpoints(reported4, reported6, agent.ClientIP, consoleIPs)
	if ipv4 == "" && ipv6 == "" {
		logger.Info("Agent %s: no public address found (reported %q/%q, connection from %s); keeping stored endpoints",
			agent.ID, reported4, reported6, agent.ClientIP)
		return
	}
	if g.dbManager == nil {
		return
	}
	repo := repository.NewAgentConfigEndpointsSQL(g.dbManager.GetDB())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if endpointConfigManagedByAdmin(repo, ctx, agent.ID) {
		logger.Info("Agent %s: endpoint configuration is set by an admin; auto-detected %q/%q not applied", agent.ID, ipv4, ipv6)
		return
	}
	_ = repo.EnsureAgentConfiguration(ctx, agent.ID)
	if err := repo.UpdateAgentPublicIPs(ctx, agent.ID, ipv4, ipv6); err != nil {
		logger.Error("Agent %s: failed to store public endpoints: %v", agent.ID, err)
		return
	}
	logger.Info("Agent %s: public endpoints stored: IPv4=%q IPv6=%q", agent.ID, ipv4, ipv6)
}

func agentRemote(a *AgentConnection) string {
	if a == nil {
		return ""
	}
	return a.RemoteAddr
}

// endpointConfigManagedByAdmin reports whether the endpoint module carries
// managed_by_gateway=true, i.e. an admin set the endpoints in the console.
func endpointConfigManagedByAdmin(repo *repository.AgentConfigEndpointsSQL, ctx context.Context, agentID string) bool {
	var desired string
	if err := repo.GetEndpointModuleDesiredStateRow(ctx, agentID).Scan(&desired); err != nil {
		return false
	}
	var cfg map[string]interface{}
	if json.Unmarshal([]byte(desired), &cfg) != nil {
		return false
	}
	managed, _ := cfg["managed_by_gateway"].(bool)
	return managed
}

// choosePublicEndpoints picks, per family, the first public address from the
// agent's own report, the connection's source address and the console host.
func choosePublicEndpoints(reported4, reported6, clientIP string, consoleIPs []net.IP) (ipv4, ipv6 string) {
	candidates := []net.IP{net.ParseIP(reported4), net.ParseIP(reported6), net.ParseIP(clientIP)}
	candidates = append(candidates, consoleIPs...)
	for _, ip := range candidates {
		if !isPublicEndpointIP(ip) {
			continue
		}
		if ip.To4() != nil {
			if ipv4 == "" {
				ipv4 = ip.String()
			}
		} else if ipv6 == "" {
			ipv6 = ip.String()
		}
	}
	return ipv4, ipv6
}

// resolveConsoleHostIPs resolves the host of the console URL. An empty or
// unparsable URL, or a lookup failure, yields nothing.
func resolveConsoleHostIPs(consoleURL string) []net.IP {
	if consoleURL == "" {
		return nil
	}
	u, err := url.Parse(consoleURL)
	if err != nil || u.Hostname() == "" {
		return nil
	}
	if ip := net.ParseIP(u.Hostname()); ip != nil {
		return []net.IP{ip}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, u.Hostname())
	if err != nil {
		return nil
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, a := range addrs {
		ips = append(ips, a.IP)
	}
	return ips
}

var endpointCGNATRange = &net.IPNet{IP: net.IPv4(100, 64, 0, 0), Mask: net.CIDRMask(10, 32)}

// isPublicEndpointIP reports whether ip is globally routable unicast: not
// private (RFC 1918, ULA), loopback, link-local or CGNAT (RFC 6598).
func isPublicEndpointIP(ip net.IP) bool {
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	if v4 := ip.To4(); v4 != nil && endpointCGNATRange.Contains(v4) {
		return false
	}
	return true
}
