package config

import (
	"fmt"
	"net"
)

// ConvertIPNetsToStrings converts []net.IPNet to []string for WireGuard config
func ConvertIPNetsToStrings(ipNets []net.IPNet) []string {
	result := make([]string, 0, len(ipNets))
	for _, ipNet := range ipNets {
		result = append(result, ipNet.String())
	}
	return result
}

// FormatKeepalive formats keepalive interval as string
func FormatKeepalive(keepalive int) string {
	if keepalive == 0 {
		return ""
	}
	return fmt.Sprintf("%d", keepalive)
}
