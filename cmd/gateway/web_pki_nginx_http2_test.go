package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNginxHTTP2Compat(t *testing.T) {
	block := generateDefaultServerBlock("privycs.internal", "/c", "/k")
	for version, old := range map[string]bool{
		"nginx version: nginx/1.18.0 (Ubuntu)": true,
		"nginx version: nginx/1.24.0 (Ubuntu)": true,
		"nginx version: nginx/1.25.0":          true,
		"nginx version: nginx/1.25.1":          false,
		"nginx version: nginx/1.26.3":          false,
		"nginx version: nginx/2.0.0":           false,
		"":                                     false,
	} {
		got := nginxHTTP2Compat(block, version)
		if strings.Contains(got, "http2 on;") == old ||
			strings.Contains(got, "    listen 443 ssl http2;\n    listen [::]:443 ssl http2;\n    server_name") != old {
			t.Errorf("%q:\n%s", version, got[:200])
		}
	}
}

// fakeSite is a host whose nginx refuses files that contain "bad". Files are
// kept in a temporary directory instead of /etc/nginx.
func fakeSite(t *testing.T, version string) (file, link string) {
	t.Helper()
	dir := t.TempDir()
	file, link = filepath.Join(dir, "file"), filepath.Join(dir, "link")
	old := execCommand
	t.Cleanup(func() { execCommand = old })
	execCommand = func(name string, args ...string) *exec.Cmd {
		switch args[0] {
		case "nginx":
			if args[1] == "-v" {
				return exec.Command("echo", version)
			}
			return exec.Command("sh", "-c", `
				[ -e "$2" ] || exit 0
				grep -q bad "$1" && { echo "[emerg] error in /etc/nginx/sites-enabled/site-x:9"; exit 1; }
				exit 0`, "sh", file, link)
		case "cat":
			return exec.Command("cat", file)
		case "tee":
			return exec.Command("tee", file)
		case "ln":
			return exec.Command("touch", link)
		case "rm":
			return exec.Command("rm", "-f", link)
		}
		return exec.Command("true")
	}
	return file, link
}

func TestInstallNginxSite(t *testing.T) {
	enabled := func(link string) bool { _, err := os.Stat(link); return err == nil }
	content := func(file string) string { b, _ := os.ReadFile(file); return string(b) }

	t.Run("old nginx", func(t *testing.T) {
		file, link := fakeSite(t, "nginx version: nginx/1.24.0")
		if err := installNginxSite("site-x", "    listen 443 ssl;\n    http2 on;\n"); err != nil || !enabled(link) || content(file) != "    listen 443 ssl http2;\n" {
			t.Errorf("err %v content %q", err, content(file))
		}
	})
	t.Run("the version before is used again", func(t *testing.T) {
		file, link := fakeSite(t, "")
		if err := installNginxSite("site-x", "good"); err != nil {
			t.Fatal(err)
		}
		if err := installNginxSite("site-x", "bad"); err == nil || !enabled(link) || content(file) != "good" {
			t.Errorf("err %v content %q", err, content(file))
		}
	})
	t.Run("refused twice", func(t *testing.T) {
		// The second time, the file of the first attempt is there.
		_, link := fakeSite(t, "")
		for i := 0; i < 2; i++ {
			if err := installNginxSite("site-x", "bad"); err == nil || enabled(link) {
				t.Errorf("attempt %d: err %v, still enabled %v", i+1, err, enabled(link))
			}
		}
	})
}
