package services

import "strings"

// ValidatePeerNameChars validates a WireGuard peer name's characters and
// placeholder pattern, returning a *ValidationError carrying the PLAIN message
// (callers format it: the create handler JSON-wraps it, the interfaces helper
// returns it as a Go error). Extracted from cmd/gateway's wireguard_peer_create.go
// and interfaces_peers_api.go, which had byte-identical checks.
//
// NOTE: distinct from the OpenVPN name validators -- the unsafe-character set has
// NO space, and there is NO alphanumeric-charset check. Matches the two original
// peer-name checks byte-for-byte. Empty input is accepted (returns nil); callers
// handle "required" separately.
func ValidatePeerNameChars(name string) *ValidationError {
	if strings.ContainsAny(name, "<>\"'\\;&|`$(){}[]") {
		return &ValidationError{Msg: "peer_name contains invalid characters"}
	}
	if nameSafePlaceholderPattern.MatchString(name) {
		return &ValidationError{Msg: "peer_name appears to be a placeholder - please provide a meaningful name"}
	}
	return nil
}
