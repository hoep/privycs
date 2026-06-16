package main

import (
	"context"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Suricata alert SrcIP suppression.
//
// The CrowdSec whitelist is, by design, a *ban* suppression list: it only stops
// a matching IP from being auto-banned, not from generating IDS alerts. For a
// trusted source (most importantly the host's own public IPv4/IPv6, which trips
// ET rules on its own traffic) operators expect the whitelist to silence the
// alert too. This wires the whitelist into the alert-ingestion path so that an
// alert whose SOURCE IP is whitelisted for the agent is dropped before it is
// stored, auto-ban-evaluated or broadcast.
//
// Only the SOURCE IP is checked -- never the destination -- because the agent
// host is the destination of every genuine inbound attack; suppressing by
// destination would hide all real attacks. Removing the whitelist entry makes
// the alerts reappear, so the whitelist itself is the control (no separate
// flag). Results are cached per agent for a short TTL so this stays cheap on
// the hot alert path.

const suricataSrcWhitelistTTL = 60 * time.Second

type srcWhitelistEntry struct {
	nets    []*net.IPNet
	expires time.Time
}

type srcWhitelistCache struct {
	mu       sync.RWMutex
	perAgent map[string]*srcWhitelistEntry
}

var suricataSrcWhitelistCache = &srcWhitelistCache{perAgent: make(map[string]*srcWhitelistEntry)}

func (c *srcWhitelistCache) get(agentID string) ([]*net.IPNet, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.perAgent[agentID]
	if !ok || time.Now().After(e.expires) {
		return nil, false
	}
	return e.nets, true
}

func (c *srcWhitelistCache) set(agentID string, nets []*net.IPNet) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.perAgent[agentID] = &srcWhitelistEntry{nets: nets, expires: time.Now().Add(suricataSrcWhitelistTTL)}
}

// loadAgentWhitelistNets reads the active whitelist entries for an agent and
// parses them into IP networks (single IPs become /32 or /128). On error it
// returns an empty, non-nil slice (fail-open: do not suppress).
func (g *Gateway) loadAgentWhitelistNets(agentID string) []*net.IPNet {
	whitelistRepo := repository.NewWhitelistRepository(g.dbManager.GetDB)
	entries, err := whitelistRepo.GetActiveEntries(context.Background(), agentID)
	if err != nil {
		logger.Warning("suricata src-whitelist: failed to load entries for %s: %v", agentID, err)
		return []*net.IPNet{}
	}

	nets := make([]*net.IPNet, 0, len(entries))
	for _, e := range entries {
		cidr := e.CIDRNotation
		if !strings.Contains(cidr, "/") {
			ip := net.ParseIP(cidr)
			if ip == nil {
				continue
			}
			if ip.To4() != nil {
				cidr += "/32"
			} else {
				cidr += "/128"
			}
		}
		if _, n, err := net.ParseCIDR(cidr); err == nil {
			nets = append(nets, n)
		}
	}
	return nets
}

// isSuricataSrcWhitelisted reports whether srcIP is covered by an active
// whitelist entry for the agent (cached per agent for a short TTL).
func (g *Gateway) isSuricataSrcWhitelisted(agentID, srcIP string) bool {
	ip := net.ParseIP(srcIP)
	if ip == nil {
		return false
	}

	nets, ok := suricataSrcWhitelistCache.get(agentID)
	if !ok {
		nets = g.loadAgentWhitelistNets(agentID)
		suricataSrcWhitelistCache.set(agentID, nets)
	}

	for _, n := range nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}
