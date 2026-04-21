# Architecture Decision Records

This directory contains Privycs's Architecture Decision Records (ADRs). Each ADR documents a significant architectural or technical decision, including its context, the options considered, the final decision, and its consequences.

## Why ADRs?

Decisions accumulate over time. Without a written record, future engineers have to re-derive the reasoning from code, Slack threads, or institutional memory — often imperfectly, often not at all. ADRs exist to make decisions explicit, searchable, and reversible with full context.

A good ADR answers three questions for a reader encountering the relevant code a year later:

1. What problem were we solving?
2. What did we decide, and why?
3. What did we explicitly not do, and why not?

## Index

| # | Title | Status | Topic |
|---|---|---|---|
| [001](ADR-001-reject-amneziawg.md) | Reject AmneziaWG for Production Use | Accepted | Stealth / DPI evasion |
| [002](ADR-002-wireguard-post-quantum-rosenpass.md) | WireGuard Post-Quantum Key Exchange | Proposed | Quantum resistance |
| [003](ADR-003-ipsec-post-quantum-rfc9370.md) | IPSec Post-Quantum Key Exchange via RFC 9370 and ML-KEM | Proposed | Quantum resistance |
| [004](ADR-004-openvpn-post-quantum-oqs.md) | OpenVPN Post-Quantum TLS via OQS-Provider | Proposed | Quantum resistance |
| [005](ADR-005-openvpn-tls-stealth-profile.md) | OpenVPN-over-TLS-443 as the Platform Stealth Profile | Proposed | Stealth / DPI evasion |
| [006](ADR-006-wireguard-stealth-wrapper.md) | WireGuard Stealth Wrapper (Shadowsocks-2022 via sing-box) | Proposed | Stealth / DPI evasion |
| [007](ADR-007-retire-legacy-agent-tokens.md) | Retire Legacy agent-token Authentication | Proposed | Security / auth hardening |
| [008](ADR-008-overlay-client-routing-cleanup-worker.md) | Overlay-Client Routing Cleanup Worker | Accepted | Operational hygiene / orphan-state cleanup |

## Status Values

- **Proposed** — The ADR is a working document. The decision is not yet binding and is expected to be revised during review.
- **Accepted** — The decision has been taken. The linked code / infrastructure reflects (or will reflect) it.
- **Deprecated** — The decision is no longer in force but is kept for historical context.
- **Superseded** — The decision has been replaced by a newer ADR, referenced in the header.

## Format

All ADRs follow the lightweight Michael Nygard format:

- **Context** — What situation prompted the decision?
- **Decision** — What was decided?
- **Rationale** — Why this option?
- **Alternatives** — What else was considered, and why not?
- **Consequences** — What does this mean going forward (positive, negative, neutral)?
- **Criteria to Finalize** (Proposed-only) — What needs to happen before this ADR can move to Accepted?
- **Open Questions** (Proposed-only) — Known unknowns that should be resolved during review.
- **Next Steps** (Accepted-only) — Implementation tasks that follow from the decision.

## Numbering

ADRs are numbered sequentially (`ADR-###`). Numbers are never reused, even for deprecated or superseded ADRs. File names follow `ADR-###-short-slug.md`.

## Process

1. **Proposal:** Open an ADR as a draft with status **Proposed**, fill in Context, Considered Options, Criteria to Finalize, and Open Questions. Leave the Decision section tentative.
2. **Discussion:** Engineering review. Refine the options and criteria.
3. **Decision:** Flip status to **Accepted** with the final Decision and Rationale filled in. Commit.
4. **Implementation:** Follow Next Steps. Link the ADR from relevant code comments where it clarifies a non-obvious choice.
5. **Review:** Every 12 months, re-read Accepted ADRs. If context has changed enough to invalidate the decision, open a new ADR that supersedes it.
