# Gateway Containerization — Coupling Audit & Decoupling Plan

> **DECISION (2026-07-08): NOT PURSUED.** After this audit the owner concluded there
> is no real driver for containerizing the gateway — the only motivation was setup
> simplicity, which `install.sh` (multi-distro) + self-update + .deb/.rpm packaging
> already cover. The product is host-networking-native (the agent must run on the
> host regardless), the gateway is a static Go binary with no dependency-isolation
> need, there is no scaling requirement (single stateful hub), and full
> containerization (Phases 2–5) is weeks of work plus a permanent dual-mode
> maintenance tax. **This document is retained only as a reference** in case an
> external driver appears later (a customer/ops mandate for containers, a k8s
> platform requirement, or a compliance/reproducibility mandate). Do not start
> implementation without such a driver.

**Status:** Analysis / plan (no code changed). Read-only audit completed 2026-07-08.
**Goal:** Run `cmd/gateway` as a Docker container while `cmd/agent` stays a host
binary. **Verified conclusion:** the agent-as-host-binary half is correct and
needs no work; the gateway is *not* a clean control plane today — it has grown a
host-management layer (networking, nginx, certs, DB maintenance, host ops) that
must be **decoupled first**. This document is the audit + a phased plan.

> Governing constraint (CLAUDE.md §0): **no feature may be deleted.** Everything
> below is *gated* (skipped in container mode, kept for host installs), *moved*
> (to the co-located agent over the existing WebSocket channel), or *replaced*
> (host mechanism → container-native equivalent). Never removed.

---

## 1. Target architecture

```
                    ┌──────────────────────────────────────────┐
   browser ── 443 ──▶  nginx (SIDECAR container)                │  TLS termination
                    │    proxies /api /ws /health /downloads     │  + dynamic vhosts
                    └───────────────┬──────────────────────────-┘  (shared config+cert vol)
                                    │ :8090 (plain HTTP)
                    ┌───────────────▼──────────────────────────┐
                    │  GATEWAY  (control-plane container)       │  DB+HTTP+WS hub
                    │  - no NET_ADMIN, no host mounts of /etc   │  env secrets
                    │  - $PRIVYCS_CONFIG_DIR = writable volume  │  DB over TCP
                    └───────┬───────────────────────┬──────────┘
                       WS commands             DATABASE_URL (TCP)
                            │                        │
        ┌───────────────────▼──────┐        ┌────────▼─────────┐
        │  AGENT (host binary)      │        │  PostgreSQL      │
        │  wg / ip / iptables /     │        │  (container or   │
        │  namespaces / strongSwan  │        │   host service)  │
        │  + host-ops (crowdsec,    │        └──────────────────┘
        │  suricata, nginx-on-host  │
        │  IF host deployment)      │
        └───────────────────────────┘
```

Key idea: the gateway becomes **pure control plane**. Every data-plane / host
action is delegated to a **co-located agent** (the mechanism already exists and
is already the primary path — `overlay_namespace_manager.go` dispatches all
namespace/veth/WireGuard work via `SendCommandAndWait`). nginx becomes a
**sidecar**. PostgreSQL is reached **over TCP** (already supported).

---

## 2. Two HARD blockers (must be solved before any container boots)

| # | Blocker | Evidence | Fix |
|---|---------|----------|-----|
| B1 | **Master key derives from `/etc/machine-id`.** A fresh container has a new machine-id → every row in `agent_encryption_keys` becomes undecryptable → agents, shielded/twin device configs, PSKs all break. | `gateway_core_constructor.go:23-50,115-119` (reads `/etc/machine-id`, fallback dbus id, fallback hostname) | Make `PRIVYCS_MASTER_KEY` **mandatory** in container mode; refuse to start without it. `applySecretOverrides` already lets env win (`config.go:98-114`). |
| B2 | **DB maintenance & backups shell out to `sudo -u postgres pg_dump/pg_repack/psql`** — assumes local PG + `postgres` OS user + local socket. | `db_maintenance_api.go:621-768`, `db_maintenance_scheduler.go:304`, `backup_db_scope.go:138-147`, `backup_scheduler.go:271-279`, `backup_restore_api.go:188,408` | Rework to a **TCP client** path (`pg_dump`/`psql`/`pg_repack` with `PGHOST/PGPASSWORD` from `DATABASE_URL`), OR gate-off in container mode (loses in-app backup/repack until reworked). The *connection* is already TCP (`connection_pool_manager.go:236-247`), only these host tools are coupled. |

Everything else is tractable; these two are the "container silently corrupts data / can't back up" traps.

---

## 3. Coupling inventory (consolidated, by category)

