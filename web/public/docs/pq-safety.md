# Post-Quantum Safety — Cross-Client Compatibility Matrix

[Back to Index](README.md) | [WireGuard Guide](vpn-wireguard.md) | [IPSec Guide](vpn-ipsec.md) | [OpenVPN Guide](vpn-openvpn.md)

This page is the operations-level reference for what is and is not post-quantum-safe in a Privycs deployment. It is intentionally precise — a sales pitch that overstates coverage gets caught the first time someone runs a packet capture against an iOS native VPN profile and finds a non-PQ session key.

For the threat-model background, the standards (NIST FIPS 203/204/205, RFC 8784, RFC 9242/9370) and the design rationale, see the long-form companion article on the blog: [Post-Quantum Safety in a VPN: What It Actually Means, and How Privycs Gets There Today](/blog/post-quantum-crypto-vpn).

---

## TL;DR

| Protocol | PQ-Safe Default | Cross-Client Coverage |
|---|---|---|
| **WireGuard** | **Yes — on by default since v0.8.1.159** | All Privycs clients on Linux, macOS, Windows, Android. iOS pending. |
| **IPSec / IKEv2** | Opt-in toggle per interface (since v0.8.1.173) | strongSwan-to-strongSwan only. iOS native VPN, macOS native VPN, Windows native IKEv2 cannot speak the PPK extension. |
| **OpenVPN** | No | Roadmap: tls-crypt-v2 → OpenSSL 3.x with `oqs-provider` for hybrid PQ-KEM in TLS. |

For tunnels carrying long-lived sensitive data today, **use WireGuard**. It is the only protocol on Privycs where every shipped client can negotiate PQ-Safe sessions with no operator opt-in.

---

## Threat Model in 30 Seconds

The risk being defended against is **Harvest-Now-Decrypt-Later (HNDL)**: a passive adversary records encrypted traffic today, stores it, and decrypts it years from now after a cryptographically-relevant quantum computer (CRQC) becomes available.

Symmetric cryptography (AES-256, ChaCha20) survives the quantum transition with no algorithm change — Grover's algorithm halves the effective key length and AES-256 is already at the post-quantum target. The only thing a CRQC breaks in a VPN handshake is the **classical public-key key agreement** (Curve25519 ECDH for WireGuard, ECP384/ECP256/MODP2048 Diffie-Hellman for IPSec, ECDHE for OpenVPN's TLS).

**Privycs's defence** is to mix a high-entropy symmetric secret into the session-key derivation alongside the classical key agreement. The session key becomes a function of both. Quantum-breaking the classical half then reveals nothing about the symmetric half, so the session stays confidential as long as either input is intact. This is the "Pattern 2" defence in the blog article — a strictly weaker guarantee than full hybrid post-quantum KEM, but achievable today with no new cryptographic primitives in the protocol.

What this defence **does not** protect against:

- An attacker who exfiltrates the symmetric secret from one of the endpoints. Privycs encrypts these secrets at rest with the gateway master key (AES-256-GCM); a sufficiently privileged attacker on the gateway host still has access.
- An *active* MITM with a CRQC at handshake time who breaks the public-key authentication and impersonates the responder.
- Authenticity. Certificates and signatures still rest on classical PKI; full PQ authenticity waits on PQ-signature standards moving from FIPS-published into protocol implementations.

---

## The Cross-Client Compatibility Matrix

Read the matrix as: "for tunnel <ROW> using protocol <COLUMN>, is the session post-quantum-safe?"

### Privycs Servers (Backend)

| Component | WireGuard PSK | IPSec PPK | OpenVPN |
|---|:---:|:---:|:---:|
| **Privycs Gateway** | ✅ | ✅ | ❌ |
| **Privycs Agent** | ✅ | ✅ | ❌ |
| **Site-to-Site (gateway↔agent)** | ✅ default | ✅ if opt-in toggle on | ❌ |
| **Site-to-Site (agent↔agent)** | ✅ default | ✅ if both ends are strongSwan and toggle on | ❌ |

### Privycs Connect (server-side daemon, headless)

The Privycs Connect daemon shells out to OS-level VPN tools (`wg-quick` for WireGuard, `swanctl` for IPSec on Linux, system VPN APIs on macOS/Windows).

