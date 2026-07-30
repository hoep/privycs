package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Applying a whitelist reloads CrowdSec, and CrowdSec closes its database while
// it reloads, so a ban issued in that window fails with "database is closed".
// The gateway pushes a whitelist sync on every agent reconnect, so most syncs
// used to buy a reload window without changing anything. These tests pin the
// short-circuit that avoids it.

func newParserWriterAt(t *testing.T, path string) *CrowdSecParserWriter {
	t.Helper()
	w := NewCrowdSecParserWriter()
	w.parserPath = path
	return w
}

func TestWhitelistParserUnchanged_TrueWhenContentMatches(t *testing.T) {
	path := filepath.Join(t.TempDir(), "whitelist.yaml")
	w := newParserWriterAt(t, path)

	entries := []WhitelistEntry{{IPAddress: "10.0.0.1"}}
	if err := os.WriteFile(path, []byte(w.generateParserYAML(entries)), 0o644); err != nil {
		t.Fatalf("seed parser file: %v", err)
	}

	if !w.WhitelistParserUnchanged(entries) {
		t.Error("identical entries must be reported as unchanged, otherwise every reconnect reloads CrowdSec")
	}
}

func TestWhitelistParserUnchanged_FalseWhenEntriesDiffer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "whitelist.yaml")
	w := newParserWriterAt(t, path)

	if err := os.WriteFile(path, []byte(w.generateParserYAML(
		[]WhitelistEntry{{IPAddress: "10.0.0.1"}})), 0o644); err != nil {
		t.Fatalf("seed parser file: %v", err)
	}

	// One more address must be written and applied.
	changed := []WhitelistEntry{
		{IPAddress: "10.0.0.1"},
		{IPAddress: "10.0.0.2"},
	}
	if w.WhitelistParserUnchanged(changed) {
		t.Error("an added entry must not be treated as unchanged -- the whitelist would never reach CrowdSec")
	}
}

func TestWhitelistParserUnchanged_FalseWhenFileMissing(t *testing.T) {
	// No file yet: the parser has to be written, and answering "unchanged" would
	// leave the agent with no whitelist at all.
	w := newParserWriterAt(t, filepath.Join(t.TempDir(), "absent.yaml"))
	if w.WhitelistParserUnchanged([]WhitelistEntry{{IPAddress: "10.0.0.1"}}) {
		t.Error("a missing parser file must never count as unchanged")
	}
}

func TestWhitelistParserUnchanged_FalseWhenFileIsUnreadable(t *testing.T) {
	// Any read failure has to fall back to writing. A stale whitelist keeps a
	// legitimate peer banned, which is worse than one superfluous reload.
	dir := t.TempDir()
	if w := newParserWriterAt(t, dir); w.WhitelistParserUnchanged(nil) {
		t.Error("an unreadable path must not count as unchanged")
	}
}
