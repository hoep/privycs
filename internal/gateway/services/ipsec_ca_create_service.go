package services

// IPSec CA create-request validation + defaulting extracted from cmd/gateway's
// HandleCreateIPSecCA. Pure; messages and default values are byte-identical to
// the originals. The cert/key generation, DB write, and agent deploy stay in the
// handler.

// ValidateIPSecCACreate enforces the required fields: agent_id + name (combined
// message) and common_name. Returns a *ValidationError (handler maps -> 400) or
// nil.
func ValidateIPSecCACreate(agentID, name, commonName string) *ValidationError {
	if agentID == "" || name == "" {
		return &ValidationError{Msg: "agent_id and name are required"}
	}
	if commonName == "" {
		return &ValidationError{Msg: "common_name is required"}
	}
	return nil
}

// DefaultIPSecCAKeyParams replaces zero-valued key parameters with the canonical
// defaults: key type "rsa", key size 4096, validity 3650 days (10 years).
// Non-zero values pass through unchanged.
func DefaultIPSecCAKeyParams(keyType string, keySize, validityDays int) (string, int, int) {
	if keyType == "" {
		keyType = "rsa"
	}
	if keySize == 0 {
		keySize = 4096
	}
	if validityDays == 0 {
		validityDays = 3650 // 10 years
	}
	return keyType, keySize, validityDays
}
