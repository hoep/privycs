package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newAAKMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

// ---- AgentSQL ----

// TestAgentSQL_SetSuricataInstalled covers happy path and exec error.
//
// The expectation used to pin `UPDATE agents SET suricata_installed = $1`.
// There is no `agents` table (SELECT to_regclass('agents') is NULL) and no
// `suricata_installed` column anywhere, so that statement failed on every
// call. Suricata state lives in suricata_status, which is an append-only
// timeseries keyed by (agent_id, timestamp). The corrected statement appends
// a new row and carries the previous row's version/interface/home_net/mode
// forward via a LATERAL lookup, so flipping `installed` does not blank the
// rest of the agent's Suricata state. Both of those are the guarantee, so
// both are pinned.
func TestAgentSQL_SetSuricataInstalled(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO suricata_status \(agent_id, installed, version, interface, home_net, mode, timestamp\)[\s\S]*LEFT JOIN LATERAL[\s\S]*FROM suricata_status\s+WHERE agent_id = \$1\s+ORDER BY timestamp DESC`).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAgentSQL(db).SetSuricataInstalled(context.Background(), "agent-1", true); err != nil {
			t.Fatalf("SetSuricataInstalled: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`INSERT INTO suricata_status`).
			WillReturnError(errors.New("boom"))

		if err := NewAgentSQL(db).SetSuricataInstalled(context.Background(), "agent-1", false); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAgentSQL_TouchCredentialLastUsed covers happy path and exec error.
func TestAgentSQL_TouchCredentialLastUsed(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE agent_credentials SET last_used_at = NOW`).
			WithArgs("agent-1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAgentSQL(db).TouchCredentialLastUsed(context.Background(), "agent-1"); err != nil {
			t.Fatalf("TouchCredentialLastUsed: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE agent_credentials`).
			WithArgs("agent-1").
			WillReturnError(errors.New("boom"))

		if err := NewAgentSQL(db).TouchCredentialLastUsed(context.Background(), "agent-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAgentSQL_GetPublicFQDN covers happy path and query error.
func TestAgentSQL_GetPublicFQDN(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`SELECT public_fqdn FROM agent_configurations WHERE agent_id = \$1`).
			WithArgs("agent-1").
			WillReturnRows(sqlmock.NewRows([]string{"public_fqdn"}).AddRow("a.example"))

		fqdn, err := NewAgentSQL(db).GetPublicFQDN(context.Background(), "agent-1")
		if err != nil {
			t.Fatalf("GetPublicFQDN: %v", err)
		}
		if !fqdn.Valid || fqdn.String != "a.example" {
			t.Errorf("fqdn = %+v, want a.example", fqdn)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`SELECT public_fqdn FROM agent_configurations`).
			WithArgs("agent-1").
			WillReturnError(errors.New("boom"))

		if _, err := NewAgentSQL(db).GetPublicFQDN(context.Background(), "agent-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAgentSQL_GetDNSIPv4Primary covers happy path and query error.
func TestAgentSQL_GetDNSIPv4Primary(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`SELECT dns_ipv4_primary FROM agent_configurations WHERE agent_id = \$1`).
			WithArgs("agent-1").
			WillReturnRows(sqlmock.NewRows([]string{"dns_ipv4_primary"}).AddRow("10.0.0.1"))

		dns, err := NewAgentSQL(db).GetDNSIPv4Primary(context.Background(), "agent-1")
		if err != nil {
			t.Fatalf("GetDNSIPv4Primary: %v", err)
		}
		if dns.String != "10.0.0.1" {
			t.Errorf("dns = %+v, want 10.0.0.1", dns)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`SELECT dns_ipv4_primary FROM agent_configurations`).
			WithArgs("agent-1").
			WillReturnError(errors.New("boom"))

		if _, err := NewAgentSQL(db).GetDNSIPv4Primary(context.Background(), "agent-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAgentSQL_ListActive covers happy path (one row scanned + fields), the
// query error path, and a scan-failure row that is silently skipped.
//
// The expectation used to pin `FROM agents a LEFT JOIN agent_configurations`.
// There is no `agents` table, so the join -- and therefore ListActive -- failed
// on every call. agent_configurations is the real (and only) agent registry, so
// the corrected query selects from it directly and filters status = 'active';
// that filter is the whole point of "ListActive", so it is pinned too.
func TestAgentSQL_ListActive(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM agent_configurations\s+WHERE status = 'active'`).
			WillReturnRows(sqlmock.NewRows([]string{"agent_id", "display_name", "fqdn", "ipv4", "country"}).
				AddRow("agent-1", "Site One", "a.example", "1.2.3.4", "AT"))

		agents, err := NewAgentSQL(db).ListActive(context.Background())
		if err != nil {
			t.Fatalf("ListActive: %v", err)
		}
		if len(agents) != 1 || agents[0].AgentID != "agent-1" || agents[0].CountryCode != "AT" {
			t.Errorf("unexpected agents: %+v", agents)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("query error", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM agent_configurations`).
			WillReturnError(errors.New("boom"))

		if _, err := NewAgentSQL(db).ListActive(context.Background()); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("scan failure skipped", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		// Two columns where the scan expects five forces a per-row scan error;
		// the method silently continues, yielding an empty slice.
		mock.ExpectQuery(`FROM agent_configurations`).
			WillReturnRows(sqlmock.NewRows([]string{"agent_id", "display_name"}).
				AddRow("agent-1", "Site One"))

		agents, err := NewAgentSQL(db).ListActive(context.Background())
		if err != nil {
			t.Fatalf("ListActive: %v", err)
		}
		if len(agents) != 0 {
			t.Errorf("agents = %+v, want empty (scan skipped)", agents)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// ---- AgentKeySQL ----

// TestAgentKeySQL_ListAllAgentKeysRows covers happy path and query error.
func TestAgentKeySQL_ListAllAgentKeysRows(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM agent_encryption_keys\s+WHERE agent_id = \$1`).
			WithArgs("agent-1").
			WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow("cipher"))

		rows, err := NewAgentKeySQL(db).ListAllAgentKeysRows(context.Background(), "agent-1")
		if err != nil {
			t.Fatalf("ListAllAgentKeysRows: %v", err)
		}
		defer func() { _ = rows.Close() }()
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM agent_encryption_keys`).
			WithArgs("agent-1").
			WillReturnError(errors.New("boom"))

		if _, err := NewAgentKeySQL(db).ListAllAgentKeysRows(context.Background(), "agent-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAgentKeySQL_UpdateKeyLastUsed covers happy path and exec error.
func TestAgentKeySQL_UpdateKeyLastUsed(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE agent_encryption_keys\s+SET last_used = NOW`).
			WithArgs("agent-1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewAgentKeySQL(db).UpdateKeyLastUsed(context.Background(), "agent-1"); err != nil {
			t.Fatalf("UpdateKeyLastUsed: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE agent_encryption_keys`).
			WithArgs("agent-1").
			WillReturnError(errors.New("boom"))

		if err := NewAgentKeySQL(db).UpdateKeyLastUsed(context.Background(), "agent-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAgentKeySQL_CountRows covers the three stats Row readers.
func TestAgentKeySQL_CountRows(t *testing.T) {
	cases := []struct {
		name    string
		pattern string
		call    func(*AgentKeySQL) *sql.Row
	}{
		{"CountActiveKeysRow", `WHERE is_active = true`, func(r *AgentKeySQL) *sql.Row { return r.CountActiveKeysRow(context.Background()) }},
		{"CountActiveKeyAgentsRow", `COUNT\(DISTINCT agent_id\)`, func(r *AgentKeySQL) *sql.Row { return r.CountActiveKeyAgentsRow(context.Background()) }},
		{"CountKeysTodayRow", `DATE\(created_at\) = CURRENT_DATE`, func(r *AgentKeySQL) *sql.Row { return r.CountKeysTodayRow(context.Background()) }},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			db, mock := newAAKMock(t)
			defer func() { _ = db.Close() }()

			mock.ExpectQuery(c.pattern).
				WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(7))

			var n int
			if err := c.call(NewAgentKeySQL(db)).Scan(&n); err != nil {
				t.Fatalf("%s scan: %v", c.name, err)
			}
			if n != 7 {
				t.Errorf("n = %d, want 7", n)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("expectations: %v", err)
			}
		})
	}
}

// ---- APIKeySQL ----

// TestAPIKeySQL_InsertAPIKeyRow verifies the insert returns the created row.
func TestAPIKeySQL_InsertAPIKeyRow(t *testing.T) {
	db, mock := newAAKMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO api_keys`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("key-1"))

	args := []interface{}{"user-1", "name", "prefix", "hash", "scopes", nil}
	var id string
	if err := NewAPIKeySQL(db).InsertAPIKeyRow(context.Background(), args...).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != "key-1" {
		t.Errorf("id = %q, want key-1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAPIKeySQL_ListUserAPIKeysRows covers happy path and query error.
func TestAPIKeySQL_ListUserAPIKeysRows(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM api_keys\s+WHERE user_id = \$1`).
			WithArgs("user-1").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("key-1"))

		rows, err := NewAPIKeySQL(db).ListUserAPIKeysRows(context.Background(), "user-1")
		if err != nil {
			t.Fatalf("ListUserAPIKeysRows: %v", err)
		}
		defer func() { _ = rows.Close() }()
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM api_keys`).
			WithArgs("user-1").
			WillReturnError(errors.New("boom"))

		if _, err := NewAPIKeySQL(db).ListUserAPIKeysRows(context.Background(), "user-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestAPIKeySQL_ListAllAPIKeysRows covers the admin list-all read.
func TestAPIKeySQL_ListAllAPIKeysRows(t *testing.T) {
	db, mock := newAAKMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM api_keys ak\s+LEFT JOIN users`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("key-1"))

	rows, err := NewAPIKeySQL(db).ListAllAPIKeysRows(context.Background())
	if err != nil {
		t.Fatalf("ListAllAPIKeysRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAPIKeySQL_RevokeAPIKeyAsAdmin covers happy path and exec error.
func TestAPIKeySQL_RevokeAPIKeyAsAdmin(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE api_keys SET revoked_at = NOW`).
			WithArgs("key-1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		res, err := NewAPIKeySQL(db).RevokeAPIKeyAsAdmin(context.Background(), "key-1")
		if err != nil {
			t.Fatalf("RevokeAPIKeyAsAdmin: %v", err)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			t.Errorf("rows = %d, want 1", n)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newAAKMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE api_keys SET revoked_at`).
			WithArgs("key-1").
			WillReturnError(errors.New("boom"))

		if _, err := NewAPIKeySQL(db).RevokeAPIKeyAsAdmin(context.Background(), "key-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}
