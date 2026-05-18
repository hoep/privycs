# Interface Digital Twin — Design

## Goal

A new "Interface → New → **Digital Twin**" option (sibling to the
protocol-based create flow): pick an existing interface + a *different*
agent → it is cloned there with **all peers**, addresses re-homed into a
new subnet. An optional **Autosync** keeps the clone continuously
matching the source via the per-peer synchronizer. Twins are visibly
marked in the interface overviews and link straight into the
Gap-Analyzer.

Almost no new mutation code — this is orchestration over parts already
shipped this cycle (v0.8.4.59): MigrationService clone (cross-agent +
Phase-2b re-home), `POST /api/v1/peers/sync` + the plan evaluator,
clone-move, and the Gap-Analyzer as the diff/detail view.

## A. Create flow

"New Interface" wizard gets a first-step choice: **Protocol** (today's
path) or **Digital Twin**. Twin path:

1. Select **source interface** + **target agent** (must differ from the
   source's agent).
2. Target subnet: auto-propose the next free /24 + /64 on the target
   agent (validate non-colliding via existing subnet checks); operator
   may override.
3. Optional **interface name override**; **Autosync** toggle (default
   off).
4. Execute = the existing MigrationService clone, `mode="clone"`,
   cross-agent, with the address override → Phase-2b remap copies +
   re-homes every peer (host identity preserved, the clone-bug
   guardrail we fixed). On success, record the twin link.

No new clone engine; the wizard is a thin front-end + link recording.

## B. Data model

New table (one migration), keeps `wireguard_interfaces` untouched:

```
interface_twins(
  id, source_interface_id, clone_interface_id UNIQUE,
  autosync BOOLEAN DEFAULT false,
  created_at, last_sync_at, last_sync_status, last_sync_detail
)
```

- One source may have many clones; a clone has exactly one source
  (UNIQUE clone_interface_id).
- Deleting either interface cascades the row.

## C. Autosync engine (DECIDED)

**Event-driven (primary)** — decision #1. Every source-side mutation
that changes twin-defining state, on success, enqueues a debounced
twin-propagation job per autosync clone:

- mutation sites: peer/client/connection add · update · delete;
  bypass/excluded add/delete; interface network-def change.
- a single central dispatch `propagateToTwins(sourceInterfaceID,
  entityRef, op)` is called from those handlers (one call site each,
  not logic duplicated), pushed onto a per-twin debounced queue
  (coalesces bulk ops, e.g. a 100-peer import → one pass).

**Protocol-uniform mechanism = recreate (decision #4 = all protocols).**
Because the clone is locked (decision #3) there is no clone-side drift,
so the engine only maps source→clone:

- add / update of a source entity → ensure the clone entity via
  `clone-move` (multi-protocol: WG/AWG, OpenVPN, IPSec — already
  exists, re-homes addresses). WG/AWG MAY use the lighter in-place
  `POST /api/v1/peers/sync` as an optimization; functionally optional.
- delete of a source entity → **propagate the delete fully**
  (decision #2): immediately remove the matching clone entity via that
  protocol's existing delete path. No grace — full propagation.
- No new per-protocol sync code: clone-move + interface-migrate already
  cover all four protocols; the engine is a dispatcher.

**Backstop reconcile worker (DECIDED — keep).** Pure event-driven means
a missed/failed event = permanent drift; the backstop is the safety
net. Concrete cadence:

- firstTick 60 s after gateway start; base interval **15 min**;
  ±20 % per-twin jitter.
- **Settings-configurable (DB-backed, live)**: a "Digital Twin
  Autosync" settings group read by the worker every cycle (no restart),
  following the existing settings pattern (e.g. notification
  thresholds). Knobs + defaults + guardrails: autosync global enabled
  (on); backstop enabled (on); backstop interval min (15, min 5);
  event debounce s (10, min 2); max twins/tick (25, 1–500); delete
  confirm passes (2, 1–5). Env var only as fallback/override. Per-twin
  `autosync` stays a per-twin flag; these are the global engine knobs.
- Per pass, only `autosync=true` twins; **skip a twin whose
  `last_sync_at` is within one interval** (an event already converged
  it) → the backstop only touches stale/drifted twins, never fights an
  in-flight event sync.
- Per-twin advisory lock + a global "max N twins per tick" cap so many
  twins cannot stampede the agents.
- Diff per protocol: WG/AWG `BuildPeerSyncPlan`; OpenVPN/IPSec
  entity-set diff (name/pubkey/identity pairing). Repair only the
  deltas via the same recreate engine. Idempotent — an in-twin twin is
  one cheap diff, no writes.
- Deletion: the event path deletes immediately (decision #2). The
  backstop deletes a clone-orphan only after it has been seen missing
  for **2 consecutive passes** — same full-propagation outcome, the
  2-pass confirmation only suppresses a race where the source entity is
  mid-creation.
- Writes `last_sync_at/status/detail` + per-twin drift count → feeds
  the overview status dot (green/amber).

Direction is **strictly source → clone**, idempotent (an in-twin entity
is a no-op), no loop.

## D. Overview representation

- **Clone interface** card/row: a chip `⇄ Twin of <source>@<agent>` +
  autosync state dot: green = autosync on & in-sync, amber = autosync
  on but drift pending, grey = manual (autosync off). Click → opens the
  Gap-Analyzer pre-selected on this pair.
- **Source interface**: chip `⇄ N twin(s)` (+ aggregate autosync dot).
- Unified interfaces view: a "Twin" filter and the same chip; the chip
  IS the entry point to the Gap-Analyzer (which is now the twin
  detail/diff/resolve surface).
- A managed clone is read-only (decision #3): edit controls disabled +
  a "managed digital-twin mirror — edit the source" note; server
  rejects mutations regardless of the UI.

## E. Reuse map (minimal new code)

| Need | Reuse |
|---|---|
| Clone incl. all peers, cross-agent, re-home | MigrationService clone + Phase-2b remap |
| Per-peer convergence | `executePeerSync` + `BuildPeerSyncPlan` |
| Add missing peer on clone | clone-move endpoint |
| Diff / manual resolve UI | Gap-Analyzer (pre-filter by twin pair) |
| Reconcile worker shape | OverlayCleanupWorker pattern + grace |
| New code | `interface_twins` table + migration; twin-create wizard step + link write; autosync worker (diff+dispatch+delete-with-grace); overview chips |

## F. Phasing

1. `interface_twins` migration + `isManagedTwinClone` guard wired into
   all protocols' mutating handlers (decision #3) + UI read-only.
2. Twin-create wizard step (reuse interface-migrate, all protocols) +
   record link. Manual diff/resolve already works via Gap-Analyzer.
3. Overview chips + Gap-Analyzer deep-link by twin pair.
4. Event-driven autosync: central `propagateToTwins` dispatch +
   debounced per-twin queue + recreate engine (clone-move add/update,
   protocol delete on remove; full deletion). Status surfaced.
5. Backstop reconcile (if kept). Later: WG in-place `/peers/sync`
   optimization; multi-clone fan-out dashboard; event-driven for
   OpenVPN/IPSec mutation sites if any are not yet hookable.

## G. Decisions (RESOLVED) + clone lock

1. **Autosync engine** → event-driven primary (debounced dispatch from
   mutation sites) + a kept backstop reconcile worker (15 min,
   stale-only, 2-pass delete confirm) — see section C.
2. **Deletion propagation** → full: source delete immediately deletes
   the clone entity, no grace.
3. **Clone editability** → hard-locked. A managed clone (row in
   `interface_twins.clone_interface_id`) is read-only:
   - **Server-side guard** `isManagedTwinClone(interfaceID)` injected
     into every mutating handler across all protocols (interface
     update/delete, peer/client/connection add/update/delete,
     bypass/excluded) → 409 `managed digital-twin clone — edit the
     source`. UI disables the controls + shows the managed-mirror note.
   - Synergy: no clone-side drift ⇒ autosync is purely source→clone,
     which is why the recreate engine stays simple and protocol-uniform.
   - The autosync engine itself is exempt (it is the only writer of the
     clone) — guard checks an "internal" context flag.
4. **Scope** → all protocols. Create-twin (interface-migrate) and
   add/clone (clone-move) already cover WG/AWG/OpenVPN/IPSec. In-place
   `/peers/sync` is WG/AWG-only and used only as an optional WG
   optimization; all-protocol parity comes from the recreate engine.

## H. Risks / mitigations

- Re-home correctness: covered — Phase-2b + evaluator, unit-tested.
- Sync loop: impossible — strictly source→clone, idempotent no-op at
  steady state.
- Destructive deletion: grace period + explicit log + decision G2.
- Cross-agent keys: clone-move already re-encrypts for target agent.
- Subnet collision on target agent: existing subnet validation +
  address override drives the proven remap.
