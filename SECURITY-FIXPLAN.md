# Security Fix Plan

Based on SECURITY.md audit (March 21, 2026). 39 findings, prioritized by risk and implementation effort.

---

## Phase 1: Credential Rotation + Secret Management (Day 1)

**Goal:** Remove all secrets from Git, rotate compromised credentials.

### F1.1 Remove secrets from Git history
- [ ] Add to `.gitignore`: `config/privycs.json`, `scripts/ssl/certbot/config/accounts/`, `*.backup`, `token.txt`
- [ ] Create `config/privycs.json.example` with placeholder values
- [ ] Remove ACME account private keys from repo
- Fixes: **C2, C3, H7**
- Effort: 30 min
- Risk if skipped: Anyone with repo access has DB + JWT + ACME credentials

### F1.2 Environment variable based secrets
- [ ] Gateway reads `PRIVYCS_DB_PASSWORD`, `PRIVYCS_JWT_SECRET`, `PRIVYCS_MASTER_KEY` from environment
- [ ] Fallback to config file only if env not set (development mode warning)
- [ ] Update `config.go` to prefer env vars over JSON config
- [ ] Update systemd service to use `EnvironmentFile=/etc/privycs/secrets.env` (chmod 0600)
- Fixes: **C1, C2, H7, H8, M12**
- Effort: 2 hours
- Files: `cmd/gateway/config.go`, `cmd/gateway/gateway_core_constructor.go`, `config/systemd/privycs-gateway.service`

### F1.3 Rotate all credentials
- [ ] Generate new DB password, update PostgreSQL + secrets.env
- [ ] Generate new JWT secret (64 bytes crypto/rand), update secrets.env
- [ ] Generate new master encryption key, re-encrypt all agent keys
- [ ] Regenerate ACME account (`certbot register --agree-tos`)
- [ ] Rotate SMTP password if used
- Fixes: **C1, C2, C3, H7, H8**
- Effort: 1 hour

---

## Phase 2: WebSocket + CORS Security (Day 1-2)

**Goal:** Close CSRF and origin-bypass attack vectors.

### F2.1 WebSocket origin validation
- [ ] `gateway_core_utils.go:34`: Implement `checkOrigin()` that validates against `config.CORSOrigins`
- [ ] `agent_updates_api.go:157`: Use shared `checkOrigin()` function
- [ ] `crowdsec_deploy_handler.go:178`: Use shared `checkOrigin()` function
- [ ] `suricata_api_query_handlers.go`: Check for same pattern
- Fixes: **C4**
- Effort: 1 hour
- Files: `cmd/gateway/gateway_core_utils.go`, `cmd/gateway/agent_updates_api.go`, `cmd/gateway/crowdsec_deploy_handler.go`

### F2.2 CORS wildcard removal
- [ ] `taxonomy_api_handlers.go`: Replace `Access-Control-Allow-Origin: *` with configured origins
- [ ] Remove HTTP origins from `cors_origins` in production config
- Fixes: **H4, M8**
- Effort: 30 min

---

## Phase 3: TLS Hardening (Day 2)

**Goal:** Encrypt all communication channels.

### F3.1 Database SSL
- [ ] Change `ssl_mode` from `disable` to `require` in config
- [ ] Generate PostgreSQL server certificate if not present
- [ ] Test all DB connections with SSL enabled
- Fixes: **H5**
- Effort: 1 hour

### F3.2 Gateway TLS
- [ ] Set `tls_enabled: true` on gateway port 8090
- [ ] Or bind gateway to `127.0.0.1:8090` only (nginx proxy handles TLS)
- [ ] Verify nginx -> gateway connection is localhost-only
- Fixes: **H6**
- Effort: 30 min

### F3.3 Connect client TLS verification
- [ ] Default: use system CA store (`InsecureSkipVerify: false`)
- [ ] Add `--insecure` flag for self-signed cert environments
- [ ] Add `--ca-cert <path>` flag for custom CA
- [ ] Update `enroll.go`, `update.go`, `config.go`
- Fixes: **C5**
- Effort: 2 hours
- Files: `cmd/privycs-connect/enroll.go`, `cmd/privycs-connect/update.go`, `cmd/privycs-connect/config.go`

---

## Phase 4: Binary Update Security (Day 2-3)

**Goal:** Cryptographic verification of binary updates.

### F4.1 Connect binary checksum endpoint
- [ ] Gateway: Add `/api/v1/connect/version-check` that returns connect-specific version + SHA-256
- [ ] Compute checksum from `bin/connect-releases/privycs-connect-{os}-{arch}` on demand
- [ ] Client: Verify downloaded binary checksum against server-provided value
- Fixes: **C6**
- Effort: 3 hours
- Files: `cmd/gateway/connect_install_api.go`, `cmd/privycs-connect/update.go`

