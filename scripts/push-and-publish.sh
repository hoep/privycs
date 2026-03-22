#!/bin/bash
# Push to GitHub, wait for release build, then publish downloads
# Usage: ./scripts/push-and-publish.sh [tag]
# Example: ./scripts/push-and-publish.sh v0.7.6.165

set -e
cd "$(dirname "$0")/.."

TAG="$1"
if [ -z "$TAG" ]; then
    echo "Usage: $0 <tag>"
    echo "Example: $0 v0.7.6.165"
    exit 1
fi

# Auto-commit uncommitted changes if any
if [ -n "$(git status --porcelain)" ]; then
    echo "=== Committing uncommitted changes ==="
    git add -A
    git commit -m "chore: release $TAG"
    echo ""
fi

# Create tag if it does not exist
if ! git rev-parse "$TAG" >/dev/null 2>&1; then
    echo "=== Creating tag $TAG ==="
    git tag "$TAG"
fi

echo "=== Pushing main + tag $TAG ==="
git push origin main "$TAG"

echo ""
echo "=== Waiting for GitHub Actions release build ==="
echo "Checking every 30s for release $TAG..."

MAX_WAIT=600  # 10 minutes max
WAITED=0
while [ $WAITED -lt $MAX_WAIT ]; do
    # Check if release exists and has assets
    ASSET_COUNT=$(gh release view "$TAG" --json assets --jq '.assets | length' 2>/dev/null || echo "0")
    if [ "$ASSET_COUNT" -gt "10" ]; then
        echo ""
        echo "Release $TAG ready with $ASSET_COUNT assets!"
        break
    fi

    printf "."
    sleep 30
    WAITED=$((WAITED + 30))
done

if [ $WAITED -ge $MAX_WAIT ]; then
    echo ""
    echo "WARNING: Timeout waiting for release. Run 'make publish-github-release' manually later."
    exit 1
fi

echo ""
echo "=== Publishing downloads to www.privycs.com ==="
make publish-github-release

echo ""
echo "=== Done ==="
echo "Downloads available at https://www.privycs.com/downloads/"