| Platform | WireGuard PSK | IPSec PPK | OpenVPN |
|---|:---:|:---:|:---:|
| **Connect on Linux** | ✅ via `wg-quick` (honours `PresharedKey =`) | ✅ via `swanctl` (honours `ppk` secret block + `ppk_id`) | ❌ |
| **Connect on macOS** | ✅ via `wg-quick` (Homebrew wireguard-tools) | ❌ — no strongSwan, falls back to NEVPN | ❌ |
| **Connect on Windows** | ✅ via `wg-quick` / wireguard-windows | ❌ — uses `rasdial`/`Add-VpnConnection`, Microsoft's IKEv2 stack lacks PPK | ❌ |

### Privycs VPN Desktop App (interactive client, Wails-based)

| Platform | WireGuard PSK | IPSec PPK | OpenVPN |
|---|:---:|:---:|:---:|
| **Desktop on Linux** | ✅ writes `PresharedKey =` to `.conf` | ✅ writes `ppk` directives via swanctl backend | ❌ |
| **Desktop on macOS** | ✅ via wireguard-tools helper | ❌ — uses NEVPN stack, no PPK | ❌ |
| **Desktop on Windows** | ✅ via wireguard-windows | ❌ — uses `rasdial`, no PPK | ❌ |

### Privycs VPN Mobile

| Platform | WireGuard PSK | IPSec PPK | OpenVPN |
|---|:---:|:---:|:---:|
| **Privycs VPN Android** | ✅ writes `PresharedKey =` to WG config | ⚠ `strongswan-android` library bundles libcharon (PPK-capable), but VpnProfile API exposure of the PPK fields needs verification — treat as *unverified* until tested in production | ❌ |
| **Privycs VPN iOS** | ⚠ iOS client not yet shipped — when built, will use Apple's `WireGuardKit` which natively supports PSK | ❌ — Apple's `NEVPNProtocolIKEv2` does not implement RFC 8784 | ❌ |

### Third-Party Native VPN Clients (when used to connect to Privycs)

Operators occasionally point Apple/Microsoft built-in VPN clients at a Privycs IPSec interface. These are NOT Privycs-controlled clients and inherit the OS limitations.

| Client | WireGuard PSK | IPSec PPK | OpenVPN |
|---|:---:|:---:|:---:|
| **iOS / iPadOS native VPN (NEVPNProtocolIKEv2)** | n/a (no built-in WG) | ❌ — Apple does not implement RFC 8784 | n/a |
| **macOS native VPN** | n/a | ❌ — same NEVPN stack as iOS | n/a |
| **Windows native IKEv2 VPN** | n/a | ❌ — Microsoft does not implement RFC 8784 | n/a |
| **Linux strongSwan ≥ 5.9.6 (manual)** | n/a | ✅ if `swanctl.conf` carries the PPK directives | n/a |
| **Android strongSwan app (Play Store)** | n/a | ✅ libcharon honours PPK | n/a |
| **WireGuard official apps (Apple/Android/Windows)** | ✅ | n/a | n/a |

### Legend

- ✅ = post-quantum-safe (Pattern 2 PSK/PPK mixing active)
- ❌ = classical only — vulnerable to Harvest-Now-Decrypt-Later
- ⚠ = situational; needs verification in your specific deployment
- n/a = the client does not support this protocol at all

---

## Decision Tree: "How do I get a PQ-Safe tunnel for client X?"

```
Question 1: What client is the user running?
  ├─ Privycs VPN Desktop (Linux / macOS / Windows)
  │   └─ Use WireGuard (PQ-Safe by default).
  │      IPSec is PQ-Safe only on Desktop-Linux.
  ├─ Privycs VPN Android
  │   └─ Use WireGuard (PQ-Safe by default).
  │      IPSec via the bundled strongSwan-android may also work,
  │      but verify ppk_id is actually in the VpnProfile.
  ├─ Privycs VPN iOS  (when shipped)
  │   └─ Use WireGuard. iOS NEVPN cannot do IPSec PPK.
  ├─ Privycs Connect daemon on a server
  │   └─ Linux server: WireGuard or IPSec, both PQ-Safe.
  │      macOS/Windows server: WireGuard only.
  └─ A native OS VPN (iOS, macOS, Windows IKEv2)
      └─ This client cannot get IPSec PQ-Safety.
         Switch to WireGuard if the user's device supports it,
         or accept classical-only IPSec for that connection.

Question 2: Does the tunnel carry long-lived sensitive data?
  ├─ Yes (years of confidentiality required)
  │   └─ Use WireGuard. PQ-Safe by default, end-to-end across
  │      every Privycs client. Nothing more to configure.
  └─ No (short-lived, low-sensitivity)
      └─ Any protocol is fine. The HNDL threat doesn't apply
         to traffic that is uninteresting in 10 years.
```

