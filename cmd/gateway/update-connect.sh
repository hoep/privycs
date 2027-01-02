#!/usr/bin/env bash
#
# update-connect.sh — standalone updater for the privycs-connect VPN client.
#
# Works on any systemd-based Linux distribution (Debian/Ubuntu, RHEL/Fedora/
# AlmaLinux/Rocky, Arch, openSUSE, Alpine-with-systemd, …). It contacts the
# gateway the client is enrolled against, compares versions, and — if a newer
# build is published — downloads the matching binary, verifies its SHA-256
# checksum, swaps it in atomically and restarts whatever privycs-connect
# services were running.
#
# The client already has an in-app `privycs-connect update`; this script is the
# out-of-band equivalent for cron/automation, for recovering a broken binary,
# or for fleet updates where invoking the binary itself is undesirable.
#
# Usage:
#   curl -fsSL https://<gateway>/update-connect.sh | sudo bash   # one-liner
#   sudo ./update-connect.sh                 # auto-detect gateway from enrollment state
#   sudo ./update-connect.sh --gateway https://vpn.example.com
#   sudo ./update-connect.sh --check         # report only, do not install
#   sudo ./update-connect.sh --force         # reinstall even if versions match
#   sudo ./update-connect.sh --insecure      # accept self-signed gateway TLS
#   curl -fsSLk https://<gateway>/update-connect.sh | sudo bash -s -- --insecure
#
# The gateway's TLS certificate is verified unless --insecure is given: binary
# and checksum come over the same connection.
set -eu

STATE_FILE="/etc/privycs/connect/connect.json"
DEFAULT_BIN="/usr/local/bin/privycs-connect"
GATEWAY=""
CHECK_ONLY=0
FORCE=0
INSECURE=""   # empty = verify; the ${INSECURE:+...} below test for "not empty"

log()  { printf '%s\n' "$*"; }
err()  { printf 'Error: %s\n' "$*" >&2; }
die()  { err "$*"; exit 1; }

while [ $# -gt 0 ]; do
  case "$1" in
    --gateway) GATEWAY="${2:-}"; shift 2 ;;
    --gateway=*) GATEWAY="${1#*=}"; shift ;;
    --check) CHECK_ONLY=1; shift ;;
    --force) FORCE=1; shift ;;
    --insecure|-k) INSECURE=1; shift ;;
    -h|--help) grep '^#' "$0" | grep -v '^#!' | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) die "unknown argument: $1" ;;
  esac
done

[ "$(id -u)" -eq 0 ] || die "must run as root (use sudo)."

# --- prerequisites (portable across distros) --------------------------------
if command -v curl >/dev/null 2>&1; then
  TLS_ERRORS="51 60 77"   # curl: certificate not verifiable, no CA certificates
  DL() { curl -fsSL ${INSECURE:+-k} "$1"; }
  DLO() { curl -fsSL ${INSECURE:+-k} -o "$2" "$1"; }
elif command -v wget >/dev/null 2>&1; then
  TLS_ERRORS="5"          # wget: SSL verification failure
  DL() { wget -qO- ${INSECURE:+--no-check-certificate} "$1"; }
  DLO() { wget -q ${INSECURE:+--no-check-certificate} -O "$2" "$1"; }
else
  die "neither curl nor wget found — install one and retry."
fi

# fetch_failed <exit code> <message>: names the cause and the way out when the
# certificate was the reason.
fetch_failed() {
  case " $TLS_ERRORS " in
    *" $1 "*)
      err "the TLS certificate of $GATEWAY could not be verified. Nothing was changed."
      err "If this gateway uses a self-signed certificate, add it (or its CA) to the trusted certificates of this system, or repeat the command with --insecure to skip the check."
      exit 1 ;;
  esac
  die "$2"
}

if command -v sha256sum >/dev/null 2>&1; then
  SHA() { sha256sum "$1" | cut -d' ' -f1; }
elif command -v shasum >/dev/null 2>&1; then
  SHA() { shasum -a 256 "$1" | cut -d' ' -f1; }
else
  die "no sha256sum/shasum available — cannot verify the download."
fi

# minimal JSON string-field extractor (avoids a hard jq dependency; falls back
# to jq when present for robustness).
json_field() { # <json> <key>
  if command -v jq >/dev/null 2>&1; then
    printf '%s' "$1" | jq -r --arg k "$2" '.[$k] // empty'
  else
    printf '%s' "$1" | grep -o "\"$2\"[[:space:]]*:[[:space:]]*\"[^\"]*\"" | head -1 | sed 's/.*:[[:space:]]*"\([^"]*\)".*/\1/'
  fi
}

# --- locate binary + gateway ------------------------------------------------
BIN="$(command -v privycs-connect 2>/dev/null || true)"
[ -n "$BIN" ] || BIN="$DEFAULT_BIN"
[ -x "$BIN" ] || die "privycs-connect binary not found (looked at PATH and $DEFAULT_BIN)."

if [ -z "$GATEWAY" ]; then
  [ -f "$STATE_FILE" ] || die "not enrolled ($STATE_FILE missing) and no --gateway given."
  GATEWAY="$(json_field "$(cat "$STATE_FILE")" gateway_url)"
  [ -n "$GATEWAY" ] || die "could not read gateway_url from $STATE_FILE (pass --gateway)."
