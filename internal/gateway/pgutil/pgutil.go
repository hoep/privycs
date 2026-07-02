// Package pgutil provides pure helper functions for working with PostgreSQL
// identifiers and version strings. All functions here are self-contained and
// depend only on the Go standard library.
package pgutil

import "strings"

// IsValidTableName reports whether name is a safe PostgreSQL table identifier.
// It permits the schema.table format and rejects anything that could enable SQL
// injection by allowing only alphanumeric characters, underscore, and dot.
func IsValidTableName(name string) bool {
	// Allow schema.table format and prevent SQL injection
	// Only allow alphanumeric, underscore, and dot
	for _, c := range name {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '.') {
			return false
		}
	}
	return len(name) > 0 && len(name) < 128
}

// ExtractPgVersion extracts the version token from a full PostgreSQL version
// banner such as "PostgreSQL 17.0 on x86_64-pc-linux-gnu...". It returns
// "unknown" when the input does not contain a recognizable version field.
func ExtractPgVersion(fullVersion string) string {
	// Extract version from "PostgreSQL 17.0 on x86_64-pc-linux-gnu..."
	parts := strings.Fields(fullVersion)
	if len(parts) >= 2 {
		return parts[1]
	}
	return "unknown"
}

// ExtractMajorVersion extracts the major version from a version string such as
// "17.0", returning "17". It falls back to "17" when the input is unknown.
func ExtractMajorVersion(version string) string {
	// Extract major version from "17.0" -> "17"
	parts := strings.Split(version, ".")
	if len(parts) >= 1 {
		return parts[0]
	}
	return "17" // Default to 17 if unknown
}
