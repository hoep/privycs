package services

import "strings"

// Naming/sanitization domain helpers extracted from cmd/gateway. Pure
// functions (no dependencies) that normalize user- or host-supplied strings
// into safe identifiers. Kept here so the several enrollment call sites share
// one implementation and the behavior is unit-pinned.

// SanitizeAgentID converts a hostname into a safe agent-ID fragment.
//
// The transform is byte-wise over the lowercased input: it keeps [a-z0-9-],
// maps '.', '_' and ' ' to '-', and drops every other byte (including the
// individual bytes of multi-byte UTF-8 runes). The result is trimmed of
// leading/trailing hyphens, and an empty result falls back to "unknown".
func SanitizeAgentID(hostname string) string {
	hostname = strings.ToLower(hostname)
	// Replace unsafe characters with hyphens
	var result []byte
	for i := 0; i < len(hostname); i++ {
		c := hostname[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' {
			result = append(result, c)
		} else if c == '.' || c == '_' || c == ' ' {
			result = append(result, '-')
		}
	}
	s := strings.Trim(string(result), "-")
	if s == "" {
		s = "unknown"
	}
	return s
}

// SanitizeChainName converts a user ID into a safe iptables chain-name fragment:
// non-alphanumeric characters become underscores, truncated to 28 chars (the
// iptables chain-name limit is 29). Extracted from cmd/gateway's
// firewall_rule_generator.go.
func SanitizeChainName(userID string) string {
	// Replace non-alphanumeric characters with underscores
	sanitized := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, userID)

	// Truncate to 28 characters (iptables chain name limit is 29)
	if len(sanitized) > 28 {
		sanitized = sanitized[:28]
	}

	return sanitized
}

// SanitizeFilename normalizes a user-supplied name into a safe download-filename
// component. Empty input falls back to "privycs-vpn". The transform is RUNE-wise:
// it keeps [a-zA-Z0-9-_.] and maps every other rune -- including each multi-byte
// UTF-8 rune as a single unit -- to '-' (so "café" -> "caf-"). Extracted verbatim
// from cmd/gateway's ipsec_mobile_profiles_api.go.
func SanitizeFilename(name string) string {
	if name == "" {
		return "privycs-vpn"
	}
	// Replace unsafe characters with hyphens
	replacer := func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			return r
		}
		return '-'
	}

	result := []rune{}
	for _, r := range name {
		result = append(result, replacer(r))
	}
	return string(result)
}

// SanitizeCertName normalizes a certificate name into a safe filename component.
// Empty input falls back to "cert". The transform is BYTE-wise: it keeps
// [a-zA-Z0-9-_.] and maps ' ' and every other byte -- each byte of a multi-byte
// UTF-8 rune individually -- to '_' (so "café" -> "caf__", two underscores).
// Extracted verbatim from cmd/gateway's ipsec_pki_api.go (sanitizeCertName),
// which was byte-identical to ipsec_interfaces_api.go's sanitizeCertNameForPath
// -- the two duplicates are now this single implementation.
func SanitizeCertName(name string) string {
	safe := make([]byte, 0, len(name))
	for _, c := range []byte(name) {
		switch {
		case c >= 'a' && c <= 'z',
			c >= 'A' && c <= 'Z',
			c >= '0' && c <= '9',
			c == '-', c == '_', c == '.':
			safe = append(safe, c)
		case c == ' ':
			safe = append(safe, '_')
		default:
			safe = append(safe, '_')
		}
	}
	if len(safe) == 0 {
		return "cert"
	}
	return string(safe)
}
