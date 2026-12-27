package main

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/hoep/privycs/cmd/gateway/workers"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// OpenVPN and IPSec devices change their exit by the rules WireGuard devices have
// (OverlayExitHealthRerouter and RoundRobinRotationWorker):
//
//   - an exit that is down is left at once, whatever the policy of the device is
//   - lowest latency and geo move to an exit that is at least 5 ms faster
//   - round robin takes the next exit of the region when the interval has passed

const betterExitMinGain = 5.0 // ms

// lookupAddress is replaced in tests.
var lookupAddress = func(address string) *GeoInfo { return NewGeoIPLookup().Lookup(address) }

// moveTunnelDevices goes through the connected OpenVPN and IPSec devices. With
// onlyDown it moves just those whose exit is down.
func (g *Gateway) moveTunnelDevices(ctx context.Context, onlyDown bool) {
	g.tunnelMoves.Lock()
	defer g.tunnelMoves.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	db := g.dbManager.GetDB()
	devices, err := repository.ListTunnelDevices(ctx, db)
	if err != nil {
		logger.Error("[ExitMoves] OpenVPN and IPSec devices not read: %v", err)
		return
	}
	for _, d := range devices {
		switch d.Policy {
		case "manual", "geo_nearest", "round_robin":
		default: // IPSec shields call it latency; the choice on connect does the same
			d.Policy = "lowest_latency"
		}
		if (onlyDown && !d.ExitDown) || g.GetAgentByID(d.AgentID) == nil {
			continue
		}
		if d.ExitDown {
			exit, err := workers.NewOverlayExitHealthRerouter(db, nil).FindHealthyExit(ctx, workers.AffectedClient{
				ClientPeerID: d.ID, ClientPeerName: d.Name, CurrentExitID: d.ExitID, RoutingPolicy: d.Policy,
				ProviderInterfaceID: d.ExitInterfaceID, ExitProtocol: d.ExitProtocol,
			}, g.tunnelDeviceCountry(d))
			if err != nil {
				logger.Warning("[ExitMoves] %s device %s: exit %s is down and there is no other: %v", d.Protocol, d.Name, d.ExitName, err)
				continue
			}
			logger.Info("[ExitMoves] %s device %s: exit %s is down, using %s", d.Protocol, d.Name, d.ExitName, exit.PeerName)
			g.moveTunnelDevice(ctx, d, exit.PeerID, exit.Protocol)
			continue
		}

		if d.Policy != "lowest_latency" && (!d.Due || (d.Policy != "geo_nearest" && d.Policy != "round_robin")) {
			continue
		}
		exits, err := repository.ListWorkingExits(ctx, db, d.ProviderID, d.ProviderProtocol)
		if err != nil {
			logger.Error("[ExitMoves] exits for %s device %s not read: %v", d.Protocol, d.Name, err)
			continue
		}
		country := ""
		if d.Policy == "geo_nearest" {
			country = g.tunnelDeviceCountry(d)
			if d.Region == "" {
				d.Region = g.regionOfCountry(ctx, country)
			}
		}
		exit, index := chooseTunnelExit(d, exits, country)
		moved := true
		if exit != nil {
			logger.Info("[ExitMoves] %s device %s (%s): %s (%.0f ms) -> %s (%.0f ms)",
				d.Protocol, d.Name, d.Policy, d.ExitName, d.ExitLatency, exit.Name, exit.Latency)
			moved = g.moveTunnelDevice(ctx, d, exit.ID, d.ProviderProtocol)
		}
		if moved && d.Policy != "lowest_latency" {
			if err := repository.StampRuleRotation(ctx, db, d.RuleID, index); err != nil {
				logger.Error("[ExitMoves] rotation of rule %d not stored: %v", d.RuleID, err)
			}
		}
	}
}

