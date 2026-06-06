package services

// IPSec EAP-user create validation extracted from cmd/gateway's
// HandleCreateIPSecEAPUser. Pure; the interface lookup, password encryption, and
// DB insert stay in the handler.

// ValidateIPSecEAPUserCreate enforces the EAP user create rules: a non-empty
// username and a password of at least 6 characters. Returns a *ValidationError
// (handler maps -> 400) with byte-identical messages, or nil. The length check
// uses len() on the raw string, matching the original (byte length, not rune
// count).
func ValidateIPSecEAPUserCreate(username, password string) *ValidationError {
	if username == "" {
		return &ValidationError{Msg: "Username is required"}
	}
	if len(password) < 6 {
		return &ValidationError{Msg: "Password must be at least 6 characters"}
	}
	return nil
}
