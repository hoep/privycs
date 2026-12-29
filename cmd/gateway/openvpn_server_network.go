package main

import (
	"net"
	"strings"
)

// openVPNServerNetwork returns the server network with a server address in it.
// OpenVPN interfaces are written as the server's address with its prefix
// ("10.8.0.254/24"). A caller of the API who gave the network ("10.8.0.0/24")
// got a server on the network address itself, which no client can use as its
// gateway. The server then keeps the address it has in that network, or takes
// the last one, as the console suggests. Anything else is returned unchanged.
func openVPNServerNetwork(value, stored string) string {
	ip, network, err := net.ParseCIDR(strings.TrimSpace(value))
	if err != nil || ip.To4() == nil || !ip.Equal(network.IP) {
		return value
	}
	ones, bits := network.Mask.Size()
	if bits-ones < 2 {
		return value
	}
	if storedIP, storedNet, err := net.ParseCIDR(stored); err == nil && storedNet.String() == network.String() {
		return (&net.IPNet{IP: storedIP, Mask: network.Mask}).String()
	}
	last := make(net.IP, 4)
	for i, b := range network.IP.To4() {
		last[i] = b | ^network.Mask[len(network.Mask)-4+i]
	}
	last[3]--
	return (&net.IPNet{IP: last, Mask: network.Mask}).String()
}
