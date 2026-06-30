#!/usr/bin/env bash
# Generates release.json for the downloads dir: the published version/build plus
# a Conventional-Commit changelog (subjects since the previous git tag). Consumed
# by the gateway's release-update checker to surface "update available" + changes.
#
# Usage: gen_release_manifest.sh <version> [build] [out-path]
#   out-path defaults to stdout.
set -euo pipefail

VERSION="${1:?version required}"
BUILD="${2:-}"
OUT="${3:-/dev/stdout}"

# Commits for THIS release = everything since the last tag up to HEAD (at publish
# time the new version is not tagged yet, so the previous tag is the boundary).
PREV_TAG="$(git describe --tags --abbrev=0 2>/dev/null || echo '')"
RANGE="HEAD"
[ -n "$PREV_TAG" ] && RANGE="${PREV_TAG}..HEAD"

# Keep only user-relevant Conventional-Commit types; drop release-chore noise.
git log "$RANGE" --no-merges --pretty=%s 2>/dev/null \
	| grep -E '^(feat|fix|perf|refactor|security)(\([^)]+\))?!?: ' \
	| grep -viE '^chore\(release\)' \
	| head -50 \
	| VERSION="$VERSION" BUILD="$BUILD" python3 -c '
import json, sys, os, datetime
notes = [l.strip() for l in sys.stdin if l.strip()]
d = datetime.datetime.utcnow().strftime("%Y-%m-%d")
manifest = {
    "version": os.environ["VERSION"],
    "build": os.environ.get("BUILD", ""),
    "released": d,
    "changes": [{"version": os.environ["VERSION"], "date": d, "notes": notes}],
}
print(json.dumps(manifest, indent=2))
' > "$OUT"