### F4.2 Update temp file permissions
- [ ] Change `os.OpenFile(tmpPath, ..., 0755)` to `0700`
- [ ] Set final permissions after checksum verification
- Fixes: **L7**
- Effort: 10 min

---

## Phase 5: Frontend Authentication Security (Day 3-4)

**Goal:** Move tokens to secure cookies, fix redirects.

### F5.1 httpOnly cookie authentication
- [ ] Gateway: Set JWT as `httpOnly`, `Secure`, `SameSite=Strict` cookie on login
- [ ] Gateway: Read JWT from cookie in auth middleware (fallback to Bearer header for API clients)
- [ ] Frontend: Remove `localStorage.setItem('auth-token', ...)` completely
- [ ] Frontend: `apiRequest()` no longer sends Bearer header (cookie sent automatically)
- [ ] Handle refresh token via cookie (separate httpOnly cookie)
- Fixes: **H1**
- Effort: 8 hours (largest change)
- Files: `cmd/gateway/auth_endpoints.go`, `cmd/gateway/auth_middleware.go`, `frontend/src/stores/auth.ts`, `frontend/src/config/api.js`

### F5.2 Open redirect fix
- [ ] `auth.ts`: Validate redirect URL against `window.location.origin`
- [ ] `LoginView.vue`: Only allow relative URLs (starting with `/`)
- [ ] `OAuthCallbackView.vue`: Same validation
- [ ] Reject any redirect containing `://` that doesn't match current origin
- Fixes: **H2**
- Effort: 1 hour
- Files: `frontend/src/stores/auth.ts`, `frontend/src/views/auth/LoginView.vue`, `frontend/src/views/auth/OAuthCallbackView.vue`

### F5.3 Sensitive data cleanup
- [ ] `ClientConfigDownloadModal.vue`: Clear `importPrivateKey` and `importPresharedKey` after use
- [ ] Add `onBeforeUnmount` hook to wipe sensitive refs
- Fixes: **M9**
- Effort: 30 min

---

## Phase 6: Content Security Policy (Day 4)

**Goal:** Mitigate XSS impact with browser-enforced policy.

### F6.1 CSP implementation
- [ ] Remove `unsafe-inline` and `unsafe-eval` from nginx CSP
- [ ] Add nonce generation in gateway for inline scripts
- [ ] Frontend `index.html`: Add nonce to inline script blocks
- [ ] Or: Move inline scripts to external files (eliminates nonce need)
- Fixes: **H10, M11**
- Effort: 4 hours

### F6.2 XSS mitigation
- [ ] Update DOMPurify to latest version
- [ ] `DocumentationView.vue`: Review v-html usage, consider vue-markdown component
- [ ] `ClientConfigDownloadModal.vue`: Replace v-html with template interpolation
- Fixes: **M1**
- Effort: 2 hours

### F6.3 CSRF tokens
- [ ] Gateway: Generate CSRF token per session, send via response header
- [ ] Frontend: Include `X-CSRF-Token` header in all POST/PUT/DELETE requests
- [ ] Gateway middleware: Validate CSRF token on state-changing requests
- Fixes: **M2**
- Effort: 4 hours

---

## Phase 7: Dependency Updates (Day 4-5)

**Goal:** Fix known CVEs in npm packages.

### F7.1 npm audit fix
- [ ] `npm audit fix` in frontend/
- [ ] Manual update: axios, dompurify, flatted, minimatch
- [ ] Verify no breaking changes after updates
- [ ] Run full frontend build + test
- Fixes: **H9**
- Effort: 2 hours

---

## Phase 8: Cryptographic Improvements (Day 5)

**Goal:** Replace weak algorithms.

### F8.1 TOTP SHA-256
- [ ] New TOTP enrollments: `Algorithm: otp.AlgorithmSHA256`
- [ ] Existing SHA-1 secrets continue to work (backward compatible)
- [ ] Migration path: re-enroll TOTP on next MFA setup
- Fixes: **H11**
- Effort: 30 min
- File: `cmd/gateway/totp_service.go`

### F8.2 TURN HMAC-SHA256
- [ ] Check TURN server compatibility with HMAC-SHA256
- [ ] If compatible: switch `hmac.New(sha1.New, ...)` to `hmac.New(sha256.New, ...)`
- [ ] If not: document SHA-1 usage as RFC 5766 requirement
- Fixes: **H12**
- Effort: 1 hour
- File: `cmd/gateway/nat_traversal_credential_service.go`

### F8.3 EAP password encryption
- [ ] Encrypt EAP passwords at rest using master key (AES-256-GCM)
- [ ] Decrypt only when generating NTLM hash for strongSwan
- [ ] Same pattern as existing WireGuard key encryption
- Fixes: **H13**
- Effort: 2 hours

---

## Phase 9: Input Validation + Injection Prevention (Day 5-6)

