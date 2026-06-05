package services

// IPSec overlay-provider create validation extracted from cmd/gateway's
// HandleCreateIPSecOverlayProvider. Pure; the agent-exists check and DB write
// stay in the handler.

// ValidateIPSecOverlayProviderCreate enforces the three ordered required-field
// checks with byte-identical messages: agent_id+name (combined), provider_type,
// auth_method. Returns a *ValidationError (handler maps -> 400) or nil.
func ValidateIPSecOverlayProviderCreate(agentID, name, providerType, authMethod string) *ValidationError {
	if agentID == "" || name == "" {
		return &ValidationError{Msg: "agent_id and name are required"}
	}
	if providerType == "" {
		return &ValidationError{Msg: "provider_type is required (mullvad, nordvpn, custom)"}
	}
	if authMethod == "" {
		return &ValidationError{Msg: "auth_method is required (psk, certificate, eap)"}
	}
	return nil
}
