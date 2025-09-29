#!/bin/bash

# Privycs Frontend Deployment Script
# Automatically builds and deploys Vue.js frontend to production

set -e

echo "🚀 Privycs Frontend Deployment Starting..."
echo "================================================"

# Change to frontend directory
cd "$(dirname "$0")/frontend"

echo "📦 Installing dependencies..."
npm install --silent

echo "🧹 Cleaning previous build..."
rm -rf dist

echo "🔨 Building production frontend..."
npm run build

echo "📋 Deployment summary:"
echo "  - Build size: $(du -sh dist 2>/dev/null | cut -f1)"
echo "  - Files: $(find dist -type f | wc -l) files"
echo "  - JS bundles: $(find dist -name "*.js" | wc -l)"
echo "  - CSS files: $(find dist -name "*.css" | wc -l)"

echo "🚛 Deploying to production..."
# Remove old files and deploy new ones
sudo rm -rf /var/www/html/*
sudo cp -r dist/* /var/www/html/

# Set correct permissions
sudo chown -R privycs:privycs /var/www/html
sudo chmod -R 755 /var/www/html

echo "🔄 Clearing nginx cache..."
# Clear any potential nginx cache
sudo systemctl reload nginx

echo "✅ Frontend deployed successfully!"
echo "🌐 Available at: https://app.privycs.com/"
echo "📊 Deployment completed at: $(date)"
echo "================================================"

# Verify deployment
echo "🔍 Verifying deployment..."
if curl -s "https://app.privycs.com/" | grep -q "Privycs"; then
    echo "✅ Deployment verification successful!"
else
    echo "❌ Deployment verification failed!"
    exit 1
fi

echo "🎉 All done! Frontend is live."