#!/bin/bash
# Writes the public /config/privycs.json the dashboard loads at page start
# (frontend/public/config/runtime-config.js). The file is served without
# authentication, so it carries ONLY the fields that script reads:
#   system_config.domain, system_config.production_domain,
#   system_config.subdomains.gateway, gateway.port
# Everything else in the server configuration (database credentials, keys,
# certificate paths, internal hosts) must never reach the web root. Until
# 2026-12-19 a stale full copy of the server config sat in
# frontend/public/config/ and was published with every build.
#
# gateway.tls_enabled is deliberately left out: in the server config it means
# the gateway listens without TLS behind nginx, while runtime-config.js would
# read false as "use http://" for the browser.
#
# Usage: write-public-frontend-config.sh <server-config.json> <output.json>
set -euo pipefail

src="${1:?server config path required}"
out="${2:?output path required}"

jq '{
  system_config: ({
    domain: .system_config.domain,
    production_domain: .system_config.production_domain,
    subdomains: ({gateway: .system_config.subdomains.gateway} | with_entries(select(.value != null)))
  } | with_entries(select(.value != null and .value != {}))),
  gateway: ({port: .gateway.port} | with_entries(select(.value != null)))
} | with_entries(select(.value != {}))' "$src" > "$out"
