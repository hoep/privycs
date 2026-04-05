# Encryption at Rest: How Privycs Protects Every Key in Your Database

Your VPN platform stores the most sensitive cryptographic material in your infrastructure: WireGuard private keys, IPSec certificates, preshared keys, and OpenVPN TLS auth secrets. If someone gains read access to your database -- through a SQL injection, a backup that was not encrypted, or a compromised admin account -- they have everything they need to impersonate any peer, decrypt any tunnel, and intercept any traffic.

Most self-hosted VPN tools store these keys in plaintext. Privycs does not. Every cryptographic secret is encrypted with AES-256-GCM before it touches the database, using a two-tier key hierarchy that isolates each agent's secrets from every other agent.

---

## The Two-Tier Key Hierarchy

Privycs uses two levels of encryption keys:

```
Master Key (PRIVYCS_MASTER_KEY)
    │
    ├── encrypts → Agent Key (agent-berlin)
    │                  └── encrypts → WireGuard keys, PSKs, certs on agent-berlin
    │
    ├── encrypts → Agent Key (agent-vienna)
    │                  └── encrypts → WireGuard keys, PSKs, certs on agent-vienna
    │
    └── encrypts → Agent Key (agent-new-york)
                       └── encrypts → WireGuard keys, PSKs, certs on agent-new-york
```

### Level 1: The Master Key

The master key is a secret string set as an environment variable (`PRIVYCS_MASTER_KEY`) on the gateway server. It is derived into a 256-bit key using SHA-256.

The master key is the root of trust. It encrypts the agent keys, which in turn encrypt the actual VPN secrets. If you lose the master key, you lose access to every encrypted secret in the database.

**Where it lives**: In the gateway's environment (e.g., `/etc/privycs/secrets.env`). It is the only key that exists in plaintext on any system.

### Level 2: Agent Keys

Each agent gets its own unique 256-bit encryption key, generated from 32 bytes of cryptographic random data. The agent key is:

1. Generated on the gateway when an agent first connects
2. Encrypted with the master key
3. Stored in the `agent_encryption_keys` database table
4. Distributed to the agent over the TLS-encrypted WebSocket connection
5. Held in agent memory only (never written to disk on the agent)

The agent uses its key to encrypt WireGuard private keys and preshared keys before sending them to the gateway for storage. The gateway can decrypt them when needed (for config generation, clone operations, etc.) using the master key to first decrypt the agent key.

---

## What Gets Encrypted

| Secret | Column | Encrypted With |
|--------|--------|---------------|
| WireGuard interface private key | `wireguard_interfaces.private_key_encrypted` | Agent key |
| WireGuard peer private key | `wireguard_peers.private_key_encrypted` | Agent key |
| WireGuard preshared key | `wireguard_peers.preshared_key_encrypted` | Agent key |
| Agent encryption key | `agent_encryption_keys.encryption_key_encrypted` | Master key |
| IPSec private keys | `ipsec_certificates.private_key_encrypted` | Master key |
| OpenVPN TLS auth keys | Encrypted in OpenVPN config blob | Agent key |

### What Is NOT Encrypted

Public keys are not encrypted -- they are meant to be shared and do not compromise security if exposed. Configuration metadata (port numbers, endpoint addresses, allowed IPs) is stored in plaintext because it is not sensitive and needs to be queryable.

---

## The Encryption Algorithm: AES-256-GCM

Every encrypted value uses AES-256-GCM (Galois/Counter Mode):

- **Key size**: 256 bits (32 bytes)
- **Nonce**: 12 bytes, randomly generated per encryption
- **Authentication tag**: 16 bytes, provides integrity verification
- **Storage format**: Base64(nonce || ciphertext || tag)

### Why GCM

GCM provides both confidentiality and integrity in a single operation. If someone modifies the ciphertext in the database (e.g., flipping a bit), decryption will fail with an authentication error instead of silently returning corrupted plaintext. This prevents subtle tampering attacks where an attacker modifies encrypted keys to cause predictable behavior.

### Nonce Generation

Every encryption operation generates a fresh random nonce. This means encrypting the same plaintext twice produces different ciphertext. An attacker cannot determine whether two encrypted values contain the same key by comparing ciphertext.

---

## Key Lifecycle

### Generation

When a new agent connects to the gateway for the first time:

1. Gateway generates 32 bytes of cryptographic random data
2. Converts to 64-character hex string (the agent key)
3. Encrypts the hex string with the master key using AES-256-GCM
4. Stores the encrypted key in `agent_encryption_keys` with `is_active = true`
5. Sends the plaintext hex key to the agent over the TLS WebSocket

### Distribution

The agent key is distributed to the agent on every WebSocket connection:

```
Agent connects via TLS WebSocket
    → Gateway authenticates agent
    → Gateway retrieves agent key from DB
    → Gateway decrypts agent key with master key
    → Gateway sends plaintext agent key to agent
    → Agent stores key in memory (RAM only)
    → Agent uses key for all encryption operations
```

