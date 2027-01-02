#!/bin/bash
# ============================================================================
# Privycs Enterprise VPN Management Platform - Installation Script
# ============================================================================
# Supports: Debian 12+, Ubuntu 22.04+, RHEL 9+, CentOS Stream 9+, Rocky 9+
# Usage: curl -fsSL https://github.com/hoep/privycs/releases/latest/download/install.sh | sudo bash -s -- --fqdn vpn.example.com --yes
#    or: sudo bash install.sh --fqdn vpn.example.com --email admin@example.com --yes
# Options:
#   --token TOKEN    Optional: download from the token-protected mirror on
#                    www.privycs.com instead of the public GitHub release
#   --fqdn DOMAIN    Server FQDN (required, or prompted interactively)
#   --email EMAIL    Admin email (default: admin@FQDN)
#   --cf-token TOKEN  Cloudflare API token (creates DNS records + SSL certificates)
#   --cf-zone ZONE    Cloudflare Zone ID
#   --ip IP           IP address for DNS record (default: auto-detect public IP)
#   --yes / -y        Non-interactive mode (accept all defaults, install all protocols)
# ============================================================================

INSTALL_SCRIPT_VERSION="1.2.7"

set -e

# Move to a directory guaranteed to exist, so a now-deleted invoking CWD does not
# spam "getcwd: cannot access parent directories". All work uses absolute paths.
cd / 2>/dev/null || true

# --- Colors ---
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

# --- Defaults ---
PRIVYCS_USER="privycs"
PRIVYCS_HOME="/opt/privycs"
PRIVYCS_CONFIG="/etc/privycs"
PRIVYCS_LOG="/var/log/privycs"
PRIVYCS_DATA="/var/lib/privycs"
# PostgreSQL major version installed on RHEL/AlmaLinux (from PGDG, so pg_cron is
# available). On Debian the distro's default cluster is used instead.
PG_MAJOR="16"
DOWNLOAD_BASE_GITHUB="https://github.com/hoep/privycs/releases/latest/download"
DOWNLOAD_BASE_MIRROR="https://www.privycs.com/downloads"
DOWNLOAD_BASE="$DOWNLOAD_BASE_GITHUB"
FRONTEND_DIR="/var/www/html"
WEB_DIR="/var/www/privycs"
DOWNLOAD_TOKEN=""
CURL_AUTH=""
ARG_FQDN=""
ARG_EMAIL=""
ARG_CF_TOKEN=""
ARG_CF_ZONE=""
ARG_IP=""
ARG_NONINTERACTIVE=false

# --- Parse arguments ---
while [ $# -gt 0 ]; do
    case "$1" in
        --token)
            DOWNLOAD_TOKEN="$2"
            shift 2
            ;;
        --token=*)
            DOWNLOAD_TOKEN="${1#*=}"
            shift
            ;;
        --fqdn)
            ARG_FQDN="$2"
            shift 2
            ;;
        --fqdn=*)
            ARG_FQDN="${1#*=}"
            shift
            ;;
        --email)
            ARG_EMAIL="$2"
            shift 2
            ;;
        --email=*)
            ARG_EMAIL="${1#*=}"
            shift
            ;;
        --cf-token)
            ARG_CF_TOKEN="$2"
            shift 2
            ;;
        --cf-token=*)
            ARG_CF_TOKEN="${1#*=}"
            shift
            ;;
        --cf-zone)
            ARG_CF_ZONE="$2"
            shift 2
            ;;
        --cf-zone=*)
            ARG_CF_ZONE="${1#*=}"
            shift
            ;;
        --ip)
            ARG_IP="$2"
            shift 2
            ;;
        --ip=*)
            ARG_IP="${1#*=}"
            shift
            ;;
        --yes|-y)
            ARG_NONINTERACTIVE=true
            shift
            ;;
        *)
            shift
            ;;
    esac
done

# Download source. Public releases come from GitHub; a --token selects the
# token-protected mirror on www.privycs.com (the source every installation used
# before the GitHub releases), so existing commands keep working unchanged.
# PRIVYCS_DOWNLOAD_BASE overrides both. The token is only ever sent to the
# mirror: GitHub answers a request carrying unknown basic-auth credentials with
# 401 instead of serving the public file.
if [ -n "${PRIVYCS_DOWNLOAD_BASE:-}" ]; then
    DOWNLOAD_BASE="${PRIVYCS_DOWNLOAD_BASE%/}"
elif [ -n "$DOWNLOAD_TOKEN" ]; then
    DOWNLOAD_BASE="$DOWNLOAD_BASE_MIRROR"
fi
if [ -n "$DOWNLOAD_TOKEN" ] && [ "$DOWNLOAD_BASE" != "$DOWNLOAD_BASE_GITHUB" ]; then
    CURL_AUTH="-u dl:$DOWNLOAD_TOKEN"
fi

# --- Generated secrets ---
DB_PASSWORD=$(openssl rand -base64 24 | tr -d '/+=' | head -c 24)
JWT_SECRET=$(openssl rand -base64 48 | tr -d '/+=' | head -c 64)
# Master key is now auto-derived from /etc/machine-id (no manual config needed)
# The suffix gives every password the character classes the gateway asks for; the
# random part alone has no special character, and the account would be refused.
ADMIN_PASSWORD="$(openssl rand -base64 24 | tr -d '/+=' | head -c 16)-Pv7"
# Agent enrollment token: provisioned into BOTH the agent config and the DB so the
# local agent can authenticate on first start (and self-heal if its JWT is ever lost).
ENROLL_TOKEN=$(openssl rand -hex 32)

# Agent-update Ed25519 signing keypair. The gateway uses this to sign the
# agent binary it publishes to the fleet; every deployed agent pins the
# matching pubkey at build time. install.sh MUST generate this seed --
# the gateway refuses to start without it (fail-fast, instead of the old
# silent-regenerate that orphaned the fleet on accidental seed loss, see
# v0.9.0.3 incident). Portable extraction via openssl: for Ed25519, the
# 32-byte seed lives as the last 32 bytes of the PKCS#8 DER, and the
# 32-byte pubkey lives as the last 32 bytes of the SPKI DER.
AGENT_SIGNING_PEM=$(openssl genpkey -algorithm Ed25519 2>/dev/null)
AGENT_SIGNING_SEED=$(printf '%s' "$AGENT_SIGNING_PEM" | openssl pkey -outform DER 2>/dev/null | tail -c 32 | od -An -tx1 | tr -d ' \n')
AGENT_SIGNING_PUB=$(printf '%s' "$AGENT_SIGNING_PEM" | openssl pkey -pubout -outform DER 2>/dev/null | tail -c 32 | od -An -tx1 | tr -d ' \n')
unset AGENT_SIGNING_PEM
if [ -z "$AGENT_SIGNING_SEED" ] || [ ${#AGENT_SIGNING_SEED} -ne 64 ] \
   || [ -z "$AGENT_SIGNING_PUB" ] || [ ${#AGENT_SIGNING_PUB} -ne 64 ]; then
    echo "FATAL: failed to generate Ed25519 keypair via openssl (need both 64-hex seed and pubkey)" >&2
    exit 1
fi

# ============================================================================
# Helper Functions
# ============================================================================

log_info() { echo -e "${BLUE}[INFO]${NC} $1"; }
log_ok() { echo -e "${GREEN}[OK]${NC} $1"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
log_err() { echo -e "${RED}[ERROR]${NC} $1"; }
log_step() { echo -e "\n${CYAN}=== $1 ===${NC}"; }

# ----------------------------------------------------------------------------
# Shared helper: install the license terms next to the software.
# The Elastic License 2.0 requires that anyone who receives a copy of any part
# of the software also receives a copy of the terms, so they are fetched on
# every install and refreshed on every update. The gateway serves them from
# $PRIVYCS_HOME at /LICENSE and /NOTICE, which is where the privycs-connect
# installer gets them -- so a missing file here silently breaks that too.
# Identical to the copy in update.sh -- keep both in sync.
# ----------------------------------------------------------------------------
install_license_files() {
    local missing=0 f want
    for f in LICENSE NOTICE; do
        # "Not empty" is not good enough: a webserver whose SPA fallback answers
        # 200 with index.html would pass that check and we would install an HTML
        # page as the licence and report success. Require the known first line.
        case "$f" in
            LICENSE) want="Privycs" ;;
            NOTICE)  want="NOTICE" ;;
        esac
        if curl -fsSL $CURL_AUTH -o "$PRIVYCS_HOME/$f.tmp" "$DOWNLOAD_BASE/$f" 2>/dev/null \
           && [ -s "$PRIVYCS_HOME/$f.tmp" ] \
           && [ "$(head -1 "$PRIVYCS_HOME/$f.tmp")" = "$want" ]; then
            mv -f "$PRIVYCS_HOME/$f.tmp" "$PRIVYCS_HOME/$f"
            chmod 0644 "$PRIVYCS_HOME/$f"
        else
            rm -f "$PRIVYCS_HOME/$f.tmp"
            missing=1
        fi
    done
    if [ "$missing" -eq 0 ]; then
        log_ok "License terms installed to $PRIVYCS_HOME (LICENSE, NOTICE)"
    else
        log_warn "Could not fetch the license terms. Privycs is licensed under the"
        log_warn "Elastic License 2.0 with a supplemental term; the text is at"
        log_warn "https://github.com/hoep/privycs/blob/main/LICENSE"
    fi
}

# ----------------------------------------------------------------------------
# Agent binaries for remote sites, one per architecture.
#
# Remote agents install and self-update from this gateway: the enrollment
# script fetches <gateway>/downloads/privycs-agent-linux-<arch>, and the
# gateway serves /var/www/privycs/downloads/privycs-agent-linux-<arch>. When
# that file is missing it falls back to its OWN agent binary -- the gateway's
# architecture -- so an ARM site behind an amd64 gateway received an amd64
# agent. Placing both architectures here closes that gap.
#
# A binary that embeds this gateway's own update-signing public key was built
# on this server by `make` (the project's build host, whose downloads folder
# is also the public mirror). It is never replaced by a downloaded one.
# ----------------------------------------------------------------------------
install_agent_downloads() {
    local dir="${PRIVYCS_DOWNLOADS_DIR:-/var/www/privycs/downloads}"
    local pub="" a f
    if [ -s "$PRIVYCS_CONFIG/agent_signing_pub.key" ]; then
        pub=$(tr -d '[:space:]' < "$PRIVYCS_CONFIG/agent_signing_pub.key")
    fi
    mkdir -p "$dir" || { log_warn "Cannot create $dir -- remote agents get this gateway's own architecture only"; return 0; }
    for a in amd64 arm64; do
        f="privycs-agent-linux-$a"
        if [ -n "$pub" ] && [ -f "$dir/$f" ] && grep -qaF "$pub" "$dir/$f"; then
            log_info "$f was built on this server (embeds its signing key) -- keeping it"
            continue
        fi
        if fetch_verified_binary "$f" "$dir"; then
            log_ok "Agent for remote $a sites: $dir/$f"
        fi
    done
}

# ----------------------------------------------------------------------------
# privycs-connect binaries for every platform the gateway offers.
#
# install-connect.sh, update-connect.sh, `privycs-connect update` and the
# dashboard downloads all fetch the client from this gateway, which serves it
# from the connect-releases folder next to its own binary. Nothing filled that
# folder outside the project's build host, so on every other gateway each of
# those requests ended in "Binary not available".
# ----------------------------------------------------------------------------
install_connect_downloads() {
    local dir="$PRIVYCS_HOME/bin/connect-releases" f n=0
    mkdir -p "$dir" || { log_warn "Cannot create $dir -- privycs-connect cannot be installed from this gateway"; return 0; }
    for f in privycs-connect-linux-amd64 privycs-connect-linux-arm64 privycs-connect-linux-arm \
             privycs-connect-darwin-amd64 privycs-connect-darwin-arm64 \
             privycs-connect-windows-amd64.exe privycs-connect-windows-arm64.exe; do
        if fetch_verified_binary "$f" "$dir"; then
            n=$((n + 1))
        fi
    done
    log_ok "privycs-connect for remote devices: $n of 7 platforms in $dir"
}

# Make sure Suricata starts at boot and watches an interface this host has.
# RHEL-family packages leave the service disabled, and every package presets
# eth0, which does not exist on hosts naming it ens18 or enp1s0. Autostart is
# switched on once: whoever disables the service later keeps it disabled. An
# interface set up from the console (override.conf) or present here is kept.
ensure_suricata_service() {
    local yaml=/etc/suricata/suricata.yaml opts=/etc/sysconfig/suricata
    local mark=/etc/suricata/.privycs-autostart cur wan changed=0
    [ -f "$yaml" ] && systemctl cat suricata >/dev/null 2>&1 || return 0
    if [ ! -f /etc/systemd/system/suricata.service.d/override.conf ]; then
        wan=$( { ip -4 route show default; ip -6 route show default; } 2>/dev/null \
            | awk '!f {for (i = 1; i < NF; i++) if ($i == "dev") {print $(i + 1); f = 1; break}}') || wan=""
        cur=$(awk '/^af-packet:/ {s = 1; next} s && /^[a-z]/ {exit}
                   s && /^ *- interface:/ {print $3; exit}' "$yaml") || cur=""
        if [[ "$wan" =~ ^[A-Za-z0-9._-]+$ ]] && [[ "$cur" =~ ^[A-Za-z0-9._-]+$ ]] \
           && [ "$cur" != default ] && [ ! -e "/sys/class/net/$cur" ]; then
            sed -i "/^af-packet:/,/^ *- interface:/ s|^\( *- interface:\) .*|\1 $wan|" "$yaml"
            changed=1
        fi
        if [ -f "$opts" ] && [[ "$wan" =~ ^[A-Za-z0-9._-]+$ ]]; then
            cur=$(sed -n 's/^OPTIONS=.*-i  *\([A-Za-z0-9._-]*\).*/\1/p' "$opts" | head -1)
            if [ -n "$cur" ] && [ ! -e "/sys/class/net/$cur" ]; then
                sed -i "/^OPTIONS=/ s|-i  *$cur|-i $wan|" "$opts"
                changed=1
            fi
        fi
        if [ "$changed" = 1 ]; then log_ok "Suricata watches $wan"; fi
    fi
    if systemctl enable suricata >/dev/null 2>&1; then
        changed=1
        touch "$mark"
    else
        log_warn "Suricata could not be enabled -- run: systemctl enable suricata"
    fi
    # Loading the rules takes up to a minute; do not wait for it.
    if [ "$changed" = 1 ] && systemctl is-enabled --quiet suricata 2>/dev/null; then
        systemctl restart --no-block suricata 2>/dev/null || true
    fi
}

# fetch_verified_binary <name> <dir>: download $DOWNLOAD_BASE/<name> into
# <dir>/<name>, accepted only if it matches <name>.sha256. On any failure the
# current file stays and the function returns 1 (callers carry on).
fetch_verified_binary() {
    local f="$1" dir="$2" url expected actual
    url="$DOWNLOAD_BASE/$f"
    if ! curl -fsSL $CURL_AUTH -o "$dir/$f.new" "$url" 2>/dev/null; then
        rm -f "$dir/$f.new"
        log_warn "Could not download $f -- keeping the current one"
        return 1
    fi
    expected=$(curl -fsSL $CURL_AUTH "$url.sha256" 2>/dev/null | awk '{print $1}' || true)
    actual=$(sha256sum "$dir/$f.new" | awk '{print $1}')
    if [ -z "$expected" ] || [ "$expected" != "$actual" ]; then
        rm -f "$dir/$f.new"
        log_warn "Checksum check failed for $f -- keeping the current one"
        return 1
    fi
    chmod 0755 "$dir/$f.new"
    mv -f "$dir/$f.new" "$dir/$f"
    return 0
}

# ----------------------------------------------------------------------------
# Shared helper: ensure the golang-migrate CLI is present.
# Pinned version for reproducible installs. Sets MIGRATE_BIN on success.
# Identical to the copy in update.sh -- keep both in sync.
# Returns 0 (MIGRATE_BIN set) or 1 (could not obtain the CLI).
# ----------------------------------------------------------------------------
MIGRATE_VERSION="v4.18.2"
ensure_migrate_cli() {
    if command -v migrate >/dev/null 2>&1 && migrate -version >/dev/null 2>&1; then
        MIGRATE_BIN="$(command -v migrate)"
        return 0
    fi
    if [ -x /usr/local/bin/migrate ]; then
        MIGRATE_BIN="/usr/local/bin/migrate"
        return 0
    fi

    local arch os url tmp
    case "$(uname -m)" in
        x86_64) arch="amd64" ;;
        aarch64|arm64) arch="arm64" ;;
        *) log_warn "Unsupported architecture for migrate CLI: $(uname -m)"; return 1 ;;
    esac
    os="$(uname -s | tr '[:upper:]' '[:lower:]')"
    url="https://github.com/golang-migrate/migrate/releases/download/${MIGRATE_VERSION}/migrate.${os}-${arch}.tar.gz"

    log_info "Installing golang-migrate ${MIGRATE_VERSION} (${os}/${arch})..."
    tmp="$(mktemp -d)"
    if curl -fsSL "$url" -o "$tmp/migrate.tar.gz" 2>/dev/null \
        && tar -xzf "$tmp/migrate.tar.gz" -C "$tmp" 2>/dev/null \
        && [ -f "$tmp/migrate" ]; then
        mv "$tmp/migrate" /usr/local/bin/migrate
        chmod +x /usr/local/bin/migrate
        rm -rf "$tmp"
        MIGRATE_BIN="/usr/local/bin/migrate"
        return 0
    fi
    rm -rf "$tmp"
    log_warn "Could not download golang-migrate CLI from $url"
    return 1
}

# --- Non-interactive safety (curl | bash) ---
# When piped (curl | bash) the script is read from stdin, so an interactive
# `read` would consume the remaining script text and silently abort. If a
# controlling terminal exists, route prompts to it so piped installs still work;
# otherwise require --yes and fail loudly instead of breaking silently.
#
# The switch to the terminal happens at the start of main(), not here: bash
# reads a piped script one line at a time, so an `exec </dev/tty` at this
# point made it read the REST OF THE SCRIPT from the keyboard -- the install
# hung silently and anything typed ran as a root command.
STDIN_FROM_TTY=false
if [ "$ARG_NONINTERACTIVE" != true ]; then
    # Not "-e /dev/tty": the node exists even without a controlling terminal,
    # and redirecting from it then aborts the script.
    if { : </dev/tty; } 2>/dev/null; then
        STDIN_FROM_TTY=true
    else
        log_err "Non-interactive run detected (piped, no terminal) but --yes was not given."
        log_err "Re-run with --yes plus the required flags, e.g.:"
        log_err "  curl ... | sudo bash -s -- --fqdn FQDN --yes"
        exit 1
    fi
fi

check_root() {
    if [ "$EUID" -ne 0 ]; then
        log_err "This script must be run as root (use sudo)"
        exit 1
    fi
}

# ensure_dns guarantees name resolution works BEFORE any download. A box whose only
# resolver was the local dnsmasq/CoreDNS (e.g. right after `uninstall.sh --purge-packages`)
# is left with /etc/resolv.conf pointing at a dead 127.0.0.1, so every curl/apt then fails
# silently ("failed silent"). Fall back to public resolvers so the install can proceed.
ensure_dns() {
    if getent hosts www.privycs.com >/dev/null 2>&1; then
        return 0
    fi
    log_warn "DNS resolution is broken (no working resolver) -- setting public fallback (1.1.1.1 / 8.8.8.8)"
    rm -f /etc/resolv.conf
    printf 'nameserver 1.1.1.1\nnameserver 8.8.8.8\n' > /etc/resolv.conf
    if getent hosts www.privycs.com >/dev/null 2>&1; then
        log_ok "DNS restored via public fallback resolvers"
    else
        log_warn "DNS still failing after fallback -- downloads may not work (check network)"
    fi
}

detect_os() {
    if [ -f /etc/os-release ]; then
        . /etc/os-release
        OS_ID="$ID"
        OS_VERSION="$VERSION_ID"
        OS_NAME="$PRETTY_NAME"
    else
        log_err "Cannot detect operating system"
        exit 1
    fi

    case "$OS_ID" in
        debian|ubuntu|linuxmint)
            PKG_MANAGER="apt-get"
            PKG_INSTALL="apt-get install -y"
            PKG_UPDATE="apt-get update -qq"
            OS_FAMILY="debian"
            ;;
        rhel|centos|rocky|almalinux|fedora)
            PKG_MANAGER="dnf"
            PKG_INSTALL="dnf install -y"
            PKG_UPDATE="dnf makecache -q"
            OS_FAMILY="rhel"
            ;;
        *)
            log_err "Unsupported OS: $OS_ID. Supported: Debian, Ubuntu, RHEL, CentOS, Rocky, AlmaLinux"
            exit 1
            ;;
    esac

    ARCH=$(uname -m)
    case "$ARCH" in
        x86_64) ARCH_GO="amd64" ;;
        aarch64) ARCH_GO="arm64" ;;
        *) log_err "Unsupported architecture: $ARCH"; exit 1 ;;
    esac

    log_ok "Detected: $OS_NAME ($OS_FAMILY/$ARCH_GO)"
    log_info "Install script version: $INSTALL_SCRIPT_VERSION"
}

