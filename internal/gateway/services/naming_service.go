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
