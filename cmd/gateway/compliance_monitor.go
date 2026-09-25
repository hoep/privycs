// cmd/gateway/compliance_monitor.go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ComplianceMonitor continuously monitors agent compliance at regular intervals.
// Performs periodic audits of all connected agents to ensure ongoing compliance
// with CLAUDE.md coding standards. Non-compliant agents are logged and violations recorded.
type ComplianceMonitor struct {
	gateway  *Gateway
	enforcer *ComplianceEnforcer
	interval time.Duration
}

// NewComplianceMonitor creates a new ComplianceMonitor instance.
// Default audit interval is 1 hour.
//
// Parameters:
//   - gateway: Gateway instance for accessing agent connections and database
//
// Returns:
//   - *ComplianceMonitor: Initialized compliance monitor
func NewComplianceMonitor(gateway *Gateway) *ComplianceMonitor {
	return &ComplianceMonitor{
		gateway:  gateway,
		enforcer: NewComplianceEnforcer(),
		interval: 1 * time.Hour,
	}
}

// Start begins the compliance monitoring loop.
// Runs continuously, auditing all agents at the configured interval.
// This is a blocking call and should be run in a goroutine.
//
// Example:
//
//	monitor := NewComplianceMonitor(gateway)
//	go monitor.Start()
func (m *ComplianceMonitor) Start() {
	logger.Info("[COMPLIANCE] Starting compliance monitor (interval: %v)", m.interval)

	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	// Run initial audit immediately
	m.auditAllAgents()

	// Then run on schedule
	for range ticker.C {
		m.auditAllAgents()
	}
}

// auditAllAgents performs compliance audit on all connected agents.
// Iterates through all connected agents and validates their code compliance.
// Failed audits are logged and violations are recorded in the database.
//
// Optionally can disable non-compliant agents (currently commented out).
func (m *ComplianceMonitor) auditAllAgents() {
	logger.Info("[COMPLIANCE] Starting audit of all connected agents")

	agents := m.gateway.GetConnectedAgents()
	if len(agents) == 0 {
		logger.Info("[COMPLIANCE] No agents connected, skipping audit")
		return
	}

	successCount := 0
	failureCount := 0

	for _, agent := range agents {
		agentID, _ := agent["agent_id"].(string)
		if err := m.auditAgent(agentID); err != nil {
			logger.Info("[COMPLIANCE] Agent %s audit FAILED: %v", agentID, err)
			failureCount++

			// Record violation
			m.recordComplianceViolation(agentID, err)

			// Optionally: Disable non-compliant agent
			// This is commented out to avoid disrupting operations
			// Enable this in production with proper alerting workflow
			// m.gateway.DisableAgent(agent.ID, "compliance_violation")
		} else {
			successCount++
		}
	}

	logger.Info("[COMPLIANCE] Audit complete: %d passed, %d failed", successCount, failureCount)
}

// auditAgent performs compliance check on a single agent.
// Fetches the latest agent code and validates against all compliance rules.
//
// Parameters:
//   - agentID: The unique identifier of the agent to audit
//
// Returns:
//   - error: Error if code fetch fails or compliance validation fails
func (m *ComplianceMonitor) auditAgent(agentID string) error {
	logger.Info("[COMPLIANCE] Auditing agent %s", agentID)

	// Fetch latest agent code
	code, err := m.gateway.fetchAgentCode(agentID, "*.go") //nolint:staticcheck // SA4023: stub, see fetchAgentCode
	if err != nil {                                        //nolint:staticcheck // SA4023: fetchAgentCode is still a stub that always errors
		return fmt.Errorf("failed to fetch code: %w", err)
	}

	// Enforce compliance
	return m.enforcer.EnforceCompliance(agentID, code)
}

// recordComplianceViolation records a compliance violation in the database.
// Creates an audit trail for security and compliance reporting.
//
// Database schema (expected):
//
//	CREATE TABLE compliance_violations (
//	    id SERIAL PRIMARY KEY,
//	    agent_id VARCHAR(255) NOT NULL,
//	    violation_type VARCHAR(255) NOT NULL,
//	    description TEXT NOT NULL,
//	    timestamp TIMESTAMP NOT NULL,
//	    resolved BOOLEAN DEFAULT FALSE
//	);
//
// Parameters:
//   - agentID: The unique identifier of the agent
//   - err: The compliance error that occurred
func (m *ComplianceMonitor) recordComplianceViolation(agentID string, err error) {
	logger.Info("[COMPLIANCE] Recording violation for agent %s: %v", agentID, err)

	// Execute query with error handling
	if dbErr := repository.NewComplianceMonitorSQL(m.gateway.dbManager.GetDB()).
		RecordViolation(context.Background(), agentID, "code_compliance", err.Error()); dbErr != nil {
		logger.Info("[COMPLIANCE] ERROR: Failed to record violation: %v", dbErr)
		// Log the failure but don't return error to avoid blocking the audit process
	} else {
		logger.Info("[COMPLIANCE] Violation recorded successfully for agent %s", agentID)
	}
}
