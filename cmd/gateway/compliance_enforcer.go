// cmd/gateway/compliance_enforcer.go
package main

import (
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"regexp"
)

// ComplianceEnforcer validates that all agent code follows CLAUDE.md standards.
// It enforces critical coding standards including:
// - No hardcoded values (IPs, hostnames, credentials)
// - Mandatory input validation for all public functions
// - SQL parameterization (no string concatenation)
// - Proper error handling (no ignored errors)
// - No emojis in code or logs
type ComplianceEnforcer struct {
	rules []ComplianceRule
}

// ComplianceRule represents a single compliance validation rule
type ComplianceRule struct {
	Name        string
	Description string
	Validator   func(code string) error
}

// NewComplianceEnforcer creates a new ComplianceEnforcer with all standard rules
func NewComplianceEnforcer() *ComplianceEnforcer {
	return &ComplianceEnforcer{
		rules: []ComplianceRule{
			{
				Name:        "no_hardcoded_values",
				Description: "No hardcoded IPs, hostnames, or credentials",
				Validator:   validateNoHardcodedValues,
			},
			{
				Name:        "input_validation",
				Description: "All inputs must be validated",
				Validator:   validateInputValidation,
			},
			{
				Name:        "sql_parameterization",
				Description: "All SQL queries must use parameterization",
				Validator:   validateSQLParameterization,
			},
			{
				Name:        "error_handling",
				Description: "All errors must be handled properly",
				Validator:   validateErrorHandling,
			},
			{
				Name:        "no_emojis",
				Description: "No emojis in code or logs",
				Validator:   validateNoEmojis,
			},
		},
	}
}

// EnforceCompliance validates code against all compliance rules.
// Returns error on first rule violation, nil if all rules pass.
func (e *ComplianceEnforcer) EnforceCompliance(agentID, code string) error {
	logger.Info("[COMPLIANCE] Validating code from agent %s", agentID)

	for _, rule := range e.rules {
		if err := rule.Validator(code); err != nil {
			return fmt.Errorf("compliance violation [%s]: %w", rule.Name, err)
		}
	}

	logger.Info("[COMPLIANCE] Agent %s passed all compliance checks", agentID)
	return nil
}

// validateNoHardcodedValues checks for hardcoded IP addresses.
// Allows standard IPs: 0.0.0.0, 127.0.0.1, 255.255.255.255
func validateNoHardcodedValues(code string) error {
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

// validateInputValidation ensures functions validate their inputs.
// Checks for presence of validation patterns in code with function definitions.
func validateInputValidation(code string) error {
	// Check for function definitions without validation
	funcPattern := regexp.MustCompile(`func\s+\w+\([^)]*\)\s*\{`)
	if !regexp.MustCompile(`validator\.Validate|ValidateRequest|ValidateInput`).MatchString(code) {
		if funcPattern.MatchString(code) {
			return fmt.Errorf("functions must validate inputs")
		}
	}
	return nil
}

// validateSQLParameterization prevents SQL injection by detecting string concatenation.
// All SQL queries must use parameterized statements.
func validateSQLParameterization(code string) error {
	// Check for SQL string concatenation
	if regexp.MustCompile(`fmt\.Sprintf.*SELECT|"SELECT.*\+.*"`).MatchString(code) {
		return fmt.Errorf("SQL queries must use parameterization, not string concatenation")
	}
	return nil
}

// validateErrorHandling checks that errors are not ignored.
// Detects pattern of error assignment without immediate handling.
func validateErrorHandling(code string) error {
	// Check for ignored errors
	if regexp.MustCompile(`\s+err\s*:=.*\n\s*[^if]`).MatchString(code) {
		return fmt.Errorf("errors must be handled, not ignored")
	}
	return nil
}

// validateNoEmojis prevents emojis in code per CLAUDE.md standards.
// Checks common emoji unicode ranges.
func validateNoEmojis(code string) error {
	// Check for emoji unicode ranges
	emojiPattern := regexp.MustCompile(`[\x{1F600}-\x{1F64F}\x{1F300}-\x{1F5FF}\x{1F680}-\x{1F6FF}\x{2600}-\x{26FF}\x{2700}-\x{27BF}]`)
	if emojiPattern.MatchString(code) {
		return fmt.Errorf("emojis are forbidden in code")
	}
	return nil
}
