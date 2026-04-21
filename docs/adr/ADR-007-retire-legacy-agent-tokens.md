# ADR-007: Retire Legacy agent-token Authentication

**Status:** Proposed (discussion phase)
**Date:** 2026-04-20
**Deciders:** Privycs Engineering
**Related:** Production_ready.md finding P0-2 — this ADR is the structured disposition of that finding.

---

## Context

Privycs's gateway currently accepts two distinct WebSocket authentication methods for agents:

1. **JWT-based enrolled agents** — standard path, generated via `privycs-agent enroll` flow, validated against the gateway's signing key.
2. **Legacy `agent-token-<id>` prefix** — any token presented that starts with the literal string `"agent-token-"` is accepted as a valid agent without further validation. The `<id>` part is extracted as the AgentID and the connection proceeds.

The legacy path was introduced during early development when enrollment wasn't yet implemented. It was never removed. Agents still generate these tokens automatically when no JWT enrollment exists (`cmd/agent/agent_factory.go:47-49`). A related issue: `SkipTLSVerify: true` is hardcoded in `agent_factory.go:59` — not read from config — which compounds the problem because an attacker on the same network segment can MITM the WebSocket channel and present an arbitrary `agent-token-foo` string.

### Why this is critical

A rogue process that opens a WebSocket connection to the gateway and presents *any* string starting with `agent-token-` receives:

- All overlay-routing commands (including peer IPs, encryption material)
- PKI material via `ipsec_load_cert` and `ipsec_load_key` WebSocket commands
- Configuration pushes (DNS servers, firewall rules, iptables configuration)

An attacker could redirect client traffic, harvest TLS certificates, or configure VPN tunnels for man-in-the-middle interception. This violates the Zero Trust principle stated in CLAUDE.md §2.1 and the mTLS requirement in §2.2 ("JWT + mTLS + API keys für alle Services").

### Why it has not been fixed already

The legacy path cannot be removed without first migrating every still-enrolled legacy agent to JWT enrollment. An immediate hard cut would disconnect every active agent and break production overlay routing for every Privycs deployment. The fix therefore requires a staged migration plan, not a one-commit patch — hence this ADR.

## Decision (Proposed)

Retire the `agent-token-` prefix authentication path entirely. The gateway will accept only JWT-based agent authentication after the migration completes. Execution in four phases over ~4-6 weeks of calendar time:

- **Phase 1 — Inventory (1 day):** SQL report of all agents still using legacy tokens, their last-seen timestamp, their deployment locations.
- **Phase 2 — Agent Dual-Mode (2-4 weeks):** Agent code ships a new release that prefers JWT enrollment, retains legacy-token as fallback, and periodically attempts JWT re-enrollment if the legacy-token path is still in use. Deploy this release to all agents first.
- **Phase 3 — Gateway Log-Only Phase (2 weeks):** Gateway logs `WOULD-REJECT legacy-token from agent=X` every time the legacy path is taken, but still accepts the connection. Dashboard query tracks whether any agent still relies on legacy. Goal: observe zero hits.
- **Phase 4 — Enforcement (scheduled maintenance window):** Remove the `strings.HasPrefix(token, "agent-token-")` branch from `websocket_auth_handler.go`. Fix `SkipTLSVerify` to read from config with default `false`. Deploy in a scheduled maintenance window with operator runbook.

## Considered Options

| Option | Pro | Contra |
|---|---|---|
| **Staged four-phase migration** (recommended) | Zero surprise downtime. Every agent gets a chance to migrate automatically. Observability-first — enforcement only when telemetry proves readiness. | 4-6 weeks calendar time. More operational steps. |
| **Hard cut in a single release** | Minimal engineering time | Disconnects every legacy agent simultaneously. Unacceptable under "no functionality break" requirement. |
| **Flag-based retirement only (keep code)** | Some reversibility | Preserves the dangerous code path; an operator flipping the flag the wrong way re-opens the bypass. Inferior to physical code removal. |
| **Upgrade legacy-token to a real HMAC-signed token** | Faster path to cryptographic strength | Introduces a third auth method and associated complexity. JWT already does the job. |
| **Status quo** | No effort | Unacceptable — production system accepts any `agent-token-*` string as authenticated. |

## Criteria to Finalize

- [ ] Inventory query executed, list of legacy agents produced, ownership confirmed per site
- [ ] Agent dual-mode release built, tested, deployed to staging
- [ ] Auto-re-enrollment flow tested on a legacy-only agent instance
- [ ] `WOULD-REJECT` log format agreed and dashboard query designed
- [ ] Maintenance-window runbook written (pre-checks, go/no-go, rollback)
- [ ] `SkipTLSVerify` config key added to agent config schema, default `false`
- [ ] Communication plan for external customers whose agents are affected

## Open Questions

- What is the operator experience when an agent auto-re-enrolls? Transparent, or does it need an admin confirmation step in the gateway UI?
- Should the agent's legacy-fallback code remain forever as a "break-glass" path guarded by an explicit config flag, or should it be physically removed from the agent binary at enforcement time?
- How do we handle air-gapped or disconnected agents that cannot reach the enrollment endpoint during the dual-mode phase? Manual re-enrollment runbook needed.
- Is the existing JWT enrollment endpoint rate-limited enough to handle a potential thundering herd of re-enrolling agents during Phase 2?
- Does the `SkipTLSVerify=false` default break any lab / staging deployments that use self-signed gateway TLS? Needs a `PRIVYCS_AGENT_SKIP_TLS_VERIFY=true` override for those environments.

## Consequences (if accepted)

### Positive

- Zero Trust and mTLS statements in CLAUDE.md become truthful, not aspirational.
- Closes the P0-2 finding from the production-readiness review.
- Removes a dead code path from the gateway, reducing audit surface and long-term maintenance cost.
- Compatible with future agent-identity improvements (ADR-002..006 post-quantum tracks etc.).

### Negative

- Requires a coordinated deployment across gateway and agent fleets; operators must run the migration runbook.
- Legacy agents that are not reachable during Phase 2 require manual intervention at enforcement time.
- Documentation and support materials must be updated.

### Neutral

- No customer-visible feature change. The VPN tunnels themselves continue to work identically.

## Next Steps (if accepted)

1. Produce inventory query + send to ops for field verification
2. Implement agent dual-mode release (Phase 2)
3. Implement gateway `WOULD-REJECT` logging with dashboard (Phase 3)
4. Draft maintenance-window runbook and communication plan
5. Full ADR accept → schedule Phase 4 cut-over window
6. Post-cut-over: cleanup commit removing the legacy prefix branch and hardcoded `SkipTLSVerify`

## References

- Production_ready.md finding P0-2
- CLAUDE.md §2.1 (Security), §2.2 (Architecture — mTLS requirement)
- OWASP Top 10 2021 A07 — Identification and Authentication Failures
- SOC 2 CC6.1 (Logical Access)
