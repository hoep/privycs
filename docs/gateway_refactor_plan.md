# cmd/gateway Refactor Plan — Zero-Feature-Loss Edition

**Status:** draft, awaiting approval to start Phase 1
**Created:** 2026-05-31
**Owner:** single-maintainer decision
**Related:**
- `docs/production_readiness_plan.md` (Tier 0-4 hardening, complementary)
- `MEMORY.md` entry `project_gateway_refactor_plan.md`

## Why this exists

`cmd/gateway` is a monolithic package: 575 source files + 358 test files in a single Go package. Test coverage is stuck around 25 % despite continuous validation-branch farming (84 phases this session alone produced only +2.9 pp). The plateau is structural, not effort-related: handlers couple directly to DB connections, the WebSocket hub, the encryption key manager, and to each other. There are no internal seams to inject fakes against.

Proof-of-leverage from this session: `internal/vpn-service/infrastructure/performance` went **0 % → 83.1 %** in one focused work block once the underlying concurrency bugs were fixed. That package has clean boundaries — single struct, dependency-injectable, no globals. `cmd/gateway` does not, and cannot reach the CLAUDE.md-mandated 80 % bar in its current shape.

The two big project-wide drags:

| Package | Coverage | Share of project LoC |
|---|---|---|
| `cmd/gateway` | 25.4 % | ~60 % |
| `cmd/agent` | 5.9 % | ~18 % |

Refactoring `cmd/gateway` is the highest-leverage move toward 70 %+ project coverage and is the prerequisite for any honest production-readiness audit.

## The non-negotiable principle (per CLAUDE.md §0)

> UNTER KEINEN UMSTÄNDEN dürfen Features, Business Logic oder Funktionalitäten entfernt werden.

Operational constraints:

| Forbidden | Required |
|---|---|
| Removing any HTTP route, handler function, WebSocket message type, service method | Every route/handler/method present today exists after refactor with identical externally-visible signature |
| Changing API request/response shapes | Public JSON schemas frozen; verified by snapshot tests |
| Deleting service initialization, configuration loading, status tracking, deployment logic | All side-effects preserved; verified by end-to-end smoke against running gateway |
| Big-bang rewrites; multi-subsystem PRs | Each PR moves exactly ONE subsystem; system stays bootable and shippable after every commit |
| Touching DB schema or migrations | Repository extraction is a pure code reshuffle — no SQL changes |

## Safety mechanisms (built into every PR)

1. **Pre-PR baseline snapshot.** Full integration suite + curated HTTP smoke harness against the current gateway, responses saved. Post-refactor responses must be byte-identical (after timestamp normalization).
2. **Per-PR diff budget.** Max one subsystem per PR, max ~1500 lines moved. Larger gets split.
3. **Pure-move PRs only.** Structural PRs do code relocation + interface introduction, no behavior changes, no "while I'm here" cleanups. Behavior changes happen in separate follow-up PRs that are explicitly approved.
4. **Build at every commit.** `make gateway` + `make agent` must build at every commit, not just at the end of the PR. No "broken on this line, fixed two lines down" rebase tricks.
5. **HTTP route registration audit.** Every refactor PR runs a script diffing registered routes (method + path) between pre- and post-PR binaries. Any route deletion or addition is a red flag.
6. **WebSocket message switch audit.** Same as routes, for the WS dispatcher switch in `websocket_agent_connection.go`.
7. **Running-gateway smoke.** After each PR, restart privycs and exercise: auth login, list agents, list interfaces, add/remove peer, IPSec cert revoke, notification thresholds CRUD. Any regression rolls back the PR.

## Phase plan

### Phase 1: Pre-refactor groundwork (no code moves yet)

Goal: build the safety net before touching production code.

