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
