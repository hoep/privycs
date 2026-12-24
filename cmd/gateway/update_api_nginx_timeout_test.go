package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// apiTimeoutAwk extracts the awk program of ensure_api_nginx_timeout from
// update.sh, so the test runs exactly what an update runs.
func apiTimeoutAwk(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../../update.sh")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	fn := strings.Index(s, "ensure_api_nginx_timeout() {")
	if fn < 0 {
		t.Fatal("ensure_api_nginx_timeout not found in update.sh")
	}
	start := strings.Index(s[fn:], "awk '") + fn + len("awk '")
	end := strings.Index(s[start:], "' \"$site\"") + start
	return s[start:end]
}

func runAPITimeoutAwk(t *testing.T, conf string) string {
	t.Helper()
	return runAwk(t, apiTimeoutAwk(t), conf)
}

func runAwk(t *testing.T, program, conf string) string {
	t.Helper()
	dir := t.TempDir()
	in := filepath.Join(dir, "privycs.conf")
	if err := os.WriteFile(in, []byte(conf), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("awk", program, in).Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

const apiConfWithoutTimeout = `server {
    location / {
        root /var/www;
    }
    location /api/ {
        proxy_pass http://127.0.0.1:8090;
        if ($request_method = 'OPTIONS') {
            return 204;
        }
    }
    location /ws/ {
        proxy_read_timeout 86400;
    }
}
`

func TestUpdateAPINginxTimeout_AddsOnceInsideAPIBlock(t *testing.T) {
	once := runAPITimeoutAwk(t, apiConfWithoutTimeout)
	want := "    location /api/ {\n        proxy_read_timeout 330s;\n        proxy_send_timeout 330s;\n        proxy_pass"
	if !strings.Contains(once, want) {
		t.Fatalf("timeouts not added at the top of the /api/ block:\n%s", once)
	}
	if strings.Count(once, "330s") != 2 || !strings.Contains(once, "proxy_read_timeout 86400;") {
		t.Fatalf("only the /api/ block may change:\n%s", once)
	}
	if twice := runAPITimeoutAwk(t, once); twice != once {
		t.Fatalf("a second update must change nothing:\n%s", twice)
	}
}

func TestUpdateAPINginxTimeout_KeepsAnOperatorsValue(t *testing.T) {
	conf := strings.Replace(apiConfWithoutTimeout, "proxy_pass http://127.0.0.1:8090;", "proxy_pass http://127.0.0.1:8090;\n        proxy_read_timeout 900s;", 1)
	if got := runAPITimeoutAwk(t, conf); got != conf {
		t.Fatalf("an /api/ block with its own read timeout must stay as it is:\n%s", got)
	}
}

func TestInstallScript_APIBlockHasTimeout(t *testing.T) {
	raw, err := os.ReadFile("../../install.sh")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	i := strings.Index(s, "    location /api/ {")
	j := strings.Index(s[i:], "\n    }\n")
	if i < 0 || j < 0 || !strings.Contains(s[i:i+j], "proxy_read_timeout 330s;") {
		t.Fatal("install.sh must give /api/ a 330 s read timeout")
	}
}
