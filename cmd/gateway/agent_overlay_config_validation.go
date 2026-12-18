package main

import (
	"fmt"
	"net"
	"strings"
)

// validateOverlayConfig checks a site's veth base subnet and subnet size
// before they are stored. Until v0.9.6.2 the base was not parsed at all and
// an out-of-range size was silently replaced by 30.
//
// The size is /24../30: every exit needs the network address, the host-side
// and the namespace-side veth address. The base must be a private IPv4
// network (given by its network address) that can hold at least one subnet.
func validateOverlayConfig(base string, prefix int) error {
	base = strings.TrimSpace(base)
	if base == "" {
		return fmt.Errorf("veth base subnet is required")
	}
	ip, n, err := net.ParseCIDR(base)
	if err != nil || ip.To4() == nil {
		return fmt.Errorf("veth base subnet %q is not an IPv4 CIDR", base)
	}
	if !ip.Equal(n.IP) {
		return fmt.Errorf("veth base subnet %q is not a network address (use %s)", base, n.String())
	}
	if !n.IP.IsPrivate() {
		return fmt.Errorf("veth base subnet %s is not a private range (10/8, 172.16/12, 192.168/16)", n.String())
	}
	ones, _ := n.Mask.Size()
	if ones < 8 || ones > 24 {
		return fmt.Errorf("veth base subnet must be between /8 and /24, got /%d", ones)
	}
	if prefix < 24 || prefix > 30 {
		return fmt.Errorf("subnet size must be between /24 and /30, got /%d", prefix)
	}
	if prefix <= ones {
		return fmt.Errorf("subnet size /%d must be smaller than the base /%d", prefix, ones)
	}
	return nil
}
