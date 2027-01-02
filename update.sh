#!/bin/bash
# ============================================================================
# Privycs Update Script
# ============================================================================
# Downloads latest binaries and restarts all services.
# Usage: curl -fsSL https://github.com/hoep/privycs/releases/latest/download/update.sh | sudo bash
#    or: sudo bash update.sh
# Options:
#   --token TOKEN    Optional: download from the token-protected mirror on
#                    www.privycs.com instead of the public GitHub release
#   --skip-frontend  Skip frontend (dashboard) update
#   --skip-connect   Skip privycs-connect update
# ============================================================================

UPDATE_SCRIPT_VERSION="1.4.7"

set -e

# Move to a directory guaranteed to exist. When invoked from a now-deleted CWD
# (e.g. the operator's shell was inside a path a prior uninstall removed), every
# subshell otherwise spams "getcwd: cannot access parent directories". All real
# work uses absolute paths, so the working directory itself is irrelevant.
cd / 2>/dev/null || true

# --- Colors ---
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

# --- Defaults ---
PRIVYCS_HOME="/opt/privycs"
PRIVYCS_CONFIG="/etc/privycs"
DOWNLOAD_BASE_GITHUB="https://github.com/hoep/privycs/releases/latest/download"
DOWNLOAD_BASE_MIRROR="https://www.privycs.com/downloads"
DOWNLOAD_BASE="$DOWNLOAD_BASE_GITHUB"
FRONTEND_DIR="/var/www/html"
DOWNLOAD_TOKEN=""
CURL_AUTH=""
SKIP_FRONTEND=false
SKIP_CONNECT=false
FORCE=false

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
        --skip-frontend)
            SKIP_FRONTEND=true
            shift
            ;;
        --skip-connect)
            SKIP_CONNECT=true
            shift
            ;;
        --force|-f)
            FORCE=true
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

# --- Helpers ---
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
# Identical to the copy in install.sh -- keep both in sync.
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
        log_ok "License terms refreshed in $PRIVYCS_HOME (LICENSE, NOTICE)"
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
# Pinned version for reproducible upgrades. Sets MIGRATE_BIN on success.
# Identical to the copy in install.sh -- keep both in sync.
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

