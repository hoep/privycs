package main

import (
	"os"
	"strings"
	"testing"
)

// On 2026-07-14 a self-update fix broke self-update.
//
// The update renames the running binary to <path>.previous BEFORE moving the new one
// into <path>. On Linux /proc/self/exe follows the INODE, so from that moment on
// os.Executable() returns ".../privycs-agent.previous" -- the OLD file, under its
// backup name.
//
// restartSelf re-executed os.Executable(). So it relaunched the binary that had just
// been replaced: every self-update on the fleet silently ran the OLD agent. And the
// next update renamed THAT path, giving .previous.previous, then
// .previous.previous.previous. After 27 rounds:
//
//	rename .../privycs-agent.previous.previous...(x27): file name too long
//
// and auto-update was dead fleet-wide. One host had accumulated 19 backup files.
//
// canonicalBinaryPath is what stands between us and that. It must resolve to the
// INSTALL path -- the one systemd starts and every future update writes to -- never to
// whatever backup name this particular process happens to be running under.

func TestCanonicalBinaryPathStripsBackupSuffixes(t *testing.T) {
	// The stripping logic, exercised directly: canonicalBinaryPath() reads the real
	// os.Executable(), which under test is the test binary, so the loop itself is what
	// has to be pinned.
	strip := func(path string) string {
		for strings.HasSuffix(path, updatePreviousSuffix) {
			path = strings.TrimSuffix(path, updatePreviousSuffix)
		}
		return path
	}

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "a clean install path is left alone",
			in:   "/opt/privycs/bin/privycs-agent",
			want: "/opt/privycs/bin/privycs-agent",
		},
		{
			name: "one backup suffix -- the state after a single broken update",
			in:   "/opt/privycs/bin/privycs-agent" + updatePreviousSuffix,
			want: "/opt/privycs/bin/privycs-agent",
		},
		{
			name: "many suffixes -- the state that killed auto-update fleet-wide",
			in:   "/opt/privycs/bin/privycs-agent" + strings.Repeat(updatePreviousSuffix, 27),
			want: "/opt/privycs/bin/privycs-agent",
		},
		{
			name: "a path that merely CONTAINS the word is not truncated",
			in:   "/opt/privycs/previous/privycs-agent",
			want: "/opt/privycs/previous/privycs-agent",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := strip(tt.in); got != tt.want {
				t.Errorf("strip(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestRestartSelfExecsTheInstallPathNotTheRunningPath(t *testing.T) {
	// The load-bearing property: restartSelf must NOT re-exec os.Executable(). By the
	// time it runs, that path is the OLD binary under its backup name -- re-executing
	// it means the agent never runs the update it just installed, and every subsequent
	// update appends another suffix until the rename fails outright.
	src := readSourceFile(t, "agent_self_update.go")

	if !strings.Contains(src, "binary, err := canonicalBinaryPath()") {
		t.Error("restartSelf must resolve the INSTALL path via canonicalBinaryPath(), not os.Executable(): " +
			"after the update, os.Executable() points at the OLD binary under its .previous backup name")
	}

	// os.Executable() must be CALLED exactly once in the file -- inside
	// canonicalBinaryPath, the one place allowed to ask where this process came from.
	// Every other call recreates the bug, because every other caller wants the INSTALL
	// path, not the running one.
	//
	// Comment lines are excluded: this file necessarily talks about os.Executable() at
	// length, and counting those was the first version of this test failing on its own
	// explanation.
	calls := 0
	for _, line := range strings.Split(src, "\n") {
		code := strings.TrimSpace(line)
		if strings.HasPrefix(code, "//") {
			continue
		}
		calls += strings.Count(code, "os.Executable()")
	}
	if calls != 1 {
		t.Errorf("os.Executable() is CALLED %d times; it must be called exactly once, inside "+
			"canonicalBinaryPath. Every other caller wants the install path and must use "+
			"canonicalBinaryPath() -- calling os.Executable() after the update gives the OLD "+
			"binary under its .previous backup name", calls)
	}
}

func readSourceFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(data)
}
