# Interface Digital Twin — Implementation Plan (per phase)

Derived from `interface_digital_twin_design.md` (all decisions locked:
event-driven autosync + DB-settings-configurable backstop, full delete
propagation, locked clone, all protocols). No new clone/sync mechanism —
this plan wires existing parts. Reuse anchors are real symbols verified
this cycle.

Conventions: migrations are numbered SQL in `migrations/`, NOT
auto-applied (psql -f before running the new gateway). Build via
`make gateway`/`make agent`. Routes wired in
`gateway_core_routes_services.go` next to `registerPeerSyncRoutes` /
`registerPeerCloneMoveRoutes`. Admin endpoints use
`authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(...))`.

---

## Phase 1 — Schema + clone lock

**Objective:** twin relationship store + server-side read-only
enforcement on managed clones (all protocols).

Create:
- `migrations/NNN_interface_twins.sql`:
  `interface_twins(id, source_interface_id, clone_interface_id UNIQUE,
  protocol, autosync bool default false, created_at, last_sync_at,
  last_sync_status, last_sync_detail)`; FKs cascade on interface delete;
  index on source_interface_id. BEGIN/COMMIT, idempotent ALTER-style.
- `cmd/gateway/interface_twins_repo.go`: `isManagedTwinClone(ctx, db,
  interfaceID) (bool, twinRow)`, plus CRUD (createTwinLink, listTwins,
  getBySource/ByClone, setAutosync, touchSyncStatus).

Modify (guard injection — one call at the top of each mutating handler,
after the interface id is known; bypassed when
`ctx.Value(twinEngineWriter)==true` so the autosync engine itself can
write the clone):
- WG: `peers_api.go` HandleUpdatePeer; `interfaces_peers_api.go` peer
  add path; delete_peer/remove_wireguard_peer handlers;
  `interfaces_handlers_crud.go` HandleUpdateInterface / delete;
  `overlay_client_routing_api.go` HandleAddPeerBypassNetwork /
  HandleDeletePeerBypassNetwork.
- OpenVPN: the openvpn client CRUD handlers + openvpn interface
  update/delete.
- IPSec: ipsec connection CRUD + `ipsec_interfaces_api.go`
  HandleUpdate/DeleteIPSecInterface + ipsec bypass handlers.
- **Phase-1 sub-task (recon):** enumerate the full mutating-handler set
  per protocol (grep `func (g *Gateway) Handle(Update|Delete|Add|Create)`
  touching wireguard_peers/openvpn_clients/ipsec_connections/their
  interfaces + bypass). The guard helper is one-liner; the work is the
  exhaustive, verified call-site list.

Frontend: interface/peer edit controls disabled + "managed
digital-twin mirror — edit the source" note when an interface is a
clone (new field on the interface DTO: `twin_role: 'source'|'clone'|null`).

Tests: `isManagedTwinClone` unit (sqlmock); a guarded handler returns
409 for a clone, passes for non-twin and for the engine-writer context.

Risk: missing a mutation site = a silent editable hole. Mitigated by
the exhaustive recon sub-task + an integration test that walks the
known mutating endpoints against a clone interface.

---

## Phase 2 — "Interface → Digital Twin" create flow

**Objective:** new-interface entry that clones an existing interface
(all protocols) to another agent and records the twin link.

Create:
- `cmd/gateway/interface_twin_api.go` +
  `interface_twin_routes.go`: `POST /api/v1/interfaces/twin`
  (admin). Body: `{source_interface_id, target_agent_id,
  address_override?, ipv6_address_override?, name_override?,
  autosync bool}`. Handler: resolve source protocol → call the
  EXISTING `MigrationService` clone (`executeMigration`,
  mode="clone", cross-agent, with address overrides → Phase-2b remap
  copies+re-homes all peers/clients/connections). On job success →
  `createTwinLink(source, newClone, protocol, autosync)`.
  Reuse: `MigrationService.executeMigration` (switch wireguard/
  openvpn/ipsec already exists), subnet validation for the proposed
  target subnet, `parseInterfacePrefixes`.
- Target-subnet proposal helper: next free /24+/64 on target agent
  (reuse existing subnet-collision validation).

Frontend: new-interface wizard step-0 choice **Protocol | Digital
Twin**; twin branch = source picker + target-agent picker + subnet
(auto-proposed, overridable) + name + Autosync toggle → calls the
endpoint; progress via the existing migration-job status.

Tests: endpoint creates link + kicks the migration job per protocol
(sqlmock + job stub); rejects same-agent target.

---

## Phase 3 — Overview representation + Gap-Analyzer deep-link

**Objective:** make twins visible and one click from resolve.