- **PR 1.1**: `scripts/audit_routes.sh` prints `METHOD PATH HANDLER` for every registered route. Baseline saved as `docs/refactor/routes_baseline.txt`. Added as soft CI step that diffs against baseline.
- **PR 1.2**: WebSocket message switch inventory in same style. Baseline: `docs/refactor/ws_messages_baseline.txt`.
- **PR 1.3**: `scripts/smoke_gateway.sh` — curl-driven checks covering the routes the UI hits in practice. Baseline run captured in `docs/refactor/smoke_baseline.json` with timestamps normalized.
- **PR 1.4**: Per-package coverage floor in `docs/coverage_floor.json` so coverage cannot regress during the moves.

After Phase 1: ~3-4 days, ZERO production code touched, safety net live.

### Phase 2: Repository extraction (highest leverage, lowest risk)

Pull pure SQL out of handlers into `internal/gateway/repository/`. Handlers still call them; only the *location* of the SQL moves.

- **PR 2.1**: `internal/gateway/repository/` skeleton with interfaces only — `AgentRepository`, `IPSecRepository`, `WireGuardRepository`, `OpenVPNRepository`, `UserRepository`, `NotificationRepository`. Empty bodies. Compiles, no callers yet.
- **PR 2.2**: One repository at a time. Move SQL bodies from `cmd/gateway/*.go` to `internal/gateway/repository/agent_repository.go`. Handlers now call `repo.GetAgent(ctx, id)` instead of running `db.Query(...)` inline. Hand off all SQL queries unchanged (same query string, same args, same scan target). Route audit must show zero delta.
- **PR 2.3 – 2.7**: Same as 2.2 for the other five repositories. One per PR.

Each PR: ~300-500 LoC moved. Per-PR review surface is small. Smoke harness runs before and after.

Phase 2 outcome: repositories are now mockable. Coverage of cmd/gateway handlers can rise via sqlmock against the new interfaces. Estimated +8-12 pp project once tests are added.

### Phase 3: Service layer extraction

Now that data access is behind interfaces, pull orchestration logic into services. Handlers shrink to: parse → validate → call service → render response.

- **PR 3.1**: `internal/gateway/services/` skeleton. Service interfaces only.
- **PR 3.2**: `AgentService` — move agent lifecycle (enrollment, JWT issuance, deployment trigger) from `cmd/gateway/agent_*.go` handlers into `services/agent_service.go`. Handlers in cmd/gateway now call `agentService.Enroll(ctx, req)`.
- **PR 3.3**: `IPSecService` — same pattern for IPSec PKI, swanctl config gen, cert revoke. **Highest-risk PR** — see "Areas requiring extra care" below.
- **PR 3.4**: `WireGuardService` — same for WG.
- **PR 3.5 – 3.7**: `OpenVPNService`, `NotificationService`, `SecurityService` (one per PR).

Each PR keeps the existing handler functions intact externally — signature, route, JSON shapes unchanged. Only the *body* changes from inline-everything to thin orchestrator.

Phase 3 outcome: cmd/gateway is now ~1/3 its current size; the rest lives in testable internal packages. Estimated +15-25 pp project.

### Phase 4: Handler thinning + final cleanup

- **PR 4.1**: Convert handlers to use a shared validation helper.
- **PR 4.2**: Extract WebSocket dispatch from `websocket_agent_connection.go` into `internal/gateway/ws/`. The switch statement stays; its case bodies become method calls on a `MessageDispatcher`.
- **PR 4.3**: Move workers (background goroutines like the notification dispatcher) into `internal/gateway/workers/`.

Phase 4 outcome: cmd/gateway is mostly HTTP routing + main. Estimated +5-10 pp project.

## What is specifically protected from breaking

| Protected | How |
|---|---|
| All 95+ HTTP routes | Per-PR audit script diff |
| All WebSocket message types | Per-PR `ws_messages` audit |
| JSON request/response shapes | Smoke harness response-body comparison |
| Auth flow (`test@test.com` login) | Smoke harness includes auth |
| Agent enrollment flow | Smoke harness includes enrollment |
| IPSec PKI gen + revoke | Smoke harness includes IPSec ops |
| Notification thresholds CRUD | Smoke harness includes notifications |
| Database schema | No migrations touched in any of these phases |
| WebSocket-only architecture | Phase 4 keeps existing dispatch, just relocates it |

