#!/bin/bash
# ============================================================================
# Privycs Enterprise VPN Management Platform - Uninstall Script
# ============================================================================
# Returns a Privycs server box to a clean / virgin state by precisely
# reversing everything install.sh (and update.sh) set up: systemd units,
# binaries, configuration, the privycs database + role, the nginx site,
# CoreDNS / dnsmasq drop-ins, kernel sysctl, the privycs system user, and
# (opt-in) the runtime VPN network state the agent builds at runtime.
#
# It deliberately does NOT remove shared system packages or daemons
# (PostgreSQL, nginx, dnsmasq, CoreDNS, strongSwan binaries) -- only the
# privycs-owned data, config, units and resources layered on top of them.
#
# Usage:
#   sudo bash uninstall.sh [--yes] [--keep-db] [--keep-user] \
#                          [--purge-certs] [--purge-network] [--fqdn DOMAIN]
#
#   curl -fsSL https://github.com/hoep/privycs/releases/latest/download/uninstall.sh \
#        | sudo bash -s -- --yes
#
# Options:
#   --yes / -y       Non-interactive (do not prompt for confirmation).
#   --keep-db        Keep the privycs PostgreSQL database + role (default: DROP).
#   --keep-user      Keep the '$PRIVYCS_USER' system user (default: REMOVE).
#   --keep-certs     Keep /etc/letsencrypt + privycs signing certs (DEFAULT ON).
#   --purge-certs    Remove the privycs Let's Encrypt lineage + signing certs.
#   --purge-network  Aggressively tear down agent runtime network state
#                    (netns, policy-routing tables, VPN interfaces, swanctl).
#                    OFF by default. See the loud warning it prints.
#   --purge-packages Remove the OS packages install.sh installed (postgresql,
#                    nginx, dnsmasq, certbot, WireGuard, strongSwan, CrowdSec,
#                    Suricata, AmneziaWG ...) + their apt repos + the CoreDNS
#                    binary, for a truly virgin box. OFF by default. DESTROYS
#                    those daemons' SYSTEM-WIDE data -- see the loud warning.
#   --fqdn DOMAIN    Server FQDN (auto-detected from config if omitted).
#
# WARNING: THIS IS DESTRUCTIVE. It permanently deletes the Privycs install,
#          its configuration and (unless --keep-db) its database. There is no
#          undo. Take a backup first if you might want the data back.
# ============================================================================

UNINSTALL_SCRIPT_VERSION="1.0.1"

# NOTE: deliberately NO `set -e`. An uninstaller must be idempotent and keep
# going on a partially-installed / already-virgin box; every removal below is
# individually guarded with `|| true` / existence checks instead.
set -u

# --- Colors (mirror install.sh) ---
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

# --- Paths / names (extracted verbatim from install.sh) ---
PRIVYCS_USER="privycs"
PRIVYCS_HOME="/opt/privycs"
PRIVYCS_CONFIG="/etc/privycs"
PRIVYCS_LOG="/var/log/privycs"
PRIVYCS_DATA="/var/lib/privycs"
FRONTEND_DIR="/var/www/html"
WEB_DIR="/var/www/privycs"
PRIVYCS_DB="privycs"

# --- Flags / defaults ---
ARG_NONINTERACTIVE=false
KEEP_DB=false
KEEP_USER=false
KEEP_CERTS=true          # default ON to avoid Let's Encrypt rate limits on reinstall
PURGE_NETWORK=false
PURGE_PACKAGES=false
ARG_FQDN=""

# --- Helper log functions (mirror install.sh) ---
log_info() { echo -e "${BLUE}[INFO]${NC} $1"; }
log_ok()   { echo -e "${GREEN}[OK]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_err()  { echo -e "${RED}[ERROR]${NC} $1"; }
log_step() { echo -e "\n${CYAN}=== $1 ===${NC}"; }

# Summary accumulators
REMOVED=()
KEPT=()
mark_removed() { REMOVED+=("$1"); }
mark_kept()    { KEPT+=("$1"); }

# --- Parse arguments ---
while [ $# -gt 0 ]; do
    case "$1" in
        --yes|-y)        ARG_NONINTERACTIVE=true; shift ;;
        --keep-db)       KEEP_DB=true; shift ;;
        --keep-user)     KEEP_USER=true; shift ;;
        --keep-certs)    KEEP_CERTS=true; shift ;;
        --purge-certs)   KEEP_CERTS=false; shift ;;
        --purge-network) PURGE_NETWORK=true; shift ;;
        --purge-packages) PURGE_PACKAGES=true; shift ;;
        --fqdn)          ARG_FQDN="${2:-}"; shift 2 ;;
        --fqdn=*)        ARG_FQDN="${1#*=}"; shift ;;
        *)               shift ;;
    esac
done

# ============================================================================
# Pre-flight
# ============================================================================

check_root() {
    if [ "$(id -u)" -ne 0 ]; then
        log_err "This script must be run as root (use sudo)"
        exit 1
    fi
}

# Detect the package manager family (mirrors install.sh detect_os()).
# Only needed for --purge-packages; sets PKG_FAMILY to debian|rhel|unknown.
detect_pkg_manager() {
    PKG_FAMILY="unknown"
    if [ -f /etc/os-release ]; then
        . /etc/os-release
        case "${ID:-}" in
            debian|ubuntu|linuxmint)            PKG_FAMILY="debian" ;;
            rhel|centos|rocky|almalinux|fedora) PKG_FAMILY="rhel" ;;
        esac
    fi
}

