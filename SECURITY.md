# Privycs Security Audit Report

**Date:** March 21, 2026
**Scope:** Full codebase -- Gateway, Agent, Frontend, Privycs Connect, Infrastructure
**Auditor:** Automated security analysis + manual code review

---

## Executive Summary

The Privycs codebase was subjected to a comprehensive security audit covering SQL injection, command injection, authentication, XSS, token storage, cryptographic practices, infrastructure configuration, and dependency vulnerabilities. The audit identified **6 critical**, **13 high**, **13 medium**, and **7 low** severity findings across all components.

**Overall Risk Level: HIGH** -- Several critical issues require immediate remediation before production deployment.

---

## Critical Findings

### C1. Hardcoded Master Encryption Key
**Severity:** CRITICAL
**File:** `cmd/gateway/gateway_core_constructor.go:54`
**Issue:** Default master encryption key is hardcoded in source code.
```go
masterKey = "default-master-key-privycs-2024-production"
```
**Impact:** All encrypted agent keys can be decrypted by anyone with source code access.
**Fix:** Load from environment variable or secure key management system. Never commit to Git.

### C2. Database Credentials Committed to Git
**Severity:** CRITICAL
**Files:** `config/privycs.json:21`, `cmd/gateway/config/privycs.json:11`
**Issue:** Database password `21*YOcJ%cEsbRAAA` is in plaintext in Git-tracked config files.
**Impact:** Anyone with repo access can access the production database.
**Fix:** Move to environment variables. Add config files with credentials to `.gitignore`.

### C3. Let's Encrypt Account Private Keys in Git
**Severity:** CRITICAL
**File:** `scripts/ssl/certbot/config/accounts/.../private_key.json`
**Issue:** ACME account RSA private keys committed to Git with full key material.
**Impact:** Attacker can revoke certificates or issue fraudulent certificates for privycs.com.
**Fix:** Remove from Git history (`git filter-branch`), regenerate ACME account, add to `.gitignore`.

### C4. WebSocket Origin Validation Disabled
**Severity:** CRITICAL
**Files:** `cmd/gateway/gateway_core_utils.go:34`, `cmd/gateway/agent_updates_api.go:157`, `cmd/gateway/crowdsec_deploy_handler.go:178`
**Issue:** `CheckOrigin` always returns `true` on all 3 WebSocket upgraders.
```go
func checkOrigin(r *http.Request) bool { return true }
```
**Impact:** Any malicious website can establish WebSocket connections, enabling CSRF attacks on agent management.
**Fix:** Validate origin against configured `cors_origins` whitelist.

### C5. TLS Verification Disabled in Connect Client
**Severity:** CRITICAL
**Files:** `cmd/privycs-connect/enroll.go:85`, `cmd/privycs-connect/update.go:176`, `cmd/privycs-connect/config.go:86`
**Issue:** All HTTPS connections use `InsecureSkipVerify: true`.
**Impact:** Man-in-the-middle attacks during enrollment, update, and API calls. Binary updates can be intercepted and modified.
**Fix:** Use system CA store by default. Add `--insecure` flag for self-signed cert environments only.

### C6. Binary Update Without Cryptographic Verification
**Severity:** CRITICAL
**File:** `cmd/privycs-connect/update.go:136-143`
**Issue:** Update command only checks file size (>1MB), no signature or checksum verification against the actual connect binary.
**Impact:** Attacker (via MITM due to C5) can serve malicious binary that passes the size check.
**Fix:** Gateway must serve connect-binary-specific checksum. Client must verify SHA-256 match.

---

## High Severity Findings

### H1. JWT Tokens Stored in localStorage
**Severity:** HIGH
**Files:** `frontend/src/stores/auth.ts:236-238`, `frontend/src/config/api.js:200`
**Issue:** JWT access token and refresh token stored in `localStorage`.
**Impact:** Any XSS vulnerability allows token theft via `localStorage.getItem('auth-token')`.
**Fix:** Move to httpOnly, Secure, SameSite=Strict cookies.

