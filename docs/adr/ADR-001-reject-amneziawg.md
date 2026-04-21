# ADR-001: Reject AmneziaWG for Production Use

**Status:** Accepted
**Date:** 2026-04-20
**Deciders:** Privycs Engineering
**Supersedes:** Informal inclusion of `amneziawg-install.sh` and `wg-amnezia` mentions in roadmap docs (v0.7.3.2, 2024-11-28)

---

## Context

WireGuard is highly performant and cryptographically solid, but its on-the-wire format is trivially detectable by modern Deep Packet Inspection systems. Several countries and corporate firewalls actively block WireGuard based on:

- Fixed Type-Byte values (0x01–0x04) at the start of every packet
- Known handshake packet sizes (148 / 92 bytes)
- Traffic shape (keepalive intervals, packet-size distribution)

Privycs evaluated options for a stealth / DPI-evasion tier so the platform could be used reliably in restrictive networks. One candidate was **AmneziaWG** — a fork of WireGuard by Amnezia VPN (amnezia.org) that adds junk-packet injection, magic-header substitution, and handshake-size randomization.

Evidence of the evaluation: `amneziawg-install.sh` (a 1:1 copy of `github.com/varckin/amneziawg-install`) was committed in v0.7.3.2, and three roadmap documents (`docs/WG_FEATURES.md`, `docs/WIREGUARD_INTERFACE_TYPES_CONCEPT.md`, `docs/WIREGUARD_ADVANCED_FEATURES_ADDENDUM.md`) referenced wg-amnezia as an "optional, future" / "Phase 7+" integration.

No Go code, frontend code, or configuration ever referenced AmneziaWG — the evaluation stopped at the installer script. A previous cleanup attempt moved an `AMNEZIA_WG.md` document to `.obsolete/root-docs/`, but did not remove the installer or roadmap references. This ADR finalizes and documents the rejection.

---

## Decision

**Privycs does NOT integrate AmneziaWG into the platform.** The installer script has been removed; the roadmap-doc sections that described a future wg-amnezia integration have been replaced with a pointer to this ADR.

For networks where WireGuard is DPI-blocked, Privycs uses its already-shipped **OpenVPN-over-TLS** protocol profile as the stealth fallback. The frontend and agent already support OpenVPN as a full alternative to WireGuard, with optional `tls-crypt` / `tls-auth` hardening that provides comparable DPI evasion to AmneziaWG's junk-packet approach.

---

## Rationale

AmneziaWG failed four enterprise production criteria:

### 1. No Independent Security Audit

Original WireGuard was formally verified using Tamarin Prover and reviewed by multiple cryptographers (Donenfeld, Bhargavan, others). AmneziaWG's modifications — junk-packet injection, handshake randomization, magic-number substitution — are not covered by any of that verification. No cryptographer has publicly reviewed whether the modifications preserve WireGuard's security properties (authenticated encryption, forward secrecy, DoS resistance via cookie reply).

The Amnezia team have not commissioned an independent audit, and no IETF draft or peer-reviewed paper documents the modified protocol.

### 2. Single-Maintainer Fork, No Upstream Path

Active maintenance is effectively 1–3 engineers inside Amnezia VPN, a single organization. Jason Donenfeld (upstream WireGuard lead) has explicitly declined to add obfuscation to WireGuard in multiple public discussions, citing the design philosophy of keeping the core protocol small and audit-friendly. AmneziaWG will therefore remain an out-of-tree fork indefinitely, and its forward trajectory is tied to the continued availability of a small team.

### 3. Out-of-Tree Kernel Module

AmneziaWG's kernel module is not in the Linux mainline tree and is not packaged by Debian, Ubuntu, RHEL, Alpine, or any other major distribution in their main repositories. Deploying it requires DKMS rebuilds on every kernel upgrade, out-of-band signing for SecureBoot-enabled systems, and custom packaging. For a platform that targets enterprise deployments with regulated change-management processes, this is a significant operational tax and a recurring incident-risk vector.

### 4. Geopolitical Maintainer Risk

The Amnezia VPN team is based in jurisdictions under active international sanctions scrutiny. While the source code itself is open (MIT-style license) and cannot be retroactively revoked, a future escalation of sanctions could disrupt CI/CD infrastructure, signing keys, build pipelines, or maintainer access to code-hosting platforms. Privycs is designed to serve enterprise customers whose procurement processes increasingly treat maintainer jurisdiction as a supply-chain-risk criterion (especially post-2022 in EU and US defense and finance sectors).

---

## Consequences

### Positive

- Enterprise customers' procurement and security reviews can verify every dependency has a clear audit trail. WireGuard + OpenVPN are both mainline, audited, distro-packaged protocols.
- Kernel-update operations on Privycs nodes remain routine (standard apt/dnf upgrade) — no DKMS rebuilds required.
- The platform's cryptographic claim surface stays verifiable: every primitive in use (X25519, ChaCha20-Poly1305, OpenVPN's TLS 1.3 profile) has published cryptographic review.

### Negative

- Users who specifically need AmneziaWG-style UDP obfuscation (rather than OpenVPN-over-TLS) are not served. This is a narrow but real segment — primarily users inside restrictive networks that actively block TCP 443 as well as WireGuard's UDP. For these users Privycs recommends external wrappers (e.g., shadowsocks-over-QUIC) run as a separate layer, decoupled from the VPN stack.
- Any future reconsideration of this decision starts from the same four criteria above; the threshold for reversal is an independent security audit of AmneziaWG's modifications, not a feature request.

### Neutral

- Post-quantum key exchange is tracked separately (see future Rosenpass evaluation). PQ-readiness is independent of DPI evasion and is not blocked by this decision.

---

## Alternatives Considered

| Alternative | Why rejected |
|---|---|
| **AmneziaWG** | Four enterprise criteria listed above. |
| **Shadowsocks-2022 as UDP wrapper around WireGuard** | Adds a full second crypto stack (~10% CPU tax), doubles the dependency surface. Reconsider if OpenVPN-over-TLS proves insufficient. |
| **WireGuard-over-QUIC (`wstunnel`, `gost`)** | TCP-backed, incurs Head-of-Line blocking under packet loss. Acceptable as narrow-case fallback, not a general replacement. |
| **Custom minimal obfuscation layer** (XOR-scramble + padding + port-hop) | Feasible (~300 LOC) but would require client-side implementation across all Privycs mobile/desktop apps, multiplying the audit-and-maintain surface. |
| **OpenVPN-over-TLS (chosen)** | Already shipped, already audited, already supported end-to-end by every Privycs client type. Zero integration cost. |

---

## Follow-up Actions

- [x] Remove `amneziawg-install.sh` from the repository root
- [x] Rewrite wg-amnezia sections in `docs/WG_FEATURES.md`, `docs/WIREGUARD_INTERFACE_TYPES_CONCEPT.md`, `docs/WIREGUARD_ADVANCED_FEATURES_ADDENDUM.md` to point at this ADR
- [ ] Document OpenVPN-over-TLS as the official stealth profile in the User Guide (separate task)
- [ ] Track Rosenpass as the post-quantum-readiness track (separate ADR when evaluation begins)

---

## References

- WireGuard original design paper (Donenfeld, 2017): <https://www.wireguard.com/papers/wireguard.pdf>
- Tamarin formal verification of WireGuard: <https://www.wireguard.com/formal-verification/>
- AmneziaWG upstream: <https://github.com/amnezia-vpn/amneziawg-linux-kernel-module>
- Installer script origin (removed from repo): <https://github.com/varckin/amneziawg-install>
- Prior obsolete note: `.obsolete/root-docs/AMNEZIA_WG.md`
