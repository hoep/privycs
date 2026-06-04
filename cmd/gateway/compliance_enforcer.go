// cmd/gateway/compliance_enforcer.go
package main

import (
	"fmt"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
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
				Validator:   services.ValidateNoHardcodedValues,
			},
			{
				Name:        "input_validation",
				Description: "All inputs must be validated",
				Validator:   services.ValidateInputValidation,
			},
			{
				Name:        "sql_parameterization",
				Description: "All SQL queries must use parameterization",
				Validator:   services.ValidateSQLParameterization,
			},
			{
				Name:        "error_handling",
				Description: "All errors must be handled properly",
				Validator:   services.ValidateErrorHandling,
			},
			{
				Name:        "no_emojis",
				Description: "No emojis in code or logs",
				Validator:   services.ValidateNoEmojis,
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

// The five rule validators moved to internal/gateway/services
// (services.ValidateNoHardcodedValues / ValidateInputValidation /
// ValidateSQLParameterization / ValidateErrorHandling / ValidateNoEmojis);
// NewComplianceEnforcer references them as the rule Validator functions.