### 3a. Host networking — **verdict: move-to-agent (≈37 sites), keep 2**
All gateway kernel-networking calls duplicate operations the agent already performs
(agent volume: 165 iptables, 212 `ip netns`, 128 wg-quick, 68 wg, …). The
delegation transport already exists. Files & purposes:

| File | Sites | What | Verdict |
|---|---|---|---|
| `firewall_service.go` | 8 (`:82,203,217,227,237,247,265,299`) | per-user `PRIVYCS_USER_*` FORWARD chains (iptables) | move-to-agent (`firewall_sync` WS cmd; DB already holds rule content per `agent_id` — `network_access_sync.go:117`) |
| `overlay_policy_routing.go` | 9 (`:77-219`) | host `rt_tables`, default routes in table 100+peerID, `ip rule` — the host half of veth pairs whose ns side is already agent-created (split-brain today) | move-to-agent |
| `gateway_local_routing.go` | 3 (`:118,174,199`) | routes for assignment target literal `"gateway"` (explicit run-on-host escape hatch) | move-to-agent (retarget to agent) |
| `wireguard_integration.go` | 6 (`:112,129,274,337` host-ns; `:252,260` keygen) | `wg set`/`wg show` (host-ns) + `wg genkey/pubkey` | move host-ns calls to agent; **keep** keygen (pure compute; in-process Curve25519 already exists — `wireguard_keygen_api.go`) |
| `exit_recovery_worker.go` | 5 (`:232-359`) | `ip netns exec … wg-quick/openvpn/ping` exit recovery | move-to-agent |
| `direct_health_checker.go` | 4 (`:234-330`) | `ip netns exec … ping/openssl/wg show` exit health | move-to-agent |
| `interfaces_handlers_crud.go` | 5 (`:560-631`) | overlay iface teardown (`ip netns del`, `ip link del`, `wg-quick down`) | move-to-agent |

After this, **the gateway container needs no `NET_ADMIN` / `--net=host`** for VPN
work. No `tc`/`ipset`/`conntrack`/`nft`/raw-netlink coupling exists.

> Decision point: the `privycs-system` pseudo-agent. Today the gateway host doubles
> as an interface host via these direct calls. If that host must keep hosting
> interfaces, it runs its **own agent binary** (structurally already supported),
> not the gateway process shelling out.

### 3b. nginx / TLS / certs — **verdict: nginx sidecar + in-process certs**
Gateway runs plain HTTP on `127.0.0.1:8090` (`install.sh:1166-1167`); host nginx
terminates TLS and proxies everything to `:8090`. Two *dynamic* features couple
the gateway to host nginx:

| Concern | Evidence | Verdict |
|---|---|---|
| Web-Access reverse-proxy config write + reload | `web_access_nginx.go:190,205,213,234` (`sudo tee` `/etc/nginx/sites-*`, `nginx -t`, `systemctl reload nginx`) | write to **shared volume**; reload via **sidecar signal** (`nginx -s reload` / `kill -HUP`) |
| Web-PKI internal-domains config + reload | `web_pki_nginx.go:168,178,184,189` | same |
| Web-PKI cert/key write consumed by nginx | `web_pki_nginx.go:70-90` → `$CONFIG_DIR/web-pki/**` | shared cert volume between gateway + nginx sidecar |
| certbot LE issuance (DNS-01 Cloudflare) + `/etc/letsencrypt` | `web_access_nginx.go:22-77`, `ssl_config.go:353-382`, `ssl_certificate_helpers.go:212` | replace certbot exec with **in-process ACME** (Cloudflare token already in `ssl_configurations.dns_credentials`); interim: bake certbot into the image |
| **Hardcoded** `/etc/nginx/sites-*` literals (bypass the existing env seam) | `web_access_nginx.go:129-130`, `web_pki_nginx.go:29-31` (vs env-driven `ssl_config.go:134-144`) | **first fix:** route these through `PRIVYCS_NGINX_*` env like the rest |

Alternative (option b) — gateway serves TLS itself (`ListenAndServeTLS` exists,
`gateway_core_lifecycle.go:169`) — is a large re-implementation of nginx's SNI /
per-service proxy / ACL / SPA behavior in Go and owns `:443`; **not recommended**
as the first step. Sidecar (option a) is lowest-churn and preserves behavior.

### 3c. Host-ops (security stack, cron, host updates) — **verdict: gate-off + agent-relay + in-process scheduler**
Security-service management is **already decoupled for remote agents** (WS relay:
`crowdsec_api_service_control.go:208`, `suricata_api_service_handlers.go:141-157`).
The gateway only touches the host when it *is* the "system agent"
(`system_agent_manager.go`). So:

