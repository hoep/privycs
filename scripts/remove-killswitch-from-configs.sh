#!/bin/bash

# ============================================================================
# SCRIPT: Remove Kill Switch Rules from WireGuard Configurations
# ============================================================================
#
# This script removes all Kill Switch related PostUp/PreDown rules from
# existing WireGuard .conf files.
#
# Usage: ./remove-killswitch-from-configs.sh
#
# SAFE OPERATION:
# - Creates backups of all .conf files before modification
# - Removes only Kill Switch related rules
# - Preserves all other WireGuard configuration
# - Can be run multiple times (idempotent)

set -e

WIREGUARD_DIR="/etc/wireguard"
BACKUP_DIR="/etc/wireguard/backups/killswitch-removal-$(date +%Y%m%d-%H%M%S)"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}Kill Switch Config Cleanup Tool${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

# Check if running as root
if [ "$EUID" -ne 0 ]; then
  echo -e "${RED}ERROR: This script must be run as root${NC}"
  echo "Usage: sudo $0"
  exit 1
fi

# Check if WireGuard directory exists
if [ ! -d "$WIREGUARD_DIR" ]; then
  echo -e "${YELLOW}WARNING: WireGuard directory not found: $WIREGUARD_DIR${NC}"
  echo "No configuration files to clean up."
  exit 0
fi

# Find all .conf files
CONF_FILES=$(find "$WIREGUARD_DIR" -maxdepth 1 -name "*.conf" -type f 2>/dev/null || true)

if [ -z "$CONF_FILES" ]; then
  echo -e "${YELLOW}No WireGuard configuration files found in $WIREGUARD_DIR${NC}"
  exit 0
fi

echo "Found WireGuard configuration files:"
echo "$CONF_FILES" | while read -r file; do
  echo "  - $(basename "$file")"
done
echo ""

# Create backup directory
mkdir -p "$BACKUP_DIR"
echo -e "${GREEN}Created backup directory: $BACKUP_DIR${NC}"
echo ""

# Process each .conf file
FILES_PROCESSED=0
FILES_MODIFIED=0

echo "$CONF_FILES" | while read -r conf_file; do
  FILENAME=$(basename "$conf_file")
  echo -e "${YELLOW}Processing: $FILENAME${NC}"

  # Create backup
  cp "$conf_file" "$BACKUP_DIR/$FILENAME.backup"
  echo "  ✓ Backup created: $BACKUP_DIR/$FILENAME.backup"

  # Check if file contains Kill Switch rules
  if grep -q "KILL SWITCH" "$conf_file" 2>/dev/null; then
    echo "  → Kill Switch rules detected, removing..."

    # Remove Kill Switch sections using sed
    # This removes all lines between "# KILL SWITCH RULES" and next empty line
    sed -i '/^# KILL SWITCH RULES/,/^$/d' "$conf_file"

    # Also remove any standalone Kill Switch comments
    sed -i '/KILL SWITCH/d' "$conf_file"

    # Remove excessive empty lines (more than 2 consecutive)
    sed -i '/^$/N;/^\n$/N;/^\n\n$/d' "$conf_file"

    echo -e "  ${GREEN}✓ Kill Switch rules removed${NC}"
    FILES_MODIFIED=$((FILES_MODIFIED + 1))
  else
    echo "  ○ No Kill Switch rules found (no changes needed)"
  fi

  FILES_PROCESSED=$((FILES_PROCESSED + 1))
  echo ""
done

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}Cleanup Summary${NC}"
echo -e "${GREEN}========================================${NC}"
echo "Files processed: $FILES_PROCESSED"
echo -e "Files modified:  ${GREEN}$FILES_MODIFIED${NC}"
echo -e "Backup location: ${YELLOW}$BACKUP_DIR${NC}"
echo ""
echo -e "${YELLOW}NEXT STEP:${NC}"
echo "To apply changes, restart WireGuard interfaces:"
echo "  wg-quick down wg0 && wg-quick up wg0"
echo ""
echo -e "${GREEN}Cleanup complete!${NC}"
