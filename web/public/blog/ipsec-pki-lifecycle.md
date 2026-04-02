# IPSec PKI Without the Pain: Certificate Lifecycle from CA to Revocation

IPSec with certificates is the gold standard for device authentication. No shared secrets, no password databases, no credential stuffing attacks. Each device gets a unique certificate signed by your own Certificate Authority, and revocation is immediate and cryptographically enforced.

The problem has never been the security model. The problem is the operational complexity. Generating a CA, signing certificates, distributing them, tracking expiry dates, handling revocation lists -- most teams give up and use pre-shared keys because the PKI toolchain is painful.

Privycs builds the entire PKI lifecycle into the dashboard. Create a CA, issue certificates, download profiles, revoke compromised devices -- all from the browser, all backed by Go's crypto/x509 library with no external dependencies.

---

## Certificate Authority Management

Every IPSec deployment starts with a Certificate Authority. The CA is the root of trust -- every certificate it signs is trusted by every device that trusts the CA.

Privycs generates CAs using Go's native cryptographic library. No OpenSSL CLI, no shell scripts, no temporary files on disk with private keys. The CA private key is generated in memory, encrypted with AES-256-GCM, and stored in the database.

**Creating a CA involves three fields:**
- Common Name (e.g., "Privycs VPN CA")
- Validity period (default: 10 years)
- Key algorithm (ECDSA P-384 or RSA-4096)

ECDSA P-384 is the recommended choice. It provides equivalent security to RSA-3072 with dramatically smaller keys and faster operations. iOS, macOS, Windows, and Linux all support it natively. The only reason to choose RSA is compatibility with very old devices.

---

## Certificate Issuance

With a CA in place, you issue certificates for each IPSec connection. Each certificate contains:

- A unique Common Name (e.g., "alice-iphone" or "office-router")
- Subject Alternative Names for the server (DNS names and IPs)
- Key Usage constraints (Digital Signature, Key Encipherment)
- Extended Key Usage (IKE Intermediate, Server Auth, Client Auth)

The certificate and private key are generated together. The private key never leaves the generation context unencrypted. For server certificates, they are deployed to the agent via WebSocket. For client certificates, they are embedded in downloadable profiles.

---

## Profile Distribution

A certificate alone is not useful. The device needs the certificate, the private key, the CA certificate, and the IPSec connection configuration. Privycs packages all of this into platform-specific profiles:

**iOS/macOS (.mobileconfig):** Apple Configuration Profile containing the IKEv2 VPN payload, certificates, DNS settings, and on-demand rules. Signed with a Let's Encrypt certificate for trust. Install via Safari, AirDrop, or MDM.

**Windows (PowerShell):** A self-contained PowerShell script that imports certificates into the Windows certificate store, creates the IKEv2 VPN connection, and configures DNS with NRPT rules. Run as administrator, one command, done.

**Linux (strongSwan):** Configuration files for swanctl.conf with certificate paths and connection parameters. Copy to the client, restart strongSwan, connected.

Each profile type handles the platform's specific requirements. iOS needs SupplementalMatchDomains for DNS. Windows needs NRPT rules. Linux needs explicit cipher suite configuration. The dashboard generates the correct format automatically.

---

## Certificate Tracking

Every issued certificate is tracked in the database with:

- Serial number (unique, sequential)
- Thumbprint (SHA-256 fingerprint)
- Issued date and expiry date
- Revocation status and reason
- Associated IPSec connection
- Download history

The Certificates view shows all issued certificates across all CAs with expiry status. Certificates approaching expiry are highlighted. Expired certificates are flagged. You see at a glance which devices need new certificates.

---

## Revocation

When a device is lost, stolen, or decommissioned, its certificate must be revoked immediately. Revocation in Privycs is a single API call or button click.

Revoking a certificate does three things:

1. Marks the certificate as revoked in the database with a reason code
2. Generates an updated Certificate Revocation List (CRL)
3. Deploys the CRL to all agents via WebSocket

The CRL is distributed to strongSwan on each agent. On the next IKE negotiation, the revoked certificate is rejected. The device cannot connect. There is no grace period, no cache expiry to wait for, no manual distribution step.

Revocation reasons follow X.509 standards: Key Compromise, CA Compromise, Affiliation Changed, Superseded, Cessation of Operation. The reason is recorded for audit purposes but does not affect the technical enforcement -- revoked means revoked.

---

## The Security Model

Certificate-based IPSec authentication provides properties that pre-shared keys cannot:

**Per-device identity.** Each device is uniquely identified by its certificate. You know exactly which device connected, not just which shared secret was used. Audit logs show "alice-iphone connected" rather than "someone with the PSK connected."

**Instant revocation.** Revoking a pre-shared key means changing it on every device that uses it. Revoking a certificate affects only that one device. Every other device continues working.

**No credential theft.** There is no password to phish, no shared secret to extract from a configuration file. The private key is stored in the device's secure enclave (on iOS/macOS) or certificate store (on Windows). Even if the configuration file is stolen, the private key is not extractable.

**Forward secrecy.** IKEv2 with certificates uses Diffie-Hellman key exchange for each session. Compromising a certificate does not compromise past sessions. This is true for PSK-based IKEv2 as well, but certificates make it easier to rotate the authentication credential independently of the session keys.

---

## Operational Recommendations

**Use ECDSA P-384** for new deployments. Smaller certificates, faster handshakes, same security level as RSA-3072.

**Set CA validity to 10 years, device certificates to 2 years.** This gives you a reasonable rotation cycle without constant certificate management. Privycs tracks expiry and alerts you when certificates approach their end date.

**Revoke immediately on device loss.** Do not wait. The CRL update is instant and global. Better to revoke and reissue than to leave a compromised certificate active.

**Use the iOS mobileconfig for Apple devices.** It handles certificate installation, VPN configuration, DNS settings, and on-demand rules in a single profile. Manual configuration is error-prone and misses critical settings like SupplementalMatchDomains.
