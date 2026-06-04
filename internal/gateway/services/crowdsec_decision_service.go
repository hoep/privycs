package services

import (
	"fmt"
	"net"
	"strings"
	"time"
)

// CrowdSec decision domain helpers extracted from cmd/gateway. Pure data
// transforms for turning admin-supplied ban input into stored form. The
// Gateway-bound orchestration (createDecision/storeDecision/sync*) and the
// logging validation wrapper stay in cmd/gateway and call into these.

// ParseIPForStorage parses an IP (or the network address of a CIDR) into a
// net.IP suitable for database storage. Returns nil when neither flag is set
// or the input is malformed.
func ParseIPForStorage(input string, isIP, isCIDR bool) net.IP {
	if isIP {
		return net.ParseIP(input)
	}
	if isCIDR {
		// For CIDR, parse the network address
		parts := strings.Split(input, "/")
		if len(parts) == 2 {
			return net.ParseIP(parts[0])
		}
	}
	return nil
}

// NormalizeDecisionType validates and normalizes a CrowdSec decision type,
// defaulting unknown values to "ban".
func NormalizeDecisionType(decisionType string) string {
	if decisionType != "ban" && decisionType != "captcha" && decisionType != "throttle" {
		return "ban" // Default to ban
	}
	return decisionType
}

// GenerateDecisionID builds a unique decision ID for manual bans from the IP,
// decision type and current Unix time.
func GenerateDecisionID(ipAddress net.IP, decisionType string) string {
	return fmt.Sprintf("manual_%s_%s_%d",
		strings.ReplaceAll(ipAddress.String(), ":", "_"),
		decisionType,
		time.Now().Unix())
}
