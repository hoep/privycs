package repository

import "context"

// IPSecRepository abstracts SQL access against the IPSec subsystem tables:
// ipsec_interfaces (21 source files in cmd/gateway), ipsec_certificates (7),
// ipsec_certificate_authorities, ipsec_pools, ipsec_proposals.
//
// This is the highest-risk migration in Phase 2 because the IPSec code path
// has layered fix history -- strongSwan split-brain (v0.8.4.82), overlay
// reroute via set_mark_in, no incremental agent commands. See the
// "Areas requiring extra care" section in docs/gateway_refactor_plan.md
// before touching these handlers in Phase 2.3.
//
// Methods land per PR as SQL queries are relocated from cmd/gateway.
type IPSecRepository interface {
	// DeleteCertificatesByCAID drops every certificate row that belongs to
	// the given CA. Equivalent to the inline `DELETE FROM ipsec_certificates
	// WHERE ca_id = $1` in cmd/gateway/ipsec_pki_api.go's deleteIPSecCA.
	DeleteCertificatesByCAID(ctx context.Context, caID int) error

	// DeleteCertificateAuthority drops the CA row itself. Paired with
	// DeleteCertificatesByCAID at the call site -- the original handler
	// runs them sequentially and logs a warning if the certificate delete
	// fails but still proceeds with the CA delete. Callers preserve that
	// ordering and error handling explicitly; this repository does not
	// wrap the pair in a transaction.
	DeleteCertificateAuthority(ctx context.Context, caID int) error
}
