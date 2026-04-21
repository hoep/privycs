# ADR-006: WireGuard Stealth Wrapper (Shadowsocks-2022 via sing-box)

**Status:** Proposed (discussion phase)
**Date:** 2026-04-20
**Deciders:** Privycs Engineering
**Related:** ADR-001 (rejected AmneziaWG), ADR-005 (OpenVPN-TLS stealth profile — the recommended stealth path); this ADR is the **alternative** path for customers who need UDP-based stealth or are WireGuard-only.

---

## Context

ADR-005 establishes OpenVPN-over-TLS-443 as the primary Privycs stealth path. It is pragmatic, already shipped, and well-audited. But it carries a trade-off: TCP 443 can introduce Head-of-Line blocking under packet loss, and some WireGuard-only customers specifically do not want to switch protocol.

For those cases Privycs needs a stealth option that preserves:

- UDP transport (no HoL blocking)
- WireGuard data-plane unchanged (keeps formal verification, kernel-module speed)
- Reasonable DPI evasion

ADR-001 already rejected AmneziaWG on audit, maintainer, and packaging grounds. The remaining viable path is a **transport-layer wrapper**: the client encrypts WireGuard packets inside a second transport (Shadowsocks-2022), which on the wire is indistinguishable from random bytes over UDP and uses a fresh port per session.

`sing-box` (github.com/SagerNet/sing-box) is the mature Go-based implementation of SS-2022 used by millions of clients in restrictive networks. It can be deployed as an agent-side UDP listener that accepts SS-2022 traffic, decrypts it, and forwards the plaintext (which is the original WireGuard frame) to `wg0` locally.

## Decision (Proposed)

For customers who explicitly opt into the "Advanced Stealth" tier, Privycs deploys `sing-box` as an additional agent component. It listens on a configurable UDP port, accepts Shadowsocks-2022 traffic with per-client pre-shared keys, and forwards the decrypted contents to the local WireGuard UDP socket. The client encapsulates its WireGuard traffic in SS-2022 before sending.

Keep this as an **advanced-tier / opt-in** feature. ADR-005 (OpenVPN-TLS) remains the recommended-default stealth path.

## Considered Options

| Option | Pro | Contra |
|---|---|---|
| **sing-box + Shadowsocks-2022 wrapper** (recommended for UDP stealth) | Mature, widely deployed in-field. SS-2022 uses ChaCha20-Poly1305 + BLAKE3 (well-reviewed). UDP preserves low latency. Agent-side deployment is a single binary plus systemd unit. | Requires client-side SS-2022 support — Privycs mobile apps must bundle a sing-box library or similar. ~10-15% CPU for double-encryption. New operational component to monitor. |
| **AmneziaWG** | No wrapper, in-band | Rejected by ADR-001. |
| **obfs4 / obfs4proxy wrapper** | Tor-ecosystem-proven | Maintainer status deteriorated since 2022. No SS-2022-class confidentiality guarantees. Lacks audited UDP mode. |
| **WireGuard-over-QUIC (`wstunnel`, `gost`)** | QUIC is auditable, QUIC-mimicking is possible | TCP-based internally (QUIC handshake over TLS-443), reintroduces HoL-blocking risk of ADR-005 without its simplicity. |
| **Wait for native WireGuard obfuscation** | — | Donenfeld has declined (see ADR-001 rationale). Not expected. |

## Criteria to Finalize

- [ ] Confirm sing-box licence terms (MIT-like) are compatible with Privycs distribution model
- [ ] Decide packaging: bundle sing-box binary in the agent package vs. declare it as a runtime dependency from distro repos (unlikely to be available in Debian main)
- [ ] Client-side: which Privycs apps get native SS-2022 support?
    - Android: can bundle sing-box as a library
    - iOS: sing-box has Swift bindings but App Store review risk for a "proxy" binary
    - Desktop (Wails): bundle sing-box binary alongside
    - Browser-based admin: not applicable
- [ ] Port strategy: single dedicated port per interface, or dynamic port allocation with server signalling?
- [ ] Per-client PSK rotation policy
- [ ] Connection-level signalling: how does a client know to use stealth? Separate `.conf` variant? Flag in the enrolment?

## Open Questions

- On iOS, can we bundle sing-box inside a Network Extension without triggering extra App Store scrutiny? (Sing-box has been accepted in App Store apps — "shadowrocket", "stash" — but under specific descriptions. Privycs would need to frame this as "secure transport wrapper".)
- Does the double-encryption CPU cost (~10-15%) hurt battery life on mobile enough to matter for Privycs's typical user profile?
- Should the server-side sing-box listener be co-located with WireGuard on the same gateway, or run on a dedicated "stealth gateway" with separate IP?
- Is there value in offering QUIC-mimicry mode within sing-box (it supports several disguise modes) for additional DPI resistance?

## Consequences (if accepted)

- Privycs gains a fully UDP-preserving stealth option for WireGuard without compromising WireGuard's formal verification or performance on the data plane.
- Agent deployment grows by ~20 MB (sing-box binary, statically linked Go). New systemd unit per stealth interface.
- Mobile app teams take on the work of bundling sing-box support — largest single cost of this ADR.
- PQ-layer (ADR-002 Rosenpass) and stealth-layer (this ADR) are independent and can be stacked: a PQ-safe Rosenpass-protected WireGuard session running inside a SS-2022 UDP tunnel.

## Next Steps (if accepted)

1. Proof-of-concept: deploy sing-box on `agent-privycs-dev`, wrap a single WireGuard interface, verify a desktop client can connect
2. Measure CPU cost on typical mobile hardware (Pixel 6a, iPhone 12) under continuous transfer
3. Decide client-side bundling plan per platform
4. DB-schema: `stealth_config` in `wireguard_interfaces`
5. Full ADR accept + implementation (~3 weeks server side, client-side work tracked separately per platform — likely longer; see Teil 2.2)

## References

- sing-box: <https://sing-box.sagernet.org/>
- Shadowsocks-2022 (SIP022): <https://github.com/shadowsocks/shadowsocks-org/issues/196>
- GFW UDP obfuscation analysis: <https://www.usenix.org/system/files/sec23-xue.pdf>
- Comparison of modern proxy / obfuscation tools (2024): <https://github.com/net4people/bbs/issues>
