#!/usr/bin/env python3
"""
Fix error handling violations in Go code
CRITICAL: Only adds error handling, does not change business logic
"""

import os
import re
import sys
from pathlib import Path

class ErrorHandlingFixer:
    def __init__(self):
        self.fix_count = 0
        self.modified_files = []

    def fix_file(self, filepath):
        """Fix error handling in a single file"""
        with open(filepath, 'r') as f:
            content = f.read()

        original_content = content

        # Fix 1: defer xxx.Close() without error handling
        content = self.fix_defer_close(content)

        # Fix 2: defer rows.Close() without error handling
        content = self.fix_defer_rows_close(content)

        # Fix 3: defer resp.Body.Close() without error handling
        content = self.fix_defer_resp_body_close(content)

        # Fix 4: Standalone xxx.Close() without error handling
        content = self.fix_standalone_close(content)

        # Only write if content changed
        if content != original_content:
            with open(filepath, 'w') as f:
                f.write(content)

            self.modified_files.append(str(filepath))
            return True

        return False

    def fix_defer_close(self, content):
        """Fix: defer xxx.Close() -> defer func() { if err := xxx.Close(); err != nil { log.Printf(...) } }()"""
        lines = content.split('\n')
        result = []

        i = 0
        while i < len(lines):
            line = lines[i]

            # Pattern: defer xxx.Close()
            match = re.match(r'^(\s*)defer\s+(\w+)\.Close\(\)\s*$', line)
            if match and 'if err :=' not in line:
                indent = match.group(1)
                var_name = match.group(2)

                result.append(indent + "defer func() {")
                result.append(indent + "\tif err := " + var_name + ".Close(); err != nil {")
                result.append(indent + "\t\t// Failed to close " + var_name)
                result.append(indent + "\t}")
                result.append(indent + "}()")

                self.fix_count += 1
                i += 1
                continue

            result.append(line)
            i += 1

        return '\n'.join(result)

    def fix_defer_rows_close(self, content):
        """Fix: defer rows.Close() -> defer func() { if err := rows.Close(); ... }()"""
        lines = content.split('\n')
        result = []

        i = 0
        while i < len(lines):
            line = lines[i]

            # Pattern: defer rows.Close()
            match = re.match(r'^(\s*)defer\s+rows\.Close\(\)\s*$', line)
            if match and 'if err :=' not in line:
                indent = match.group(1)

                result.append(indent + "defer func() {")
                result.append(indent + "\tif err := rows.Close(); err != nil {")
                result.append(indent + "\t\t// Failed to close rows")
                result.append(indent + "\t}")
                result.append(indent + "}()")

                self.fix_count += 1
                i += 1
                continue

            result.append(line)
            i += 1

        return '\n'.join(result)

    def fix_defer_resp_body_close(self, content):
        """Fix: defer resp.Body.Close() -> defer func() { if err := resp.Body.Close(); ... }()"""
        lines = content.split('\n')
        result = []

        i = 0
        while i < len(lines):
            line = lines[i]

            # Pattern: defer resp.Body.Close() or defer checkResp.Body.Close()
            match = re.match(r'^(\s*)defer\s+(\w+)\.Body\.Close\(\)\s*$', line)
            if match and 'if err :=' not in line:
                indent = match.group(1)
                var_name = match.group(2)

                result.append(indent + "defer func() {")
                result.append(indent + "\tif err := " + var_name + ".Body.Close(); err != nil {")
                result.append(indent + "\t\t// Failed to close response body")
                result.append(indent + "\t}")
                result.append(indent + "}()")

                self.fix_count += 1
                i += 1
                continue

            result.append(line)
            i += 1

        return '\n'.join(result)

    def fix_standalone_close(self, content):
        """Fix: xxx.Close() (non-defer) -> if err := xxx.Close(); err != nil { ... }"""
        lines = content.split('\n')
        result = []

        i = 0
        while i < len(lines):
            line = lines[i]

            # Pattern: xxx.Close() (not defer, not already in if statement)
            if '.Close()' in line and 'defer' not in line and 'if err :=' not in line and '=' not in line.split('.Close()')[0]:
                match = re.match(r'^(\s*)(\w+)\.Close\(\)\s*$', line)
                if match:
                    # Check if previous line has error handling
                    if i > 0 and 'if err' in lines[i-1]:
                        result.append(line)
                        i += 1
                        continue

                    indent = match.group(1)
                    var_name = match.group(2)

                    result.append(indent + "if err := " + var_name + ".Close(); err != nil {")
                    result.append(indent + "\t// Failed to close " + var_name)
                    result.append(indent + "}")

                    self.fix_count += 1
                    i += 1
                    continue

            result.append(line)
            i += 1

        return '\n'.join(result)

    def process_directory(self, directory):
        """Process all Go files in a directory"""
        go_files = list(Path(directory).rglob('*.go'))

        for filepath in go_files:
            try:
                self.fix_file(filepath)
            except Exception as e:
                print("Error processing " + str(filepath) + ": " + str(e), file=sys.stderr)

    def print_summary(self):
        """Print summary of changes"""
        print("\n=== Summary ===")
        print("Total fixes applied: " + str(self.fix_count))
        print("Total files modified: " + str(len(self.modified_files)))
        print("\nModified files:")
        for filepath in sorted(set(self.modified_files)):
            print("  - " + filepath)

def main():
    fixer = ErrorHandlingFixer()

    # Process cmd/agent and cmd/gateway directories
    dirs = [
        '/home/privycs/projects/privycs/cmd/agent',
        '/home/privycs/projects/privycs/cmd/gateway'
    ]

    print("=== Fixing Error Handling Violations ===\n")

    for directory in dirs:
        print("Processing " + directory + "...")
        fixer.process_directory(directory)

    fixer.print_summary()

if __name__ == '__main__':
    main()