## Areas requiring extra care (load-bearing bug-fix history)

These code paths have layered fix history captured in `MEMORY.md`. They are the **highest-risk areas** for accidental regression. PRs touching any of them must reproduce the relevant scenarios in the smoke harness before being merged.

| Area | Why it's risky | Memory references |
|---|---|---|
| IPSec strongSwan integration | Split-brain daemon issue, recently fixed in v0.8.4.82 | `project_ipsec_strongswan_split_brain.md`, `project_ipsec_no_incremental_agent_cmd.md` |
| Overlay routing + namespaces | SetNamespace race, exit-namespace return-route gap | `project_overlay_setnamespace_race.md`, `project_exit_namespace_return_route.md` |
| Shielded-client IPv6 routing | veth fe80 sinkhole regression | `project_shielded_ipv6_veth_linklocal_sinkhole.md` |
| Cross-protocol IPv6 helpers | Symmetric source-rule + return-route requirement | `feedback_xproto_ipv6_return_route.md` |
| DNS table-100 routing | dnsmasq + CoreDNS + iOS DoT interaction | Multiple entries under DNS in `MEMORY.md` |
| Agent key encryption chain | Two-stage AES-GCM, tolerant accessor pattern | `project_agent_key_encryption.md`, `feedback_key_material_tolerant_accessor.md` |
| Notification flapping + cooldown | DB-overrides-code defaults | Notification section in `MEMORY.md` |
| Digital-twin migration | Rollback symmetry + cleanup gaps | `project_twin_full_parity_matrix.md`, `project_migration_rollback_*` |

For any of these, the refactor PR plus the smoke regression must explicitly cover the past-failure scenario, not just the happy path.

## What I will NOT do during the refactor

- NO new features mixed into refactor PRs.
- NO dependency upgrades during refactor.
- NO "while I'm here, this naming is bad" renames in code that's being moved.
- NO changing error messages, log lines, or response codes.
- NO touching IPSec / twin-clone / domain-routing beyond strictly necessary SQL relocation.
- NO pushing without explicit user approval at each phase boundary.
- NO removing the `cmd/gateway` known-panic test skip list — those have out-of-scope panic backgrounds.

## Cost vs. payoff comparison

| Path | Cost | Best-case coverage | Risk |
|---|---|---|---|
| Continue farming alone | 100+ phases × 30 min ≈ 3-5 weeks | ~30-35 % project, plateau | Low risk, diminishing returns |
| Refactor + targeted tests | 5-7 weeks structured work | 60-75 % project realistically reachable | Some refactor risk — protected by integration + smoke tests during moves |
| Refactor first, then farm rest | 5-7 weeks + 1-2 weeks farming the long tail | 75-85 % project (CLAUDE.md target) | Best return on time |

## Phase boundaries requiring explicit approval

1. End of Phase 1 (safety net): proceed to Phase 2?
2. End of Phase 2 (repository extraction): proceed to Phase 3?
3. End of Phase 3 (service extraction): proceed to Phase 4?
4. At any PR within a phase that produces an unexpected diff in the route audit, ws_messages audit, or smoke harness: pause and reconcile before continuing.

## Open questions before starting

- Per-PR review cadence — individual review of every PR, or batch Phase 1 (audit scripts only, no production code) as one approval?
- Branching model — separate `refactor/gateway` long-lived branch, or directly on `main`? (Direct-on-main matches current project flow but means each PR must be independently shippable; the long-lived branch is safer but creates merge debt with concurrent fixes.)
- Smoke harness scope — minimal (auth + 5 most-used routes), medium (~20 routes covering all CRUD), or full (every documented endpoint)? Larger harness = better safety but slower to build and slower per-PR.

These are the only decisions blocking Phase 1.1. Everything else has a documented default in this plan.
