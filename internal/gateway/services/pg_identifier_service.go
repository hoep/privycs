package services

// PostgreSQL identifier validation, extracted from cmd/gateway's
// security_rotation_api_utils.go. Pure (chars + length only). It is
// security-load-bearing: the validated username is concatenated into rotation
// SQL (`CREATE ROLE %s ...`), so rejecting quotes/spaces/special characters is
// the injection guard. Kept in the tested service layer so the rule set is
// pinned against silent loosening.

// IsValidPostgreSQLIdentifier reports whether identifier is a valid PostgreSQL
// identifier (username): non-empty, at most 63 chars (NAMEDATALEN-1), starts
// with an ASCII letter or underscore, and otherwise contains only ASCII
// alphanumerics or underscores.
func IsValidPostgreSQLIdentifier(identifier string) bool {
	// PostgreSQL identifiers: alphanumeric, underscore, start with letter/underscore, max 63 chars
	if len(identifier) == 0 || len(identifier) > 63 {
		return false
	}

	// Must start with letter or underscore
	first := identifier[0]
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z') || first == '_') {
		return false
	}

	// Rest can be alphanumeric or underscore
	for _, char := range identifier[1:] {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '_') {
			return false
		}
	}

	return true
}
