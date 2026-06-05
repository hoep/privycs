package services

// Connect enrollment-token create validation + defaulting extracted from
// cmd/gateway's HandleCreateConnectEnrollmentToken. Pure; the ExpiresAt
// computation (time.Now-relative), created-by attribution, and DB write stay in
// the handler. This is the AgentService-enrollment slice -- its end-to-end
// behaviour is covered by the L4 probe_enroll_token_lifecycle in
// scripts/smoke_gateway.sh, which drives this exact create path.

// ValidateConnectEnrollmentTokenCreate enforces the required fields: a non-empty
// label and a positive interface_id. Returns a *ValidationError (handler maps ->
// 400) with the byte-identical combined message, or nil.
func ValidateConnectEnrollmentTokenCreate(label string, interfaceID int) *ValidationError {
	if label == "" || interfaceID <= 0 {
		return &ValidationError{Msg: "label and interface_id are required"}
	}
	return nil
}

// DefaultConnectEnrollmentTokenFields fills the canonical defaults for a connect
// enrollment token, returning the defaulted (peerType, tunnelType,
// expiresInHours, maxUses). Byte-identical to the originals: empty peer_type ->
// "connect_client", empty tunnel_type -> "full", non-positive expires_in_hours
// -> 24, non-positive max_uses -> 1. Note the int defaults trigger on <= 0 (not
// just == 0), matching the originals.
func DefaultConnectEnrollmentTokenFields(peerType, tunnelType string, expiresInHours, maxUses int) (string, string, int, int) {
	if peerType == "" {
		peerType = "connect_client"
	}
	if tunnelType == "" {
		tunnelType = "full"
	}
	if expiresInHours <= 0 {
		expiresInHours = 24
	}
	if maxUses <= 0 {
		maxUses = 1
	}
	return peerType, tunnelType, expiresInHours, maxUses
}
