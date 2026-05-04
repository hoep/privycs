# Post-Quantum Safety in a VPN: What It Actually Means, and How Privycs Gets There Today

The VPN industry has been quietly running on a deadline for two decades. Every classical key-agreement scheme that protects an in-flight tunnel — Diffie-Hellman over a finite field, Diffie-Hellman over an elliptic curve, RSA — falls to a single algorithm published by Alice Shor in 1994. The catch was that running Shor's algorithm requires a fault-tolerant quantum computer with several thousand logical qubits, and we did not have one. That was true in 1994, in 2010, and (as of mid-2026) it is still true.

What changed is the timeline credibility. Public estimates from cryptographers and intelligence agencies have converged on "cryptographically relevant quantum computer (CRQC) plausible within 10–25 years," and that window is now within the lifetime of secrets created today. A VPN session that you record today and store can be decrypted later — the **Harvest-Now-Decrypt-Later** threat — and that risk is calculated on the wrong side of the curve from where most of us want our long-lived secrets.

This article walks through what post-quantum (PQ) safety means for a VPN, what the actual threat model is, what NIST has standardized, and — concretely, with citations and source pointers — how a Privycs deployment can be PQ-safe today using only the tools that ship with the platform. There is a clear path that costs nothing extra. There is also an honest gap: not every protocol is there yet.

---

## The Threat: Harvest Now, Decrypt Later

Before discussing solutions, the threat must be precise.

**Confidentiality is the only asset broken in this scenario.** Authenticity (signatures, certificates) is also a PQC concern, but for an in-flight VPN session the *active* attack on authenticity requires a quantum computer in real-time during the handshake. That is much harder than the *passive* attack on confidentiality, which only requires recording the ciphertext and waiting.

The HNDL adversary works in three steps:

1. **Today**: Captures encrypted traffic at a network choke point — an internet exchange, a hostile router, a compromised ISP — and stores the ciphertext.
2. **Some years later**: Acquires (builds, buys, gets access to) a CRQC.
3. **At that point**: Runs Shor's algorithm against the recorded handshake transcripts, recovers the ephemeral Diffie-Hellman keys, and uses them to derive the session keys that decrypt the captured ciphertext.

