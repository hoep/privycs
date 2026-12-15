package main

import (
	"net/netip"
	"strings"
)

// cloneAddressKeepHost turns a bare subnet given as the twin's address
// (the Add Digital Twin dialog asks for a "subnet override", e.g.
// 10.18.0.0/24) into an interface address with the source's host number:
// source 10.8.0.1/24 + override 10.18.0.0/24 -> 10.18.0.1/24. Taken
// literally, the network address became the interface address. An override
// that already names a host (10.18.0.254/24) is used as given, as is any
// value that does not parse.
func cloneAddressKeepHost(override, sourceAddress string) string {
	ov, err := netip.ParsePrefix(strings.TrimSpace(override))
	if err != nil || ov.Addr() != ov.Masked().Addr() {
		return override
	}
	src, err := netip.ParsePrefix(strings.TrimSpace(sourceAddress))
	if err != nil || src.Addr().Is4() != ov.Addr().Is4() {
		return override
	}
	net := ov.Masked().Addr().AsSlice()
	host := src.Addr().AsSlice()
	bits := ov.Bits()
	hostPart := false
	for i := range net {
		// keep only the bits below the override's prefix length
		keep := 8
		if b := bits - i*8; b > 0 {
			if b >= 8 {
				keep = 0
			} else {
				keep = 8 - b
			}
		}
		mask := byte(0xff >> (8 - keep))
		if keep == 0 {
			mask = 0
		}
		if host[i]&mask != 0 {
			hostPart = true
		}
		net[i] |= host[i] & mask
	}
	if !hostPart {
		return override
	}
	addr, ok := netip.AddrFromSlice(net)
	if !ok {
		return override
	}
	return netip.PrefixFrom(addr, bits).String()
}

// sourceAddressOfFamily returns the first address of the given family (IPv4
// when v4) from a comma-separated interface address list.
func sourceAddressOfFamily(list string, v4 bool) string {
	for _, a := range strings.Split(list, ",") {
		p, err := netip.ParsePrefix(strings.TrimSpace(a))
		if err == nil && p.Addr().Is4() == v4 {
			return p.String()
		}
	}
	return ""
}