// chooseTunnelExit returns the exit a device with a working one should change to,
// nil when it should stay, and the round robin position.
func chooseTunnelExit(d repository.TunnelDevice, exits []repository.ProviderExit, country string) (*repository.ProviderExit, int) {
	inRegion := func(e repository.ProviderExit) bool { return slices.Contains(e.Regions, d.Region) }
	isCurrent := func(e *repository.ProviderExit) bool {
		return e.ID == d.ExitID && d.ProviderProtocol == d.ExitProtocol
	}
	fastest := func(allowed func(repository.ProviderExit) bool) (best *repository.ProviderExit) {
		for i := range exits {
			if e := &exits[i]; e.Latency > 0 && allowed(*e) && (best == nil || e.Latency < best.Latency) {
				best = e
			}
		}
		return best
	}

	var best *repository.ProviderExit
	switch d.Policy {
	case "round_robin":
		var turn []repository.ProviderExit
		for _, e := range exits {
			if d.Region == "" || inRegion(e) {
				turn = append(turn, e)
			}
		}
		if len(turn) == 0 {
			return nil, d.Index
		}
		index := (d.Index + 1) % len(turn)
		if isCurrent(&turn[index]) {
			return nil, index
		}
		return &turn[index], index
	case "geo_nearest":
		if country != "" {
			best = fastest(func(e repository.ProviderExit) bool { return e.Country == country })
		}
		if best == nil {
			best = fastest(inRegion)
		}
	case "lowest_latency":
		best = fastest(func(repository.ProviderExit) bool { return true })
	}
	if best == nil || isCurrent(best) || d.ExitLatency-best.Latency < betterExitMinGain {
		return nil, d.Index
	}
	return best, d.Index
}

// moveTunnelDevice gives a device another exit and reports whether that worked. A
// site that refuses keeps the old one in the rule too, so the next pass tries again.
func (g *Gateway) moveTunnelDevice(ctx context.Context, d repository.TunnelDevice, exitID int, exitProtocol string) bool {
	db := g.dbManager.GetDB()
	if d.Protocol == "ipsec" {
		repo := repository.NewIPSecSQL(db)
		store, send := repo.SetRoutingRuleWireGuardExit, g.setupIPSecRoutingViaWireGuardExit
		if exitProtocol == "openvpn" {
			store, send = repo.SetRoutingRuleOpenVPNExit, g.setupIPSecRoutingViaOpenVPNExit
		}
		if err := store(ctx, exitID, d.RuleID); err != nil {
			logger.Error("[ExitMoves] exit of IPSec connection %d not stored: %v", d.ID, err)
			return false
		}
		send(ctx, d.AgentID, d.ID, d.VirtualIP, d.VirtualIPv6, exitID, d.Name)
		return true
	}

	engine := g.getUnifiedRoutingEngine()
	if engine == nil {
		logger.Error("[ExitMoves] UnifiedRoutingEngine not available")
		return false
	}
	exit, err := engine.getExitByID(ctx, exitID, ExitProtocol(exitProtocol))
	if err != nil {
		logger.Error("[ExitMoves] exit %d (%s) not read: %v", exitID, exitProtocol, err)
		return false
	}
	if g.applyOpenVPNExit(ctx, openVPNDevice{
		ID: d.ID, AgentID: d.AgentID, InterfaceName: d.InterfaceName,
		RealAddress: d.RealAddress, VirtualAddress: d.VirtualIP, IPv6: d.VirtualIPv6,
	}, exit, d.Policy, ProtocolPreference(d.Preference)) {
		return true
	}
	if err := engine.UpdateRoutingRule(ctx, d.ID, ClientProtocolOpenVPN, d.ExitID, ExitProtocol(d.ExitProtocol),
		UnifiedRoutingPolicy(d.Policy), ProtocolPreference(d.Preference)); err != nil {
		logger.Error("[ExitMoves] rule of OpenVPN client %d not set back: %v", d.ID, err)
	}
	return false
}

// tunnelDeviceCountry returns where a device with the geo policy connects from. The
// answer of the lookup service is kept: a device on a dead exit cannot wait for it.
func (g *Gateway) tunnelDeviceCountry(d repository.TunnelDevice) string {
	if d.Policy != "geo_nearest" {
		return ""
	}
	if d.Country != "" {
		return strings.ToUpper(d.Country)
	}
	country, known := g.addressCountry[d.RealAddress]
	if !known {
		if info := lookupAddress(d.RealAddress); info != nil {
			country = strings.ToUpper(info.CountryCode)
			g.addressCountry[d.RealAddress] = country
		}
	}
	return country
}

// regionOfCountry returns the exit region a country belongs to, "" when there is none.
func (g *Gateway) regionOfCountry(ctx context.Context, country string) string {
	if country == "" {
		return ""
	}
	region, err := NewOverlayClientRoutingManager(g).getRegionForCountry(ctx, country)
	if err != nil {
		return ""
	}
	return region
}
