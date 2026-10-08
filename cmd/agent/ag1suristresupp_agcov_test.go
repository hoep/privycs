package main

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Helpers (prefixed AG1SuriStreSupp to avoid collisions with other
// *_agcov_test.go files in package main). All three swapped vars are process
// globals -- callers must NOT run in parallel, and must restore via
// t.Cleanup (done here).
// ---------------------------------------------------------------------------

func ag1SuriStreSuppSwapAll(
	t *testing.T,
	execFn func(name string, args ...string) *exec.Cmd,
	readFn func(path string) ([]byte, error),
	writeFn func(path string, data []byte, perm os.FileMode) error,
) {
	t.Helper()
	origExec := execCommand
	origRead := readFileWithSudo
	origWrite := writeFileWithSudo
	t.Cleanup(func() {
		execCommand = origExec
		readFileWithSudo = origRead
		writeFileWithSudo = origWrite
	})
	if execFn != nil {
		execCommand = execFn
	}
	if readFn != nil {
		readFileWithSudo = readFn
	}
	if writeFn != nil {
		writeFileWithSudo = writeFn
	}
}

// ag1SuriStreSuppOKCmd returns a *exec.Cmd guaranteed to succeed (exit 0).
func ag1SuriStreSuppOKCmd() *exec.Cmd { return exec.Command("true") }

// ---------------------------------------------------------------------------
// ensureSuricataStreamEventSuppression
// ---------------------------------------------------------------------------

// Suricata not installed -> the function must return immediately without
// touching readFileWithSudo/writeFileWithSudo at all.
func TestAG1SuriStreSuppEnsureNotInstalled(t *testing.T) {
	readCalls := 0
	ag1SuriStreSuppSwapAll(t,
		func(name string, args ...string) *exec.Cmd { return exec.Command("false") },
		func(path string) ([]byte, error) { readCalls++; return nil, errors.New("should not be called") },
		nil,
	)

	ensureSuricataStreamEventSuppression()

	if readCalls != 0 {
		t.Errorf("expected readFileWithSudo not to be called when Suricata is not installed, got %d call(s)", readCalls)
	}
}

// Suricata installed, threshold-file already active in yaml, and the block
// content changes (first-time write) -> a USR2 reload is issued, but NOT a
// full systemctl restart (that path is reserved for yaml activation).
func TestAG1SuriStreSuppEnsureReloadOnBlockChange(t *testing.T) {
	var execLog []string
	execFn := func(name string, args ...string) *exec.Cmd {
		execLog = append(execLog, name+" "+strings.Join(args, " "))
		if name == "which" {
			return ag1SuriStreSuppOKCmd() // isSuricataInstalled() -> true
		}
		return ag1SuriStreSuppOKCmd() // systemctl/killall succeed harmlessly
	}
	readFn := func(path string) ([]byte, error) {
		if path == suricataConfigPath {
			// Already uncommented -> activateThresholdFile() is a no-op.
			return []byte("threshold-file: /etc/suricata/threshold.config\n"), nil
		}
		// Threshold config starts empty -> writeStreamSuppressBlock() changes it.
		return nil, errors.New("no such file")
	}
	writeCalls := 0
	writeFn := func(path string, data []byte, perm os.FileMode) error {
		writeCalls++
		return nil
	}
	ag1SuriStreSuppSwapAll(t, execFn, readFn, writeFn)

	ensureSuricataStreamEventSuppression()

	if writeCalls != 1 {
		t.Errorf("expected exactly 1 write (threshold.config only), got %d", writeCalls)
	}
	foundReload, foundRestart := false, false
	for _, c := range execLog {
		if strings.Contains(c, "killall") && strings.Contains(c, "USR2") {
			foundReload = true
		}
		if strings.Contains(c, "systemctl restart suricata") {
			foundRestart = true
		}
	}
	if !foundReload {
		t.Errorf("expected a killall -USR2 suricata reload, exec log: %v", execLog)
	}
	if foundRestart {
		t.Errorf("did not expect a systemctl restart, exec log: %v", execLog)
	}
}

// Suricata installed, threshold-file directive is still commented in yaml
// -> activateThresholdFile() changes the yaml, which requires a full
// systemctl restart (not just a reload).
func TestAG1SuriStreSuppEnsureRestartOnYAMLActivation(t *testing.T) {
	var execLog []string
	execFn := func(name string, args ...string) *exec.Cmd {
		execLog = append(execLog, name+" "+strings.Join(args, " "))
		return ag1SuriStreSuppOKCmd()
	}
	readFn := func(path string) ([]byte, error) {
		if path == suricataConfigPath {
			return []byte("# threshold-file: /etc/suricata/threshold.config\n"), nil
		}
		return nil, errors.New("no such file")
	}
	writeFn := func(path string, data []byte, perm os.FileMode) error { return nil }
	ag1SuriStreSuppSwapAll(t, execFn, readFn, writeFn)

	ensureSuricataStreamEventSuppression()

	foundRestart := false
	for _, c := range execLog {
		if strings.Contains(c, "systemctl restart suricata") {
			foundRestart = true
		}
	}
	if !foundRestart {
		t.Errorf("expected a systemctl restart after yaml activation, exec log: %v", execLog)
	}
}

// ---------------------------------------------------------------------------
// activateThresholdFile
// ---------------------------------------------------------------------------

func TestAG1SuriStreSuppActivateThresholdFileReadError(t *testing.T) {
	ag1SuriStreSuppSwapAll(t, nil,
		func(path string) ([]byte, error) { return nil, errors.New("read failed") },
		nil,
	)
	if activateThresholdFile() {
		t.Error("expected false when suricata.yaml cannot be read")
	}
}

func TestAG1SuriStreSuppActivateThresholdFileAlreadyActive(t *testing.T) {
	writeCalls := 0
	ag1SuriStreSuppSwapAll(t, nil,
		func(path string) ([]byte, error) {
			return []byte("some: setting\nthreshold-file: /etc/suricata/threshold.config\nother: setting\n"), nil
		},
		func(path string, data []byte, perm os.FileMode) error { writeCalls++; return nil },
	)
	if activateThresholdFile() {
		t.Error("expected false when threshold-file is already active")
	}
	if writeCalls != 0 {
		t.Errorf("expected no write when already active, got %d", writeCalls)
	}
}

func TestAG1SuriStreSuppActivateThresholdFileNoMarker(t *testing.T) {
	writeCalls := 0
	ag1SuriStreSuppSwapAll(t, nil,
		func(path string) ([]byte, error) { return []byte("completely: unrelated\nyaml: content\n"), nil },
		func(path string, data []byte, perm os.FileMode) error { writeCalls++; return nil },
	)
	if activateThresholdFile() {
		t.Error("expected false when the stock commented directive is absent")
	}
	if writeCalls != 0 {
		t.Errorf("expected no write when marker absent, got %d", writeCalls)
	}
}

func TestAG1SuriStreSuppActivateThresholdFileActivates(t *testing.T) {
	var written []byte
	ag1SuriStreSuppSwapAll(t, nil,
		func(path string) ([]byte, error) {
			return []byte("before\n# threshold-file: /etc/suricata/threshold.config\nafter\n"), nil
		},
		func(path string, data []byte, perm os.FileMode) error { written = data; return nil },
	)
	if !activateThresholdFile() {
		t.Fatal("expected true when the commented directive is uncommented")
	}
	if !strings.Contains(string(written), "\nthreshold-file: /etc/suricata/threshold.config\n") {
		t.Errorf("expected written yaml to contain the uncommented directive, got: %q", string(written))
	}
	if strings.Contains(string(written), "# threshold-file:") {
		t.Errorf("expected the commented directive to be replaced, got: %q", string(written))
	}
}

func TestAG1SuriStreSuppActivateThresholdFileWriteFails(t *testing.T) {
	ag1SuriStreSuppSwapAll(t, nil,
		func(path string) ([]byte, error) {
			return []byte("# threshold-file: /etc/suricata/threshold.config\n"), nil
		},
		func(path string, data []byte, perm os.FileMode) error { return errors.New("write failed") },
	)
	if activateThresholdFile() {
		t.Error("expected false when the write fails")
	}
}

// ---------------------------------------------------------------------------
// writeStreamSuppressBlock
// ---------------------------------------------------------------------------

func TestAG1SuriStreSuppWriteStreamSuppressBlockFresh(t *testing.T) {
	var written []byte
	writeCalls := 0
	ag1SuriStreSuppSwapAll(t, nil,
		func(path string) ([]byte, error) { return nil, errors.New("no existing file") },
		func(path string, data []byte, perm os.FileMode) error { writeCalls++; written = data; return nil },
	)

	if !writeStreamSuppressBlock() {
		t.Fatal("expected true on first write (no prior managed block)")
	}
	if writeCalls != 1 {
		t.Fatalf("expected exactly 1 write, got %d", writeCalls)
	}
	content := string(written)
	if !strings.Contains(content, streamSuppressBegin) || !strings.Contains(content, streamSuppressEnd) {
		t.Errorf("expected written content to contain both markers, got: %q", content)
	}
	if !strings.Contains(content, "suppress gen_id 1, sig_id "+strconv.Itoa(streamSuppressSIDLow)) {
		t.Errorf("expected written content to contain the low SID suppress line")
	}
	if !strings.Contains(content, "suppress gen_id 1, sig_id "+strconv.Itoa(streamSuppressSIDHigh)) {
		t.Errorf("expected written content to contain the high SID suppress line")
	}
}

// The upgrade path every deployed agent takes: threshold.config already holds
// the block written by an older agent, without the per-packet noise SIDs. The
// block must be replaced -- once, not appended a second time -- and operator
// lines outside the markers must survive.
func TestAG1SuriStreSuppWriteStreamSuppressBlockUpgradesOldBlock(t *testing.T) {
	var old strings.Builder
	old.WriteString("suppress gen_id 1, sig_id 999, track by_src, ip 10.0.0.1\n\n")
	old.WriteString(streamSuppressBegin + "\n")
	for sid := streamSuppressSIDLow; sid <= streamSuppressSIDHigh; sid++ {
		old.WriteString("suppress gen_id 1, sig_id " + strconv.Itoa(sid) + "\n")
	}
	old.WriteString(streamSuppressEnd + "\n")

	var written []byte
	ag1SuriStreSuppSwapAll(t, nil,
		func(path string) ([]byte, error) { return []byte(old.String()), nil },
		func(path string, data []byte, perm os.FileMode) error { written = data; return nil },
	)

	if !writeStreamSuppressBlock() {
		t.Fatal("expected true: the old block lacks the noise SIDs")
	}
	content := string(written)
	if !strings.Contains(content, "suppress gen_id 1, sig_id 2100366\n") {
		t.Errorf("expected the ICMP ping SID 2100366 to be suppressed, got: %q", content)
	}
	if n := strings.Count(content, streamSuppressBegin); n != 1 {
		t.Errorf("expected exactly one managed block, found %d", n)
	}
	if !strings.Contains(content, "sig_id 999, track by_src, ip 10.0.0.1") {
		t.Errorf("operator line outside the markers was lost: %q", content)
	}
}

func TestAG1SuriStreSuppWriteStreamSuppressBlockIdempotent(t *testing.T) {
	// First pass: capture what a fresh write produces.
	var captured []byte
	ag1SuriStreSuppSwapAll(t, nil,
		func(path string) ([]byte, error) { return nil, errors.New("no existing file") },
		func(path string, data []byte, perm os.FileMode) error { captured = data; return nil },
	)
	if !writeStreamSuppressBlock() {
		t.Fatal("expected true on first write")
	}

	// Second pass: existing content now equals exactly what was written ->
	// no change, no write call.
	writeCalls := 0
	ag1SuriStreSuppSwapAll(t, nil,
		func(path string) ([]byte, error) { return captured, nil },
		func(path string, data []byte, perm os.FileMode) error { writeCalls++; return nil },
	)
	if writeStreamSuppressBlock() {
		t.Error("expected false when existing content already matches the desired block")
	}
	if writeCalls != 0 {
		t.Errorf("expected no write on the idempotent second pass, got %d", writeCalls)
	}
}

func TestAG1SuriStreSuppWriteStreamSuppressBlockWriteFails(t *testing.T) {
	ag1SuriStreSuppSwapAll(t, nil,
		func(path string) ([]byte, error) { return nil, errors.New("no existing file") },
		func(path string, data []byte, perm os.FileMode) error { return errors.New("write failed") },
	)
	if writeStreamSuppressBlock() {
		t.Error("expected false when the write fails")
	}
}
