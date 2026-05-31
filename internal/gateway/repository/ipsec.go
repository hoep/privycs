package repository

// IPSecRepository abstracts SQL access against the IPSec subsystem tables:
// ipsec_interfaces (21 source files in cmd/gateway), ipsec_certificates (7),
// ipsec_pools, ipsec_proposals.
//
// This is the highest-risk migration in Phase 2 because the IPSec code path
// has layered fix history -- strongSwan split-brain (v0.8.4.82), overlay
// reroute via set_mark_in, no incremental agent commands. See the
// "Areas requiring extra care" section in docs/gateway_refactor_plan.md
// before touching these handlers in Phase 2.3.
//
// Empty in Phase 2.1; methods land per PR.
type IPSecRepository interface{}
