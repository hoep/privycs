package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Uc10CrowdParseStrPtr returns a pointer to the given string.
func Uc10CrowdParseStrPtr(s string) *string { return &s }

// ---------------------------------------------------------------------------
// NewCrowdSecParserWriter / GetParserPath (pure)
// ---------------------------------------------------------------------------

func TestUc10CrowdParseNewAndGetPath(t *testing.T) {
	w := NewCrowdSecParserWriter()
	if w == nil {
		t.Fatal("expected non-nil writer")
	}
	want := filepath.Join(parserDir, parserFileName)
	if got := w.GetParserPath(); got != want {
		t.Fatalf("GetParserPath = %q, want %q", got, want)
	}
}

// ---------------------------------------------------------------------------
// escapeYAMLString (pure)
// ---------------------------------------------------------------------------

func TestUc10CrowdParseEscapeYAMLString(t *testing.T) {
	w := NewCrowdSecParserWriter()

	// newline -> space, quote -> single quote, CR removed
	got := w.escapeYAMLString("line1\nline2\"q\"\rtail")
	if strings.Contains(got, "\n") || strings.Contains(got, "\r") {
		t.Fatalf("expected newlines/CR removed, got %q", got)
	}
	if strings.Contains(got, "\"") {
		t.Fatalf("expected double quotes replaced, got %q", got)
	}
	if got != "line1 line2'q'tail" {
		t.Fatalf("unexpected escape result: %q", got)
	}

	// short string unchanged
	if got := w.escapeYAMLString("simple"); got != "simple" {
		t.Fatalf("short string mutated: %q", got)
	}

	// long string truncated to 97 + "..."
	long := strings.Repeat("a", 150)
	trunc := w.escapeYAMLString(long)
	if len(trunc) != 100 {
		t.Fatalf("expected truncated length 100, got %d", len(trunc))
	}
	if !strings.HasSuffix(trunc, "...") {
		t.Fatalf("expected trailing ellipsis, got %q", trunc)
	}

	// exactly 100 chars -> not truncated (boundary)
	exact := strings.Repeat("b", 100)
	if got := w.escapeYAMLString(exact); got != exact {
		t.Fatalf("100-char string should be unchanged, got len %d", len(got))
	}

	// empty string
	if got := w.escapeYAMLString(""); got != "" {
		t.Fatalf("empty string should stay empty, got %q", got)
	}
}

// ---------------------------------------------------------------------------
// generateParserYAML (pure)
// ---------------------------------------------------------------------------

func TestUc10CrowdParseGenerateYAMLEmpty(t *testing.T) {
	w := NewCrowdSecParserWriter()
	out := w.generateParserYAML(nil)

	for _, must := range []string{
		"name: privycs/whitelist",
		"description:",
		"whitelist:",
		"# Entries: 0",
		"255.255.255.255",
		"onsuccess: next_stage",
	} {
		if !strings.Contains(out, must) {
			t.Fatalf("empty YAML missing %q\n%s", must, out)
		}
	}
	if strings.Contains(out, "IpInRange") {
		t.Fatalf("empty whitelist should not contain IpInRange expressions")
	}
}

func TestUc10CrowdParseGenerateYAMLEntries(t *testing.T) {
	w := NewCrowdSecParserWriter()
	entries := []WhitelistEntry{
		{CIDRNotation: "10.0.0.0/24", Reason: Uc10CrowdParseStrPtr("office net")},
		{CIDRNotation: "192.168.1.5/32"},                                  // nil reason -> default
		{CIDRNotation: "172.16.0.0/16", Reason: Uc10CrowdParseStrPtr("")}, // empty reason -> default
	}
	out := w.generateParserYAML(entries)

	if !strings.Contains(out, "# Entries: 3") {
		t.Fatalf("expected entry count 3\n%s", out)
	}
	for _, cidr := range []string{"10.0.0.0/24", "192.168.1.5/32", "172.16.0.0/16"} {
		if !strings.Contains(out, "IpInRange(evt.Meta.source_ip, '"+cidr+"')") {
			t.Fatalf("missing IpInRange expression for %s\n%s", cidr, out)
		}
	}
	if !strings.Contains(out, "# office net") {
		t.Fatalf("expected custom reason comment\n%s", out)
	}
	if !strings.Contains(out, "# Whitelisted by admin") {
		t.Fatalf("expected default reason comment for nil/empty reason\n%s", out)
	}
	if strings.Contains(out, "255.255.255.255") {
		t.Fatalf("non-empty whitelist should not contain the empty sentinel")
	}
}

