package main

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func readRepoFile(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../..", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// updateSandbox runs functions of update.sh on a copy of the directories they
// work on. systemctl, nginx, curl and psql are replaced, so nothing outside the
// copy is touched; they write what they are asked to do to calls.
type updateSandbox struct {
	t   *testing.T
	dir string
}

func newUpdateSandbox(t *testing.T) *updateSandbox {
	s := &updateSandbox{t: t, dir: t.TempDir()}
	for _, d := range []string{"systemd", "nginx/sites-available", "nginx/sites-enabled", "nginx/conf.d", "privycs", "home/config"} {
		if err := os.MkdirAll(filepath.Join(s.dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func (s *updateSandbox) write(name, content string, mode os.FileMode) {
	s.t.Helper()
	p := filepath.Join(s.dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		s.t.Fatal(err)
	}
}

func (s *updateSandbox) read(name string) string {
	raw, _ := os.ReadFile(filepath.Join(s.dir, name))
	return string(raw)
}

// run executes script after defining the named functions of update.sh. env sets
// what the replaced programs answer: HEALTH, NGINX, DBLOGIN = ok or fail.
func (s *updateSandbox) run(script string, functions []string, env ...string) string {
	s.t.Helper()
	src := readRepoFile(s.t, "update.sh")
	var b strings.Builder
	b.WriteString(`set -e
log_ok() { echo "OK $*"; }; log_info() { :; }; log_warn() { echo "WARN $*"; }; log_err() { echo "ERR $*"; }
sleep() { :; }
chown() { :; }
systemctl() { echo "systemctl $*" >> "$SBX/calls"; }
nginx() { [ "${NGINX:-ok}" = ok ]; }
curl() { [ "${HEALTH:-ok}" = ok ]; }
psql() { echo "psql $1" >> "$SBX/calls"; [ "${DBLOGIN:-ok}" = ok ]; }
PRIVYCS_CONFIG="$SBX/privycs"; PRIVYCS_HOME="$SBX/home"
UNIT_BACKUP=""
`)
	if m := regexp.MustCompile(`(?m)^UNIT_PASSWORD_PATTERN=.*$`).FindString(src); m != "" {
		b.WriteString(m + "\n")
	}
	for _, fn := range functions {
		i := strings.Index(src, "\n"+fn+"() {")
		if i < 0 {
			s.t.Fatalf("%s not found in update.sh", fn)
		}
		body := src[i+1:]
		body = body[:strings.Index(body, "\n}\n")+3]
		for from, to := range map[string]string{
			"/etc/systemd/system": "$SBX/systemd", "/etc/nginx": "$SBX/nginx", "/etc/privycs": "$SBX/privycs",
		} {
			body = strings.ReplaceAll(body, from, to)
		}
		// On a host with Privycs the real files hold real passwords.
		if strings.Contains(body, "/etc/") {
			s.t.Fatalf("%s uses a path outside the sandbox", fn)
		}
		b.WriteString(body)
	}
	b.WriteString(script)
	cmd := exec.Command("bash", "-c", b.String())
	cmd.Env = append(append(os.Environ(), "SBX="+s.dir), env...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		s.t.Fatalf("%v\n%s", err, out)
	}
	return string(out)
}

const unitWithPassword = `[Unit]
Description=Privycs VPN Management Gateway

[Service]
User=privycs
ExecStart=/opt/privycs/bin/gateway
EnvironmentFile=/etc/privycs/secrets.env
Environment=DATABASE_URL=postgres://privycs:unit-pw@localhost:5432/privycs?sslmode=require
LimitNOFILE=1024
`

const sandboxConfig = `{
    "gateway": { "host": "127.0.0.1",
        "port": 8090
    },
    "database": {
        "host": "localhost",
        "port": 5432,
        "name": "privycs",
        "username": "privycs",
        "password": "json-pw",
        "ssl_mode": "disable"
    }
}
`

var unitFunctions = []string{"resolve_db_password", "move_db_password_out_of_unit", "confirm_gateway_unit"}

const moveAndConfirm = "move_db_password_out_of_unit\nconfirm_gateway_unit\n"

func (s *updateSandbox) noBackupLeft() {
	s.t.Helper()
	if left, _ := filepath.Glob(filepath.Join(s.dir, "privycs/.unit-backup*")); len(left) != 0 {
		s.t.Errorf("backup with the password left behind: %v", left)
	}
}

func TestUpdateMovesTheDBPasswordOutOfTheUnit(t *testing.T) {
	s := newUpdateSandbox(t)
	s.write("systemd/privycs-gateway.service", unitWithPassword, 0o644)
	s.write("systemd/privycs-gateway.service.bak", unitWithPassword, 0o644)
	s.write("privycs/secrets.env", "PRIVYCS_DB_PASSWORD=env-pw\n", 0o644)
	s.write("home/config/privycs.json", sandboxConfig, 0o600)
	out := s.run(moveAndConfirm, unitFunctions)

	unit := s.read("systemd/privycs-gateway.service")
	if strings.Contains(unit, "unit-pw") {
		t.Errorf("password still in the unit:\n%s", unit)
	}
	// Everything else stays, the database included.
	if want := strings.Replace(unitWithPassword, "privycs:unit-pw@", "privycs@", 1); unit != want {
		t.Errorf("unit:\n%s\nwant:\n%s", unit, want)
	}
	if got := s.read("privycs/secrets.env"); got != "PRIVYCS_DB_PASSWORD=env-pw\n" {
		t.Errorf("secrets.env changed: %q", got)
	}
	for f, want := range map[string]os.FileMode{"privycs/secrets.env": 0o640, "systemd/privycs-gateway.service.bak": 0o600} {
		if st, err := os.Stat(filepath.Join(s.dir, f)); err != nil || st.Mode().Perm() != want {
			t.Errorf("%s: mode %v, want %v", f, st.Mode().Perm(), want)
		}
	}
	for _, pw := range []string{"env-pw", "unit-pw", "json-pw"} {
		if strings.Contains(out+s.read("calls"), pw) {
			t.Error("a password is printed or on a command line")
		}
	}
	if !strings.Contains(s.read("calls"), "daemon-reload") {
		t.Error("systemd was not told about the changed unit")
	}
	s.noBackupLeft()

	if again := s.run(moveAndConfirm, unitFunctions); strings.Contains(again, "OK") || s.read("systemd/privycs-gateway.service") != unit {
		t.Errorf("a second update must change nothing: %s", again)
	}
}

// Without the password in secrets.env the gateway would start without one.
func TestUpdateStoresThePasswordBeforeRemovingIt(t *testing.T) {
	for name, c := range map[string]struct{ secrets, config, unitPw, want string }{
		"from privycs.json":      {"JWT=x\n", sandboxConfig, "unit-pw", "PRIVYCS_DB_PASSWORD=json-pw"},
		"from the unit":          {"JWT=x", "", "unit-pw", "PRIVYCS_DB_PASSWORD=unit-pw"},
		"from the unit, escaped": {"JWT=x\n", "", "a%2Fb%40c", "PRIVYCS_DB_PASSWORD=a/b@c"},
	} {
		s := newUpdateSandbox(t)
		unit := strings.Replace(unitWithPassword, "unit-pw", c.unitPw, 1)
		s.write("systemd/privycs-gateway.service", strings.Replace(unit, "EnvironmentFile=/etc/privycs/secrets.env\n", "", 1), 0o644)
		s.write("privycs/secrets.env", c.secrets, 0o600)
		if c.config != "" {
			s.write("home/config/privycs.json", c.config, 0o600)
		}
		s.run(moveAndConfirm, unitFunctions)
		lines := strings.Split(strings.TrimSpace(s.read("privycs/secrets.env")), "\n")
		if lines[0] != "JWT=x" || lines[len(lines)-1] != c.want {
			t.Errorf("%s: secrets.env %q", name, lines)
		}
		got := s.read("systemd/privycs-gateway.service")
		if strings.Contains(got, c.unitPw) || strings.Count(got, "EnvironmentFile="+filepath.Join(s.dir, "privycs/secrets.env")) != 1 {
			t.Errorf("%s: unit\n%s", name, got)
		}
	}
}

func TestUpdatePutsTheOldUnitBackWhenTheGatewayFails(t *testing.T) {
	s := newUpdateSandbox(t)
	s.write("systemd/privycs-gateway.service", unitWithPassword, 0o644)
	s.write("privycs/secrets.env", "JWT=x\n", 0o600)
	s.write("home/config/privycs.json", sandboxConfig, 0o600)
	s.run(moveAndConfirm, unitFunctions, "HEALTH=fail")
	if got := s.read("systemd/privycs-gateway.service"); got != unitWithPassword {
		t.Errorf("unit not restored:\n%s", got)
	}
	if got := s.read("privycs/secrets.env"); got != "JWT=x\n" {
		t.Errorf("secrets.env not restored: %q", got)
	}
	if !strings.Contains(s.read("calls"), "systemctl restart privycs-gateway") {
		t.Error("the gateway was not started again with the old unit")
	}
	s.noBackupLeft()
}

// A password that does not open the database must not replace one that may.
func TestUpdateKeepsTheUnitWhenThePasswordDoesNotWork(t *testing.T) {
	s := newUpdateSandbox(t)
	s.write("systemd/privycs-gateway.service", unitWithPassword, 0o644)
	s.write("home/config/privycs.json", sandboxConfig, 0o600)
	out := s.run(moveAndConfirm, unitFunctions, "DBLOGIN=fail")
	if s.read("systemd/privycs-gateway.service") != unitWithPassword || !strings.Contains(out, "WARN") {
		t.Errorf("unit changed or no warning: %s", out)
	}
}

func TestInstallerKeepsTheDBPasswordInItsFile(t *testing.T) {
	src := readRepoFile(t, "install.sh")
	i := strings.Index(src, "cat > /etc/systemd/system/privycs-gateway.service")
	unit := src[i : i+strings.Index(src[i:], "\nSERVICE\n")]
	if strings.Contains(unit, "DB_PASSWORD") || !strings.Contains(unit, "EnvironmentFile=$PRIVYCS_CONFIG/secrets.env") {
		t.Errorf("unit:\n%s", unit)
	}
	if regexp.MustCompile(`(?m)^\s*(echo|printf|log_\w+) .*\$\{?DB_PASSWORD`).MatchString(src) {
		t.Error("the installer prints the database password")
	}
	// Arguments of a running program are readable by every user.
	for _, f := range []string{"install.sh", "update.sh", "scripts/migrate.sh"} {
		if m := regexp.MustCompile(`postgres(ql)?://[^\s"]*:\$\{?(DB_PASSWORD|dbpass)`).FindString(readRepoFile(t, f)); m != "" {
			t.Errorf("%s: password in a connection URL: %s", f, m)
		}
	}
	if regexp.MustCompile(`psql[^\n]* -c "(ALTER|CREATE) USER`).MatchString(src) {
		t.Error("install.sh: password on the command line of psql")
	}
}

// The administrator's first password goes through the same rule as any other.
func TestInstallerAdminPasswordIsAccepted(t *testing.T) {
	line := regexp.MustCompile(`(?m)^ADMIN_PASSWORD=.*$`).FindString(readRepoFile(t, "install.sh"))
	out, err := exec.Command("bash", "-c", "for i in $(seq 1 40); do "+line+"; echo \"$ADMIN_PASSWORD\"; done").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, pw := range strings.Fields(string(out)) {
		if err := validateAccountPassword(pw); err != nil {
			t.Fatalf("a generated password is refused: %v", err)
		}
	}
}

// --- nginx ---

const nginxOldMetrics = `server {
    listen 443 ssl;
    location /ws/ {
        proxy_pass http://127.0.0.1:8090;
    }

    # Metrics
    location /metrics {
        proxy_pass http://127.0.0.1:8090;
    }

    location /downloads/ {
        proxy_pass http://127.0.0.1:8090;
    }
}
`

var forwardingHeaders = []string{"Host $host;", "X-Real-IP $remote_addr;", "X-Forwarded-For $proxy_add_x_forwarded_for;", "X-Forwarded-Proto $scheme;"}

func TestUpdateClosesMetricsInNginx(t *testing.T) {
	fns := []string{"ensure_metrics_nginx_headers"}
	s := newUpdateSandbox(t)
	s.write("nginx/sites-available/privycs.conf", nginxOldMetrics, 0o644)
	if err := os.Symlink("../sites-available/privycs.conf", filepath.Join(s.dir, "nginx/sites-enabled/privycs.conf")); err != nil {
		t.Fatal(err)
	}
	oneLine := "server { \n  location = /metrics { proxy_pass http://127.0.0.1:8090; }\n}\n"
	other := "server {\n  location /metrics {\n    proxy_pass http://192.0.2.20:9100;\n  }\n}\n"
	s.write("nginx/conf.d/one.conf", oneLine, 0o644)
	s.write("nginx/conf.d/other.conf", other, 0o644)
	s.run("ensure_metrics_nginx_headers\n", fns)

	got := s.read("nginx/sites-available/privycs.conf")
	for _, conf := range []string{got, s.read("nginx/conf.d/one.conf")} {
		for _, h := range forwardingHeaders {
			if strings.Count(conf, "proxy_set_header "+h) != 1 {
				t.Errorf("%q not added exactly once:\n%s", h, conf)
			}
		}
	}
	// Only the /metrics block changes; /ws/ carries /ws/metrics.
	i := strings.Index(got, "location /metrics {")
	j := i + strings.Index(got[i:], "    }\n")
	if without := got[:i] + "location /metrics {\n        proxy_pass http://127.0.0.1:8090;\n" + got[j:]; without != nginxOldMetrics {
		t.Errorf("something else changed:\n%s", got)
	}
	if s.read("nginx/conf.d/other.conf") != other {
		t.Error("a /metrics of another program was changed")
	}
	if !strings.Contains(s.read("calls"), "reload nginx") {
		t.Error("nginx not reloaded")
	}
	if out := s.run("ensure_metrics_nginx_headers\n", fns); strings.Contains(out, "OK") || s.read("nginx/sites-available/privycs.conf") != got {
		t.Error("a second update must change nothing")
	}
}

func TestUpdateRestoresNginxWhenItRejectsTheChange(t *testing.T) {
	s := newUpdateSandbox(t)
	s.write("nginx/conf.d/privycs.conf", nginxOldMetrics, 0o644)
	out := s.run("ensure_metrics_nginx_headers\n", []string{"ensure_metrics_nginx_headers"}, "NGINX=fail")
	if s.read("nginx/conf.d/privycs.conf") != nginxOldMetrics || !strings.Contains(out, "stays readable from outside") {
		t.Errorf("not restored or not said: %s", out)
	}
}

func TestInstallerMetricsBlockForwardsTheClient(t *testing.T) {
	src := readRepoFile(t, "install.sh")
	i := strings.Index(src, "    location /metrics {")
	block := src[i : i+strings.Index(src[i:], "\n    }\n")]
	for _, h := range forwardingHeaders {
		if !strings.Contains(block, "proxy_set_header "+h) {
			t.Errorf("missing %q:\n%s", h, block)
		}
	}
}

// --- examples in the repository ---

// The repository is public: addresses in the monitoring files and in comments
// have to be documentation addresses, not ones of a real installation.
func TestPublishedExamplesUseDocumentationAddresses(t *testing.T) {
	allowed := []string{"127.0.0.0/8", "0.0.0.0/32", "192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24",
		"10.0.0.0/32", "172.16.0.0/32", "172.31.255.255/32", "192.168.0.0/32"} // the limits of the private ranges
	isAllowed := func(addr string) bool {
		ip := net.ParseIP(addr)
		for _, c := range allowed {
			_, n, _ := net.ParseCIDR(c)
			if ip == nil || n.Contains(ip) {
				return true
			}
		}
		return false
	}
	ipv4 := regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	files := []string{"cmd/agent/coredns_corefile_generator.go"}
	err := filepath.WalkDir("../../observability", func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, strings.TrimPrefix(p, "../../"))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		for n, line := range strings.Split(readRepoFile(t, f), "\n") {
			if strings.HasSuffix(f, ".go") && !strings.Contains(line, "//") {
				continue
			}
			for _, addr := range ipv4.FindAllString(line, -1) {
				if !isAllowed(addr) {
					t.Errorf("%s:%d: %s is not a documentation address", f, n+1, addr)
				}
			}
		}
	}
	if m := regexp.MustCompile(`(?i)on client-\S+ with home|home v6 prefix`).FindString(readRepoFile(t, "cmd/agent/websocket_agent_openvpn_client.go")); m != "" {
		t.Errorf("comment describes a real device: %q", m)
	}
}
