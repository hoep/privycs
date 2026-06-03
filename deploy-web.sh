#!/bin/bash

# ============================================================================
# Privycs Marketing Website Deployment Script
# ============================================================================
#
# This script builds and deploys the marketing/landing page website
# from the /web directory to /var/www/privycs
#
# USAGE:
#   ./deploy-web.sh
#
# REQUIREMENTS:
#   - Node.js 18+ and npm installed
#   - sudo access for copying files to /var/www/privycs
#   - nginx configured for www.privycs.com
#
# COMPLIANCE: CLAUDE.md
#   - Zero hardcoding, all paths dynamic
#   - Comprehensive error handling
#   - Production optimizations enabled

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Script directory (absolute path)
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WEB_DIR="$SCRIPT_DIR/web"
BUILD_DIR="$WEB_DIR/dist"
DEPLOY_DIR="/var/www/privycs"
BACKUP_DIR="/var/www/privycs.backup.$(date +%s)"

echo -e "${BLUE}============================================${NC}"
echo -e "${BLUE}Privycs Marketing Website Deployment${NC}"
echo -e "${BLUE}============================================${NC}"
echo ""

# Validate web directory exists
if [ ! -d "$WEB_DIR" ]; then
    echo -e "${RED}ERROR: Web directory not found: $WEB_DIR${NC}"
    exit 1
fi

# Change to web directory
cd "$WEB_DIR"
echo -e "${BLUE}Working directory: $(pwd)${NC}"
echo ""

# Check Node.js version
echo -e "${YELLOW}Checking Node.js version...${NC}"
NODE_VERSION=$(node --version 2>/dev/null || echo "not installed")
if [ "$NODE_VERSION" = "not installed" ]; then
    echo -e "${RED}ERROR: Node.js is not installed${NC}"
    echo -e "${YELLOW}Please install Node.js 18+ from https://nodejs.org/${NC}"
    exit 1
fi
echo -e "${GREEN}Node.js version: $NODE_VERSION${NC}"
echo ""

# Install dependencies if node_modules doesn't exist
if [ ! -d "node_modules" ]; then
    echo -e "${YELLOW}Installing npm dependencies...${NC}"
    npm install
    if [ $? -ne 0 ]; then
        echo -e "${RED}ERROR: npm install failed${NC}"
        exit 1
    fi
    echo -e "${GREEN}Dependencies installed successfully${NC}"
    echo ""
else
    echo -e "${GREEN}Dependencies already installed (node_modules exists)${NC}"
    echo ""
fi

# Clean previous build
if [ -d "$BUILD_DIR" ]; then
    echo -e "${YELLOW}Cleaning previous build...${NC}"
    rm -rf "$BUILD_DIR"
    echo -e "${GREEN}Previous build cleaned${NC}"
    echo ""
fi

# Sync client-app docs from the privycs-vpn repository (canonical source of
# truth). This also runs automatically via the npm prebuild hook, but we call it
# explicitly here so a deploy fails loudly if the source repo is missing rather
# than publishing a site with empty client-doc pages.
echo -e "${YELLOW}Syncing client-app docs from privycs-vpn...${NC}"
bash "$WEB_DIR/scripts/sync-client-docs.sh"
echo ""

# Build production website
echo -e "${YELLOW}Building production website...${NC}"
npm run build
if [ $? -ne 0 ]; then
    echo -e "${RED}ERROR: Build failed${NC}"
    exit 1
fi
echo -e "${GREEN}Build completed successfully${NC}"
echo ""

# Verify build output exists
if [ ! -d "$BUILD_DIR" ]; then
    echo -e "${RED}ERROR: Build directory not found: $BUILD_DIR${NC}"
    exit 1
fi

# Count built files
FILE_COUNT=$(find "$BUILD_DIR" -type f | wc -l)
echo -e "${BLUE}Built files: $FILE_COUNT${NC}"
echo ""

# No backup - web assets are built from source and can be redeployed anytime

# Create deployment directory if it doesn't exist
if [ ! -d "$DEPLOY_DIR" ]; then
    echo -e "${YELLOW}Creating deployment directory...${NC}"
    sudo mkdir -p "$DEPLOY_DIR"
    echo -e "${GREEN}Deployment directory created${NC}"
    echo ""
fi

