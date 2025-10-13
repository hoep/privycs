#!/bin/bash
# Script to fix syntax errors introduced by automated sed replacements
# Pattern: if err := function() \n should be: if err := function(); err != nil { \n

set -e

GATEWAY_DIR="cmd/gateway"
BACKUP_DIR="/tmp/privycs_syntax_fix_backup_$(date +%s)"

echo "Creating backup in $BACKUP_DIR"
mkdir -p "$BACKUP_DIR"
cp -r "$GATEWAY_DIR" "$BACKUP_DIR/"

echo "Fixing syntax errors in $GATEWAY_DIR/*.go files"

# Find all .go files in gateway directory
find "$GATEWAY_DIR" -name "*.go" -type f | while read -r file; do
    echo "Processing: $file"

    # Fix pattern 1: if err := function() at end of line (no semicolon, no brace)
    # Replace with: if err := function(); err != nil {
    sed -i 's/^\(\s*\)if err := \([^;]*\))$/\1if err := \2); err != nil {/' "$file"

    # Fix pattern 2: Lines that start with return/continue/break that should be inside if block
    # This is trickier - we'll handle case by case
done

echo "Syntax fix completed!"
echo "Backup available at: $BACKUP_DIR"
echo ""
echo "Running quick compilation test..."
make build-all
