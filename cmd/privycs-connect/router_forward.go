package main

import (
	"runtime"
	"strings"
)

// ============================================================================
// ROUTER MODE FORWARDING
// ============================================================================
// When enrolled in router mode, this client acts as a route-only VPN router for
// a downstream LAN: devices that cannot run a client themselves (e.g. an IP
// camera behind a Raspberry Pi) become reachable over the overlay.
//
// The .conf carries "Table = off", so wg-quick installs NO routes. This module
// adds exactly what a router needs, and nothing that would hijack the box's own
// traffic:
//   - IPv4+IPv6 forwarding (net.*.ip_forward / forwarding)
//   - FORWARD ACCEPT between the WireGuard interface and the LAN interface for
//     each advertised subnet (own chain PRIVYCS_ROUTER, cleanly torn down)
//   - the return route(s) into the tunnel (ip route replace ... dev wgX) so
//     replies from the LAN reach the VPN clients
//   - optionally (NAT=true) MASQUERADE so LAN devices answer to this box's IP
//     without a static return route on the home router
//
// Router mode is Linux-only (the target is a headless Linux box). On other OSes
// ApplyRouterForwarding is a logged no-op.

// RouterConfig is the client-side mirror of the gateway ConnectRouterConfig
// returned by enrollment. It is persisted in the EnrolledConfig.
type RouterConfig struct {
	Enabled bool `json:"enabled"`
	// AdvertisedRoutes are the downstream LAN subnets this client makes reachable.
	AdvertisedRoutes string `json:"advertised_routes"`
	// ReturnRoutes are the VPN subnet(s) routed INTO the tunnel (Table=off).
	ReturnRoutes string `json:"return_routes"`
	// NAT masquerades VPN->LAN. false = pure route-only.
	NAT bool `json:"nat"`
}

const routerFilterChain = "PRIVYCS_ROUTER"

// splitCIDRList trims and splits a comma-separated CIDR list, dropping empties.
func splitCIDRList(list string) []string {
	var out []string
	for _, p := range strings.Split(list, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// iptForCIDR returns the iptables binary for a CIDR's address family.
func iptForCIDR(cidr string) string {
	if strings.Contains(cidr, ":") {
		return "ip6tables"
	}
	return "iptables"
}

// detectLANInterface returns the interface of the default route (the box's LAN
// side). Empty if it cannot be determined.
func detectLANInterface() string {
	routes, err := DetectLocalRoutes()
	if err != nil {
		return ""
	}
	_, dev := GetDefaultGateway(routes)
	return dev
}

// ApplyRouterForwarding programs kernel forwarding for router mode. It is
// idempotent: any prior PRIVYCS_ROUTER state is torn down first. Errors are
// best-effort logged, mirroring the kill-switch approach.
func ApplyRouterForwarding(cfg *RouterConfig, wgIface string, log *Logger) {
	if cfg == nil || !cfg.Enabled {
		return
	}
	if runtime.GOOS != "linux" {
		log.Warning("Router mode is only supported on Linux; forwarding not applied on %s", runtime.GOOS)
		return
	}

	lanIface := detectLANInterface()
	if lanIface == "" {
		log.Warning("Router mode: could not detect LAN interface (default route); forwarding not applied")
		return
	}

	// Clean slate for idempotency (up after a crash, or re-up).
	removeRouterForwardingLinux(cfg, wgIface, lanIface, log)

	advertised := splitCIDRList(cfg.AdvertisedRoutes)
	returns := splitCIDRList(cfg.ReturnRoutes)

	// 1. Enable forwarding for both families.
	_ = execCommand("sysctl", "-w", "net.ipv4.ip_forward=1").Run()
	_ = execCommand("sysctl", "-w", "net.ipv6.conf.all.forwarding=1").Run()

	// 2. Own FORWARD chain (v4 + v6), jumped from FORWARD.
	for _, ipt := range []string{"iptables", "ip6tables"} {
		_ = execCommand(ipt, "-N", routerFilterChain).Run()
		_ = execCommand(ipt, "-I", "FORWARD", "1", "-j", routerFilterChain).Run()
	}
	for _, subnet := range advertised {
		ipt := iptForCIDR(subnet)
		// VPN -> LAN (reach the downstream device)
		_ = execCommand(ipt, "-A", routerFilterChain, "-i", wgIface, "-o", lanIface, "-d", subnet, "-j", "ACCEPT").Run()
		// LAN -> VPN (replies + LAN-initiated)
		_ = execCommand(ipt, "-A", routerFilterChain, "-i", lanIface, "-o", wgIface, "-s", subnet, "-j", "ACCEPT").Run()
	}

	// 3. Return route(s) INTO the tunnel (Table=off means wg-quick added none),
	// so replies destined for the VPN clients leave via the WireGuard interface.
	for _, r := range returns {
		if strings.Contains(r, ":") {
			_ = execCommand("ip", "-6", "route", "replace", r, "dev", wgIface).Run()
		} else {
			_ = execCommand("ip", "route", "replace", r, "dev", wgIface).Run()
		}
	}

	// 4. Optional NAT: masquerade VPN-sourced traffic out the LAN so devices
	// answer to this box's LAN IP (no static return route needed on the router).
	if cfg.NAT {
		for _, r := range returns {
			ipt := iptForCIDR(r)
			_ = execCommand(ipt, "-t", "nat", "-A", "POSTROUTING", "-s", r, "-o", lanIface, "-j", "MASQUERADE").Run()
		}
	}

	log.Info("Router mode active: advertising %s via %s (LAN %s, NAT=%v)",
		strings.Join(advertised, ", "), wgIface, lanIface, cfg.NAT)
}

// RemoveRouterForwarding tears down router-mode kernel state. ip_forward is left
// enabled on purpose: other software may rely on it, and disabling it is riskier
// than leaving it on.
func RemoveRouterForwarding(cfg *RouterConfig, wgIface string, log *Logger) {
	if cfg == nil || !cfg.Enabled || runtime.GOOS != "linux" {
		return
	}
	removeRouterForwardingLinux(cfg, wgIface, detectLANInterface(), log)
}

// removeRouterForwardingLinux removes the FORWARD chain, MASQUERADE rules and
// return routes. All steps are best-effort (ignored errors) so a partial prior
// state still ends clean. lanIface may be empty (NAT rules then simply won't match).
func removeRouterForwardingLinux(cfg *RouterConfig, wgIface, lanIface string, _ *Logger) {
	// Remove FORWARD jump + chain for both families.
	for _, ipt := range []string{"iptables", "ip6tables"} {
		_ = execCommand(ipt, "-D", "FORWARD", "-j", routerFilterChain).Run()
		_ = execCommand(ipt, "-F", routerFilterChain).Run()
		_ = execCommand(ipt, "-X", routerFilterChain).Run()
	}

	// Remove MASQUERADE rules (only present when NAT was on; harmless otherwise).
	if lanIface != "" {
		for _, r := range splitCIDRList(cfg.ReturnRoutes) {
			ipt := iptForCIDR(r)
			_ = execCommand(ipt, "-t", "nat", "-D", "POSTROUTING", "-s", r, "-o", lanIface, "-j", "MASQUERADE").Run()
		}
	}

	// Remove the return route(s) we added into the tunnel.
	for _, r := range splitCIDRList(cfg.ReturnRoutes) {
		if strings.Contains(r, ":") {
			_ = execCommand("ip", "-6", "route", "del", r, "dev", wgIface).Run()
		} else {
			_ = execCommand("ip", "route", "del", r, "dev", wgIface).Run()
		}
	}
}