### H2. Open Redirect After Login
**Severity:** HIGH
**Files:** `frontend/src/stores/auth.ts:219-227`, `frontend/src/views/auth/LoginView.vue:559-562`
**Issue:** Redirect URL validated only for protocol (`http://` or `https://`), not domain.
```javascript
if (redirect.startsWith('http://') || redirect.startsWith('https://')) {
  window.location.replace(redirect)
}
```
**Impact:** Attacker can redirect users to phishing sites after login: `https://privycs.com/login?redirect=https://evil.com`
**Fix:** Validate redirect against `window.location.origin` or use relative URLs only.

### H3. SQL Injection via Dynamic Table/Field Names
**Severity:** HIGH
**Files:** `cmd/gateway/maintenance_helpers.go:25,58,268`, `cmd/gateway/threat_intel_service.go:662`
**Issue:** Table names and field names dynamically inserted into SQL via `fmt.Sprintf`.
**Impact:** If table/field names originate from user input, SQL injection is possible.
**Fix:** Whitelist allowed table/field names before interpolation.

### H4. CORS Wildcard on Taxonomy API
**Severity:** HIGH
**File:** `cmd/gateway/taxonomy_api_handlers.go:82-314`
**Issue:** Multiple endpoints set `Access-Control-Allow-Origin: *`.
**Impact:** Any website can make requests to these endpoints.
**Fix:** Use configured CORS origins instead of wildcard.

### H5. Database SSL/TLS Disabled
**Severity:** HIGH
**Files:** `config/privycs.json:23`, `cmd/gateway/config/privycs.json:12`
**Issue:** `ssl_mode: disable` on all database connections.
**Impact:** Database credentials and queries transmitted in plaintext.
**Fix:** Set `ssl_mode: require` or `verify-full`.

### H6. Gateway TLS Disabled on Port 8090
**Severity:** HIGH
**File:** `config/privycs.json:44-46`
**Issue:** `tls_enabled: false` on the gateway HTTP server.
**Impact:** All API traffic including tokens unencrypted between nginx and gateway.
**Fix:** Enable TLS on gateway port or ensure nginx proxy uses localhost-only binding.

### H7. JWT Secret in Git-Tracked Config
**Severity:** HIGH
**File:** `config/privycs.json:75`
**Issue:** JWT signing secret committed to Git in plaintext.
**Impact:** Anyone with repo access can forge valid JWT tokens.
**Fix:** Move to environment variable, rotate secret.

### H8. SMTP Password Stored in Plaintext
**Severity:** HIGH
**File:** `cmd/gateway/smtp_config.go:373-377`
**Issue:** SMTP credentials stored without encryption (marked TODO).
**Impact:** Email account compromise if database is accessed.
**Fix:** Encrypt SMTP passwords at rest using master key.

### H9. npm Dependency Vulnerabilities
**Severity:** HIGH
**File:** `frontend/package.json`
**Issue:** Known CVEs in axios (CVE-2024-33237), dompurify (CVE-2023-24626), flatted, minimatch.
**Impact:** Prototype pollution, XSS bypass, ReDoS.
**Fix:** Run `npm audit fix`, update vulnerable packages.

### H10. Missing Content Security Policy
**Severity:** HIGH
**File:** `frontend/index.html`
**Issue:** No CSP meta tag. Inline scripts without nonces. `unsafe-inline` and `unsafe-eval` in nginx CSP.
**Impact:** XSS attacks not mitigated by browser policy.
**Fix:** Implement strict CSP with nonces for inline scripts.

### H11. TOTP Uses SHA-1 Algorithm
**Severity:** HIGH
**File:** `cmd/gateway/totp_service.go`
**Issue:** `Algorithm: otp.AlgorithmSHA1` instead of SHA-256.
**Impact:** SHA-1 is cryptographically weakened. New TOTP secrets should use SHA-256.
**Fix:** Use `otp.AlgorithmSHA256` for new TOTP enrollments.