prompt_yes_no() {
    local prompt="$1"
    local default="${2:-y}"
    local answer
    if [ "$default" = "y" ]; then
        read -p "$(echo -e "${CYAN}$prompt [Y/n]:${NC} ")" answer
        answer="${answer:-y}"
    else
        read -p "$(echo -e "${CYAN}$prompt [y/N]:${NC} ")" answer
        answer="${answer:-n}"
    fi
    [[ "$answer" =~ ^[Yy] ]]
}

prompt_input() {
    local prompt="$1"
    local default="$2"
    local answer
    if [ -n "$default" ]; then
        read -p "$(echo -e "${CYAN}$prompt [$default]:${NC} ")" answer
        echo "${answer:-$default}"
    else
        read -p "$(echo -e "${CYAN}$prompt:${NC} ")" answer
        echo "$answer"
    fi
}

# ============================================================================
# Step 1: Collect User Input
# ============================================================================

collect_input() {
    log_step "Privycs Installation Configuration"

    echo -e "${GREEN}"
    echo "  ____       _                       "
    echo " |  _ \ _ __(_)_   _  ___ ___       "
    echo " | |_) | '__| \ \ / / / __/ __|      "
    echo " |  __/| |  | |\ V / | (__\__ \      "
    echo " |_|   |_|  |_| \_/   \___|___/      "
    echo ""
    echo " Enterprise VPN Management Platform   "
    echo -e "${NC}"

    # FQDN - from argument or interactive prompt
    if [ -n "$ARG_FQDN" ]; then
        PRIVYCS_FQDN="$ARG_FQDN"
        log_info "FQDN: $PRIVYCS_FQDN (from --fqdn argument)"
    else
        PRIVYCS_FQDN=$(prompt_input "Server FQDN (e.g., vpn.example.com)" "")
    fi
    if [ -z "$PRIVYCS_FQDN" ]; then
        log_err "FQDN is required. Use --fqdn <domain> for non-interactive mode."
        exit 1
    fi

    # Admin email - from argument or interactive prompt
    if [ -n "$ARG_EMAIL" ]; then
        ADMIN_EMAIL="$ARG_EMAIL"
        log_info "Admin email: $ADMIN_EMAIL (from --email argument)"
    else
        ADMIN_EMAIL=$(prompt_input "Admin email address" "admin@${PRIVYCS_FQDN}")
    fi

    # Cloudflare - use CLI args if provided, otherwise prompt
    USE_CLOUDFLARE=false
    if [ -n "$ARG_CF_TOKEN" ]; then
        USE_CLOUDFLARE=true
        CF_API_TOKEN="$ARG_CF_TOKEN"
        CF_ZONE_ID="$ARG_CF_ZONE"
        log_info "Cloudflare: configured from --cf-token argument (zone: ${CF_ZONE_ID:-auto-detect})"
    elif [ "$ARG_NONINTERACTIVE" = true ]; then
        log_info "Skipping Cloudflare setup (no --cf-token provided)"
    else
        echo ""
        if prompt_yes_no "Configure Cloudflare DNS for automatic SSL certificates?" "y"; then
            USE_CLOUDFLARE=true
            CF_API_TOKEN=$(prompt_input "Cloudflare API Token (DNS edit permission)" "")
            if [ -z "$CF_API_TOKEN" ]; then
                log_warn "Cloudflare API token missing - SSL will need manual setup"
                USE_CLOUDFLARE=false
            else
                CF_ZONE_ID=$(prompt_input "Cloudflare Zone ID (leave empty to auto-detect)" "")
            fi
        fi
    fi

    # VPN protocols - install all in non-interactive mode
    INSTALL_WIREGUARD=false
    INSTALL_AMNEZIAWG=false
    INSTALL_OPENVPN=false
    INSTALL_STRONGSWAN=false
    if [ "$ARG_NONINTERACTIVE" = true ]; then
        INSTALL_WIREGUARD=true
        INSTALL_AMNEZIAWG=true
        INSTALL_OPENVPN=true
        INSTALL_STRONGSWAN=true
        log_info "Installing all VPN protocols (non-interactive mode)"
    else
        echo ""
        log_info "VPN Protocol Selection:"
        prompt_yes_no "  Install WireGuard?" "y" && INSTALL_WIREGUARD=true
        prompt_yes_no "  Install AmneziaWG (obfuscated WireGuard, DPI bypass)?" "y" && INSTALL_AMNEZIAWG=true
        prompt_yes_no "  Install OpenVPN?" "y" && INSTALL_OPENVPN=true
        prompt_yes_no "  Install strongSwan (IPSec/IKEv2)?" "y" && INSTALL_STRONGSWAN=true
    fi

    # Security tools - install all in non-interactive mode
    INSTALL_CROWDSEC=false
    INSTALL_SURICATA=false
    if [ "$ARG_NONINTERACTIVE" = true ]; then
        INSTALL_CROWDSEC=true
        INSTALL_SURICATA=true
    else
        echo ""
        log_info "Security Tools:"
        prompt_yes_no "  Install CrowdSec (behavioral threat detection)?" "y" && INSTALL_CROWDSEC=true
        prompt_yes_no "  Install Suricata (IDS/IPS)?" "y" && INSTALL_SURICATA=true
    fi

    # Summary
    echo ""
    log_step "Installation Summary"
    echo "  FQDN:        $PRIVYCS_FQDN"
    echo "  Admin:       $ADMIN_EMAIL"
    echo "  Cloudflare:  $([ "$USE_CLOUDFLARE" = true ] && echo 'Yes' || echo 'No')"
    echo "  WireGuard:   $([ "$INSTALL_WIREGUARD" = true ] && echo 'Yes' || echo 'No')"
    echo "  AmneziaWG:   $([ "$INSTALL_AMNEZIAWG" = true ] && echo 'Yes' || echo 'No')"
    echo "  OpenVPN:     $([ "$INSTALL_OPENVPN" = true ] && echo 'Yes' || echo 'No')"
    echo "  strongSwan:  $([ "$INSTALL_STRONGSWAN" = true ] && echo 'Yes' || echo 'No')"
    echo "  CrowdSec:    $([ "$INSTALL_CROWDSEC" = true ] && echo 'Yes' || echo 'No')"
    echo "  Suricata:    $([ "$INSTALL_SURICATA" = true ] && echo 'Yes' || echo 'No')"
    echo ""

    if [ "$ARG_NONINTERACTIVE" = true ]; then
        log_info "Proceeding automatically (non-interactive mode)"
    else
        if ! prompt_yes_no "Proceed with installation?" "y"; then
            log_info "Installation cancelled"
            exit 0
        fi
    fi
}

# Make sure the CrowdSec firewall bouncer has a real API key and runs. Its
# package normally registers itself; if it could not (key still the
# placeholder), register it here. The key is written to the config only,
# never printed.
ensure_crowdsec_bouncer_key() {
    local cfg=/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml
    [ -f "$cfg" ] || { log_warn "CrowdSec bouncer config missing ($cfg)"; return 0; }
    if grep -qE '^api_key:[[:space:]]*(<API_KEY>|\$\{?API_KEY\}?)?[[:space:]]*$' "$cfg"; then
        local key
        key=$(cscli bouncers add "crowdsec-firewall-bouncer-$(date +%s)" -o raw 2>/dev/null | tail -1) || key=""
        if [ -z "$key" ] || ! [[ "$key" =~ ^[A-Za-z0-9+/=_-]+$ ]]; then
            log_warn "Could not register the CrowdSec firewall bouncer - bans will not be enforced"
            return 0
        fi
        sed -i "s|^api_key:.*|api_key: ${key}|" "$cfg"
        log_info "CrowdSec firewall bouncer registered"
    fi
    systemctl enable crowdsec-firewall-bouncer >/dev/null 2>&1 || true
    systemctl restart crowdsec-firewall-bouncer 2>/dev/null \
        || log_warn "CrowdSec firewall bouncer did not start - check: journalctl -u crowdsec-firewall-bouncer"
}

# ============================================================================
# Step 2: Install System Dependencies
# ============================================================================

install_dependencies() {
    log_step "Installing System Dependencies"

    export DEBIAN_FRONTEND=noninteractive

    $PKG_UPDATE

    if [ "$OS_FAMILY" = "debian" ]; then
        $PKG_INSTALL \
            curl wget ca-certificates gnupg lsb-release \
            iproute2 iptables ipset conntrack \
            iputils-ping dnsutils net-tools \
            openssl sudo bash jq tar gzip \
            cron logrotate procps psmisc util-linux \
            dnsmasq nginx \
            postgresql postgresql-contrib \
            certbot python3-certbot-dns-cloudflare \
            coreutils hostname kmod \
            cifs-utils nfs-common sshfs

    elif [ "$OS_FAMILY" = "rhel" ]; then
        $PKG_INSTALL epel-release 2>/dev/null || true

        # PostgreSQL from PGDG, NOT the AppStream module -- the module has no
        # pg_cron (which the app requires) and PGDG's pg_cron_<ver> is built
        # against PGDG's postgresql<ver>. The AppStream module MUST be disabled
        # first or dnf silently installs the AppStream build instead.
        EL_MAJOR=$(rpm -E %rhel 2>/dev/null || echo "${OS_VERSION%%.*}")
        # One failed download must not leave a system without PostgreSQL that
        # stops minutes later with a message about a missing unit.
        for _try in 1 2 3 4 5; do
            rpm -q pgdg-redhat-repo >/dev/null 2>&1 && break
            [ "$_try" -gt 1 ] && sleep 10
            $PKG_INSTALL "https://download.postgresql.org/pub/repos/yum/reporpms/EL-${EL_MAJOR}-$(uname -m)/pgdg-redhat-repo-latest.noarch.rpm" || true
        done
        # PGDG builds its URLs from $releasever_major.$releasever_minor. CentOS
        # Stream has no minor release, so every PGDG repo resolved to
        # "rhel-9.-x86_64" (404) and, with one repo unreachable, every later dnf
        # call in this script failed. PGDG serves the same tree without a minor.
        if [ "$OS_ID" = "centos" ] && [ -f /etc/yum.repos.d/pgdg-redhat-all.repo ]; then
            sed -i 's/\$releasever_major\.\$releasever_minor/$releasever_major/g' \
                /etc/yum.repos.d/pgdg-redhat-all.repo
        fi
        dnf -qy module disable postgresql 2>/dev/null || true
        for _try in 1 2 3; do
            [ "$_try" -gt 1 ] && sleep 10
            $PKG_INSTALL "postgresql${PG_MAJOR}-server" "postgresql${PG_MAJOR}-contrib" "pg_cron_${PG_MAJOR}" && break
        done
        if ! rpm -q "postgresql${PG_MAJOR}-server" >/dev/null 2>&1; then
            log_err "PostgreSQL ${PG_MAJOR} could not be installed from download.postgresql.org (see the messages above)."
            log_err "Check the connection of this server and run the installer again."
            exit 1
        fi
        # PGDG installs versioned binaries under /usr/pgsql-<ver>/bin, which is not
        # on PATH (nor sudo's secure_path). Symlink the tools the installer calls
        # bare into /usr/local/bin so psql/pg_config resolve everywhere.
        for _b in psql pg_config pg_dump pg_restore createdb createuser; do
            ln -sf "/usr/pgsql-${PG_MAJOR}/bin/${_b}" "/usr/local/bin/${_b}" 2>/dev/null || true
        done

        $PKG_INSTALL \
            curl wget ca-certificates gnupg \
            iproute iptables ipset conntrack-tools \
            iputils bind-utils net-tools \
            openssl sudo bash jq tar gzip \
            cronie logrotate procps-ng psmisc util-linux \
            dnsmasq nginx \
            certbot python3-certbot-dns-cloudflare \
            hostname kmod \
            cifs-utils nfs-utils sshfs
        # coreutils is deliberately not listed: it is always present, and minimal
        # and cloud images ship coreutils-single, which conflicts with the full
        # package -- naming it fails the whole transaction above.
    fi

    # Runs the hourly log rotation. The RHEL package does not start it.
    if [ "$OS_FAMILY" = "rhel" ]; then
        systemctl enable --now crond >/dev/null 2>&1 || true
    else
        systemctl enable --now cron >/dev/null 2>&1 || true
    fi

    # DKMS build toolchain -- a first-class prerequisite so any out-of-tree kernel
    # module (AmneziaWG always; WireGuard when the kernel has no built-in module)
    # can build regardless of VPN-install ordering or success. Best-effort on
    # kernel headers: the exact running-kernel package is not always in the repos
    # (kernel updated but not rebooted), and that must never abort the install.
    # In a container (LXC, Docker) the kernel is the host's: modules cannot be
    # built or loaded here, so its headers are neither available nor useful.
    if systemd-detect-virt --container -q 2>/dev/null; then
        log_info "Container detected: kernel modules come from the host, skipping kernel headers"
    elif [ "$OS_FAMILY" = "debian" ]; then
        $PKG_INSTALL build-essential dkms 2>/dev/null || log_warn "build-essential/dkms install had issues"
        $PKG_INSTALL "linux-headers-$(uname -r)" 2>/dev/null || log_warn "linux-headers-$(uname -r) unavailable; DKMS modules may need matching headers"
        # Best-effort headers METAPACKAGE so a future kernel upgrade pulls matching
        # headers and DKMS auto-rebuilds out-of-tree modules on the new kernel.
        # Warn-only: minimal/offline mirrors may lack it and it must never abort.
        case "$(uname -r)" in
            *-pve) _hdr_meta="proxmox-default-headers" ;;
            *)
                if [ -r /etc/os-release ] && [ "$(. /etc/os-release && echo "${ID:-}")" = "ubuntu" ]; then
                    _hdr_meta="linux-headers-generic"
                else
                    _hdr_meta="linux-headers-$(dpkg --print-architecture)"
                fi
                ;;
        esac
        $PKG_INSTALL "$_hdr_meta" 2>/dev/null || log_warn "headers metapackage $_hdr_meta unavailable; DKMS auto-rebuild on future kernels may lag"
    elif [ "$OS_FAMILY" = "rhel" ]; then
        $PKG_INSTALL dkms gcc make 2>/dev/null || log_warn "dkms/gcc/make install had issues (is EPEL reachable?)"
        $PKG_INSTALL "kernel-devel-$(uname -r)" 2>/dev/null || $PKG_INSTALL kernel-devel 2>/dev/null || log_warn "kernel-devel unavailable; DKMS modules may need matching headers"
    fi

    log_ok "Base dependencies installed"

    # VPN packages
    if [ "$INSTALL_WIREGUARD" = true ]; then
        log_info "Installing WireGuard..."
        $PKG_INSTALL wireguard wireguard-tools openresolv 2>/dev/null || $PKG_INSTALL wireguard-tools openresolv 2>/dev/null || $PKG_INSTALL wireguard-tools
        # resolvconf is required by wg-quick for DNS configuration
        which resolvconf >/dev/null 2>&1 || $PKG_INSTALL openresolv 2>/dev/null || true
        log_ok "WireGuard installed"
    fi

    if [ "$INSTALL_AMNEZIAWG" = true ]; then
        log_info "Installing AmneziaWG (obfuscated WireGuard)..."
        # Embedded verbatim copy of scripts/install_amneziawg.sh so this installer
        # stays self-contained (curl|bash, no repo checkout, no extra download/publish
        # step). Distro-aware: Ubuntu PPA / Fedora COPR, DKMS kernel module on hosts,
        # tools-only in containers; idempotent and self-elevating. Non-fatal on failure
        # (e.g. missing kernel headers) so the install completes; the agent then runs
        # without AWG support. KEEP IN SYNC with scripts/install_amneziawg.sh.
        awg_installer="$(mktemp /tmp/privycs-install-amneziawg.XXXXXX.sh)"
        cat > "$awg_installer" << 'PRIVYCS_AMNEZIAWG_INSTALLER_EOF'
