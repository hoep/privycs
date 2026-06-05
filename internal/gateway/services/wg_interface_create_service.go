package services

// WireGuard interface create validation extracted from cmd/gateway's
// HandleCreateInterface. Pure; the role/mode-combination validation, subnet
// overlap checks, and DB/agent work stay in the handler.

// ValidateWGInterfaceCreate enforces the required fields with byte-identical
// messages: non-empty agent_id + interface_name, and at least one address.
// addressCount is len(req.Address) (passed as a primitive to avoid co-moving the
// request type). Returns a *ValidationError (handler maps -> 400) or nil.
func ValidateWGInterfaceCreate(agentID, interfaceName string, addressCount int) *ValidationError {
	if agentID == "" || interfaceName == "" {
		return &ValidationError{Msg: "agent_id and interface_name are required"}
	}
	if addressCount == 0 {
		return &ValidationError{Msg: "at least one address is required"}
	}
	return nil
}

// DefaultWGInterfaceMTU returns the MTU to use when CREATING a WireGuard
// interface: an unset (zero) MTU falls back to the canonical WireGuard default
// of 1420 (1500 minus the 80-byte WireGuard overhead); a non-zero value passes
// through unchanged. NOTE this is the CREATE default only -- the UPDATE handler
// instead keeps the existing DB MTU on a zero value (partial-update semantics),
// which is a different rule and must not be folded in here.
func DefaultWGInterfaceMTU(mtu int) int {
	if mtu == 0 {
		return 1420
	}
	return mtu
}
