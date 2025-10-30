#!/bin/bash
set -e

echo "Privycs Frontend Deployment Starting..."
echo "================================================"

# Get script directory
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR"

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
sudo cp -r dist/* /var/www/html/

echo ""
echo "================================================"
echo "Frontend deployment completed successfully!"
echo "Build artifacts deployed to: /var/www/html/"
echo "Access at: https://app.privycs.com/"
echo "================================================"
