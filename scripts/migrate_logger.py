#!/usr/bin/env python3
"""
Migrate log.Printf/Println/Fatalf to pkg/logger in cmd/gateway/*.go files.

Mapping:
  log.Printf("ERROR: ...")     -> logger.Error("...")
  log.Printf("ERROR ...")      -> logger.Error("...")
  log.Printf("[ERROR] ...")    -> logger.Error("...")
  log.Printf("WARNING: ...")   -> logger.Warning("...")
  log.Printf("WARN: ...")      -> logger.Warning("...")
  log.Printf("WARN ...")       -> logger.Warning("...")
  log.Printf("DEBUG: ...")     -> logger.Debug("...")
  log.Printf("DEBUG ...")      -> logger.Debug("...")
  log.Printf("INFO: ...")      -> logger.Info("...")
  log.Printf("INFO ...")       -> logger.Info("...")
  log.Printf("SUCCESS: ...")   -> logger.Info("...")
  log.Printf(...)              -> logger.Info(...)  (no prefix)
  log.Println(...)             -> logger.Info(...)
  log.Fatalf(...)              -> logger.Error(...)

Also updates imports: removes "log" (if no longer needed), adds logger import.
"""

import os
import re
import sys
from pathlib import Path

GATEWAY_DIR = Path(__file__).parent.parent / "cmd" / "gateway"
LOGGER_IMPORT = '"github.com/hoep/privycs/pkg/logger"'

# Prefix patterns to strip and their target log levels
# Order matters: longer prefixes first to avoid partial matches
PREFIX_MAP = [
    # ERROR variants
    (r'log\.Printf\("\[ERROR\]\s*', 'logger.Error("'),
    (r'log\.Printf\("ERROR:\s*', 'logger.Error("'),
    (r'log\.Printf\("ERROR\s+', 'logger.Error("'),
    (r'log\.Printf\("\[error\]\s*', 'logger.Error("'),
    # WARNING variants
    (r'log\.Printf\("\[WARNING\]\s*', 'logger.Warning("'),
    (r'log\.Printf\("WARNING:\s*', 'logger.Warning("'),
    (r'log\.Printf\("WARNING\s+', 'logger.Warning("'),
    (r'log\.Printf\("\[WARN\]\s*', 'logger.Warning("'),
    (r'log\.Printf\("WARN:\s*', 'logger.Warning("'),
    (r'log\.Printf\("WARN\s+', 'logger.Warning("'),
    (r'log\.Printf\("Warning:\s*', 'logger.Warning("'),
    # DEBUG variants
    (r'log\.Printf\("\[DEBUG\]\s*', 'logger.Debug("'),
    (r'log\.Printf\("DEBUG:\s*', 'logger.Debug("'),
    (r'log\.Printf\("DEBUG\s+', 'logger.Debug("'),
    (r'log\.Printf\("\[debug\]\s*', 'logger.Debug("'),
    # INFO variants
    (r'log\.Printf\("\[INFO\]\s*', 'logger.Info("'),
    (r'log\.Printf\("INFO:\s*', 'logger.Info("'),
    (r'log\.Printf\("INFO\s+', 'logger.Info("'),
    # SUCCESS -> Info
    (r'log\.Printf\("SUCCESS:\s*', 'logger.Info("'),
    (r'log\.Printf\("SUCCESS\s+', 'logger.Info("'),
]

# Simple replacements (no prefix stripping needed)
SIMPLE_MAP = [
    ('log.Println(', 'logger.Info('),
    ('log.Fatalf(', 'logger.Error('),
]

def migrate_file(filepath):
    """Migrate a single Go file. Returns (changed, replacements_count)."""
    with open(filepath, 'r') as f:
        original = f.read()

    content = original
    count = 0

    # Apply prefix-stripping replacements (regex)
    for pattern, replacement in PREFIX_MAP:
        new_content = re.sub(pattern, replacement, content)
        if new_content != content:
            count += content.count(re.search(pattern, content).group()) if re.search(pattern, content) else 0
            # Count actual replacements
            c = len(re.findall(pattern, content))
            count += c
            content = new_content

    # Remaining log.Printf with no recognized prefix -> logger.Info
    remaining_pattern = r'log\.Printf\('
    remaining_count = len(re.findall(remaining_pattern, content))
    if remaining_count > 0:
        content = re.sub(remaining_pattern, 'logger.Info(', content)
        count += remaining_count

    # Simple replacements
    for old, new in SIMPLE_MAP:
        c = content.count(old)
        if c > 0:
            content = content.replace(old, new)
            count += c

    if content == original:
        return False, 0

    # Update imports
    content = update_imports(content)

    with open(filepath, 'w') as f:
        f.write(content)

    return True, count


def update_imports(content):
    """Add logger import and remove 'log' import if no longer used."""

    # Check if logger import already exists
    has_logger_import = LOGGER_IMPORT in content

    # Check if "log" is still used for anything other than logger
    # After migration, "log" should only appear in import or as "logger"
    uses_log_directly = False
    for line in content.split('\n'):
        stripped = line.strip()
        # Skip import lines and comments
        if stripped.startswith('//') or stripped.startswith('"log"') or stripped.startswith('log "'):
            continue
        # Check for direct log.X usage (not logger.X)
        if re.search(r'\blog\.(New|Printf|Println|Fatalf|SetOutput|SetFlags|SetPrefix|Writer|Default)\b', stripped):
            uses_log_directly = True
            break

    if not has_logger_import:
        # Add logger import
        # Find the import block
        import_match = re.search(r'(import\s*\()', content)
        if import_match:
            insert_pos = import_match.end()
            content = content[:insert_pos] + '\n\t' + LOGGER_IMPORT + content[insert_pos:]

    if not uses_log_directly:
        # Remove "log" import line
        # Handle both: "log" and standalone "log"
        content = re.sub(r'\n\t"log"\n', '\n', content)
        # Also handle: "log" as the only import
        content = re.sub(r'\n\t"log"$', '', content, flags=re.MULTILINE)

    return content


def main():
    dry_run = '--dry-run' in sys.argv

    files = sorted(GATEWAY_DIR.glob('*.go'))
    total_files = 0
    total_replacements = 0
    skipped = []

    for filepath in files:
        # Skip test files for now
        if filepath.name.endswith('_test.go'):
            continue

        if dry_run:
            with open(filepath, 'r') as f:
                content = f.read()
            has_log = 'log.Printf' in content or 'log.Println' in content or 'log.Fatalf' in content
            if has_log:
                count = content.count('log.Printf') + content.count('log.Println') + content.count('log.Fatalf')
                print(f"  {filepath.name}: {count} replacements")
                total_replacements += count
                total_files += 1
            continue

        changed, count = migrate_file(filepath)
        if changed:
            print(f"  {filepath.name}: {count} replacements")
            total_files += 1
            total_replacements += count

    prefix = "[DRY RUN] " if dry_run else ""
    print(f"\n{prefix}Migrated {total_replacements} log calls in {total_files} files")


if __name__ == '__main__':
    main()