# resolve_db_password prints the database password, preferring the authoritative
# /etc/privycs/secrets.env (PRIVYCS_DB_PASSWORD) that the gateway itself uses at
# runtime (config.go applySecretOverrides overrides the JSON), and only falling
# back to the password embedded in privycs.json. This keeps the migration step's
# credentials in sync with the running gateway even after a password rotation or
# a secrets-at-rest change that leaves the JSON password stale/empty. The env
# file is read by field, never `source`d, to avoid shell pollution/injection.
resolve_db_password() {
    local cfg="$1" secrets line pw
    for secrets in /etc/privycs/secrets.env "$PRIVYCS_HOME/config/secrets.env"; do
        [ -f "$secrets" ] || continue
        line=$(grep -E '^[[:space:]]*(export[[:space:]]+)?PRIVYCS_DB_PASSWORD=' "$secrets" | head -1)
        [ -n "$line" ] || continue
        pw=${line#*PRIVYCS_DB_PASSWORD=}   # value after '='; tolerant of '=' inside the value
        pw=${pw%\"}; pw=${pw#\"}            # strip optional surrounding double quotes
        pw=${pw%\'}; pw=${pw#\'}            # strip optional surrounding single quotes
        [ -n "$pw" ] && { printf '%s' "$pw"; return 0; }
    done
    grep -o '"password":[[:space:]]*"[^"]*"' "$cfg" | head -1 | cut -d'"' -f4
}

# run_db_migrations applies any post-baseline incremental migrations to the
# box's existing database via the golang-migrate CLI. It is intentionally
# defensive: it never runs `down`, never drops, and never aborts the update.
#
# Existing-box safety -- schema_migrations state on already-installed boxes is
# unknown. Three cases are handled:
#   * version UNSET (no schema_migrations table/row): the box was provisioned
#     from schema.sql == baseline, so we `force 0` to record the baseline, then
#     `up`. Without this, a naive `up` would try to re-apply the baseline dump
#     and fail (the baseline is a pg_dump with psql meta-commands).
#   * version 0 or a version shipped in the bundle -> just `up`.
#   * legacy version (e.g. 125 from the old historical sequence, before the
#     2026-06-24 baseline): golang-migrate refuses `up` from a version it has
#     no file for, and the box's schema relative to the baseline is unknown.
#     Reported as an error; the schema is left alone.
#
# Every migrate call is written `x="$(cmd)" || rc=$?`. Under set -e the form
# `x="$(cmd)"; rc=$?` exits the whole script when cmd fails -- that stopped
# updates right here, with the services stopped and no message at all.
run_db_migrations() {
    local cfg="$PRIVYCS_HOME/config/privycs.json"
    if [ ! -f "$cfg" ]; then
        log_warn "DB config not found ($cfg) - skipping migrations"
        return 0
    fi

    local dbh dbp dbn dbu dbpass dbssl
    dbh=$(grep -o '"host":[[:space:]]*"[^"]*"' "$cfg" | head -1 | cut -d'"' -f4)
    dbp=$(grep -o '"port":[[:space:]]*[0-9]*' "$cfg" | head -1 | grep -o '[0-9]*')
    dbn=$(grep -o '"name":[[:space:]]*"[^"]*"' "$cfg" | head -1 | cut -d'"' -f4)
    dbu=$(grep -o '"username":[[:space:]]*"[^"]*"' "$cfg" | head -1 | cut -d'"' -f4)
    dbpass=$(resolve_db_password "$cfg")   # secrets.env first, privycs.json fallback
    dbssl=$(grep -o '"ssl_mode":[[:space:]]*"[^"]*"' "$cfg" | head -1 | cut -d'"' -f4)
    [ -n "$dbh" ] || dbh="localhost"
    [ -n "$dbp" ] || dbp="5432"
    [ -n "$dbssl" ] || dbssl="disable"
    if [ -z "$dbn" ] || [ -z "$dbu" ]; then
        log_warn "Could not read DB name/user from config - skipping migrations"
        return 0
    fi
    # Password in the environment: the command line is readable by every user.
    local url="postgres://${dbu}@${dbh}:${dbp}/${dbn}?sslmode=${dbssl}"

    if ! ensure_migrate_cli; then
        log_warn "migrate CLI unavailable - skipping migrations (schema not upgraded)"
        return 0
    fi

    # Download + extract the migrations bundle (update.sh did not fetch it before).
    if ! curl -fsSL $CURL_AUTH -o /tmp/privycs-migrations.tar.gz "$DOWNLOAD_BASE/migrations-latest.tar.gz" 2>/dev/null; then
        log_warn "Could not download migrations bundle - skipping migrations"
        return 0
    fi
    rm -rf /tmp/privycs-migrations && mkdir -p /tmp/privycs-migrations
    tar xzf /tmp/privycs-migrations.tar.gz -C /tmp/privycs-migrations 2>/dev/null || true
    local mdir="/tmp/privycs-migrations/migrations"
    if [ ! -d "$mdir" ]; then
        log_warn "Migrations directory missing in bundle - skipping migrations"
        rm -rf /tmp/privycs-migrations /tmp/privycs-migrations.tar.gz
        return 0
    fi

    # Probe the recorded version; if unset, record the baseline first.
    local verout vrc=0 ver
    verout="$(PGPASSWORD="$dbpass" "$MIGRATE_BIN" -path "$mdir" -database "$url" version 2>&1)" || vrc=$?
    if [ $vrc -ne 0 ]; then
        if ! echo "$verout" | grep -qiE "no migration"; then
            log_err "Could not read the migration version - schema NOT upgraded:"
            echo "$verout" | sed 's#://[^@]*@#://***@#g'
            rm -rf /tmp/privycs-migrations /tmp/privycs-migrations.tar.gz
            return 0
        fi
        log_info "No migration version recorded - registering baseline (force 0)"
        PGPASSWORD="$dbpass" "$MIGRATE_BIN" -path "$mdir" -database "$url" force 0 >/dev/null 2>&1 || true
    else
        log_info "Current migration version: $verout"
        ver="${verout%% *}"   # "<version>" or "<version> (dirty)"
        if [ "$ver" != "0" ] && ! ls "$mdir/${ver}_"*.up.sql >/dev/null 2>&1; then
            log_err "Recorded migration version $ver is not part of this release's migrations."
            log_err "The database predates the 2026-06-24 schema baseline and cannot be"
            log_err "upgraded automatically - the schema was NOT changed. Reinstall, or bring"
            log_err "the schema to the baseline by hand and record it with 'migrate force 0'."
            rm -rf /tmp/privycs-migrations /tmp/privycs-migrations.tar.gz
            return 0
        fi
    fi

    # Apply pending migrations. Treat "no change" as success.
    local out rc=0
    out="$(PGPASSWORD="$dbpass" "$MIGRATE_BIN" -path "$mdir" -database "$url" up 2>&1)" || rc=$?
    if echo "$out" | grep -qiE "no change"; then
        log_ok "Database already up to date (no change)"
    elif [ $rc -eq 0 ]; then
        log_ok "Database migrations applied"
        [ -n "$out" ] && echo "$out"
    else
        log_err "Database migration FAILED - schema may be out of date:"
        echo "$out" | sed 's#://[^@]*@#://***@#g'
        log_err "Resolve and re-run, or apply manually with scripts/migrate.sh up"
    fi

    rm -rf /tmp/privycs-migrations /tmp/privycs-migrations.tar.gz
    return 0
}

# check_db_reachable refuses to start the update while the database is down.
# Everything after it stops the services and swaps binaries; without a database
# the migrations cannot run and the new gateway cannot serve a login, so the box
# would be left half-updated. pg_isready asks the server itself, not systemd: on
# Debian postgresql.service is a wrapper that stays "active" even when the real
# cluster (postgresql@<ver>-main) failed to start. PGDG packages on RHEL keep it
# in /usr/pgsql-<ver>/bin, outside PATH; without any pg_isready a plain TCP
# connect to the port is the fallback.
check_db_reachable() {
    local cfg="$PRIVYCS_HOME/config/privycs.json" dbh dbp isready ok=false
    [ -f "$cfg" ] || return 0
    dbh=$(grep -o '"host":[[:space:]]*"[^"]*"' "$cfg" | head -1 | cut -d'"' -f4 || true)
    dbp=$(grep -o '"port":[[:space:]]*[0-9]*' "$cfg" | head -1 | grep -o '[0-9]*' || true)
    dbh="${dbh:-localhost}"; dbp="${dbp:-5432}"
    isready=$(command -v pg_isready 2>/dev/null \
        || ls -1 /usr/pgsql-*/bin/pg_isready /usr/lib/postgresql/*/bin/pg_isready 2>/dev/null | tail -1 \
        || true)
    if [ -n "$isready" ]; then
        "$isready" -q -h "$dbh" -p "$dbp" -t 10 && ok=true
    elif timeout 10 bash -c ">/dev/tcp/$dbh/$dbp" 2>/dev/null; then
        ok=true
    fi
    if [ "$ok" = true ]; then
        log_ok "Database reachable ($dbh:$dbp)"
        return 0
    fi
    log_err "Database not reachable at $dbh:$dbp - nothing was changed."
    log_err "Start PostgreSQL first (systemctl status 'postgresql*'), then re-run the update."
    exit 1
}

# check_disk_space refuses to start the update without room for the downloads
# (binaries for every platform, frontend and migrations: about 250 MB). On a
# full disk every download failed, then mktemp in the maintenance step ended
# the script with the services stopped.
UPDATE_MIN_FREE_MB=500
check_disk_space() {
    local d free short=false
    for d in "$PRIVYCS_HOME" /tmp; do
        [ -d "$d" ] || continue
        free=$(df -Pm "$d" 2>/dev/null | awk 'NR==2{print $4}' || true)
        [ -n "$free" ] || continue
        if [ "$free" -lt "$UPDATE_MIN_FREE_MB" ]; then
            log_err "Only ${free} MB free for $d (need ${UPDATE_MIN_FREE_MB} MB)."
            short=true
        fi
    done
    if [ "$short" = true ]; then
        log_err "Free some disk space (df -h; du -xh / --max-depth=3 | sort -h), then re-run the update. Nothing was changed."
        exit 1
    fi
    log_ok "Disk space sufficient (>= ${UPDATE_MIN_FREE_MB} MB free)"
}

# start_privycs_services prefers the installed systemd-aware wrapper and falls
# back to direct systemctl (older dev-tree paths are gone on a real /opt install).
start_privycs_services() {
    if [ -x "$PRIVYCS_HOME/scripts/privycs-start.sh" ]; then
        bash "$PRIVYCS_HOME/scripts/privycs-start.sh" 2>/dev/null || true
    else
        systemctl start privycs-gateway 2>/dev/null || true
        sleep 3
        systemctl start privycs-agent 2>/dev/null || true
        sleep 2
    fi
}

# restart_services_on_abort runs on every exit. set -e can end the script at any
# command after the services were stopped; without this trap they stayed down,
# and with them the web login. SERVICES_STOPPED is cleared once the regular
# start below has run.
SERVICES_STOPPED=false
restart_services_on_abort() {
    local rc=$?
    if [ "$SERVICES_STOPPED" = true ]; then
        SERVICES_STOPPED=false
        log_err "Update aborted (exit $rc) - starting the Privycs services again"
        start_privycs_services
        [ -z "${UNIT_BACKUP:-}" ] || confirm_gateway_unit
        log_err "Fix the cause above, then re-run the update."
    fi
}
trap restart_services_on_abort EXIT

# verify_checksum downloads .sha256 sidecar and verifies binary integrity.
# Usage: verify_checksum <binary_file> <download_url>
# Returns 0 on success (or if no checksum available), 1 on mismatch.
verify_checksum() {
    local file="$1"
    local url="$2"
    local sha_url="${url}.sha256"
    local expected_sha

    expected_sha=$(curl -fsSL $CURL_AUTH "$sha_url" 2>/dev/null | awk '{print $1}')
    if [ -z "$expected_sha" ]; then
        log_err "No checksum available for $(basename "$file") — refusing to install unverified binary"
        return 1
    fi

    local actual_sha
    actual_sha=$(sha256sum "$file" | awk '{print $1}')
    if [ "$actual_sha" = "$expected_sha" ]; then
        log_ok "Checksum verified: $(basename "$file")"
        return 0
    else
        log_err "Checksum MISMATCH for $(basename "$file")!"
        log_err "  Expected: $expected_sha"
        log_err "  Got:      $actual_sha"
        return 1
    fi
}

# --- Root check ---
if [ "$EUID" -ne 0 ]; then
    log_err "This script must be run as root (use sudo)"
    exit 1
fi

# --- Detect architecture ---
ARCH=$(uname -m)
case "$ARCH" in
    x86_64) ARCH_GO="amd64" ;;
    aarch64) ARCH_GO="arm64" ;;
    *) log_err "Unsupported architecture: $ARCH"; exit 1 ;;
esac

echo -e "${GREEN}"
echo "  ____       _                       "
echo " |  _ \ _ __(_)_   _  ___ ___       "
echo " | |_) | '__| \ \ / / / __/ __|      "
echo " |  __/| |  | |\ V / | (__\__ \      "
echo " |_|   |_|  |_| \_/   \___|___/      "
echo ""
echo " Update Script v${UPDATE_SCRIPT_VERSION}                "
echo -e "${NC}"

# --- Show current versions ---
log_step "Current Versions"

CURRENT_GW_VER=""
if [ -f "$PRIVYCS_HOME/bin/gateway" ]; then
    CURRENT_GW_VER=$("$PRIVYCS_HOME/bin/gateway" --version 2>/dev/null | grep -oP '[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+' | head -1 || echo "")
    CURRENT_GW_BUILD=$("$PRIVYCS_HOME/bin/gateway" --version 2>/dev/null | grep -oP 'Build:\s*\K[0-9]+' || echo "")
    log_info "Gateway: v${CURRENT_GW_VER:-unknown}${CURRENT_GW_BUILD:+ (Build #$CURRENT_GW_BUILD)}"
else
    log_warn "Gateway binary not found"
fi

CURRENT_AG_VER=""
if [ -f "$PRIVYCS_HOME/bin/agent" ]; then
    CURRENT_AG_VER=$(timeout 3 "$PRIVYCS_HOME/bin/agent" --version 2>/dev/null | grep -oP '[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+' | head -1 || echo "")
    CURRENT_AG_BUILD=$(timeout 3 "$PRIVYCS_HOME/bin/agent" --version 2>/dev/null | grep -oP 'Build:\s*\K[0-9]+' || echo "")
    log_info "Agent:   v${CURRENT_AG_VER:-unknown}${CURRENT_AG_BUILD:+ (Build #$CURRENT_AG_BUILD)}"
else
    log_warn "Agent binary not found"
fi

if command -v privycs-connect >/dev/null 2>&1; then
    CURRENT_PC=$("privycs-connect" --version 2>/dev/null | grep -oP '[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+' | head -1 || echo "unknown")
    log_info "Connect: v${CURRENT_PC}"
elif [ -f "$PRIVYCS_HOME/bin/privycs-connect" ]; then
    CURRENT_PC=$("$PRIVYCS_HOME/bin/privycs-connect" --version 2>/dev/null | grep -oP '[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+' | head -1 || echo "unknown")
    log_info "Connect: v${CURRENT_PC}"
fi

# --- Check available version ---
log_step "Available Version"

AVAILABLE_VERSION=$(curl -fsSL $CURL_AUTH "$DOWNLOAD_BASE/version.txt" 2>/dev/null || echo "")
if [ -n "$AVAILABLE_VERSION" ]; then
    log_info "Latest available: ${GREEN}v${AVAILABLE_VERSION}${NC}"
else
    log_warn "Could not determine available version (will download latest)"
fi

echo ""
if [ -n "$AVAILABLE_VERSION" ] && [ -n "$CURRENT_GW_VER" ]; then
    if [ "$CURRENT_GW_VER" = "$AVAILABLE_VERSION" ]; then
        log_ok "Already on latest version (v${CURRENT_GW_VER})"
        if [ "$FORCE" = true ]; then
            log_info "--force given: re-applying anyway."
        # Not "-e /dev/tty": the node exists even without a controlling
        # terminal (ssh without -t, CI, containers), and reading it then fails.
        elif { : </dev/tty; } 2>/dev/null; then
            echo ""
            read -p "Continue anyway? [y/N] " -n 1 -r </dev/tty
            echo ""
            if [[ ! $REPLY =~ ^[Yy]$ ]]; then
                log_info "Update cancelled."
                exit 0
            fi
        else
            # Self-heal the agent version reference even when binaries are current:
            # older installs never wrote these files, so the gateway's update-check
            # would keep flagging a false "agent update available". Cheap + idempotent.
            if [ -x "$PRIVYCS_HOME/bin/agent" ]; then
                av=$("$PRIVYCS_HOME/bin/agent" --version 2>/dev/null | awk '/^Version:/{print $2; exit}')
                ab=$("$PRIVYCS_HOME/bin/agent" --version 2>/dev/null | awk '/^Build:/{print $2; exit}')
                [ -n "$av" ] && printf '%s' "$av" > "$PRIVYCS_HOME/.version-agent"
                [ -n "$ab" ] && printf '%s' "$ab" > "$PRIVYCS_HOME/.build-number-agent"
            fi
            log_info "Already up to date; nothing to do. Re-run with --force to re-apply."
            exit 0
        fi
    else
        log_info "Updating: v${CURRENT_GW_VER} -> v${AVAILABLE_VERSION}"
    fi
fi

# --- Database must be up before anything is changed ---
log_step "Checking Database and Disk Space"
check_db_reachable
check_disk_space

# --- Stop services ---
log_step "Stopping Privycs Services"
SERVICES_STOPPED=true

# Use privycs-stop.sh if available
if [ -f "$PRIVYCS_HOME/../privycs-stop.sh" ]; then
    bash "$PRIVYCS_HOME/../privycs-stop.sh" 2>/dev/null || true
else
    systemctl stop privycs-gateway 2>/dev/null || true
    systemctl stop privycs-agent 2>/dev/null || true
    systemctl stop privycs 2>/dev/null || true
    pkill -f "bin/gateway" 2>/dev/null || true
    pkill -f "bin/agent" 2>/dev/null || true
    sleep 2
fi
log_ok "Services stopped"

# --- Download binaries ---
log_step "Downloading Latest Binaries"

cd "$PRIVYCS_HOME/bin"

# Gateway
log_info "Downloading gateway..."
GW_URL="$DOWNLOAD_BASE/privycs-gateway-linux-$ARCH_GO"
if curl -fsSL $CURL_AUTH -o gateway.new "$GW_URL" 2>/dev/null; then
    NEW_SIZE=$(stat -c%s gateway.new 2>/dev/null || stat -f%z gateway.new 2>/dev/null)
    if [ "$NEW_SIZE" -gt 1000000 ]; then
        if verify_checksum gateway.new "$GW_URL"; then
            mv gateway.new gateway
            chmod +x gateway
            log_ok "Gateway updated ($(numfmt --to=iec $NEW_SIZE 2>/dev/null || echo "${NEW_SIZE} bytes"))"
        else
            rm -f gateway.new
            log_err "Gateway checksum verification failed - keeping old binary"
        fi
    else
        rm -f gateway.new
        log_err "Gateway download too small ($NEW_SIZE bytes) - keeping old binary"
    fi
else
    rm -f gateway.new
    log_err "Gateway download failed"
fi

# Agent
log_info "Downloading agent..."
AG_URL="$DOWNLOAD_BASE/privycs-agent-linux-$ARCH_GO"
if curl -fsSL $CURL_AUTH -o agent.new "$AG_URL" 2>/dev/null; then
    NEW_SIZE=$(stat -c%s agent.new 2>/dev/null || stat -f%z agent.new 2>/dev/null)
    if [ "$NEW_SIZE" -gt 1000000 ]; then
        if verify_checksum agent.new "$AG_URL"; then
            mv agent.new agent
            chmod +x agent
            log_ok "Agent updated ($(numfmt --to=iec $NEW_SIZE 2>/dev/null || echo "${NEW_SIZE} bytes"))"
            # Refresh the agent version reference the gateway's self-update check
            # reads ($PRIVYCS_HOME/.version-agent + .build-number-agent). Without
            # this, a freshly updated agent is compared against the gateway's
            # (separate) build number and falsely shown as "update available".
            av=$("$PRIVYCS_HOME/bin/agent" --version 2>/dev/null | awk '/^Version:/{print $2; exit}')
            ab=$("$PRIVYCS_HOME/bin/agent" --version 2>/dev/null | awk '/^Build:/{print $2; exit}')
            [ -n "$av" ] && printf '%s' "$av" > "$PRIVYCS_HOME/.version-agent"
            [ -n "$ab" ] && printf '%s' "$ab" > "$PRIVYCS_HOME/.build-number-agent"
        else
            rm -f agent.new
            log_err "Agent checksum verification failed - keeping old binary"
        fi
    else
        rm -f agent.new
        log_err "Agent download too small ($NEW_SIZE bytes) - keeping old binary"
    fi
else
    rm -f agent.new
    log_err "Agent download failed"
fi

# Agent binaries for remote sites of every architecture.
install_agent_downloads

# privycs-connect for remote devices of every platform.
if [ "$SKIP_CONNECT" = false ]; then
    install_connect_downloads
fi

# License terms -- refreshed on every update so a change to the terms reaches
# existing installations, not only new ones.
install_license_files

# Privycs Connect
if [ "$SKIP_CONNECT" = false ]; then
    log_info "Downloading privycs-connect..."
    CONNECT_PATH=$(command -v privycs-connect 2>/dev/null || echo "/usr/local/bin/privycs-connect")
    PC_URL="$DOWNLOAD_BASE/privycs-connect-linux-$ARCH_GO"
    if curl -fsSL $CURL_AUTH -o connect.new "$PC_URL" 2>/dev/null; then
        NEW_SIZE=$(stat -c%s connect.new 2>/dev/null || stat -f%z connect.new 2>/dev/null)
        if [ "$NEW_SIZE" -gt 500000 ]; then
            if verify_checksum connect.new "$PC_URL"; then
                mv connect.new "$CONNECT_PATH"
                chmod +x "$CONNECT_PATH"
                log_ok "Connect client updated ($(numfmt --to=iec $NEW_SIZE 2>/dev/null || echo "${NEW_SIZE} bytes"))"
            else
                rm -f connect.new
                log_warn "Connect checksum verification failed - keeping old binary"
            fi
        else
            rm -f connect.new
            log_warn "Connect download too small - keeping old binary"
        fi
    else
        rm -f connect.new
        log_warn "Connect client download failed (may not be installed)"
    fi
fi

# Frontend
if [ "$SKIP_FRONTEND" = false ]; then
    log_info "Downloading frontend..."
    if curl -fsSL $CURL_AUTH -o /tmp/frontend-latest.tar.gz "$DOWNLOAD_BASE/frontend-latest.tar.gz" 2>/dev/null; then
        ARCHIVE_SIZE=$(stat -c%s /tmp/frontend-latest.tar.gz 2>/dev/null || stat -f%z /tmp/frontend-latest.tar.gz 2>/dev/null)
        if [ "$ARCHIVE_SIZE" -gt 100000 ]; then
            # Preserve server-specific config files before overwriting
            if [ -d "$FRONTEND_DIR/config" ]; then
                cp -r "$FRONTEND_DIR/config" /tmp/privycs-frontend-config-backup
            fi
            rm -rf "$FRONTEND_DIR"/*
            tar xzf /tmp/frontend-latest.tar.gz -C "$FRONTEND_DIR"
            # Restore server-specific config
            if [ -d /tmp/privycs-frontend-config-backup ]; then
                mkdir -p "$FRONTEND_DIR/config"
                cp -f /tmp/privycs-frontend-config-backup/* "$FRONTEND_DIR/config/" 2>/dev/null || true
                rm -rf /tmp/privycs-frontend-config-backup
            fi
            chown -R www-data:www-data "$FRONTEND_DIR" 2>/dev/null || chown -R nginx:nginx "$FRONTEND_DIR" 2>/dev/null || true
            rm -f /tmp/frontend-latest.tar.gz
            log_ok "Frontend updated ($(numfmt --to=iec $ARCHIVE_SIZE 2>/dev/null || echo "${ARCHIVE_SIZE} bytes"))"
        else
            rm -f /tmp/frontend-latest.tar.gz
            log_warn "Frontend archive too small - keeping old version"
        fi
    else
        log_warn "Frontend download failed - keeping old version"
    fi
fi

# --- Database migrations ---
log_step "Checking Database Migrations"

# Apply real incremental schema migrations via golang-migrate (set -e safe:
# the function handles its own errors and always returns 0).
run_db_migrations
log_ok "Migration check complete"

# --- Ensure dependencies ---
if ! which resolvconf >/dev/null 2>&1; then
    log_info "Installing resolvconf (required by wg-quick for DNS)..."
    apt-get install -y -qq openresolv 2>/dev/null || yum install -y -q openresolv 2>/dev/null || true
fi

# --- System maintenance: bring existing boxes up to the current standard ---
log_step "System Maintenance"

# --- RAM-relative PostgreSQL tuning -------------------------------------------
# Writes a conf.d drop-in sized from detected RAM. MIRRORED VERBATIM in
# install.sh -- keep both copies identical. Sized for a lean, co-hosted VM
# (gateway/agent/postgres/crowdsec/suricata share the box): shared_buffers is
# capped at 2GB so a downsized 4-8GB VM still starts cleanly. PostgreSQL is only
# restarted when the computed values actually change.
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
configure_postgres_tuning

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
configure_postgres_logrotate

# Pin python3-cloudflare to 2.19.* if the apt-shipped 2.20.0 tripwire is active.
# 2.20 force-shows a PendingDeprecationWarning on every API call (no PYTHONWARNINGS
# can suppress it); 2.19 is API-identical and quiet. pip installs into /usr/local
# which shadows the apt copy, so certbot renewals stop printing the banner.
if python3 -c "import CloudFlare,sys; sys.exit(0 if CloudFlare.__version__>='2.20.0' else 1)" 2>/dev/null; then
    log_info "Pinning python3-cloudflare to 2.19 (silences certbot 2.20 warning)..."
    if command -v pip3 >/dev/null 2>&1 \
        || apt-get install -y -qq python3-pip 2>/dev/null \
        || dnf install -y -q python3-pip 2>/dev/null \
        || yum install -y -q python3-pip 2>/dev/null; then
        pip3 install --break-system-packages --quiet 'cloudflare>=2.19,<2.20' 2>/dev/null \
            || pip3 install --quiet 'cloudflare>=2.19,<2.20' 2>/dev/null || true
    fi
fi

# Install/refresh the systemd-aware service-control wrappers under
# $PRIVYCS_HOME/scripts (older installs predate them; the dev-tree scripts they
# used kill PIDs and fight systemd). Same content install.sh now writes.
mkdir -p "$PRIVYCS_HOME/scripts"
PRIVYCS_SVC="privycs-gateway privycs-agent"
cat > "$PRIVYCS_HOME/scripts/privycs-start.sh" <<START
#!/bin/bash
exec systemctl start $PRIVYCS_SVC
START
cat > "$PRIVYCS_HOME/scripts/privycs-stop.sh" <<STOP
#!/bin/bash
exec systemctl stop $PRIVYCS_SVC
STOP
cat > "$PRIVYCS_HOME/scripts/privycs-restart.sh" <<RESTART
#!/bin/bash
systemctl restart privycs-gateway && systemctl restart privycs-agent
RESTART
chmod +x "$PRIVYCS_HOME/scripts/"privycs-*.sh 2>/dev/null || true
for s in start stop restart; do
    ln -sf "$PRIVYCS_HOME/scripts/privycs-$s.sh" "/usr/local/bin/privycs-$s" 2>/dev/null || true
done

# Re-assert the RHEL-family SELinux/firewalld accommodations install.sh sets, so
# an older box (or one whose policy was reset) keeps the nginx->gateway proxy and
# open web/VPN ports. No-ops on Debian/Ubuntu; all non-fatal.
if command -v getenforce >/dev/null 2>&1 && [ "$(getenforce 2>/dev/null)" = "Enforcing" ]; then
    setsebool -P httpd_can_network_connect 1 2>/dev/null || true
fi
if command -v firewall-cmd >/dev/null 2>&1 && systemctl is-active --quiet firewalld 2>/dev/null; then
    for fwarg in --add-service=http --add-service=https --add-port=51820/udp --add-port=1194/udp --add-port=500/udp --add-port=4500/udp; do
        firewall-cmd --permanent $fwarg >/dev/null 2>&1 || true
    done
    firewall-cmd --reload >/dev/null 2>&1 || true
fi

# dnsmasq base config. MIRRORED from install.sh (write_dnsmasq_base_config) --
# keep both copies identical apart from the restart. Hosts installed with
# install.sh up to 1.2.1 never got this file: on Debian the first dnsmasq
# restart left the whole host without name resolution, on Ubuntu dnsmasq could
# not start next to the systemd-resolved stub. A file that already names an
# upstream is kept untouched.
write_dnsmasq_base_config() {
    local f=/etc/dnsmasq.d/00-privycs-base.conf ns servers=""
    command -v dnsmasq >/dev/null 2>&1 || return 0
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
    systemctl restart dnsmasq 2>/dev/null || true
    log_ok "dnsmasq base config written (upstreams:$servers)"
}
write_dnsmasq_base_config

# `http2 on;` exists only since nginx 1.25.1. install.sh wrote it unconditionally
# up to 1.2.1, so on Debian 12, Ubuntu 22.04/24.04 and RHEL 9 nginx rejected the
# whole site and never started. Rewrite it to the listen-parameter form those
# versions understand and bring nginx up. Idempotent and non-fatal.
# The gateway wrote it to the internal domains up to 0.9.6.120: nginx kept
# running until its next restart and then did not start any more.
ensure_nginx_http2_compat() {
    local changed=0 site ver
    command -v nginx >/dev/null 2>&1 || return 0
    ver=$(nginx -v 2>&1 | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)
    [ -n "$ver" ] || return 0
    [ "$(printf '%s\n' 1.25.1 "$ver" | sort -V | head -1)" = "1.25.1" ] && return 0
    for site in /etc/nginx/sites-available/privycs.conf /etc/nginx/conf.d/privycs.conf /etc/nginx/sites-enabled/privycs.com \
                /etc/nginx/sites-available/privycs-internal-domains; do
        [ -f "$site" ] || continue
        grep -qE '^[[:space:]]*http2 on;' "$site" || continue
        sed -i -e '/^[[:space:]]*http2 on;/d' \
               -e 's/^\([[:space:]]*listen .*443 ssl\);/\1 http2;/' "$site"
        changed=1
    done
    [ "$changed" = 1 ] || return 0
    if nginx -t >/dev/null 2>&1; then
        systemctl enable nginx >/dev/null 2>&1 || true
        systemctl reload-or-restart nginx 2>/dev/null || true
        log_ok "nginx $ver: 'http2 on' replaced by the listen parameter -- nginx running again"
    else
        log_warn "nginx $ver: rewrote 'http2 on', but nginx -t still fails -- check: nginx -t"
    fi
}
ensure_nginx_http2_compat

# CrowdSec firewall bouncer without API key. MIRRORED from install.sh
# (ensure_crowdsec_bouncer_key). install.sh installed crowdsec and the bouncer
# in one transaction; the bouncer was configured first, could not register,
# kept the <API_KEY> placeholder and never ran -- CrowdSec detected attacks but
# blocked nothing. Only acts when the placeholder is still there; the key is
# written to the config only, never printed.
ensure_crowdsec_bouncer_key() {
    local cfg=/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml key
    [ -f "$cfg" ] && command -v cscli >/dev/null 2>&1 || return 0
    grep -qE '^api_key:[[:space:]]*(<API_KEY>|\$\{?API_KEY\}?)?[[:space:]]*$' "$cfg" || return 0
    key=$(cscli bouncers add "crowdsec-firewall-bouncer-$(date +%s)" -o raw 2>/dev/null | tail -1) || key=""
    if [ -z "$key" ] || ! [[ "$key" =~ ^[A-Za-z0-9+/=_-]+$ ]]; then
        log_warn "CrowdSec firewall bouncer has no API key and could not be registered -- bans are not enforced"
        return 0
    fi
    sed -i "s|^api_key:.*|api_key: ${key}|" "$cfg"
    systemctl enable crowdsec-firewall-bouncer >/dev/null 2>&1 || true
    if systemctl restart crowdsec-firewall-bouncer 2>/dev/null; then
        log_ok "CrowdSec firewall bouncer registered and running -- bans are enforced again"
    else
        log_warn "CrowdSec firewall bouncer registered but did not start -- check: journalctl -u crowdsec-firewall-bouncer"
    fi
}
ensure_crowdsec_bouncer_key

# Ensure nginx routes the privycs-connect install/update scripts to the gateway.
# Fresh installs get this from install.sh; this keeps EXISTING boxes working after
# an upgrade -- older configs had only the /install.sh route (now renamed) or none.
# Idempotent and non-fatal.
ensure_connect_nginx_route() {
    local changed=0 site
    for site in /etc/nginx/sites-available/privycs.conf /etc/nginx/conf.d/privycs.conf /etc/nginx/sites-enabled/privycs.com; do
        [ -f "$site" ] || continue
        grep -qE 'location ~ \^/\(install\|update\)-connect' "$site" && continue
        if grep -qE 'location = /install\.sh' "$site"; then
            # rename the legacy exact /install.sh block to the regex covering both
            sed -i 's#location = /install\.sh {#location ~ ^/(install|update)-connect\\.sh$ {#' "$site"
            changed=1
        elif grep -qE 'location +/downloads/' "$site"; then
            # no connect-script route at all: inject one before the /downloads/ block
            awk '/location +\/downloads\/ \{/ && !ins {
                    print "    location ~ ^/(install|update)-connect\\.sh$ {";
                    print "        proxy_pass http://127.0.0.1:8090;";
                    print "        proxy_http_version 1.1;";
                    print "        proxy_set_header Host $host;";
                    print "        proxy_set_header X-Real-IP $remote_addr;";
                    print "        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;";
                    print "        proxy_set_header X-Forwarded-Proto $scheme;";
                    print "    }"; print "";
                    ins=1
                 } { print }' "$site" > "$site.tmp" && mv "$site.tmp" "$site"
            changed=1
        fi
    done
    if [ "$changed" = 1 ] && command -v nginx >/dev/null 2>&1; then
        if nginx -t >/dev/null 2>&1; then
            systemctl reload nginx 2>/dev/null || true
            log_ok "nginx: privycs-connect install/update routes ensured"
        fi
    fi
}
ensure_connect_nginx_route

# Give the /api/ location a read timeout above the gateway's longest wait for
# a site. nginx's default is 60 s: every request that waited longer (certificate
# generation, overlay activation, a slow site) ended in nginx's HTML "502 Bad
# Gateway" before the gateway could answer. Fresh installs get this from
# install.sh. Only adds the lines when the /api/ block has no read timeout of
# its own; restores the file if nginx rejects the result. Idempotent, non-fatal.
ensure_api_nginx_timeout() {
    local changed=0 site
    for site in /etc/nginx/sites-available/privycs.conf /etc/nginx/conf.d/privycs.conf /etc/nginx/sites-enabled/privycs.com; do
        [ -f "$site" ] || continue
        awk '
            /^[[:space:]]*location \/api\/ \{/ { inb=1; buf=$0 "\n"; has=0; next }
            inb {
                buf = buf $0 "\n"
                if ($0 ~ /proxy_read_timeout/) has=1
                if ($0 ~ /^    \}/) {
                    if (!has) sub(/\n/, "\n        proxy_read_timeout 330s;\n        proxy_send_timeout 330s;\n", buf)
                    printf "%s", buf; inb=0
                }
                next
            }
            { print }
            END { if (inb) printf "%s", buf }
        ' "$site" > "$site.tmp" || { rm -f "$site.tmp"; continue; }
        if cmp -s "$site" "$site.tmp"; then
            rm -f "$site.tmp"
            continue
        fi
        cp -p "$site" "$site.bak-api-timeout"
        mv "$site.tmp" "$site"
        changed=1
    done
    [ "$changed" = 1 ] || return 0
    command -v nginx >/dev/null 2>&1 || return 0
    if nginx -t >/dev/null 2>&1; then
        systemctl reload nginx 2>/dev/null || true
        log_ok "nginx: /api/ read timeout set to 330 s"
    else
        for site in /etc/nginx/sites-available/privycs.conf /etc/nginx/conf.d/privycs.conf /etc/nginx/sites-enabled/privycs.com; do
            [ -f "$site.bak-api-timeout" ] && mv -f "$site.bak-api-timeout" "$site"
        done
        log_warn "nginx: rejected the /api/ read timeout; left the configuration as it was"
    fi
}
ensure_api_nginx_timeout

# Let a database backup through to the gateway. nginx accepts 1 MB by default,
# so the restore from an uploaded file failed for every real backup. Fresh
# installs get the block from install.sh. Restores the file if nginx rejects the
# result. Idempotent and non-fatal.
ensure_restore_upload_nginx() {
    local changed=0 site
    local sites="/etc/nginx/sites-available/privycs.conf /etc/nginx/conf.d/privycs.conf /etc/nginx/sites-enabled/privycs.com"
    for site in $sites; do
        [ -f "$site" ] || continue
        grep -qF 'location = /api/v1/backup/restore' "$site" && continue
        grep -qE '^[[:space:]]*location /api/ \{' "$site" || continue
        awk '/^[[:space:]]*location \/api\/ \{/ {
                print "    # A database backup is larger than any other request. Not buffered: the";
                print "    # gateway checks the login before it accepts the file.";
                print "    location = /api/v1/backup/restore {";
                print "        client_max_body_size 0;";
                print "        proxy_request_buffering off;";
                print "        proxy_pass http://127.0.0.1:8090;";
                print "        proxy_http_version 1.1;";
                print "        proxy_set_header Host $host;";
                print "        proxy_set_header X-Real-IP $remote_addr;";
                print "        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;";
                print "        proxy_set_header X-Forwarded-Proto $scheme;";
                print "        proxy_read_timeout 7200s;";
                print "        proxy_send_timeout 7200s;";
                print "    }";
                print "";
             } { print }' "$site" > "$site.tmp" || { rm -f "$site.tmp"; continue; }
        cp -p "$site" "$site.bak-restore-upload"
        cat "$site.tmp" > "$site"
        rm -f "$site.tmp"
        changed=1
    done
    [ "$changed" = 1 ] || return 0
    command -v nginx >/dev/null 2>&1 || return 0
    if nginx -t >/dev/null 2>&1; then
        systemctl reload nginx 2>/dev/null || true
        log_ok "nginx: uploads of database backups allowed"
    else
        for site in $sites; do
            [ -f "$site.bak-restore-upload" ] && cat "$site.bak-restore-upload" > "$site"
        done
        log_warn "nginx: rejected the route for backup uploads; left the configuration as it was"
    fi
    for site in $sites; do rm -f "$site.bak-restore-upload"; done
}
ensure_restore_upload_nginx

# Ensure nginx routes /LICENSE and /NOTICE to the gateway. Without this block the
# "location /" try_files fallback answers with the SPA's index.html, so every
# installer would happily save an HTML page as the licence text -- a silent
# failure, not a visible one. Fresh installs get it from install.sh; this
# backfills existing boxes. Idempotent and non-fatal.
ensure_legal_nginx_route() {
    local changed=0 site
    for site in /etc/nginx/sites-available/privycs.conf /etc/nginx/conf.d/privycs.conf /etc/nginx/sites-enabled/privycs.com; do
        [ -f "$site" ] || continue
        grep -qE 'location ~ \^/\(LICENSE\|NOTICE\)' "$site" && continue
        grep -qE 'location +/downloads/' "$site" || continue
        awk '/location +\/downloads\/ \{/ && !ins {
                print "    location ~ ^/(LICENSE|NOTICE)$ {";
                print "        proxy_pass http://127.0.0.1:8090;";
                print "        proxy_http_version 1.1;";
                print "        proxy_set_header Host $host;";
                print "        proxy_set_header X-Real-IP $remote_addr;";
                print "        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;";
                print "        proxy_set_header X-Forwarded-Proto $scheme;";
                print "    }"; print "";
                ins=1
             } { print }' "$site" > "$site.tmp" && mv "$site.tmp" "$site"
        changed=1
    done
    if [ "$changed" = 1 ] && command -v nginx >/dev/null 2>&1; then
        if nginx -t >/dev/null 2>&1; then
            systemctl reload nginx 2>/dev/null || true
            log_ok "nginx: /LICENSE and /NOTICE routes ensured"
        fi
    fi
}
ensure_legal_nginx_route

# Repair certificate auto-renewal.
#
# certbot stores the --dns-cloudflare-credentials path it was given into
# /etc/letsencrypt/renewal/<lineage>.conf and re-reads that exact path months
# later. Releases before 0.9.5.85 handed it paths that do not survive: an
# os.CreateTemp file deleted by its own defer (the IKE certificates), or a
# directory derived from wherever the gateway binary happened to run from. Every
# certificate was therefore issued successfully and could never renew -- silently,
# because only the daily timer notices, and nobody reads it.
#
# Consolidate onto /etc/privycs/cloudflare.ini: the gateway runs as the privycs
# user and must be able to rewrite this file when the API token is rotated, which
# it cannot do under root-owned /etc/letsencrypt. Idempotent and non-fatal.
ensure_cloudflare_credentials_path() {
    local target="$PRIVYCS_CONFIG/cloudflare.ini" moved=0 fixed=0 f p

    # Carry over the credentials from the pre-0.9.5.85 location if needed.
    if [ ! -s "$target" ] && [ -s /etc/letsencrypt/cloudflare.ini ]; then
        mkdir -p "$PRIVYCS_CONFIG"
        cp -f /etc/letsencrypt/cloudflare.ini "$target"
        chmod 0600 "$target"
        chown privycs:privycs "$target" 2>/dev/null || true
        moved=1
    fi

    for f in /etc/letsencrypt/renewal/*.conf; do
        [ -f "$f" ] || continue
        p=$(grep -hoE '^dns_cloudflare_credentials[[:space:]]*=[[:space:]]*\S+' "$f" 2>/dev/null | awk '{print $3}')
        [ -n "$p" ] || continue
        [ "$p" = "$target" ] && continue
        sed -i "s|^\(dns_cloudflare_credentials[[:space:]]*=[[:space:]]*\).*|\1$target|" "$f"
        fixed=$((fixed + 1))
    done

    [ "$moved" -eq 1 ] && log_ok "Cloudflare credentials moved to $target"
    if [ "$fixed" -gt 0 ]; then
        log_ok "Certificate auto-renewal repaired: $fixed renewal config(s) repointed to $target"
        if [ ! -s "$target" ]; then
            log_warn "No credentials at $target yet -- renewal stays broken until the"
            log_warn "Cloudflare API token is saved once under Settings -> SSL."
        fi
    fi
}
ensure_cloudflare_credentials_path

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
ensure_certificate_renewal

# Retire IKE certificate lineages that no interface asks for any more.
#
# The gateway derives the lineage as lower(public_cert_domain) || '-ike-rsa'.
# Before that lowercasing existed, and under an earlier naming scheme, other
# names were produced -- "ipsMobile1.zerotrust...", "notrust-ike-rsa". Those
# lineages stayed behind and still renew.
#
# They are not merely clutter. Every lineage for the same host writes its TXT
# record to the SAME _acme-challenge.<domain> name, so two lineages renewing in
# one certbot pass overwrite each other's record and one of them fails -- a
# different one each run, which reads like flakiness and is a collision.
#
# The renewal config is MOVED, never deleted, and the certificate and key under
# live/ and archive/ are left completely alone: if something turns out to depend
# on one, moving the file back restores it. Only lineages ending in -ike-rsa are
# considered, so the nginx wildcard certificates are never touched.
retire_orphan_ike_lineages() {
    local db_pw wanted f name disabled=0
    command -v psql >/dev/null 2>&1 || return 0
    [ -d /etc/letsencrypt/renewal ] || return 0

    db_pw=$(python3 -c "import json;print(json.load(open('$PRIVYCS_CONFIG/privycs.json'))['database']['password'])" 2>/dev/null) || return 0
    [ -n "$db_pw" ] || return 0

    # The lineages the product actually provisions, straight from the source of truth.
    wanted=$(PGPASSWORD="$db_pw" psql -h localhost -U privycs -d privycs -tA -c \
        "SELECT lower(btrim(public_cert_domain)) || '-ike-rsa' FROM ipsec_interfaces
         WHERE public_cert_domain IS NOT NULL AND btrim(public_cert_domain) <> '';" 2>/dev/null) || return 0
    # An empty result means the query failed or IPSec is unused -- do nothing
    # rather than retire every lineage on a false negative.
    [ -n "$wanted" ] || return 0

    mkdir -p /etc/letsencrypt/renewal-disabled
    for f in /etc/letsencrypt/renewal/*-ike-rsa.conf; do
        [ -f "$f" ] || continue
        name=$(basename "$f" .conf)
        printf '%s\n' "$wanted" | grep -qxF "$name" && continue
        mv "$f" /etc/letsencrypt/renewal-disabled/ 2>/dev/null || continue
        log_info "Retired unused certificate lineage $name (certificate kept, renewal stopped)"
        disabled=$((disabled + 1))
    done

    [ "$disabled" -gt 0 ] && log_ok "Retired $disabled orphaned IKE lineage(s); their certificates remain under /etc/letsencrypt/live"
    return 0
}
retire_orphan_ike_lineages

# Wildcard certificates need a longer DNS propagation wait than certbot's
# 10-second default: "domain" and "*.domain" both write a TXT record to the same
# _acme-challenge name and Let's Encrypt has to see both. With the default they
# fail as "Incorrect TXT record found", which looks like a credentials problem
# and is not. Measured 2026-08-04: three wildcard lineages failed at 10 seconds
# and all passed at 60.
ensure_wildcard_propagation_seconds() {
    local f fixed=0
    for f in /etc/letsencrypt/renewal/*.conf; do
        [ -f "$f" ] || continue
        case "$(basename "$f")" in *-ike-rsa.conf) continue ;; esac
        grep -q '^dns_cloudflare_credentials' "$f" 2>/dev/null || continue
        if grep -q '^dns_cloudflare_propagation_seconds' "$f"; then
            grep -qE '^dns_cloudflare_propagation_seconds[[:space:]]*=[[:space:]]*([6-9][0-9]|[1-9][0-9]{2,})' "$f" && continue
            sed -i 's|^\(dns_cloudflare_propagation_seconds[[:space:]]*=[[:space:]]*\).*|\160|' "$f"
        else
            sed -i '/^dns_cloudflare_credentials/a dns_cloudflare_propagation_seconds = 60' "$f"
        fi
        fixed=$((fixed + 1))
    done
    [ "$fixed" -gt 0 ] && log_ok "Wildcard DNS propagation wait raised to 60s in $fixed renewal config(s)"
    return 0
}
ensure_wildcard_propagation_seconds

# Ensure nginx serves the branded 404 page from the gateway. Fresh installs get
# this from install.sh; this backfills EXISTING boxes so the customisable 404
# (rendered live from system_config, editable under /settings/branding) works
# after an upgrade. The named location uses the variable form of proxy_pass --
# nginx forbids a URI part in a literal proxy_pass inside a named location.
# Idempotent and non-fatal.
ensure_error_page_nginx_route() {
    local changed=0 site
    for site in /etc/nginx/sites-available/privycs.conf /etc/nginx/conf.d/privycs.conf /etc/nginx/sites-enabled/privycs.com; do
        [ -f "$site" ] || continue
        grep -qE '@gw_error_page' "$site" && continue
        grep -qE 'location +/downloads/' "$site" || continue
        # inject the error_page directive + its named location before /downloads/
        awk '/location +\/downloads\/ \{/ && !ins {
                print "    error_page 404 = @gw_error_page;";
                print "    location @gw_error_page {";
                print "        internal;";
                print "        set $gw_404 http://127.0.0.1:8090/internal/error/404;";
                print "        proxy_pass $gw_404;";
                print "        proxy_set_header Host $host;";
                print "    }"; print "";
                ins=1
             } { print }' "$site" > "$site.tmp" && mv "$site.tmp" "$site"
        changed=1
    done
    if [ "$changed" = 1 ] && command -v nginx >/dev/null 2>&1; then
        if nginx -t >/dev/null 2>&1; then
            systemctl reload nginx 2>/dev/null || true
            log_ok "nginx: branded 404 error_page route ensured"
        fi
    fi
}
ensure_error_page_nginx_route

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
    # Debian and Ubuntu enable it on installation: disabled there is a choice.
    if [ ! -e "$mark" ] && command -v dnf >/dev/null 2>&1 \
       && ! systemctl is-enabled --quiet suricata 2>/dev/null; then
        if systemctl enable suricata >/dev/null 2>&1; then
            changed=1
            log_ok "Suricata starts at boot"
        else
            log_warn "Suricata could not be enabled -- run: systemctl enable suricata"
        fi
    fi
    touch "$mark"
    # Loading the rules takes up to a minute; do not wait for it.
    if [ "$changed" = 1 ] && systemctl is-enabled --quiet suricata 2>/dev/null; then
        systemctl restart --no-block suricata 2>/dev/null || true
    fi
}
ensure_suricata_service

# /metrics is for a Prometheus on this host; anyone else needs an API key. The
# gateway tells the two apart by the forwarding headers, which the block of
# installations up to 0.9.6.162 did not send. Restores the files if nginx rejects
# the result. Idempotent and non-fatal.
ensure_metrics_nginx_headers() {
    local site real keep changed=""
    keep=$(mktemp -d)   # not next to the files: nginx would load a copy there
    for site in /etc/nginx/sites-available/privycs.conf /etc/nginx/sites-enabled/* /etc/nginx/conf.d/*.conf; do
        [ -f "$site" ] || continue
        real=$(readlink -f "$site")
        awk '
            function flush_block(   add, p) {
                if (buf ~ /proxy_pass[[:space:]]+https?:\/\/(127\.0\.0\.1|localhost|\[::1\])/) {
                    if (buf !~ /proxy_set_header[[:space:]]+Host/) add = add "        proxy_set_header Host $host;\n"
                    if (buf !~ /proxy_set_header[[:space:]]+X-Real-IP/) add = add "        proxy_set_header X-Real-IP $remote_addr;\n"
                    if (buf !~ /proxy_set_header[[:space:]]+X-Forwarded-For/) add = add "        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;\n"
                    if (buf !~ /proxy_set_header[[:space:]]+X-Forwarded-Proto/) add = add "        proxy_set_header X-Forwarded-Proto $scheme;\n"
                    if (add != "") {
                        p = length(buf)
                        while (p > 0 && substr(buf, p, 1) != "}") p--
                        head = substr(buf, 1, p - 1); tail = substr(buf, p)
                        sub(/[ \t]+$/, "", head)
                        if (head !~ /\n$/) head = head "\n"
                        buf = head add "    " tail
                    }
                }
                printf "%s", buf; buf = ""; inb = 0
            }
            !inb && /^[[:space:]]*location[[:space:]]+((=|\^~)[[:space:]]+)?\/metrics\/?[[:space:]]*\{/ { inb = 1; depth = 0 }
            inb {
                buf = buf $0 "\n"
                line = $0; sub(/#.*/, "", line)
                depth += gsub(/\{/, "", line) - gsub(/\}/, "", line)
                if (depth <= 0) flush_block()
                next
            }
            { print }
            END { if (inb) printf "%s", buf }
        ' "$real" > "$keep/new" || continue
        if ! cmp -s "$real" "$keep/new"; then
            cp -p "$real" "$keep/$(printf '%s' "$real" | tr '/' '|')"
            cat "$keep/new" > "$real"
            changed="$changed $real"
        fi
    done
    if [ -z "$changed" ]; then
        rm -rf "$keep"
        return 0
    fi
    if ! command -v nginx >/dev/null 2>&1 || nginx -t >/dev/null 2>&1; then
        systemctl reload nginx 2>/dev/null || true
        log_ok "nginx: /metrics asks for an API key from outside"
    else
        for real in $changed; do cat "$keep/$(printf '%s' "$real" | tr '/' '|')" > "$real"; done
        log_warn "nginx: rejected the change for /metrics; left the configuration as it was."
        log_warn "  /metrics stays readable from outside. Add to its location block:"
        log_warn '  proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;'
    fi
    rm -rf "$keep"
}
ensure_metrics_nginx_headers

# The hourly log rotation is a script in /etc/cron.hourly. Slim systems have no
# cron, so it could neither be written nor run. Idempotent and non-fatal.
ensure_hourly_cron() {
    [ -d /etc/cron.hourly ] && return 0
    if command -v apt-get >/dev/null 2>&1; then
        DEBIAN_FRONTEND=noninteractive apt-get install -y -qq cron >/dev/null 2>&1 || true
        systemctl enable --now cron >/dev/null 2>&1 || true
    else
        dnf install -y -q cronie >/dev/null 2>&1 || true
        systemctl enable --now crond >/dev/null 2>&1 || true
    fi
    if [ -d /etc/cron.hourly ]; then
        log_ok "cron installed -- logs that grow too large are rotated within the hour"
    else
        log_warn "cron could not be installed -- logs are rotated once a day only"
    fi
}
ensure_hourly_cron

# A systemd unit is readable by every user of the server, and installations up to
# 0.9.6.162 had DATABASE_URL with the database password in the gateway's. The
# password belongs in secrets.env (0600), which the unit loads and which wins
# over DATABASE_URL anyway. Runs while the services are stopped; the files as
# they were stay in UNIT_BACKUP until confirm_gateway_unit has seen the gateway
# work without the password in its unit. Idempotent and non-fatal.
UNIT_BACKUP=""
UNIT_PASSWORD_PATTERN='DATABASE_URL=postgres(ql)?://[^:/@[:space:]"]+:[^[:space:]"]*@'
move_db_password_out_of_unit() {
    local f name units="" secrets="$PRIVYCS_CONFIG/secrets.env" cfg="$PRIVYCS_HOME/config/privycs.json"
    for f in /etc/systemd/system/privycs* /etc/systemd/system/privycs*.d/*; do
        [ -f "$f" ] || continue
        grep -qE "$UNIT_PASSWORD_PATTERN" "$f" || continue
        case "$f" in
            *.service|*.service.d/*.conf) units="$units $f" ;;
            *)  # a copy someone kept: systemd does not read it
                chmod 0600 "$f"
                log_warn "Old copy of a unit with the database password, now readable by root only: $f" ;;
        esac
    done
    for f in "$secrets" "$cfg"; do
        [ -f "$f" ] && chmod o-rwx "$f"
    done
    [ -n "$units" ] || return 0

    # The password the gateway uses today: secrets.env, then privycs.json, then
    # the unit. url is the database it is used for, without the password.
    local raw url pw stored=true
    raw=$(grep -hoE 'DATABASE_URL=postgres(ql)?://[^[:space:]"]+' $units | head -1)
    raw=${raw#DATABASE_URL=}
    url=$(printf '%s' "$raw" | sed -E 's#^([a-z]+://[^:/@]+):.*@#\1@#')
    grep -qE '^[[:space:]]*(export[[:space:]]+)?PRIVYCS_DB_PASSWORD=.' "$secrets" 2>/dev/null || stored=false
    if [ -f "$cfg" ]; then
        pw=$(resolve_db_password "$cfg")
        url=$(python3 - "$cfg" 2>/dev/null <<'PY' || printf '%s' "$url"
import json, sys
d = json.load(open(sys.argv[1]))["database"]
print("postgres://%s@%s:%d/%s?sslmode=%s" % (d["username"], d["host"], d["port"], d["name"], d.get("ssl_mode") or "disable"))
PY
)
    elif [ "$stored" = true ]; then
        pw=$(resolve_db_password /dev/null)
    fi
    if [ -z "${pw:-}" ]; then
        pw=$(printf '%s' "$raw" | sed -E 's#^[a-z]+://[^:/@]+:(.*)@.*#\1#')
        pw=$(printf '%b' "${pw//%/\\x}")
    fi
    case "$pw" in
        ''|*[!A-Za-z0-9._~+/=@%:,!^*-]*)
            log_warn "The database password cannot be moved to $secrets by itself (empty, or a character that needs quoting)."
            log_warn "  Set PRIVYCS_DB_PASSWORD there, then remove the password from:$units"
            return 0 ;;
    esac
    if command -v psql >/dev/null 2>&1 && ! PGPASSWORD="$pw" psql "$url" -tAc "SELECT 1" >/dev/null 2>&1; then
        log_warn "The configured database password does not work -- leaving the gateway's unit as it is."
        return 0
    fi

    UNIT_BACKUP=$(mktemp -d "$PRIVYCS_CONFIG/.unit-backup.XXXXXX")
    for f in $units "$secrets"; do
        [ -f "$f" ] || continue
        name=$(printf '%s' "$f" | tr '/' '|')
        cp -p "$f" "$UNIT_BACKUP/$name"
    done
    if [ "$stored" = false ]; then
        if [ ! -f "$secrets" ]; then
            ( umask 077; : > "$secrets" )
            chown --reference="$PRIVYCS_CONFIG" "$secrets" 2>/dev/null || true
        fi
        printf '\nPRIVYCS_DB_PASSWORD=%s\n' "$pw" >> "$secrets"
    fi
    for f in $units; do
        sed -E "s#(DATABASE_URL=postgres(ql)?://[^:/@[:space:]\"]+):[^[:space:]\"]*@#\1@#" "$f" > "$UNIT_BACKUP/new"
        cat "$UNIT_BACKUP/new" > "$f"
    done
    f=/etc/systemd/system/privycs-gateway.service
    if [ -f "$f" ] && ! grep -qE '^EnvironmentFile=.*secrets\.env' "$f"; then
        sed "/^\[Service\]/a EnvironmentFile=$secrets" "$f" > "$UNIT_BACKUP/new"
        cat "$UNIT_BACKUP/new" > "$f"
    fi
    rm -f "$UNIT_BACKUP/new"
    systemctl daemon-reload
    log_ok "Database password removed from the systemd unit; it is read from $secrets"
    log_info "Every user of this server could read it there, and the system log may still have it."
    log_info "  To be safe, set a new one in the console under Settings > System Config."
}

# confirm_gateway_unit waits for the gateway to report a working database
# (/health) and puts the old unit back when it does not.
confirm_gateway_unit() {
    [ -n "$UNIT_BACKUP" ] || return 0
    local port f i
    port=$(grep -A12 '"gateway":[[:space:]]*{' "$PRIVYCS_HOME/config/privycs.json" 2>/dev/null \
        | grep -o '"port":[[:space:]]*[0-9]*' | head -1 | grep -o '[0-9]*' || true)
    for i in $(seq 1 60); do
        if curl -fsS -m 3 "http://127.0.0.1:${port:-8090}/health" >/dev/null 2>&1 \
            || curl -fsSk -m 3 "https://127.0.0.1:${port:-8090}/health" >/dev/null 2>&1; then
            rm -rf "$UNIT_BACKUP"
            UNIT_BACKUP=""
            return 0
        fi
        sleep 2
    done
    log_err "The gateway does not report a working database -- putting the old systemd unit back."
    for f in "$UNIT_BACKUP"/*; do
        [ -f "$f" ] && cp -p "$f" "$(basename "$f" | tr '|' '/')"
    done
    rm -rf "$UNIT_BACKUP"
    UNIT_BACKUP=""
    systemctl daemon-reload
    systemctl restart privycs-gateway 2>/dev/null || true
    log_err "  The database password is still in the unit. Check: journalctl -u privycs-gateway"
}

move_db_password_out_of_unit

log_ok "System maintenance complete"

# --- Start services ---
log_step "Starting Privycs Services"
start_privycs_services
SERVICES_STOPPED=false
confirm_gateway_unit

# Verify
sleep 2
GW_STATUS="not running"
AG_STATUS="not running"
systemctl is-active --quiet privycs-gateway 2>/dev/null && GW_STATUS="running"
systemctl is-active --quiet privycs-agent 2>/dev/null && AG_STATUS="running"
# Fallback: check if processes exist
pgrep -f "bin/gateway" >/dev/null 2>&1 && GW_STATUS="running"
pgrep -f "bin/agent" >/dev/null 2>&1 && AG_STATUS="running"

# --- Show new versions ---
log_step "Update Complete"

if [ -f "$PRIVYCS_HOME/bin/gateway" ]; then
    NEW_GW=$("$PRIVYCS_HOME/bin/gateway" --version 2>/dev/null | head -1 || echo "unknown")
    log_ok "Gateway: $NEW_GW ($GW_STATUS)"
fi

if [ -f "$PRIVYCS_HOME/bin/agent" ]; then
    NEW_AG=$(timeout 3 "$PRIVYCS_HOME/bin/agent" --version 2>/dev/null | head -1 || echo "unknown")
    log_ok "Agent: $NEW_AG ($AG_STATUS)"
fi

if [ "$SKIP_CONNECT" = false ]; then
    CONNECT_PATH=$(command -v privycs-connect 2>/dev/null || echo "/usr/local/bin/privycs-connect")
    if [ -f "$CONNECT_PATH" ]; then
        NEW_PC=$("$CONNECT_PATH" --version 2>/dev/null | head -1 || echo "unknown")
        log_ok "Connect: $NEW_PC"
    fi
fi

echo ""
if [ "$GW_STATUS" = "running" ] && [ "$AG_STATUS" = "running" ]; then
    log_ok "All services running. Update successful."
else
    log_warn "Some services may not be running. Check: systemctl status privycs-gateway privycs-agent"
fi
