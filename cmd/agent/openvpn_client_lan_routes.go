package main

import (
	"fmt"
	"net"
	"path/filepath"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// Networks behind an OpenVPN client need two things on the server: an iroute
// in the client's CCD file (which client the network belongs to) and a kernel
// route to the tunnel device (that the packets reach OpenVPN at all). The
// kernel route is set when the client connects, so it survives restarts of the
// server without being stored anywhere else.

// openVPNIrouteLine is the CCD directive for a network behind a client.
// OpenVPN wants "network netmask" for IPv4 and its own directive for IPv6.
func openVPNIrouteLine(route string) string {
	route = strings.TrimPrefix(strings.TrimSpace(route), "route ")
	if strings.Contains(route, ":") {
		return "iroute-ipv6 " + route
	}
	return "iroute " + cidrToOpenVPNRoute(route)
}

// irouteNetworks returns the networks of the iroute lines in a CCD file.
func irouteNetworks(ccd string) []*net.IPNet {
	var out []*net.IPNet
	for _, line := range strings.Split(ccd, "\n") {
		f := strings.Fields(line)
		switch {
		case len(f) >= 2 && f[0] == "iroute-ipv6":
			if _, n, err := net.ParseCIDR(f[1]); err == nil {
				out = append(out, n)
			}
		case len(f) >= 2 && f[0] == "iroute":
			ip := net.ParseIP(f[1]).To4()
			if ip == nil {
				continue
			}
			mask := net.CIDRMask(32, 32)
			if len(f) >= 3 {
				m := net.ParseIP(f[2]).To4()
				if m == nil {
					continue
				}
				mask = net.IPMask(m)
			}
			if ones, bits := mask.Size(); bits != 32 || (ones == 0 && mask[0] != 0) {
				continue // not a netmask
			}
			out = append(out, &net.IPNet{IP: ip.Mask(mask), Mask: mask})
		}
	}
	return out
}

// clientLANRouteAllowed refuses a network that would take traffic away from
// the server itself: the default route, or a network the server is part of.
func clientLANRouteAllowed(n *net.IPNet, local []net.Addr) bool {
	if ones, _ := n.Mask.Size(); ones == 0 {
		return false
	}
	for _, a := range local {
		if ipn, ok := a.(*net.IPNet); ok && (n.Contains(ipn.IP) || ipn.Contains(n.IP)) {
			return false
		}
	}
	return true
}

// openVPNDeviceForInterface is the tunnel device that currently holds the
// interface's server address. The config only says "dev tun"; the kernel hands
// out the numbers in start order.
func openVPNDeviceForInterface(interfaceName string) (string, error) {
	info := parseOpenVPNConfigNetworks(filepath.Join(openVPNServerConfigDir, interfaceName+".conf"))
	_, subnet, err := net.ParseCIDR(info.ServerNetwork)
	if err != nil {
		return "", fmt.Errorf("no server network in the config of %s", interfaceName)
	}
	dev, _ := findTunDeviceForSubnet(subnet)
	if dev == "" {
		return "", fmt.Errorf("no tunnel device carries the server address of %s", interfaceName)
	}
	return dev, nil
}

// applyOpenVPNClientLANRoutes routes the networks behind a client that has
// just connected to the interface's tunnel device.
func applyOpenVPNClientLANRoutes(interfaceName, commonName string) {
	if validateClientName(interfaceName) != nil || validateClientName(commonName) != nil {
		return
	}
	ccd, err := readFileWithSudo(filepath.Join(openVPNServerConfigDir, interfaceName, "ccd", commonName))
	if err != nil {
		return // no client-specific settings
	}
	networks := irouteNetworks(string(ccd))
	if len(networks) == 0 {
		return
	}
	dev, err := openVPNDeviceForInterface(interfaceName)
	if err != nil {
		logger.Warning("Networks behind OpenVPN client %s not routed: %v", commonName, err)
		return
	}
	local, err := net.InterfaceAddrs()
	if err != nil {
		logger.Warning("Networks behind OpenVPN client %s not routed: %v", commonName, err)
		return
	}
	for _, n := range networks {
		if !clientLANRouteAllowed(n, local) {
			logger.Warning("Network %s behind OpenVPN client %s not routed: this server is part of it", n, commonName)
			continue
		}
		if out, err := execCommand("ip", "route", "replace", n.String(), "dev", dev).CombinedOutput(); err != nil {
			logger.Warning("Network %s behind OpenVPN client %s not routed: %v: %s", n, commonName, err, strings.TrimSpace(string(out)))
			continue
		}
		logger.Info("Network %s behind OpenVPN client %s routed via %s", n, commonName, dev)
	}
}

// removeOpenVPNClientLANRoutes drops the kernel routes of networks that a
// client had behind it before (oldCCD) and no longer has (newCCD).
func removeOpenVPNClientLANRoutes(interfaceName, oldCCD, newCCD string) {
	keep := map[string]bool{}
	for _, n := range irouteNetworks(newCCD) {
		keep[n.String()] = true
	}
	for _, n := range irouteNetworks(oldCCD) {
		if keep[n.String()] {
			continue
		}
		dev, err := openVPNDeviceForInterface(interfaceName)
		if err != nil {
			return
		}
		// Fails when the route is not there, which is what is wanted.
		_ = execCommand("ip", "route", "del", n.String(), "dev", dev).Run()
	}
}

// isDottedNetmask reports whether s is an IPv4 netmask such as 255.255.254.0.
func isDottedNetmask(s string) bool {
	ip := net.ParseIP(s).To4()
	if ip == nil {
		return false
	}
	ones, bits := net.IPMask(ip).Size()
	return bits == 32 && ones > 0
}
