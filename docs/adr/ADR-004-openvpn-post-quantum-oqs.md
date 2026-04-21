# ADR-004: OpenVPN Post-Quantum TLS via OQS-Provider

**Status:** Proposed (discussion phase)
**Date:** 2026-04-20
**Deciders:** Privycs Engineering
**Related:** ADR-002 (WireGuard PQ), ADR-003 (IPSec PQ) — same threat model, third of three protocol paths

---

## Context

OpenVPN wraps all control traffic (including key exchange) inside a TLS session managed by the underlying OpenSSL (or mbedTLS) library. The quantum resistance of the OpenVPN handshake is therefore entirely determined by the TLS library's supported key-exchange groups.

OpenVPN 2.6.x links against OpenSSL 3.x, which gained **provider** architecture in OpenSSL 3.0. The **Open Quantum Safe (OQS) provider** — `oqs-provider` — plugs into OpenSSL 3.x and adds hybrid PQ groups like `x25519_kyber768` to the TLS handshake. No OpenVPN patch is required; it is a configuration change plus a provider load.

Timing considerations:

- ML-KEM (Kyber) is NIST FIPS 203 final (August 2024). Kyber768 is the security level expected to match AES-192.
- OpenSSL 3.5 ships ML-KEM natively (no oqs-provider needed). Released May 2025.
- OpenVPN Connect client apps (iOS, Android) as of early 2026 do not yet expose PQ TLS groups in their UI. Configuration currently server-side only.

## Decision (Proposed)

For new OpenVPN interfaces, enable hybrid post-quantum TLS via the `x25519_kyber768` group, using:

- **Preferred path:** OpenSSL 3.5+ with native ML-KEM support, once it lands in the target distros' package repos
- **Bridge path:** OpenSSL 3.2+ with `oqs-provider` loaded explicitly

Make PQ a per-interface toggle. Clients that don't support the PQ group negotiate TLS 1.3 with classical groups as usual — no hard break.

## Considered Options

| Option | Pro | Contra |
|---|---|---|
| **OpenSSL 3.5+ native ML-KEM** (long-term target) | No third-party provider. NIST-final algorithm. Smallest operational footprint. | OpenSSL 3.5 not yet packaged in Debian/Ubuntu LTS — requires either backport or waiting 12-18 months. |
| **OpenSSL 3.2+ with oqs-provider** (short-term path) (recommended now) | Works today on all target distros. Same API, same groups as OpenSSL 3.5. Allows Privycs to ship PQ before the distro catches up. | OQS is a research stack, not a formal OpenSSL sub-project. Provider load adds ~3 MB to the agent install. Minor risk that NIST algorithm naming changes before OpenSSL 3.5 stabilizes. |
| **Patch OpenVPN directly** | — | Unnecessary: OpenVPN's TLS layer is correctly abstracted. Patching it is a regression of engineering hygiene. |
| **Wait for OpenSSL 3.5 in Debian stable** | Zero effort now | Delays HNDL mitigation by 12-18 months. Enterprise customers already asking about PQ-readiness. |
| **Disable OpenVPN entirely in favour of WireGuard+Rosenpass** | Single quantum-safe protocol | Abandons Android / legacy OS clients that rely on OpenVPN. |

## Criteria to Finalize

- [ ] Confirm OQS provider build pipeline works in the agent's cross-compile chain (arm64, amd64)
- [ ] Decide version-floor policy: minimum OpenSSL version the agent will accept before enabling PQ
- [ ] OpenVPN client compatibility: which client versions emit TLS 1.3 with group extension including `x25519_kyber768`?
- [ ] Fallback telemetry: log when a client negotiates down to classical groups, so ops can see PQ adoption rate
- [ ] Certificate strategy: does any part of the PKI need to change? (Answer draft: No. Certificates sign, TLS handshake negotiates ephemeral keys. PQ is orthogonal to the cert chain for now. Dilithium / ML-DSA signing certs is a separate future ADR.)

## Open Questions

- Does mbedTLS-linked OpenVPN builds get PQ support at all? (Most Privycs agents use OpenSSL-linked OpenVPN, but mobile `openvpn3` uses mbedTLS on some platforms.)
- When OpenSSL 3.5 enters Debian trixie / Ubuntu 26.04, do we migrate away from oqs-provider automatically, or keep it as a transition layer?
- Should we expose the PQ group choice in the frontend, or hide behind a binary toggle and let Privycs choose `x25519_kyber768` as the default?

## Consequences (if accepted)

- Privycs OpenVPN interfaces become "quantum-safe" alongside the WireGuard (ADR-002) and IPSec (ADR-003) tracks — consistent customer-facing messaging across all three protocols.
- Agent install gains `oqs-provider.so` (~3 MB) and an OpenSSL configuration tweak.
- No change to the PKI, cert renewal workflow, or client enrollment.
- Once OpenSSL 3.5 is in the distro repos, the oqs-provider shim can be dropped with zero user-visible change — planned 2027 cleanup.

## Next Steps (if accepted)

1. Prototype build on `agent-privycs-dev`: OpenSSL 3.2 + oqs-provider, OpenVPN 2.6 with `tls-groups x25519_kyber768:X25519`
2. End-to-end test with OpenVPN Connect on iOS and Android — confirm graceful fallback
3. Measure handshake time delta (expected: single-digit milliseconds)
4. DB-schema: add `pq_enabled` flag to `openvpn_interfaces` table
5. Full ADR accept + implementation (~2 weeks per plan in Teil 1.3)

## References

- oqs-provider project: <https://github.com/open-quantum-safe/oqs-provider>
- OpenSSL 3.5 release notes (native ML-KEM): <https://openssl.org/news/openssl-3.5-notes.html>
- NIST FIPS 203 (ML-KEM): <https://nvlpubs.nist.gov/nistpubs/FIPS/NIST.FIPS.203.pdf>
- TLS 1.3 Hybrid Key Exchange draft: <https://datatracker.ietf.org/doc/draft-ietf-tls-hybrid-design/>
- OpenVPN TLS configuration reference: <https://openvpn.net/community-resources/reference-manual-for-openvpn-2-6/>
