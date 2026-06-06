package services

// OpenVPN CA-name validation extracted from cmd/gateway's HandleRenameOpenVPNCA.
// Pure; returns a *ValidationError (handler maps -> 400) with byte-identical
// messages, or nil.

// ValidateOpenVPNCAName enforces exactly what the rename handler enforced:
// non-empty and at most 64 characters. NOTE: the original handler carried a
// comment claiming an "alphanumeric, hyphens, underscores" charset rule, but the
// code never implemented any charset check -- only length. This function
// preserves the REAL behaviour (a name containing dots/spaces/etc. is accepted),
// so the live endpoint's acceptance is unchanged.
func ValidateOpenVPNCAName(name string) *ValidationError {
	if name == "" {
		return &ValidationError{Msg: "name is required"}
	}
	if len(name) > 64 {
		return &ValidationError{Msg: "name must be 64 characters or less"}
	}
	return nil
}
