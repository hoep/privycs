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
#
# --match restricts describe to the dotted four-component release tags
# (v0.9.5.87). Each release also carries a GoReleaser semver tag on the SAME
# commit (v0.9.5+87); with both present, an unfiltered `git describe` trips over
# the '+' form and returns the long "v0.9.5.87-5-g<sha>" name, which as a range
# start resolves to HEAD -- an empty range, so every changelog silently came out
# blank. Matching only the dotted form avoids the collision.
# --exclude skips the tag of this very version: publishing after tagging would
# otherwise compare the release with itself and list no changes.
PREV_TAG="$(git describe --tags --abbrev=0 --exclude "v${VERSION}" --match 'v[0-9]*.[0-9]*.[0-9]*.[0-9]*' 2>/dev/null || echo '')"
RANGE="HEAD"
[ -n "$PREV_TAG" ] && RANGE="${PREV_TAG}..HEAD"

# Keep only user-relevant Conventional-Commit types; drop release-chore noise.
#
# The `|| :` on each grep is load-bearing. grep exits 1 when it matches nothing,
# which under `set -o pipefail` aborts the whole script -- even though python has
# already written a perfectly valid manifest with an empty notes list. That is not
# hypothetical: publishing after tagging makes PREV_TAG..HEAD empty, so the first
# grep sees no input, and the manifest was silently never copied. The Makefile
# calls this behind `&& ... || true`, so the failure left no trace at all; the
# published release.json simply stopped moving.
# An empty release is a normal outcome, not an error.
git log "$RANGE" --no-merges --pretty=%s 2>/dev/null \
	| { grep -E '^(feat|fix|perf|refactor|security)(\([^)]+\))?!?: ' || :; } \
	| { grep -viE '^chore\(release\)' || :; } \
	| head -50 \
	| VERSION="$VERSION" BUILD="$BUILD" python3 -c '
import json, sys, os, datetime
notes = [l.strip() for l in sys.stdin if l.strip()]
d = datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%d")
manifest = {
    "version": os.environ["VERSION"],
    "build": os.environ.get("BUILD", ""),
    "released": d,
    "changes": [{"version": os.environ["VERSION"], "date": d, "notes": notes}],
}
print(json.dumps(manifest, indent=2))
' > "$OUT"
