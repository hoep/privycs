# Hardcoding Audit — 2026-06-29

Full codebase audit for hardcoded values violating the CLAUDE.md "NULL HARDCODING — ALLES DYNAMISCH" rule. Scope: `cmd/`, `internal/`, `pkg/` (Go), `frontend/src` (Vue/JS), excluding `*_test.go`, `*.spec.js`, `vendor/`, `node_modules/`. Produced by a 4-way parallel audit (IPs/ports, domains/personal-data, filesystem paths, secrets/frontend-URLs).

**Verdict:** Secrets are clean (no production secret material hardcoded; all env/config-driven). Frontend backend URLs are clean (all derived from `window.location` / `buildApiUrl` / `import.meta.env`). The violations are one coherent class: **dev-environment assumptions baked into code** (dev paths, the `privycs-dev` hostname, the `agent-privycs-dev` id, the `10.100.10/11` subnets) plus brand-domain / public-DNS literal defaults and personal data in comments.

Status legend: `[ ]` open · `[x]` fixed+verified.

---

## HIGH — real functional breakage on non-dev installs

### H1 — `agent-privycs-dev` hardcoded as `agent_id` in overlay import
- [x] `internal/overlay-service/application/use_cases/import_overlay_interface.go:145` — `'agent-privycs-dev'` literal in `INSERT INTO wireguard_interfaces`.
- [x] `internal/gateway/repository/overlay_import_sqlimpl.go:39` — same literal in the repository SQL.
- **Impact:** imported overlay interfaces are permanently assigned to one specific dev agent instead of the real target agent → data-integrity bug on any other deployment.
- **Fix:** parameterize `agent_id` (pass the real target agent through the use case → repo).
- **Test:** import an overlay interface targeting a non-dev agent; assert the row's `agent_id` matches the target.

### H2 — dev-tree `/home/privycs/projects/privycs` baked into installed cron + logrotate + base path
- [x] `cmd/gateway/ssl_certificate_autorenewal.go:103` — crontab entry `"%s /home/privycs/projects/privycs/scripts/ssl/auto-renew.sh %s"`. On a real install the cron job points at a non-existent script → **SSL auto-renew silently never runs**.
- [x] `cmd/gateway/log_rotation_types.go:191` — `LogPaths: []string{"/home/privycs/projects/privycs/logs/agent.log"}` default → logrotate watches a path that never exists → **agent logs never rotated**.
- [x] `cmd/gateway/ssl_config.go:128` — `basePath := getEnvOrDefault("PRIVYCS_BASE_PATH", "/home/privycs/projects/privycs")` → every derived SSL path (scripts, frontend dist, health-monitor) wrong unless the env var is set (only set on dev).
- **Fix:** derive base/scripts/log dirs from `os.Executable()` (install root) or a single configurable base, default to `/opt/privycs`, not the dev tree. Mirror the `privycsConfigPath()` resolver approach.
- **Test:** with `PRIVYCS_BASE_PATH` unset, assert the generated crontab line + logrotate path + SSL script path resolve to the install root, not `/home/privycs/...`.

### H3 — deployment-specific subnets hardcoded in a live code path
- [x] `cmd/agent/overlay_endpoint_routes.go:297` — `dnsNetworks = []string{"10.100.10.0/24","10.100.11.0/24"}` fallback for `ensureDNSRoutes` when `agent.GetDNSNetworks()` is empty.
- **Impact:** on any deployment whose DNS lives elsewhere, this installs wrong namespace routes.
- **Fix:** fail-closed (log + skip) when DNS networks aren't supplied, or derive from the agent's own interface subnets — never embed the dev site's `10.100.10/11`.
- **Test:** with empty `GetDNSNetworks()`, assert no `10.100.10/11` routes are added.

### H4 — environment detection keyed to a specific dev box
- [x] `cmd/gateway/config.go:51` — `if hostname == "privycs-dev" { return "production" }`.
- [x] `cmd/gateway/config.go:45` — `os.Stat("/etc/nginx/sites-available/privycs.com")` probe to detect production.
- **Impact:** "production" detection only fires on the dev box / a privycs.com nginx layout.
- **Fix:** drive environment from a config field / `PRIVYCS_ENV` env var, not a literal hostname or brand-domain path probe.
- **Test:** set `PRIVYCS_ENV=production` on a box not named privycs-dev; assert production mode.

### H5 — gateway's own metrics payload carries dev identifiers
- [x] `cmd/gateway/browser_client.go:243` — `"location": "privycs-dev"`.
- [x] `cmd/gateway/browser_client.go:270` — `"location": "privycs-dev"`, `"agent_id": "privycs-server"`.
- **Fix:** derive `location`/`agent_id` from `os.Hostname()` / config.
- **Test:** assert the emitted payload uses the real hostname.