Modify:
- Interface list DTO/query: add `twin_role` + counterpart label/agent
  (join `interface_twins`). Touch the unified interfaces query
  (`unified_vpn_repository.go` GetInterfaces/List) and the legacy
  interfaces list.
- Frontend interfaces views (UnifiedInterfacesView / Servers): chip
  `⇄ Twin of <src>@<agent>` on a clone, `⇄ N twins` on a source, +
  status dot from `last_sync_status`/drift count (green/amber/grey).
  "Twin" filter. Theme tokens only (the /users-accent idiom — light
  token + ring + `dark:` variant; structure on pure surface tokens).
- Gap-Analyzer (`GapAnalyzer.vue` / `UnifiedConnectionsView` route):
  accept `?parent=<id>&clone=<id>` (or router state) to pre-select +
  auto-Compare. The chip links here → the Gap-Analyzer is the twin
  detail/diff/manual-resolve surface (already built).

Tests: list query returns twin_role correctly; deep-link prefills.

---

## Phase 4 — Event-driven autosync engine

**Objective:** source change → clone converges, all protocols, full
delete propagation.

Create:
- `cmd/gateway/twin_autosync.go`:
  - `propagateToTwins(ctx, sourceInterfaceID, entityRef, op)` —
    central dispatch. Called once from each source mutating handler
    AFTER success (same handler set as Phase-1 guard, source side).
    Looks up autosync clones of that source; enqueues a debounced
    per-twin job.
  - per-twin debounced queue (in-process; coalesces bulk ops — a
    100-peer import → one pass). Job runs with the
    `twinEngineWriter` context flag set (bypasses the Phase-1 lock —
    the engine is the only legitimate clone writer).
  - recreate dispatch per protocol:
    - add/update source entity → ensure clone entity via
      `executePeerCloneMoveMultiProtocol`-equivalent path
      (`processOnePeer`/`processOneOpenVPNClient`/
      `processOneIPSecConnection`, mode="clone", allow_reassign).
      WG/AWG MAY use the lighter `executePeerSync` (optional opt).
    - delete source entity → delete the matched clone entity via the
      protocol's existing delete (immediate, full propagation).
  - entity pairing by name/pubkey (WG), client identity (OVPN),
    remote_id/identity (IPSec) — same pairing the Gap-Analyzer uses.
  - writes `last_sync_at/status/detail` on the twin row.

Modify: add the single `propagateToTwins(...)` call to each source
mutating handler (post-success).

Tests: dispatch coalescing; recreate-on-add, delete-on-delete per
protocol (sqlmock + clone-move stub); engine-writer context bypasses
the lock; no-op when source has no autosync twin.

Risk: hook fan-out across protocols. Mitigated: one call per site,
central logic; backstop (Phase 5) repairs any missed hook.

---

## Phase 5 — Backstop reconcile worker + Settings

**Objective:** safety net for missed/failed events + operator-tunable.

Create:
- `cmd/gateway/twin_backstop_worker.go`: structure mirrors
  `OverlayCleanupWorker` (Start/Stop/runOnce, firstTick 60 s, ticker).
  Wired in `gateway_core.go` next to `go overlayCleanupWorker.Start()`.
  Per pass: autosync twins only; skip if `last_sync_at` within one
  interval; per-twin advisory lock; max-N-twins/tick cap; WG diff via
  `BuildPeerSyncPlan`, OVPN/IPSec entity-set diff; repair deltas via
  the Phase-4 recreate path; clone-orphan deleted only after 2
  consecutive missing passes.
- Settings group "Digital Twin Autosync" in the existing DB-backed
  settings store (same pattern as notification thresholds — read every
  cycle, hot-tunable): keys `twin_autosync_enabled`,
  `twin_backstop_enabled`, `twin_backstop_interval_min` (def 15, min
  5), `twin_event_debounce_s` (def 10, min 2), `twin_max_per_tick`
  (def 25, 1–500), `twin_delete_confirm_passes` (def 2, 1–5). Env var
  fallback only.
- Settings UI section (reuse the settings page pattern) + docs entry
  (`web/public/docs/settings.md`).

Tests: worker skips fresh twins; 2-pass delete confirm; settings
override code defaults (DB-first, like notification thresholds).

---

## Cross-cutting

- Scope: all 4 protocols via clone-move/interface-migrate (verified
  multi-protocol). WG-only `/peers/sync` stays an optional WG optim.
- Loop safety: strictly source→clone; clone locked; idempotent no-op
  at steady state.
- Release discipline: per phase build via make, pre-commit gate, no
  emojis/personal-data, changelog (anonymized) + deploy-web + atomic
  tag/push — only on explicit go.
- Suggested release granularity: Phase 1+2 one release (inert until a
  twin is created), Phase 3 one, Phase 4+5 one (autosync goes live;
  ship with backstop + settings together).
