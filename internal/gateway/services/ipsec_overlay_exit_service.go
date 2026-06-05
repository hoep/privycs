package services

// IPSec overlay-exit create validation + defaulting extracted from cmd/gateway's
// HandleCreateIPSecOverlayExit. Pure; the provider lookup, agent command, and DB
// write stay in the handler.

// ValidateIPSecOverlayExitCreate enforces the required fields with byte-identical
// messages: a positive provider_id, and non-empty exit_name + server_hostname.
// Returns a *ValidationError (handler maps -> 400) or nil.
func ValidateIPSecOverlayExitCreate(providerID int, exitName, serverHostname string) *ValidationError {
	if providerID <= 0 {
		return &ValidationError{Msg: "provider_id is required"}
	}
	if exitName == "" || serverHostname == "" {
		return &ValidationError{Msg: "exit_name and server_hostname are required"}
	}
	return nil
}

// DefaultIPSecOverlayExitPort replaces a zero server port with the canonical IKE
// default 500. A non-zero port passes through unchanged.
func DefaultIPSecOverlayExitPort(port int) int {
	if port == 0 {
		return 500
	}
	return port
}
