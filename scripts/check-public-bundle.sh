#!/bin/bash
# Refuses to publish a frontend bundle that contains secret-looking keys in a
# JSON file. Everything in the bundle is served without authentication and
# packed into the downloadable frontend archives.
#
# Usage: check-public-bundle.sh <bundle-dir>
set -euo pipefail

dir="${1:?bundle directory required}"
pattern='"(password|passwd|secret|private_key|privkey|api_key|apikey|token|database|db_password|encryption_key|master_key)"[[:space:]]*:'

hits=$(grep -rliE "$pattern" "$dir" --include='*.json' 2>/dev/null || true)
if [ -n "$hits" ]; then
    echo "ERROR: secret-looking keys in files that would be published:" >&2
    echo "$hits" | sed 's/^/  /' >&2
    echo "Remove them from the bundle (frontend/public is copied verbatim)." >&2
    exit 1
fi
