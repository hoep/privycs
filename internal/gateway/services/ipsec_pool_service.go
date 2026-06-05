package services

import (
	"fmt"
	"strconv"
	"strings"
)

// IPSec dual-stack VIP pool helpers extracted from cmd/gateway. Pure string
// transforms (no DB, no net package), shared across the IPSec/OpenVPN/unified
// interface handlers.

// GenerateIPv6PoolFromIPv4 auto-generates a ULA IPv6 pool from an IPv4 pool for
// dual-stack VIP assignment. The /112 prefix gives 65534 addresses, matching a
// typical IPv4 /24 pool.
//
// IMPORTANT (captured, not the original doc): the original doc comment claimed
// "10.100.126.0/24" -> "fd10:100:126::/112" (decimal), but the implementation
// uses HEX (%02x) on the first THREE octets and a hardcoded fourth group of
// 0000; the 4th octet and the CIDR prefix are ignored. The REAL output for
// "10.100.126.0/24" is "fd0a:647e:0000::/112". This function preserves that
// behaviour byte-for-byte. Returns "" when the input is not a dotted quad.
func GenerateIPv6PoolFromIPv4(ipv4Pool string) string {
	parts := strings.SplitN(ipv4Pool, "/", 2)
	if len(parts) < 1 {
		return ""
	}
	octets := strings.Split(parts[0], ".")
	if len(octets) != 4 {
		return ""
	}
	o1, _ := strconv.Atoi(octets[0])
	o2, _ := strconv.Atoi(octets[1])
	o3, _ := strconv.Atoi(octets[2])
	return fmt.Sprintf("fd%02x:%02x%02x:%02x00::/112", o1, o2, o3, 0)
}

// GenerateIPv6PoolFromIPv4Ptr is a convenience wrapper for *string pointers:
// nil or empty -> "", otherwise GenerateIPv6PoolFromIPv4(*ipv4Pool).
func GenerateIPv6PoolFromIPv4Ptr(ipv4Pool *string) string {
	if ipv4Pool == nil || *ipv4Pool == "" {
		return ""
	}
	return GenerateIPv6PoolFromIPv4(*ipv4Pool)
}