### H12. TURN Credentials Use HMAC-SHA1
**Severity:** HIGH
**File:** `cmd/gateway/nat_traversal_credential_service.go`
**Issue:** TURN credential generation uses `hmac.New(sha1.New, ...)`.
**Impact:** SHA-1 is cryptographically broken for collision resistance.
**Fix:** Migrate to HMAC-SHA256 (note: RFC 5766 specifies SHA-1, verify TURN server compatibility).

### H13. IPSec EAP Passwords Stored in Plaintext
**Severity:** HIGH
**File:** `cmd/gateway/ipsec_interfaces_api.go`
**Issue:** EAP-MSCHAPv2 passwords stored without encryption (marked TODO).
**Impact:** Password exposure if database is accessed.
**Fix:** Encrypt at rest, decrypt only for NTLM hash computation.

---

## Medium Severity Findings

### M1. XSS via v-html in DocumentationView
**File:** `frontend/src/views/DocumentationView.vue:135`
**Issue:** `v-html` renders user-provided markdown content. DOMPurify used but has known CVE.
**Fix:** Update DOMPurify, consider using a Vue-safe markdown renderer.

### M2. CSRF Protection Implicit Only
**File:** `frontend/src/config/api.js`
**Issue:** No explicit CSRF tokens sent with state-changing requests.
**Fix:** Implement CSRF token header or rely on SameSite=Strict cookies.

### M3. Command Injection via Bash Shell Expansion
**Files:** `cmd/agent/websocket_agent_backup.go:101`, `cmd/agent/websocket_agent_openvpn.go:776`
**Issue:** Pattern variables and file paths passed to `bash -c` without strict validation.
**Fix:** Use Go stdlib (glob.Glob, os.WriteFile) instead of shell commands.

### M4. API Keys Potentially Logged
**File:** `cmd/gateway/threat_intel_service.go:216+`
**Issue:** API keys passed to external services; if request/response logging is enabled, keys are exposed.
**Fix:** Redact API keys in log output.

### M5. Password Hashing Errors Expose Implementation
**File:** `cmd/gateway/auth_service.go:124`
**Issue:** Error message `"failed to hash password"` reveals password handling mechanism.
**Fix:** Return generic error to client, log details server-side.

### M6. JWT Algorithm Not Explicitly Validated
**File:** `cmd/gateway/auth_service.go:387`
**Issue:** Token validation checks for unexpected signing method but doesn't enforce expected method.
**Fix:** Verify `token.Method == jwt.SigningMethodHS256`.

### M7. Path Traversal Risk in OpenVPN Client Names
**File:** `cmd/agent/websocket_agent_openvpn_client.go:614-634`
**Issue:** Client name used directly in `filepath.Join` for certificate paths.
**Fix:** Validate client name against strict pattern (alphanumeric + hyphens only).

### M8. CORS Allows HTTP Origins
**File:** `config/privycs.json:36-42`
**Issue:** `http://localhost:3000` and `http://10.100.10.150:3000` in CORS origins.
**Fix:** Remove HTTP origins in production, keep only HTTPS.

### M9. Sensitive Data in Frontend Component State
**File:** `frontend/src/components/peers/ClientConfigDownloadModal.vue:366-372`
**Issue:** Private keys and preshared keys stored in Vue reactive state, visible in DevTools.
**Fix:** Clear sensitive data from state after use.

### M10. Service Unit File Path Injection
**File:** `cmd/privycs-connect/service.go:35-36`
**Issue:** `confPath` interpolated into systemd ExecStart without validation.
**Fix:** Validate confPath against strict pattern before interpolation.

### M11. CSP Too Permissive in nginx
**File:** `config/nginx/privycs.conf:63`
**Issue:** `'unsafe-inline'` and `'unsafe-eval'` in script-src.
**Fix:** Use nonces or hashes for inline scripts, remove unsafe-eval.

### M12. Database Password in systemd Environment
**File:** `config/systemd/privycs-gateway.service:21`
**Issue:** Database URL with plaintext password in systemd environment. Readable via `systemctl show`.
**Fix:** Use `EnvironmentFile` with restricted permissions instead.

