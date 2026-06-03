#!/bin/bash

# ============================================================================
# Sync client-facing docs from the privycs-vpn repository
# ============================================================================
#
# The canonical source of truth for the client-app documentation
# (desktop/android/connect guides + the app GDPR privacy policies) lives in the
# privycs-vpn repository under docs/, alongside the apps it documents. This
# script copies those Markdown files into web/public/docs/ so the website build
# (vite-ssg) bundles them into dist/docs/.
#
# The synced files are git-ignored here (see web/public/docs/.gitignore) so that
# privycs-vpn/docs is the only editable copy and the two can never drift.
#
# Source location resolution (first match wins):
#   1. $PRIVYCS_VPN_DIR              -- explicit override (the repo root)
#   2. <privycs-repo>/../privycs-vpn -- sibling checkout (the normal dev/deploy layout)
#
# Exit codes:
#   0  success
#   1  source repository / docs directory not found
#   2  no Markdown docs found to sync
#
# COMPLIANCE: CLAUDE.md -- no hardcoding, fail loudly, never ship silently-missing docs.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WEB_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
PRIVYCS_REPO="$(cd "$WEB_DIR/.." && pwd)"
DEST_DIR="$WEB_DIR/public/docs"

# Resolve the privycs-vpn repository root.
VPN_REPO="${PRIVYCS_VPN_DIR:-$PRIVYCS_REPO/../privycs-vpn}"
SRC_DIR="$VPN_REPO/docs"

echo "[sync-client-docs] source: $SRC_DIR"
echo "[sync-client-docs] dest:   $DEST_DIR"

if [ ! -d "$SRC_DIR" ]; then
    echo "[sync-client-docs] ERROR: privycs-vpn docs directory not found: $SRC_DIR" >&2
    echo "[sync-client-docs]        Check out the privycs-vpn repo next to privycs," >&2
    echo "[sync-client-docs]        or set PRIVYCS_VPN_DIR to its repository root." >&2
    exit 1
fi

mkdir -p "$DEST_DIR"

# Copy every Markdown file except the directory's own README.
count=0
shopt -s nullglob
for src in "$SRC_DIR"/*.md; do
    base="$(basename "$src")"
    [ "$base" = "README.md" ] && continue
    cp "$src" "$DEST_DIR/$base"
    echo "[sync-client-docs]   synced $base"
    count=$((count + 1))
done
shopt -u nullglob

if [ "$count" -eq 0 ]; then
    echo "[sync-client-docs] ERROR: no Markdown docs found in $SRC_DIR" >&2
    exit 2
fi

echo "[sync-client-docs] done -- $count file(s) synced"