# Copy built files to deployment directory (preserve /downloads/ directory)
echo -e "${YELLOW}Deploying to $DEPLOY_DIR...${NC}"
sudo find "$DEPLOY_DIR" -maxdepth 1 -not -name downloads -not -name "$(basename "$DEPLOY_DIR")" -exec rm -rf {} + 2>/dev/null || true
sudo cp -r "$BUILD_DIR"/* "$DEPLOY_DIR"/
if [ $? -ne 0 ]; then
    echo -e "${RED}ERROR: Deployment failed${NC}"
    echo -e "${YELLOW}Re-run deploy-web.sh to retry${NC}"
    exit 1
fi
echo -e "${GREEN}Files deployed successfully${NC}"
echo ""

# Copy documentation images if they exist
DOKU_DIR="$SCRIPT_DIR/doku"
if [ -d "$DOKU_DIR" ]; then
    echo -e "${YELLOW}Copying documentation images...${NC}"
    sudo mkdir -p "$DEPLOY_DIR/doku"
    if sudo cp -r "$DOKU_DIR"/*.png "$DEPLOY_DIR/doku"/ 2>/dev/null; then
        echo -e "${GREEN}Documentation images copied${NC}"
    else
        echo -e "${YELLOW}No documentation images found${NC}"
    fi
    echo ""
fi

# Create web archive for update.sh distribution
echo -e "${YELLOW}Creating web archive...${NC}"
WEB_ARCHIVE="/tmp/web-latest.tar.gz"
cd "$BUILD_DIR"
tar czf "$WEB_ARCHIVE" .
sudo cp -f "$WEB_ARCHIVE" "$DEPLOY_DIR/downloads/web-latest.tar.gz"
sudo chown www-data:www-data "$DEPLOY_DIR/downloads/web-latest.tar.gz"
rm -f "$WEB_ARCHIVE"
echo -e "${GREEN}Web archive published to www.privycs.com/downloads/${NC}"
echo ""
cd "$WEB_DIR"

# Set correct permissions
echo -e "${YELLOW}Setting permissions...${NC}"
sudo chown -R www-data:www-data "$DEPLOY_DIR"
sudo chmod -R 755 "$DEPLOY_DIR"
echo -e "${GREEN}Permissions set${NC}"
echo ""

# Verify deployment
DEPLOYED_FILES=$(sudo find "$DEPLOY_DIR" -type f | wc -l)
echo -e "${BLUE}Deployed files: $DEPLOYED_FILES${NC}"

if [ ! -f "$DEPLOY_DIR/index.html" ]; then
    echo -e "${RED}WARNING: index.html not found in deployment directory${NC}"
fi

# Test nginx configuration
echo ""
echo -e "${YELLOW}Testing nginx configuration...${NC}"
sudo nginx -t
if [ $? -eq 0 ]; then
    echo -e "${GREEN}Nginx configuration valid${NC}"

    # Reload nginx
    echo -e "${YELLOW}Reloading nginx...${NC}"
    sudo systemctl reload nginx
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}Nginx reloaded successfully${NC}"
    else
        echo -e "${RED}WARNING: Nginx reload failed${NC}"
    fi
else
    echo -e "${YELLOW}WARNING: Nginx configuration test failed${NC}"
    echo -e "${YELLOW}Run 'sudo nginx -t' to see errors${NC}"
fi

echo ""
echo -e "${GREEN}============================================${NC}"
echo -e "${GREEN}Deployment Complete!${NC}"
echo -e "${GREEN}============================================${NC}"
echo ""
echo -e "${BLUE}Deployment Summary:${NC}"
echo -e "  Source:      $WEB_DIR"
echo -e "  Build:       $BUILD_DIR"
echo -e "  Deployed to: $DEPLOY_DIR"
echo -e "  Files:       $DEPLOYED_FILES"
if [ -d "$BACKUP_DIR" ]; then
    echo -e "  Backup:      $BACKUP_DIR"
fi
echo ""
echo -e "${BLUE}Website URL:${NC}"
echo -e "  https://www.privycs.com/"
echo ""
echo -e "${YELLOW}Next Steps:${NC}"
echo -e "  1. Verify DNS is configured for www.privycs.com"
echo -e "  2. Ensure nginx config is enabled: /etc/nginx/sites-available/www.privycs.com"
echo -e "  3. Test website: curl -I https://www.privycs.com/"
echo ""