# Best-effort FQDN detection (needed for /etc/hosts line, LE lineage path).
detect_fqdn() {
    if [ -n "$ARG_FQDN" ]; then
        PRIVYCS_FQDN="$ARG_FQDN"
        log_info "FQDN: $PRIVYCS_FQDN (from --fqdn argument)"
        return
    fi

    local cfg="$PRIVYCS_HOME/config/privycs.json"
    PRIVYCS_FQDN=""
    if [ -f "$cfg" ]; then
        # frontend.api_base_url == "https://<FQDN>"
        PRIVYCS_FQDN=$(grep -o '"api_base_url":[[:space:]]*"https://[^"]*"' "$cfg" 2>/dev/null \
            | head -1 | sed -E 's#.*https://([^"]*)".*#\1#')
    fi
    if [ -z "$PRIVYCS_FQDN" ] && [ -f /etc/nginx/sites-available/privycs.conf ]; then
        PRIVYCS_FQDN=$(grep -m1 -E '^\s*server_name' /etc/nginx/sites-available/privycs.conf 2>/dev/null \
            | awk '{print $2}' | tr -d ';')
    fi

    if [ -n "$PRIVYCS_FQDN" ]; then
        log_info "FQDN auto-detected: $PRIVYCS_FQDN"
    else
        log_warn "Could not auto-detect FQDN - /etc/hosts + LE-lineage cleanup will be skipped."
        log_warn "Pass --fqdn <domain> to enable them."
    fi
}

print_plan() {
    log_step "Privycs Uninstall Plan (v$UNINSTALL_SCRIPT_VERSION)"
    echo "  The following WILL be removed:"
    echo "    - systemd units: privycs-gateway, privycs-agent (+ privycs-connect if present)"
    echo "    - dnsmasq fd-limit drop-in (/etc/systemd/system/dnsmasq.service.d/fd-limit.conf)"
    echo "    - Binaries + install tree: $PRIVYCS_HOME"
    echo "    - Config: $PRIVYCS_CONFIG $([ "$KEEP_CERTS" = true ] && echo '(keeping signing-cert/)')"
    echo "    - Logs: $PRIVYCS_LOG    Data: $PRIVYCS_DATA"
    echo "    - Frontend webroot contents: $FRONTEND_DIR/*    Download dir: $WEB_DIR"
    echo "    - nginx site: /etc/nginx/sites-{available,enabled}/privycs.conf (+ conf.d copy), reload"
    echo "    - CoreDNS config: /etc/coredns    dnsmasq privycs drop-ins in /etc/dnsmasq.d/"
    echo "    - /etc/sudoers.d/privycs   /etc/sysctl.d/99-privycs.conf"
    echo "    - /etc/wireguard/*.conf    /usr/local/bin/privycs-connect"
    [ -n "${PRIVYCS_FQDN:-}" ] && echo "    - /etc/hosts line for $PRIVYCS_FQDN"
    echo ""
    echo "  Database:  $([ "$KEEP_DB" = true ]   && echo 'KEPT (--keep-db)'      || echo "DROP db '$PRIVYCS_DB' + role '$PRIVYCS_USER' + revert pg_hba/pg_cron/ssl edits")"
    echo "  Sys user:  $([ "$KEEP_USER" = true ] && echo 'KEPT (--keep-user)'    || echo "REMOVE user '$PRIVYCS_USER' + home")"
    echo "  Certs:     $([ "$KEEP_CERTS" = true ] && echo 'KEPT (/etc/letsencrypt + signing certs)' || echo 'PURGE privycs LE lineage + signing certs (--purge-certs)')"
    echo "  Network:   $([ "$PURGE_NETWORK" = true ] && echo 'AGGRESSIVE teardown (--purge-network)' || echo 'SAFE: VPN interfaces + /etc/wireguard only; iptables/netns left intact')"
    echo "  Packages:  $([ "$PURGE_PACKAGES" = true ] && echo 'PURGE OS packages + apt repos + CoreDNS binary (--purge-packages)' || echo 'KEPT (postgresql/nginx/dnsmasq/strongSwan/... left installed)')"
    echo ""
    if [ "$PURGE_PACKAGES" = true ]; then
        echo "  Deliberately LEFT ALONE: /usr/local/bin/migrate (generic tool)"
        echo "  and (default) iptables/ip-rules."
    else
        echo "  Deliberately LEFT ALONE: PostgreSQL/nginx/dnsmasq/CoreDNS/strongSwan packages,"
        echo "  /usr/local/bin/migrate (generic tool), and (default) iptables/ip-rules."
    fi
    echo ""
}

confirm() {
    if [ "$ARG_NONINTERACTIVE" = true ]; then
        log_info "Proceeding non-interactively (--yes)"
        return
    fi
    # Pipe-safe prompt: route the read from the controlling terminal so that a
    # `curl ... | sudo bash` invocation does not consume the script body.
    if ! { : </dev/tty; } 2>/dev/null; then
        log_err "Non-interactive run detected (piped, no terminal) but --yes was not given."
        log_err "Re-run with --yes to proceed, e.g.:  curl ... | sudo bash -s -- --yes"
        exit 1
    fi
    local answer
    read -p "$(echo -e "${RED}This is DESTRUCTIVE. Type 'y' to proceed [y/N]:${NC} ")" answer </dev/tty
    if [[ ! "${answer:-n}" =~ ^[Yy] ]]; then
        log_info "Uninstall cancelled."
        exit 0
    fi
}