| Feature | Evidence | Verdict |
|---|---|---|
| CrowdSec/Suricata/bouncer config + reload | `system_agent_manager.go:127-692` | **never register gateway as system agent** in container mode → route via co-located agent sidecar (mechanism exists) |
| SSL auto-renew via host `crontab` | `ssl_certificate_autorenewal.go:107-178` | **in-process daily ticker** — pattern already present (`ipsec_public_cert_provisioner.go:47-67`, `backup_scheduler.go`, `db_maintenance_scheduler.go`) |
| Host package updates (apt/dnf/…) | `system_updates_api.go:312-370` | **gate-off** in container (semantically broken; image updates = new tags) |
| logrotate file management | `gateway_log_rotation_api.go`, `log_rotation_api.go:288-296` | gate-off (logs → stdout) |
| CIFS/NFS mounts + fstab + systemd `.mount` | `backup_mount_service.go:222-358` | gate-off / host-only |
| Host crontab / `/etc/*` backup archive | `gateway_backup_api.go:55-169`, `backup_scheduler.go:300-304` | gate-off (host artifacts, not gateway state) |

### 3d. Filesystem / config / secrets — **verdict: env + volumes**
Config is env-first then JSON then in-tree (`config.go:23-36`) — container-friendly.

| Resource | Evidence | Container mapping |
|---|---|---|
| `$PRIVYCS_CONFIG_DIR` (default `/etc/privycs`): `secrets.env`, `signing-cert/`, `web-pki/`, `agent_signing_pub.key` | `config.go:157`, `agent_signing.go:53`, `web_pki_nginx.go:26` | **writable volume** (rotation writes back — `encryption_management_api.go:322`) |
| Secrets: master key, JWT, DB password | `config.go:108-113,99-107` | **container secrets/env** (B1 makes master key mandatory) |
| PostgreSQL | `connection_pool_manager.go:236-247`, `config.go:294` | **network service** via `DATABASE_URL` (already TCP) |
| Agent download dir (self-update binaries) | `agent_self_update_service.go:89`, `agent_binary_download.go:24-47` | **read-only volume** populated by build/publish (control-plane, do NOT gate off) |
| Host disk/`/proc` metrics, `/var/log` cleanup, Suricata rules mtime | `disk_cleanup_service.go`, `system_metrics_*`, `dashboard_updates_api.go:323` | gate-off or bind-mount host `/proc` (accept container view otherwise) |
| CoreDNS | `dns_domain.go:12-18,329` | **none** — already agent-side, Corefile pushed over WS |

`security.ValidatePath` (rejects non-absolute paths) is satisfied as long as
`PRIVYCS_CONFIG_DIR` stays absolute — do not point it at a relative path.

---

## 4. The central lever: a deployment-mode flag

There is **no runtime "I am containerized, skip host ops" switch today** (only
`PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED`). Introduce one, e.g.
`PRIVYCS_DEPLOYMENT_MODE = host | container` (env). In `container` mode:
- Gateway **never** becomes the system agent (host-ops routed to agent).
- Host-lifecycle features (§3c gate-off rows, §3d host-metric rows) are skipped
  with a clear log line (not silent) — CLAUDE.md "no silent caps".
- `PRIVYCS_MASTER_KEY` is **required** (fail fast if missing — B1).
- Networking (§3a) is delegated to the agent (once those WS commands exist).

This single flag lets the same binary serve both host installs (unchanged) and
containers, satisfying §0 (no feature deleted).

---

## 5. Phased plan (each phase independently testable)

**Phase 0 — Control-plane readiness (no behavior change on host).** ~S
- Add `PRIVYCS_DEPLOYMENT_MODE`; wire the fail-fast master-key check (B1).
- Verify DB-over-TCP path end-to-end with a remote `DATABASE_URL`.
- Route the hardcoded `/etc/nginx/sites-*` literals (§3b) through `PRIVYCS_NGINX_*`.
- *Deliverable:* gateway starts in `container` mode against a TCP DB with all
  secrets from env; host mode byte-identical.

**Phase 1 — Gate off host-lifecycle features in container mode.** ~M
- Guard §3c (system updates, logrotate, mount/fstab, host-crontab backup) and
  §3d host-metric/cleanup paths behind the mode flag; log skips.
- Ensure the gateway never registers as system agent in container mode.
- *Deliverable:* container mode boots with zero host-op exec attempts (verify via
  strace/log: no sudo/systemctl/apt/mount calls).

**Phase 2 — Move networking to the agent (biggest lift).** ~L
- New WS command handlers mirroring `overlay_namespace_*`: `firewall_sync`,
  `local_route_apply`, `overlay_policy_route`, `exit_health_probe`,
  `exit_recover`, `overlay_iface_delete`. Agent-side executors largely exist.