---

## Per-Component Implementation Detail

This section is for operators who need to verify the implementation against the documented behaviour, e.g. during a security review.

### Privycs-Built (Management Plane)

What Privycs implements ourselves — the layers around the upstream cryptographic primitives:

| Component | File | Responsibility |
|---|---|---|
| **256-bit secret generation** | `cmd/gateway/ipsec_ppk_helpers.go` | Reads `crypto/rand` for the 256-bit PPK secret + a 96-bit identifier prefix |
| **At-rest encryption (master-key)** | `cmd/gateway/agent_key_manager.go` | AES-256-GCM with the gateway master key; same scheme used for WireGuard private keys |
| **Distribution to agent** | `cmd/gateway/ipsec_interfaces_api.go` `HandleStartIPSecInterface` | Decrypts server-side just before the WSS push to the agent; cleartext never persisted |
| **swanctl.conf rendering** | `cmd/agent/ipsec_config_generator.go` | Writes `ppk { id = ...; secret = 0x... }` plus `ppk_id` and `ppk_required = yes` on local/remote auth |
| **Three IPSec UI surfaces** | `frontend/src/views/vpn/ipsec/AddIPSecInterface.vue`, `frontend/src/components/vpn/ipsec/IPSecSetupWizardModal.vue`, `frontend/src/components/vpn/ipsec/IPSecExpertModeModal.vue` | Toggle, default-off, strongSwan-only warning |
| **Three WireGuard UI surfaces** | `frontend/src/components/peers/Add{Simple,Extended,FromTemplate}PeerModal.vue` | Toggle, default-on, auto-generates PSK |

### Upstream (Cryptographic Primitives)

What Privycs relies on but does not implement:

