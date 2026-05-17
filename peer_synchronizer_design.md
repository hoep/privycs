# Per-Peer Digital-Twin Synchronizer — Implementation Plan

## Goal

Extend the Gap-Analyzer from read-only diff to **actionable sync**: per
matched peer pair, pick a **base** side and project its definition onto
the twin — writing canonical DB state, re-homing address-relative
fields into the target interface subnet, then driving the existing
deploy/reconcile pipeline so the generated confs + the running agent
match. No hand-written conf files: the DB is the source of truth, confs
are generated (validated end-to-end across the v0.8.4.45–.49 work).

## Architecture decision (made; override if desired)

- **v1 = per-peer base.** One side wins ALL syncable fields for that
  peer. Simplest, safest, directly serves the digital-twin use case.
- **v2 (optional) = per-field base.** Granular "take this field from
  parent, that from clone". More powerful, materially more UI/endpoint
  complexity. Documented as a phase-2 enhancement, not built first.
- **Phase 1 protocol scope = WireGuard / AmneziaWG.** Uniform per-peer
  bypass/excluded/peer-update APIs. IPSec (TS-narrowing) + OpenVPN are
  phase 2 (different mechanisms).

## Field taxonomy (the critical guardrail)

| Field | Sync rule |
|---|---|
| Bypass Networks, Excluded Networks | **verbatim** — absolute networks, copy base set onto target via per-peer APIs |
| Networks behind peers (`peer_networks`), Networks behind server (`server_networks`) | **verbatim** — DB columns |
| AllowedIPs routed prefixes (non /32,/128) | **verbatim** |
| **VIP / `wg_interface_ip` / host /32,/128 in `allowed_ips`** | **NEVER verbatim → host-preserving re-home into the TARGET interface subnet** (reuse `extractSubnetPrefix`/`extractIPv6Prefix` REPLACE, i.e. the Phase-2b transform). Copying these verbatim is exactly the clone bug we spent this session eradicating. |
| keys, keepalive, endpoint, health, handshake, latency, mtu, flags | **out of scope** — not part of twin identity |

## Backend

### New orchestration endpoint
`POST /api/v1/vpn/peers/sync` (admin, JWT)

Request: `{ base_peer_id, target_peer_id, fields[] (optional, default all) }`

No `dry_run`: the Gap-Analyzer view IS the preview/diff. A server-side
dry-run mode would just duplicate it. Safety comes from the UI
preview + explicit confirm before the call is made (the operator has
already seen exactly this diff in the analyzer).

Steps (server-side; the gateway computes its OWN authoritative plan —
it never trusts client-sent values for a mutation):
1. Load base + target peer rows + their parent/target interface
   addresses.
2. Compute the per-field plan: for each syncable field, determine
   `verbatim` value or `re-homed` value (address fields → swap prefix to
   target interface subnet, preserve host octet / v6 suffix).
3. Apply:
   a. write DB peer fields (mirror `HandleUpdatePeer` DB write — note:
      that handler is DB-only by design),
   b. reconcile bypass/excluded via existing per-peer endpoints
      (`listPeerBypassNetworks`/add/delete, excluded variant),
   c. fire the **existing** interface redeploy / overlay-sync trigger
      for the target agent (the proven push path) so the agent
      regenerates the interface conf + applies + the
      overlay/bypass reconcile runs,
   d. return applied diff.

Idempotent: re-running on an already-synced pair is a no-op (plan
empty). Address re-home is a no-op when target already in its subnet.

### Reuse map (minimal new code)
- Diff/plan: extract Gap-Analyzer field model into a shared evaluator.
- Re-home: existing `extractSubnetPrefix` / `extractIPv6Prefix`.
- Bypass/excluded write: existing per-peer endpoints.
- Peer DB write: existing `HandleUpdatePeer` internals.
- Deploy/conf-regen/agent-apply: existing interface deploy + overlay
  push + `OverlayCleanupWorker` reconcile (all validated this session).

## Frontend (Gap-Analyzer)

- Per peer-pair: a **base toggle** (parent ⇄ clone) + a **"Sync to
  base"** button (only enabled when that peer has gaps).
- Click → preview modal = the existing per-field diff with the
  resulting post-sync value shown (re-home applied), each row
  classified `will copy` / `will re-home` / `unchanged`.
- Explicit **Confirm** (states: mutates a production peer + triggers an
  agent reconcile). Headless UI `Dialog`; theme tokens only.
- On confirm → call endpoint (`dry_run=false`), toast result, auto
  re-run Compare to show the now-green twin.
- Bulk option (later): "Sync all gapped peers to <base interface>".

## Safety model

- Preview-then-confirm; no silent mutation.
- Dry-run plan == the diff the operator already trusts.
- Address fields re-homed, never verbatim (encoded in the evaluator,
  unit-tested like the existing remap helpers).
- Idempotent + reuses the proven reconcile, so a partial failure
  self-heals on the next cadence.
- Phase-1 confined to WG/AWG; IPSec/OpenVPN explicitly rejected by the
  endpoint until phase 2.

## Phasing

1. Shared diff/plan evaluator + re-home rules + unit tests.
2. `POST /api/v1/vpn/peers/sync` — evaluator + apply path (DB write +
   bypass/excluded reconcile + deploy trigger). Dormant until a caller
   exists (UI in phase 4 or manual curl); building != invoking.
3. (folded into 2 — no separate dry-run phase)
4. Gap-Analyzer UI (base toggle, preview/confirm, single-peer).
5. Bulk "sync all gapped peers".
6. Phase 2: per-field base; IPSec/OpenVPN.

## Risks & mitigations

| Risk | Mitigation |
|---|---|
| Address copied verbatim → recreates clone bug | Re-home enforced in evaluator; unit tests mirroring `remapClonedPeerSubnets` tests; address rows shown as "will re-home" in preview |
| Partial apply (DB ok, push fails) | Reuses idempotent reconcile; next cadence converges; endpoint returns per-step status |
| Wrong base picked | Mandatory preview + explicit confirm naming the base |
| IPSec/OpenVPN mis-synced via WG assumptions | Endpoint hard-rejects non-WG/AWG in phase 1 |

## Test plan

- Unit: evaluator (verbatim vs re-home per field type; v4 octet / v6
  suffix preservation; subnet-shift = no-op).
- Integration (dry-run): plan matches Gap-Analyzer diff exactly.
- E2E: sync a deliberately-misaddressed clone peer → DB re-homed,
  client-conf download correct, agent conf regenerated, Gap-Analyzer
  goes green, no collateral on sibling peers.
