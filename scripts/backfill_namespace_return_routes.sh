#!/bin/bash
# ============================================================================
# Backfill a missing client-subnet return route into every exit namespace.
# ============================================================================
#
# Stopgap for the exit-namespace return-route bug: when a new VPN client
# interface is created, its subnet's return route reaches only the
# dynamically rebuilt per-peer overlay namespaces, not the static exit /
# shield / domain-route namespaces. Without the return route a
# domain-routed SYN-ACK is black-holed inside the exit namespace and the
# client's TCP handshake never completes.
#
# This clones an existing client-subnet route (10.100.x.0/24 reached via
# the server-bound v1-* veth) in each namespace and re-adds it for the
# target subnet. It is:
#   - IDEMPOTENT  : a namespace that already has the route is skipped.
#   - GENERIC     : namespaces, nexthops and devices are all discovered;
#                   nothing is hardcoded.
#   - SAFE        : dry-run by default; only --apply mutates anything.
#
# Usage:
#   ./backfill_namespace_return_routes.sh [subnet]            # dry-run
#   ./backfill_namespace_return_routes.sh [subnet] --apply    # apply
#
# subnet defaults to 10.100.114.0/24.
#
# NOTE: this is a one-time operational stopgap. The permanent fix is the
# in-agent return-route reconciler, which self-heals every namespace on
# interface/namespace change and at agent start.
# ============================================================================

set -u

SUBNET="10.100.114.0/24"
APPLY=0
for arg in "$@"; do
  case "$arg" in
    --apply) APPLY=1 ;;
    -*)      echo "unknown option: $arg" >&2; exit 2 ;;
    *)       SUBNET="$arg" ;;
  esac
done

echo "Target subnet : $SUBNET"
echo "Mode          : $([ "$APPLY" -eq 1 ] && echo APPLY || echo 'DRY-RUN (pass --apply to execute)')"
echo "================================================================"

total=0; present=0; added=0; no_template=0; failed=0

while read -r ns; do
  [ -z "$ns" ] && continue
  total=$((total + 1))

  # Already has the route? Idempotent skip.
  if sudo ip netns exec "$ns" ip route show "$SUBNET" 2>/dev/null | grep -q .; then
    present=$((present + 1))
    continue
  fi

  # Find a template: any client subnet (10.100.x.0/24) reached via the
  # server-bound v1-* veth. All client-subnet return routes in a given
  # namespace share the same nexthop+dev, so any one is a valid template.
  template=$(sudo ip netns exec "$ns" ip route 2>/dev/null \
    | grep -oE '10\.100\.[0-9]+\.0/24 via [0-9.]+ dev v1-[A-Za-z0-9_-]+' \
    | head -1)
  if [ -z "$template" ]; then
    no_template=$((no_template + 1))
    echo "SKIP   $ns - no 10.100.x via v1-* route to clone (not an exit namespace)"
    continue
  fi

  # template = "10.100.x.0/24 via <ip> dev <dev>"
  via=$(echo "$template" | awk '{print $3}')
  dev=$(echo "$template" | awk '{print $5}')

  if [ "$APPLY" -eq 1 ]; then
    if sudo ip netns exec "$ns" ip route add "$SUBNET" via "$via" dev "$dev" 2>/dev/null; then
      added=$((added + 1))
      echo "ADD    $ns - $SUBNET via $via dev $dev"
    else
      failed=$((failed + 1))
      echo "FAIL   $ns - ip route add $SUBNET via $via dev $dev"
    fi
  else
    added=$((added + 1))
    echo "WOULD  $ns - $SUBNET via $via dev $dev"
  fi
done < <(sudo ip netns list 2>/dev/null | awk '{print $1}')

echo "================================================================"
echo "Total namespaces       : $total"
echo "Already had the route  : $present"
echo "$([ "$APPLY" -eq 1 ] && echo 'Routes added           ' || echo 'Would add              '): $added"
echo "No template (skipped)  : $no_template"
[ "$APPLY" -eq 1 ] && echo "Failed                 : $failed"
exit 0