### M13. Frontend Rate Limiting Insufficient for Auth
**File:** `config/privycs.json:78`
**Issue:** 100 requests/minute globally. Auth endpoints should have stricter limit.
**Fix:** Implement per-endpoint rate limiting (10-20 req/min for auth).

---

## Low Severity Findings

### L1. Client-Side Input Validation Weak
**File:** `frontend/src/views/auth/LoginView.vue:485-498`
**Issue:** Minimum password length 6 chars, email validation only checks for `@`.

### L2. WebSocket No Explicit Authentication
**File:** `frontend/src/composables/useWebSocket.js:29-31`
**Issue:** Browser WebSocket relies on cookie-based auth, no explicit token validation.

### L3. Missing Subresource Integrity
**Issue:** Frontend assets loaded without SRI hashes.

### L4. No Certificate Pinning in Mobile Profiles
**Issue:** iOS/Android profiles accept any CA-signed certificate.

### L5. Missing WebSocket Rate Limiting
**Issue:** Agent WebSocket `/ws/agent` has no explicit rate limiting.

### L6. Incomplete CRL Implementation
**File:** `cmd/gateway/ipsec_pki_api.go:399`
**Issue:** TODO comment for actual CRL generation.

### L7. Binary Update Temp File Permissions
**File:** `cmd/privycs-connect/update.go`
**Issue:** Temp file created with 0755 (world-executable) instead of 0700.

---

## Positive Security Findings

| Area | Status | Details |
|------|--------|---------|
| SQL Parameterization | Good | Most queries use `$1, $2` placeholders correctly |
| Path Validation | Good | `security.ValidatePath()` used in file operations |
| TLS for External | Good | TLS 1.2+ enforced for SMTP, strong ciphers |
| Auth Middleware | Good | Bearer token validation, RBAC, MFA verification |
| Command Execution | Good | `execCommand()` wrapper with argument separation |
| Synchronization | Good | Proper `sync.Mutex`/`sync.RWMutex` throughout |
| DNS Security | Good | Port 53 firewall protection, resolver discovery blocking |
| Password Hashing | Good | bcrypt with proper cost factor |
| Session Management | Good | Activity tracking, timeout enforcement |

---

## Remediation Priority

### Immediate (Before Next Release)
1. Rotate all exposed credentials (DB password, JWT secret, ACME keys)
2. Move secrets to environment variables, remove from Git
3. Fix WebSocket origin validation (3 locations)
4. Fix open redirect validation

### Short Term (This Sprint)
5. Enable database SSL/TLS
6. Move JWT tokens to httpOnly cookies
7. Update vulnerable npm packages
8. Implement proper CSP headers
9. Fix connect client TLS verification (add `--insecure` flag)
10. Implement connect binary checksum verification

### Medium Term (Next Sprint)
11. Implement CSRF tokens
12. Encrypt SMTP and EAP passwords at rest
13. Migrate TOTP to SHA-256
14. Remove HTTP origins from CORS
15. Add per-endpoint rate limiting for auth

### Long Term (Backlog)
16. Implement certificate pinning for mobile profiles
17. Add WebSocket rate limiting
18. Implement CRL generation
19. Add SRI for frontend assets
20. Implement binary code signing for updates

---

## Compliance Impact

| Standard | Risk Level | Key Issues |
|----------|-----------|------------|
| **GDPR** | CRITICAL | Tokens in localStorage, credentials in Git |
| **SOC 2 Type II** | HIGH | Inadequate encryption, missing access controls |
| **ISO 27001** | HIGH | Secret management failures, missing CSP |
| **OWASP Top 10** | HIGH | A01 Broken Access Control, A02 Cryptographic Failures, A03 Injection, A07 XSS |

---

## Statistics

| Severity | Count |
|----------|-------|
| Critical | 6 |
| High | 13 |
| Medium | 13 |
| Low | 7 |
| **Total** | **39** |

**Components Analyzed:** Gateway (180+ Go files), Agent (80+ Go files), Frontend (351 Vue/TS/JS files), Connect Client (13 Go files), Infrastructure (nginx, systemd, config)
