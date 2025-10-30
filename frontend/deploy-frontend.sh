#!/bin/bash
set -e

echo "Privycs Frontend Deployment Starting..."
echo "================================================"

# Navigate to frontend directory
cd frontend

echo "Installing dependencies..."
npm install

echo "Cleaning previous build..."
rm -rf dist

echo "Building production frontend..."
npm run build

echo ""
echo "================================================"
echo "Frontend deployment completed successfully!"
echo "Build artifacts are in: frontend/dist/"
echo "================================================"
