#!/usr/bin/env python3
"""
Fix syntax errors introduced by automated sed replacements.
Specifically fixes: if err := function() \n to: if err := function(); err != nil { \n
"""

import os
import re
import sys
from pathlib import Path

def fix_syntax_in_file(filepath):
    """Fix syntax errors in a single Go file."""
    with open(filepath, 'r', encoding='utf-8') as f:
        lines = f.readlines()

    fixed_lines = []
    fixes_count = 0
    i = 0

    while i < len(lines):
        line = lines[i]

        # Pattern: if err := someFunction(...) at end of line (missing ; err != nil {)
        # Look for lines that end with ) and next line is indented (likely inside if block)
        if re.match(r'^\s*if err := .*\)$', line.strip()):
            # Check if line ends with ) but not ); err != nil {
            if not re.search(r'\);\s*err\s*!=\s*nil\s*\{', line):
                # This needs fixing
                indent = len(line) - len(line.lstrip())
                func_call = line.strip()[8:]  # Remove "if err :="
                fixed_line = ' ' * indent + f'if err := {func_call}; err != nil {{\n'
                fixed_lines.append(fixed_line)
                fixes_count += 1
                i += 1
                continue

        fixed_lines.append(line)
        i += 1

    if fixes_count > 0:
        with open(filepath, 'w', encoding='utf-8') as f:
            f.writelines(fixed_lines)
        print(f"Fixed {fixes_count} errors in {filepath}")
        return fixes_count

    return 0

def main():
    gateway_dir = Path('cmd/gateway')

    if not gateway_dir.exists():
        print(f"Error: {gateway_dir} not found")
        sys.exit(1)

    total_fixes = 0
    files_fixed = 0

    for go_file in gateway_dir.glob('*.go'):
        fixes = fix_syntax_in_file(go_file)
        if fixes > 0:
            total_fixes += fixes
            files_fixed += 1

    print(f"\nSummary:")
    print(f"Files fixed: {files_fixed}")
    print(f"Total errors fixed: {total_fixes}")

    return 0

if __name__ == '__main__':
    sys.exit(main())
