// Package repository defines the data-access interfaces that the cmd/gateway
// monolith refactor migrates SQL access behind. See docs/gateway_refactor_plan.md
// for the phased plan; this package corresponds to Phase 2.
//
// # Migration pattern
//
// Before the refactor, cmd/gateway handlers run raw SQL against *sql.DB
// directly. Tests are limited to whatever they can stub at the HTTP boundary
// or the DB driver itself; there is no internal seam to inject fakes. The
// repository pattern introduces that seam:
//
//	handler -> Service -> Repository interface (this package)
//	                              \-> sqlImpl (production)
//	                              \-> fakeImpl (tests)
//
// Repository interfaces are deliberately defined HERE in internal/gateway/
// rather than in a microservice subtree so cmd/gateway can import them
// during the move without introducing a cyclic dependency on a service that
// has not been wired up yet.
//
// # Interface growth policy
//
// Each interface starts empty in Phase 2.1. Methods are added by the
// corresponding subsystem PR in Phase 2.2-2.7, one method per SQL query
// being relocated. The PR that adds a method must also:
//
//   - Provide a *sqlImpl method body that wraps the existing SQL verbatim
//     (no rewrites; the query string, args, and scan target are identical).
//   - Update the handler in cmd/gateway to call repo.X(ctx, ...) instead of
//     running db.Query inline.
//   - Run scripts/audit_routes.sh --diff, scripts/audit_ws_messages.sh --diff,
//     and scripts/smoke_gateway.sh --diff -- all three must exit 0.
//
// # Concurrency
//
// All repository methods take context.Context as the first argument and
// must respect ctx.Done() for cancellation. Implementations may NOT cache
// connection state across method calls; each method opens, uses, and returns
// its connection within its own scope.
//
// # Why no microservice split now
//
// CLAUDE.md section 2.2 originally specified eight separate microservices
// communicating over gRPC + NATS. That target was rolled back on
// 2026-05-22 (see docs/production_readiness_plan.md section 2.1 reality
// correction). This refactor stays inside a single binary; the gain is
// internal modularity and test seams, not network isolation.
package repository
