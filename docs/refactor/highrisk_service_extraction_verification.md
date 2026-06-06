# High-Risk Service-Extraction — "did we break a function?" verification concept

**Status:** concept, 2026-06-03
**Scope:** the service-layer extraction (Phase 3) of the gateway's *extra-care*
subsystems — IPSec PKI/strongSwan, agent enrollment/key-encryption, WireGuard
apply, overlay/namespace routing, DNS table-100, notification flapping, twin
migration. (See `docs/gateway_refactor_plan.md` §"Areas requiring extra care".)
**Why it's separate:** the low-risk extractions (web_access, whitelist,
site_gateway_latency, domain_routing CRUD, vpn_peers) are verified by *unit tests
+ route/WS audit + a GET-sweep smoke*. That is **not enough** for the extra-care
subsystems, because their load-bearing behaviour is in **write paths and
side-effects** (cert deploy, agent config push, namespace setup, two-stage
decrypt) that a GET sweep never exercises, and each carries a documented
production-incident history that a happy-path test won't catch.

---

## The core principle

A pure-move refactor breaks a function in exactly one of four ways. The verification
stack is designed so that **each failure mode is caught by at least one layer**:

| Failure mode | Example | Caught by |
|---|---|---|
| Changed response shape / status / message | a 500 message merged, a JSON key dropped | L3 characterization test |
| Changed *control flow* (validation reordered before/after a side-effect, an early-return lost) | validate-after-DB ordering bug (hit in 3.5) | L3 + L4 |
| A side-effect dropped, duplicated, or reordered | the agent config push no longer fires, or fires twice | L4 side-effect spy + L5 live smoke |
| A past-incident regression reintroduced | strongSwan split-brain, namespace race, key-encryption round-trip | L5 scenario probe |

---

## The verification stack (per high-risk PR)

Run **bottom-up**; a failure at any layer blocks the PR.

### L0 — pre-push hard gate (existing, automatic)
`make gateway` + `go vet ./...` + gofmt + gosec. Compiles tests too (catches
white-box test breakage). Already enforced by the pre-push hook.

### L1 — service unit tests (mandatory, "always build tests if missing")
The extracted orchestration, exercised against a **fake store** (no DB). Cover
*every* branch: each validation message, each default, each error-mapping
(Validation→400 / Conflict→409 / NotFound→404 / raw→500), and the "ignored
read-back error" quirks. This is the layer that makes the logic *testable at all*
— the whole point of the extraction. Target ≥90% on the service file.

### L2 — route + WS audit (existing, mandatory)
`scripts/audit_routes.sh --diff` and `audit_ws_messages.sh --diff`. Drift must be
**line-number-only** — prove it (`diff <(strip line nums baseline) <(strip line
nums fresh)` is empty), then `--baseline`. Any method/path/handler/message
*content* change is a red flag: a pure move never adds or removes a route or a WS
case.

### L3 — handler characterization test (NEW for high-risk; write BEFORE the move)
A "golden response" test on the **handler** (not the service): for a curated set
of requests (happy + each error branch), assert the exact `{status, JSON body}`.
Write it against the **pre-change** handler so it captures today's behaviour, then
keep it green across the move. This is the safety net the plan's "Phase 1 baseline
snapshot" prescribes, made per-handler. It catches response-shape / status /
message / control-flow drift that L1 (which tests the service in isolation)
cannot. Use `newSQLMockDBManager(t)` + sqlmock expectations, or a fake repo, so it
runs without a DB. **If the handler has no such test, writing it is part of the
PR** (per the standing "always build tests if missing" rule).

### L4 — write-probe in the smoke harness (NEW; add BEFORE the move)
`scripts/smoke_gateway.sh` is today a GET-sweep + auth; its critical-write probes
are a per-PR TODO (line ~252). For an extra-care subsystem, **add its write probe
first**: a curated, **self-cleaning** write that drives the load-bearing path
end-to-end through the running gateway, with the (normalized) response captured to
`docs/refactor/smoke_baseline.json`. Self-cleaning = create-then-delete in the
same probe, or operate on a dedicated `agent_smoketest*` fixture, so the live
system is left untouched. This is what verifies the **side-effect actually still
happens** (the cert is written, the agent gets the config), which no in-process
test can.

### L5 — past-incident scenario probe (NEW; the decisive layer)
Each extra-care area has a load-bearing bug history in `MEMORY.md`. The PR must
**reproduce that scenario** in the smoke run, not just the happy path — a pure
move that silently reintroduces one of these is the worst outcome. Per subsystem:

