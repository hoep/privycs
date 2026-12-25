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
