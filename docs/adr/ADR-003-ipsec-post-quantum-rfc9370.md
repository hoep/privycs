# ADR-003: IPSec Post-Quantum Key Exchange via RFC 9370 and ML-KEM

**Status:** Proposed (discussion phase)
**Date:** 2026-04-20
**Deciders:** Privycs Engineering
**Related:** ADR-002 (WireGuard PQ — same threat model, different solution path)

---

## Context

IPSec / IKEv2 currently uses Diffie-Hellman groups based on modular exponentiation (DH MODP) or elliptic curves (ECP). Both are broken by a sufficiently large quantum computer via Shor's algorithm. Privycs's strongSwan-based IPSec deployments use ECP-384 or ECP-521 today; neither is quantum-resistant.

Unlike WireGuard, IPSec has a formal IETF answer to this problem:

- **RFC 9370** (Multiple Key Exchanges in IKEv2), May 2023 — allows multiple independent KEMs to contribute to the IKE SA, mixed via PRF. Makes hybrid PQ a native IKEv2 feature.
- **RFC 8784** (Mixing Preshared Keys in IKEv2 for Post-Quantum Security), June 2020 — simpler PSK-based hybrid path.

strongSwan 5.9.11+ implements RFC 9370 natively and supports ML-KEM (Kyber) as a configurable KEM in the `IKE_INTERMEDIATE` exchange. This is the **upstream-standard path** — no fork, no patch, no overlay daemon.

## Decision (Proposed)

Adopt RFC 9370 with the `mlkem768` proposal as a hybrid post-quantum layer for all Privycs IPSec interfaces. Run alongside the existing ECP-384 / ECP-521 DH groups so IKE_AUTH succeeds even when a client only supports classical crypto, and the post-quantum material is mixed in when both sides can do it.

## Considered Options

| Option | Pro | Contra |
|---|---|---|
| **RFC 9370 + ML-KEM-768 (hybrid)** (recommended) | IETF-standardized. Supported upstream in strongSwan 5.9.11+. No fork. Clients that don't support PQ negotiate down gracefully. ML-KEM is NIST FIPS 203 final. | Requires strongSwan 5.9.11+ on agent (version check / upgrade path needed). Older iOS / Android clients may not negotiate the new KEMs — fall back to classical automatically. |
| **RFC 8784 (hybrid PSK)** | Simplest backward-compatible PQ mitigation. Works with any IKEv2 implementation that supports PSK. | Requires PQ-strength PSK distribution (operational burden). Inferior to real KEM-based PQ — the PSK is the only PQ-resistant input. |
| **Wait for PQ-specific draft standards to finalize** | No work now | Draft-standards (`draft-kampanakis-ml-kem-ikev2`) may shift Kyber naming or wire format. Hold-off is equivalent to doing nothing on HNDL. |
| **Replace IPSec with WireGuard where PQ is required** | Single protocol, easier Rosenpass integration | Breaks iOS native-VPN integration (iOS has first-class IKEv2, no native WireGuard). Abandons large client segment. |

## Criteria to Finalize

- [ ] Confirm strongSwan 5.9.11+ available on all target agent OS versions (Debian bookworm ships 5.9.8 — may need backport or upstream package)
- [ ] Decide default proposal: `aes256gcm16-sha384-mlkem768-ecp384!` vs. `aes256gcm16-sha384-mlkem768-ecp521!`
- [ ] Client-compatibility matrix: iOS 18+, Android (strongSwan client), Windows native IKEv2, macOS native IKEv2
- [ ] DB-schema: add `pq_enabled` boolean to `ipsec_connections` and/or `ipsec_interfaces`
- [ ] Decide per-interface toggle vs. per-connection toggle (finer control = more UI complexity)
- [ ] Fallback logging: when a client negotiates down to classical-only, do we surface that in the dashboard?

## Open Questions

- Apple's native IKEv2 stack: does iOS 18 / macOS Sequoia support RFC 9370's `IKE_INTERMEDIATE` and the ML-KEM proposals? (Apple tends to lag on new IETF drafts but fixes quickly post-WWDC.)
- Is there a measurable latency impact on handshake time from the extra `IKE_INTERMEDIATE` round-trip? (Usually sub-100 ms; needs production measurement.)
- Should we offer `hybrid-pq-psk` (RFC 8784) as an additional lower-tier option for clients that can't do RFC 9370?

## Consequences (if accepted)

- Privycs IPSec interfaces become marketable as "Quantum-Safe" — particularly relevant for iOS-heavy customer segments (iOS native client is IKEv2, not WireGuard).
- No new agent binary. Configuration-only change plus strongSwan version floor bump.
- Clients that can't negotiate the new KEM fall back silently — no user-visible breakage, just a log entry.
- Future alignment: when iOS / Android native IKEv2 gains ML-KEM support (expected 2026-2027), the server side is already ready.

## Next Steps (if accepted)

1. Agent-level test: enable `mlkem768` proposal on a staging IPSec interface, verify iOS 18 client negotiates hybrid
2. Measure handshake latency impact on `handleAssignIPSecConnectionRouting` flow
3. Draft DB migration (`pq_enabled`) and UI toggle in frontend
4. strongSwan version-floor check in agent deploy scripts
5. Full ADR accept + implementation (~1 week per plan in Teil 1.2)

## References

- RFC 9370 (Multiple Key Exchanges in IKEv2): <https://www.rfc-editor.org/rfc/rfc9370.html>
- RFC 8784 (Hybrid PSK): <https://www.rfc-editor.org/rfc/rfc8784.html>
- strongSwan 5.9.11 changelog: <https://www.strongswan.org/blog/2023/10/25/strongswan-5.9.12-released.html>
- NIST FIPS 203 (ML-KEM): <https://nvlpubs.nist.gov/nistpubs/FIPS/NIST.FIPS.203.pdf>
- draft-kampanakis-ml-kem-ikev2: <https://datatracker.ietf.org/doc/draft-kampanakis-ml-kem-ikev2/>
