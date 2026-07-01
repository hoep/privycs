#!/bin/bash
# Script to fix error handling violations in Go code
# CRITICAL: Only adds error handling, does not change business logic

set -e

FIXED_COUNT=0
MODIFIED_FILES=()

log_fix() {
    echo "[FIX $((++FIXED_COUNT))] $1"
    if [[ ! " ${MODIFIED_FILES[@]} " =~ " ${2} " ]]; then
        MODIFIED_FILES+=("$2")
    fi
}

# Function to fix simple Close() calls without error handling
fix_close_errors() {
    local file="$1"
    local temp_file="${file}.tmp"

    # Skip if file doesn't exist
    [ ! -f "$file" ] && return

    # Check if file has Close() calls that need fixing
    if grep -q "\.Close()$" "$file" 2>/dev/null; then
        log_fix "Adding error handling for Close() in $(basename $file)" "$file"

        # Use perl for more complex regex replacements
        perl -i -pe '
            # Fix: defer conn.Close() -> defer func() { if err := conn.Close(); err != nil { log.Printf(...) } }()
            if (/^\s*defer\s+(\w+)\.Close\(\)\s*$/) {
                my $indent = $&;
                $indent =~ s/\S.*//;
                my $var = $1;
                $_ = "${indent}defer func() {\n${indent}\tif err := ${var}.Close(); err != nil {\n${indent}\t\tlog.Printf(\"Failed to close ${var}: %v\", err)\n${indent}\t}\n${indent}}()\n";
            }
            # Fix: variable.Close() (not defer, not in defer block)
            elsif (/^(\s*)(\w+)\.Close\(\)\s*$/ && !/defer/) {
                my $indent = $1;
                my $var = $2;
                $_ = "${indent}if err := ${var}.Close(); err != nil {\n${indent}\tlog.Printf(\"Failed to close ${var}: %v\", err)\n${indent}}\n";
            }
        ' "$file"
    fi
}

# Function to fix rows.Close() calls
fix_rows_close() {
    local file="$1"

    [ ! -f "$file" ] && return

    if grep -q "defer rows\.Close()" "$file" 2>/dev/null; then
        log_fix "Adding error handling for rows.Close() in $(basename $file)" "$file"

        perl -i -pe '
            if (/^\s*defer\s+rows\.Close\(\)\s*$/) {
                my $indent = $&;
                $indent =~ s/\S.*//;
                $_ = "${indent}defer func() {\n${indent}\tif err := rows.Close(); err != nil {\n${indent}\t\tlog.Printf(\"Failed to close rows: %v\", err)\n${indent}\t}\n${indent}}()\n";
            }
        ' "$file"
    fi
}

# Function to fix resp.Body.Close() calls
fix_response_body_close() {
    local file="$1"

    [ ! -f "$file" ] && return

    if grep -q "defer resp\.Body\.Close()" "$file" 2>/dev/null; then
        log_fix "Adding error handling for resp.Body.Close() in $(basename $file)" "$file"

        perl -i -pe '
            if (/^\s*defer\s+resp\.Body\.Close\(\)\s*$/) {
                my $indent = $&;
                $indent =~ s/\S.*//;
                $_ = "${indent}defer func() {\n${indent}\tif err := resp.Body.Close(); err != nil {\n${indent}\t\tlog.Printf(\"Failed to close response body: %v\", err)\n${indent}\t}\n${indent}}()\n";
            }
        ' "$file"
    fi
}

# Main execution
echo "=== Fixing Error Handling Violations ==="
echo ""

# Find all Go files in cmd/agent and cmd/gateway
REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
GO_FILES=$(find "$REPO_ROOT/cmd/agent" "$REPO_ROOT/cmd/gateway" -name "*.go" -type f)

for file in $GO_FILES; do
    fix_close_errors "$file"
    fix_rows_close "$file"
    fix_response_body_close "$file"
done

echo ""
echo "=== Summary ==="
echo "Total fixes applied: $FIXED_COUNT"
echo "Total files modified: ${#MODIFIED_FILES[@]}"
echo ""
echo "Modified files:"
for file in "${MODIFIED_FILES[@]}"; do
    echo "  - $file"
done