// ---------------------------------------------------------------------------
// writeParserFile (execCommand-backed) -- run mv/chmod on paths WE own,
// no sudo, entirely within a temp dir. Success + error branches.
// ---------------------------------------------------------------------------

func TestUc10CrowdParseWriteParserFileSuccess(t *testing.T) {
	dir := t.TempDir()
	w := &CrowdSecParserWriter{parserPath: filepath.Join(dir, "privycs-whitelist.yaml")}

	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// Execute mv/chmod directly (no sudo) against our temp paths.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command(name, args...)
	}

	content := "name: privycs/whitelist\ndescription: x\nwhitelist:\n"
	if err := w.writeParserFile(content); err != nil {
		t.Fatalf("writeParserFile returned error: %v", err)
	}

	got, err := os.ReadFile(w.parserPath)
	if err != nil {
		t.Fatalf("parser file not written: %v", err)
	}
	if string(got) != content {
		t.Fatalf("parser file content mismatch: %q", string(got))
	}
}

func TestUc10CrowdParseWriteParserFileError(t *testing.T) {
	dir := t.TempDir()
	w := &CrowdSecParserWriter{parserPath: filepath.Join(dir, "out.yaml")}

	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// mv command fails -> writeParserFile must return an error.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	if err := w.writeParserFile("body"); err == nil {
		t.Fatal("expected error when mv fails, got nil")
	}
}

// ---------------------------------------------------------------------------
// VerifyParser (file-backed via struct parserPath)
// ---------------------------------------------------------------------------

func TestUc10CrowdParseVerifyParser(t *testing.T) {
	dir := t.TempDir()

	// valid file
	valid := filepath.Join(dir, "valid.yaml")
	if err := os.WriteFile(valid, []byte("name: x\ndescription: y\nwhitelist:\n"), 0600); err != nil {
		t.Fatal(err)
	}
	w := &CrowdSecParserWriter{parserPath: valid}
	ok, err := w.VerifyParser("valid.yaml")
	if err != nil || !ok {
		t.Fatalf("expected valid parser to verify, ok=%v err=%v", ok, err)
	}

	// missing required field
	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, []byte("name: x\n"), 0600); err != nil {
		t.Fatal(err)
	}
	wb := &CrowdSecParserWriter{parserPath: bad}
	if ok, err := wb.VerifyParser("bad.yaml"); ok || err == nil {
		t.Fatalf("expected missing-field failure, ok=%v err=%v", ok, err)
	}

	// non-existent file
	wn := &CrowdSecParserWriter{parserPath: filepath.Join(dir, "nope.yaml")}
	if ok, err := wn.VerifyParser("nope.yaml"); ok || err == nil {
		t.Fatalf("expected not-found failure, ok=%v err=%v", ok, err)
	}
}

// ---------------------------------------------------------------------------
// RemoveParser (file-backed via struct parserPath)
// ---------------------------------------------------------------------------

func TestUc10CrowdParseRemoveParser(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rm.yaml")
	if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	w := &CrowdSecParserWriter{parserPath: path}

	if err := w.RemoveParser(); err != nil {
		t.Fatalf("RemoveParser on existing file: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("file should be gone, stat err=%v", err)
	}

	// removing an already-absent file is a no-op (nil)
	if err := w.RemoveParser(); err != nil {
		t.Fatalf("RemoveParser on absent file should be nil, got %v", err)
	}
}
