# ADR-005: OpenVPN-over-TLS-443 as the Platform Stealth Profile

**Status:** Proposed (discussion phase)
**Date:** 2026-04-20
**Deciders:** Privycs Engineering
**Related:** ADR-001 (rejected AmneziaWG as the WG-level obfuscation path), ADR-006 (WireGuard Shadowsocks-2022 wrapper as an alternative stealth option)

---

## Context

Some networks (state-level DPI in Iran / China / Russia, corporate firewalls, hotel / airport Wi-Fi) actively block VPN traffic by protocol signature. WireGuard's deterministic UDP header is trivially detectable. IPSec/ESP is similarly distinct. Even OpenVPN has a recognisable handshake if left in its default UDP-1194 configuration.

Privycs has historically marketed itself on "clean", standards-compliant protocols. ADR-001 rejected AmneziaWG — the most prominent WG-level obfuscation fork — for production use, on audit, maintainer, and packaging grounds. The question remains: **what is the stealth-mode answer for Privycs?**

OpenVPN can run on TCP/443 and use TLS 1.3 for its control channel. Modern OpenVPN (2.6.x) with `tls-crypt-v2` pre-shared-key hashing makes the wire format visually indistinguishable from a regular HTTPS session. State-level DPI deployments in Iran (SmartFilter) and China (GFW) have, as of early 2026, no reliable detection for this configuration when port 443/TCP is used with tls-crypt-v2.

Critically, **Privycs already ships this**. The agent, the gateway, the config generator, and the clients all support OpenVPN on TCP/443 today. What is missing is the productisation: a single "Stealth Mode" toggle that auto-configures an OpenVPN interface with the right preset.

## Decision (Proposed)

Brand and ship OpenVPN-over-TLS-443 with tls-crypt-v2 as the Privycs "Stealth Mode" profile. Expose it as a single toggle in the frontend that, when enabled for an interface, applies:

- `proto tcp-server` on port 443
- `tls-crypt-v2` with a per-interface static key
- `tls-version-min 1.3`
- Disabled weak cipher fallback
- Optional: `--port-share 443` to a real HTTPS backend so port probing returns a legitimate web page

Treat this as the **recommended** stealth path. ADR-006 (WireGuard + Shadowsocks-2022) stays on the roadmap as an alternative for users who specifically need UDP-level obfuscation or who are already inside a WireGuard-only tenant configuration.

## Considered Options

| Option | Pro | Contra |
|---|---|---|
| **OpenVPN-over-TLS-443 + tls-crypt-v2** (recommended) | Already shipped; zero new code in agent or gateway. True TLS 1.3 semantics — visually indistinguishable from HTTPS. Defeats all known state-level DPI signatures. OpenVPN has 25 years of audit history. | TCP Head-of-Line blocking under packet loss (~5-15% throughput hit on lossy networks). Requires port 443 on the VPN host — potential conflict with web services (solved via port-sharing or separate IP). |
| **AmneziaWG** | WG speed retained | Rejected in ADR-001 — no independent audit, single-maintainer fork, out-of-tree kernel module, geopolitical risk. |
| **WireGuard + Shadowsocks-2022** (ADR-006) | Keeps UDP semantics, no HoL blocking | Requires new agent component (sing-box). Client-side support is the hard part — mobile WG apps don't speak SS-2022 natively. |
| **Custom XOR / obfs4 scrambling around WireGuard** | Light-weight | Client-side implementation needed on every Privycs app. XOR has a bad reputation in the obfuscation community (OpenVPN-XOR was famously weak). obfs4 is unmaintained since 2022. |
| **Do nothing — direct users to external tools** | Zero effort | Leaves Privycs as an incomplete product for customers in restrictive networks. Competitors (Mullvad, ProtonVPN) are offering stealth modes as standard features. |

## Criteria to Finalize

- [ ] Decide default TCP vs. UDP for stealth profile. (Recommended: TCP for stealth, keep UDP as the standard-mode default.)
- [ ] Port strategy: is 443/TCP always available on Privycs gateways, or do we need port-sharing with a co-resident HTTPS service?
- [ ] Template choice: separate "Stealth OpenVPN Interface" UI flow vs. a checkbox on the existing OpenVPN-interface create form
- [ ] Clarify customer-facing naming: "Stealth Mode", "DPI-Evasion Profile", or product-agnostic wording
- [ ] Decide whether iOS OpenVPN Connect and Android OpenVPN for Android both support `tls-crypt-v2` — they do as of 2024, but version floors need confirming
- [ ] Communication: should we recommend port-hopping (e.g. 443 → 8443 rotation) as a future add-on, or keep it simple?

## Open Questions

- If an enterprise customer runs a legitimate HTTPS service on port 443, can Privycs coexist via `--port-share` without breaking the web server's connection semantics for non-VPN traffic?
- Should we disable tls-crypt-v2 key rotation in stealth mode (rotation might fingerprint), or keep the standard rotation cadence?
- Does enabling this mode by default on a gateway's "Stealth IP" require a separate public IP, or can we share with the admin HTTPS interface?

## Consequences (if accepted)

- Privycs gains a brandable "Stealth Mode" without introducing new third-party dependencies or new attack surface.
- Ops documentation gains a small section on port-443 co-residence. No new binary to monitor.
- Customers with restrictive networks get a working path that matches or exceeds what AmneziaWG or Wireguard-over-TLS wrappers would deliver.
- Opens the door for ADR-006 (WireGuard stealth) as an "advanced tier" alternative rather than a blocker.

## Next Steps (if accepted)

1. Audit the existing OpenVPN config templates in `cmd/gateway/openvpn_client_config_generator.go` — confirm tls-crypt-v2 emission is correct
2. Frontend: add "Stealth Mode" toggle on OpenVPN interface-create form that sets proto/port/tls-crypt-v2
3. Documentation: single one-pager explaining the stealth profile's threat model and when to choose it over WireGuard
4. Load test: measure HoL-blocking impact on 443/TCP under simulated packet loss
5. Full ADR accept + implementation (~3 days per plan in Teil 2.1)

## References

- OpenVPN 2.6 manual (tls-crypt-v2): <https://openvpn.net/community-resources/reference-manual-for-openvpn-2-6/>
- Great Firewall OpenVPN detection analysis (2023): <https://www.usenix.org/conference/foci23>
- Mullvad stealth documentation: <https://mullvad.net/en/help/wireguard-and-tcp>
- ProtonVPN stealth protocol: <https://protonvpn.com/support/protonvpn-stealth-protocol/>
