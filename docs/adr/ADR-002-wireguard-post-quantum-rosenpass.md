# ADR-002: WireGuard Post-Quantum Key Exchange

**Status:** Proposed (discussion phase)
**Date:** 2026-04-20
**Deciders:** Privycs Engineering
**Related:** ADR-001 (rejected AmneziaWG — orthogonal to this decision, addresses DPI evasion, not quantum resistance)

---

## Context

WireGuard's handshake uses Curve25519 ECDH. A sufficiently large quantum computer running Shor's algorithm would break this key exchange retroactively — an attacker recording encrypted WireGuard traffic today could decrypt it in the future once quantum hardware catches up ("Harvest Now, Decrypt Later", HNDL).

For symmetric primitives WireGuard uses ChaCha20-Poly1305 and BLAKE2s; Grover's algorithm halves their effective key strength, but 128-bit is still out of practical reach. The threat is narrowly scoped to the ephemeral key exchange.

NIST finalized ML-KEM (Kyber) as FIPS 203 in August 2024. Several national security agencies (BSI, ANSSI, CISA) recommend hybrid post-quantum key exchange by 2030, with HNDL mitigation starting now for long-lived confidentiality requirements.

Upstream WireGuard (Donenfeld) has not announced PQ plans and has explicitly stated that the core protocol will stay minimal. Any PQ integration therefore has to happen outside the WireGuard binary.

## Decision (Proposed)

Adopt Rosenpass as a WireGuard post-quantum overlay daemon. Rosenpass runs alongside WireGuard, performs a hybrid PQ handshake every ~120 seconds, and feeds the result into WireGuard's existing `PresharedKey` slot. The data plane stays pure WireGuard — no fork, no patch, no runtime performance impact.

## Considered Options

| Option | Pro | Contra |
|---|---|---|
| **Rosenpass overlay daemon** (recommended) | Formally verified (Tamarin, CryptoVerif, ProVerif, Verifpal). No WireGuard fork. Zero data-plane impact. MIT-licensed. Authors include one of the original WireGuard cryptographers (Karthikeyan Bhargavan). | Separate daemon to deploy and monitor. McEliece public keys are large (~1 MB). Mobile-client support still maturing upstream. |
| **Patch WireGuard kernel module** to carry hybrid KEM in handshake | Pure in-band solution, no extra daemon | Breaks formal verification. Out-of-tree fork. Incompatible with mainline WG clients. Effectively re-creates the AmneziaWG problem pattern (ADR-001). |
| **Wait for upstream WireGuard PQ** | Zero effort | Donenfeld has declined to add PQ to the core. Not expected. |
| **Replace WireGuard with a different protocol** | — | Unreasonable given the investment in WireGuard everywhere in the platform and clients. |

## Criteria to Finalize

- [ ] Rosenpass mobile-library status confirmed (iOS/Android bundling plan)
- [ ] Build & package pipeline for Rosenpass binary verified on all target distros
- [ ] Schema design for per-interface Rosenpass config in `wireguard_interfaces` table drafted and reviewed
- [ ] Client `.conf` download format decision: separate Rosenpass key file vs. extended header block
- [ ] Fallback behaviour specified: what happens when Rosenpass peer is unreachable — stay on classical WG PSK, log warning?
- [ ] Rekey interval tuned (Rosenpass default is 120 s; Privycs may want configurable)

## Open Questions

- Can Rosenpass key exchange run over the existing WireGuard UDP port, or does it need a separate UDP listener? (affects firewall rules, NAT traversal)
- How do we handle a Rosenpass key rotation that completes while a WireGuard data session is mid-transfer? (expected: transparent PSK swap, needs end-to-end test)
- Is Classic McEliece the right PQ KEM, or should we wait for Rosenpass to add ML-KEM support? (key size, performance, standardization trade-off)

## Consequences (if accepted)

- Privycs can market "Quantum-Safe WireGuard" as a Pro-tier feature. Satisfies BSI/ANSSI/CISA 2030 recommendations today.
- Agent install footprint grows by ~5 MB (Rosenpass binary).
- Client download payload grows — mobile clients must either bundle Rosenpass or accept that PQ is a server-admin-only toggle with an external tool.
- New operational surface: Rosenpass daemon health becomes part of the monitoring set.

## Next Steps (if accepted)

1. Run a staging proof-of-concept with one shielded interface on `agent-privycs-dev`
2. Measure handshake latency, daemon memory footprint, effect on WG handshake success rate
3. Draft DB migration and config-template changes
4. Full ADR accept + implementation sprint (~3 weeks per plan in Teil 1.1)

## References

- Rosenpass project: <https://rosenpass.eu>
- Rosenpass paper (Bhargavan, Pedretti, 2023): <https://rosenpass.eu/rosenpass-whitepaper.pdf>
- NIST FIPS 203 (ML-KEM): <https://nvlpubs.nist.gov/nistpubs/FIPS/NIST.FIPS.203.pdf>
- BSI recommendation on PQ migration: <https://www.bsi.bund.de/dok/TR-02102-1>
