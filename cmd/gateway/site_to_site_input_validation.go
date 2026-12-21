package main

import (
	"encoding/base64"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

// validateS2SSides checks every value of a site-to-site request that ends up
// in a WireGuard config line or a route. These were taken as is on create, so
// an entry with a line break wrote extra lines (e.g. a PostUp command) into
// the agent's .conf, which wg-quick runs as root.
func validateS2SSides(a, b quickLinkSide) error {
	for _, side := range []struct {
		label string
		s     quickLinkSide
	}{{"Site A", a}, {"Site B", b}} {
		if err := validateS2SSide(side.label, side.s); err != nil {
			return err
		}
	}
	// The two sites' networks must not overlap: the routes for one would
	// capture traffic meant for the other.
	for _, na := range a.LANNetworks {
		pa, _ := netip.ParsePrefix(strings.TrimSpace(na))
		for _, nb := range b.LANNetworks {
			pb, _ := netip.ParsePrefix(strings.TrimSpace(nb))
			if pa.IsValid() && pb.IsValid() && pa.Overlaps(pb) {
				return fmt.Errorf("site A network %s overlaps site B network %s", pa, pb)
			}
		}
	}
	return nil
}

func validateS2SSide(label string, s quickLinkSide) error {
	for _, n := range s.LANNetworks {
		if _, err := netip.ParsePrefix(strings.TrimSpace(n)); err != nil {
			return fmt.Errorf("%s: %q is not a network in CIDR form", label, n)
		}
	}
	if s.Subnet != "" {
		if _, err := netip.ParsePrefix(strings.TrimSpace(s.Subnet)); err != nil {
			return fmt.Errorf("%s: tunnel address %q is not in CIDR form", label, s.Subnet)
		}
	}
	if s.DeviceAddress != "" {
		addr := strings.TrimSpace(s.DeviceAddress)
		if _, err := netip.ParsePrefix(addr); err != nil {
			if _, err := netip.ParseAddr(addr); err != nil {
				return fmt.Errorf("%s: device address %q is not an IP address", label, s.DeviceAddress)
			}
		}
	}
	if s.PublicKey != "" {
		if k, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s.PublicKey)); err != nil || len(k) != 32 {
			return fmt.Errorf("%s: public key is not a WireGuard key", label)
		}
	}
	if s.Endpoint != "" {
		host, port, err := net.SplitHostPort(strings.TrimSpace(s.Endpoint))
		p, perr := strconv.Atoi(port)
		if err != nil || perr != nil || p < 1 || p > 65535 || host == "" || strings.ContainsAny(host, " \t\r\n=#[]") {
			return fmt.Errorf("%s: endpoint %q must be host:port", label, s.Endpoint)
		}
	}
	return nil
}
