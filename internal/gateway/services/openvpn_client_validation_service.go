package services

import (
	"regexp"
	"strings"
)

// OpenVPN client-name validation extracted from cmd/gateway's
// HandleCreateOpenVPNClient. Pure (regexp + strings); returns a
// *ValidationError (handler maps -> 400) with the exact original messages, or
// nil when the name is acceptable.

var (
	// Rejects obvious placeholder names. Mirrors clientNamePlaceholderPattern.
	openvpnClientNamePlaceholderPattern = regexp.MustCompile(`(?i)(insert|your|placeholder|example|xxx|replace|todo|fixme|change_me|edit_this|<.*>|\[.*\])`)
	// Allowed character set: alphanumerics, dash, underscore.
	openvpnClientNameAllowedPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

// ValidateOpenVPNClientName enforces, in order: non-empty, no namespace-/shell-
// unsafe characters (incl. spaces), not a placeholder, and the
// alphanumeric/dash/underscore charset. The four messages are byte-identical to
// the originals so the 400 responses do not change.
func ValidateOpenVPNClientName(name string) *ValidationError {
	if name == "" {
		return &ValidationError{Msg: "client_name is required"}
	}
	// Namespace-/shell-/config-unsafe characters (note: includes a space).
	if strings.ContainsAny(name, "<>\"'\\;&|`$(){}[] ") {
		return &ValidationError{Msg: "client_name contains invalid characters (spaces and special characters not allowed)"}
	}
	if openvpnClientNamePlaceholderPattern.MatchString(name) {
		return &ValidationError{Msg: "client_name appears to be a placeholder - please provide a meaningful name"}
	}
	if !openvpnClientNameAllowedPattern.MatchString(name) {
		return &ValidationError{Msg: "client_name must contain only letters, numbers, dashes, and underscores"}
	}
	return nil
}
