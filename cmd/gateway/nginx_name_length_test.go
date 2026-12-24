package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeNginx answers "nginx -t" as nginx does: names need a bucket of the given
// size. The written file is kept in dir instead of /etc.
func fakeNginx(t *testing.T, needs string, message string) (conf string, tests *int) {
	t.Helper()
	conf = filepath.Join(t.TempDir(), "names.conf")
	tests = new(int)
	old := execCommand
	t.Cleanup(func() { execCommand = old })
	execCommand = func(name string, args ...string) *exec.Cmd {
		line := strings.Join(args, " ")
		switch {
		case strings.HasPrefix(line, "nginx -t"):
			*tests++
			return exec.Command("sh", "-c", `
				size=$(sed -n 's/^server_names_hash_bucket_size \([0-9]*\);/\1/p' "$1" 2>/dev/null); size=${size:-64}
				[ "$size" -ge "$2" ] && exit 0
				echo "[emerg] $3" | sed "s/SIZE/$size/"; exit 1`, "sh", conf, needs, message)
		case strings.HasPrefix(line, "cat "):
			return exec.Command("cat", conf)
		case strings.HasPrefix(line, "rm "):
			return exec.Command("rm", "-f", conf)
		case strings.HasPrefix(line, "tee "):
			return exec.Command("tee", conf)
		}
		return exec.Command("true")
	}
	return conf, tests
}

const nginxNameMessage = "could not build server_names_hash, you should increase server_names_hash_bucket_size: SIZE"

func TestNginxConfigMakesRoomForLongNames(t *testing.T) {
	conf, tests := fakeNginx(t, "256", nginxNameMessage)
	if output, err := testNginxConfig(); err != nil {
		t.Fatalf("long name still refused: %v %s", err, output)
	}
	content, _ := os.ReadFile(conf)
	if !strings.Contains(string(content), "server_names_hash_bucket_size 256;") || *tests != 3 {
		t.Errorf("content %q after %d tests", content, *tests)
	}
}

func TestNginxConfigLeavesOtherErrorsAlone(t *testing.T) {
	conf, tests := fakeNginx(t, "99999", "unknown directive")
	output, err := testNginxConfig()
	if err == nil || !strings.Contains(string(output), "unknown directive") || *tests != 1 {
		t.Errorf("err %v output %q tests %d", err, output, *tests)
	}
	if _, err := os.Stat(conf); err == nil {
		t.Error("a file was written for an unrelated error")
	}
}

func TestNginxConfigUndoesAnAttemptThatDoesNotHelp(t *testing.T) {
	conf, _ := fakeNginx(t, "99999", nginxNameMessage)
	if output, err := testNginxConfig(); err == nil || !strings.Contains(string(output), "bucket_size: 64") {
		t.Errorf("err %v output %q, want the first answer", err, output)
	}
	if _, err := os.Stat(conf); err == nil {
		t.Error("the file stayed although it did not help")
	}
}
