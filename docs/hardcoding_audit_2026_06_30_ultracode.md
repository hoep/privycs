# Hardcoding Audit — 2026-06-30 (Ultracode multi-agent sweep)

Comprehensive whole-project sweep run as a 105-agent workflow: 25 finders (6 areas × 5 categories) → adversarial per-finding verification → dedupe + rank. **99 raw → 94 unique → 31 confirmed real** (3 HIGH, 27 MEDIUM, 1 LOW). The adversarial verify pass rejected the false positives the prior single-pass audits would have over-reported (vendor download endpoint, test-fixture agent filters, fixed agent ports, cosmetic `.local` cert email, read-only sample queries).

**Headline:** the prior audits never covered `scripts/ssl/*` and `scripts/init-db.sql` — and that is where the real cluster lives: a whole family of SSL helper scripts hardcode the dev-tree (`/home/privycs/projects/privycs/...`) and the brand domain/email as certbot defaults, and the (orphaned) DB-init script ships default service passwords.

Status legend: `[ ]` open · `[x]` fixed.

---

## HIGH — real breakage / persisted credential on other installs

### UH1 — brand domain baked into a persisted cert-renewal config artifact
- [ ] `scripts/ssl/install-systemd-services.sh:236` — `PRIVYCS_DOMAIN=privycs.com` written into the env-file the renewal service reads. On any other install certbot renews the wrong domain identity.
- [ ] `scripts/ssl/install-systemd-services.sh:237` — `PRIVYCS_EMAIL=admin@privycs.com` (same artifact; wrong ACME contact). *(MEDIUM-rated by the verifier but same root cause — fix together.)*

### UH2 — dev-tree path to Cloudflare credentials in the renewal script
- [ ] `scripts/ssl/auto-renew.sh:11` — `CLOUDFLARE_INI="/home/privycs/projects/privycs/scripts/ssl/config/cloudflare.ini"`. On a real install the path doesn't exist → SSL auto-renew aborts.

### UH3 — hardcoded default DB password in init script
- [ ] `scripts/init-db.sql:12` — `CREATE USER user_service ... PASSWORD 'user_service_dev_password'`. A real default credential, identical on every install.

---

## MEDIUM — wrong defaults / fallbacks

### Cluster A — SSL helper scripts: brand domain/email as certbot defaults
- [ ] `scripts/ssl/setup-dns-challenge.sh:22` `DOMAIN="${PRIVYCS_DOMAIN:-privycs.com}"` · `:23` `EMAIL="${PRIVYCS_EMAIL:-admin@privycs.com}"`
- [ ] `scripts/ssl/health-monitor.sh:22` `DOMAIN="${PRIVYCS_DOMAIN:-privycs.com}"`
- [ ] `scripts/ssl/test-certificate-pipeline.sh:23` `DOMAIN=...privycs.com` · `:24` `EMAIL=...admin@privycs.com`
- [ ] `scripts/ssl/deploy-to-nginx.sh:9` `DOMAIN="${1:-privycs.com}"`
- [ ] `scripts/setup-nginx-proxy.sh:152` `DOMAIN=${DOMAIN:-privycs.com}`
- **Fix:** require the domain/email (fail or prompt) or default to empty; never bake the brand as the cert subject/contact.

### Cluster B — SSL helper scripts: dev-tree absolute paths
- [ ] `scripts/ssl/auto-renew.sh:8` log file · `:9` `CONFIG_DIR` · `:10` `WORK_DIR` — all `/home/privycs/projects/privycs/scripts/ssl/...`
- [ ] `scripts/preflight_signing.sh:7` `AGENT_BIN=/home/privycs/projects/privycs/bin/agent` (preflight silently no-ops on `/opt/privycs`).
- **Fix:** derive from `$0`/script dir or `${PRIVYCS_HOME:-/opt/privycs}` / `${PRIVYCS_CONFIG:-/etc/privycs}`.

### Cluster C — DB credentials in dev/init scripts
- [ ] `scripts/init-db.sql:13` `orchestrator_service_dev_password` · `:14` `security_service_dev_password` (for the removed microservices stack).
- [ ] `Makefile:492` (and the down target) — full DSN `postgres://privycs:dev_password_change_in_prod@localhost:5432/privycs_dev`.
- **Fix:** read `${DATABASE_URL}` / env-injected passwords; or drop init-db.sql if the microservices it seeds are gone.