- Switch `firewall_service`, `overlay_policy_routing`, `gateway_local_routing`,
  `exit_recovery_worker`, `direct_health_checker`, `interfaces_handlers_crud`
  host-ns calls to delegate. Keep keygen in-process.
- *Deliverable:* gateway makes zero `wg`/`ip`/`iptables` calls; container needs no
  `NET_ADMIN`. Regression: verify firewall ACL + overlay exits still work via the
  co-located agent.

**Phase 3 — nginx sidecar.** ~M
- Shared volumes: nginx config drop-dir + cert dir (`web-pki`, LE).
- Replace `systemctl reload nginx`/`nginx -t` (5 sites) with a sidecar reload
  channel (SIGHUP into the nginx container) + a validation step; preserve the
  rollback-on-`nginx -t`-failure guard (`web_access_nginx.go:206-209`).
- *Deliverable:* Web-Access + Web-PKI dynamic vhosts work with nginx in its own
  container.

**Phase 4 — Container-native certs.** ~M
- `crontab` renewal → in-process daily ticker (copy `ipsec_public_cert_provisioner`).
- certbot exec → in-process ACME (Cloudflare DNS-01) OR bake certbot into image.
- *Deliverable:* no host cron, no `/etc/letsencrypt` assumptions for issuance.

**Phase 5 — DB maintenance/backup over TCP (B2).** ~M
- Replace `sudo -u postgres pg_dump/pg_repack/psql` with TCP client invocations
  using `DATABASE_URL` creds; ship the client tools in the image.
- *Deliverable:* in-app backup/restore/repack work against a networked DB.

**Phase 6 — Image + compose + CI.** ~S/M
- New multi-stage `Dockerfile` for `cmd/gateway` (Go 1.25, static, non-root,
  distroless/alpine + required client tools); **delete the stale root `Dockerfile`
  and microservices `docker-compose.yml`** (NATS/Redis/Prometheus era).
- `docker-compose.yml`: gateway + nginx sidecar + postgres (+ optional agent for
  the local host-ops path). Health checks, volumes, secrets.
- CI: build + smoke-test the image.

---

## 6. Effort & risk

| Phase | Effort | Risk | Notes |
|---|---|---|---|
| 0 | S | Low | env plumbing, master-key guard |
| 1 | M | Low | pure gating behind a flag |
| 2 | L | **Med-High** | data-plane behavior must be preserved; largest surface (37 sites, new WS cmds) |
| 3 | M | Med | lose atomic write+test+reload unless a validation channel is added |
| 4 | M | Med | ACME re-impl or certbot-in-image |
| 5 | M | Med | backup/restore correctness against TCP DB |
| 6 | S/M | Low | packaging |

**Highest-leverage / lowest-risk first:** Phases 0–1 already yield a gateway that
*boots clean in a container* (no host-op attempts) even before networking moves —
good for an early smoke test with `--net=host` as a temporary crutch. Phase 2 is
what removes the `NET_ADMIN`/host-net requirement and is the real work.

---

## 7. Open decisions (need owner input)

1. **`privycs-system` pseudo-agent:** keep the gateway host hosting interfaces via
   a co-located **agent binary** (recommended), or drop on-gateway interface
   hosting entirely?
2. **certs:** in-process ACME library (self-contained image) vs certbot-in-image
   (faster, extra binary)?
3. **DB tools (B2):** rework backup/repack to TCP now (Phase 5), or gate-off
   in-container initially and rely on external DB backup tooling?
4. **PostgreSQL:** container (compose) or keep the existing host/systemd PG +
   streaming replica, gateway just points `DATABASE_URL` at it?
5. **nginx:** sidecar container (recommended) vs keep host nginx with a host-side
   reload helper?

---

## 8. Evidence index (files most central to the work)

- Delegation model to copy: `cmd/gateway/overlay_namespace_manager.go`
- Networking to move: `firewall_service.go`, `overlay_policy_routing.go`,
  `gateway_local_routing.go`, `wireguard_integration.go`, `exit_recovery_worker.go`,
  `direct_health_checker.go`, `interfaces_handlers_crud.go`
- nginx: `web_access_nginx.go`, `web_pki_nginx.go`, `ssl_config.go`, `nginx_access_control.go`
- host-ops: `system_agent_manager.go`, `ssl_certificate_autorenewal.go`,
  `ipsec_public_cert_provisioner.go` (in-process model), `system_updates_api.go`,
  `gateway_log_rotation_api.go`, `backup_mount_service.go`
- config/secrets/DB: `config.go`, `gateway_core_constructor.go` (machine-id),
  `connection_pool_manager.go`, `db_maintenance_api.go`, `backup_scheduler.go`
- stale artifacts to replace: `/Dockerfile`, `/docker-compose.yml`, `/docker/Dockerfile.template`
