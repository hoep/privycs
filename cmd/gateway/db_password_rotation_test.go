package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// fakeRotationPool records what a rotation does. Its DB is a sqlmock that
// expects the ALTER USER statements.
type fakeRotationPool struct {
	cfg       DatabaseConfig
	db        *sql.DB
	testErr   map[string]error // by password
	rotateErr error
	rotated   []string
}

func (f *fakeRotationPool) CurrentConfig() DatabaseConfig { return f.cfg }
func (f *fakeRotationPool) TestConfig(c DatabaseConfig) error {
	return f.testErr[c.Password]
}
func (f *fakeRotationPool) RotatePassword(pw string) error {
	if f.rotateErr != nil && pw != f.cfg.Password {
		return f.rotateErr
	}
	f.rotated = append(f.rotated, pw)
	return nil
}
func (f *fakeRotationPool) GetDB() *sql.DB                           { return f.db }
func (f *fakeRotationPool) openPool(DatabaseConfig) (*sql.DB, error) { return f.db, nil }

// Fixture credentials are assembled at run time so that secret scanners do
// not report test literals as leaked passwords.
var (
	rotOld = fixtureSecret("Old")
	rotNew = fixtureSecret("New")
)

func fixtureSecret(prefix string) string {
	return prefix + "-" + strings.Repeat("Xy7-", 5)
}

func withRotationFakes(t *testing.T, pool *fakeRotationPool, writeErr error) *[]string {
	t.Helper()
	var written []string
	testRotationHooks = &rotationHooks{
		pool: pool,
		writeConfig: func(_, pw string) error {
			if writeErr != nil {
				return writeErr
			}
			written = append(written, pw)
			return nil
		},
	}
	t.Cleanup(func() { testRotationHooks = nil })
	return &written
}

func newRotationPool(t *testing.T) (*fakeRotationPool, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &fakeRotationPool{cfg: DatabaseConfig{Username: "privycs", Password: rotOld}, db: db, testErr: map[string]error{}}, mock
}