| Mechanism | Upstream | Where it runs |
|---|---|---|
| **Noise IKpsk2 PSK mixing** (WireGuard) | [Donenfeld 2017, §5.4.4](https://www.wireguard.com/papers/wireguard.pdf) | Linux kernel WireGuard module / `wireguard-go` / `WireGuardKit` (iOS/macOS) / `wireguard-android` |
| **RFC 8784 PPK mixing** (IKEv2) | [RFC 8784, June 2020](https://datatracker.ietf.org/doc/html/rfc8784) | strongSwan ≥ 5.9.6 (`libcharon`) |

This is intentional. Rolling your own cryptographic primitive is the fastest way to a CVE; we use IETF-standardised mixing functions implemented by audited upstream projects.

### Distribution Path (PPK example)

For one IPSec interface that has PQ-Safe enabled:

```
1. Operator clicks "PQ-Safe" toggle in AddIPSecInterface (or Wizard / Expert) and saves.

2. Gateway:
   - generateIPSecPPK() returns id="ppk-<96-bit-hex>" + 64-char hex secret
   - AgentKeyManager.EncryptKey(secret) → AES-256-GCM ciphertext (base64)
   - INSERT ipsec_interfaces (..., pq_safe=true, ppk_id=<id>,
                                  ppk_secret_encrypted=<base64>)

3. Operator clicks "Start Interface".

4. Gateway:
   - DecryptWithAnyAgentKey(<base64>) → cleartext hex
   - WSS message ipsec_start_interface { ppk_id, ppk_secret, ... }
     traveling over already-encrypted WebSocket (TLS 1.3)

5. Agent:
   - buildSwanctlConfigFromRequest() sees PPKID + PPKSecret
   - writeSecret() writes ppk-N { id = ppk-<...>; secret = 0x<hex> }
   - writeAuth() writes ppk_id = ppk-<...>; ppk_required = yes
                  on both local and remote auth blocks
   - swanctl --load-all reloads → strongSwan re-renders the SAs

6. On the wire (next IKE_AUTH exchange):
   - Initiator sends PPK_IDENTITY notify with ppk_id
   - Responder looks up matching secret in its secrets block
   - Both sides mix PPK into SK_d (skeyseed) per RFC 8784 §3
   - Resulting SK_pi/SK_pr/SK_ei/SK_er depend on (EC)DH ⊕ PPK
```

The cleartext PPK exists in three places only: gateway memory between decrypt and WSS send, agent memory between WSS receive and `swanctl.conf` render, and `swanctl.conf` on agent disk while the interface is active. It is never logged, never returned via API to the frontend, and never serialised into a DB backup in cleartext.

---

## Operational Notes

### Master-key rotation

The PPK secret is encrypted with the gateway master key. Rotating that key requires re-encrypting every `ppk_secret_encrypted` row. Treat master-key rotation the same way you treat backup-encryption-key rotation: scheduled, audited, with a planned re-encryption pass.

If the master key is ever rotated **without** re-encrypting the existing PPK rows, those interfaces will fall back to classical-only at start time (the decrypt fails, the gateway logs a warning, and `pq_safe=true` becomes a stale flag with no PPK push). The agent then renders a swanctl.conf without the `ppk_id` and `ppk_required` lines — strongSwan will negotiate a non-PQ session.

This is a deliberate degraded-mode choice: a broken master key shouldn't refuse to start interfaces, just fall back. Watch for `IPSec interface X: PPK decrypt failed (...) — falling back to classical-only start` in the gateway log.

### Backups and master-key consistency

The encrypted PPK rows are part of the database backup. Restoring on a gateway with a different master key cannot decrypt them — recreate the PQ-Safe interfaces (toggle off, save, toggle on, save) so a fresh PPK is generated under the new master key.

### Verifying PPK is actually active

On the agent host:

```sh
sudo swanctl --list-conns | grep -A2 'ppk'
sudo swanctl --list-sas    | grep 'ppk='
```

The `ppk=` line in `--list-sas` confirms the negotiated SA carries a PPK. Absence of that line on a connection where you expected PQ-Safe means the peer didn't speak RFC 8784 and strongSwan negotiated classical-only despite `ppk_required = yes` being configured — check the strongSwan log for `peer didn't propose PPK` or similar.

### Auditing the population of PQ-Safe interfaces

Quick database query on the gateway:

```sql
SELECT
  i.agent_id,
  i.interface_name,
  i.pq_safe,
  CASE WHEN i.ppk_secret_encrypted IS NULL THEN 'no key'
       ELSE 'key set' END AS key_state
FROM ipsec_interfaces i
WHERE i.pq_safe = true;
```

Every row with `pq_safe = true` and `key_state = 'no key'` is a misconfiguration — typically a row from before the PPK material was added (e.g. test data) or after a master-key rotation that lost the secret.

For WireGuard:

```sql
SELECT
  i.interface_name,
  COUNT(*) FILTER (WHERE p.preshared_key_encrypted IS NOT NULL) AS pq_peers,
  COUNT(*) FILTER (WHERE p.preshared_key_encrypted IS NULL)     AS classical_peers
FROM wireguard_interfaces i
JOIN wireguard_peers p ON p.interface_id = i.id
GROUP BY i.interface_name
ORDER BY classical_peers DESC;
```

`classical_peers > 0` means at least one peer on that interface was created before v0.8.1.159 or had its PSK explicitly turned off. Open the peer in the edit dialog and toggle PQ-Safe on to retroactively add a PSK; the public/private keypair stays the same, so existing client configs only need a refresh of the `PresharedKey =` line.

---

## What's NOT PQ-Safe in Privycs Today

Honest gaps, listed so a security reviewer doesn't have to find them:

1. **OpenVPN — no PQ-Safe path yet.** ECDHE in the TLS control channel is classical. `tls-crypt` is a symmetric outer envelope but the actual session keys come from the TLS handshake, not from `tls-crypt`. Roadmap: tls-crypt-v2 with rotation as a Pattern-2 mitigation, then OpenSSL 3.x with `oqs-provider` for hybrid PQ-KEM as the real Pattern-1 fix. Until then, route long-lived sensitive flows over WireGuard.

2. **IPSec on Apple / Microsoft native VPN.** Apple's `NEVPNProtocolIKEv2` and Microsoft's IKEv2 stack do not implement RFC 8784 PPK. Mobile clients using these stacks negotiate classical-only IPSec sessions, regardless of what the Privycs interface advertises. This is why the IPSec PQ-Safe toggle is default-off — turning it on with `ppk_required = yes` would block iOS/Windows clients with `NO_PROPOSAL_CHOSEN` errors.

3. **Authenticity is still classical.** Certificate chains use ECDSA / RSA. A CRQC eventually breaks those signatures, which would let an active attacker forge certificates. Pattern 2 PSK/PPK mixing protects only confidentiality, not authenticity. The fix is migrating to PQ signatures (ML-DSA / SLH-DSA per FIPS 204 / 205), which waits on protocol-level integration in WireGuard / strongSwan upstream.

4. **Active MITM with a CRQC.** A future attacker with both a quantum computer AND real-time MITM positioning during the handshake breaks the classical authentication step and impersonates the responder. PSK/PPK mixing doesn't defend against this — but the realistic HNDL threat is passive collection, not real-time MITM by a quantum-equipped attacker.

5. **The Privycs VPN iOS client is not yet shipped.** Until it is, iOS users can only connect to Privycs via either a third-party WireGuard app (PSK works) or Apple's native NEVPN IKEv2 (no PPK). The iOS folder in the `privycs-vpn` repo currently contains only Asset bundles — full Swift implementation pending.

---

## Roadmap to Closing the Remaining Gaps

| Milestone | Estimated complexity | What it unlocks |
|---|---|---|
| **Verify Android strongSwan PPK exposure** in `org.strongswan.android.data.VpnProfile` | small (one-day investigation + possible upstream patch) | Android IPSec moves from ⚠ to ✅ in the matrix |
| **Privycs VPN iOS client** with WireGuardKit | medium (multi-week Swift implementation) | iOS WireGuard column moves to ✅ |
| **OpenVPN tls-crypt-v2 with rotation** | small (per-interface toggle, key generation, rotation worker) | Pattern-2 HNDL-mitigation for OpenVPN |
| **OpenVPN with OpenSSL 3.x + oqs-provider** for hybrid PQ-KEM in TLS | large (custom OpenSSL build, oqs-provider packaging, agent shipping) | True Pattern-1 PQ-Safety for OpenVPN |
| **strongSwan 6.0 with hybrid PQ-KEM in IKE_INTERMEDIATE** (RFC 9242 + RFC 9370) | large (custom strongSwan build, no LTS distro ships ≥6.0 yet) | Real Pattern-1 PQ-Safety for IPSec, replacing Pattern-2 PPK |
| **PQ signatures** (ML-DSA / SLH-DSA in certificate chains) | very large, gated on upstream protocol integration | Authenticity moves to PQ-Safe |

The platform is **practically PQ-Safe today for any deployment that uses WireGuard** — that is the current honest position. The remaining work is closing edge cases, not building the foundation.

---

## Compliance Cross-Reference

For organisations operating under post-quantum migration mandates:

- **U.S. NSA CNSA 2.0** (September 2022) — mandates PQ migration for systems handling classified information by 2035.
- **U.S. NSM-10** (May 2022) — federal agencies directed to begin migration.
- **Germany BSI** — [Post-Quanten-Kryptografie Handlungsempfehlungen](https://www.bsi.bund.de/SharedDocs/Downloads/DE/BSI/Krypto/Post-Quanten-Kryptografie.pdf).
- **France ANSSI** — [Should we anticipate the quantum threat to cryptography in time?](https://messervices.cyber.gouv.fr/documents-guides/EN_Position.pdf).

The Privycs WireGuard default-on PQ posture and the IPSec opt-in PQ posture together address the **confidentiality** half of the migration mandate (Pattern 2). Full hybrid PQ-KEM (Pattern 1) and PQ signatures are on the roadmap; Privycs's current position is "credible interim defence-in-depth, with documented residual gaps" rather than "fully PQ-compliant for all primitives".

For the underlying cryptographic standards (NIST FIPS 203 / 204 / 205), see the [blog article](/blog/post-quantum-crypto-vpn) which carries the full citation list.
