package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeSudo puts a "sudo" first in PATH that stores its arguments and its
// standard input, so a test can see what psql would have got.
func fakeSudo(t *testing.T, exit string) (dir string) {
	t.Helper()
	dir = t.TempDir()
	script := "#!/bin/sh\necho \"$@\" > " + dir + "/args\ncat > " + dir + "/stdin\n" +
		"echo 'NOTICE:  drop cascades to 3 other objects' >&2\n" + exit + "\n"
	if err := os.WriteFile(filepath.Join(dir, "sudo"), []byte(script), 0o700); err != nil { // #nosec G306 -- test helper must be executable
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	return dir
}

func gzipped(t *testing.T, s string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	_, _ = z.Write([]byte(s))
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

const completeDump = "CREATE TABLE public.a (id int);\n--\n-- PostgreSQL database dump complete\n--\n"

func TestRestoreDatabase_ReplacesTheSchemaInOneTransaction(t *testing.T) {
	dir := fakeSudo(t, "exit 0")
	file := filepath.Join(dir, "it's a dump.sql.gz")
	if err := os.WriteFile(file, gzipped(t, completeDump), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := restoreDatabase(context.Background(), DatabaseConfig{Name: "privycs"}, file); err != nil {
		t.Fatal(err)
	}
	in, _ := os.ReadFile(filepath.Join(dir, "stdin")) // #nosec G304 -- test file
	if !strings.HasPrefix(string(in), "DROP SCHEMA public CASCADE;\nCREATE SCHEMA public") || !strings.HasSuffix(string(in), completeDump) {
		t.Errorf("psql got:\n%s", in)
	}
	args, _ := os.ReadFile(filepath.Join(dir, "args")) // #nosec G304 -- test file
	for _, want := range []string{"-d privycs", "ON_ERROR_STOP=1", "--single-transaction"} {
		if !strings.Contains(string(args), want) {
			t.Errorf("psql arguments %q lack %q", args, want)
		}
	}
}

// A new server has no pg_repack, and the backup of the old one asks for it.
func TestRestoreDatabase_LeavesOutPgRepackWhereItIsMissing(t *testing.T) {
	repack := "CREATE EXTENSION IF NOT EXISTS pg_repack WITH SCHEMA public;\nCOMMENT ON EXTENSION pg_repack IS 'x';\n"
	other := "CREATE EXTENSION IF NOT EXISTS pgcrypto WITH SCHEMA public;\n"
	for available, want := range map[string]string{"": other + completeDump, "echo 1;": repack + other + completeDump} {
		dir := fakeSudo(t, available+" exit 0")
		file := filepath.Join(dir, "d.sql")
		if err := os.WriteFile(file, []byte(repack+other+completeDump), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := restoreDatabase(context.Background(), DatabaseConfig{Name: "privycs"}, file); err != nil {
			t.Fatal(err)
		}
		in, _ := os.ReadFile(filepath.Join(dir, "stdin")) // #nosec G304 -- test file
		if _, got, _ := strings.Cut(string(in), "TO PUBLIC;\n"); got != want {
			t.Errorf("available %q, psql got:\n%s", available, got)
		}
	}
}

// The rights of a role that only the old server had must not stop the restore.
func TestRestoreDatabase_CreatesMissingRoles(t *testing.T) {
	dir := fakeSudo(t, "exit 0")
	file := filepath.Join(dir, "d.sql")
	dump := "ALTER TABLE public.a OWNER TO privycs;\nGRANT SELECT ON TABLE public.a TO reporting;\n" +
		"GRANT ALL ON SCHEMA public TO PUBLIC;\nGRANT ALL ON TABLE public.b TO reporting;\n" + completeDump
	if err := os.WriteFile(file, []byte(dump), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := restoreDatabase(context.Background(), DatabaseConfig{Name: "privycs"}, file); err != nil {
		t.Fatal(err)
	}
	in, _ := os.ReadFile(filepath.Join(dir, "stdin")) // #nosec G304 -- test file
	want := `DO $$ BEGIN IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'privycs') THEN CREATE ROLE "privycs" NOLOGIN; END IF; END $$;
DO $$ BEGIN IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'reporting') THEN CREATE ROLE "reporting" NOLOGIN; END IF; END $$;
DROP SCHEMA public CASCADE;
`
	if !strings.HasPrefix(string(in), want) {
		t.Errorf("psql got:\n%s", in)
	}
}

// psql cannot tell a damaged file from a complete one: it commits what it got.
func TestRestoreDatabase_DamagedFileNeverReachesTheDatabase(t *testing.T) {
	whole := gzipped(t, strings.Repeat("INSERT INTO a VALUES (1);\n", 5000)+completeDump)
	for name, content := range map[string][]byte{
		"cut.sql.gz":   whole[:len(whole)/2],
		"open.sql":     []byte("CREATE TABLE public.a (id int);\n"),
		"other.sql.gz": gzipped(t, "hello"),
	} {
		t.Run(name, func(t *testing.T) {
			dir := fakeSudo(t, "exit 0")
			file := filepath.Join(dir, name)
			if err := os.WriteFile(file, content, 0o600); err != nil {
				t.Fatal(err)
			}
			err := restoreDatabase(context.Background(), DatabaseConfig{Name: "privycs"}, file)
			if err == nil || !strings.Contains(err.Error(), "damaged") {
				t.Errorf("err = %v", err)
			}
			if _, err := os.Stat(filepath.Join(dir, "stdin")); err == nil {
				t.Error("psql was started with a damaged file")
			}
		})
	}
}

func TestRestoreDatabase_NamesTheError(t *testing.T) {
	dir := fakeSudo(t, "echo 'psql:<stdin>:9: ERROR:  type x does not exist' >&2; exit 3")
	file := filepath.Join(dir, "d.sql")
	if err := os.WriteFile(file, []byte(completeDump), 0o600); err != nil {
		t.Fatal(err)
	}
	err := restoreDatabase(context.Background(), DatabaseConfig{Name: "privycs"}, file)
	if err == nil || err.Error() != "psql:<stdin>:9: ERROR:  type x does not exist" {
		t.Errorf("err = %v", err)
	}
}

func TestIsDatabaseBackupName(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{
		"privycs_backup_20261224_030000_full.sql.gz": true,
		"privycs_config_20261224_030000.sql.gz":      true,
		"privycs_backup_x.sql":                       true,
		"privycs_backup_x.txt":                       false,
		"gateway_backup_x.tar.gz":                    false,
		"../privycs_backup_x.sql":                    false,
	} {
		if got := isDatabaseBackupName(name); got != want {
			t.Errorf("%s = %v", name, got)
		}
	}
}

// The upload passes the body limit, lands next to the other backups and is
// readable for the gateway user only.
func TestReceiveRestoreUpload(t *testing.T) {
	orig := gatewayBackupDir
	gatewayBackupDir = t.TempDir()
	t.Cleanup(func() { gatewayBackupDir = orig })

	big := bytes.Repeat([]byte("x"), maxRequestBodySize+1)
	send := func(filename string) (file, name string, err error) {
		var body bytes.Buffer
		m := multipart.NewWriter(&body)
		part, _ := m.CreateFormFile("backup", filename)
		_, _ = part.Write(big)
		_ = m.Close()
		req := httptest.NewRequest(http.MethodPost, restoreUploadPath, &body)
		req.Header.Set("Content-Type", m.FormDataContentType())
		BodySizeLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			file, name, err = receiveRestoreUpload(w, r)
		})).ServeHTTP(httptest.NewRecorder(), req)
		return file, name, err
	}

	file, name, err := send("old.sql.gz")
	if err != nil || name != "old.sql.gz" {
		t.Fatalf("name = %q, err = %v", name, err)
	}
	info, err := os.Stat(file)
	if err != nil || info.Size() != int64(len(big)) || info.Mode().Perm() != 0o600 {
		t.Errorf("stored file: %v, %v", info, err)
	}
	if filepath.Dir(file) != gatewayBackupDir || isDatabaseBackupName(filepath.Base(file)) {
		t.Errorf("stored as %s", file)
	}
	if _, _, err := send("notes.txt"); err == nil {
		t.Error("a .txt file was accepted")
	}
}

func siteBackupEntry(name string, age time.Duration) interface{} {
	return map[string]interface{}{"name": name, "created_at": time.Now().Add(-age).Format(time.RFC3339)}
}

// The site sends its newest backup first; the run used to keep the last one of
// the list, which is the oldest.
func TestExpiredSiteBackups_KeepsTheNewest(t *testing.T) {
	t.Parallel()
	day := 24 * time.Hour
	cutoff := time.Now().Add(-7 * day)
	all := []interface{}{siteBackupEntry("new", 8*day), siteBackupEntry("mid", 9*day), siteBackupEntry("old", 30*day)}
	if got := strings.Join(expiredSiteBackups(all, cutoff), " "); got != "mid old" {
		t.Errorf("all expired: %q", got)
	}
	mixed := []interface{}{siteBackupEntry("old", 30*day), siteBackupEntry("today", time.Hour), siteBackupEntry("week", 6*day)}
	if got := strings.Join(expiredSiteBackups(mixed, cutoff), " "); got != "old" {
		t.Errorf("mixed: %q", got)
	}
}

// One failed site is the result of the run, also when another site answers last.
func TestSiteBackupRun_ReportsEverySite(t *testing.T) {
	p1AgenBackApiCleanupGlobals(t)
	g := p1AgenBackApimkGateway()
	a, b := &AgentConnection{ID: "a", Hostname: "alpha"}, &AgentConnection{ID: "b", Hostname: "beta"}
	setOperationRunning("agent_backup_create", "")
	pendingBackupAgentsMutex.Lock()
	pendingBackupAgents = map[string]bool{"a": true, "b": true}
	siteBackupNames = map[string]string{"a": "alpha", "b": "beta"}
	pendingBackupAgentsMutex.Unlock()

	g.handleAgentBackupStatus(a, GatewayMessage{Data: map[string]interface{}{"operation": "create", "status": "error", "message": "disk full"}})
	g.handleAgentBackupStatus(b, GatewayMessage{Data: map[string]interface{}{"operation": "create", "status": "completed", "message": "ok"}})
	op := getRunningOperations()["agent_backup_create"]
	if op.Status != "failed" || op.Error != "alpha: disk full" || op.Message != "1 site(s) backed up" {
		t.Errorf("operation = %+v", op)
	}

	if _, _, err := g.startSiteBackups([]*AgentConnection{a}); err != nil {
		t.Fatalf("a finished run blocks the next one: %v", err)
	}
	if op := getRunningOperations()["agent_backup_create"]; op.Error != "alpha: the site could not be reached" {
		t.Errorf("unreachable site: %+v", op)
	}
	setOperationRunning("agent_backup_create", "")
	if _, _, err := g.startSiteBackups(nil); !errors.Is(err, errSiteBackupRunning) {
		t.Errorf("second run: %v", err)
	}
}

func TestForgetOperation_LeavesANewerRun(t *testing.T) {
	first := setOperationRunning("test_forget", "")
	second := setOperationRunning("test_forget", "")
	if first == second {
		t.Skip("clock too coarse")
	}
	forgetOperation("test_forget", first)
	if !operationStillRunning("test_forget", second) {
		t.Error("the cleanup of the first run removed the second one")
	}
	forgetOperation("test_forget", second)
	if operationStillRunning("test_forget", second) {
		t.Error("the run was not removed")
	}
}

func TestUsableBackupDir_FallsBackWhenNotMounted(t *testing.T) {
	if got := usableBackupDir(t.TempDir()); got != gatewayBackupDir {
		t.Errorf("not mounted: %s", got)
	}
	if got := usableBackupDir(""); got != gatewayBackupDir {
		t.Errorf("empty: %s", got)
	}
}

func TestUpdateNginx_RestoreUploadRoute(t *testing.T) {
	raw, err := os.ReadFile("../../update.sh")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	fn := s[strings.Index(s, "ensure_restore_upload_nginx() {"):]
	fn = fn[:strings.Index(fn, "\n}\n")]
	start := strings.Index(fn, "awk '") + len("awk '")
	prog := fn[start : start+strings.Index(fn[start:], "' \"$site\"")]
	got := runAwk(t, prog, apiConfWithoutTimeout)
	i, j := strings.Index(got, "location = /api/v1/backup/restore {"), strings.Index(got, "location /api/ {")
	if i < 0 || j < i || !strings.Contains(got[i:j], "client_max_body_size 0;") ||
		!strings.Contains(got[i:j], "proxy_set_header Host $host;") || strings.Count(got, "backup/restore") != 1 {
		t.Errorf("result:\n%s", got)
	}
}
