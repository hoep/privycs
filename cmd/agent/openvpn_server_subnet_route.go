package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// OpenVPN server-subnet route guard.
//
// The OpenVPN server configs use `dev tun`, so the kernel hands out tun0/tun1/…
// **in start order**. With several OpenVPN interfaces on one agent (e.g.
// ovnShield1 + ovnMobile1) a restart can SWAP their device numbers, while the
// client-subnet route keeps pointing at the old `tunN` **by name**.
//
// Every reply to a shielded client is then delivered into the WRONG tun device,
// where that client does not exist. The client never sees an answer, TCP dies in
// endless SYN retransmits and IPv4 is dead end-to-end — while IPv6 survives,
// because its return route is a kernel-managed connected route that follows the
// address. Observed 2026-07-12: `10.100.121.0/24 dev tun1` while ovnShield1 had
// become tun0. Symptom: "no IPv4 in ANY client app, IPv6 fine".
//
// The guard binds the route to the device that ACTUALLY carries the server IP,
// which is the only authoritative source. It is idempotent and ADD-ONLY on
// genuine drift: it rewrites the route solely when it points somewhere else.

// ensureOpenVPNServerSubnetRoute pins the main-table route of one OpenVPN
// interface's client subnet to the tun device holding its server IP.
func (w *WebSocketAgent) ensureOpenVPNServerSubnetRoute(interfaceName string) {
	configPath := filepath.Join("/etc/openvpn/server", interfaceName+".conf")
	info := parseOpenVPNConfigNetworks(configPath)
	if info.ServerNetwork == "" {
		return // no IPv4 server network on this interface
	}

	_, subnet, err := net.ParseCIDR(info.ServerNetwork)
	if err != nil {
		logger.Warning("OpenVPN route guard: cannot parse server_network %q of %s: %v",
			info.ServerNetwork, interfaceName, err)
		return
	}

	dev, srcIP := findTunDeviceForSubnet(subnet)
	if dev == "" {
		// Interface not up yet (or no address assigned) — nothing to pin.
		logger.Debug("OpenVPN route guard: no tun device carries an address inside %s (%s)",
			subnet, interfaceName)
		return
	}

	out, _ := execCommand("ip", "-4", "route", "show", subnet.String()).Output()
	current := strings.TrimSpace(string(out))
	if routeUsesDevice(current, dev) {
		return // already correct
	}

	logger.Warning("OpenVPN route guard: %s — route for %s is %q but the server IP %s lives on %s; correcting",
		interfaceName, subnet, current, srcIP, dev)

	if out, err := execCommand("ip", "route", "replace", subnet.String(),
		"dev", dev, "scope", "link", "src", srcIP).CombinedOutput(); err != nil {
		logger.Warning("OpenVPN route guard: failed to pin %s to %s: %v (%s)",
			subnet, dev, err, string(out))
		return
	}
	logger.Info("OpenVPN route guard: pinned %s to %s (src %s) for %s",
		subnet, dev, srcIP, interfaceName)
}

// ensureAllOpenVPNServerSubnetRoutes runs the guard for every OpenVPN server
// config on this host. Called on agent startup so a reboot that reshuffled the
// tun numbering heals itself before any client connects.
func (w *WebSocketAgent) ensureAllOpenVPNServerSubnetRoutes() {
	entries, err := os.ReadDir("/etc/openvpn/server")
	if err != nil {
		return // no OpenVPN on this agent
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".conf") {
			continue
		}
		w.ensureOpenVPNServerSubnetRoute(strings.TrimSuffix(name, ".conf"))
	}
}

// findTunDeviceForSubnet returns the tun device that carries an IPv4 address
// inside subnet, plus that address. Empty strings when no device matches.
func findTunDeviceForSubnet(subnet *net.IPNet) (string, string) {
	out, err := execCommand("ip", "-4", "-o", "addr", "show").Output()
	if err != nil {
		return "", ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		// "4: tun0    inet 10.100.121.254/24 scope global tun0"
		f := strings.Fields(line)
		if len(f) < 4 || f[2] != "inet" {
			continue
		}
		dev := strings.TrimSuffix(f[1], ":")
		if !strings.HasPrefix(dev, "tun") {
			continue
		}
		ip, _, perr := net.ParseCIDR(f[3])
		if perr != nil {
			continue
		}
		if subnet.Contains(ip) {
			return dev, ip.String()
		}
	}
	return "", ""
}

// routeUsesDevice reports whether an `ip route show` line already sends the
// subnet out of dev.
func routeUsesDevice(routeOutput, dev string) bool {
	if routeOutput == "" {
		return false // no route at all -> must be created
	}
	for _, f := range strings.Fields(routeOutput) {
		if f == dev {
			return true
		}
	}
	return false
}