#!/usr/bin/env bash
#
# install_amneziawg.sh
#
# Distro-aware AmneziaWG installer for Privycs.
#
# AWG is a WireGuard fork that adds DPI-bypass obfuscation while keeping
# the underlying crypto identical. The kernel module must be loaded on
# the host (LXC containers share the host kernel and cannot load modules
# themselves), the userspace tools (awg, awg-quick) can run anywhere.
#
# Modes (auto-detected):
#
#   host                — bare metal or VM. Installs amneziawg-dkms +
#                         amneziawg-tools, build deps, kernel headers.
#                         Verifies the module loads.
#
#   container           — LXC (or any environment that does not own its
#                         kernel). Installs only amneziawg-tools and
#                         verifies that the host kernel already has the
#                         amneziawg module loaded. If not, exits 3 and
#                         tells the operator to run this script on the
#                         host first.
#
# Supported distros: Ubuntu, Debian (incl. Proxmox VE), Fedora, RHEL,
# CentOS Stream, Rocky, AlmaLinux. The Amnezia upstream only publishes
# an Ubuntu PPA and a Fedora COPR; for Debian / Proxmox we point at the
# Ubuntu jammy PPA which is the most ABI-compatible target. The user-
# space build links libc only and runs across glibc versions forward.
#
# Idempotency: this script can be re-run on the same host without harm.
# All apt / dnf operations are conditional, the keyring is overwritten
# in-place, the source list is rewritten verbatim. Exit codes:
#
#   0   success — module loaded (host) or visible from container
#   1   missing prerequisite (no kernel headers, unsupported distro)
#   2   DKMS build failed — see /var/lib/dkms/amneziawg/*/build/make.log
#   3   container mode but host has no amneziawg module loaded
#   4   user is not root and sudo is not available

set -euo pipefail

readonly AMNEZIA_GPG_KEY_ID="57290828"
readonly AMNEZIA_GPG_KEYRING="/etc/apt/keyrings/amnezia.gpg"
readonly AMNEZIA_APT_LIST="/etc/apt/sources.list.d/amnezia.list"
readonly AMNEZIA_PPA_SUITE="jammy"
readonly AMNEZIA_PPA_URL="https://ppa.launchpadcontent.net/amnezia/ppa/ubuntu"
readonly FEDORA_COPR="amneziavpn/amneziawg"
readonly MODULE_LOAD_FILE="/etc/modules-load.d/amneziawg.conf"

log()  { printf '[install_amneziawg] %s\n' "$*"; }
warn() { printf '[install_amneziawg] WARN: %s\n' "$*" >&2; }
die()  { printf '[install_amneziawg] ERROR: %s\n' "$*" >&2; exit "${2:-1}"; }

# ---------------------------------------------------------------------------
# Privilege handling — script needs root for apt/dnf, modprobe, file writes.
# Re-exec via sudo if available and we are not yet root.

require_root() {
    if [ "$(id -u)" -eq 0 ]; then
        return 0
    fi
    if command -v sudo >/dev/null 2>&1; then
        log "Re-executing under sudo..."
        exec sudo --preserve-env=PATH -- "$0" "$@"
    fi
    die "Must run as root or via sudo." 4
}

# ---------------------------------------------------------------------------
# Environment detection.

detect_runtime() {
    # Returns "container" if running inside an LXC / lxc / docker container
    # that does not own its kernel, "host" otherwise.
    local virt
    virt="$(systemd-detect-virt --container 2>/dev/null || echo none)"
    case "$virt" in
        none) echo "host" ;;
        *)    echo "container" ;;
    esac
}

detect_distro() {
    # Returns "ubuntu" | "debian" | "fedora" | "rhel" | "unsupported".
    if [ ! -r /etc/os-release ]; then
        echo "unsupported"
        return
    fi
    # shellcheck disable=SC1091
    . /etc/os-release
    case "${ID:-}" in
        ubuntu) echo "ubuntu" ;;
        debian) echo "debian" ;;
        fedora) echo "fedora" ;;
        rhel|centos|rocky|almalinux) echo "rhel" ;;
        *)
            # Proxmox VE reports ID=debian via /etc/os-release.
            # Treat any debian-derivative as debian.
            case "${ID_LIKE:-}" in
                *debian*) echo "debian" ;;
                *rhel*|*fedora*) echo "rhel" ;;
                *) echo "unsupported" ;;
            esac
            ;;
    esac
}

is_proxmox_kernel() {
    # Proxmox VE kernels are named <ver>-pve. Headers package is named
    # proxmox-headers-<ver>-pve, NOT linux-headers-*.
    [[ "$(uname -r)" == *-pve ]]
}

headers_pkg_for_kernel() {
    # Echoes the headers package name appropriate for the running kernel
    # on Debian/Ubuntu. Only meaningful when distro family is debian.
    if is_proxmox_kernel; then
        echo "proxmox-headers-$(uname -r)"
    else
        echo "linux-headers-$(uname -r)"
    fi
}

headers_meta_for_kernel() {
    # Echoes the headers METAPACKAGE that tracks the kernel series forward, so
    # a future kernel upgrade pulls matching headers and DKMS auto-rebuilds AWG
    # on the new kernel. Unlike headers_pkg_for_kernel (pinned to the running
    # kernel for the immediate build), this follows future kernels. Only
    # meaningful when distro family is debian.
    if is_proxmox_kernel; then
        echo "proxmox-default-headers"
        return
    fi
    local id=""
    if [ -r /etc/os-release ]; then
        # shellcheck disable=SC1091
        id="$(. /etc/os-release && echo "${ID:-}")"
    fi
    if [ "$id" = "ubuntu" ]; then
        echo "linux-headers-generic"
    else
        echo "linux-headers-$(dpkg --print-architecture)"
    fi
}

# ---------------------------------------------------------------------------
# Per-distro repo setup. These functions are idempotent.

setup_repo_debian() {
    # Modern keyring style — no apt-key, which Debian 12+ removed entirely.
    log "Setting up Amnezia apt repository (Ubuntu PPA, suite=$AMNEZIA_PPA_SUITE)..."
    install -d -m 0755 /etc/apt/keyrings

    apt-get update -qq || true
    apt-get install -y --no-install-recommends gnupg2 ca-certificates curl

    # Fetch the PPA signing key from keyserver.ubuntu.com and dearmor it.
    # The 0x prefix is required by the lookup endpoint.
    curl -fsSL \
        "https://keyserver.ubuntu.com/pks/lookup?op=get&search=0x${AMNEZIA_GPG_KEY_ID}" \
        | gpg --dearmor --yes -o "$AMNEZIA_GPG_KEYRING"
    chmod 0644 "$AMNEZIA_GPG_KEYRING"

    cat > "$AMNEZIA_APT_LIST" <<EOF
# AmneziaWG — managed by privycs/scripts/install_amneziawg.sh
# Pinned to suite=$AMNEZIA_PPA_SUITE for forward-compatibility on Debian
# Trixie / Proxmox 9. Do not hand-edit; re-run the installer to refresh.
deb [signed-by=$AMNEZIA_GPG_KEYRING] $AMNEZIA_PPA_URL $AMNEZIA_PPA_SUITE main
EOF

    apt-get update -qq
}

setup_repo_fedora() {
    log "Enabling Amnezia COPR ($FEDORA_COPR)..."
    if ! command -v dnf >/dev/null 2>&1; then
        die "dnf not found — required for Fedora/RHEL install path."
    fi
    if ! dnf -y install dnf-plugins-core >/dev/null 2>&1; then
        warn "dnf-plugins-core install failed; copr enable may also fail."
    fi
    # The COPR has no epel-10 / rhel-10 chroot; on EL10+ dnf auto-detects epel-10,
    # 'copr enable' errors ("repository epel-10-x86_64 does not exist") and writes
    # NO repo file. Enable the native CentOS Stream 10 chroot explicitly -- it is
    # binary-compatible with AlmaLinux/RHEL 10. EL8/9 auto-detect works as-is.
    local el_major
    el_major="$(rpm -E %rhel 2>/dev/null || echo 0)"
    if [ "$el_major" -ge 10 ] 2>/dev/null; then
        log "EL$el_major: enabling $FEDORA_COPR centos-stream-${el_major}-$(uname -m) chroot"
        dnf -y copr enable "$FEDORA_COPR" "centos-stream-${el_major}-$(uname -m)" \
            || dnf -y copr enable "$FEDORA_COPR"
    else
        dnf -y copr enable "$FEDORA_COPR"
    fi
}

# ---------------------------------------------------------------------------
# Install paths.

install_host_debian() {
    log "Installing build prerequisites (gcc, dkms, kernel headers)..."
    local headers_pkg headers_meta
    headers_pkg="$(headers_pkg_for_kernel)"
    headers_meta="$(headers_meta_for_kernel)"

    # build-essential pulls gcc + make + libc-dev. dwarves provides pahole
    # for BTF generation (silences a DKMS warning, otherwise harmless).
    apt-get install -y --no-install-recommends \
        build-essential dkms dwarves "$headers_pkg" \
        || die "Failed to install build prerequisites. Is $headers_pkg available for this kernel?" 1

    # Best-effort: also pull the headers METAPACKAGE so a future kernel upgrade
    # drags in matching headers and DKMS auto-rebuilds AWG on the new kernel.
    # Warn-only — minimal/offline mirrors may lack it, and the pinned install
    # above already covers the running kernel for the immediate build.
    apt-get install -y --no-install-recommends "$headers_meta" \
        || log "warn: headers metapackage $headers_meta unavailable — DKMS auto-rebuild on future kernels may lag"

    setup_repo_debian
    log "Installing amneziawg-dkms + amneziawg-tools..."
    if ! apt-get install -y --no-install-recommends amneziawg-dkms amneziawg-tools; then
        die "DKMS build failed. Inspect /var/lib/dkms/amneziawg/*/build/make.log" 2
    fi
}

install_host_fedora() {
    setup_repo_fedora
    log "Installing development tools, dkms, kernel-devel..."
    # dkms lives in EPEL -- enable it before pulling build deps, or the whole
    # AWG install aborts here ('dkms: command not found', no kernel module built).
    dnf -y install epel-release >/dev/null 2>&1 || true
    dnf -y install gcc make dkms \
        || die "Failed to install build prerequisites (gcc/make/dkms). Is EPEL reachable?" 1
    # DKMS needs kernel headers matching the RUNNING kernel. The exact-version
    # package is not always in the repos (kernel updated but not rebooted), so try
    # the exact match, then fall back to the generic kernel-devel.
    if ! dnf -y install "kernel-devel-$(uname -r)"; then
        warn "kernel-devel-$(uname -r) unavailable; installing generic kernel-devel (a reboot may be needed to match the running kernel)."
        dnf -y install kernel-devel || die "Failed to install kernel-devel." 1
    fi

    # The amneziawg-dkms pre_build downloads the kernel source via dnf, which may
    # need to import repo GPG keys -- an interactive 'Is this ok [y/N]' prompt in
    # the non-TTY DKMS build hangs forever (observed on EL10 with PGDG repos
    # enabled). Pre-import all known repo keys so the source download runs
    # unattended.
    rpm --import /etc/pki/rpm-gpg/* 2>/dev/null || true

    log "Installing amneziawg-dkms + amneziawg-tools..."
    if ! dnf -y install amneziawg-dkms amneziawg-tools; then
        die "DKMS build failed. Inspect /var/lib/dkms/amneziawg/*/build/make.log" 2
    fi
}

install_container_debian() {
    setup_repo_debian
    log "Installing amneziawg-tools (userspace only — no kernel module in container)..."
    apt-get install -y --no-install-recommends amneziawg-tools
}

install_container_fedora() {
    setup_repo_fedora
    log "Installing amneziawg-tools (userspace only)..."
    dnf -y install amneziawg-tools
}

# ---------------------------------------------------------------------------
# Verification.

verify_host() {
    log "Loading amneziawg kernel module..."
    if ! modprobe amneziawg; then
        die "modprobe amneziawg failed even though the package installed. Check 'dmesg | tail'." 2
    fi
    if ! lsmod | grep -q '^amneziawg '; then
        die "Module loaded but not visible in lsmod. Inconsistent kernel state." 2
    fi

    # Persist auto-load across reboots so the module is available before
    # the agent restarts an awg-quick@-unit.
    echo amneziawg > "$MODULE_LOAD_FILE"
    chmod 0644 "$MODULE_LOAD_FILE"

    log "Module loaded. Userspace binaries:"
    awg --version || true
    awg-quick --help 2>&1 | head -1 || true

    log "Done. Server-side ready for AmneziaWG interfaces."
}

verify_container() {
    if ! command -v awg >/dev/null 2>&1 || ! command -v awg-quick >/dev/null 2>&1; then
        die "amneziawg-tools install completed but awg/awg-quick are not on PATH." 1
    fi

    # The container shares the host kernel — so the kernel module must
    # already be loaded on the host. We cannot modprobe from inside an
    # unprivileged LXC. Best signal: try `awg show` and look at result.
    log "Userspace tools installed. Probing host kernel module..."
    if awg show >/dev/null 2>&1; then
        log "Done. Container can use AWG via host kernel module."
        return 0
    fi

    warn "Could not confirm host has amneziawg loaded."
    warn "Run this script ON THE HOST first, then re-run inside the container."
    exit 3
}

# ---------------------------------------------------------------------------
# Main.

main() {
    require_root "$@"

    local distro runtime
    distro="$(detect_distro)"
    runtime="$(detect_runtime)"

    log "Distro: $distro    Runtime: $runtime    Kernel: $(uname -r)"

    case "$distro" in
        unsupported)
            die "Unsupported distribution. AWG requires Ubuntu, Debian (incl. Proxmox), Fedora, or RHEL-family." 1
            ;;
    esac

    case "$runtime:$distro" in
        host:ubuntu|host:debian)      install_host_debian      ;;
        host:fedora|host:rhel)        install_host_fedora      ;;
        container:ubuntu|container:debian) install_container_debian ;;
        container:fedora|container:rhel)   install_container_fedora ;;
        *) die "Unhandled runtime/distro combination: $runtime:$distro" 1 ;;
    esac

    case "$runtime" in
        host)      verify_host      ;;
        container) verify_container ;;
    esac
}