# ============================================================================
# Step 1: Stop + remove systemd services
# ============================================================================

remove_services() {
    log_step "Stopping and Removing systemd Services"

    local units="privycs-gateway privycs-agent privycs-connect privycs"
    for unit in $units; do
        if systemctl list-unit-files 2>/dev/null | grep -q "^${unit}.service" \
           || [ -f "/etc/systemd/system/${unit}.service" ]; then
            systemctl stop "$unit" 2>/dev/null || true
            systemctl disable "$unit" 2>/dev/null || true
            rm -f "/etc/systemd/system/${unit}.service" 2>/dev/null || true
            log_ok "Removed unit: ${unit}.service"
            mark_removed "systemd unit ${unit}.service"
        fi
    done

    # Belt-and-suspenders: kill any leftover bare processes (mirrors install.sh).
    pkill -f "bin/gateway" 2>/dev/null || true
    pkill -f "bin/agent" 2>/dev/null || true

    # dnsmasq fd-limit drop-in added by install.sh create_services()
    if [ -f /etc/systemd/system/dnsmasq.service.d/fd-limit.conf ]; then
        rm -f /etc/systemd/system/dnsmasq.service.d/fd-limit.conf 2>/dev/null || true
        rmdir /etc/systemd/system/dnsmasq.service.d 2>/dev/null || true
        log_ok "Removed dnsmasq fd-limit drop-in"
        mark_removed "dnsmasq fd-limit systemd drop-in"
    fi

    systemctl daemon-reload 2>/dev/null || true
}

# ============================================================================
# Step 2: VPN interface teardown (SAFE default) + /etc/wireguard
# ============================================================================

