package services

import (
	"fmt"
	"strings"
)

// WireGuardClientConfig is the fully-resolved input for a client .conf file.
// Relocated verbatim from cmd/gateway/wireguard_integration.go.
type WireGuardClientConfig struct {
	PrivateKeyPlaceholder string
	Address               string
	DNS                   string
	ServerPublicKey       string
	ServerEndpoint        string
	AllowedIPs            []string
	PersistentKeepalive   int
}

// BuildWireGuardClientConfig renders the client .conf body: the [Interface]
// section (with operator-visible # User / # Allocated IP / # Generated header
// comments) and the [Peer] section. Extracted verbatim from cmd/gateway's
// WireGuardIntegration.formatClientConfig; the timestamp (previously time.Now()
// inline) is now passed in so the renderer is pure and deterministic.
//
// Contract notes (pinned by tests): the Address always gets a /32 mask; empty
// AllowedIPs default to 0.0.0.0/0 (full tunnel); PersistentKeepalive=0 omits the
// line entirely (its absence is WireGuard's disable signal).
func BuildWireGuardClientConfig(userID, userEmail, generatedAt string, config WireGuardClientConfig) string {
	var sb strings.Builder

	sb.WriteString("[Interface]\n")
	sb.WriteString(fmt.Sprintf("# User: %s\n", userEmail))
	sb.WriteString(fmt.Sprintf("# User ID: %s\n", userID))
	sb.WriteString(fmt.Sprintf("# Allocated IP: %s\n", config.Address))
	sb.WriteString(fmt.Sprintf("# Generated: %s\n", generatedAt))
	sb.WriteString(fmt.Sprintf("PrivateKey = %s\n", config.PrivateKeyPlaceholder))
	sb.WriteString(fmt.Sprintf("Address = %s\n", renderWGAddressMasks(config.Address)))
	sb.WriteString(fmt.Sprintf("DNS = %s\n\n", config.DNS))

	sb.WriteString("[Peer]\n")
	sb.WriteString(fmt.Sprintf("PublicKey = %s\n", config.ServerPublicKey))
	sb.WriteString(fmt.Sprintf("Endpoint = %s\n", config.ServerEndpoint))

	// Format AllowedIPs (only networks user can access)
	if len(config.AllowedIPs) > 0 {
		sb.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(config.AllowedIPs, ", ")))
	} else {
		sb.WriteString("AllowedIPs = 0.0.0.0/0\n")
	}

	if config.PersistentKeepalive > 0 {
		sb.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", config.PersistentKeepalive))
	}

	return sb.String()
}

// renderWGAddressMasks renders a WireGuard [Interface] Address value, adding the
// correct host mask per comma-separated entry: /32 for IPv4, /128 for IPv6, and
// leaving entries that already carry a mask untouched. A single bare IPv4 input
// yields "<ip>/32" exactly as before, so existing v4-only behavior (and the
// pinned tests) are unchanged; dual-stack inputs render both families correctly.
func renderWGAddressMasks(addr string) string {
	parts := strings.Split(addr, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		switch {
		case strings.Contains(p, "/"):
			out = append(out, p)
		case strings.Contains(p, ":"):
			out = append(out, p+"/128")
		default:
			out = append(out, p+"/32")
		}
	}
	return strings.Join(out, ", ")
}
