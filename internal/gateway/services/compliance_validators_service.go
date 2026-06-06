package services

import (
	"fmt"
	"regexp"
)

// Compliance code-string validators extracted verbatim from cmd/gateway's
// compliance_enforcer.go. Each takes a code string and returns a non-nil error
// on the first detected violation. Pure (regexp + fmt only); the
// ComplianceEnforcer struct + EnforceCompliance orchestration (which logs) stay
// in cmd/gateway and reference these as the rule Validator functions.
//
// NOTE: the heuristics are coarse and some over-match (see the characterization
// test). They are preserved byte-for-byte -- behavior is intentionally NOT
// changed here; any tightening is a separate product decision since
// EnforceCompliance is live-wired (compliance_monitor + suricata deployment
// validator).

// ValidateNoHardcodedValues flags the first hardcoded IPv4 literal that is not
// one of the standard allow-listed addresses (0.0.0.0 / 127.0.0.1 /
// 255.255.255.255).
func ValidateNoHardcodedValues(code string) error {
	// Check for hardcoded IPs (IPv4)
	ipv4Pattern := regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	if matches := ipv4Pattern.FindAllString(code, -1); len(matches) > 0 {
		// Filter out allowed patterns (e.g., 0.0.0.0, 127.0.0.1 in specific contexts)
		for _, match := range matches {
			if match != "0.0.0.0" && match != "127.0.0.1" && match != "255.255.255.255" {
				return fmt.Errorf("hardcoded IP address found: %s", match)
			}
		}
	}

	return nil
}

// ValidateInputValidation flags code that defines a function but contains none
// of the validation tokens (validator.Validate / ValidateRequest /
// ValidateInput).
func ValidateInputValidation(code string) error {
	// Check for function definitions without validation
	funcPattern := regexp.MustCompile(`func\s+\w+\([^)]*\)\s*\{`)
	if !regexp.MustCompile(`validator\.Validate|ValidateRequest|ValidateInput`).MatchString(code) {
		if funcPattern.MatchString(code) {
			return fmt.Errorf("functions must validate inputs")
		}
	}
	return nil
}

// ValidateSQLParameterization flags SQL string concatenation (fmt.Sprintf with
// SELECT, or a "SELECT ... + ..." literal).
func ValidateSQLParameterization(code string) error {
	// Check for SQL string concatenation
	if regexp.MustCompile(`fmt\.Sprintf.*SELECT|"SELECT.*\+.*"`).MatchString(code) {
		return fmt.Errorf("SQL queries must use parameterization, not string concatenation")
	}
	return nil
}

// ValidateErrorHandling flags an `err :=` assignment followed by a newline and
// a further line.
func ValidateErrorHandling(code string) error {
	// Check for ignored errors
	if regexp.MustCompile(`\s+err\s*:=.*\n\s*[^if]`).MatchString(code) {
		return fmt.Errorf("errors must be handled, not ignored")
	}
	return nil
}

// ValidateNoEmojis flags any rune in the common emoji unicode ranges.
func ValidateNoEmojis(code string) error {
	// Check for emoji unicode ranges
	emojiPattern := regexp.MustCompile(`[\x{1F600}-\x{1F64F}\x{1F300}-\x{1F5FF}\x{1F680}-\x{1F6FF}\x{2600}-\x{26FF}\x{2700}-\x{27BF}]`)
	if emojiPattern.MatchString(code) {
		return fmt.Errorf("emojis are forbidden in code")
	}
	return nil
}
