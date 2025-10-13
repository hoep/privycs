#!/usr/bin/env python3
"""Fix syntax errors in a single file by properly handling if err := patterns."""

import re
import sys

def fix_file(filepath):
    """Fix all syntax errors in the specified file."""
    with open(filepath, 'r') as f:
        lines = f.readlines()

    fixed_lines = []
    i = 0
    fixes = 0

    while i < len(lines):
        line = lines[i]

        # Look for: if err := something() OR if err = something() at end of line
        # Without ; err != nil {
        if re.match(r'^\s*if\s+err\s*(:=|=)\s+', line):
            # Check if it already has ; err != nil {
            if '; err != nil {' not in line and line.rstrip().endswith(')'):
                # This needs fixing - add ; err != nil {
                fixed_line = line.rstrip() + '; err != nil {\n'
                fixed_lines.append(fixed_line)
                fixes += 1
                i += 1
                continue

        fixed_lines.append(line)
        i += 1

    if fixes > 0:
        with open(filepath, 'w') as f:
            f.writelines(fixed_lines)
        print(f"Fixed {fixes} syntax errors in {filepath}")
        return fixes

    print(f"No fixes needed in {filepath}")
    return 0

if __name__ == '__main__':
    if len(sys.argv) != 2:
        print("Usage: python3 fix_single_file.py <filepath>")
        sys.exit(1)

    filepath = sys.argv[1]
    fixes = fix_file(filepath)
    sys.exit(0 if fixes >= 0 else 1)
