package repository

import "context"

// ShieldProviderLinkRepository covers SQL against
// overlay_shield_provider_links -- the table that tracks
// shield-provider link state used by the overlay-shield feature.
//
// Scope (Phase 2.3): three call sites in cmd/gateway/
// shield_provider_link_api.go (delete + activate + deactivate). The
// `ShieldProviderLinkManager.updateLinkStatus` helper at line 766 of
// that file is already a sufficient seam for the status-only updates
// and is intentionally not migrated through this repository.
//
// Method-set growth policy mirrors the other repositories in this
// package: each method added here lands together with its sqlImpl
// body and the call-site update in the same PR; the three audits
// (audit_routes.sh, audit_ws_messages.sh, smoke_gateway.sh) must
// self-diff clean.
type ShieldProviderLinkRepository interface {
	// DeleteLink removes an overlay_shield_provider_links row by id.
	DeleteLink(ctx context.Context, linkID int) error

	// MarkLinkActive flips link_status to 'active', records the
	// active routing/NAT rule counts emitted by the agent, and
	// stamps activated_at = NOW().
	MarkLinkActive(ctx context.Context, linkID, routingRules, natRules int) error

	// MarkLinkInactive flips link_status to 'inactive', resets the
	// routing/NAT rule counts to zero, and stamps deactivated_at =
	// NOW(). Counts are zeroed -- not preserved -- to mirror the
	// post-tear-down state.
	MarkLinkInactive(ctx context.Context, linkID int) error

	// NextRoutingTableNumber invokes the Postgres
	// get_next_routing_table_number() sequence-like function used to
	// assign isolated routing-table bases to shield-provider links.
	// Both inline call sites (link create handler + integration helper)
	// fall back to 6000 on error -- the caller continues that pattern.
	NextRoutingTableNumber(ctx context.Context) (int, error)
}
