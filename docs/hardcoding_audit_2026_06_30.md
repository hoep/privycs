# Hardcoding Audit — 2026-06-30 (comprehensive re-sweep)

Second whole-project sweep for values violating CLAUDE.md "NULL HARDCODING — ALLES DYNAMISCH", run as a 4-way parallel audit (IPs/ports · domains/hostnames/PII · filesystem paths · secrets/frontend-URLs). Scope: `cmd/`, `internal/`, `pkg/` (Go), `frontend/src` (Vue/JS/TS), `scripts/`, `Makefile`, `install.sh`/`update.sh`/`uninstall.sh`. Excludes `*_test.go`, `*.spec.js`, `vendor/`, `node_modules/`, `frontend/dist`, generated proto, baseline SQL.

**Verdict:** Secrets/credentials/tokens are clean (Agent 4: zero violations — all env/config/DB-driven; the new release-banner code uses a `YOUR_DOWNLOAD_TOKEN` placeholder). Frontend backend URLs are clean (dynamic via `window.location` / runtime config). The remaining violations are one recurring class: **the prior audit (2026-06-29) fixed the representative of each pattern but siblings of the same class were missed** — the gateway's own metrics identity still carries `privycs-server`, a second modal repeats the `admin@privycs.com` payload bug, and geolocation paths bypass the `privycsBasePath()` resolver.

Status legend: `[ ]` open · `[x]` fixed.

---

## HIGH — functional / identity breakage on non-dev installs

### H1 — gateway metrics identity hardcoded `privycs-server` / `privycs-frontend-server`
- [ ] `cmd/gateway/server_metrics_api.go:38,62,103,163`
- [ ] `cmd/gateway/system_metrics_checker.go:174,191,192,320,321,327,328`
- [ ] `cmd/gateway/agent_metrics_history.go:88`
- [ ] `internal/gateway/repository/server_metrics_repository.go:102,208`
- **Impact:** the gateway labels its own system metrics with the literal `privycs-server` (and location `privycs-frontend-server`) instead of the real hostname / system-agent id. On any non-dev deployment, metrics/series collide under a wrong identity. Same class as the prior audit's H5 (`browser_client.go`, fixed via `gatewayIdentity()`), but these sibling files were missed.
- **Fix:** derive from `gatewayIdentity()` / `os.Hostname()` / `GetSystemAgentID()` (the helper added in H5).
- **Test:** assert emitted metric `serverID`/`location` equal the real hostname, not `privycs-server`.

### H2 — geolocation DB paths hardcoded to `/opt/privycs/data/geolocation`
- [ ] `cmd/gateway/geolocation_api.go:46-51` — `geolocationDBPath`, `asnDBPath`, `geolocationDir`, `versionFile`, `asnVersionFile` (~25 call sites depend on them).
- **Impact:** GeoLite2 DB download/lookup/update break on any install whose base isn't `/opt/privycs`. A resolver (`privycsBasePath()`) already exists and is used elsewhere.
- **Fix:** derive from `privycsBasePath()` (e.g. `filepath.Join(privycsBasePath(), "data", "geolocation")`), env-overridable.
- **Test:** with `PRIVYCS_BASE_PATH` set, assert the DB paths resolve under it.

### H3 — dev subnet `10.100.10.*` baked into frontend gateway-URL logic
- [ ] `frontend/src/config/api.js:44` — `hostname.startsWith('10.100.10.')` branch in URL decisioning.
- **Impact:** deployment-specific dev subnet drives the API/gateway URL choice; wrong on any other private range.
- **Fix:** drive off runtime config / relative paths, not a literal subnet.

### H4 — `admin@privycs.com` hardcoded in a settings modal payload
- [ ] `frontend/src/components/settings/RetentionConfigModal.vue:267,282` — literal `admin@privycs.com` sent as the acting user.
- **Impact:** identical bug class to the just-fixed `AggregationModal` (`triggered_by_user`); the action is attributed to a fixed brand email instead of the logged-in user.
- **Fix:** use `authStore.user?.email` (same fix as AggregationModal).

---

## MEDIUM — should come from config, not literals

### M1 — brand-domain fallback defaults (`app./gateway.privycs.com`)
- [ ] `cmd/gateway/oauth_api.go:575` — `"https://app.privycs.com"` fallback.
- [ ] `cmd/gateway/tv_device_enrollment_api.go:45` — `"https://app.privycs.com"` fallback.
- [ ] `cmd/gateway/oauth_service.go:18` — `"https://app.privycs.com"` fallback (comment says it should be config).
- [ ] `cmd/gateway/gateway_core_constructor.go:85` — CORS origins `["https://app.privycs.com","https://gateway.privycs.com"]` fallback.
- **Fix:** derive from system-agent FQDN / config (mirror the prior M4 fix in `wireguard_client_config.go`/`web_access_proxy.go`); fail empty rather than baking a brand domain.

### M2 — agent OpenVPN paths bypass `privycsConfigDir`
- [ ] `cmd/agent/infrastructure/vpn/agent_vpn_manager.go:40` — `NewServerManager("/etc/privycs/openvpn","/etc/privycs/ca","/var/log/openvpn")`.
- **Fix:** use `privycsConfigDir` (already env-overridable; other agent files use it).

