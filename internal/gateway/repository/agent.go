package repository

import "context"

// AgentRepository abstracts SQL access against the agents,
// agent_configurations, and agent_metadata tables.
//
// Scope (informed by `grep -l "FROM agents" cmd/gateway/`): currently 3
// source files in cmd/gateway run SQL against these tables. Phase 2.2 of
// the gateway refactor migrates those queries behind this interface, one
// per PR.
//
// Method-set growth policy: each method added here lands together with the
// *sqlImpl method body and the cmd/gateway call-site update in the same PR.
// The three audits (scripts/audit_routes.sh, scripts/audit_ws_messages.sh,
// scripts/smoke_gateway.sh) must self-diff clean on each migration PR.
type AgentRepository interface {
	// SetSuricataInstalled records whether Suricata is installed on the
	// agent. Equivalent to the inline UPDATE that previously lived in
	// cmd/gateway/suricata_websocket_helpers.go.
	SetSuricataInstalled(ctx context.Context, agentID string, installed bool) error
}
