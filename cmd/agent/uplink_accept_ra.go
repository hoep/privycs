package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hoep/privycs/pkg/logger"
)

// procIPv6ConfDir is where the kernel exposes per-interface IPv6 settings.
// A variable so tests can point it at a temporary directory.
var procIPv6ConfDir = "/proc/sys/net/ipv6/conf"

// ensureUplinkAcceptsRouterAdverts keeps IPv6 working on the uplink of a host
// that forwards IPv6.
//
// Privycs sets net.ipv6.conf.all.forwarding=1. With forwarding on, Linux treats
// the host as a router and ignores Router Advertisements unless accept_ra is 2.
// A server that gets its IPv6 default route by SLAAC/RA therefore loses it at
// the next RA expiry: the address stays, but nothing leaves the host over IPv6,
// including the NATed traffic of VPN clients.
//
// Only interfaces whose accept_ra is 1 are raised to 2. A value of 0 means RAs
// are off on purpose or handled in user space (systemd-networkd,
// NetworkManager), and is left alone. With forwarding off, 2 behaves like 1.
func ensureUplinkAcceptsRouterAdverts() {
	if testing.Testing() {
		return // never touch the host's sysctls from a test binary
	}
	raiseUplinksAcceptRA()
}

func raiseUplinksAcceptRA() {
	for _, dev := range uplinkDevices() {
		if err := raiseAcceptRA(dev); err != nil {
			logger.Warning("IPv6 uplink %s: %v", dev, err)
		}
	}
}

// uplinkDevices returns the devices of the IPv4 and IPv6 default routes,
// without duplicates. The IPv4 route is needed because the IPv6 one is
// usually the one already missing.
func uplinkDevices() []string {
	seen := map[string]bool{}
	var devs []string
	for _, family := range []string{"-4", "-6"} {
		out, err := execCommand("ip", family, "route", "show", "default").Output() // #nosec G204
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			for i := 0; i+1 < len(fields); i++ {
				if fields[i] != "dev" {
					continue
				}
				dev := fields[i+1]
				if isValidUplinkName(dev) && !seen[dev] {
					seen[dev] = true
					devs = append(devs, dev)
				}
			}
		}
	}
	return devs
}

// raiseAcceptRA sets accept_ra to 2 on dev when it is currently 1.
func raiseAcceptRA(dev string) error {
	if !isValidUplinkName(dev) {
		return fmt.Errorf("invalid interface name")
	}
	raw, err := os.ReadFile(filepath.Join(procIPv6ConfDir, dev, "accept_ra")) // #nosec G304 -- dev validated above
	if err != nil {
		return nil // no IPv6 on this interface
	}
	if strings.TrimSpace(string(raw)) != "1" {
		return nil
	}
	// Slash form, so interface names with a dot (VLANs) are not split.
	key := fmt.Sprintf("net/ipv6/conf/%s/accept_ra=2", dev)
	if out, err := execCommand("sysctl", "-w", key).CombinedOutput(); err != nil { // #nosec G204
		return fmt.Errorf("set accept_ra=2: %v - %s", err, strings.TrimSpace(string(out)))
	}
	logger.Info("IPv6 uplink %s: accept_ra set to 2 so router advertisements are kept while forwarding", dev)
	return nil
}

// isValidUplinkName accepts kernel interface names including VLAN names with a
// dot (eth0.100), and rejects anything that could leave the conf directory.
func isValidUplinkName(name string) bool {
	if name == "" || len(name) > 15 || name == "." || name == ".." {
		return false
	}
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}
