package services

// IPSec interface create validation + defaulting extracted from cmd/gateway's
// HandleCreateIPSecInterface. Pure; the agent-exists check, duplicate-name
// check, IPSec sanity/subnet/port validation, DB write, and auto-PKI
// provisioning stay in the handler. Interface create is DB-only (the swanctl
// config deploys on a separate start), so this slice carries no agent
// side-effect.

// ValidateIPSecInterfaceCreate enforces the required fields with byte-identical
// messages, in order: agent_id + interface_name (combined), then auth_method.
// Returns a *ValidationError (handler maps -> 400) or nil.
func ValidateIPSecInterfaceCreate(agentID, interfaceName, authMethod string) *ValidationError {
	if agentID == "" || interfaceName == "" {
		return &ValidationError{Msg: "agent_id and interface_name are required"}
	}
	if authMethod == "" {
		return &ValidationError{Msg: "auth_method is required"}
	}
	return nil
}

// DefaultIPSecInterfaceFields fills the canonical defaults for the create
// request, returning the defaulted (interfaceType, ikeVersion, listenPort):
// empty interface_type -> "roadwarrior", zero ike_version -> 2 (IKEv2), zero
// listen_port -> 500 (IKE default). Non-zero/non-empty values pass through.
// InterfaceRole and InterfaceMode are NOT defaulted here -- they are derived
// later in createIPSecInterface from InterfaceType and IKEVersion.
func DefaultIPSecInterfaceFields(interfaceType string, ikeVersion, listenPort int) (string, int, int) {
	if interfaceType == "" {
		interfaceType = "roadwarrior"
	}
	if ikeVersion == 0 {
		ikeVersion = 2
	}
	if listenPort == 0 {
		listenPort = 500
	}
	return interfaceType, ikeVersion, listenPort
}