### M3 — embedded enrollment script hardcodes `CONFIG_DIR`
- [ ] `cmd/gateway/enrollment_install_script.go:18` — `CONFIG_DIR="/etc/privycs"` while the same script honours `PRIVYCS_HOME` for the install root.
- **Fix:** `CONFIG_DIR="${PRIVYCS_CONFIG_DIR:-/etc/privycs}"`.

### M4 — Easy-RSA template email
- [ ] `internal/vpn-service/infrastructure/openvpn/config_templates.go:456` — `admin@privycs.local` baked into the cert template.
- **Fix:** parameterize from config (cert contact / system domain).

### M5 — seeded default account emails carry the brand domain
- [ ] `cmd/gateway/auth_seeder.go:40,48` — `admin@privycs.com` / `system@privycs.com` as the default seeded identities.
- **Note:** these are internal default accounts (passwords are already random per the prior L3 fix). Lower urgency, but the brand domain is baked; consider a configurable default domain.

---

## LOW — hygiene

### L1 — personal data in comments (Alice's devices)
- [ ] `cmd/gateway/openvpn_clients_api.go:560` — `Alice-MacBook-Shielded`.
- [ ] `cmd/agent/ipsec_metrics_collector.go:90` — `alice-iphone-shielded@privycs.com`.
- [ ] `cmd/agent/ipsec_sa_monitor.go:352` — `alice-iphone-shielded@privycs.com`.
- [ ] `cmd/agent/websocket_agent_openvpn_client.go:466` — `Alice-MacBook-Shielded`.
- [ ] `cmd/agent/ipsec_overlay_client_routing.go:144-145` — `Alice-Android-Shielded`.
- **Fix:** neutralize to generic placeholders (e.g. `client-device`), as done for the prior L1 set.

### L2 — gateway port literal `8090` in generated nginx + WebAuthn fallback
- [ ] `cmd/gateway/web_pki_nginx.go:292,306` — `proxy_pass http://localhost:8090` (host is correct same-box; the port should reference `defaultGatewayPort`, mirroring the prior M1 fix in `web_access_nginx.go`).
- [ ] `cmd/gateway/auth_integration.go:227` — `rpOrigin := "http://localhost:8090"` fallback (config-overridden; marginal — only fires when config is absent).
- **Note:** reconciled between Agent 1 (flagged) and Agent 4 (acceptable): the `localhost` host is correct for the co-located gateway; only the literal port `8090` is a minor consistency gap. `cmd/agent/main.go:137` localhost fallback is acceptable (agent is co-located with its gateway).

### L3 — brand-domain examples in comments
- [ ] `cmd/gateway/auth_middleware.go:282`, `cmd/gateway/websocket_auth_handler.go:96`, `cmd/gateway/peer_clone_move_ipsec_pki.go:54-100` — `app.privycs.com` / `agent-privycs-dev` / `vpn1.example.com` / `vpn2.example.com` in doc comments only.

---

## Verified clean (no action)

- **Secrets / credentials / tokens / crypto keys** — none hardcoded in shipping code; JWT secret, DB password, all third-party API keys (Cloudflare, AbuseIPDB, GreyNoise, OTX) read from env/config/DB; seeded admin/system passwords are cryptographically random.
- **Frontend backend URLs** — dynamic via `window.location` / runtime `privycs.json`; `api.js:62` explicitly forbids hardcoded fallbacks.
- **This session's new code** — `cmd/gateway/release_update_checker.go` reads `release.json` via the env-overridable `agentDownloadsDir`; `UpdateBanner.vue` shows `YOUR_DOWNLOAD_TOKEN` (placeholder); `scripts/gen_release_manifest.sh` and the install.sh SSL-seed (`$CF_API_TOKEN`) carry no literals.
- **Resolvers confirmed in place** — `privycsConfigDir`, `privycsBasePath()`, `agentDownloadsDir`, `gatewayBackupDir` (gateway); `privycsConfigDir` (agent).
- **Acceptable dev-tree fallbacks** — `gateway_log_rotation_api.go:202`, `gateway_backup_api.go:397` only fire when `os.Executable()`/`os.Getwd()` fail; production derives from the binary path.
- **ACCEPTABLE-STANDARD (intentionally not churned, per CLAUDE.md #2)** — `/etc/wireguard`, `/etc/letsencrypt`, `/etc/nginx/*`, `/etc/systemd/system/*`, `/etc/coredns/*`, `/proc`, `/sys`; RFC 1918 ranges and loopback `127.0.0.1`; ports 53 (DNS), 853 (DoT), 5353 (CoreDNS alt), 5432 (PostgreSQL), 9153 (CoreDNS Prometheus); `defaultGatewayPort=8090` as the single-source-of-truth constant.

---

## Totals

| Severity | Count | Theme |
|---|---|---|
| HIGH | 4 | metrics identity (`privycs-server`), geolocation paths, dev subnet, modal user email |
| MEDIUM | 5 | brand-domain fallbacks, agent OpenVPN paths, embedded CONFIG_DIR, Easy-RSA email, seeded emails |
| LOW | 3 groups | PII in comments, port literal / WebAuthn fallback, comment examples |

Net: the secrets/URL surface is clean; the open items are predominantly **siblings of already-fixed patterns** plus the geolocation-path resolver gap.
