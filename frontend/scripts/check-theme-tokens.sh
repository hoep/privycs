#!/usr/bin/env bash
#
# Theme token compliance check.
#
# Flags usage of raw Tailwind palette colors (red, blue, gray, etc.) in
# Vue/TS/JS source. The design system requires the semantic tokens defined
# in frontend/tailwind.config.js: primary, secondary, warning, error,
# success, info, surface, text, border, background, muted, proto-*.
#
# Usage:
#   ./scripts/check-theme-tokens.sh           # warn mode (exit 0 always)
#   ./scripts/check-theme-tokens.sh --strict  # error mode (exit 1 on hits)
#   ./scripts/check-theme-tokens.sh --count   # just print total count
#   ./scripts/check-theme-tokens.sh --full    # print every violation line
#
# Skips: chart palettes (useChartTheme.*, echarts-theme.js), brand-literal
# SVG logos (ProtocolLogo.vue), node_modules, dist, .vite.

set -uo pipefail

MODE="warn"
for arg in "$@"; do
  case "$arg" in
    --strict) MODE="strict" ;;
    --count)  MODE="count"  ;;
    --full)   MODE="full"   ;;
    --help|-h)
      sed -n '2,/^$/p' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
  esac
done

SRC_DIR="$(cd "$(dirname "$0")/../src" && pwd)"

RAW_PALETTES='red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose|slate|gray|zinc|neutral|stone'
PROPS='bg|text|border|ring|from|to|via|fill|stroke|divide|outline|decoration|accent|caret|placeholder'
PATTERN="\b(${PROPS})-(${RAW_PALETTES})-[0-9]+\b"

run_grep() {
  grep -rn -E "${PATTERN}" \
    --include='*.vue' --include='*.ts' --include='*.js' \
    --exclude-dir=node_modules --exclude-dir=dist --exclude-dir=.vite \
    --exclude='useChartTheme.js' \
    --exclude='useChartTheme.ts' \
    --exclude='echarts-theme.js' \
    --exclude='ProtocolLogo.vue' \
    "${SRC_DIR}" 2>/dev/null
}

HITS=$(run_grep | wc -l)

if [[ "$MODE" == "count" ]]; then
  echo "$HITS"
  exit 0
fi

if [[ "$MODE" == "full" ]]; then
  run_grep
  echo ""
  echo "Total: $HITS"
  exit 0
fi

if [[ "$HITS" -eq 0 ]]; then
  echo "check-theme-tokens: 0 violations"
  exit 0
fi

echo "check-theme-tokens: ${HITS} raw-palette violations found"
echo ""
echo "Top 15 offender files:"
run_grep | awk -F: '{print $1}' | sort | uniq -c | sort -rn | head -15 | \
  awk -v src="${SRC_DIR}/" '{count=$1; $1=""; sub(src, "", $0); printf "  %4d  %s\n", count, substr($0,2)}'

if [[ "$MODE" == "strict" ]]; then
  echo ""
  echo "Fix: replace raw palettes with semantic tokens (primary/success/warning/error/info/surface/text) or protocol tokens (proto-wireguard/proto-openvpn/proto-ipsec/proto-generic)."
  echo "Run with --full to see all violations."
  exit 1
fi

exit 0