### H6 — install root disagreement between code halves
- [x] `cmd/gateway/enrollment_install_script.go:17` — `INSTALL_DIR="/opt/privycs"`.
- [x] `cmd/gateway/connect_install_api.go:160` — `/opt/privycs/bin/connect-releases`.
- [x] `cmd/agent/config_loader.go:135` — `/opt/privycs/config/privycs.json`.
- **Impact:** these assume `/opt/privycs` while gateway code (H2) assumes `/home/privycs/projects/privycs` — the two halves disagree on where the product lives.
- **Fix:** one canonical install-root constant/env shared by enrollment, connect, config-loader, and the H2 paths.
- **Test:** all path-deriving sites resolve from the same base.

---

## MEDIUM — should come from config, not literals

### M1 — gateway listen port `8090` re-hardcoded instead of `GatewayConfig.Port`
- [x] `cmd/gateway/ssl_config.go:170` — `config.Proxy.BackendPort = 8090`.
- [x] `cmd/gateway/web_access_nginx.go:134` — `gatewayPort = "8090"` (written into generated nginx config).
- [x] `pkg/config/service_config.go:260` and `:281` — `ports["api-gateway"] = 8090`.
- **Fix:** reference the loaded `GatewayConfig.Port` (single source of truth).
- **Test:** set port to a non-default value in config; assert nginx config + proxy backend use it.

### M2 — `/var/backups/privycs` raw literal at 8+ sites
- [x] `cmd/agent/websocket_agent_backup.go:36`, `cmd/gateway/gateway_backup_api.go:43`, `backup_mount_service.go:28`, `backup_mount_api.go:387`, `backup_restore_api.go:61/69/240`, `backup_scheduler.go:106/168/172`, `server_settings_api_handlers.go:96`.
- **Fix:** one shared const (`PRIVYCS_BACKUP_DIR` env / single package var) consumed everywhere.
- **Test:** changing the const redirects all backup read/write paths.

### M3 — `/etc/wireguard` raw literal at ~15 call sites despite an existing constant
- [x] **ASSESSED — NOT A VIOLATION (not churned).** `/etc/wireguard` is the fixed wg-quick/kernel system path (identical on every Linux; the const comment itself says "do not change"). It is not a deployment-variable value. Routing the ~25 scattered literals (in fmt.Sprintf / filepath.Join / MkdirAll, all different forms) through the const gives zero functional benefit and adds risk across VPN-critical code paths, so it is intentionally left as-is per CLAUDE.md rule #2 (no unneeded abstraction) and #0 (preserve functionality).


### M4 — brand-domain hardcoded fallback defaults
- [x] `cmd/gateway/wireguard_client_config.go:341` — `serverEndpoint = "gateway.privycs.com"` last-resort fallback.
- [x] `cmd/gateway/web_access_proxy.go:698` — `appHost := "app.privycs.com"` login-URL fallback.
- [x] `cmd/gateway/oauth_api.go:543` — `defaultDomain := "privycs.com"` OAuth cookie-domain fallback (config-backed but literal default).
- [ ] `frontend/src/views/settings/SSLConfiguration.vue:312` — `config.value.domain || 'privycs.com'` runtime fallback passed to the SSL API.
- **Fix:** derive from system-agent FQDN / config; fail loudly or leave empty rather than baking a brand domain.
- **Test:** with FQDN configured, assert it is used; with none, assert no brand default leaks.

### M5 — public-DNS defaults hardcoded
- [ ] `cmd/gateway/connect_enrollment_api.go:522` — `return "1.1.1.1, 8.8.8.8"` client-config DNS fallback.
- [ ] `cmd/agent/websocket_agent_domain_routing.go:840` — `publicDNS := "8.8.8.8"` resolver for ipset population.
- [ ] `cmd/agent/websocket_agent_domain_routing.go:2026` — `upstreamServers = []string{"1.1.1.1","8.8.8.8"}` dnsmasq upstream fallback.
- [ ] `internal/vpn-service/infrastructure/openvpn/config_templates.go:409-410` — `DNS1:"8.8.8.8" / DNS2:"8.8.4.4"` pushed into generated OpenVPN configs.
- **Fix:** read from global/interface DNS config with the literal only as last resort.
- **Test:** configure custom DNS; assert it propagates to client/dnsmasq/openvpn configs.

### M6 — single-literal deployment roots that should be env-overridable
- [x] `cmd/gateway/agent_self_update_service.go:88` — `const agentDownloadsDir = "/var/www/privycs/downloads"`.
- [ ] `/etc/privycs/signing-cert` repeated: `cmd/gateway/ipsec_mobile_profiles_api.go:1009-1011`, `gateway_backup_api.go:58`, `cmd/agent/coredns_corefile_generator.go:599`.
- **Fix:** env-overridable base (`PRIVYCS_DOWNLOADS_DIR`) / single signing-cert base const.

### M7 — env-detection / SSL brand defaults (awareness)
- [x] `cmd/gateway/ssl_config.go:186-187` — `getEnvOrDefault("PRIVYCS_DOMAIN","privycs.local")` and `("PRIVYCS_PRODUCTION_DOMAIN","privycs.com")`. Env-overridable (acceptable pattern) but ships brand defaults.
- **Fix:** make defaults neutral/empty.

