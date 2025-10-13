#!/usr/bin/env python3
"""
Fix remaining syntax errors by reading compiler output and fixing issues.
"""

import re
import subprocess
import sys

def get_syntax_errors():
    """Get list of syntax errors from compiler."""
    try:
        result = subprocess.run(
            ['make', 'build-all'],
            capture_output=True,
            text=True,
            timeout=120
        )
        output = result.stderr

        # Parse errors: file:line:col: syntax error: message
        pattern = r'(cmd/gateway/[^:]+):(\d+):\d+: syntax error: (.+)'
        errors = []
        for match in re.finditer(pattern, output):
            filepath = match.group(1)
            line_num = int(match.group(2))
            message = match.group(3)
            errors.append((filepath, line_num, message))

        return errors
    except Exception as e:
        print(f"Error getting syntax errors: {e}")
        return []

def fix_line(line):
    """Fix a single line with syntax error."""
    # Pattern 1: if err := something() without ; err != nil {
    if re.match(r'^\s*if\s+(err\s*:=|[^;]+\s+:=)\s+.+\)$', line.strip()):
        if '; err != nil {' not in line:
            indent = len(line) - len(line.lstrip())
            content = line.strip()
            return ' ' * indent + content + '; err != nil {\n'

    # Pattern 2: if ... = ... without ; err != nil {
    if re.match(r'^\s*if\s+err\s*=\s+.+$', line.strip()):
        if '; err != nil {' not in line and line.strip().endswith(')'):
            indent = len(line) - len(line.lstrip())
            content = line.strip()
            return ' ' * indent + content + '; err != nil {\n'

    return line

def fix_file(filepath):
    """Fix all syntax errors in a file."""
    try:
        with open(filepath, 'r') as f:
            lines = f.readlines()

        fixed_lines = [fix_line(line) for line in lines]

        # Check if anything changed
        if fixed_lines != lines:
            with open(filepath, 'w') as f:
                f.writelines(fixed_lines)
            return True
        return False
    except Exception as e:
        print(f"Error fixing {filepath}: {e}")
        return False

def main():
    print("Getting syntax errors from compiler...")
    errors = get_syntax_errors()

    if not errors:
        print("No syntax errors found (or compilation succeeded)!")
        return 0

    print(f"Found {len(errors)} syntax errors")

    # Get unique files
    files = set(filepath for filepath, _, _ in errors)
    print(f"Fixing {len(files)} files...")

    fixed_count = 0
    for filepath in files:
        if fix_file(filepath):
            print(f"Fixed: {filepath}")
            fixed_count += 1

    print(f"\nFixed {fixed_count} files")

    # Try building again
    print("\nRunning build test...")
    result = subprocess.run(['make', 'build-all'], capture_output=True, timeout=120)
    if result.returncode == 0:
        print("BUILD SUCCESSFUL!")
        return 0
    else:
        print("Build still has errors - manual inspection needed")
        return 1

if __name__ == '__main__':
    sys.exit(main())
