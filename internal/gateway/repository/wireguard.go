package repository

// WireGuardRepository abstracts SQL access against the WireGuard subsystem
// tables: wireguard_interfaces (53 source files in cmd/gateway -- the
// largest single-table footprint), wireguard_peers, wireguard_pools,
// wireguard_dns_servers.
//
// Phase 2.4 owns this migration. Special care for the encryption chain:
// `agent_signing_key_encrypted`, `private_key_encrypted`, and similar
// columns use the two-stage AES-GCM scheme described in
// project_agent_key_encryption (MEMORY.md). Migration MUST route through
// the tolerant accessors in key_material.go -- do not direct-decrypt at
// the repository layer (see feedback_key_material_tolerant_accessor).
//
// Empty in Phase 2.1; methods land per PR.
type WireGuardRepository interface{}
