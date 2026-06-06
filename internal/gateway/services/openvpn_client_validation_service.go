package services

import (
	"regexp"
	"strings"
)

// OpenVPN resource-name validation extracted from cmd/gateway. Pure (regexp +
// strings); each validator returns a *ValidationError (handler maps -> 400) with
// the exact original messages, or nil when the name is acceptable.
//
// OpenVPN client names and overlay exit names share the same rules (both feed
// namespace naming), so they share one helper; only the field prefix in the
// message differs. Required-field handling differs per caller (the client
// handler has a standalone "client_name is required"; the exit handler folds it
// into a combined required check) and is therefore NOT in the shared helper.

var (
	// Rejects obvious placeholder names. Mirrors the cmd/gateway
	// clientNamePlaceholderPattern / exitNamePlaceholderPattern (identical).
	nameSafePlaceholderPattern = regexp.MustCompile(`(?i)(insert|your|placeholder|example|xxx|replace|todo|fixme|change_me|edit_this|<.*>|\[.*\])`)
	// Allowed character set: alphanumerics, dash, underscore.
	nameSafeAllowedPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

// validateNameSafeWithSpace runs the three character/placeholder/charset checks
// shared by OpenVPN client + exit names, emitting "<field> ..." messages
// byte-identical to the originals. The unsafe-character set INCLUDES a space.
// It does NOT check for emptiness -- callers handle "required" themselves.
func validateNameSafeWithSpace(field, value string) *ValidationError {
	if strings.ContainsAny(value, "<>\"'\\;&|`$(){}[] ") {
		return &ValidationError{Msg: field + " contains invalid characters (spaces and special characters not allowed)"}
	}
	if nameSafePlaceholderPattern.MatchString(value) {
		return &ValidationError{Msg: field + " appears to be a placeholder - please provide a meaningful name"}
	}
	if !nameSafeAllowedPattern.MatchString(value) {
		return &ValidationError{Msg: field + " must contain only letters, numbers, dashes, and underscores"}
	}
	return nil
}

// ValidateOpenVPNClientName enforces, in order: non-empty, no namespace-/shell-
// unsafe characters (incl. spaces), not a placeholder, and the
// alphanumeric/dash/underscore charset. Messages are byte-identical to the
// originals so the 400 responses do not change.
func ValidateOpenVPNClientName(name string) *ValidationError {
	if name == "" {
		return &ValidationError{Msg: "client_name is required"}
	}
	return validateNameSafeWithSpace("client_name", name)
}

// ValidateOpenVPNExitName enforces the namespace-safe charset, placeholder, and
// alphanumeric checks for an overlay exit name. Emptiness is checked by the
// caller (the exit handler's combined provider_id/exit_name/server_hostname
// required check), so it is not repeated here.
func ValidateOpenVPNExitName(name string) *ValidationError {
	return validateNameSafeWithSpace("exit_name", name)
}

// ValidateOpenVPNExitRename validates a new exit name for the rename endpoint.
// DELIBERATELY NOT validateNameSafeWithSpace: the rename path only enforces
// "required" + the namespace-/shell-unsafe character set (the new name becomes a
// `ns-<name>` namespace and config-file path). It does NOT run the placeholder
// or alphanumeric-charset checks, so a name like "todo123" that the strict
// helper would reject is accepted here -- preserving the original handler's more
// lenient behaviour byte-for-byte. The unsafe set INCLUDES a space.
func ValidateOpenVPNExitRename(newExitName string) *ValidationError {
	if newExitName == "" {
		return &ValidationError{Msg: "new_exit_name is required"}
	}
	if strings.ContainsAny(newExitName, "<>\"'\\;&|`$(){}[] ") {
		return &ValidationError{Msg: "new_exit_name contains invalid characters (spaces and special characters not allowed)"}
	}
	return nil
}
