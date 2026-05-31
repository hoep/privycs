package repository

// OpenVPNRepository abstracts SQL access against the OpenVPN subsystem
// tables: openvpn_interfaces (31 source files in cmd/gateway), openvpn_peers,
// openvpn_pools, openvpn_ca_pool.
//
// Phase 2.5 owns this migration. The OpenVPN code path has fewer load-
// bearing fixes than IPSec but the CA / cert handling overlaps with the
// agent-signing key paths -- handle credentials through key_material.go
// (see feedback_key_material_tolerant_accessor).
//
// Empty in Phase 2.1; methods land per PR.
type OpenVPNRepository interface{}