This is real: nation-state SIGINT agencies have publicly justified collection programs by citing future cryptanalytic capability. The U.S. National Security Agency's 2022 [Commercial National Security Algorithm Suite 2.0](https://www.nsa.gov/Press-Room/Press-Releases-Statements/Press-Release-View/Article/3148990/nsa-releases-future-quantum-resistant-qr-algorithm-requirements-for-national-se/) (CNSA 2.0) explicitly mandates a transition to post-quantum cryptography for systems handling classified information by 2035, with software signing transitioning earlier — see the canonical NSA resource page at [Post-Quantum Cybersecurity Resources](https://www.nsa.gov/Cybersecurity/Post-Quantum-Cybersecurity-Resources/). The German BSI's [Post-Quanten-Kryptografie — Handlungsempfehlungen](https://www.bsi.bund.de/SharedDocs/Downloads/DE/BSI/Krypto/Post-Quanten-Kryptografie.pdf) (PDF) makes the same case for European agencies, and France's ANSSI follows in [Should we anticipate the quantum threat to cryptography in time?](https://messervices.cyber.gouv.fr/documents-guides/EN_Position.pdf) (PDF).

The mathematical foundation is [Mosca's theorem](https://eprint.iacr.org/2015/1075):

> Migrate before *X + Y > Z* — where *X* is the time your secret needs to remain confidential, *Y* is the time it takes you to migrate, and *Z* is the time until a CRQC exists.

For most enterprise VPN deployments, *X* is "the lifetime of the data crossing the tunnel" — often years to decades for IP, financial records, healthcare data, or any data subject to GDPR retention rules. *Y* for a VPN administrator is roughly the time to upgrade their VPN software and re-key. *Z* is the unknown, but the credible-public estimate is no longer comfortably outside the *X + Y* window.

---

## Why Classical Crypto Falls

The mathematical core of the problem is straightforward.

Classical public-key cryptography rests on three hard problems: integer factorization (RSA), the discrete logarithm in a finite field (Diffie-Hellman over MODP groups), and the discrete logarithm on an elliptic curve (ECDH, ECDSA). All three are believed hard for classical computers, and the security parameters (RSA-3072, ECP-384) are sized so that the best known classical attacks require infeasible computational resources.

Alice Shor's 1995 paper [Polynomial-Time Algorithms for Prime Factorization and Discrete Logarithms on a Quantum Computer](https://arxiv.org/abs/quant-ph/9508027) (arXiv:quant-ph/9508027, the full version of the 1994 FOCS extended abstract; SIAM J. Comput. 26(5), 1997) showed that a quantum computer can solve all three in polynomial time. Specifically, factoring an *n*-bit integer takes O(*n*³) quantum operations, breaking the entire RSA family. The same algorithm framework solves discrete log, breaking Diffie-Hellman and ECDH.

The size of the quantum computer required is a moving target as engineering improves. Estimates have steadily come down:

- [Gidney & Ekerå 2019](https://arxiv.org/abs/1905.09749) — factor RSA-2048 with 20 million noisy qubits in 8 hours.
- [Chevignard, Fouque & Schrottenloher 2024](https://eprint.iacr.org/2024/222) — *Reducing the Number of Qubits in Quantum Factoring* (IACR ePrint 2024/222), which cuts the qubit count significantly via approximate-residue arithmetic.
- [Gidney 2025](https://arxiv.org/abs/2505.15917) — *How to factor 2048 bit RSA integers with less than a million noisy qubits* (arXiv:2505.15917), which builds on the Chevignard–Fouque–Schrottenloher techniques and cuts the qubit count by another factor of ~20.

Symmetric cryptography is in a different boat. [Grover's algorithm](https://arxiv.org/abs/quant-ph/9605043) (Grover 1996) provides a quadratic speedup for unstructured search, which means a CRQC can search a *k*-bit symmetric key space in 2^(k/2) operations instead of 2^k. The defence is straightforward: double the key size. AES-256 against Grover gives effective 128-bit security, which is well within the secure-margin range that existing platforms already use. **Symmetric cryptography survives the quantum transition with no algorithm change** — only key sizes need adjustment, and AES-256 is already at the post-quantum target.

This asymmetry between public-key and symmetric crypto is the entire reason why **mixing a symmetric secret into a classical handshake** is a viable interim PQ defence: even if Shor breaks the public-key half, Grover does not break the symmetric half, and the session key derived from both stays confidential.

---

## NIST's Post-Quantum Standards (2024)

The U.S. National Institute of Standards and Technology ran a [Post-Quantum Cryptography standardization](https://csrc.nist.gov/projects/post-quantum-cryptography) process from 2016 through 2024. The 2024 results are now FIPS-published standards:

- **FIPS 203: ML-KEM** ([final draft](https://csrc.nist.gov/pubs/fips/203/final), August 2024) — the Module-Lattice-based Key Encapsulation Mechanism, derived from CRYSTALS-Kyber. This is the standard for *key exchange* in PQ-safe protocols. Three security levels: ML-KEM-512, ML-KEM-768, ML-KEM-1024. ML-KEM-768 is the recommended general-purpose level (NIST Category 3).
- **FIPS 204: ML-DSA** ([final](https://csrc.nist.gov/pubs/fips/204/final), August 2024) — Module-Lattice-based Digital Signature Algorithm, derived from CRYSTALS-Dilithium. The standard for *signatures*.
- **FIPS 205: SLH-DSA** ([final](https://csrc.nist.gov/pubs/fips/205/final), August 2024) — Stateless Hash-based Digital Signature Algorithm, derived from SPHINCS+. A hash-based signature scheme used as a signature backup if lattice schemes are unexpectedly broken.
- **HQC**: Hamming Quasi-Cyclic, a code-based KEM that NIST [selected for standardization in March 2025](https://www.nist.gov/news-events/news/2025/03/nist-pqc-standardization-process-hqc-announced-4th-round-selection) as a backup KEM. The corresponding FIPS draft has not yet been published (the standardisation document is expected as a separate FIPS in due course).

Lattice cryptography (ML-KEM, ML-DSA) is currently the workhorse choice. Code-based and hash-based schemes exist as defence-in-depth, on the principle that breaking one mathematical foundation should not trivially break all PQC schemes.

For the VPN engineer, **ML-KEM is the primitive that replaces (or hybridises with) ECDH** in a PQ-safe handshake.

---

## Two Patterns for PQ-Safe VPN Tunnels

There are two architectural patterns for adding PQ resistance to an existing VPN protocol.

### Pattern 1 — Hybrid PQ-KEM in the Handshake

Replace (or augment) the classical key agreement with ML-KEM. The session key is derived from the *combination* of the classical and PQ key-agreement outputs, so an attacker must break both to recover the session.

This is the gold standard for true PQ safety, but it requires:

- Protocol-level support for an additional key-exchange round (not all protocols can carry the larger PQ-KEM ciphertexts in a single handshake message).
- Implementation availability — the PQ-KEM library must be available on both ends.
- Coordinated upgrades on the client and server.

Concretely:

- **TLS 1.3** has the [draft-ietf-tls-hybrid-design](https://datatracker.ietf.org/doc/draft-ietf-tls-hybrid-design/) proposal for a hybrid X25519+ML-KEM-768 group, deployed as `X25519MLKEM768`. Cloudflare and Google have already enabled it on production traffic — see Cloudflare's [The state of the post-quantum Internet](https://blog.cloudflare.com/pq-2024/) and the Chromium blog's [Protecting Chrome Traffic with Hybrid Kyber KEM](https://blog.chromium.org/2023/08/protecting-chrome-traffic-with-hybrid.html). Client-side coverage is real but uneven.
- **IKEv2** has [RFC 9242](https://datatracker.ietf.org/doc/html/rfc9242) (IKE_INTERMEDIATE exchange, May 2022) which adds an extra round to carry the PQ-KEM ciphertext, and [RFC 9370](https://datatracker.ietf.org/doc/html/rfc9370) (May 2023) which specifies *Multiple Key Exchanges* in IKEv2 — the protocol piece that lets a hybrid classical+PQ KEM negotiation happen. strongSwan ≥ 6.0 supports both with the `pq-` plugin family.
- **WireGuard** is *not* extensible at the protocol level — the handshake is fixed to Curve25519. Extensions like [Rosenpass](https://rosenpass.eu/) (an academic project layering ML-KEM key agreement on top of an existing WireGuard tunnel) exist as separate daemons, not as a WireGuard protocol modification.
- **OpenVPN** transports its control channel over TLS, so it inherits whatever PQ-KEM the underlying TLS library provides. With OpenSSL 3.x and the [Open Quantum Safe](https://openquantumsafe.org/) project's [oqs-provider](https://github.com/open-quantum-safe/oqs-provider), an OpenVPN deployment can in principle negotiate a hybrid PQ-KEM in TLS — but production support is still experimental.

### Pattern 2 — Symmetric PSK Mixing

Mix a high-entropy symmetric secret (the **Postquantum Preshared Key**, PPK) into the session-key derivation alongside the classical key agreement. The session key is a function of both — quantum-breaking the classical half reveals nothing about the symmetric half, so the session stays confidential as long as the PSK does.

This is a strictly weaker guarantee than full hybrid PQC: it relies on the PPK being kept secret on both ends. But it is operationally simpler:

- **No new public-key cryptography in the protocol.** The handshake stays the same shape, just with an extra mixing step.
- **No bandwidth cost.** PPKs are short (256 bits); ML-KEM ciphertexts are ~1 KB.
- **Wide existing implementation support.** PSK mixing is a long-established cryptographic technique.

Two protocols already implement Pattern 2 in production:

- **WireGuard** — the [Noise IKpsk2](https://noiseprotocol.org/noise.html#interactive-handshake-patterns-fundamental) handshake mixes a 32-byte PSK into the second handshake message via a `MixHash(psk)` step, so the resulting chaining-key depends on it. The PSK is optional in the protocol but supported by every WireGuard implementation. Protocol details: [Donenfeld 2017, *WireGuard: Next Generation Kernel Network Tunnel*](https://www.wireguard.com/papers/wireguard.pdf), §5.4.4 (Mixing Pre-Shared Keys).
- **IKEv2** — [RFC 8784](https://datatracker.ietf.org/doc/html/rfc8784) (June 2020), *Mixing Preshared Keys in the Internet Key Exchange Protocol Version 2 (IKEv2) for Post-quantum Security*. Adds a `PPK_IDENTITY` notify payload to IKE_AUTH, the responder confirms PPK possession, and both sides mix the PPK into the SK_d (skeyseed) derivation. Implementations: strongSwan ≥ 5.9.6, Libreswan, Cisco IOS XE.

Neither is "PQ-safe" in the strong sense (the public-key half can still fall to Shor, and an attacker who recovers the PPK *and* the recorded transcript breaks the session). But both close the HNDL gap for the realistic adversary who can break the public-key half but cannot also exfiltrate the PPK from both ends.

For the practical Privycs administrator, Pattern 2 is what is available today across two of three protocols. Pattern 1 is the upgrade path.

---

## How Privycs Achieves PQ Safety Today

This section is where the platform-specific guidance lives. The text is dense by design — every claim corresponds to a real source-tree feature that you can verify and operate.

### WireGuard — PQ-Safe by Default

Privycs has shipped WireGuard with **default-on PQ-Safe** since v0.8.1.159 (released 23 April 2026). Every newly created peer carries a 256-bit Preshared Key (PSK) generated server-side; the Noise IKpsk2 handshake mixes it into the session-key derivation alongside the Curve25519 ECDH. The session stays confidential as long as either input remains unbroken, exactly the Pattern 2 defence.

How to use it:

1. Open **VPN → WireGuard → Interfaces → Add Peer** in any of the three peer-create modals (Add Simple, Add Manually, Add from Template).
2. The PSK toggle is **on by default** with a freshly generated 256-bit secret already populated.
3. Save the peer. The PSK is encrypted with the gateway master key (AES-256-GCM) before it touches the database, distributed to the agent over the encrypted WebSocket, and rendered into both the server-side `wg-quick` configuration and the downloadable client config.

Operational notes:

- The cleartext PSK never leaves the gateway except over the encrypted agent WebSocket and the encrypted client-config download channel.
- Storage: the encrypted PSK lives in `wireguard_peers.preshared_key_encrypted`. The encryption scheme matches the one used for private keys — see the [Encryption at Rest](/blog/encryption-at-rest) blog post for the two-tier hierarchy.
- The toggle exists for compatibility (a tiny minority of pre-1.0 WireGuard implementations does not honour PSKs). If you turn it off, you opt out of HNDL protection for that peer.
- Existing peers created before v0.8.1.159 may not carry a PSK. Edit the peer and toggle PQ-Safe to re-issue with one; the public/private keypair stays the same, only the symmetric PSK changes.

The full policy and UI behaviour is documented in the [WireGuard Guide](/docs/vpn-wireguard).

### IPSec — PQ-Safe Opt-In via RFC 8784 PPK

IPSec on Privycs gained an opt-in PQ-Safe path in v0.8.1.173 (released 4 May 2026) via RFC 8784 PPK. The toggle lives on the IPSec interface creation wizard.

How to use it:

1. Open **VPN → IPSec → Interfaces → Create Interface**, walk through the standard wizard.
2. On Step 4 (Advanced), tick the **PQ-Safe (Post-Quantum Resistant)** toggle.
3. The Step 5 review summary shows `PQ-Safe: Enabled (RFC 8784 PPK)`.
4. Save.

Behind the scenes:

- The gateway calls `generateIPSecPPK()` (`cmd/gateway/ipsec_ppk_helpers.go`) to produce a 256-bit hex secret plus a unique identifier (`ppk-<96bit-hex>`).
- The secret is encrypted with the gateway master key via `AgentKeyManager.EncryptKey()` — the same AES-256-GCM scheme that protects WireGuard private keys.
- The identifier and encrypted secret are persisted on `ipsec_interfaces.ppk_id` and `ipsec_interfaces.ppk_secret_encrypted` (migration 130).
- At interface start, the gateway decrypts the secret server-side and ships both fields to the agent over the encrypted WebSocket inside the existing `ipsec_start_interface` command.
- The agent (`cmd/agent/ipsec_config_generator.go`) renders a `ppk` secret block in `swanctl.conf` plus `ppk_id = …` and `ppk_required = yes` attributes on both `local` and `remote` auth blocks. strongSwan refuses any IKE_AUTH where the peer cannot prove possession of the same PPK.

What strongSwan does on the wire:

- The initiator sends a `PPK_IDENTITY` notify in IKE_AUTH containing the PPK identifier (the secret never leaves either side).
- The responder looks up the matching secret in its `secrets` block.
- Both sides mix the PPK into `SK_d` (skeyseed) per RFC 8784 §3.
- The resulting SK_pi/SK_pr/SK_ei/SK_er keys depend on both the classical (EC)DH agreement and the PPK.

Compatibility (the part that matters operationally):

| Endpoint | PPK Support | Notes |
|---|---|---|
| Privycs gateway ↔ Privycs agent | Yes | strongSwan ≥ 5.9.6 ships with both |
| Site-to-site between two strongSwan hosts | Yes | If both ≥ 5.9.6 |
| iOS native VPN (NEVPN) | **No** | Apple does not implement RFC 8784 |
| Windows IKEv2 | **No** | Microsoft does not implement RFC 8784 |
| Android strongSwan app | Yes | With manual `swanctl.conf` edit |
| macOS native VPN | **No** | Same NEVPN as iOS |
| Linux strongSwan | Yes ≥ 5.9.6 | |

Mobile clients (iOS, Windows, macOS native) will fail to connect to a PQ-Safe interface — the toggle is therefore default-off and is intended for **strongSwan-to-strongSwan deployments** (gateway to agent, or two strongSwan-controlled sites). For mobile-client interfaces, leave PQ-Safe off; for backend tunnels and site-to-site links between Privycs nodes, turn it on.

Full reference, including the threat model and PPK rotation: [IPSec Guide](/docs/vpn-ipsec).

### OpenVPN — Honest Gap, Bounded Roadmap

OpenVPN on Privycs is currently **not** post-quantum safe. The TLS control channel uses ECDHE for key agreement, which Shor's algorithm breaks. `tls-crypt` provides a separate symmetric wrapping of the control-channel messages against passive observers, but the actual session keys are derived from the TLS handshake itself — not from `tls-crypt`. An HNDL adversary who records the traffic today can decrypt it later once a CRQC exists.

The platform roadmap to close this gap has two milestones:

1. **`tls-crypt-v2` with rotation**, in the same shape as the WireGuard PSK story — symmetric outer envelope, mandatory rotation. This is a Pattern 2 mitigation (not full PQ safety, but HNDL-resistant against passive recording adversaries who do not also have the rotation key). Planned as a per-interface toggle in line with the IPSec PPK toggle.
2. **OpenSSL 3.x with `oqs-provider`** for hybrid PQ-KEM (`X25519MLKEM768` or similar) inside the TLS handshake. This is the true Pattern 1 fix. It requires bundling `oqs-provider` with the agent (no LTS distro ships it natively) and the OpenVPN binary linking against an OpenSSL build that supports providers — well-defined work, not blocked on missing technology, but a multi-week deployment shape.

Until both milestones land, the operational guidance is:

- For tunnels that need post-quantum confidentiality today, use [WireGuard](/docs/vpn-wireguard) (PQ-Safe by default since v0.8.1.159) or [IPSec with PQ-Safe enabled](/docs/vpn-ipsec) (opt-in per interface).
- OpenVPN remains the right choice for compatibility cases (TCP, TAP-mode, strict-firewall traversal, legacy clients) where PQ safety is not the binding constraint.

This is documented openly in the [OpenVPN Guide](/docs/vpn-openvpn) — "we currently do not provide PQ safety for this protocol" is a clearer story than handwaving.

---

## What Privycs's PQ-Safe Defence Actually Protects Against

The honest threat-model statement matters because Pattern 2 is sometimes oversold.

**What is protected against**: a passive HNDL adversary who records the encrypted handshake and ciphertext today and acquires a CRQC tomorrow. They will recover the classical ECDH shared secret (broken by Shor) but not the symmetric PSK or PPK (not affected by Shor). The session key derived from both stays out of reach, and the recorded traffic stays confidential.

**What is *not* protected against**:

- An attacker who exfiltrates the PSK / PPK from one of the endpoints. The Privycs encryption-at-rest design (master key + per-agent keys, AES-256-GCM, see the [Encryption at Rest](/blog/encryption-at-rest) blog post) makes this hard but not impossible — a sufficiently privileged attacker on the gateway host has access to the master key. Defence-in-depth is HSM-backed master keys, full-disk-encryption on the gateway host, and rigorous access control on the gateway service account.
- An *active* MITM with a CRQC at handshake time. Such an attacker can defeat the public-key authentication (they break the certificate chain) and impersonate the responder. PSK mixing does not defend against this — but the realistic threat model for HNDL is passive collection, not real-time MITM by a quantum-equipped attacker.
- Authenticity. A CRQC also breaks ECDSA / RSA signatures used in TLS certificates, IPSec certificates, and WireGuard's design assumptions (the WireGuard public-key identity itself rests on Curve25519). Full PQ-safe authenticity requires migrating to a PQ signature scheme (ML-DSA, SLH-DSA), which is a separate work item from key agreement and is not yet implemented in any of the three VPN protocols at production scale.

In short: the Privycs PQ-Safe story today is a **confidentiality-only defence against passive HNDL adversaries**. That is the most pressing realistic threat, and it is the one that scales — passive recording is cheap, active MITM is expensive. Defending against it with the available tools is a meaningful gain.

The full Pattern-1 fix (hybrid PQ-KEM) and the PQ-authenticity story (PQ signatures) are on the platform roadmap as separate milestones tied to upstream library availability.

---

## Operational Migration: A Concrete Checklist

For a Privycs deployment, the migration steps to a PQ-safe baseline are short:

1. **Audit existing WireGuard peers** — any peer created before v0.8.1.159 may not carry a PSK. Open the peer in the edit dialog; if PQ-Safe is off, toggle it on, save, and ask the client to re-import the updated config (the public/private keypair is preserved, only the PSK is added). The [Encryption at Rest](/blog/encryption-at-rest) post explains why this is safe to do live.

2. **Identify strongSwan-only IPSec links** — gateway-to-agent tunnels and any site-to-site between two strongSwan hosts. Recreate those interfaces with **PQ-Safe** ticked on Step 4. Existing IPSec interfaces serving mobile clients (iOS, Windows IKEv2) stay non-PQ-Safe — the toggle would break them.

3. **Use WireGuard for tunnels carrying long-lived sensitive data** — until OpenVPN's `oqs-provider` integration lands, WireGuard is the protocol on which PQ safety is on-by-default and free. For OpenVPN-only deployments where PQ safety is the binding requirement, the right migration is to add a parallel WireGuard interface and steer the sensitive flows there.

4. **Plan the master-key rotation cadence** — the gateway master key encrypts every PSK and PPK at rest. A breach of the master key is a breach of every long-lived symmetric secret in your VPN. Treat master-key rotation the same way you treat backup-encryption-key rotation: scheduled, audited, with full re-encryption of secrets in flight. The encryption-at-rest documentation describes the supported rotation procedure.

5. **Watch the strongSwan 6.0 / OpenSSL 3.x + oqs roadmap** — both upstream projects are the carriers for full Pattern-1 PQ safety. When they reach LTS-distribution availability, the Privycs platform's hybrid PQ-KEM implementation lands. Until then, Pattern 2 is the bridge.

---

## Reference Reading (Selected)

These are the publications that materially shaped the design choices described above. They are the right starting points for a deeper dive.

All URLs below were verified working at the time of writing. If you find a broken link, the canonical identifiers (arXiv ID, IACR ePrint number, RFC number, FIPS number) remain stable and can be searched on the respective archive sites.

**Foundations**

- Shor, Alice W. (1995). *Polynomial-Time Algorithms for Prime Factorization and Discrete Logarithms on a Quantum Computer*. arXiv:quant-ph/9508027 (full version of the 1994 FOCS extended abstract; published SIAM J. Comput. 26(5), 1997). [arxiv.org/abs/quant-ph/9508027](https://arxiv.org/abs/quant-ph/9508027).
- Grover, Lov K. (1996). *A fast quantum mechanical algorithm for database search*. STOC '96. arXiv:quant-ph/9605043. [arxiv.org/abs/quant-ph/9605043](https://arxiv.org/abs/quant-ph/9605043).
- Mosca, Michele (2015). *Cybersecurity in an era with quantum computers: will we be ready?* IACR ePrint 2015/1075. [eprint.iacr.org/2015/1075](https://eprint.iacr.org/2015/1075).

**NIST Post-Quantum Standards**

- NIST. *Post-Quantum Cryptography Project*. [csrc.nist.gov/projects/post-quantum-cryptography](https://csrc.nist.gov/projects/post-quantum-cryptography).
- NIST. *FIPS 203: Module-Lattice-Based Key-Encapsulation Mechanism Standard* (ML-KEM, August 2024). [csrc.nist.gov/pubs/fips/203/final](https://csrc.nist.gov/pubs/fips/203/final).
- NIST. *FIPS 204: Module-Lattice-Based Digital Signature Standard* (ML-DSA, August 2024). [csrc.nist.gov/pubs/fips/204/final](https://csrc.nist.gov/pubs/fips/204/final).
- NIST. *FIPS 205: Stateless Hash-Based Digital Signature Standard* (SLH-DSA, August 2024). [csrc.nist.gov/pubs/fips/205/final](https://csrc.nist.gov/pubs/fips/205/final).
- NIST News (March 2025). *NIST Selects HQC as Backup Algorithm for Post-Quantum Encryption*. [nist.gov/news-events/news/2025/03/nist-pqc-standardization-process-hqc-announced-4th-round-selection](https://www.nist.gov/news-events/news/2025/03/nist-pqc-standardization-process-hqc-announced-4th-round-selection).

**Protocol RFCs**

- RFC 8784 (June 2020). *Mixing Preshared Keys in the Internet Key Exchange Protocol Version 2 (IKEv2) for Post-quantum Security*. [datatracker.ietf.org/doc/html/rfc8784](https://datatracker.ietf.org/doc/html/rfc8784).
- RFC 9242 (May 2022). *Intermediate Exchange in the IKEv2 Protocol*. [datatracker.ietf.org/doc/html/rfc9242](https://datatracker.ietf.org/doc/html/rfc9242).
- RFC 9370 (May 2023). *Multiple Key Exchanges in IKEv2*. [datatracker.ietf.org/doc/html/rfc9370](https://datatracker.ietf.org/doc/html/rfc9370).
- IETF Draft. *Hybrid key exchange in TLS 1.3* (draft-ietf-tls-hybrid-design). [datatracker.ietf.org/doc/draft-ietf-tls-hybrid-design](https://datatracker.ietf.org/doc/draft-ietf-tls-hybrid-design/).

**WireGuard**

- Donenfeld, Jason A. (2017). *WireGuard: Next Generation Kernel Network Tunnel*. NDSS Symposium. [wireguard.com/papers/wireguard.pdf](https://www.wireguard.com/papers/wireguard.pdf). PSK mixing in §5.4.4.
- Perrin, Trevor. *The Noise Protocol Framework*. [noiseprotocol.org/noise.html](https://noiseprotocol.org/noise.html). IKpsk2 handshake pattern documented in §7.

**Government Migration Guidance**

- U.S. NSA Press Release (September 2022). *NSA Releases Future Quantum-Resistant (QR) Algorithm Requirements for National Security Systems* — the CNSA 2.0 announcement. [nsa.gov/Press-Room/Press-Releases-Statements/Press-Release-View/Article/3148990](https://www.nsa.gov/Press-Room/Press-Releases-Statements/Press-Release-View/Article/3148990/nsa-releases-future-quantum-resistant-qr-algorithm-requirements-for-national-se/). Canonical resource page: [nsa.gov/Cybersecurity/Post-Quantum-Cybersecurity-Resources](https://www.nsa.gov/Cybersecurity/Post-Quantum-Cybersecurity-Resources/).
- Germany BSI. *Post-Quanten-Kryptografie — Handlungsempfehlungen* (PDF, in German). [bsi.bund.de/SharedDocs/Downloads/DE/BSI/Krypto/Post-Quanten-Kryptografie.pdf](https://www.bsi.bund.de/SharedDocs/Downloads/DE/BSI/Krypto/Post-Quanten-Kryptografie.pdf).
- ANSSI (France). *Should we anticipate the quantum threat to cryptography in time?* — Position paper, English translation (PDF). [messervices.cyber.gouv.fr/documents-guides/EN_Position.pdf](https://messervices.cyber.gouv.fr/documents-guides/EN_Position.pdf).

**Cryptanalytic Estimates**

- Gidney, Craig, & Ekerå, Martin (2019). *How to factor 2048 bit RSA integers in 8 hours using 20 million noisy qubits*. arXiv:1905.09749. [arxiv.org/abs/1905.09749](https://arxiv.org/abs/1905.09749).
- Chevignard, Clémence, Fouque, Pierre-Alain, & Schrottenloher, André (2024). *Reducing the Number of Qubits in Quantum Factoring*. IACR ePrint 2024/222. [eprint.iacr.org/2024/222](https://eprint.iacr.org/2024/222).
- Gidney, Craig (2025). *How to factor 2048 bit RSA integers with less than a million noisy qubits*. arXiv:2505.15917. [arxiv.org/abs/2505.15917](https://arxiv.org/abs/2505.15917).

**Implementation Projects**

- Open Quantum Safe (OQS). [openquantumsafe.org](https://openquantumsafe.org/) — `liboqs`, plus [`oqs-provider`](https://github.com/open-quantum-safe/oqs-provider) for OpenSSL 3.x.
- Cloudflare Research. *The state of the post-quantum Internet* (2024). [blog.cloudflare.com/pq-2024](https://blog.cloudflare.com/pq-2024/).
- Chromium Blog (August 2023). *Protecting Chrome Traffic with Hybrid Kyber KEM*. [blog.chromium.org/2023/08/protecting-chrome-traffic-with-hybrid.html](https://blog.chromium.org/2023/08/protecting-chrome-traffic-with-hybrid.html).
- Rosenpass. *Post-quantum-secure VPN extension*. [rosenpass.eu](https://rosenpass.eu/).

---

## Summary

A defensible PQ-safe posture for a 2026 VPN deployment looks like this:

- **WireGuard tunnels carry a default-on PSK that defends against HNDL adversaries via Noise IKpsk2 mixing.** This is on by default in Privycs since v0.8.1.159.
- **IPSec links between strongSwan endpoints (gateway, agent, controlled site-to-site peers) carry an opt-in RFC 8784 PPK that defends against the same threat.** This is per-interface in Privycs since v0.8.1.173.
- **OpenVPN tunnels are not yet PQ-safe.** The roadmap is `tls-crypt-v2` followed by hybrid PQ-KEM via `oqs-provider`. Until then, route long-lived sensitive flows over WireGuard.
- **None of the above defend against active MITM by a quantum-equipped attacker, or against PQ-breaks of authentication.** Those gaps wait on PQ-signature standards moving from FIPS-published into protocol implementations.

The core message is that PQ safety in a VPN is **available today** for two of three protocols using nothing but the platform's built-in tools. It is not a future project gated on missing technology. The decision is whether to enable it.

For a Privycs administrator, that decision compresses to two checkbox states: "is the WireGuard PSK toggle on?" (yes by default) and "is the IPSec PQ-Safe toggle on for the right interfaces?" (opt-in, on for strongSwan-to-strongSwan, off for mobile-client interfaces). The platform handles the rest.
