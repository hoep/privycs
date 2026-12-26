#!/bin/bash
set -e

echo "Privycs Frontend Deployment Starting..."
echo "================================================"

# Get script directory
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR"

# Auto-increment version
echo "Auto-incrementing version..."
CURRENT_VERSION=$(jq -r '.version' frontend/package.json)
echo "Current version: $CURRENT_VERSION"

# Split version into parts (e.g., 0.7.1.127 -> 0 7 1 127)
IFS='.' read -ra VERSION_PARTS <<< "$CURRENT_VERSION"
MAJOR="${VERSION_PARTS[0]}"
MINOR="${VERSION_PARTS[1]}"
PATCH="${VERSION_PARTS[2]}"
BUILD="${VERSION_PARTS[3]}"

# Increment build number
NEW_BUILD=$((BUILD + 1))
NEW_VERSION="$MAJOR.$MINOR.$PATCH.$NEW_BUILD"
echo "New version: $NEW_VERSION"

# Update package.json
echo "Updating frontend/package.json..."
jq --arg version "$NEW_VERSION" '.version = $version' frontend/package.json > frontend/package.json.tmp
mv frontend/package.json.tmp frontend/package.json

# Update internal/version/version.go
echo "Updating internal/version/version.go..."
sed -i "s/Version = \".*\"/Version = \"$NEW_VERSION\"/" internal/version/version.go

echo "Version updated to: $NEW_VERSION"
echo ""

# Navigate to frontend directory
if [ ! -d "frontend" ]; then
    echo "ERROR: frontend directory not found"
    exit 1
fi

cd frontend

echo "Installing dependencies..."
npm install

echo "Cleaning previous build..."
rm -rf dist

echo "Building production frontend..."
npm run build

# The public /config/privycs.json is written per instance below, never
# shipped in the bundle: frontend/public is copied verbatim, and a stale full
# server config there (database credentials included) was published with
# every build until 2026-12-19.
rm -f dist/config/privycs.json
if ! bash ../scripts/check-public-bundle.sh dist; then
    echo "Aborting deploy: the bundle would publish secret-looking keys." >&2
    exit 1
fi

echo ""
echo "Deploying to nginx web root..."
echo "Removing old files from /var/www/html/..."
sudo rm -rf /var/www/html/*
echo "Copying new build to /var/www/html/..."
sudo cp -r dist/* /var/www/html/
echo "Writing public runtime config from config/privycs.json..."
PUBLIC_CFG=$(mktemp)
if ! bash ../scripts/write-public-frontend-config.sh ../config/privycs.json "$PUBLIC_CFG"; then
    rm -f "$PUBLIC_CFG"
    echo "Aborting deploy: could not write the public runtime config." >&2
    exit 1
fi
sudo mkdir -p /var/www/html/config
sudo install -m 644 "$PUBLIC_CFG" /var/www/html/config/privycs.json
rm -f "$PUBLIC_CFG"
echo "Setting correct permissions..."
sudo chown -R www-data:www-data /var/www/html

# NB: the branded 404 page is NOT a static file. It is rendered live by the
# gateway from system_config (custom_404.config) and reached by nginx via
# `error_page 404 = @gw_error_page` -> proxy_pass to /internal/error/404. This
# lets an operator change the page under /settings/branding without a redeploy,
# and avoids the gateway (user: privycs) needing write access to /var/www/html
# (www-data). See cmd/gateway/custom_error_page.go.

# Create frontend distribution archive and publish to downloads.
# PUBLISH=no leaves the downloads alone (see the Makefile).
echo "Creating frontend archive..."
tar czf "/tmp/frontend-${NEW_VERSION}.tar.gz" -C dist --exclude='*.tar.gz' .
if [ "${PUBLISH:-yes}" != no ] && [ -d /var/www/privycs/downloads ]; then
    sudo cp -f "/tmp/frontend-${NEW_VERSION}.tar.gz" /var/www/privycs/downloads/frontend-latest.tar.gz
    sudo cp -f "/tmp/frontend-${NEW_VERSION}.tar.gz" "/var/www/privycs/downloads/frontend-${NEW_VERSION}.tar.gz"
    sudo chown www-data:www-data /var/www/privycs/downloads/frontend-*.tar.gz
    rm -f "/tmp/frontend-${NEW_VERSION}.tar.gz"
    echo "$NEW_VERSION" | sudo tee /var/www/privycs/downloads/version.txt > /dev/null
    sudo chown www-data:www-data /var/www/privycs/downloads/version.txt
    echo "Frontend archive published to www.privycs.com/downloads/"
    echo "version.txt updated to $NEW_VERSION"
fi

echo ""
echo "================================================"
echo "Frontend deployment completed successfully!"
echo "Version: $NEW_VERSION"
echo "Build artifacts deployed to: /var/www/html/"
echo "Access at: https://app.privycs.com/"
echo "================================================"
echo ""
echo "Version files updated:"
echo "  - frontend/package.json: $NEW_VERSION"
echo "  - internal/version/version.go: $NEW_VERSION"
echo ""
echo "To commit the version bump:"
echo "  git add frontend/package.json internal/version/version.go"
echo "  git commit -m \"chore: bump version to $NEW_VERSION\""
echo "================================================"