main "$@"
PRIVYCS_AMNEZIAWG_INSTALLER_EOF
        chmod +x "$awg_installer"
        if "$awg_installer"; then
            log_ok "AmneziaWG installed"
        else
            log_warn "AmneziaWG install did not complete (exit $?) - continuing without AWG"
        fi
        rm -f "$awg_installer"
    fi

    if [ "$INSTALL_OPENVPN" = true ]; then
        log_info "Installing OpenVPN..."
        $PKG_INSTALL openvpn easy-rsa 2>/dev/null || $PKG_INSTALL openvpn
        log_ok "OpenVPN installed"
    fi

    if [ "$INSTALL_STRONGSWAN" = true ]; then
        log_info "Installing strongSwan..."
        if [ "$OS_FAMILY" = "debian" ]; then
            $PKG_INSTALL strongswan strongswan-swanctl libcharon-extra-plugins
        else
            $PKG_INSTALL strongswan
        fi
        log_ok "strongSwan installed"
    fi

    # Security tools
    if [ "$INSTALL_CROWDSEC" = true ]; then
        log_info "Installing CrowdSec..."
        # The repository setup script is third-party and fails on distros it does
        # not know yet; under set -e a failing pipeline would abort the whole
        # install, so both steps only warn.
        curl -fsSL https://install.crowdsec.net | bash \
            || log_warn "CrowdSec repository setup failed"
        # Two steps on purpose: in one transaction the bouncer package is
        # configured before crowdsec, its postinst finds no
        # /etc/crowdsec/config.yaml, cannot create an API key, and the bouncer
        # stays down -- CrowdSec then detects attacks but blocks nothing.
        if $PKG_INSTALL crowdsec 2>/dev/null; then
            if $PKG_INSTALL crowdsec-firewall-bouncer-iptables 2>/dev/null; then
                ensure_crowdsec_bouncer_key
                log_ok "CrowdSec installed"
            else
                log_warn "CrowdSec firewall bouncer install failed - bans will not be enforced"
            fi
        else
            log_warn "CrowdSec install failed - can be installed later from the dashboard"
        fi
    fi

    if [ "$INSTALL_SURICATA" = true ]; then
        log_info "Installing Suricata..."
        # Debian 12 has no suricata in its main archive, only in backports.
        local suri_target=""
        if [ "$OS_ID" = "debian" ] && [ -n "${VERSION_CODENAME:-}" ] \
           && apt-cache policy suricata 2>/dev/null | grep -q 'Candidate: (none)'; then
            echo "deb http://deb.debian.org/debian ${VERSION_CODENAME}-backports main" \
                > /etc/apt/sources.list.d/privycs-backports.list
            apt-get update -qq 2>/dev/null || true
            suri_target="-t ${VERSION_CODENAME}-backports"
            log_info "Suricata comes from ${VERSION_CODENAME}-backports on this release"
        fi
        if $PKG_INSTALL $suri_target suricata 2>/dev/null; then
            log_ok "Suricata installed"
            # The package ships no rules. Without a first download `suricata -T`
            # fails ("No rule files match"), and the agent's tuning step with it.
            if command -v suricata-update >/dev/null 2>&1 \
               && timeout 600 suricata-update -q >/dev/null 2>&1; then
                # suricata-update writes /var/lib/suricata/rules; Suricata 6
                # (Ubuntu 22.04) still looks in /etc/suricata/rules. Same two
                # edits as the agent's own installer (cmd/agent/suricata_install.go).
                sed -i -e 's|  - suricata.rules|  - /var/lib/suricata/rules/suricata.rules|g' \
                       -e 's|^default-rule-path: /etc/suricata/rules|#default-rule-path: /etc/suricata/rules  # Disabled to avoid duplicates|g' \
                       /etc/suricata/suricata.yaml 2>/dev/null || true
                log_ok "Suricata rules downloaded"
            else
                log_warn "Suricata rule download failed - run: suricata-update"
            fi
            ensure_suricata_service
        else
            log_warn "Suricata install failed - install it manually later"
        fi
    fi
}

# ============================================================================
# Step 3: Create User and Directories
# ============================================================================

setup_user_and_dirs() {
    log_step "Creating Privycs User and Directories"

    # Create user
    if ! id "$PRIVYCS_USER" &>/dev/null; then
        useradd -m -s /bin/bash -d "/home/$PRIVYCS_USER" "$PRIVYCS_USER"
        log_ok "User '$PRIVYCS_USER' created"
    else
        log_info "User '$PRIVYCS_USER' already exists"
    fi

    # Add to sudo group
    if [ "$OS_FAMILY" = "debian" ]; then
        usermod -aG sudo "$PRIVYCS_USER"
    else
        usermod -aG wheel "$PRIVYCS_USER"
    fi

    # Passwordless sudo for privycs user (manages VPN, firewall, DNS, systemd services)
    cat > /etc/sudoers.d/privycs << 'SUDOERS'
privycs ALL=(ALL) NOPASSWD: ALL
SUDOERS
    chmod 0440 /etc/sudoers.d/privycs

    # Create directories
    mkdir -p "$PRIVYCS_HOME"/{bin,config,logs}
    mkdir -p "$PRIVYCS_CONFIG"/{signing-cert,connect}
    mkdir -p "$PRIVYCS_LOG"
    mkdir -p "$PRIVYCS_DATA"/{agent-state,cache}
    # The agent (running as $PRIVYCS_USER, not root) creates and reads OpenVPN
    # status/logs under /var/log/openvpn on startup. Debian's openvpn package
    # pre-creates this dir; the RHEL RPM does not, so the agent's mkdir fails
    # with EACCES and crash-loops. Create it here and hand it to the agent user
    # (openvpn itself runs as root and writes regardless of ownership).
    mkdir -p /var/log/openvpn
    mkdir -p "$FRONTEND_DIR"
    mkdir -p "$WEB_DIR"/downloads
    mkdir -p /etc/wireguard
    mkdir -p /etc/coredns/zones
    mkdir -p /etc/dnsmasq.d
    # The agent saves its firewall rules to /etc/iptables/rules.v4/v6 and the
    # ipsets next to them. Only Debian's iptables-persistent creates this dir,
    # which install.sh does not install, so every save failed on fresh hosts.
    mkdir -p /etc/iptables

    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_HOME"
    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_CONFIG"
    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_LOG"
    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_DATA"
    chown "$PRIVYCS_USER:$PRIVYCS_USER" /var/log/openvpn 2>/dev/null || true
    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$WEB_DIR"

    log_ok "Directories created"
}

# ============================================================================
# Step 4: Setup PostgreSQL
# ============================================================================

# --- RAM-relative PostgreSQL tuning -------------------------------------------
# Writes a conf.d drop-in sized from detected RAM. MIRRORED VERBATIM in
# update.sh -- keep both copies identical. Sized for a lean, co-hosted VM
# (gateway/agent/postgres/crowdsec/suricata share the box): shared_buffers is
# capped at 2GB so a downsized 4-8GB VM still starts cleanly. PostgreSQL is only
# restarted when the computed values actually change.
# --- PostgreSQL log size cap (host-side logrotate maxsize) -------------------
# MIRRORED VERBATIM in install.sh and update.sh -- keep both copies identical.
# Debian's postgresql-common rotates /var/log/postgresql/*.log weekly with NO
# size cap, so a busy log can grow to ~1GB between rotations (the app-side
# truncate only runs on the backup-coupled cleanup schedule). We add a
# "maxsize 200M" directive IN-PLACE to the existing postgresql-common stanza so
# logrotate rotates the active file on any (typically daily) run once over cap.
# A second overlapping drop-in would cause a "duplicate log entry" error that
# makes logrotate exit non-zero (marking logrotate.service FAILED every run), so
# we edit the single existing stanza, marker-guarded. Package updates to
# postgresql-common may drop the line; install/update re-adds it. RHEL logs into
# the data dir (no /var/log/postgresql) so this is a no-op there.
configure_postgres_logrotate() {
    local pg_common="/etc/logrotate.d/postgresql-common"
    # Remove any stale drop-in from an earlier version that used the (broken)
    # duplicate-stanza approach.
    rm -f /etc/logrotate.d/00-privycs-postgresql 2>/dev/null || true
    [ -d /var/log/postgresql ] && [ -f "$pg_common" ] || return 0
    if grep -q "privycs: cap active PG log size" "$pg_common" 2>/dev/null; then
        log_info "PostgreSQL log size cap already configured ($pg_common)"
        return 0
    fi
    if sed -i '\#^/var/log/postgresql/\*\.log[[:space:]]*{#a\    # privycs: cap active PG log size\n    maxsize 200M' "$pg_common" 2>/dev/null \
        && grep -q "privycs: cap active PG log size" "$pg_common" 2>/dev/null; then
        log_ok "PostgreSQL log size cap added to postgresql-common (maxsize 200M)"
    else
        log_warn "Could not add maxsize to $pg_common (unexpected format) - relying on app-side truncate"
    fi
}

configure_postgres_tuning() {
    local pg_conf conf_dir svc ram_kb ram_mb sb ecs mwm tuning tmp
    pg_conf=$(sudo -u postgres psql -t -c "SHOW config_file;" 2>/dev/null | tr -d ' ')
    if [ -z "$pg_conf" ] || [ ! -f "$pg_conf" ]; then
        log_warn "PostgreSQL config_file not found -- skipping tuning"
        return 0
    fi
    ram_kb=$(awk '/^MemTotal:/{print $2}' /proc/meminfo 2>/dev/null)
    if [ -z "$ram_kb" ]; then
        log_warn "cannot read /proc/meminfo -- skipping PostgreSQL tuning"
        return 0
    fi
    ram_mb=$((ram_kb / 1024))
    sb=$((ram_mb / 4));   [ "$sb"  -gt 2048 ] && sb=2048;  [ "$sb"  -lt 128 ] && sb=128
    ecs=$((ram_mb / 2));  [ "$ecs" -lt 512 ]  && ecs=512
    mwm=$((ram_mb / 16)); [ "$mwm" -gt 256 ]  && mwm=256;  [ "$mwm" -lt 64 ] && mwm=64

    conf_dir="$(dirname "$pg_conf")/conf.d"
    mkdir -p "$conf_dir"
    grep -qE "^[[:space:]]*include_dir[[:space:]]*=[[:space:]]*'conf\.d'" "$pg_conf" 2>/dev/null \
        || echo "include_dir = 'conf.d'" >> "$pg_conf"

    tuning="$conf_dir/privycs-tuning.conf"
    tmp=$(mktemp)
    cat > "$tmp" <<EOF
# Privycs PostgreSQL tuning -- generated by install.sh/update.sh (RAM-relative).
# Detected RAM: ${ram_mb} MB. Do NOT edit by hand; re-run the installer/updater.
shared_buffers = ${sb}MB
effective_cache_size = ${ecs}MB
maintenance_work_mem = ${mwm}MB
EOF
    if cmp -s "$tmp" "$tuning" 2>/dev/null; then
        rm -f "$tmp"
        log_info "PostgreSQL tuning already current (shared_buffers=${sb}MB, effective_cache_size=${ecs}MB)"
        return 0
    fi
    cp "$tmp" "$tuning"; rm -f "$tmp"
    chown postgres:postgres "$tuning" 2>/dev/null || true
    if systemctl is-active --quiet postgresql 2>/dev/null; then
        svc=postgresql
    else
        svc=$(systemctl list-units --type=service --state=active 2>/dev/null | grep -oE 'postgresql-[0-9]+\.service' | head -1)
        [ -n "$svc" ] || svc=postgresql
    fi
    systemctl restart "$svc" 2>/dev/null || log_warn "PostgreSQL restart failed -- apply tuning manually"
    log_ok "PostgreSQL tuning applied (RAM ${ram_mb}MB: shared_buffers=${sb}MB, effective_cache_size=${ecs}MB, maintenance_work_mem=${mwm}MB)"
}

setup_database() {
    log_step "Setting Up PostgreSQL Database"

    # Service name differs: PGDG on RHEL is postgresql-<major>; Debian uses the
    # distro cluster service 'postgresql'.
    if [ "$OS_FAMILY" = "rhel" ]; then
        PG_SERVICE="postgresql-${PG_MAJOR}"
        # PGDG requires an explicit versioned initdb (data dir /var/lib/pgsql/<major>/data).
        "/usr/pgsql-${PG_MAJOR}/bin/postgresql-${PG_MAJOR}-setup" initdb 2>/dev/null || true
    else
        PG_SERVICE="postgresql"
    fi

    systemctl enable "$PG_SERVICE"
    if ! systemctl start "$PG_SERVICE" 2>/dev/null; then
        # Self-heal: a prior failed run may have written
        # shared_preload_libraries = 'pg_cron' into postgresql.conf without the
        # library present, which makes PostgreSQL refuse to start. Strip it and
        # retry so re-running the installer recovers a poisoned box automatically
        # (covers PGDG /var/lib/pgsql/<major>/data and Debian /etc/postgresql layouts).
        for PGCONF in /var/lib/pgsql/*/data/postgresql.conf \
                      /var/lib/pgsql/data/postgresql.conf \
                      /var/lib/postgresql/data/postgresql.conf \
                      /etc/postgresql/*/main/postgresql.conf; do
            [ -f "$PGCONF" ] || continue
            sed -i "/shared_preload_libraries = 'pg_cron'/d; /cron.database_name = 'privycs'/d" "$PGCONF" 2>/dev/null || true
        done
        systemctl start "$PG_SERVICE"
    fi

    # Create database and user (always set password to match config)
    if sudo -u postgres psql -tc "SELECT 1 FROM pg_roles WHERE rolname='$PRIVYCS_USER'" | grep -q 1; then
        # On stdin, not with -c: the process list is readable by every user.
        sudo -u postgres psql -v ON_ERROR_STOP=1 2>/dev/null <<< "ALTER USER $PRIVYCS_USER WITH PASSWORD '$DB_PASSWORD';"
        log_info "User $PRIVYCS_USER exists - password synchronized"
    else
        sudo -u postgres psql -v ON_ERROR_STOP=1 <<< "CREATE USER $PRIVYCS_USER WITH PASSWORD '$DB_PASSWORD' CREATEDB;"
        log_info "User $PRIVYCS_USER created"
    fi
    sudo -u postgres psql -tc "SELECT 1 FROM pg_database WHERE datname='privycs'" | grep -q 1 || \
        sudo -u postgres psql -c "CREATE DATABASE privycs OWNER $PRIVYCS_USER;"

    # Ensure pg_hba.conf allows password auth for privycs user on localhost
    # The rule must appear BEFORE any broader rules (like "all/all" peer/scram)
    PG_HBA=$(sudo -u postgres psql -t -c "SHOW hba_file;" 2>/dev/null | tr -d ' ')
    if [ -n "$PG_HBA" ] && [ -f "$PG_HBA" ]; then
        # Remove old privycs rules if they exist (avoids duplicates)
        sed -i "/privycs.*$PRIVYCS_USER/d" "$PG_HBA" 2>/dev/null || true
        # Insert at the very top of the rules (after comments) so it matches first
        sed -i "1,/^[^#]/ { /^[^#]/i host    privycs         $PRIVYCS_USER       127.0.0.1/32            scram-sha-256
        }" "$PG_HBA" 2>/dev/null || \
            echo "host    privycs         $PRIVYCS_USER       127.0.0.1/32            scram-sha-256" >> "$PG_HBA"
        systemctl reload "$PG_SERVICE"
        sleep 1
        log_ok "pg_hba.conf updated for password authentication"
    fi