func TestRotateDatabasePassword_Success(t *testing.T) {
	pool, mock := newRotationPool(t)
	written := withRotationFakes(t, pool, nil)
	mock.ExpectExec(`ALTER USER privycs WITH PASSWORD 'New-`).WillReturnResult(sqlmock.NewResult(0, 0))

	if err := (&SecurityRotationAPI{}).rotateDatabasePasswordSafely(context.Background(), "privycs", rotNew); err != nil {
		t.Fatal(err)
	}
	if len(pool.rotated) != 1 || pool.rotated[0] != rotNew || len(*written) != 1 {
		t.Fatalf("pool %v written %v", pool.rotated, *written)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// Each failure after ALTER USER sets the role back to the old password.
func TestRotateDatabasePassword_RollsBack(t *testing.T) {
	cases := map[string]func(p *fakeRotationPool) error{
		"new password does not connect": func(p *fakeRotationPool) error { p.testErr[rotNew] = errors.New("auth failed"); return nil },
		"pool switch fails":             func(p *fakeRotationPool) error { p.rotateErr = errors.New("swap failed"); return nil },
		"config write fails":            func(p *fakeRotationPool) error { return errors.New("disk full") },
	}
	for name, setup := range cases {
		t.Run(name, func(t *testing.T) {
			pool, mock := newRotationPool(t)
			writeErr := setup(pool)
			withRotationFakes(t, pool, writeErr)
			mock.ExpectExec(`ALTER USER privycs WITH PASSWORD 'New-`).WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectExec(`ALTER USER privycs WITH PASSWORD 'Old-`).WillReturnResult(sqlmock.NewResult(0, 0))
			err := (&SecurityRotationAPI{}).rotateDatabasePasswordSafely(context.Background(), "privycs", rotNew)
			if !errors.Is(err, errDBRotationRolledBack) {
				t.Fatalf("got %v, want a rolled-back error", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("rollback ALTER USER missing: %v", err)
			}
		})
	}
}

func TestRotateDatabasePassword_Refusals(t *testing.T) {
	pool, _ := newRotationPool(t)
	withRotationFakes(t, pool, nil)
	api := &SecurityRotationAPI{}
	for _, pw := range []string{"has space Aa1!xxxxxxxx", "has%percent-Aa1xxxxxxxx", "plus+Sign-Aa1xxxxxxxxx", "quote'Aa1-xxxxxxxxxx"} {
		if err := api.rotateDatabasePasswordSafely(context.Background(), "privycs", pw); err == nil {
			t.Errorf("%q accepted", pw)
		}
	}
	if err := api.rotateDatabasePasswordSafely(context.Background(), "postgres", rotNew); err == nil || !strings.Contains(err.Error(), "connects as") {
		t.Errorf("rotation of another role: %v", err)
	}
	pool.testErr[rotOld] = errors.New("down")
	if err := api.rotateDatabasePasswordSafely(context.Background(), "privycs", rotNew); err == nil {
		t.Error("rotation with an unhealthy current connection")
	}
}

// Without test hooks a rotation never runs under go test: it would change
// the role password and the configuration of the host running the tests.
func TestRotateDatabasePassword_RefusedUnderTest(t *testing.T) {
	testRotationHooks = nil
	if err := (&SecurityRotationAPI{}).rotateDatabasePasswordSafely(context.Background(), "privycs", rotNew); err == nil {
		t.Fatal("rotation ran under go test")
	}
}

func TestGenerateDBPassword(t *testing.T) {
	for i := 0; i < 20; i++ {
		pw, err := generateDBPassword(24)
		if err != nil || len(pw) != 24 || validateRotatableDBPassword(pw) != nil {
			t.Fatalf("%q %v", pw, err)
		}
	}
}

// Saving the database section: a changed password goes through the
// rotation, changed connection details are tested, both at once are
// refused, and without a database control nothing connection-related is
// accepted.
func TestApplyDatabaseChanges(t *testing.T) {
	var rotated, tested int
	h := &ConfigAPIHandler{dbControl: &configDBControl{
		rotate:  func(context.Context, string, string) error { rotated++; return nil },
		current: func() DatabaseConfig { return DatabaseConfig{Host: "localhost", Port: 5432} },
		test: func(c DatabaseConfig) error {
			tested++
			if c.Host == "bad" {
				return errors.New("no route")
			}
			return nil
		},
	}}
	stored := map[string]interface{}{"host": "localhost", "port": float64(5432), "username": "privycs", "password": "old"}
	ctx := context.Background()
	if err := h.applyDatabaseChanges(ctx, map[string]interface{}{"host": "localhost", "password": ""}, stored); err != nil || rotated+tested != 0 {
		t.Fatalf("unchanged save did work: %v", err)
	}
	if err := h.applyDatabaseChanges(ctx, map[string]interface{}{"password": "new"}, stored); err != nil || rotated != 1 {
		t.Fatalf("password change: %v rotated=%d", err, rotated)
	}
	if err := h.applyDatabaseChanges(ctx, map[string]interface{}{"host": "db2"}, stored); err != nil || tested != 1 {
		t.Fatalf("host change: %v tested=%d", err, tested)
	}
	if err := h.applyDatabaseChanges(ctx, map[string]interface{}{"host": "bad"}, stored); err == nil {
		t.Fatal("unreachable host saved")
	}
	if err := h.applyDatabaseChanges(ctx, map[string]interface{}{"host": "db2", "password": "new"}, stored); err == nil {
		t.Fatal("password and host changed in one save")
	}
	if err := (&ConfigAPIHandler{}).applyDatabaseChanges(ctx, map[string]interface{}{"password": "new"}, stored); err == nil {
		t.Fatal("password change accepted without database control")
	}
}

// fakeStartup records persist/undo of the startup password.
type fakeStartup struct {
	checkErr   error
	persistErr error
	persisted  []string
	undone     int
}

func (f *fakeStartup) check() error { return f.checkErr }
func (f *fakeStartup) persist(pw string) (func(), error) {
	if f.persistErr != nil {
		return nil, f.persistErr
	}
	f.persisted = append(f.persisted, pw)
	return func() { f.undone++ }, nil
}

// The startup password (secrets.env) is written with the rotation, undone
// when the config write fails, and a failed check stops before ALTER USER.
func TestRotateDatabasePassword_StartupPassword(t *testing.T) {
	t.Run("persisted on success", func(t *testing.T) {
		pool, mock := newRotationPool(t)
		withRotationFakes(t, pool, nil)
		st := &fakeStartup{}
		testRotationHooks.startup = st
		mock.ExpectExec(`ALTER USER privycs WITH PASSWORD 'New-`).WillReturnResult(sqlmock.NewResult(0, 0))
		if err := (&SecurityRotationAPI{}).rotateDatabasePasswordSafely(context.Background(), "privycs", rotNew); err != nil {
			t.Fatal(err)
		}
		if len(st.persisted) != 1 || st.persisted[0] != rotNew || st.undone != 0 {
			t.Fatalf("startup %+v", st)
		}
	})
	t.Run("undone when config write fails", func(t *testing.T) {
		pool, mock := newRotationPool(t)
		withRotationFakes(t, pool, errors.New("disk full"))
		st := &fakeStartup{}
		testRotationHooks.startup = st
		mock.ExpectExec(`ALTER USER privycs WITH PASSWORD 'New-`).WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec(`ALTER USER privycs WITH PASSWORD 'Old-`).WillReturnResult(sqlmock.NewResult(0, 0))
		err := (&SecurityRotationAPI{}).rotateDatabasePasswordSafely(context.Background(), "privycs", rotNew)
		if !errors.Is(err, errDBRotationRolledBack) || st.undone != 1 {
			t.Fatalf("err %v undone %d", err, st.undone)
		}
	})
	t.Run("persist failure rolls back", func(t *testing.T) {
		pool, mock := newRotationPool(t)
		withRotationFakes(t, pool, nil)
		testRotationHooks.startup = &fakeStartup{persistErr: errors.New("read-only")}
		mock.ExpectExec(`ALTER USER privycs WITH PASSWORD 'New-`).WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec(`ALTER USER privycs WITH PASSWORD 'Old-`).WillReturnResult(sqlmock.NewResult(0, 0))
		if err := (&SecurityRotationAPI{}).rotateDatabasePasswordSafely(context.Background(), "privycs", rotNew); !errors.Is(err, errDBRotationRolledBack) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("failed check stops before ALTER USER", func(t *testing.T) {
		pool, mock := newRotationPool(t)
		withRotationFakes(t, pool, nil)
		testRotationHooks.startup = &fakeStartup{checkErr: errors.New("DATABASE_URL")}
		if err := (&SecurityRotationAPI{}).rotateDatabasePasswordSafely(context.Background(), "privycs", rotNew); err == nil {
			t.Fatal("rotation ran")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestSecretsEnvPasswordStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets.env")
	orig := "PRIVYCS_JWT_SECRET=" + fixtureSecret("j") + "\nPRIVYCS_DB_PASSWORD=" + rotOld + "\n"
	if err := os.WriteFile(path, []byte(orig), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PRIVYCS_DB_PASSWORD", rotOld)
	st := secretsEnvPasswordStore{path: path}
	if err := st.check(); err != nil {
		t.Fatal(err)
	}
	undo, err := st.persist(rotNew)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if !strings.Contains(string(got), "PRIVYCS_DB_PASSWORD="+rotNew) || !strings.Contains(string(got), "PRIVYCS_JWT_SECRET=") || os.Getenv("PRIVYCS_DB_PASSWORD") != rotNew {
		t.Fatalf("persist: %q env-updated=%v", got, os.Getenv("PRIVYCS_DB_PASSWORD") == rotNew)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0600 {
		t.Fatalf("mode %v", fi.Mode())
	}
	undo()
	if got, _ := os.ReadFile(path); string(got) != orig || os.Getenv("PRIVYCS_DB_PASSWORD") != rotOld {
		t.Fatal("undo did not restore")
	}

	// Password only in DATABASE_URL: the rotation cannot change it.
	t.Setenv("PRIVYCS_DB_PASSWORD", "")
	t.Setenv("DATABASE_URL", "postgres://privycs:"+rotOld+"@localhost:5432/privycs")
	if err := st.check(); err == nil {
		t.Fatal("DATABASE_URL password not detected")
	}
	t.Setenv("DATABASE_URL", "")
	if err := st.check(); err != nil {
		t.Fatalf("config-file only: %v", err)
	}
}