fi
# normalise: strip trailing slash + /ws/agent, ws->http
GATEWAY="${GATEWAY%/}"; GATEWAY="${GATEWAY%/ws/agent}"
GATEWAY="$(printf '%s' "$GATEWAY" | sed -e 's#^wss://#https://#' -e 's#^ws://#http://#')"

# --- detect os/arch (match Go's GOARCH naming) ------------------------------
OS="linux"
case "$(uname -m)" in
  x86_64|amd64)      ARCH="amd64" ;;
  aarch64|arm64)     ARCH="arm64" ;;
  armv7l|armv7|armhf|armv6l) ARCH="arm" ;;
  i386|i686)         ARCH="386" ;;
  *) die "unsupported architecture: $(uname -m)" ;;
esac

CUR="$("$BIN" --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+(\.[0-9]+)?' | head -1 || true)"
[ -n "$CUR" ] || CUR="0.0.0"

log "privycs-connect updater"
log "  binary:  $BIN"
log "  gateway: $GATEWAY"
log "  os/arch: $OS/$ARCH"
log "  current: v$CUR"

# --- version check ----------------------------------------------------------
CHECK_URL="$GATEWAY/api/v1/connect/version-check?client_version=$CUR&os=$OS&arch=$ARCH"
RESP="$(DL "$CHECK_URL")" || fetch_failed $? "version check failed (is the gateway reachable at $GATEWAY?)."

LATEST="$(json_field "$RESP" gateway_version)"
CHECKSUM="$(json_field "$RESP" checksum)"        # "sha256:<hex>"
DLPATH="$(json_field "$RESP" download_url)"       # "/api/v1/connect/download/<os>/<arch>"
[ -n "$LATEST" ] || die "gateway did not return a version (response: $RESP)."
log "  latest:  v$LATEST"

if [ "$CUR" = "$LATEST" ] && [ "$FORCE" -ne 1 ]; then
  log "Already up to date."
  exit 0
fi
if [ "$CHECK_ONLY" -eq 1 ]; then
  log "Update available: v$CUR -> v$LATEST (run without --check to install)."
  exit 0
fi

# --- download + verify ------------------------------------------------------
[ -n "$DLPATH" ] || DLPATH="/api/v1/connect/download/$OS/$ARCH"
TMP="$(mktemp)"; trap 'rm -f "$TMP"' EXIT
log "Downloading v$LATEST ..."
DLO "$GATEWAY$DLPATH" "$TMP" || fetch_failed $? "download failed."
[ -s "$TMP" ] || die "downloaded file is empty."

[ -n "$CHECKSUM" ] || die "the gateway returned no checksum — refusing to install an unverified binary."
want="${CHECKSUM#sha256:}"
got="$(SHA "$TMP")"
[ "$want" = "$got" ] || die "checksum mismatch (expected $want, got $got) — refusing to install."
log "Checksum verified."
chmod 0755 "$TMP"

# --- stop running services, swap binary, restart ----------------------------
SERVICES="privycs-connect-daemon privycs-connect"
WAS_ACTIVE=""
if command -v systemctl >/dev/null 2>&1; then
  for s in $SERVICES; do
    if systemctl is-active --quiet "$s" 2>/dev/null; then
      WAS_ACTIVE="$WAS_ACTIVE $s"
      log "Stopping $s ..."
      systemctl stop "$s" || true
    fi
  done
fi

# atomic replace on the same filesystem
DEST_DIR="$(dirname "$BIN")"
NEWBIN="$DEST_DIR/.privycs-connect.new.$$"
cp "$TMP" "$NEWBIN"
chmod 0755 "$NEWBIN"
mv -f "$NEWBIN" "$BIN"
log "Installed v$LATEST to $BIN"

# Refresh the license terms alongside the binary. ELv2 requires that every
# recipient of a copy also receives the terms; refreshing them on update is what
# makes a change to the terms reach clients that are already installed. set -eu
# is active, so every step is guarded -- a missing licence must not fail the
# update of a working binary.
DOC_DIR="/usr/local/share/doc/privycs-connect"
if mkdir -p "$DOC_DIR" 2>/dev/null; then
  legal_ok=1
  for f in LICENSE NOTICE; do
    # A gateway whose nginx lacks the /LICENSE route answers 200 with the SPA's
    # index.html, which is non-empty and would pass a naive check. Require the
    # known first line so we never install an HTML page as the licence.
    case "$f" in
      LICENSE) want="Privycs" ;;
      *)       want="NOTICE" ;;
    esac
    if DLO "$GATEWAY/$f" "$DOC_DIR/$f" 2>/dev/null && [ -s "$DOC_DIR/$f" ] \
       && [ "$(head -1 "$DOC_DIR/$f")" = "$want" ]; then
      chmod 0644 "$DOC_DIR/$f" 2>/dev/null || true
    else
      rm -f "$DOC_DIR/$f" 2>/dev/null || true
      legal_ok=0
    fi
  done
  [ "$legal_ok" -eq 1 ] && log "License terms refreshed in $DOC_DIR" \
    || err "could not refresh the license terms; see https://github.com/hoep/privycs/blob/main/LICENSE"
fi

for s in $WAS_ACTIVE; do
  log "Starting $s ..."
  systemctl start "$s" || err "failed to restart $s — start it manually with: systemctl start $s"
done

NEW="$("$BIN" --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+(\.[0-9]+)?' | head -1 || true)"
log "Done. Now running v${NEW:-$LATEST}."
