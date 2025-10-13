#!/usr/bin/env python3
"""
Fix respondJSON return value errors and unused imports
"""
import re
import sys

def fix_latency_monitor(content):
    """Fix latency_monitor.go - remove if statement wrapper around respondJSON"""
    # Pattern: if err := lm.respondJSON(w, response); err != nil {
    #     log.Printf("Error encoding latency response: %v", err)
    #     http.Error(w, "Internal server error", http.StatusInternalServerError)
    #     return
    # }

    pattern = r'\tif err := lm\.respondJSON\(w, response\); err != nil \{\n\t\tlog\.Printf\("Error encoding latency response: %v", err\)\n\t\thttp\.Error\(w, "Internal server error", http\.StatusInternalServerError\)\n\t\treturn\n\t\}'
    replacement = '\tlm.respondJSON(w, response)'

    content = re.sub(pattern, replacement, content)
    return content

def fix_totp_api(content):
    """Fix totp_api.go - remove if statement wrappers around respondJSON"""

    # Pattern 1: if err := api.respondJSON(w, TOTPResponse{...}); err != nil { log.Printf(...) }
    # Line 339-344
    pattern1 = r'\t\tif err := api\.respondJSON\(w, TOTPResponse\{\n\t\t\tSuccess: false,\n\t\t\tMessage: "TOTP code is required",\n\t\t\}\); err != nil \{\n\t\t\tlog\.Printf\("ERROR: Failed to encode TOTP error response: %v", err\)\n\t\t\}'
    replacement1 = '\t\tapi.respondJSON(w, TOTPResponse{\n\t\t\tSuccess: false,\n\t\t\tMessage: "TOTP code is required",\n\t\t})'
    content = re.sub(pattern1, replacement1, content)

    # Pattern 2: if encErr := api.respondJSON(w, TOTPResponse{...}); encErr != nil { log.Printf(...) }
    # Lines 386-391, 398-403
    pattern2 = r'\t\tif encErr := api\.respondJSON\(w, TOTPResponse\{\n\t\t\tSuccess: false,\n\t\t\tMessage: "TOTP validation failed",\n\t\t\}\); encErr != nil \{\n\t\t\tlog\.Printf\("ERROR: Failed to encode TOTP validation error response: %v", encErr\)\n\t\t\}'
    replacement2 = '\t\tapi.respondJSON(w, TOTPResponse{\n\t\t\tSuccess: false,\n\t\t\tMessage: "TOTP validation failed",\n\t\t})'
    content = re.sub(pattern2, replacement2, content)

    pattern3 = r'\t\tif encErr := api\.respondJSON\(w, TOTPResponse\{\n\t\t\tSuccess: false,\n\t\t\tMessage: "Invalid TOTP code",\n\t\t\}\); encErr != nil \{\n\t\t\tlog\.Printf\("ERROR: Failed to encode invalid TOTP code response: %v", encErr\)\n\t\t\}'
    replacement3 = '\t\tapi.respondJSON(w, TOTPResponse{\n\t\t\tSuccess: false,\n\t\t\tMessage: "Invalid TOTP code",\n\t\t})'
    content = re.sub(pattern3, replacement3, content)

    # Pattern 4: Backup code patterns (lines 458-462, 505-510, 517-522)
    pattern4 = r'\t\tif err := api\.respondJSON\(w, TOTPResponse\{\n\t\t\tSuccess: false,\n\t\t\tMessage: "Backup code is required",\n\t\t\}\); err != nil \{\n\t\t\tlog\.Printf\("ERROR: Failed to encode backup code error response: %v", err\)\n\t\t\}'
    replacement4 = '\t\tapi.respondJSON(w, TOTPResponse{\n\t\t\tSuccess: false,\n\t\t\tMessage: "Backup code is required",\n\t\t})'
    content = re.sub(pattern4, replacement4, content)

    pattern5 = r'\t\tif encErr := api\.respondJSON\(w, TOTPResponse\{\n\t\t\tSuccess: false,\n\t\t\tMessage: "Backup code validation failed",\n\t\t\}\); encErr != nil \{\n\t\t\tlog\.Printf\("ERROR: Failed to encode backup code validation error response: %v", encErr\)\n\t\t\}'
    replacement5 = '\t\tapi.respondJSON(w, TOTPResponse{\n\t\t\tSuccess: false,\n\t\t\tMessage: "Backup code validation failed",\n\t\t})'
    content = re.sub(pattern5, replacement5, content)

    pattern6 = r'\t\tif encErr := api\.respondJSON\(w, TOTPResponse\{\n\t\t\tSuccess: false,\n\t\t\tMessage: "Invalid backup code",\n\t\t\}\); encErr != nil \{\n\t\t\tlog\.Printf\("ERROR: Failed to encode invalid backup code response: %v", encErr\)\n\t\t\}'
    replacement6 = '\t\tapi.respondJSON(w, TOTPResponse{\n\t\t\tSuccess: false,\n\t\t\tMessage: "Invalid backup code",\n\t\t})'
    content = re.sub(pattern6, replacement6, content)

    return content

def remove_unused_encoding_json(content):
    """Remove unused encoding/json import"""
    # Pattern: import block with encoding/json
    pattern = r'import \(\n\t"encoding/json"\n\t'
    replacement = 'import (\n\t'
    content = re.sub(pattern, replacement, content)
    return content

def main():
    files_to_fix = {
        'cmd/gateway/latency_monitor.go': fix_latency_monitor,
        'cmd/gateway/totp_api.go': fix_totp_api,
        'cmd/gateway/bandwidth_api.go': remove_unused_encoding_json,
        'cmd/gateway/connected_clients_history_api.go': remove_unused_encoding_json,
        'cmd/gateway/dns_lookup.go': remove_unused_encoding_json,
    }

    for filepath, fix_func in files_to_fix.items():
        print(f"Fixing {filepath}...")
        try:
            with open(filepath, 'r') as f:
                content = f.read()

            original_content = content
            content = fix_func(content)

            if content != original_content:
                with open(filepath, 'w') as f:
                    f.write(content)
                print(f"  ✓ Fixed {filepath}")
            else:
                print(f"  - No changes needed for {filepath}")

        except Exception as e:
            print(f"  ✗ Error fixing {filepath}: {e}", file=sys.stderr)
            return 1

    print("\nAll files processed successfully!")
    return 0

if __name__ == '__main__':
    sys.exit(main())