**Goal:** Close remaining injection vectors.

### F9.1 SQL injection prevention
- [ ] `maintenance_helpers.go`: Whitelist allowed table names against hardcoded list
- [ ] `threat_intel_service.go`: Whitelist allowed field names for UPDATE
- [ ] `ipsec_connections_api.go`: Same pattern
- Fixes: **H3**
- Effort: 2 hours

### F9.2 Command injection prevention
- [ ] `websocket_agent_backup.go:101`: Replace `bash -c "ls -1 pattern"` with `filepath.Glob()`
- [ ] `websocket_agent_openvpn.go`: Replace `bash -c "sudo tee"` with `writeFileWithSudo()`
- [ ] Review all `bash -c` usages in agent code
- Fixes: **M3**
- Effort: 3 hours

### F9.3 Path traversal prevention
- [ ] `websocket_agent_openvpn_client.go`: Validate client name `[a-zA-Z0-9_-]+` before filepath.Join
- [ ] `service.go`: Validate confPath against strict pattern before systemd unit
- Fixes: **M7, M10**
- Effort: 1 hour

### F9.4 JWT algorithm enforcement
- [ ] `auth_service.go:387`: Check `token.Method == jwt.SigningMethodHS256` explicitly
- Fixes: **M6**
- Effort: 15 min

### F9.5 Error message sanitization
- [ ] `auth_service.go:124`: Change to generic error `"authentication failed"`
- [ ] Review all error responses for information leakage
- Fixes: **M5**
- Effort: 30 min

### F9.6 API key redaction
- [ ] Add log wrapper that redacts strings matching API key patterns
- [ ] Or: never log request/response bodies for threat intel endpoints
- Fixes: **M4**
- Effort: 1 hour

---

## Phase 10: Rate Limiting + Monitoring (Day 6)

**Goal:** Protect against brute force and flooding.

### F10.1 Per-endpoint rate limiting
- [ ] Auth endpoints (login, register, refresh): 10 req/min per IP
- [ ] MFA verification: 5 req/min per IP
- [ ] General API: keep 100 req/min
- Fixes: **M13**
- Effort: 2 hours
- File: `cmd/gateway/auth_middleware.go`

### F10.2 WebSocket rate limiting
- [ ] Add message rate limiting per agent connection
- [ ] Drop messages exceeding threshold (log warning)
- Fixes: **L5**
- Effort: 1 hour

---

## Phase 11: Low Priority Improvements (Backlog)

### F11.1 Client-side validation
- [ ] Implement proper email validation (RFC 5322)
- [ ] Enforce minimum password length 8+ chars
- Fixes: **L1**

### F11.2 WebSocket explicit auth
- [ ] Send auth token as first WebSocket message (browser client)
- Fixes: **L2**

### F11.3 Subresource Integrity
- [ ] Add SRI hashes to CDN-loaded resources
- Fixes: **L3**

### F11.4 Certificate pinning
- [ ] Add certificate pinning to iOS/Android mobile profiles
- Fixes: **L4**

### F11.5 CRL implementation
- [ ] Implement actual CRL generation for IPSec PKI
- Fixes: **L6**

---

## Timeline Summary

| Phase | Days | Findings Fixed | Effort |
|-------|------|---------------|--------|
| 1. Secrets | Day 1 | C1, C2, C3, H7, H8, M12 | 4h |
| 2. WebSocket/CORS | Day 1-2 | C4, H4, M8 | 2h |
| 3. TLS | Day 2 | C5, H5, H6 | 4h |
| 4. Binary Update | Day 2-3 | C6, L7 | 3h |
| 5. Frontend Auth | Day 3-4 | H1, H2, M9 | 10h |
| 6. CSP | Day 4 | H10, M1, M2, M11 | 10h |
| 7. Dependencies | Day 4-5 | H9 | 2h |
| 8. Crypto | Day 5 | H11, H12, H13 | 4h |
| 9. Injection | Day 5-6 | H3, M3, M4, M5, M6, M7, M10 | 8h |
| 10. Rate Limiting | Day 6 | M13, L5 | 3h |
| 11. Backlog | Later | L1-L6 | 5h |
| **Total** | **6 days** | **39 findings** | **~55h** |

---

## Verification

After each phase:
- [ ] `make gateway && make agent && make privycs-connect` compiles
- [ ] `./deploy-frontend.sh` succeeds
- [ ] System restart (`./privycs-stop.sh && ./privycs-start.sh`) works
- [ ] VPN connections functional (WireGuard, OpenVPN, IPSec)
- [ ] Frontend login + dashboard works
- [ ] Agent reconnects and reports metrics

After all phases:
- [ ] Re-run security audit to verify fixes
- [ ] Update SECURITY.md with fix status
- [ ] No credentials in Git history (`git log -p | grep -i password`)
