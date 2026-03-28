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

echo ""
echo "Deploying to nginx web root..."
echo "Removing old files from /var/www/html/..."
sudo rm -rf /var/www/html/*
echo "Copying new build to /var/www/html/..."
sudo cp -r dist/* /var/www/html/
echo "Setting correct permissions..."
sudo chown -R www-data:www-data /var/www/html

# Create frontend distribution archive and publish to downloads
echo "Creating frontend archive..."
tar czf "/tmp/frontend-${NEW_VERSION}.tar.gz" -C dist --exclude='*.tar.gz' .
if [ -d /var/www/privycs/downloads ]; then
    sudo cp -f "/tmp/frontend-${NEW_VERSION}.tar.gz" /var/www/privycs/downloads/frontend-latest.tar.gz
    sudo cp -f "/tmp/frontend-${NEW_VERSION}.tar.gz" "/var/www/privycs/downloads/frontend-${NEW_VERSION}.tar.gz"
    sudo chown www-data:www-data /var/www/privycs/downloads/frontend-*.tar.gz
    rm -f "/tmp/frontend-${NEW_VERSION}.tar.gz"
    echo "Frontend archive published to www.privycs.com/downloads/"
fi

# Recompile gateway and agent with updated version string
echo ""
echo "Recompiling backend binaries with version $NEW_VERSION..."
cd "$SCRIPT_DIR"
if make gateway 2>/dev/null; then
    echo "Gateway recompiled: $NEW_VERSION"
else
    echo "WARNING: Gateway compilation failed - version mismatch possible"
fi
if make agent 2>/dev/null; then
    echo "Agent recompiled: $NEW_VERSION"
else
    echo "WARNING: Agent compilation failed - version mismatch possible"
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