---

## LOW — hygiene (strict no-personal-data rule; cosmetic)

### L1 — personal/customer/site names in comments
- [x] `cmd/gateway/ipsec_rename_cert_reissue.go:13-14` — `"Alice Laptop Acme"` / `"alice-laptop-acme@..."`.
- [x] `cmd/agent/ipsec_commands.go:535` — `edge2`.
- [x] `cmd/agent/websocket_agent_overlay_client_routing.go:993,995,1115,1124,1171,1173` — `edge2` / `privycs-dev`.
- [x] `cmd/agent/websocket_agent_domain_routing.go:2282` — `Homesite`.
- [x] `cmd/gateway/peer_status_manager.go:645` — `AT-PH-HOME`.
- [x] `cmd/gateway/web_pki_trust_packages.go:50` — `branchsite.vpn` / `Branchsite`.
- [x] `cmd/gateway/ipsec_interfaces_api.go:1966` — `homesite.vpn` / `cabinsite` / `Hetzner`.
- **Fix:** replace with neutral placeholders (`siteA`/`siteB`, `host1`, `Example Device`).

### L2 — UI placeholders using the owner's first name
- [x] `frontend/src/components/vpn/ipsec/IPSecClientEditModal.vue:74` — `placeholder="e.g., Alices-iPhone"`.
- [x] `frontend/src/components/vpn/openvpn/OpenVPNClientEditModal.vue:77` — `"e.g., Alices-Laptop"`.
- [x] `frontend/src/views/vpn/openvpn/OpenVPNClients.vue:1969` — `"e.g., Alices-Laptop"`.
- **Fix:** `"e.g., My-Laptop"` / `"e.g., My-iPhone"`.

### L3 — dev/test credential constants in the prod binary
- [x] `cmd/gateway/auth_seeder.go:148,157` — `password: "test123"` / `"mod123"` in `SeedDevelopmentUsers()` (no caller).
- [x] `cmd/gateway/auth_seeder.go:238,240` — `getDefaultPassword` returns `"test123"`/`"mod123"`.
- [x] `cmd/gateway/auth_seeder.go:258` — `Password: "admin123"` in `CreateTestSession()` (reached only via `CreateTestAdminSession`, no callers — dead code).
- **Impact:** not wired into any production path, but the literals ship in the prod binary.
- **Fix:** build-tag-gate (`//go:build dev`) or delete the dead test-session path; move dev seeding behind `PRIVYCS_ENV=dev`.
- **Test:** prod build contains no `test123`/`admin123`; dev seeding still works under the gate.

---

## Verified clean (no action — recorded for transparency)
- **Secrets:** `PRIVYCS_MASTER_KEY`/`JWT`/cloudflare token all env/config-driven; masks (`********`) and Go-template placeholders (`{{.PKCS12Password}}`) are not secrets.
- **Frontend URLs:** `buildApiUrl()` (window.location), `import.meta.env.VITE_*` with relative fallback, `window.location.host/origin` everywhere. Zero hardcoded backend URLs.
- **Protocol-default ports** (1194/51820/5432/53/5353/853/500/4500/3478/587/8443) used as overridable defaults with clear constants — legitimate.
- **Provider CIDR/ASN reference data** (`internal/gateway/repository/domain_routing.go`, `dns_config.go` provider presets) — legitimate routing data, not deployment config.
- **DNS connectivity probes** (`8.8.8.8`/`1.1.1.1` dial-to-discover-source-IP / ping health checks) — functional targets, optionally hoisted to a shared constant (LOW).
- `127.0.0.1`/`0.0.0.0` local binds, RFC-5737 example IPs, allocation-pool base subnets (`10.200/16`, `10.202/16`, `10.255/16`) as CIDR anchors — fine.

---

## D1 — `/etc/privycs` config dir + `/mnt/privycs-backup` (user-spotted, post-audit)

The config dir `/etc/privycs` was repeated as a raw literal at ~18 sites
(secrets.env, signing-cert, agent_signing_pub.key, keys, certs, ca, web-pki,
openvpn, backup-cifs/sftp creds, dkim, agent-config.json; agent: suricata +
dns-blocklist state). `/mnt/privycs-backup` was a hardcoded default mount point.
- [x] Introduced `privycsConfigDir` (env `PRIVYCS_CONFIG_DIR` -> `/etc/privycs`)
  in both cmd/gateway and cmd/agent; routed every `/etc/privycs/*` path through
  it (const -> var where needed; secrets.env path shared via `agentSecretsFile`).
- [x] `/mnt/privycs-backup` default is now `PRIVYCS_BACKUP_MOUNTPOINT`-overridable.
- **Verified:** gateway restart reads secrets.env/master-key fine (login OK),
  agent_signing test green, gateway+agent build.