### Cluster D — agent deployment-topology IPs baked as fallbacks
- [ ] `cmd/agent/config_loader.go:215,221,226` — `10.30.10.254 / 192.168.15.254 / 10.40.10.254` latency-probe gateways (fallback when `network-constants.json` is absent/unparseable). Wrong/unreachable on any other install.
- [ ] `cmd/agent/suricata_commands_helpers.go:88` — `home_net` fallback `10.8.0.0/24` when suricata.yaml is unreadable.
- **Fix:** fail-closed (empty) instead of baking the dev site's subnets.

### Cluster E — gateway port literal
- [ ] `cmd/gateway/system_alerts_generator.go:26` — `http://localhost:8090/api/v1/alerts/create` should use `defaultGatewayPort` (mirrors the M1/L2 fixes).

### Cluster F — frontend deployment-specific defaults
- [ ] `frontend/src/services/siteToSiteApi.ts:118` — subnet fallback `'10.100.50.0/24'`.
- [ ] `frontend/src/views/servers/config/DnsConfig.vue:1097` — default `upstream_servers: ['10.100.10.8','10.100.11.8']`.
- [ ] `frontend/src/config/api.js:41` — `hostname.includes('privycs')` brand heuristic for routing (breaks white-label/rebrand).
- [ ] `frontend/src/views/settings/DnsSettingsView.vue:509,512` — `|| 'privycs.internal'` domain-suffix fallbacks.
- [ ] `frontend/src/components/services/CreateServiceModal.vue:355` — `ref(['privycs.internal'])` initial default.
- [ ] `frontend/src/views/servers/config/security/LogRotationConfig.vue:339` — default `log_paths: ['/home/privycs/projects/privycs/logs/agent.log']` (dev-tree; saved to the agent).
- **Fix:** initialize empty; populate exclusively from the backend; no deployment-specific subnet/domain/path defaults in the client.

---

## LOW
- [ ] `update.sh:338` — dev-tree `/home/privycs/projects/privycs/privycs-stop.sh` in a file-existence-guarded `elif` fallback (never reached on other installs; falls through to systemctl/pkill). Cosmetic path leak.

---

## PII in the repository (separate from hardcoding, but flagged)
- [ ] `scripts/ssl/certbot/logs/letsencrypt.log:3` — a **real personal email** (`admin@example.org`) in a committed certbot log. Log artifacts with personal data should not be in the repo (delete + gitignore the logs dir).
- [ ] `cmd/agent/openvpn_log_monitor.go:638,645,649,664,744,750` + `*_test.go` + `cmd/agent/ipsec_sa_monitor_test.go:211,222,230` — `Alice-iPhone` / `alice-iphone@example` in comments and test fixtures → neutralize to `client-device` / `device@example` (same L1 hygiene as before).

---

## Verified NOT a violation (adversarial pass rejected — do not churn)
- `install.sh:40` / `update.sh:34` `DOWNLOAD_BASE=https://www.privycs.com/downloads` — the vendor's fixed official binary-distribution endpoint, identical for every install (the customer VPN FQDN is intentionally separate).
- `cmd/gateway/agent_manager.go:431,444` `"privycs-frontend-server"` — test-agent exclusion filter (alongside `test-`, `lifecycle-`), not a deployment variable.
- `cmd/gateway/enrollment_install_script.go:101,107,108` — `environment:"production"`, `api_port:8081`, `metrics_port:9100` are fixed uniform defaults; the real deployment-variable fields (gateway_url, token, hostname) are already parameterized.
- `internal/vpn-service/.../config_templates.go:456` `admin@privycs.local` — cosmetic, env-overridable (`PRIVYCS_CA_EMAIL`) X.509 subject email.
- `scripts/backfill_aggregations.sql:411` `agent-privycs-dev` — read-only sample-display SELECT (LIMIT 10), not the mutation path.

---

## Totals

| Severity | Count | Dominant theme |
|---|---|---|
| HIGH | 3 | SSL renewal artifact brand/path + DB-init password |
| MEDIUM | 27 | `scripts/ssl/*` brand+path family, DB creds, agent/frontend deployment IPs/domains |
| LOW | 1 | guarded dev-tree fallback in update.sh |

The single biggest uncovered area is **`scripts/ssl/*`** (≈18 of the 31): a self-contained family of certbot helper scripts that predate the install.sh/update.sh hardening and were never swept. Recommended first target.