| Subsystem | Past incident (memory) | Scenario the probe must assert |
|---|---|---|
| IPSec / strongSwan | split-brain: two daemons (`project_ipsec_strongswan_split_brain`) | after a connection/cert op, `strongswan-starter` is disabled and only one daemon holds the sockets |
| IPSec PKI | revoke route is `DELETE …/{id}` not POST `/revoke` (memory) | cert create → **revoke** → cert is in CRL + 200, exact route |
| Agent enrollment | key-encryption two-stage AES-GCM + tolerant accessor (`project_agent_key_encryption`, `feedback_key_material_tolerant_accessor`) | enroll a test agent → the stored `*_encrypted` blob **round-trips** through the tolerant accessor; a malformed blob does not hard-fail |
| WireGuard apply | overlay SetNamespace race / exit-ns return route / veth fe80 sinkhole | after a peer/interface op, namespace + return-route state matches the admin overlay-inventory endpoint (`reference_overlay_inventory_diag`) |
| DNS table-100 | dnsmasq+CoreDNS+iOS interaction | table 100 still carries routes for all VPN subnets after a domain-routing change |
| Notification | DB `notification_thresholds` overrides code defaults | threshold CRUD reads/writes the DB row, not the code preset |

The scenario probe lives in the smoke harness (or a dedicated integration test)
and is the explicit gate the plan demands: *"PRs touching any of these must
reproduce the relevant scenario in the smoke harness before being merged."*

---

## The hard rule that makes high-risk extractions safe

**Extract ONLY pure logic; leave every side-effect and system call in the
handler — and do not reorder them relative to the persist.**

Concretely, in the first PR for a high-risk subsystem the service may own:
validation, defaulting, field merge, request-DTO build, error→status mapping.
It must **not** own (yet): the WS push to the agent, the cert/swanctl deploy,
the namespace/iptables setup, the encryption key access, the `go …` goroutine
fan-out. Those stay in the handler, in the same order. This bounds the blast
radius to "moved some pure computation" — which L1+L3 fully characterize — and
keeps the load-bearing side-effects byte-for-byte where they were, which L4+L5
confirm at runtime.

Two ordering traps already seen, both relevant here:
1. **validate-before-DB** (hit in domain_routing 3.5): moving validation into a
   service that is constructed from `g.dbManager.GetDB()` makes the handler touch
   the DB *before* validating. Keep pure validators as **package functions** (no
   store) — see `services.NormalizeRulePattern` — or construct the service
   lazily. L3 with a nil/misconfigured dbManager catches this.
2. **two-message merge** (hit in domain_routing 3.6): a handler with distinct
   500 messages for two repo calls cannot be fully swallowed into one service
   method without changing a message. Keep the first call (and its message) in
   the handler; pass its result into the service. L3 catches the message change.

---

## Per-PR checklist (high-risk)

```
[ ] L0  make gateway && go vet ./... && gofmt -l (clean) && gosec gate
[ ] L1  service unit tests, all branches, fake store, ≥90% service file
[ ] L3  handler characterization test written/extended (BEFORE the move),
        pins status+JSON+messages for happy + every error branch; green after
[ ] L4  smoke write-probe for this subsystem added (self-cleaning) + baselined
[ ] L5  past-incident scenario probe reproduced in the smoke run, asserts the
        documented failure cannot recur
[ ] L2  routes + WS audit: line-only drift, proven, baselines refreshed
[ ] live ./privycs-stop && ./privycs-start (branch binary) -> smoke --diff
        == "no drift from baseline"; the write-probe + scenario probe pass
[ ] side-effects unchanged: WS push / deploy / namespace / encryption still in
        the handler, same order; spied in L3
[ ] commit -> push refactor/gateway ONLY; revert (git mv / Edit, never git
        restore) if any layer flags drift
```

---

## Sequencing recommendation

Do the extra-care subsystems **least-deep first**, to harden the L3/L4/L5
machinery on a recoverable target before the deepest:

1. **AgentService — listing/status/config first** (not enrollment). Build the L3
   characterization + L4 write-probe scaffolding here.
2. **AgentService — enrollment** (adds the L5 key-encryption round-trip probe).
3. **WireGuardService** (adds the overlay/namespace L5 probe via the
   overlay-inventory endpoint).
4. **IPSecService** — the plan's highest-risk — last, with the split-brain +
   revoke-route L5 probes fully in place.

Each step reuses the probes built by the previous one, so the verification cost
amortizes.