# --- PostgreSQL loopback auth: close the IPv6 gap ----------------------------
# MIRRORED VERBATIM in install.sh and update.sh -- keep both copies identical.
#
# Debian and RHEL ship pg_hba.conf with the two loopback families treated
# differently:
#     host  all  all  127.0.0.1/32  scram-sha-256
#     host  all  all  ::1/128       trust
# Privycs connects to host "localhost", which every modern resolver answers with
# ::1 first -- so the hardened IPv4 line is the one nobody reaches, and real
# traffic lands on the trust line. There, ANY local process connects as ANY role
# with no password at all, including the postgres superuser. Verified on a live
# host 2026-07-22: `PGPASSWORD=<random> psql -h ::1 -U privycs` succeeded, the
# same call over 127.0.0.1 failed, and the running gateway's ten pooled
# connections were all ::1 -- i.e. its password had never been checked.
#
# Only ever rewrites a line that still says trust, so it is idempotent.
harden_postgres_hba() {
    local hba cfg dbpass dbu dbn svc
    hba=$(sudo -u postgres psql -t -c "SHOW hba_file;" 2>/dev/null | tr -d ' ')
    if [ -z "$hba" ] || [ ! -f "$hba" ]; then
        log_warn "pg_hba.conf not found -- skipping IPv6 loopback hardening"
        return 0
    fi
    # Readability is checked separately from content. grep exits non-zero both
    # when the line is absent AND when it cannot open the file, so folding the two
    # together would report "already hardened" for a file we never managed to read
    # -- silently skipping the fix on exactly the hosts that need it.
    if [ ! -r "$hba" ]; then
        log_warn "pg_hba.conf at $hba is not readable -- cannot verify loopback auth; run as root"
        return 0
    fi
    if ! grep -qE '^[[:space:]]*host[[:space:]]+all[[:space:]]+all[[:space:]]+::1/128[[:space:]]+trust[[:space:]]*$' "$hba"; then
        log_ok "pg_hba.conf: IPv6 loopback already requires a password"
        return 0
    fi

    # Refuse to close the door without first proving we hold the key. Under trust
    # a wrong or stale password still "works", so an install can have been running
    # for months on a credential that does not match the role. Flipping blind
    # would take the database away from the app. 127.0.0.1 already enforces
    # scram-sha-256, so it answers exactly the question we need.
    cfg="$PRIVYCS_HOME/config/privycs.json"
    [ -f "$cfg" ] || cfg="/etc/privycs/privycs.json"
    if [ ! -f "$cfg" ]; then
        log_warn "privycs.json not found -- leaving pg_hba.conf untouched"
        return 0
    fi
    dbu=$(grep -o '"username":[[:space:]]*"[^"]*"' "$cfg" | head -1 | cut -d'"' -f4)
    dbn=$(grep -o '"name":[[:space:]]*"[^"]*"' "$cfg" | head -1 | cut -d'"' -f4)
    # update.sh has resolve_db_password (secrets.env first); install.sh does not,
    # but has just created the role with $DB_PASSWORD in scope. Same file in both.
    if declare -f resolve_db_password >/dev/null 2>&1; then
        dbpass=$(resolve_db_password "$cfg")
    else
        dbpass="$DB_PASSWORD"
    fi
    [ -n "$dbu" ] || dbu="privycs"
    [ -n "$dbn" ] || dbn="privycs"
    if [ -z "$dbpass" ] || ! PGPASSWORD="$dbpass" psql -h 127.0.0.1 -U "$dbu" -d "$dbn" -tAc "SELECT 1" >/dev/null 2>&1; then
        log_warn "pg_hba.conf: IPv6 loopback still trusts every local process, but the"
        log_warn "  configured database password does not authenticate over 127.0.0.1."
        log_warn "  NOT changing it -- that would lock the gateway out. Fix the password"
        log_warn "  (ALTER USER $dbu WITH PASSWORD ...), then re-run this step."
        return 0
    fi

    cp -a "$hba" "$hba.bak-$(date +%Y%m%d-%H%M%S)"
    sed -i -E 's|^([[:space:]]*host[[:space:]]+all[[:space:]]+all[[:space:]]+::1/128[[:space:]]+)trust[[:space:]]*$|\1scram-sha-256|' "$hba"
    svc=$(systemctl list-units --type=service --state=active 2>/dev/null | grep -oE 'postgresql(@[0-9]+-main)?\.service|postgresql-[0-9]+\.service' | head -1)
    [ -n "$svc" ] || svc=postgresql
    systemctl reload "$svc" 2>/dev/null || log_warn "PostgreSQL reload failed -- run: systemctl reload $svc"
    sleep 1
    if PGPASSWORD="wrong-on-purpose-$$" psql -h ::1 -U "$dbu" -d "$dbn" -tAc "SELECT 1" >/dev/null 2>&1; then
        log_warn "pg_hba.conf rewritten but ::1 still accepts any password -- check $hba"
    else
        log_ok "pg_hba.conf: IPv6 loopback (::1) now requires scram-sha-256"
    fi
}
harden_postgres_hba

    # pg_cron (required by the app) is installed alongside PostgreSQL above: PGDG
    # pg_cron_<major> on RHEL, distro postgresql-<major>-cron on Debian. Locate its
    # shared library WITHOUT pg_config (which lives in a -devel package we do not
    # install): PGDG puts it under /usr/pgsql-<major>/lib.
    if [ "$OS_FAMILY" = "rhel" ]; then
        PG_PKGLIB="/usr/pgsql-${PG_MAJOR}/lib"
    else
        PG_VERSION=$(ls /usr/lib/postgresql/ 2>/dev/null | grep -E '^[0-9]+$' | sort -n | tail -1)
        [ -n "$PG_VERSION" ] && { $PKG_INSTALL "postgresql-${PG_VERSION}-cron" 2>/dev/null || log_warn "pg_cron package not available"; }
        PG_PKGLIB=$(ls -d /usr/lib/postgresql/*/lib 2>/dev/null | sort | tail -1)
    fi

    # Enable pg_cron in shared_preload_libraries ONLY if the library is present
    # (adding it otherwise makes PostgreSQL fail to start, "could not access file
    # pg_cron").
    if [ -n "$PG_PKGLIB" ] && [ -f "$PG_PKGLIB/pg_cron.so" ]; then
        PG_CONF=$(sudo -u postgres psql -t -c "SHOW config_file;" 2>/dev/null | tr -d ' ')
        if [ -n "$PG_CONF" ] && [ -f "$PG_CONF" ] && ! grep -q "pg_cron" "$PG_CONF" 2>/dev/null; then
            echo "shared_preload_libraries = 'pg_cron'" >> "$PG_CONF"
            echo "cron.database_name = 'privycs'" >> "$PG_CONF"
            systemctl restart "$PG_SERVICE"
            sleep 2
        fi
        sudo -u postgres psql -d privycs -c "CREATE EXTENSION IF NOT EXISTS pg_cron;" 2>/dev/null || \
            log_warn "pg_cron extension not created (will retry on gateway start)"
        log_ok "pg_cron enabled"
    else
        log_warn "pg_cron library not found (looked in ${PG_PKGLIB:-unknown}) - scheduled jobs use app-level fallback"
    fi

    # Host-side logrotate size cap for the active PostgreSQL log.
    configure_postgres_logrotate

    log_ok "PostgreSQL configured (user: $PRIVYCS_USER, db: privycs)"

    # RAM-relative memory tuning (shared_buffers / effective_cache_size / ...).
    configure_postgres_tuning
}

# Configure PostgreSQL SSL with Let's Encrypt certificate (called after setup_ssl)
configure_database_ssl() {
    LE_CERT="/etc/letsencrypt/live/$PRIVYCS_FQDN/fullchain.pem"
    LE_KEY="/etc/letsencrypt/live/$PRIVYCS_FQDN/privkey.pem"

    if [ -f "$LE_CERT" ] && [ -f "$LE_KEY" ]; then
        log_info "Configuring PostgreSQL SSL with Let's Encrypt certificate..."

        # Copy certs to PostgreSQL data directory (postgres user needs read access)
        PG_DATA=$(sudo -u postgres psql -t -c "SHOW data_directory;" 2>/dev/null | tr -d ' ')
        if [ -n "$PG_DATA" ]; then
            cp "$LE_CERT" "$PG_DATA/server.crt"
            cp "$LE_KEY" "$PG_DATA/server.key"
            chown postgres:postgres "$PG_DATA/server.crt" "$PG_DATA/server.key"
            chmod 600 "$PG_DATA/server.key"
            chmod 644 "$PG_DATA/server.crt"

            sudo -u postgres psql -c "ALTER SYSTEM SET ssl = 'on';" 2>/dev/null
            sudo -u postgres psql -c "ALTER SYSTEM SET ssl_cert_file = 'server.crt';" 2>/dev/null
            sudo -u postgres psql -c "ALTER SYSTEM SET ssl_key_file = 'server.key';" 2>/dev/null
            systemctl restart "$PG_SERVICE"
            sleep 1

            # Update privycs config to use SSL
            sed -i 's/"ssl_mode": "disable"/"ssl_mode": "require"/' "$PRIVYCS_HOME/config/privycs.json"
            log_ok "PostgreSQL SSL enabled with Let's Encrypt certificate"
        else
            log_warn "Could not determine PostgreSQL data directory - skipping SSL"
        fi
    else
        log_info "No Let's Encrypt certificate found - PostgreSQL using plaintext (localhost only)"
    fi
}

# ============================================================================
# Step 5: Download Privycs Binaries
# ============================================================================

download_binaries() {
    log_step "Downloading Privycs Binaries"

    # Stop running services before overwriting binaries
    systemctl stop privycs 2>/dev/null || true
    systemctl stop privycs-gateway 2>/dev/null || true
    systemctl stop privycs-agent 2>/dev/null || true
    pkill -f "bin/gateway" 2>/dev/null || true
    pkill -f "bin/agent" 2>/dev/null || true
    sleep 1

    cd "$PRIVYCS_HOME/bin"

    # Gateway
    log_info "Downloading gateway..."
    curl -fsSL $CURL_AUTH -o gateway "$DOWNLOAD_BASE/privycs-gateway-linux-$ARCH_GO"
    chmod +x gateway
    log_ok "Gateway downloaded"

    # Agent
    log_info "Downloading agent..."
    curl -fsSL $CURL_AUTH -o agent "$DOWNLOAD_BASE/privycs-agent-linux-$ARCH_GO"
    chmod +x agent
    log_ok "Agent downloaded"

    # Agent binaries for remote sites of every architecture.
    install_agent_downloads
    # privycs-connect for remote devices of every platform.
    install_connect_downloads

    # License terms. ELv2 requires that everyone who receives a copy of the
    # software also receives the terms, so they are installed alongside the
    # binaries rather than left on the website. The gateway serves them from
    # here at /LICENSE and /NOTICE for the privycs-connect installer.
    install_license_files

    # Frontend
    log_info "Downloading frontend..."
    curl -fsSL $CURL_AUTH -o /tmp/frontend-latest.tar.gz "$DOWNLOAD_BASE/frontend-latest.tar.gz" 2>/dev/null || \
        curl -fsSL $CURL_AUTH -o /tmp/frontend-latest.tar.gz "$(curl -sL $CURL_AUTH "$DOWNLOAD_BASE/" 2>/dev/null | grep -o 'frontend-[0-9.]*\.tar\.gz' | head -1 | sed "s|^|$DOWNLOAD_BASE/|")" 2>/dev/null || \
        log_warn "Frontend archive not found - deploy manually with deploy-frontend.sh"

    if [ -f /tmp/frontend-latest.tar.gz ]; then
        rm -rf "$FRONTEND_DIR"/*
        tar xzf /tmp/frontend-latest.tar.gz -C "$FRONTEND_DIR"
        chown -R www-data:www-data "$FRONTEND_DIR" 2>/dev/null || chown -R nginx:nginx "$FRONTEND_DIR"
        rm /tmp/frontend-latest.tar.gz
        log_ok "Frontend deployed"
    fi

    # Record the agent's real version + build so the gateway's self-update check
    # has a correct reference. getLocalAgentVersion() reads these from
    # $PRIVYCS_HOME (one level up from the gateway binary); without them it falls
    # back to the GATEWAY's build number -- a SEPARATE counter from the agent's --
    # so the dashboard would show a permanent false "agent update available".
    if [ -x "$PRIVYCS_HOME/bin/agent" ]; then
        local agent_ver agent_build
        agent_ver=$("$PRIVYCS_HOME/bin/agent" --version 2>/dev/null | awk '/^Version:/{print $2; exit}')
        agent_build=$("$PRIVYCS_HOME/bin/agent" --version 2>/dev/null | awk '/^Build:/{print $2; exit}')
        [ -n "$agent_ver" ]   && printf '%s' "$agent_ver"   > "$PRIVYCS_HOME/.version-agent"
        [ -n "$agent_build" ] && printf '%s' "$agent_build" > "$PRIVYCS_HOME/.build-number-agent"
        chown "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_HOME/.version-agent" "$PRIVYCS_HOME/.build-number-agent" 2>/dev/null || true
        log_ok "Recorded agent version reference (${agent_ver:-?} build ${agent_build:-?})"
    fi

    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_HOME/bin"
}

# ============================================================================
# Step 6: Create Configuration
# ============================================================================

create_config() {
    log_step "Creating Configuration Files"

    # Main config
    cat > "$PRIVYCS_HOME/config/privycs.json" << CONF
{
    "agent": {
        "api_port": 8080,
        "enrollment_token": "$ENROLL_TOKEN",
        "gateway_url": "wss://$PRIVYCS_FQDN/ws/agent",
        "location": "$(hostname)",
        "metrics_collection_interval": "5s",
        "server_id": "agent-$(hostname | tr '.' '-')",
        "vpn_monitor_interval": "5s"
    },
    "database": {
        "connection_timeout": "30s",
        "host": "localhost",
        "max_connections": 25,
        "name": "privycs",
        "password": "$DB_PASSWORD",
        "port": 5432,
        "ssl_mode": "disable",
        "username": "$PRIVYCS_USER"
    },
    "system_config": {
        "domain": "$(echo $PRIVYCS_FQDN | awk -F. '{print $(NF-1)"."$NF}')",
        "hostname": "$(hostname)",
        "production_domain": "$(echo $PRIVYCS_FQDN | awk -F. '{print $(NF-1)"."$NF}')",
        "subdomains": {
            "app": "$(echo $PRIVYCS_FQDN | sed "s/\.$(echo $PRIVYCS_FQDN | awk -F. '{print $(NF-1)"."$NF}')$//")",
            "gateway": "$(echo $PRIVYCS_FQDN | sed "s/\.$(echo $PRIVYCS_FQDN | awk -F. '{print $(NF-1)"."$NF}')$//")"
        }
    },
    "environment": "production",
    "frontend": {
        "api_base_url": "https://$PRIVYCS_FQDN",
        "host": "0.0.0.0"
    },
    "gateway": {
        "cors_origins": [
            "https://$PRIVYCS_FQDN"
        ],
        "host": "127.0.0.1",
        "port": 8090,
        "tls_enabled": false,
        "websocket_enabled": true
    },
    "security": {
        "jwt_secret": "$JWT_SECRET",
        "agent_encryption_master_key": ""
    }
}
CONF
    chmod 0600 "$PRIVYCS_HOME/config/privycs.json"

    # Secrets environment file. The master key of an earlier installation stays:
    # everything encrypted in the database needs it. The gateway adds one at its
    # first start otherwise.
    MASTER_KEY_LINE=$(grep -m1 '^PRIVYCS_MASTER_KEY=.' "$PRIVYCS_CONFIG/secrets.env" 2>/dev/null || true)
    cat > "$PRIVYCS_CONFIG/secrets.env" << SECRETS
PRIVYCS_DB_PASSWORD=$DB_PASSWORD
PRIVYCS_JWT_SECRET=$JWT_SECRET
${MASTER_KEY_LINE}
PRIVYCS_AGENT_SIGNING_KEY=$AGENT_SIGNING_SEED
SECRETS
    chmod 0600 "$PRIVYCS_CONFIG/secrets.env"

    # Mirror the matching pubkey so `make agent` can embed it via ldflag.
    # Mode 0644 -- the pubkey is non-secret (the seed in secrets.env is).
    echo "$AGENT_SIGNING_PUB" > "$PRIVYCS_CONFIG/agent_signing_pub.key"
    chmod 0644 "$PRIVYCS_CONFIG/agent_signing_pub.key"

    # Frontend runtime config
    cat > "$FRONTEND_DIR/config/runtime-config.js" << RTCFG
window.__PRIVYCS_CONFIG__ = {
    API_BASE_URL: 'https://$PRIVYCS_FQDN',
    WS_BASE_URL: 'wss://$PRIVYCS_FQDN',
    APP_NAME: 'Privycs',
    APP_VERSION: 'latest'
};
RTCFG

    # Symlink config for gateway
    ln -sf "$PRIVYCS_HOME/config" "$PRIVYCS_HOME/bin/config" 2>/dev/null || \
        cp -r "$PRIVYCS_HOME/config" "$PRIVYCS_HOME/bin/config"

    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_HOME/config"
    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_CONFIG"

    log_ok "Configuration created"
}

# ============================================================================
# Step 7: Setup nginx
# ============================================================================

setup_nginx() {
    log_step "Configuring nginx"

    # Disable default site
    rm -f /etc/nginx/sites-enabled/default 2>/dev/null || true

    # Config target differs per distro: Debian/Ubuntu use sites-available +
    # a sites-enabled symlink; RHEL/AlmaLinux nginx.conf includes conf.d/*.conf
    # only (no sites-available/ dirs exist) -- write straight into conf.d there.
    if [ "$OS_FAMILY" = "rhel" ]; then
        NGINX_SITE="/etc/nginx/conf.d/privycs.conf"
    else
        mkdir -p /etc/nginx/sites-available /etc/nginx/sites-enabled
        NGINX_SITE="/etc/nginx/sites-available/privycs.conf"
    fi

    # App server (frontend + API proxy)
    cat > "$NGINX_SITE" << 'NGINX_CONF'
server {
    listen 80;
    server_name PRIVYCS_FQDN_PLACEHOLDER;

    # Redirect to HTTPS (after SSL is configured)
    location / {
        return 301 https://$host$request_uri;
    }

    # ACME challenge for Let's Encrypt
    location /.well-known/acme-challenge/ {
        root /var/www/html;
    }
}

server {
    listen 443 ssl;
    listen [::]:443 ssl;
    http2 on;
    server_name PRIVYCS_FQDN_PLACEHOLDER;

    # SSL (placeholder - will be updated after certbot)
    ssl_certificate /etc/ssl/certs/ssl-cert-snakeoil.pem;
    ssl_certificate_key /etc/ssl/private/ssl-cert-snakeoil.key;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;

    # Security headers
    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains; preload" always;
    add_header X-Frame-Options DENY always;
    add_header X-Content-Type-Options nosniff always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;
    add_header Content-Security-Policy "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data: blob: https:; connect-src 'self' wss://PRIVYCS_FQDN_PLACEHOLDER; frame-ancestors 'none';" always;

    # Frontend (Vue SPA)
    root /var/www/html;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    # Branded 404 page, rendered live by the gateway from system_config so it is
    # customisable under /settings/branding without a redeploy. SPA routes never
    # reach this (try_files serves /index.html); it covers non-SPA locations such
    # as /crl/. The named location must use the variable form of proxy_pass --
    # nginx forbids a URI part in a literal proxy_pass inside a named location.
    error_page 404 = @gw_error_page;
    location @gw_error_page {
        internal;
        set $gw_404 http://127.0.0.1:8090/internal/error/404;
        proxy_pass $gw_404;
        proxy_set_header Host $host;
    }

    # A database backup is larger than any other request. Not buffered: the
    # gateway checks the login before it accepts the file.
    location = /api/v1/backup/restore {
        client_max_body_size 0;
        proxy_request_buffering off;
        proxy_pass http://127.0.0.1:8090;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 7200s;
        proxy_send_timeout 7200s;
    }

    # API proxy to gateway
    location /api/ {
        proxy_pass http://127.0.0.1:8090;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        # Some site operations (certificate generation, overlay activation)
        # take minutes. Without this nginx cut every request off after its
        # 60 s default with an HTML 502, before the gateway could answer.
        proxy_read_timeout 330s;
        proxy_send_timeout 330s;

        # CORS
        add_header Access-Control-Allow-Origin https://PRIVYCS_FQDN_PLACEHOLDER always;
        add_header Access-Control-Allow-Methods "GET, POST, PUT, DELETE, OPTIONS" always;
        add_header Access-Control-Allow-Headers "Authorization, Content-Type, X-Requested-With" always;
        add_header Access-Control-Allow-Credentials true always;

        if ($request_method = 'OPTIONS') {
            add_header Access-Control-Allow-Origin https://PRIVYCS_FQDN_PLACEHOLDER;
            add_header Access-Control-Allow-Methods "GET, POST, PUT, DELETE, OPTIONS";
            add_header Access-Control-Allow-Headers "Authorization, Content-Type, X-Requested-With";
            add_header Access-Control-Allow-Credentials true;
            add_header Access-Control-Max-Age 3600;
            add_header Content-Length 0;
            return 204;
        }
    }

    # WebSocket proxy
    location /ws/ {
        proxy_pass http://127.0.0.1:8090;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 86400;
        proxy_send_timeout 86400;
    }

    # Health check
    location /health {
        proxy_pass http://127.0.0.1:8090;
    }

    # Metrics for a Prometheus on another host. The gateway asks for an API key
    # when it sees the forwarding headers, so they have to stay; a Prometheus on
    # this host reads http://127.0.0.1:8090/metrics without one.
    location /metrics {
        proxy_pass http://127.0.0.1:8090;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # Agent binary downloads
    location /downloads/ {
        proxy_pass http://127.0.0.1:8090;
    }

    # privycs-connect install + update scripts (proxied to gateway).
    # Named *-connect.sh so they never collide with the server's own
    # install.sh / update.sh ops scripts. One regex covers both.
    location ~ ^/(install|update)-connect\.sh$ {
        proxy_pass http://127.0.0.1:8090;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # License terms, served by the gateway from the install root. This MUST be
    # proxied: the "location /" above ends in try_files ... /index.html, so
    # without this block a request for /LICENSE silently returns the SPA's HTML
    # and every installer would save that as the licence text.
    location ~ ^/(LICENSE|NOTICE)$ {
        proxy_pass http://127.0.0.1:8090;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # Gzip
    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml text/markdown;
    gzip_min_length 256;
}
NGINX_CONF

    # Replace placeholder with actual FQDN
    sed -i "s/PRIVYCS_FQDN_PLACEHOLDER/$PRIVYCS_FQDN/g" "$NGINX_SITE"

    # Enable site. On RHEL "$NGINX_SITE" is already the conf.d file nginx reads;
    # on Debian it lives in sites-available and needs the sites-enabled symlink.
    if [ "$OS_FAMILY" != "rhel" ]; then
        ln -sf "$NGINX_SITE" /etc/nginx/sites-enabled/privycs.conf
    fi

    # The 443 block points at the ssl-cert snakeoil pair, which exists on Debian
    # (ssl-cert package) but NOT on RHEL -- without it nginx -t fails to load the
    # cert and the service never starts. Generate a self-signed placeholder at
    # those paths if absent so nginx comes up now; certbot (DNS-01) swaps in the
    # real cert next. Harmless on Debian (the files already exist -> skipped).
    if [ ! -f /etc/ssl/certs/ssl-cert-snakeoil.pem ] || [ ! -f /etc/ssl/private/ssl-cert-snakeoil.key ]; then
        mkdir -p /etc/ssl/certs /etc/ssl/private
        openssl req -x509 -nodes -newkey rsa:2048 -days 3650 \
            -keyout /etc/ssl/private/ssl-cert-snakeoil.key \
            -out /etc/ssl/certs/ssl-cert-snakeoil.pem \
            -subj "/CN=$(hostname -f 2>/dev/null || hostname)" 2>/dev/null \
            || log_warn "Could not generate self-signed placeholder certificate"
    fi

    # `http2 on;` exists only since nginx 1.25.1. Debian 12 (1.22), Ubuntu
    # 22.04/24.04 (1.18/1.24) and RHEL 9 (1.20) reject it as an unknown
    # directive, so nginx never started there. Those versions take http2 as a
    # parameter of the listen line instead.
    local nginx_ver
    nginx_ver=$(nginx -v 2>&1 | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)
    if [ -n "$nginx_ver" ] && [ "$(printf '%s\n' 1.25.1 "$nginx_ver" | sort -V | head -1)" != "1.25.1" ]; then
        sed -i -e '/^[[:space:]]*http2 on;/d' \
               -e 's/^\([[:space:]]*listen .*443 ssl\);/\1 http2;/' "$NGINX_SITE"
        log_info "nginx $nginx_ver: HTTP/2 enabled on the listen lines (no 'http2' directive before 1.25.1)"
    fi

    if nginx -t 2>/tmp/privycs-nginx-test.log; then
        systemctl enable nginx
        systemctl restart nginx
        log_ok "nginx configured for $PRIVYCS_FQDN"
    else
        log_err "nginx rejected the configuration -- the dashboard will not be reachable:"
        cat /tmp/privycs-nginx-test.log
    fi
    rm -f /tmp/privycs-nginx-test.log

    # Best-effort SELinux + firewalld accommodation. No-ops on Debian/Ubuntu
    # (no enforcing SELinux, firewalld usually absent). On RHEL-family these are
    # the two most common reasons a fresh install "works but the dashboard/API
    # is unreachable": SELinux blocks the nginx->gateway proxy, and firewalld
    # blocks 80/443. Everything here is non-fatal -- a missing tool, policy or
    # rule must never abort the install.
    if command -v getenforce >/dev/null 2>&1 && [ "$(getenforce 2>/dev/null)" = "Enforcing" ]; then
        log_info "SELinux enforcing - allowing nginx to reach the gateway"
        setsebool -P httpd_can_network_connect 1 2>/dev/null || true
        # Frontend files extracted into the web root inherit a non-web SELinux
        # type (default_t) from the tarball, which nginx (httpd_t) cannot read ->
        # 403 Forbidden. Relabel the web root to the policy default
        # (httpd_sys_content_t) so nginx can serve the SPA.
        if command -v restorecon >/dev/null 2>&1; then
            restorecon -RF "$FRONTEND_DIR" 2>/dev/null \
                || chcon -R -t httpd_sys_content_t "$FRONTEND_DIR" 2>/dev/null \
                || log_warn "Could not relabel $FRONTEND_DIR for SELinux (nginx may return 403)"
        fi
    fi
    if command -v firewall-cmd >/dev/null 2>&1 && systemctl is-active --quiet firewalld 2>/dev/null; then
        log_info "firewalld active - opening web + VPN ports"
        firewall-cmd --permanent --add-service=http  >/dev/null 2>&1 || true
        firewall-cmd --permanent --add-service=https >/dev/null 2>&1 || true
        firewall-cmd --permanent --add-port=51820/udp >/dev/null 2>&1 || true  # WireGuard
        firewall-cmd --permanent --add-port=1194/udp  >/dev/null 2>&1 || true  # OpenVPN
        firewall-cmd --permanent --add-port=500/udp   >/dev/null 2>&1 || true  # IPSec IKE
        firewall-cmd --permanent --add-port=4500/udp  >/dev/null 2>&1 || true  # IPSec NAT-T
        firewall-cmd --reload >/dev/null 2>&1 || true
        log_ok "firewalld: opened http/https + WireGuard/OpenVPN/IPSec ports"
    fi
}

# A certificate is renewed by certbot's timer, which RHEL ships switched off, and
# nginx keeps serving the old one until it is reloaded. Which certificates are
# renewed is decided per certificate under Settings > SSL. Idempotent and
# non-fatal. Keep install.sh and update.sh in sync.
ensure_certificate_renewal() {
    local hook=/etc/letsencrypt/renewal-hooks/deploy/privycs-reload-nginx.sh unit
    command -v certbot >/dev/null 2>&1 || return 0
    if [ ! -f "$hook" ]; then
        mkdir -p "$(dirname "$hook")"
        printf '%s\n' '#!/bin/sh' \
            '# nginx keeps the certificate it read at its start.' \
            'command -v nginx >/dev/null 2>&1 || exit 0' \
            'nginx -t 2>/dev/null && systemctl reload nginx' > "$hook"
        chmod 0755 "$hook"
        log_ok "nginx reloads after a certificate renewal"
    fi
    for unit in certbot.timer certbot-renew.timer snap.certbot.renew.timer; do
        systemctl cat "$unit" >/dev/null 2>&1 || continue
        systemctl is-enabled --quiet "$unit" 2>/dev/null && systemctl is-active --quiet "$unit" && return 0
        if systemctl enable --now "$unit" >/dev/null 2>&1; then
            log_ok "Certificate renewal: $unit switched on"
        else
            log_warn "Certificate renewal: $unit could not be switched on"
        fi
        return 0
    done
    log_warn "certbot has no timer on this system; certificates are not renewed automatically"
}

# ============================================================================
# Step 8: Setup SSL Certificates
# ============================================================================

setup_ssl() {
    log_step "Setting Up SSL Certificates"

    if [ "$USE_CLOUDFLARE" = true ]; then
        # Auto-detect Zone ID if not provided
        if [ -z "$CF_ZONE_ID" ]; then
            # Extract root domain from FQDN (e.g., vpn1.example.org -> privycs.org)
            ROOT_DOMAIN=$(echo "$PRIVYCS_FQDN" | awk -F. '{print $(NF-1)"."$NF}')
            log_info "Auto-detecting Cloudflare Zone ID for $ROOT_DOMAIN..."
            CF_ZONE_ID=$(curl -s -X GET "https://api.cloudflare.com/client/v4/zones?name=$ROOT_DOMAIN" \
                -H "Authorization: Bearer $CF_API_TOKEN" -H "Content-Type: application/json" \
                | python3 -c "import sys,json; r=json.load(sys.stdin).get('result',[]); print(r[0]['id'] if r else '')" 2>/dev/null || echo "")
            if [ -n "$CF_ZONE_ID" ]; then
                log_ok "Found Zone ID: $CF_ZONE_ID ($ROOT_DOMAIN)"
            else
                log_warn "Could not auto-detect Zone ID for $ROOT_DOMAIN - skipping DNS record creation"
            fi
        fi

        # Create DNS A record pointing to this server's IP
        log_info "Creating Cloudflare DNS record for $PRIVYCS_FQDN..."
        if [ -n "$ARG_IP" ]; then
            PUBLIC_IP="$ARG_IP"
            log_info "Using IP from --ip argument: $PUBLIC_IP"
        else
            # Default: IP of the default route interface
            PUBLIC_IP=$(ip -4 route get 1.1.1.1 2>/dev/null | grep -oP 'src \K[0-9.]+' | head -1)
            if [ -z "$PUBLIC_IP" ]; then
                PUBLIC_IP=$(hostname -I 2>/dev/null | awk '{print $1}')
            fi
            log_info "Detected IP from default interface: $PUBLIC_IP"
        fi
        if [ -n "$PUBLIC_IP" ] && [ -n "$CF_ZONE_ID" ] && [ -n "$CF_API_TOKEN" ]; then
            # Create A record (or update if exists)
            EXISTING=$(curl -s -X GET "https://api.cloudflare.com/client/v4/zones/$CF_ZONE_ID/dns_records?type=A&name=$PRIVYCS_FQDN" \
                -H "Authorization: Bearer $CF_API_TOKEN" -H "Content-Type: application/json" 2>/dev/null)
            RECORD_ID=$(echo "$EXISTING" | python3 -c "import sys,json; r=json.load(sys.stdin).get('result',[]); print(r[0]['id'] if r else '')" 2>/dev/null || echo "")

            if [ -n "$RECORD_ID" ]; then
                curl -s -X PUT "https://api.cloudflare.com/client/v4/zones/$CF_ZONE_ID/dns_records/$RECORD_ID" \
                    -H "Authorization: Bearer $CF_API_TOKEN" -H "Content-Type: application/json" \
                    --data "{\"type\":\"A\",\"name\":\"$PRIVYCS_FQDN\",\"content\":\"$PUBLIC_IP\",\"proxied\":false}" > /dev/null 2>&1
                log_ok "Updated DNS A record: $PRIVYCS_FQDN -> $PUBLIC_IP"
            else
                curl -s -X POST "https://api.cloudflare.com/client/v4/zones/$CF_ZONE_ID/dns_records" \
                    -H "Authorization: Bearer $CF_API_TOKEN" -H "Content-Type: application/json" \
                    --data "{\"type\":\"A\",\"name\":\"$PRIVYCS_FQDN\",\"content\":\"$PUBLIC_IP\",\"proxied\":false}" > /dev/null 2>&1
                log_ok "Created DNS A record: $PRIVYCS_FQDN -> $PUBLIC_IP"
            fi

            # Create wildcard A record for subdomains
            EXISTING_WILD=$(curl -s -X GET "https://api.cloudflare.com/client/v4/zones/$CF_ZONE_ID/dns_records?type=A&name=*.$PRIVYCS_FQDN" \
                -H "Authorization: Bearer $CF_API_TOKEN" -H "Content-Type: application/json" 2>/dev/null)
            WILD_ID=$(echo "$EXISTING_WILD" | python3 -c "import sys,json; r=json.load(sys.stdin).get('result',[]); print(r[0]['id'] if r else '')" 2>/dev/null || echo "")

            if [ -n "$WILD_ID" ]; then
                curl -s -X PUT "https://api.cloudflare.com/client/v4/zones/$CF_ZONE_ID/dns_records/$WILD_ID" \
                    -H "Authorization: Bearer $CF_API_TOKEN" -H "Content-Type: application/json" \
                    --data "{\"type\":\"A\",\"name\":\"*.$PRIVYCS_FQDN\",\"content\":\"$PUBLIC_IP\",\"proxied\":false}" > /dev/null 2>&1
                log_ok "Updated wildcard DNS: *.$PRIVYCS_FQDN -> $PUBLIC_IP"
            else
                curl -s -X POST "https://api.cloudflare.com/client/v4/zones/$CF_ZONE_ID/dns_records" \
                    -H "Authorization: Bearer $CF_API_TOKEN" -H "Content-Type: application/json" \
                    --data "{\"type\":\"A\",\"name\":\"*.$PRIVYCS_FQDN\",\"content\":\"$PUBLIC_IP\",\"proxied\":false}" > /dev/null 2>&1
                log_ok "Created wildcard DNS: *.$PRIVYCS_FQDN -> $PUBLIC_IP"
            fi

            # Wait for DNS propagation
            log_info "Waiting 10s for DNS propagation..."
            sleep 10
        else
            log_warn "Could not detect public IP or missing CF credentials - skipping DNS record creation"
        fi

        # Cloudflare DNS challenge for Let's Encrypt.
        #
        # This lives under /etc/privycs, not /etc/letsencrypt, because the gateway
        # runs as the privycs user and must be able to rewrite it when the API
        # token is rotated -- /etc/letsencrypt is root-owned. certbot records this
        # path in the renewal config and re-reads it at every renewal, so the two
        # must agree; cmd/gateway/cloudflare_credentials.go writes the same path.
        mkdir -p "$PRIVYCS_CONFIG"
        cat > "$PRIVYCS_CONFIG/cloudflare.ini" << CF_INI
dns_cloudflare_api_token = $CF_API_TOKEN
CF_INI
        chmod 0600 "$PRIVYCS_CONFIG/cloudflare.ini"
        chown privycs:privycs "$PRIVYCS_CONFIG/cloudflare.ini" 2>/dev/null || true

        # NOTE: the ssl_configurations DB row is seeded later in run_migrations(),
        # AFTER schema.sql is applied (the table does not exist yet at this point).

        # The apt-shipped python3-cloudflare 2.20.0 is a "tripwire" release that
        # FORCES a PendingDeprecationWarning on every API call via
        # warnings.simplefilter('always', ...) -- no PYTHONWARNINGS or -W setting
        # can suppress it. Pin to 2.19.* (API-identical, upstream's own recommended
        # fix); pip installs into /usr/local which shadows the apt copy, so certbot,
        # auto-renewal and the gateway all load the quiet 2.19. Best-effort: if pip
        # or 2.19 is unavailable the install still proceeds (just with the warning).
        if command -v pip3 >/dev/null 2>&1 || $PKG_INSTALL python3-pip 2>/dev/null; then
            pip3 install --break-system-packages --quiet 'cloudflare>=2.19,<2.20' 2>/dev/null \
                || pip3 install --quiet 'cloudflare>=2.19,<2.20' 2>/dev/null || true
        fi

        log_info "Requesting SSL certificate via Cloudflare DNS challenge..."
        # 60s, not certbot's default 10: a wildcard writes TWO TXT records to the
        # same _acme-challenge name (one for the domain, one for *.domain) and
        # Let's Encrypt must see both. At 10s it reports "Incorrect TXT record
        # found", which reads like a credentials error and is not.
        certbot certonly --dns-cloudflare \
            --dns-cloudflare-credentials "$PRIVYCS_CONFIG/cloudflare.ini" \
            --dns-cloudflare-propagation-seconds 60 \
            -d "$PRIVYCS_FQDN" \
            -d "*.$PRIVYCS_FQDN" \
            --email "$ADMIN_EMAIL" \
            --agree-tos --non-interactive 2>&1 || {
            log_warn "Certificate request failed - using self-signed certificate"
            return
        }

        # Update nginx with real certificate. "$NGINX_SITE" is the active file on
        # both distros (conf.d on RHEL, sites-available symlinked into sites-enabled
        # on Debian), so editing it in place is all that is needed.
        sed -i "s|/etc/ssl/certs/ssl-cert-snakeoil.pem|/etc/letsencrypt/live/$PRIVYCS_FQDN/fullchain.pem|" "$NGINX_SITE"
        sed -i "s|/etc/ssl/private/ssl-cert-snakeoil.key|/etc/letsencrypt/live/$PRIVYCS_FQDN/privkey.pem|" "$NGINX_SITE"
        # reload-or-restart, not reload: if nginx is not running yet (e.g. it
        # could not start earlier), reload is a no-op that leaves it down.
        nginx -t && systemctl reload-or-restart nginx

        log_ok "SSL certificate installed for $PRIVYCS_FQDN"
        ensure_certificate_renewal
    else
        log_warn "Skipping SSL - using self-signed certificate. Configure manually later."
    fi
}

# ----------------------------------------------------------------------------
# dnsmasq base config: the resolver's own upstreams.
#
# Without it, two things broke fresh installs:
#  - Debian: dnsmasq's unit registers 127.0.0.1 as the ONLY nameserver through
#    resolvconf (openresolv comes with WireGuard) and takes its own upstreams
#    from /run/dnsmasq/resolv.conf, which is empty. After the first dnsmasq
#    restart -- the agent does one on its first sync -- the whole host could
#    not resolve any name.
#  - Ubuntu: dnsmasq binds the wildcard address by default, the systemd-resolved
#    stub already holds 127.0.0.53:53, so dnsmasq failed to start.
# The agent writes the same file (buildDnsmasqBaseConfig in
# cmd/agent/websocket_agent_domain_routing.go) but only when it installs
# dnsmasq itself, and it keeps any existing file that names a default upstream.
# Keep the two in sync. Upstreams: resolv.conf minus 127.0.0.1/::1, else public.
# ----------------------------------------------------------------------------
write_dnsmasq_base_config() {
    local f=/etc/dnsmasq.d/00-privycs-base.conf ns servers=""
    mkdir -p /etc/dnsmasq.d
    # RHEL 9's stock /etc/dnsmasq.conf sets "interface=lo" and "bind-interfaces".
    # bind-interfaces cannot be combined with bind-dynamic (dnsmasq refuses to
    # start), and interface=lo would keep VPN clients from ever reaching it.
    # Open-resolver protection is the agent's iptables INPUT rules.
    if [ -f /etc/dnsmasq.conf ] \
       && grep -qE '^[[:space:]]*(bind-interfaces|interface=lo)[[:space:]]*$' /etc/dnsmasq.conf; then
        sed -i -E 's/^[[:space:]]*(bind-interfaces|interface=lo)[[:space:]]*$/# \1  # disabled by privycs: conflicts with bind-dynamic/' \
            /etc/dnsmasq.conf
        log_info "dnsmasq.conf: disabled bind-interfaces/interface=lo (conflict with bind-dynamic)"
        [ -f "$f" ] && systemctl restart dnsmasq 2>/dev/null || true
    fi
    if [ -f "$f" ] && grep -qE '^[[:space:]]*server=[^/[:space:]]' "$f"; then
        log_info "dnsmasq base config already names upstream resolvers ($f)"
        return 0
    fi
    for ns in $(awk '/^[[:space:]]*nameserver[[:space:]]/{print $2}' /etc/resolv.conf 2>/dev/null); do
        case "$ns" in
            127.0.0.1|::1) ;;
            *) servers="$servers $ns" ;;
        esac
    done
    [ -n "$servers" ] || servers="1.1.1.1 8.8.8.8"
    {
        echo "# Privycs dnsmasq base config - auto-generated"
        echo "# Local DNS forwarder for VPN clients"
        echo ""
        for ns in $servers; do echo "server=$ns"; done
        echo ""
        echo "# bind-dynamic: listen on interfaces as they appear/disappear (VPN tunnels)."
        echo "bind-dynamic"
        echo "# Disable local-service restriction so VPN clients on non-local subnets can query."
        echo "except-interface=nonexistent0"
        echo "# Open resolver protection is handled by iptables INPUT chain rules."
        echo "no-resolv"
        echo "cache-size=1000"
    } > "$f"
    chmod 0644 "$f"
    log_ok "dnsmasq base config written (upstreams:$servers)"
}

# ============================================================================
# Step 9: Create systemd Services
# ============================================================================

create_services() {
    log_step "Creating systemd Services"

    # Determine LimitNOFILE from current system fs.file-max (set by performance profiles)
    # with a minimum of 65535 to ensure sane defaults even without a profile applied
    SYSTEM_FILE_MAX=$(cat /proc/sys/fs/file-max 2>/dev/null || echo 65535)
    if [ "$SYSTEM_FILE_MAX" -lt 65535 ]; then
        SYSTEM_FILE_MAX=65535
    fi
    log_ok "Using LimitNOFILE=$SYSTEM_FILE_MAX (from fs.file-max, min 65535)"

    # Without a Let's Encrypt certificate (no Cloudflare token, or certbot
    # failed) nginx serves the self-signed placeholder. The local agent rejected
    # it (x509) and never came online. That agent only ever talks to the gateway
    # on this same host, so pin the FQDN to loopback and let this one agent skip
    # verification. Remote agents keep full certificate verification.
    local agent_tls_env=""
    if [ ! -f "/etc/letsencrypt/live/$PRIVYCS_FQDN/fullchain.pem" ]; then
        sed -i 's/^\(        "api_port": 8080,\)$/\1\n        "skip_tls_verify": true,/' \
            "$PRIVYCS_HOME/config/privycs.json"
        grep -qxF "127.0.0.1 $PRIVYCS_FQDN" /etc/hosts || echo "127.0.0.1 $PRIVYCS_FQDN" >> /etc/hosts
        agent_tls_env="Environment=PRIVYCS_SKIP_TLS_VERIFY=true"
        log_warn "No trusted certificate: the local agent skips TLS verification to its own"
        log_warn "  gateway ($PRIVYCS_FQDN pinned to 127.0.0.1). Remote agents need a trusted"
        log_warn "  certificate - configure Let's Encrypt under Settings > SSL."
    fi

    # Gateway service. Every user of this server can read a unit file, so the
    # database password comes from secrets.env (0600), never from here.
    cat > /etc/systemd/system/privycs-gateway.service << SERVICE
[Unit]
Description=Privycs VPN Management Gateway
After=network.target ${PG_SERVICE:-postgresql}.service
Wants=${PG_SERVICE:-postgresql}.service

[Service]
Type=simple
User=$PRIVYCS_USER
Group=$PRIVYCS_USER
WorkingDirectory=$PRIVYCS_HOME/bin
ExecStart=$PRIVYCS_HOME/bin/gateway
Restart=always
RestartSec=5
EnvironmentFile=$PRIVYCS_CONFIG/secrets.env
LimitNOFILE=$SYSTEM_FILE_MAX

[Install]
WantedBy=multi-user.target
SERVICE

    # Agent service
    cat > /etc/systemd/system/privycs-agent.service << SERVICE
[Unit]
Description=Privycs VPN Management Agent
After=network.target privycs-gateway.service
Wants=privycs-gateway.service

[Service]
Type=simple
User=$PRIVYCS_USER
Group=$PRIVYCS_USER
WorkingDirectory=$PRIVYCS_HOME/bin
ExecStart=$PRIVYCS_HOME/bin/agent
Restart=always
RestartSec=5
LimitNOFILE=$SYSTEM_FILE_MAX
$agent_tls_env

[Install]
WantedBy=multi-user.target
SERVICE

    write_dnsmasq_base_config

    # dnsmasq FD limit override
    mkdir -p /etc/systemd/system/dnsmasq.service.d
    cat > /etc/systemd/system/dnsmasq.service.d/fd-limit.conf << FD
[Service]
LimitNOFILE=$SYSTEM_FILE_MAX
FD

    systemctl daemon-reload
    systemctl enable privycs-gateway privycs-agent
    log_ok "systemd services created"

    # Operator convenience: systemd-aware start/stop/restart wrappers under
    # $PRIVYCS_HOME/scripts, named like the dev-tree scripts but backed by
    # systemctl (the services are managed by systemd, so a PID-killing dev
    # script would fight the unit). Symlinked into /usr/local/bin so an admin
    # can run `privycs-restart` from anywhere.
    mkdir -p "$PRIVYCS_HOME/scripts"
    local svc="privycs-gateway privycs-agent"
    cat > "$PRIVYCS_HOME/scripts/privycs-start.sh" << START
#!/bin/bash
# Start the Privycs services via systemd.
exec systemctl start $svc
START
    cat > "$PRIVYCS_HOME/scripts/privycs-stop.sh" << STOP
#!/bin/bash
# Stop the Privycs services via systemd.
exec systemctl stop $svc
STOP
    cat > "$PRIVYCS_HOME/scripts/privycs-restart.sh" << RESTART
#!/bin/bash
# Restart the Privycs services via systemd (gateway first, then agent).
systemctl restart privycs-gateway && systemctl restart privycs-agent
RESTART
    chmod +x "$PRIVYCS_HOME/scripts/"privycs-*.sh
    chown -R "$PRIVYCS_USER:$PRIVYCS_USER" "$PRIVYCS_HOME/scripts"
    for s in start stop restart; do
        ln -sf "$PRIVYCS_HOME/scripts/privycs-$s.sh" "/usr/local/bin/privycs-$s" 2>/dev/null || true
    done
    log_ok "Service control scripts installed ($PRIVYCS_HOME/scripts, privycs-{start,stop,restart})"
}

# ============================================================================
# Step 10: Configure Kernel Parameters
# ============================================================================

configure_kernel() {
    log_step "Configuring Kernel Parameters"

    cat > /etc/sysctl.d/99-privycs.conf << SYSCTL
# Privycs VPN - IP forwarding
net.ipv4.ip_forward = 1
net.ipv6.conf.all.forwarding = 1

# Connection tracking for traffic flow logging
net.netfilter.nf_conntrack_acct = 1

# Loose reverse path filter (needed for VPN routing)
net.ipv4.conf.all.rp_filter = 2
net.ipv4.conf.default.rp_filter = 2
SYSCTL

    sysctl -p /etc/sysctl.d/99-privycs.conf 2>/dev/null || true
    log_ok "Kernel parameters configured"
}

# ============================================================================
# Step 11: Run Database Migrations
# ============================================================================

# apply_incremental_migrations records the baseline version (force 0) and runs
# any post-baseline incremental migrations via the golang-migrate CLI.
# Best-effort: never aborts the install (the schema dump already created the DB).
apply_incremental_migrations() {
    local mig_url mig_dir out
    # Match the app's own DB connection (config uses ssl_mode: disable).
    # Password in the environment: the command line is readable by every user.
    mig_url="postgres://$PRIVYCS_USER@localhost:5432/privycs?sslmode=disable"

    if ! ensure_migrate_cli; then
        log_warn "migrate CLI unavailable - skipping incremental migrations"
        return 0
    fi

    # Obtain the migrations directory (the schema-success path above did not need it).
    if curl -fsSL $CURL_AUTH -o /tmp/privycs-migrations.tar.gz "$DOWNLOAD_BASE/migrations-latest.tar.gz" 2>/dev/null; then
        rm -rf /tmp/privycs-migrations && mkdir -p /tmp/privycs-migrations
        tar xzf /tmp/privycs-migrations.tar.gz -C /tmp/privycs-migrations 2>/dev/null || true
        mig_dir="/tmp/privycs-migrations/migrations"
    fi
    if [ -z "${mig_dir:-}" ] || [ ! -d "$mig_dir" ]; then
        log_warn "Migrations directory unavailable - baseline version not recorded"
        return 0
    fi

    # Record baseline (version 0) as applied. Fresh DB -> creates schema_migrations at 0.
    log_info "Recording migration baseline (force 0)..."
    PGPASSWORD="$DB_PASSWORD" "$MIGRATE_BIN" -path "$mig_dir" -database "$mig_url" force 0 >/dev/null 2>&1 || true

    # Apply incremental migrations (anything after the baseline).
    # `|| rc=$?`, not `; rc=$?`: under set -e the latter exits on failure.
    local rc=0
    out="$(PGPASSWORD="$DB_PASSWORD" "$MIGRATE_BIN" -path "$mig_dir" -database "$mig_url" up 2>&1)" || rc=$?
    if echo "$out" | grep -qiE "no change"; then
        log_ok "No incremental migrations to apply"
    elif [ $rc -eq 0 ]; then
        log_ok "Incremental migrations applied"
        [ -n "$out" ] && echo "$out"
    else
        log_err "Incremental migrations FAILED - schema may be out of date:"
        echo "$out" | sed 's#://[^@]*@#://***@#g'
        log_err "Resolve and re-run with scripts/migrate.sh up"
    fi

    rm -rf /tmp/privycs-migrations /tmp/privycs-migrations.tar.gz
}

run_migrations() {
    log_step "Running Database Migrations"

    # Download and apply the COMPLETE database schema.
    # This is a pg_dump --schema-only export from the production database,
    # containing all 230+ tables, indexes, functions, and constraints.
    # Using the full schema dump instead of individual migrations ensures
    # no tables are missing (54 tables are created by gateway Go code and
    # not covered by SQL migration files).

    log_info "Downloading database schema..."

    if curl -fsSL $CURL_AUTH -o /tmp/privycs-schema.sql "$DOWNLOAD_BASE/schema.sql" 2>/dev/null; then
        TABLE_COUNT=$(grep -c "CREATE TABLE" /tmp/privycs-schema.sql)
        log_info "Applying complete schema ($TABLE_COUNT tables)..."

        # Replace hardcoded role name from production dump with actual user
        sed -i "s/privycs_user/$PRIVYCS_USER/g" /tmp/privycs-schema.sql

        # Pre-create extensions as the superuser (privycs is not a superuser);
        # the schema's own "CREATE EXTENSION IF NOT EXISTS" lines then become
        # harmless no-ops when the schema is applied as privycs below.
        grep -iE '^[[:space:]]*CREATE EXTENSION' /tmp/privycs-schema.sql \
            | sudo -u postgres psql -d privycs > /dev/null 2>&1 || true

        # Apply the schema AS the app user so privycs OWNS every object from the
        # start (tables, views, sequences, functions). This avoids the historical
        # postgres/privycs two-owner split, where views stayed postgres-owned and
        # later migrations (run as privycs) could not ALTER/DROP them.
        PGPASSWORD="$DB_PASSWORD" psql -U "$PRIVYCS_USER" -h localhost -d privycs \
            -f /tmp/privycs-schema.sql > /dev/null 2>&1

        # Robustness: if the privycs-owned apply produced no tables (e.g. password
        # auth not ready yet), fall back to applying as postgres so a fresh install
        # is never left with an empty database.
        APPLIED_TABLES=$(sudo -u postgres psql -d privycs -tAc \
            "SELECT count(*) FROM pg_tables WHERE schemaname='public'" 2>/dev/null || echo 0)
        if [ "${APPLIED_TABLES:-0}" -lt 1 ]; then
            log_warn "Schema apply as $PRIVYCS_USER produced no tables; applying as postgres"
            sudo -u postgres psql -d privycs -f /tmp/privycs-schema.sql > /dev/null 2>&1
        fi

        # Safety net: hand any object that still ended up postgres-owned (tables,
        # views, materialized views; linked sequences follow their table) to the
        # app user. Excludes extension-owned objects. Normally a no-op now that the
        # schema is applied as privycs, but it also normalizes the postgres-apply
        # fallback path above and covers VIEWS (which the old reassign missed).
        sudo -u postgres psql -d privycs -c "
            DO \$\$ DECLARE r RECORD;
            BEGIN
                FOR r IN
                    SELECT c.relkind, c.relname FROM pg_class c
                    JOIN pg_namespace n ON n.oid = c.relnamespace
                    JOIN pg_roles o ON o.oid = c.relowner
                    WHERE n.nspname = 'public' AND o.rolname = 'postgres'
                      AND c.relkind IN ('r','p','v','m')
                      AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.objid = c.oid AND d.deptype = 'e')
                LOOP
                    BEGIN
                        EXECUTE format('ALTER %s public.%I OWNER TO $PRIVYCS_USER',
                            CASE r.relkind WHEN 'v' THEN 'VIEW'
                                           WHEN 'm' THEN 'MATERIALIZED VIEW'
                                           ELSE 'TABLE' END, r.relname);
                    EXCEPTION WHEN others THEN NULL;
                    END;
                END LOOP;
                -- Same for functions/procedures (pg_proc): the schema's own
                -- routines must be app-owned so later migrations can replace them;
                -- extension routines (pgcrypto/pg_cron/...) are excluded.
                FOR r IN
                    SELECT p.oid::regprocedure AS sig FROM pg_proc p
                    JOIN pg_namespace n ON n.oid = p.pronamespace
                    JOIN pg_roles o ON o.oid = p.proowner
                    WHERE n.nspname = 'public' AND o.rolname = 'postgres'
                      AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.objid = p.oid AND d.classid = 'pg_proc'::regclass AND d.deptype = 'e')
                LOOP
                    BEGIN
                        EXECUTE format('ALTER ROUTINE %s OWNER TO $PRIVYCS_USER', r.sig);
                    EXCEPTION WHEN others THEN NULL;
                    END;
                END LOOP;
            END \$\$;" 2>/dev/null || true

        rm -f /tmp/privycs-schema.sql
        log_ok "Database schema applied ($TABLE_COUNT tables)"
    else
        log_warn "Schema download failed. Trying individual migrations..."

        # Fallback: download and apply migration files
        if curl -fsSL $CURL_AUTH -o /tmp/migrations.tar.gz "$DOWNLOAD_BASE/migrations-latest.tar.gz" 2>/dev/null; then
            mkdir -p /tmp/privycs-mig
            tar xzf /tmp/migrations.tar.gz -C /tmp/privycs-mig
            for sql_file in $(ls /tmp/privycs-mig/migrations/*.up.sql 2>/dev/null | sort -V); do
                sudo -u postgres psql -d privycs -f "$sql_file" > /dev/null 2>&1 || true
            done
            rm -rf /tmp/privycs-mig /tmp/migrations.tar.gz
            log_ok "Migration files applied"
        else
            log_err "Cannot download schema or migrations. Database will be incomplete."
            log_err "Manually apply: psql -U privycs -d privycs -f schema.sql"
        fi
    fi

    # Record the baseline migration version and apply any incremental migrations.
    # The schema applied above corresponds to golang-migrate baseline version 0.
    # We `force 0` so future `migrate up` runs (here and in update.sh) skip the
    # baseline and only apply post-baseline incremental migrations.
    apply_incremental_migrations

    # Run gateway briefly to create auth tables (11 tables created by Go code)
    log_info "Running gateway initialization (auth tables, indexes)..."
    cd "$PRIVYCS_HOME/bin"
    sudo -u "$PRIVYCS_USER" bash -c "
        export PRIVYCS_JWT_SECRET='$JWT_SECRET'
        timeout 20 $PRIVYCS_HOME/bin/gateway 2>&1 || true
    " 2>&1 | grep -iE "migration|table|success|ready" | head -5 || true

    # Provision a matching agent enrollment token in the DB so the LOCAL agent can
    # authenticate. The same token is written into the agent config (agent.enrollment_token)
    # at config-write time; on first start the agent enrolls, the gateway issues a per-agent
    # JWT, and the agent comes online. Without this the agent has NO credential and fails auth
    # on every fresh install. Long-lived + multi-use so the agent self-heals if its JWT is lost.
    # The database keeps a SHA-256 digest of the token (the gateway compares
    # digests); a schema without the token_hint column gets the plain token,
    # which the gateway still accepts.
    if sudo -u postgres psql -d privycs -c "INSERT INTO agent_enrollment_tokens (token, token_hint, label, location, expires_at, max_uses, use_count, is_revoked) VALUES ('sha256:' || encode(sha256(convert_to('$ENROLL_TOKEN', 'UTF8')), 'hex'), right('$ENROLL_TOKEN', 4), 'auto-local-agent', '$(hostname)', now() + interval '365 days', 1000, 0, false) ON CONFLICT (token) DO NOTHING;" >/dev/null 2>&1 \
        || sudo -u postgres psql -d privycs -c "INSERT INTO agent_enrollment_tokens (token, label, location, expires_at, max_uses, use_count, is_revoked) VALUES ('$ENROLL_TOKEN', 'auto-local-agent', '$(hostname)', now() + interval '365 days', 1000, 0, false) ON CONFLICT (token) DO NOTHING;" >/dev/null 2>&1; then
        log_ok "Agent enrollment token provisioned"
    else
        log_warn "Could not provision agent enrollment token (agent may need manual enrollment)"
    fi

    # Seed the SSL configuration so the dashboard shows it as CONFIGURED with the
    # install-time data (domain, cloudflare provider + API token, email, auto-renew,
    # wildcard, key size, cert paths) -- exactly the columns the SSL settings page
    # reads. Persisted independently of whether certbot issuance (setup_ssl, runs
    # earlier) succeeded, so an LE rate-limit does not leave SSL unconfigured.
    # ON CONFLICT keeps re-installs idempotent. Must run here, after schema.sql is
    # applied -- the ssl_configurations table does not exist during setup_ssl.
    if [ -n "$CF_API_TOKEN" ]; then
        if sudo -u postgres psql -d privycs -c "
            INSERT INTO ssl_configurations
                (domain, email, certificate_type, dns_provider, dns_credentials,
                 auto_renewal, wildcard, key_size, certificate_path, private_key_path, is_active)
            VALUES
                ('$PRIVYCS_FQDN', '$ADMIN_EMAIL', 'rsa', 'cloudflare',
                 jsonb_build_object('apiToken', '$CF_API_TOKEN'),
                 true, true, 2048,
                 '/etc/letsencrypt/live/$PRIVYCS_FQDN/fullchain.pem',
                 '/etc/letsencrypt/live/$PRIVYCS_FQDN/privkey.pem', true)
            ON CONFLICT (domain) DO UPDATE SET
                email = EXCLUDED.email,
                certificate_type = EXCLUDED.certificate_type,
                dns_provider = EXCLUDED.dns_provider,
                dns_credentials = EXCLUDED.dns_credentials,
                auto_renewal = EXCLUDED.auto_renewal,
                wildcard = EXCLUDED.wildcard,
                key_size = EXCLUDED.key_size,
                certificate_path = EXCLUDED.certificate_path,
                private_key_path = EXCLUDED.private_key_path,
                is_active = true,
                updated_at = CURRENT_TIMESTAMP;
        " >/dev/null 2>&1; then
            log_ok "SSL configuration seeded in database ($PRIVYCS_FQDN)"
        else
            log_warn "Could not seed SSL configuration into the database"
        fi
    fi

    # Grant the app DB user (privycs) access to ALL schema objects. schema.sql is applied
    # as the postgres superuser, so objects it creates -- crucially the unified_vpn_* VIEWS
    # -- are owned by postgres and NOT readable by privycs. Without this GRANT the gateway
    # connects fine but every query against those views fails with
    # "permission denied for view ...", surfacing as HTTP 500 across the VPN/connections UI.
    # ALL TABLES includes views; ALTER DEFAULT PRIVILEGES covers anything postgres adds later.
    sudo -u postgres psql -d privycs >/dev/null 2>&1 <<GRANTSQL
GRANT USAGE ON SCHEMA public TO $PRIVYCS_USER;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO $PRIVYCS_USER;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO $PRIVYCS_USER;
GRANT ALL PRIVILEGES ON ALL FUNCTIONS IN SCHEMA public TO $PRIVYCS_USER;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO $PRIVYCS_USER;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO $PRIVYCS_USER;
GRANTSQL
    log_ok "Granted $PRIVYCS_USER access to all schema objects (tables + views)"

    # Verify critical tables exist (use postgres user for reliability)
    CRITICAL_TABLES="users wireguard_interfaces wireguard_peers agent_configurations system_metrics_timeseries"
    MISSING=0
    for tbl in $CRITICAL_TABLES; do
        if ! sudo -u postgres psql -d privycs -t \
            -c "SELECT 1 FROM pg_tables WHERE tablename='$tbl'" 2>/dev/null | grep -q 1; then
            log_warn "Critical table missing: $tbl"
            MISSING=$((MISSING + 1))
        fi
    done

    if [ $MISSING -eq 0 ]; then
        TOTAL=$(sudo -u postgres psql -d privycs -t \
            -c "SELECT COUNT(*) FROM pg_tables WHERE schemaname='public'" 2>/dev/null | tr -d ' ')
        log_ok "Database fully initialized ($TOTAL tables)"
    else
        log_warn "Database incomplete ($MISSING critical tables missing). Check logs."
    fi
}

# ============================================================================
# Step 12: Create Admin User
# ============================================================================

# The first start sets up tables and takes longer on a slow or busy host.
wait_for_gateway() {
    local _i
    for _i in $(seq 1 60); do
        curl -fs -m 5 -o /dev/null "http://127.0.0.1:8090/health" 2>/dev/null && return 0
        sleep 1
    done
    log_warn "The gateway does not answer yet - check: journalctl -u privycs-gateway"
    return 0
}

create_admin_user() {
    log_step "Creating Admin User"

    # Admin user is created via the gateway's registration API
    # This ensures proper bcrypt hashing by the Go backend
    # The gateway must be running (started in start_services before this is called later)
    ADMIN_CREATED=false
}

# ============================================================================
# Step 13: Start Services
# ============================================================================

start_services() {
    log_step "Starting Privycs Services"

    # Ensure FQDN resolves locally (agent connects to gateway via FQDN)
    if ! getent hosts "$PRIVYCS_FQDN" > /dev/null 2>&1; then
        log_info "Adding $PRIVYCS_FQDN to /etc/hosts for local resolution"
        echo "127.0.0.1 $PRIVYCS_FQDN" >> /etc/hosts
    fi

    # restart, not start: apt started dnsmasq before its base config existed.
    systemctl enable dnsmasq 2>/dev/null || true
    systemctl restart dnsmasq 2>/dev/null || log_warn "dnsmasq did not start - check: journalctl -u dnsmasq"
    systemctl start privycs-gateway
    wait_for_gateway
    systemctl start privycs-agent
    sleep 3
    wait_for_gateway

    # Create admin user via API (gateway handles bcrypt hashing)
    log_info "Creating admin user via API..."

    # Step 1: Try to register (works for fresh installs)
    curl -s -X POST "http://127.0.0.1:8090/api/v1/auth/register" \
        -H "Content-Type: application/json" \
        -d "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PASSWORD\",\"first_name\":\"Admin\",\"last_name\":\"User\"}" 2>/dev/null || true

    # Step 2: Activate and set admin role
    sudo -u postgres psql -d privycs -c "
        UPDATE users SET is_active = true, role = 'admin' WHERE email = '$ADMIN_EMAIL';
    " 2>/dev/null || true

    # Step 3: Always update password hash (handles re-installations with new password)
    # Login with the new password to verify, if it fails, reset via API
    LOGIN_RESULT=$(curl -s -X POST "http://127.0.0.1:8090/api/v1/auth/login" \
        -H "Content-Type: application/json" \
        -d "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PASSWORD\"}" 2>/dev/null || true)

    if echo "$LOGIN_RESULT" | grep -q '"token"'; then
        log_ok "Admin user verified: $ADMIN_EMAIL"
    else
        # Password mismatch from a previous install -- reset the password hash
        # directly in the DB. Privileged default accounts now carry random
        # passwords (no hardcoded seed credential exists), so there is no known
        # account to log in with; the bcrypt-direct DB update is the recovery path.
        log_info "Resetting admin password..."

        # Generate a bcrypt hash directly and update the DB
        BCRYPT_HASH=$(python3 -c "
try:
    import bcrypt
    print(bcrypt.hashpw('$ADMIN_PASSWORD'.encode(), bcrypt.gensalt(12)).decode())
except:
    import subprocess
    result = subprocess.run(['htpasswd', '-nbBC', '12', '', '$ADMIN_PASSWORD'], capture_output=True, text=True)
    if result.returncode == 0:
        print(result.stdout.strip().split(':')[1])
    else:
        print('')
" 2>/dev/null || echo "")

        ADMIN_UPDATED=""
        if [ -n "$BCRYPT_HASH" ]; then
            ADMIN_UPDATED=$(sudo -u postgres psql -d privycs -c "
                UPDATE users SET password_hash = '$BCRYPT_HASH', failed_attempts = 0, locked_until = NULL WHERE email = '$ADMIN_EMAIL';
            " 2>/dev/null || true)
        fi
        if [ "$ADMIN_UPDATED" = "UPDATE 1" ]; then
            log_ok "Admin password updated: $ADMIN_EMAIL"
        else
            log_err "The admin account $ADMIN_EMAIL could not be set up. Run the installer again once the gateway is running."
        fi
    fi

    # Verify
    if systemctl is-active --quiet privycs-gateway; then
        log_ok "Gateway is running"
    else
        log_err "Gateway failed to start - check: journalctl -u privycs-gateway"
    fi

    if systemctl is-active --quiet nginx; then
        log_ok "nginx is running"
    else
        log_err "nginx is not running - the dashboard is unreachable; check: nginx -t"
    fi

    if systemctl is-active --quiet privycs-agent; then
        log_ok "Agent is running"
    else
        log_warn "Agent not running yet - may need gateway to be fully initialized first"
    fi
}

# ============================================================================
# Step 14: Print Summary
# ============================================================================

print_summary() {
    echo ""
    echo -e "${GREEN}============================================================================${NC}"
    echo -e "${GREEN} Privycs Installation Complete${NC}"
    echo -e "${GREEN}============================================================================${NC}"
    echo ""
    echo -e "  ${CYAN}Dashboard:${NC}     https://$PRIVYCS_FQDN/"
    echo -e "  ${CYAN}Admin Email:${NC}   $ADMIN_EMAIL"
    echo -e "  ${CYAN}Admin Password:${NC} $ADMIN_PASSWORD"
    echo ""
    echo -e "  ${CYAN}Database:${NC}"
    echo -e "    Host:      localhost:5432"
    echo -e "    Database:  privycs"
    echo -e "    User:      $PRIVYCS_USER"
    echo -e "    Password:  PRIVYCS_DB_PASSWORD in $PRIVYCS_CONFIG/secrets.env (readable by root and $PRIVYCS_USER)"
    echo ""
    echo -e "  ${CYAN}Secrets File:${NC}  $PRIVYCS_CONFIG/secrets.env"
    echo -e "  ${CYAN}Config File:${NC}   $PRIVYCS_HOME/config/privycs.json"
    echo -e "  ${CYAN}Logs:${NC}          $PRIVYCS_LOG/"
    echo ""
    echo -e "  ${CYAN}Services:${NC}"
    echo -e "    Gateway:   systemctl status privycs-gateway"
    echo -e "    Agent:     systemctl status privycs-agent"
    echo ""
    echo -e "  ${CYAN}Installed Components:${NC}"
    [ "$INSTALL_WIREGUARD" = true ] && echo "    - WireGuard"
    [ "$INSTALL_OPENVPN" = true ] && echo "    - OpenVPN"
    [ "$INSTALL_STRONGSWAN" = true ] && echo "    - strongSwan (IPSec/IKEv2)"
    [ "$INSTALL_CROWDSEC" = true ] && echo "    - CrowdSec"
    [ "$INSTALL_SURICATA" = true ] && echo "    - Suricata IDS/IPS"
    echo ""
    if [ "$USE_CLOUDFLARE" = true ]; then
        echo -e "  ${CYAN}SSL:${NC}           Let's Encrypt via Cloudflare DNS (auto-renewal)"
    else
        echo -e "  ${CYAN}SSL:${NC}           Self-signed (configure Let's Encrypt manually)"
    fi
    echo ""
    echo -e "${YELLOW}  IMPORTANT: Save your admin credentials above!${NC}"
    echo -e "${YELLOW}  Change your admin password after first login.${NC}"
    echo ""
    echo -e "${GREEN}============================================================================${NC}"
}

# ============================================================================
# Main
# ============================================================================

main() {
    # Safe here: the whole script, including the final `main "$@"; exit` line,
    # has been read by the time main runs.
    [ "$STDIN_FROM_TTY" = true ] && exec </dev/tty
    # Distro Python packages (suricata-update, the Cloudflare module) predate
    # Python 3.12 and print dozens of harmless "invalid escape sequence"
    # SyntaxWarnings while they are compiled during the install.
    export PYTHONWARNINGS="ignore::SyntaxWarning"
    check_root
    detect_os
    ensure_dns
    collect_input
    install_dependencies
    setup_user_and_dirs
    setup_database
    download_binaries
    create_config
    setup_nginx
    setup_ssl
    configure_database_ssl
    create_services
    configure_kernel
    run_migrations
    start_services
    create_admin_user
    print_summary
}

# One line on purpose: bash has read it whole before main runs, so after a
# piped install it exits instead of reading more input from the terminal.
main "$@"; exit $?