remove_vpn_interfaces() {
    log_step "Tearing Down WireGuard / AmneziaWG Interfaces"

    # These interfaces only exist because of Privycs, so removing them is safe
    # by default (unlike iptables, taking a wg link down cannot lock out SSH).
    local iface
    for iface in $(ip -o link show 2>/dev/null | awk -F': ' '{print $2}' | sed 's/@.*//'); do
        case "$iface" in
            wg*|awg*)
                wg-quick down "$iface" 2>/dev/null \
                    || awg-quick down "$iface" 2>/dev/null \
                    || ip link delete "$iface" 2>/dev/null || true
                ip link delete "$iface" 2>/dev/null || true
                log_ok "Brought down interface: $iface"
                mark_removed "VPN interface $iface"
                ;;
        esac
    done

    if ls /etc/wireguard/*.conf >/dev/null 2>&1; then
        rm -f /etc/wireguard/*.conf 2>/dev/null || true
        log_ok "Removed /etc/wireguard/*.conf"
        mark_removed "/etc/wireguard/*.conf"
    fi
    # Remove the dir only if install.sh created it and it is now empty.
    rmdir /etc/wireguard 2>/dev/null || true
}

# ============================================================================
# Step 3: Aggressive runtime network teardown (OPT-IN: --purge-network)
# ============================================================================

purge_network_state() {
    log_step "Purging Agent Runtime Network State (--purge-network)"
    log_warn "================================================================"
    log_warn " AGGRESSIVE NETWORK TEARDOWN REQUESTED."
    log_warn " Deleting privycs network namespaces, policy-routing rules and"
    log_warn " per-client routing tables. iptables/ip6tables FILTER chains are"
    log_warn " intentionally NOT flushed (that could lock out your SSH session);"
    log_warn " only the privycs DNS-protection rules are removed. Review your"
    log_warn " firewall manually after this completes."
    log_warn "================================================================"

    # --- 3a: Network namespaces (agent uses prefixes ns- / overlay_ / xproto_) ---
    local ns
    for ns in $(ip netns list 2>/dev/null | awk '{print $1}'); do
        case "$ns" in
            ns-*|overlay_*|xproto_*)
                ip netns delete "$ns" 2>/dev/null || true
                log_ok "Deleted netns: $ns"
                mark_removed "netns $ns"
                ;;
        esac
    done

    # --- 3b: Policy-routing rules pointing at privycs tables ---
    # Remove `ip rule` entries that look up table 100 or per-client tables.
    local fam
    for fam in "-4" "-6"; do
        # Iterate a snapshot; deleting changes the list, so loop until stable.
        local pass
        for pass in 1 2 3 4 5; do
            local line removed_any=false
            while read -r line; do
                case "$line" in
                    *"lookup 100"*|*"lookup overlay_client_"*|*"lookup xproto_client_"*)
                        # Strip the leading "PRIO:" and re-issue as a delete.
                        local spec
                        spec=$(echo "$line" | sed -E 's/^[0-9]+:[[:space:]]*//')
                        ip $fam rule del $spec 2>/dev/null && removed_any=true || true
                        ;;
                esac
            done < <(ip $fam rule list 2>/dev/null)
            [ "$removed_any" = false ] && break
        done
    done
    log_ok "Removed privycs source-based ip rules (table 100 + per-client)"
    mark_removed "ip rules (table 100 / overlay_client_* / xproto_client_*)"

    # --- 3c: Flush the privycs routing tables ---
    ip route flush table 100 2>/dev/null || true
    ip -6 route flush table 100 2>/dev/null || true
    if [ -f /etc/iproute2/rt_tables ]; then
        local tname
        for tname in $(grep -oE '(overlay_client_|xproto_client_)[0-9]+' /etc/iproute2/rt_tables 2>/dev/null | sort -u); do
            ip route flush table "$tname" 2>/dev/null || true
            ip -6 route flush table "$tname" 2>/dev/null || true
        done
        # Strip privycs-added rt_tables entries (per-client + the named "100").
        sed -i -E '/[[:space:]](overlay_client_|xproto_client_)[0-9]+$/d' /etc/iproute2/rt_tables 2>/dev/null || true
        log_ok "Flushed privycs routing tables + cleaned /etc/iproute2/rt_tables"
        mark_removed "policy-routing tables (100 + per-client) + rt_tables entries"
    fi

    # --- 3d: privycs DNS-protection iptables rules (port 53; SSH-safe) ---
    # These mirror ensureDNSFirewallProtection(): ACCEPT 127/8 + 10/8 on :53,
    # DROP everything else on :53. Deleting them cannot affect SSH (port 22).
    local proto
    for proto in udp tcp; do
        iptables -D INPUT -s 127.0.0.0/8 -p "$proto" --dport 53 -j ACCEPT 2>/dev/null || true
        iptables -D INPUT -s 10.0.0.0/8  -p "$proto" --dport 53 -j ACCEPT 2>/dev/null || true
        iptables -D INPUT             -p "$proto" --dport 53 -j DROP   2>/dev/null || true
    done
    log_ok "Removed privycs DNS-protection INPUT rules (best-effort)"
    log_warn "NAT/MASQUERADE/FORWARD rules left in place - review with: iptables -t nat -S; iptables -S"

    # --- 3e: strongSwan / charon (only if privycs configured it) ---
    if [ -d /etc/swanctl/conf.d ] && ls /etc/swanctl/conf.d/*.conf >/dev/null 2>&1; then
        systemctl stop strongswan 2>/dev/null || systemctl stop strongswan-swanctl 2>/dev/null || true
        rm -f /etc/swanctl/conf.d/*.conf 2>/dev/null || true
        rm -f /etc/swanctl/private/* /etc/swanctl/x509/* /etc/swanctl/x509ca/* 2>/dev/null || true
        rm -f /etc/swanctl/swanctl.conf 2>/dev/null || true
        log_ok "Removed swanctl configs + stopped strongSwan (left package installed)"
        mark_removed "swanctl configs (/etc/swanctl) + strongSwan stopped"
    fi
}

# ============================================================================
# Step 4: DNS config (CoreDNS + dnsmasq drop-ins)
# ============================================================================

remove_dns_config() {
    log_step "Removing CoreDNS + dnsmasq Privycs Configuration"

    # CoreDNS: install.sh created /etc/coredns (zones); the agent writes the
    # Corefile + tls/ certs there. The whole tree is privycs-owned.
    if systemctl list-unit-files 2>/dev/null | grep -q '^coredns.service'; then
        systemctl stop coredns 2>/dev/null || true
    fi
    if [ -d /etc/coredns ]; then
        rm -rf /etc/coredns 2>/dev/null || true
        log_ok "Removed /etc/coredns"
        mark_removed "/etc/coredns (CoreDNS config + zones + tls)"
    fi

    # dnsmasq: remove only the privycs-written drop-ins (NOT the whole dir).
    local dropins="00-privycs-base.conf 01-block-resolver-arpa.conf \
        02-coredns-forwarding.conf 03-custom-records.conf privycs-blocklist.conf \
        privycs-domain-routing.conf privycs-services.conf 00-base.conf \
        privycs-allowlist.conf"
    local removed_dnsmasq=false
    local f
    for f in $dropins; do
        if [ -f "/etc/dnsmasq.d/$f" ]; then
            rm -f "/etc/dnsmasq.d/$f" 2>/dev/null || true
            removed_dnsmasq=true
        fi
    done
    if [ "$removed_dnsmasq" = true ]; then
        log_ok "Removed privycs dnsmasq drop-ins in /etc/dnsmasq.d/"
        mark_removed "dnsmasq privycs drop-ins (/etc/dnsmasq.d/*privycs*, 0x-*.conf)"
        systemctl restart dnsmasq 2>/dev/null || true
    fi

    # Restore name resolution. install.sh pointed /etc/resolv.conf at the local
    # dnsmasq (127.0.0.1). If dnsmasq is being purged (or its only upstream was
    # ours), that leaves the box with a dead loopback resolver and NO working DNS
    # -- every later apt/curl fails. If resolv.conf still points only at loopback,
    # repoint it at public resolvers so the machine can resolve after uninstall.
    # "loopback-only" = at least one "nameserver 127.x" line AND no nameserver
    # line pointing anywhere else. Count non-loopback nameservers via awk (ERE
    # grep has no negative lookahead, so test the two conditions separately).
    local has_loopback_ns non_loopback_ns
    # grep -c always prints a count (and exits 1 on zero) -- swallow the exit so a
    # zero match does not append a second "0"; awk always prints exactly one number.
    has_loopback_ns=$(grep -cE '^[[:space:]]*nameserver[[:space:]]+127\.' /etc/resolv.conf 2>/dev/null) || true
    non_loopback_ns=$(awk '/^[[:space:]]*nameserver[[:space:]]+/ && $2 !~ /^127\./ {c++} END{print c+0}' /etc/resolv.conf 2>/dev/null) || true
    if [ "${has_loopback_ns:-0}" -ge 1 ] && [ "${non_loopback_ns:-0}" -eq 0 ]; then
        if [ -L /etc/resolv.conf ]; then
            log_info "/etc/resolv.conf is a symlink (systemd-resolved/NM) - leaving DNS to it"
        else
            rm -f /etc/resolv.conf 2>/dev/null || true
            printf 'nameserver 1.1.1.1\nnameserver 8.8.8.8\n' > /etc/resolv.conf 2>/dev/null || true
            log_ok "Restored /etc/resolv.conf to public resolvers (was loopback-only)"
            mark_removed "/etc/resolv.conf loopback -> public resolvers (DNS restore)"
        fi
    fi
}

# ============================================================================
# Step 5: nginx site
# ============================================================================

remove_nginx_site() {
    log_step "Removing nginx Site"

    local removed=false
    for p in /etc/nginx/sites-available/privycs.conf \
             /etc/nginx/sites-enabled/privycs.conf \
             /etc/nginx/conf.d/privycs.conf; do
        if [ -e "$p" ] || [ -L "$p" ]; then
            rm -f "$p" 2>/dev/null || true
            removed=true
        fi
    done
    if [ "$removed" = true ]; then
        log_ok "Removed nginx privycs site"
        mark_removed "nginx site (sites-available/enabled + conf.d copy)"
        # Reload only if config still validates; never tear down nginx itself.
        if nginx -t >/dev/null 2>&1; then
            systemctl reload nginx 2>/dev/null || true
        else
            log_warn "nginx -t failed after removal - check remaining nginx config manually."
        fi
    fi
    log_info "nginx package + service left intact (shared web server)."
    mark_kept "nginx package/service"
}

# ============================================================================
# Step 6: Files / dirs / sysctl / sudoers / hosts / connect binary
# ============================================================================

remove_files() {
    log_step "Removing Privycs Files and Directories"

    # Install tree, logs, data
    for d in "$PRIVYCS_HOME" "$PRIVYCS_LOG" "$PRIVYCS_DATA" "$WEB_DIR"; do
        if [ -d "$d" ]; then
            rm -rf "$d" 2>/dev/null || true
            log_ok "Removed $d"
            mark_removed "$d"
        fi
    done

    # Config dir: honour --keep-certs by preserving the signing-cert/ subdir.
    if [ -d "$PRIVYCS_CONFIG" ]; then
        if [ "$KEEP_CERTS" = true ] && [ -d "$PRIVYCS_CONFIG/signing-cert" ]; then
            find "$PRIVYCS_CONFIG" -mindepth 1 -maxdepth 1 \
                ! -name 'signing-cert' -exec rm -rf {} + 2>/dev/null || true
            log_ok "Removed $PRIVYCS_CONFIG/* (kept signing-cert/ per --keep-certs)"
            mark_removed "$PRIVYCS_CONFIG/* (secrets.env, agent_signing_pub.key, connect/)"
            mark_kept "$PRIVYCS_CONFIG/signing-cert/"
        else
            rm -rf "$PRIVYCS_CONFIG" 2>/dev/null || true
            log_ok "Removed $PRIVYCS_CONFIG"
            mark_removed "$PRIVYCS_CONFIG (incl. signing-cert)"
        fi
    fi

    # Frontend webroot is shared with nginx: remove only its CONTENTS, keep dir.
    if [ -d "$FRONTEND_DIR" ]; then
        rm -rf "${FRONTEND_DIR:?}/"* 2>/dev/null || true
        log_ok "Cleared frontend webroot contents: $FRONTEND_DIR/*"
        mark_removed "$FRONTEND_DIR/* (frontend SPA + runtime-config.js)"
    fi

    # sudoers + sysctl
    if [ -f /etc/sudoers.d/privycs ]; then
        rm -f /etc/sudoers.d/privycs 2>/dev/null || true
        log_ok "Removed /etc/sudoers.d/privycs"
        mark_removed "/etc/sudoers.d/privycs"
    fi
    if [ -f /etc/sysctl.d/99-privycs.conf ]; then
        rm -f /etc/sysctl.d/99-privycs.conf 2>/dev/null || true
        sysctl --system >/dev/null 2>&1 || true
        log_ok "Removed /etc/sysctl.d/99-privycs.conf (sysctl reloaded)"
        mark_removed "/etc/sysctl.d/99-privycs.conf"
    fi

    # /etc/hosts line added by install.sh start_services()
    if [ -n "${PRIVYCS_FQDN:-}" ] && grep -qE "^127\.0\.0\.1[[:space:]]+${PRIVYCS_FQDN}\b" /etc/hosts 2>/dev/null; then
        sed -i -E "/^127\.0\.0\.1[[:space:]]+${PRIVYCS_FQDN//./\\.}([[:space:]]|$)/d" /etc/hosts 2>/dev/null || true
        log_ok "Removed /etc/hosts entry for $PRIVYCS_FQDN"
        mark_removed "/etc/hosts entry (127.0.0.1 $PRIVYCS_FQDN)"
    fi

    # privycs-connect binary (installed by update.sh, not install.sh)
    local cpath
    cpath=$(command -v privycs-connect 2>/dev/null || echo "/usr/local/bin/privycs-connect")
    if [ -f "$cpath" ]; then
        rm -f "$cpath" 2>/dev/null || true
        log_ok "Removed privycs-connect binary ($cpath)"
        mark_removed "privycs-connect binary ($cpath)"
    fi

    # License terms the connect installer places next to the binary. The ones
    # under $PRIVYCS_HOME are already covered by the install-tree removal above.
    if [ -d /usr/local/share/doc/privycs-connect ]; then
        rm -rf /usr/local/share/doc/privycs-connect 2>/dev/null || true
        log_ok "Removed /usr/local/share/doc/privycs-connect"
        mark_removed "/usr/local/share/doc/privycs-connect"
    fi

    # The golang-migrate CLI is a generic third-party tool: leave it.
    if [ -x /usr/local/bin/migrate ]; then
        log_info "Leaving /usr/local/bin/migrate (generic golang-migrate tool)."
        mark_kept "/usr/local/bin/migrate (generic tool)"
    fi
}

# ============================================================================
# Step 7: PostgreSQL database + role + revert install.sh's pg edits
# ============================================================================

remove_database() {
    log_step "Removing PostgreSQL Database and Role"

    if [ "$KEEP_DB" = true ]; then
        log_info "Keeping database '$PRIVYCS_DB' and role '$PRIVYCS_USER' (--keep-db)"
        mark_kept "PostgreSQL database '$PRIVYCS_DB' + role '$PRIVYCS_USER'"
        return
    fi

    if ! command -v psql >/dev/null 2>&1; then
        log_warn "psql not found - skipping database removal."
        return
    fi
    if ! systemctl is-active --quiet postgresql 2>/dev/null; then
        systemctl start postgresql 2>/dev/null || true
        sleep 1
    fi

    # Terminate active connections, then drop the DB (FORCE for PG13+).
    sudo -u postgres psql -c \
        "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname='$PRIVYCS_DB' AND pid <> pg_backend_pid();" \
        >/dev/null 2>&1 || true
    sudo -u postgres psql -c "DROP DATABASE IF EXISTS $PRIVYCS_DB WITH (FORCE);" >/dev/null 2>&1 \
        || sudo -u postgres psql -c "DROP DATABASE IF EXISTS $PRIVYCS_DB;" >/dev/null 2>&1 || true
    sudo -u postgres psql -c "DROP ROLE IF EXISTS $PRIVYCS_USER;" >/dev/null 2>&1 || true
    log_ok "Dropped database '$PRIVYCS_DB' and role '$PRIVYCS_USER'"
    mark_removed "PostgreSQL database '$PRIVYCS_DB' + role '$PRIVYCS_USER'"

    # Revert install.sh's edits to SHARED PostgreSQL config (judgment call:
    # faithfully reverses install.sh; each step guarded; left intact with --keep-db).
    local pg_data
    pg_data=$(sudo -u postgres psql -t -c "SHOW data_directory;" 2>/dev/null | tr -d ' ')

    # pg_hba.conf privycs rule
    local pg_hba
    pg_hba=$(sudo -u postgres psql -t -c "SHOW hba_file;" 2>/dev/null | tr -d ' ')
    if [ -n "$pg_hba" ] && [ -f "$pg_hba" ]; then
        sed -i "/privycs.*$PRIVYCS_USER/d" "$pg_hba" 2>/dev/null || true
        log_ok "Removed privycs rule from pg_hba.conf"
        mark_removed "pg_hba.conf privycs auth rule"
    fi

    # postgresql.conf pg_cron lines added by install.sh
    local pg_conf
    pg_conf=$(sudo -u postgres psql -t -c "SHOW config_file;" 2>/dev/null | tr -d ' ')
    if [ -n "$pg_conf" ] && [ -f "$pg_conf" ]; then
        sed -i "/shared_preload_libraries = 'pg_cron'/d" "$pg_conf" 2>/dev/null || true
        sed -i "/cron.database_name = 'privycs'/d" "$pg_conf" 2>/dev/null || true
        log_ok "Removed pg_cron lines from postgresql.conf"
        mark_removed "postgresql.conf pg_cron lines"
    fi

    # SSL certs copied into the data dir + ALTER SYSTEM SSL settings
    if [ -n "$pg_data" ] && [ -f "$pg_data/server.crt" ]; then
        rm -f "$pg_data/server.crt" "$pg_data/server.key" 2>/dev/null || true
        sudo -u postgres psql -c "ALTER SYSTEM RESET ssl;" >/dev/null 2>&1 || true
        sudo -u postgres psql -c "ALTER SYSTEM RESET ssl_cert_file;" >/dev/null 2>&1 || true
        sudo -u postgres psql -c "ALTER SYSTEM RESET ssl_key_file;" >/dev/null 2>&1 || true
        log_ok "Removed privycs SSL certs from PG data dir + reset ssl settings"
        mark_removed "PostgreSQL SSL certs (data dir) + ALTER SYSTEM ssl reset"
    fi

    systemctl restart postgresql 2>/dev/null || true
    log_info "PostgreSQL server + package left installed (shared system service)."
    mark_kept "PostgreSQL server/package"
}

# ============================================================================
# Step 8: System user
# ============================================================================

remove_user() {
    log_step "Removing Privycs System User"

    if [ "$KEEP_USER" = true ]; then
        log_info "Keeping system user '$PRIVYCS_USER' (--keep-user)"
        mark_kept "system user '$PRIVYCS_USER'"
        return
    fi
    if id "$PRIVYCS_USER" >/dev/null 2>&1; then
        pkill -u "$PRIVYCS_USER" 2>/dev/null || true
        sleep 1
        userdel -r "$PRIVYCS_USER" 2>/dev/null || userdel "$PRIVYCS_USER" 2>/dev/null || true
        log_ok "Removed system user '$PRIVYCS_USER' (+ home)"
        mark_removed "system user '$PRIVYCS_USER' + /home/$PRIVYCS_USER"
    else
        log_info "System user '$PRIVYCS_USER' not present."
    fi
}

# ============================================================================
# Step 9: Certificates (opt-in: --purge-certs)
# ============================================================================

remove_certs() {
    log_step "Certificate Handling"

    if [ "$KEEP_CERTS" = true ]; then
        log_info "Keeping /etc/letsencrypt + privycs signing certs (default; use --purge-certs to remove)."
        log_info "This avoids Let's Encrypt rate limits when reinstalling."
        mark_kept "/etc/letsencrypt (LE certs) + privycs signing certs"
        return
    fi

    # Cloudflare credentials file. /etc/privycs is the current location; the
    # /etc/letsencrypt one is where installations before 0.9.5.85 kept it, so
    # both are cleaned up.
    for _cf in "$PRIVYCS_CONFIG/cloudflare.ini" /etc/letsencrypt/cloudflare.ini; do
        if [ -f "$_cf" ]; then
            rm -f "$_cf" 2>/dev/null || true
            log_ok "Removed $_cf"
            mark_removed "$_cf"
        fi
    done

    # The privycs LE lineage (live/archive/renewal). Only the FQDN lineage --
    # never the whole /etc/letsencrypt (it may host unrelated certs).
    if [ -n "${PRIVYCS_FQDN:-}" ]; then
        if command -v certbot >/dev/null 2>&1; then
            certbot delete --cert-name "$PRIVYCS_FQDN" --non-interactive 2>/dev/null || true
        fi
        rm -rf "/etc/letsencrypt/live/$PRIVYCS_FQDN" \
               "/etc/letsencrypt/archive/$PRIVYCS_FQDN" \
               "/etc/letsencrypt/renewal/$PRIVYCS_FQDN.conf" 2>/dev/null || true
        log_ok "Removed Let's Encrypt lineage for $PRIVYCS_FQDN"
        mark_removed "/etc/letsencrypt/{live,archive,renewal} for $PRIVYCS_FQDN"
    else
        log_warn "FQDN unknown - cannot target the LE lineage; left /etc/letsencrypt untouched."
    fi
}

# ============================================================================
# Step 10: OS packages + apt repos + CoreDNS binary (opt-in: --purge-packages)
# ============================================================================

purge_packages() {
    log_step "Purging OS Packages (--purge-packages)"
    # LOUD warning -- shown even with --yes (informational, does not block).
    log_warn "================================================================"
    log_warn " PACKAGE PURGE REQUESTED."
    log_warn " This removes postgresql, nginx, dnsmasq, strongSwan, CrowdSec,"
    log_warn " Suricata, WireGuard/AmneziaWG, certbot and their dependencies."
    log_warn " Purging postgresql/nginx/dnsmasq DESTROYS ALL of those daemons'"
    log_warn " SYSTEM-WIDE data and config -- NOT just Privycs's. Only safe on a"
    log_warn " box DEDICATED to Privycs. Any other site/database on this host"
    log_warn " WILL be lost."
    log_warn "================================================================"

    detect_pkg_manager

    # BUG GUARD: Debian's certbot package wipes the ENTIRE /etc/letsencrypt tree
    # (live certs included) in its postrm on `apt-get purge` -- this runs inside
    # dpkg, before any of our --keep-certs logic, so purging packages would delete
    # Let's Encrypt certificates the operator asked to keep (and burn LE rate
    # limits on the next install). When certs are being kept, snapshot the tree
    # before the purge and restore whatever the package removal destroyed.
    local le_snapshot=""
    if [ "$KEEP_CERTS" = true ] && [ -d /etc/letsencrypt ]; then
        le_snapshot="$(mktemp -d /tmp/privycs-le-keep.XXXXXX)"
        cp -a /etc/letsencrypt/. "$le_snapshot/" 2>/dev/null || true
    fi

    # Package list mirrors install.sh install_dependencies() + setup_database().
    # postgresql-contrib + the pg_cron package (postgresql-<ver>-cron) are
    # resolved dynamically since the version is host-specific.
    local pkgs="dnsmasq nginx postgresql postgresql-contrib \
        certbot python3-certbot-dns-cloudflare \
        wireguard wireguard-tools openresolv amneziawg-tools \
        strongswan strongswan-swanctl libcharon-extra-plugins \
        crowdsec crowdsec-firewall-bouncer-iptables \
        suricata"

    if [ "$PKG_FAMILY" = "debian" ]; then
        export DEBIAN_FRONTEND=noninteractive

        # Resolve the version-specific pg_cron package name if present.
        local pgver pgcron=""
        pgver=$(command -v pg_config >/dev/null 2>&1 && pg_config --version 2>/dev/null | grep -oE '[0-9]+' | head -1)
        [ -n "${pgver:-}" ] && pgcron="postgresql-${pgver}-cron"

        # Only purge packages that are actually installed (idempotent).
        local to_purge="" p
        for p in $pkgs $pgcron; do
            if dpkg -s "$p" >/dev/null 2>&1; then
                to_purge="$to_purge $p"
            fi
        done
        if [ -n "$to_purge" ]; then
            log_info "Purging:$to_purge"
            apt-get purge -y $to_purge 2>/dev/null || true
            apt-get autoremove --purge -y 2>/dev/null || true
            log_ok "Purged installed packages"
            mark_removed "OS packages:$to_purge"
        else
            log_info "None of the target packages are installed."
        fi

        # Remove apt repos/keyrings install.sh added (CrowdSec + AmneziaWG).
        local removed_src=false
        for f in /etc/apt/sources.list.d/crowdsec*.list \
                 /etc/apt/sources.list.d/*crowdsec*.list \
                 /etc/apt/sources.list.d/*amnezia*.list \
                 /etc/apt/keyrings/crowdsec*.gpg \
                 /etc/apt/keyrings/*amnezia*.gpg \
                 /usr/share/keyrings/crowdsec*.gpg \
                 /usr/share/keyrings/*amnezia*.gpg; do
            if [ -e "$f" ]; then
                rm -f "$f" 2>/dev/null || true
                removed_src=true
            fi
        done
        # AmneziaWG is sometimes added as a PPA; drop any matching list too.
        for f in /etc/apt/sources.list.d/*amnezia*.sources; do
            [ -e "$f" ] && { rm -f "$f" 2>/dev/null || true; removed_src=true; }
        done
        if [ "$removed_src" = true ]; then
            log_ok "Removed CrowdSec + AmneziaWG apt sources/keyrings"
            mark_removed "apt sources/keyrings (CrowdSec + AmneziaWG)"
            apt-get update -qq 2>/dev/null || true
        fi

    elif [ "$PKG_FAMILY" = "rhel" ]; then
        # dnf has no separate purge; `remove` drops the package. pg_cron on RHEL
        # is provided differently, so only the base set is targeted here.
        local to_remove="" p
        for p in $pkgs; do
            if rpm -q "$p" >/dev/null 2>&1; then
                to_remove="$to_remove $p"
            fi
        done
        if [ -n "$to_remove" ]; then
            log_info "Removing:$to_remove"
            dnf remove -y $to_remove 2>/dev/null || true
            log_ok "Removed installed packages"
            mark_removed "OS packages:$to_remove"
        else
            log_info "None of the target packages are installed."
        fi
        # CrowdSec yum repo (install.crowdsec.net) if present.
        if ls /etc/yum.repos.d/crowdsec*.repo >/dev/null 2>&1; then
            rm -f /etc/yum.repos.d/crowdsec*.repo 2>/dev/null || true
            log_ok "Removed CrowdSec yum repo"
            mark_removed "CrowdSec yum repo"
        fi
    else
        log_warn "Unknown package manager - skipping package purge."
        return
    fi

    # Restore any /etc/letsencrypt content the package purge destroyed (see the
    # certbot-postrm note above). Only refills what is now missing, so unrelated
    # certs and our own --purge-certs removals are left as-is.
    if [ -n "$le_snapshot" ] && [ -d "$le_snapshot" ]; then
        mkdir -p /etc/letsencrypt 2>/dev/null || true
        cp -a -n "$le_snapshot/." /etc/letsencrypt/ 2>/dev/null || true
        rm -rf "$le_snapshot" 2>/dev/null || true
        log_ok "Preserved /etc/letsencrypt across package purge (--keep-certs)"
        mark_kept "/etc/letsencrypt (restored after certbot purge)"
    fi

    # CoreDNS is a downloaded BINARY (not a package). The service unit + the
    # /etc/coredns config are already handled earlier; remove the binary here.
    local cd
    for cd in /usr/local/bin/coredns /usr/bin/coredns; do
        if [ -f "$cd" ]; then
            rm -f "$cd" 2>/dev/null || true
            log_ok "Removed CoreDNS binary ($cd)"
            mark_removed "CoreDNS binary ($cd)"
        fi
    done
}

# ============================================================================
# Final summary
# ============================================================================

print_summary() {
    echo ""
    echo -e "${GREEN}============================================================================${NC}"
    echo -e "${GREEN} Privycs Uninstall Complete${NC}"
    echo -e "${GREEN}============================================================================${NC}"
    echo ""
    echo -e "  ${CYAN}Removed:${NC}"
    if [ "${#REMOVED[@]}" -eq 0 ]; then
        echo "    (nothing found - box was already clean)"
    else
        for item in "${REMOVED[@]}"; do echo "    - $item"; done
    fi
    echo ""
    echo -e "  ${CYAN}Kept:${NC}"
    for item in "${KEPT[@]}"; do echo "    - $item"; done
    echo ""
    echo -e "${YELLOW}  To reinstall:${NC}"
    echo "    curl -fsSL https://github.com/hoep/privycs/releases/latest/download/install.sh \\"
    echo "      | sudo bash -s -- --fqdn vpn.example.com --yes"
    echo ""
    echo -e "${GREEN}============================================================================${NC}"
}

# ============================================================================
# Main
# ============================================================================

main() {
    check_root
    detect_fqdn
    print_plan
    confirm

    remove_services
    remove_vpn_interfaces
    if [ "$PURGE_NETWORK" = true ]; then
        purge_network_state
    else
        log_step "Skipping Aggressive Network Teardown"
        log_info "iptables / ip-rules / netns left intact (default). Use --purge-network to wipe."
        mark_kept "iptables / ip-rules / netns (use --purge-network to remove)"
    fi
    remove_dns_config
    remove_nginx_site
    remove_files
    remove_database
    remove_user
    remove_certs
    if [ "$PURGE_PACKAGES" = true ]; then
        # Runs LAST so services + the privycs DB are already gone before the
        # postgresql package (and its cluster) is removed.
        purge_packages
    else
        mark_kept "OS packages (postgresql/nginx/dnsmasq/strongSwan/... ; use --purge-packages)"
    fi
    print_summary
}

main "$@"