The key is never written to disk on the agent. If the agent process restarts, it receives the key again from the gateway on reconnection.

### Rotation

Key rotation generates a new agent key while keeping the old one available for decryption:

1. Old key is marked `is_active = false` (but not deleted)
2. New key is generated and marked `is_active = true`
3. New key is distributed to the agent on next connection
4. New encryptions use the new key
5. Old encrypted values can still be decrypted using `DecryptWithAnyAgentKey()` which tries all keys

### Cross-Agent Re-Encryption

When cloning a VPN interface from agent A to agent B, the encrypted keys need to be re-encrypted:

```
Agent A's key encrypts → WireGuard private key
    ↓ Clone operation
Gateway decrypts with Agent A's key
    ↓
Gateway re-encrypts with Agent B's key
    ↓
Agent B's key encrypts → Same WireGuard private key (new ciphertext)
```

This is handled by the `ReEncryptForAgent()` function, which chains decryption and re-encryption in a single operation. The plaintext key exists in gateway memory only for the duration of the re-encryption call.

This is what makes seamless client failover possible: the WireGuard keypair is identical on both agents. The client only needs to change the endpoint address.

---

## Threat Model

### Database Compromise

**Scenario**: Attacker gets read access to the PostgreSQL database (SQL injection, backup theft, compromised DB credentials).

**What they get**: Encrypted blobs. Without the master key, agent keys cannot be decrypted. Without agent keys, VPN secrets cannot be decrypted. The attacker has ciphertext and nothing else.

**What they need**: The master key from the gateway's environment. This is a separate system from the database.

### Gateway Compromise

**Scenario**: Attacker gets shell access to the gateway server.

**What they get**: The master key (from environment), which lets them decrypt agent keys, which lets them decrypt VPN secrets. Full compromise.

**Mitigation**: Harden the gateway server. Use SSH key authentication, disable root login, enable firewall, monitor for unauthorized access. The gateway is the highest-value target in your infrastructure -- treat it accordingly.

### Agent Compromise

**Scenario**: Attacker gets shell access to one agent.

**What they get**: The agent's key (from process memory), which lets them decrypt secrets encrypted with that specific agent's key. They cannot decrypt secrets from other agents.

**What they do NOT get**: The master key, other agents' keys, or the ability to decrypt secrets stored for other agents. The per-agent key isolation limits the blast radius.

### Network Interception

**Scenario**: Attacker intercepts traffic between gateway and agent.

**What they get**: Nothing useful. The WebSocket connection is TLS-encrypted. Agent keys are transmitted over this encrypted channel. Even if TLS is somehow broken, the attacker only gets one agent's key -- not the master key.

---

## Master Key Management

The master key is the single point of trust. Protect it:

- **Do not store it in the database.** It is an environment variable on the gateway server only.
- **Do not commit it to version control.** Use a secrets manager or a protected env file.
- **Back it up separately.** If you lose the master key and cannot recover it, all encrypted secrets in the database are irrecoverable.
- **Rotate carefully.** Master key rotation requires re-encrypting every agent key in the database. Privycs provides a `HandleChangeMasterKey()` endpoint that performs this operation atomically.

### Future: HSM/KMS Integration

For high-security environments, the master key should be stored in a Hardware Security Module (HSM) or cloud Key Management Service (KMS). The master key never leaves the HSM -- encryption and decryption operations happen inside the secure hardware.

This is an architectural enhancement that Privycs is designed to support. The `AgentKeyManager` abstracts key operations behind an interface, making it possible to swap the in-memory master key for an HSM-backed implementation without changing the rest of the system.

---

## What This Means for Compliance

### GDPR

Encryption at rest is not explicitly required by GDPR, but it is considered a reasonable technical measure under Article 32 (Security of processing). Demonstrating that cryptographic keys are encrypted at rest with a separate master key significantly strengthens your GDPR posture.

### SOC 2

SOC 2 Type II requires encryption of sensitive data at rest. Privycs's two-tier encryption with AES-256-GCM meets this requirement. The key management lifecycle (generation, distribution, rotation, destruction) is auditable through the `agent_encryption_keys` table timestamps.

### ISO 27001

ISO 27001 Annex A.10 (Cryptographic controls) requires a key management policy. Privycs implements this through the automated key lifecycle -- generation on first connect, distribution on every connect, rotation on demand, and historical key preservation for backward compatibility.

---

## Summary

Every VPN secret in Privycs is encrypted before it reaches the database. A two-tier key hierarchy (master key → agent keys → VPN secrets) limits the blast radius of any single compromise. Per-agent keys mean that compromising one agent does not expose secrets from another. Cross-agent cloning re-encrypts keys atomically, enabling seamless failover without key exposure.

The master key is the root of trust. Protect it like you would a CA root key -- because in terms of what it can unlock, it is.
