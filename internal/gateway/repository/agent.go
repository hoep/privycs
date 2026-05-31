package repository

// AgentRepository abstracts SQL access against the agents,
// agent_configurations, and agent_metadata tables.
//
// Scope (informed by `grep -l "FROM agents" cmd/gateway/`): currently 3
// source files in cmd/gateway run SQL against these tables. Phase 2.2 of
// the gateway refactor migrates those queries behind this interface, one
// per PR. The first migration is expected to be the SELECT in
// cmd/gateway/connect_enrollment_v2_api.go.
//
// The interface is intentionally empty in Phase 2.1: a typed extension
// point that callers can begin depending on. Methods land per PR as the
// underlying SQL is relocated.
type AgentRepository interface{}
