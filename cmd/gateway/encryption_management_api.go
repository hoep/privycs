package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"

	"github.com/hoep/privycs/pkg/logger"
)

// HandleGetEncryptionStatus returns current encryption key status (masked)
func (g *Gateway) HandleGetEncryptionStatus(w http.ResponseWriter, r *http.Request) {
	if g.agentKeyManager == nil || g.connectionPool == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Encryption key manager unavailable", nil)
		return
	}

	// Count encrypted fields in DB
	db := g.connectionPool.GetDB()
	var pskCount, privKeyCount, agentKeyCount int
	_ = db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM wireguard_peers WHERE preshared_key_encrypted IS NOT NULL AND preshared_key_encrypted <> ''").Scan(&pskCount)
	_ = db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM wireguard_peers WHERE private_key_encrypted IS NOT NULL AND private_key_encrypted <> ''").Scan(&privKeyCount)
	_ = db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM agent_encryption_keys WHERE is_active = true").Scan(&agentKeyCount)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		// A hash of the key: identifies it, reveals nothing of it.
		"key_fingerprint": g.agentKeyManager.keyFingerprint(),
		"key_source":      getKeySource(),
		"encrypted_psks":  pskCount,
		"encrypted_keys":  privKeyCount,
		"agent_keys":      agentKeyCount,
	})
}

func getKeySource() string {
	derived, fromMachineID := derivedMasterKey()
	if key := os.Getenv("PRIVYCS_MASTER_KEY"); key != "" && key != derived {
		if _, err := os.Stat(agentSecretsFile); err == nil {
			return "secrets.env (persistent)"
		}
		return "environment variable"
	}
	// Without a key of its own the gateway derives one from the machine ID, or
	// from the hostname when there is none, and keeps it in secrets.env. Every
	// local user can derive it as well; a rotation replaces it by a random one.
	if fromMachineID {
		return "derived from machine-id (readable by local users; rotate to store a key in secrets.env)"
	}
	return "derived from hostname (guessable; rotate to store a key in secrets.env)"
}

// HandleGenerateKey generates a cryptographically secure master key
func (g *Gateway) HandleGenerateKey(w http.ResponseWriter, r *http.Request) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to generate key", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"key":     hex.EncodeToString(b),
		"length":  64,
	})
}

const (
	// rotationLockTimeout bounds the wait for the EXCLUSIVE table locks. Waiting
	// forever would let one stuck writer hang the rotation (and, through the
	// locks, every writer behind it). Timing out aborts the rotation, which is
	// always safe.
	rotationLockTimeout = "30s"

	// lateResealMaxPasses bounds the post-commit reconciliation loop (see
	// resealLateWrites). Each pass drains the writers that were blocked on the
	// rotation's locks, so the loop converges in practice on the first pass.
	lateResealMaxPasses = 3

	// lateResealTimeout detaches the reconciliation from the HTTP request: the
	// admin's browser giving up must never leave a secret sealed under a key
	// that has already been discarded.
	lateResealTimeout = 2 * time.Minute
)

// agentKeyColumn is master-sealed BY CONSTRUCTION (AgentKeyManager.storeAgentKey
// calls km.EncryptKey), and it is the keystone of the whole scheme: every
// agent-key envelope in the database is recoverable ONLY through it.
var agentKeyColumn = encryptedColumn{table: "agent_encryption_keys", column: "encryption_key_encrypted"}

// misnamedMasterSealedColumns hold a master-key envelope but were NOT given the
// "_encrypted" suffix, so the catalog scan below cannot find them by name.
//
// openvpn_interfaces.tls_crypt_v2_server_key is written as a master-key envelope
// (openvpn_interfaces_api.go:540 on create, :769 on switching into tls-crypt-v2)
// and read back through the tolerant decryptKeyMaterial
// (openvpn_clients_lifecycle.go:237), which hands an unopenable value to the
// agent VERBATIM. Leaving it out of the rotation would therefore destroy the
// tls-crypt-v2 wrapping key silently -- every client config generated afterwards
// would carry a base64 blob instead of the key. Discovery is still driven by the
// catalog (a column listed here but absent from the schema is simply not
// returned), so this list only widens the WHERE clause, it never invents a column.
var misnamedMasterSealedColumns = []encryptedColumn{
	{table: "openvpn_interfaces", column: "tls_crypt_v2_server_key"},
	// JWT HMAC secrets of sites and VPN clients (credential_secret_storage.go).
	// Not re-sealing them would lock every site and client out after a rotation.
	{table: "agent_credentials", column: "jwt_secret"},
	{table: "connect_client_credentials", column: "jwt_secret"},
}

// encryptedColumn is one "*_encrypted" column the rotation must consider.
type encryptedColumn struct {
	table  string
	column string
}

func (c encryptedColumn) String() string { return c.table + "." + c.column }

// rotationUpdate is a single row that the CURRENT master key provably opens and
// that has been re-encrypted under the NEW key.
type rotationUpdate struct {
	col encryptedColumn
	// id is the primary key rendered as text: the affected tables mix integer
	// and uuid primary keys (live: 20 integer, 5 uuid), so a typed id cannot
	// address all of them. The previous implementation scanned into an int and
	// so could not read the uuid-keyed tables at all.
	id string
	// oldValue is the write guard -- the UPDATE applies only if the stored value
	// is still the exact envelope that was read and decrypted.
	oldValue string
	newValue string
	// plainHash pins the plaintext WITHOUT retaining it: the post-rotation
	// self-check re-reads the row, decrypts it with the NEW key, and compares
	// hashes. Keeping the plaintext itself in memory for the length of the
	// rotation would be gratuitous exposure.
	plainHash [32]byte
}

// colStat is the per-column tally reported back to the admin.
type colStat struct {
	Column   string `json:"column"`
	Scanned  int    `json:"scanned"`
	Resealed int    `json:"reencrypted"`
	Skipped  int    `json:"skipped"`
}

// rotationPlan is the fully validated set of writes for one rotation. It is
// built completely in memory BEFORE anything is written, so that any problem is
// discovered while a rollback is still free.
type rotationPlan struct {
	updates []rotationUpdate
	// skipped counts values the current master key does NOT open: agent-key
	// envelopes and legacy plaintext. Both are left byte-for-byte alone. They
	// are NOT errors -- see the fail-safe contract on HandleChangeMasterKey.
	skipped  int
	scanned  int
	verified int
	stats    map[encryptedColumn]*colStat
}

func (p *rotationPlan) stat(c encryptedColumn) *colStat {
	if p.stats == nil {
		p.stats = map[encryptedColumn]*colStat{}
	}
	if p.stats[c] == nil {
		p.stats[c] = &colStat{Column: c.String()}
	}
	return p.stats[c]
}

// byColumn renders the per-column tally in a stable order for the API response.
func (p *rotationPlan) byColumn() []colStat {
	out := make([]colStat, 0, len(p.stats))
	for _, s := range p.stats {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Column < out[j].Column })
	return out
}

// discoverEncryptedColumns lists every "*_encrypted" column in the schema.
//
// The column list is read from the catalog rather than hardcoded because a
// hardcoded list is precisely what made this handler destroy data: it named
// three columns while the schema had grown to 45, and one of those three names
// ("agent_encryption_keys.encrypted_key") did not even exist -- the error was
// swallowed by an `if err == nil`. Discovery means a column introduced by a
// future migration is covered on day one instead of quietly falling out of
// coverage.
//
// A column this routine cannot safely address is a HARD ERROR, never a silent
// skip: a table with no "id" column, or a value type that is not text, would be
// exactly the kind of invisible coverage gap being fixed here.
func discoverEncryptedColumns(ctx context.Context, tx *sql.Tx) ([]encryptedColumn, error) {
	const q = `
		SELECT c.table_name, c.column_name, c.data_type,
		       EXISTS (SELECT 1 FROM information_schema.columns i
		               WHERE i.table_schema = c.table_schema
		                 AND i.table_name = c.table_name
		                 AND i.column_name = 'id') AS has_id
		FROM information_schema.columns c
		JOIN information_schema.tables t
		  ON t.table_schema = c.table_schema
		 AND t.table_name = c.table_name
		 AND t.table_type = 'BASE TABLE'
		WHERE c.table_schema = 'public'
		  AND (c.column_name LIKE '%\_encrypted'
		       OR (c.table_name || '.' || c.column_name) = ANY($1))
		ORDER BY c.table_name, c.column_name`

	misnamed := make([]string, len(misnamedMasterSealedColumns))
	for i, c := range misnamedMasterSealedColumns {
		misnamed[i] = c.String()
	}

	rows, err := tx.QueryContext(ctx, q, pq.Array(misnamed))
	if err != nil {
		return nil, fmt.Errorf("discover encrypted columns: %w", err)
	}
	defer closeRows(rows)

	var cols []encryptedColumn
	var unaddressable []string
	for rows.Next() {
		var table, column, dataType string
		var hasID bool
		if err := rows.Scan(&table, &column, &dataType, &hasID); err != nil {
			return nil, fmt.Errorf("scan encrypted column: %w", err)
		}
		switch {
		case !hasID:
			unaddressable = append(unaddressable, table+"."+column+" (table has no id column)")
		case dataType != "text" && dataType != "character varying":
			unaddressable = append(unaddressable, table+"."+column+" (unsupported type "+dataType+")")
		default:
			cols = append(cols, encryptedColumn{table: table, column: column})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate encrypted columns: %w", err)
	}
	if len(unaddressable) > 0 {
		return nil, fmt.Errorf("cannot safely rotate these columns, refusing to rotate anything: %s",
			strings.Join(unaddressable, "; "))
	}
	if len(cols) == 0 {
		return nil, fmt.Errorf("no encrypted columns discovered - refusing to rotate")
	}
	return cols, nil
}

// lockEncryptedTables takes an EXCLUSIVE lock on every table holding an
// encrypted column, BEFORE the first value is read.
//
// Without this the rotation runs at READ COMMITTED with no locks, so a row
// INSERTed by a concurrent request after that column's SELECT is never seen by
// the rotation: it stays sealed under the master key that the rotation is about
// to discard, and is lost. EXCLUSIVE is the correct strength -- it blocks every
// writer (INSERT/UPDATE/DELETE take ROW EXCLUSIVE, which conflicts) while still
// permitting plain SELECT (ACCESS SHARE), so the rest of the gateway keeps
// serving reads for the ~1s the rotation takes.
//
// The tables are locked in one statement in sorted order so that two rotations,
// or a rotation and any other multi-table locker, can never deadlock by taking
// the same locks in a different order.
func lockEncryptedTables(ctx context.Context, tx *sql.Tx, cols []encryptedColumn) error {
	seen := map[string]bool{}
	var tables []string
	for _, c := range cols {
		if !seen[c.table] {
			seen[c.table] = true
			tables = append(tables, c.table)
		}
	}
	sort.Strings(tables)

	quoted := make([]string, len(tables))
	for i, t := range tables {
		quoted[i] = pq.QuoteIdentifier(t)
	}

	if _, err := tx.ExecContext(ctx, "SET LOCAL lock_timeout = '"+rotationLockTimeout+"'"); err != nil {
		return fmt.Errorf("set lock_timeout: %w", err)
	}
	// #nosec G202 -- table names come from information_schema and are quoted with
	// pq.QuoteIdentifier; no user input reaches this statement.
	if _, err := tx.ExecContext(ctx, "LOCK TABLE "+strings.Join(quoted, ", ")+" IN EXCLUSIVE MODE"); err != nil {
		return fmt.Errorf("lock %d tables in EXCLUSIVE mode (a long-running writer may be holding one; "+
			"nothing was changed): %w", len(tables), err)
	}
	logger.Info("[Encryption] Locked %d tables in EXCLUSIVE mode for the rotation window", len(tables))
	return nil
}

// readColumn loads every non-empty value of one encrypted column, keyed by the
// primary key rendered as text.
func readColumn(ctx context.Context, tx *sql.Tx, c encryptedColumn) (map[string]string, error) {
	// #nosec G201 -- identifiers come from information_schema and are quoted with
	// pq.QuoteIdentifier; no user input reaches this statement.
	sel := fmt.Sprintf("SELECT id::text, %s FROM %s WHERE %s IS NOT NULL AND %s <> ''",
		pq.QuoteIdentifier(c.column), pq.QuoteIdentifier(c.table),
		pq.QuoteIdentifier(c.column), pq.QuoteIdentifier(c.column))

	rows, err := tx.QueryContext(ctx, sel)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", c, err)
	}
	defer closeRows(rows)

	out := map[string]string{}
	for rows.Next() {
		var id, stored string
		if err := rows.Scan(&id, &stored); err != nil {
			return nil, fmt.Errorf("scan %s: %w", c, err)
		}
		out[id] = stored
	}
	return out, rows.Err()
}

// planColumn re-encrypts, under newKM, every value of one column that the
// CURRENT master key opens. Any value that does not open is skipped.
func (g *Gateway) planColumn(ctx context.Context, tx *sql.Tx, c encryptedColumn, newKM *AgentKeyManager, plan *rotationPlan) error {
	stored, err := readColumn(ctx, tx, c)
	if err != nil {
		return err
	}
	st := plan.stat(c)

	for id, val := range stored {
		plan.scanned++
		st.Scanned++

		// Only values the CURRENT master key opens are ours to rotate. Anything
		// else is an agent-key envelope (which survives the rotation on its own,
		// because the agent key itself is re-wrapped in this same transaction)
		// or legacy plaintext. Leave both byte-for-byte alone.
		plain, decErr := g.agentKeyManager.decryptKey(val)
		if decErr != nil {
			plan.skipped++
			st.Skipped++
			continue
		}

		newEnc, encErr := newKM.EncryptKey(plain)
		if encErr != nil {
			return fmt.Errorf("re-encrypt %s id=%s: %w", c, id, encErr)
		}
		plan.updates = append(plan.updates, rotationUpdate{
			col: c, id: id, oldValue: val, newValue: newEnc,
			plainHash: sha256.Sum256([]byte(plain)),
		})
		st.Resealed++
	}
	return nil
}

// applyRotation writes the planned updates. A write that matches no row means
// the value changed underneath the plan; that value would be left sealed under
// the key we are about to discard, so it aborts the rotation.
func applyRotation(ctx context.Context, tx *sql.Tx, plan *rotationPlan) error {
	for _, u := range plan.updates {
		// #nosec G201 -- identifiers come from information_schema and are quoted with
		// pq.QuoteIdentifier; no user input reaches this statement.
		upd := fmt.Sprintf("UPDATE %s SET %s = $1 WHERE id::text = $2 AND %s = $3",
			pq.QuoteIdentifier(u.col.table), pq.QuoteIdentifier(u.col.column), pq.QuoteIdentifier(u.col.column))
		res, err := tx.ExecContext(ctx, upd, u.newValue, u.id, u.oldValue)
		if err != nil {
			return fmt.Errorf("update %s id=%s: %w", u.col, u.id, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("update %s id=%s: rows affected: %w", u.col, u.id, err)
		}
		if n == 0 {
			return fmt.Errorf("update %s id=%s matched no row: the value changed during the rotation; "+
				"it would be left sealed under the discarded key", u.col, u.id)
		}
	}
	return nil
}

// verifyRotation is the post-rotation self-check, and it is the single control
// that turns this endpoint from a data-destruction hazard into a safe operation.
//
// It runs INSIDE the transaction, AFTER every UPDATE and BEFORE the COMMIT. It
// re-reads each rewritten row FROM THE DATABASE (not from memory) and proves
// three things about it:
//
//  1. the stored bytes are exactly what was written  -- catches truncation or any
//     silent transformation by the column type;
//  2. the stored envelope OPENS with the NEW master key -- catches a key/envelope
//     mismatch while the OLD key is still available to undo everything;
//  3. it opens to the SAME plaintext as before        -- catches a value crossed
//     between rows.
//
// A single failure rolls the whole rotation back and leaves the old key in
// place. Verifying only the in-memory round-trip would prove nothing about what
// the database actually holds, which is the only thing that survives the commit.
func verifyRotation(ctx context.Context, tx *sql.Tx, plan *rotationPlan, newKM *AgentKeyManager) error {
	byCol := map[encryptedColumn][]*rotationUpdate{}
	for i := range plan.updates {
		u := &plan.updates[i]
		byCol[u.col] = append(byCol[u.col], u)
	}

	for c, ups := range byCol {
		stored, err := readColumn(ctx, tx, c)
		if err != nil {
			return fmt.Errorf("self-check: re-read %s: %w", c, err)
		}
		for _, u := range ups {
			got, ok := stored[u.id]
			if !ok {
				return fmt.Errorf("self-check FAILED: %s id=%s disappeared during the rotation", c, u.id)
			}
			if got != u.newValue {
				return fmt.Errorf("self-check FAILED: %s id=%s does not hold the bytes that were written "+
					"(stored value was altered or truncated by the database)", c, u.id)
			}
			plain, decErr := newKM.decryptKey(got)
			if decErr != nil {
				return fmt.Errorf("self-check FAILED: %s id=%s does NOT decrypt with the new master key: %w", c, u.id, decErr)
			}
			if sha256.Sum256([]byte(plain)) != u.plainHash {
				return fmt.Errorf("self-check FAILED: %s id=%s decrypts to different content than it held "+
					"before the rotation", c, u.id)
			}
			plan.verified++
		}
	}

	if plan.verified != len(plan.updates) {
		return fmt.Errorf("self-check FAILED: only %d of %d re-encrypted values could be verified",
			plan.verified, len(plan.updates))
	}
	return nil
}

// verifyNoOldKeyValuesRemain is the COMPLETENESS proof for the rotation, run
// INSIDE the transaction AFTER applyRotation/verifyRotation and BEFORE the
// secrets.env write and COMMIT, while a rollback is still free.
//
// verifyRotation proves the values the rotation DISCOVERED now open with the new
// key. It cannot prove anything about a master-sealed column the discovery MISSED
// -- one not named "*_encrypted" and not in misnamedMasterSealedColumns. Such a
// column is never read by planColumn, so its value stays sealed under the old
// master key and becomes permanently unreadable the moment the caller discards
// that key after COMMIT. That is the exact gap this closes.
//
// It scans EVERY text / character varying column in schema 'public' (BASE TABLEs)
// -- not just the discovered set, because the gap is precisely the UNDISCOVERED
// columns -- and tries to open each non-empty value with the OLD master key, using
// the SAME primitive planColumn uses: g.agentKeyManager.decryptKey. At this point
// in rotateMasterKey the key manager STILL holds the OLD key (the caller swaps to
// the new key only after COMMIT), so a successful open means the value is a
// master envelope that was NOT re-encrypted -- an orphan-in-waiting. Any such hit
// ABORTS the rotation naming table.column; the deferred rollback fires and nothing
// commits.
//
// No false positives: decryptKey is master-ONLY. It base64-decodes and runs
// AES-256-GCM Open with the master key alone; it never tries an agent key. An
// agent-key envelope was sealed with a different AES key, so its GCM auth tag
// fails and decryptKey returns an error -- it is NOT flagged. Legacy plaintext
// either fails base64 decoding or fails the auth tag, so it is not flagged either.
// (This is why the tolerant decryptKeyMaterial accessor must NOT be used here: it
// also tries every agent key, which would flag every agent-key envelope in the DB
// and falsely abort the rotation.) After a complete rotation nothing opens with
// the old key: discovered columns now hold new-key envelopes, and agent-key
// envelopes and plaintext never opened with the master key at all.
//
// COST: one SELECT per text column across the whole public schema, each value
// run through one cheap AES-GCM Open that fails fast on a non-envelope. This runs
// once per (rare, admin-triggered) rotation, under the EXCLUSIVE locks already
// held on the encrypted tables, so a full text-column scan here is acceptable.
func (g *Gateway) verifyNoOldKeyValuesRemain(ctx context.Context, tx *sql.Tx) error {
	cols, err := sweepTextColumns(ctx, tx)
	if err != nil {
		return err
	}
	logger.Info("[Encryption] Completeness sweep: scanning %d text columns for any value still sealed under the old key", len(cols))
	for _, c := range cols {
		values, err := readColumnValues(ctx, tx, c)
		if err != nil {
			return err
		}
		for _, val := range values {
			// decryptKey is master-only (see the doc comment): a success here means
			// this value is a master envelope the rotation did NOT re-encrypt, and it
			// would be orphaned the instant the old key is discarded.
			if _, decErr := g.agentKeyManager.decryptKey(val); decErr == nil {
				return fmt.Errorf("completeness check FAILED: %s still holds a value that opens with the OLD master "+
					"key -- it is master-sealed but was not discovered for re-encryption, and would be orphaned when the "+
					"old key is discarded. Refusing to rotate. Add this column to the rotation (rename it to *_encrypted "+
					"or list it in misnamedMasterSealedColumns) before rotating again", c)
			}
		}
	}
	return nil
}

// sweepTextColumns lists every text / character varying column in schema 'public'
// (BASE TABLEs only). Unlike discoverEncryptedColumns it filters ONLY by type,
// not by name, because the completeness sweep must see the columns discovery
// cannot -- the undiscovered master-sealed ones are exactly the gap. No id column
// is required: the sweep only READS values to test them, it never addresses a row
// for UPDATE, so a table without an id is scanned like any other.
func sweepTextColumns(ctx context.Context, tx *sql.Tx) ([]encryptedColumn, error) {
	const q = `
		SELECT c.table_name, c.column_name
		FROM information_schema.columns c
		JOIN information_schema.tables t
		  ON t.table_schema = c.table_schema
		 AND t.table_name = c.table_name
		 AND t.table_type = 'BASE TABLE'
		WHERE c.table_schema = 'public'
		  AND c.data_type IN ('text', 'character varying')
		ORDER BY c.table_name, c.column_name`

	rows, err := tx.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("sweep text columns: %w", err)
	}
	defer closeRows(rows)

	var cols []encryptedColumn
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			return nil, fmt.Errorf("scan text column: %w", err)
		}
		cols = append(cols, encryptedColumn{table: table, column: column})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate text columns: %w", err)
	}
	return cols, nil
}

// readColumnValues loads every non-empty value of one column WITHOUT an id. The
// completeness sweep only needs the values to decrypt-test them, so it works on
// tables that have no id column (readColumn, which selects id::text for UPDATE
// addressing, would fail on those).
func readColumnValues(ctx context.Context, tx *sql.Tx, c encryptedColumn) ([]string, error) {
	// #nosec G201 -- identifiers come from information_schema and are quoted with
	// pq.QuoteIdentifier; no user input reaches this statement.
	sel := fmt.Sprintf("SELECT %s FROM %s WHERE %s IS NOT NULL AND %s <> ''",
		pq.QuoteIdentifier(c.column), pq.QuoteIdentifier(c.table),
		pq.QuoteIdentifier(c.column), pq.QuoteIdentifier(c.column))

	rows, err := tx.QueryContext(ctx, sel)
	if err != nil {
		return nil, fmt.Errorf("read values of %s: %w", c, err)
	}
	defer closeRows(rows)

	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("scan value of %s: %w", c, err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// HandleChangeMasterKey changes the master key and re-encrypts every value that
// the current master key seals.
//
// FAIL-SAFE CONTRACT. Each clause exists because its absence destroyed, or would
// have destroyed, live key material irreversibly:
//
//  1. EVERY master-sealed column is rotated: the "*_encrypted" columns, discovered
//     from the catalog at run time, PLUS the columns that hold an envelope without
//     carrying the suffix (misnamedMasterSealedColumns). The previous implementation
//     hardcoded three columns while the schema had 45, so on every rotation the
//     other 42 stayed sealed under a key that no longer existed anywhere. Worse, one of the three names was wrong
//     (agent_encryption_keys."encrypted_key" does not exist) and the error was
//     swallowed -- so the agent keys, on which ~730 further envelopes depend, were
//     never re-wrapped either. Every reader of these columns is deliberately
//     tolerant and passes an unopenable blob through VERBATIM, so nothing errored:
//     the loss surfaced days later as unrelated breakage.
//
//  2. Only values the CURRENT master key actually OPENS are re-encrypted. A value
//     that does not open is an agent-key envelope or legacy plaintext, and is left
//     BYTE-FOR-BYTE alone and counted as "skipped", never as an error. Agent-key
//     envelopes need no rewrite: the agent keys themselves live in
//     agent_encryption_keys, which this rotation DOES re-wrap, so they keep
//     opening. Re-wrapping them here would store master(agent(secret)) and break
//     them. (A later reader must not "fix" the skip count by force-writing them.)
//
//  3. The rotation window is closed with EXCLUSIVE table locks, so no row can be
//     written into a rotated table between the read and the commit.
//
//  4. Every rewritten row is re-read from the DATABASE and decrypted with the NEW
//     key BEFORE the commit (verifyRotation). Any failure rolls everything back.
//
//  5. COMPLETENESS: before the commit, verifyNoOldKeyValuesRemain scans EVERY
//     text column in the schema and aborts if ANY value still opens with the old
//     key. verifyRotation proves the discovered values moved to the new key; this
//     proves nothing master-sealed was MISSED by discovery (a column not named
//     "*_encrypted" and not in misnamedMasterSealedColumns) and thus left to be
//     orphaned when the old key is discarded.
//
//  6. ANY uncertainty aborts the entire rotation with a ROLLBACK and no key swap.
//     Refusing is recoverable; proceeding is not.
//
//  7. The new key is persisted to secrets.env BEFORE the COMMIT, so a persist
//     failure (permissions, disk full) still rolls the database back. If the COMMIT
//     then fails, secrets.env is restored from its backup.
//
// This handler was sealed until 2026-07-15 because an earlier version re-sealed 3
// of 45 *_encrypted columns and swallowed the error from a misspelled agent-key
// column name, silently orphaning ~729 of 798 encrypted values on every rotation
// while reporting 200 OK. It was unsealed only after the rewrite above was proven
// all-or-nothing by two verifier layers: the sqlmock contract suite in
// encryption_rotation_atomicity_test.go (a corrupted re-read issues ROLLBACK and
// never COMMIT, the in-memory key never moves, every verifyRotation rejection
// branch fires) and the real-PostgreSQL suite in
// encryption_rotation_atomicity_integration_test.go (a fault-injected row rolls
// the whole transaction back committing NOTHING against the real migrated schema,
// including a clean-updating table's row, and catalog discovery finds the real
// columns on the happy path).
func (g *Gateway) HandleChangeMasterKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NewKey string `json:"new_key"`
		// Generate makes the server create the key; it never leaves the
		// server (it is written to secrets.env only).
		Generate bool `json:"generate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request", nil)
		return
	}
	if req.Generate && req.NewKey == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to generate key", nil)
			return
		}
		req.NewKey = hex.EncodeToString(b)
	}
	if len(req.NewKey) < 32 {
		respondWithError(w, http.StatusBadRequest, "Key must be at least 32 characters", nil)
		return
	}
	if g.agentKeyManager == nil || g.connectionPool == nil {
		respondWithError(w, http.StatusInternalServerError, "Key rotation aborted: encryption key manager unavailable", nil)
		return
	}

	newKM := keyManagerForKeyString(req.NewKey)
	if bytes.Equal(newKM.masterKey, g.agentKeyManager.key()) {
		respondWithError(w, http.StatusBadRequest, "The new key is identical to the current key", nil)
		return
	}
	// Snapshot the OLD key before anything can swap it: resealLateWrites needs it
	// after the commit to recognise a straggler written under it.
	oldKM := &AgentKeyManager{masterKey: bytes.Clone(g.agentKeyManager.key())}

	plan, err := g.rotateMasterKey(r.Context(), req.NewKey, newKM)
	if err != nil {
		logger.Error("[Encryption] Master key rotation ABORTED (nothing was changed): %v", err)
		respondWithError(w, http.StatusInternalServerError, "Key rotation aborted: nothing was changed", err)
		return
	}

	// Committed. Only now is it safe to discard the old key.
	g.agentKeyManager.setKey(newKM.masterKey)

	late, converged := g.resealLateWrites(oldKM, newKM)

	logger.Info("[Encryption] Master key rotated: %d values re-encrypted and verified, %d left untouched "+
		"(agent-key envelopes or legacy plaintext), %d late writes re-sealed", len(plan.updates), plan.skipped, late)

	writeRotationResponse(w, plan, late, converged)
}

// rotateMasterKey performs the whole rotation in ONE transaction and returns the
// plan it committed. Every error path leaves the database and the master key
// exactly as they were.
func (g *Gateway) rotateMasterKey(ctx context.Context, newKey string, newKM *AgentKeyManager) (*rotationPlan, error) {
	tx, err := g.connectionPool.GetDB().BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("start transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			if rbErr := tx.Rollback(); rbErr != nil && rbErr != sql.ErrTxDone {
				logger.Warning("[Encryption] Rollback of the aborted rotation failed: %v", rbErr)
			}
		}
	}()

	plan, err := g.buildRotationPlan(ctx, tx, newKM)
	if err != nil {
		return nil, err
	}
	if err := applyRotation(ctx, tx, plan); err != nil {
		return nil, err
	}
	// The self-check runs against the DATABASE, inside the transaction, while a
	// rollback is still free.
	if err := verifyRotation(ctx, tx, plan, newKM); err != nil {
		return nil, err
	}
	logger.Info("[Encryption] Self-check passed: all %d re-encrypted values decrypt with the new key", plan.verified)

	// COMPLETENESS proof, inside the same transaction, while a rollback is still
	// free. verifyRotation proves the discovered values open with the NEW key; this
	// proves the CONVERSE across the WHOLE schema -- that nothing anywhere still
	// opens with the OLD key -- so an undiscovered master-sealed column cannot be
	// silently left behind when the old key is discarded.
	if err := g.verifyNoOldKeyValuesRemain(ctx, tx); err != nil {
		return nil, err
	}

	// Persist BEFORE the commit: a committed rotation whose key never reached
	// secrets.env is unrecoverable at the next restart.
	secretsBackup, hadSecrets := backupSecretsEnv()
	prevEnv, hadEnv := os.LookupEnv("PRIVYCS_MASTER_KEY")
	restore := func() {
		restoreSecretsEnv(secretsBackup, hadSecrets)
		if hadEnv {
			_ = os.Setenv("PRIVYCS_MASTER_KEY", prevEnv)
		} else {
			_ = os.Unsetenv("PRIVYCS_MASTER_KEY")
		}
	}
	if err := saveMasterKeyToSecretsEnv(newKey); err != nil {
		restore()
		return nil, fmt.Errorf("persist the new master key to secrets.env: %w", err)
	}
	if err := tx.Commit(); err != nil {
		restore()
		return nil, fmt.Errorf("commit: %w", err)
	}
	committed = true
	return plan, nil
}

// buildRotationPlan locks the tables, reads every encrypted column and re-seals,
// in memory only, everything the current key opens. Nothing is written here.
func (g *Gateway) buildRotationPlan(ctx context.Context, tx *sql.Tx, newKM *AgentKeyManager) (*rotationPlan, error) {
	cols, err := discoverEncryptedColumns(ctx, tx)
	if err != nil {
		return nil, err
	}
	// Lock BEFORE the first read, so that nothing can be inserted behind the scan.
	if err := lockEncryptedTables(ctx, tx, cols); err != nil {
		return nil, err
	}
	logger.Info("[Encryption] Rotating across %d encrypted columns", len(cols))

	plan := &rotationPlan{}
	for _, c := range cols {
		if err := g.planColumn(ctx, tx, c, newKM, plan); err != nil {
			return nil, fmt.Errorf("planning %s: %w", c, err)
		}
	}
	if err := plan.guardAgainstOrphaning(); err != nil {
		return nil, err
	}
	logger.Info("[Encryption] Plan: %d values scanned, %d master-sealed to re-encrypt, %d skipped "+
		"(agent-key envelopes or legacy plaintext, left untouched)", plan.scanned, len(plan.updates), plan.skipped)
	return plan, nil
}

// guardAgainstOrphaning refuses rotations that would throw away the only key
// that can open data still in the database.
func (p *rotationPlan) guardAgainstOrphaning() error {
	// An agent key that the current master key cannot open is NOT a "foreign
	// envelope" to be skipped: agent_encryption_keys is master-sealed by
	// construction, so a value that will not open is an agent key we are about to
	// orphan -- and with it EVERY agent-key envelope belonging to that agent
	// (live: 646 WireGuard + 53 IPSec values hang off these 6 rows). Refuse.
	if st := p.stats[agentKeyColumn]; st != nil && st.Skipped > 0 {
		return fmt.Errorf("%d of %d rows in %s cannot be opened with the current master key. They are "+
			"master-sealed by construction, so the running key does not match this database. Rotating would "+
			"permanently orphan every agent-key-sealed secret. Refusing", st.Skipped, st.Scanned, agentKeyColumn)
	}

	// Nothing at all opens, yet secrets are stored: the running master key does
	// not belong to this database (typically a volatile auto-generated key after a
	// restart without secrets.env). Rotating would re-seal nothing AND overwrite
	// PRIVYCS_MASTER_KEY, destroying the last record of the key that could have
	// opened these values.
	if p.scanned > 0 && len(p.updates) == 0 {
		return fmt.Errorf("the current master key opens none of the %d stored secrets. Rotating now would "+
			"re-encrypt nothing and overwrite the only key that might still open them. Refusing", p.scanned)
	}
	return nil
}

// resealLateWrites closes the last, narrow window that table locks alone cannot.
//
// A request that encrypted its secret with the OLD key in Go, and only THEN
// reached its INSERT, blocks on the rotation's EXCLUSIVE locks and lands its
// (old-key) ciphertext just after the commit. Its row would then be the one
// value in the database sealed under a key nobody has any more.
//
// So, with the new key already live, sweep for any value that still opens with
// the OLD key and re-seal it. After the swap no new old-key ciphertext can be
// produced, so each pass strictly drains the backlog and the loop converges --
// in practice on the first pass, which normally finds nothing at all.
//
// It runs on a detached context: the admin's browser giving up must not leave a
// secret behind under a discarded key.
func (g *Gateway) resealLateWrites(oldKM, newKM *AgentKeyManager) (int, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), lateResealTimeout)
	defer cancel()

	total := 0
	for pass := 1; pass <= lateResealMaxPasses; pass++ {
		n, err := g.resealPass(ctx, oldKM, newKM)
		total += n
		if err != nil {
			logger.Error("[Encryption] CRITICAL: the post-rotation sweep for late writes failed on pass %d: %v. "+
				"A secret written during the rotation window may still be sealed under the previous master key.", pass, err)
			return total, false
		}
		if n == 0 {
			return total, true
		}
		logger.Warning("[Encryption] Post-rotation sweep pass %d re-sealed %d value(s) written during the rotation window", pass, n)
	}
	logger.Error("[Encryption] CRITICAL: the post-rotation sweep did not converge after %d passes. "+
		"A secret may still be sealed under the previous master key.", lateResealMaxPasses)
	return total, false
}

// resealPass is one locked sweep for values still sealed under the old key.
func (g *Gateway) resealPass(ctx context.Context, oldKM, newKM *AgentKeyManager) (int, error) {
	tx, err := g.connectionPool.GetDB().BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("start sweep transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			if rbErr := tx.Rollback(); rbErr != nil && rbErr != sql.ErrTxDone {
				logger.Warning("[Encryption] Rollback of the post-rotation sweep failed: %v", rbErr)
			}
		}
	}()

	cols, err := discoverEncryptedColumns(ctx, tx)
	if err != nil {
		return 0, err
	}
	if err := lockEncryptedTables(ctx, tx, cols); err != nil {
		return 0, err
	}

	plan := &rotationPlan{}
	for _, c := range cols {
		if err := resealColumnFromOldKey(ctx, tx, c, oldKM, newKM, plan); err != nil {
			return 0, err
		}
	}
	if len(plan.updates) == 0 {
		return 0, nil
	}
	if err := applyRotation(ctx, tx, plan); err != nil {
		return 0, err
	}
	if err := verifyRotation(ctx, tx, plan, newKM); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit sweep: %w", err)
	}
	committed = true
	return len(plan.updates), nil
}

// resealColumnFromOldKey plans a re-seal for every value of one column that the
// OLD key still opens. A value sealed with the NEW key cannot open with the old
// one, and an agent-key envelope opens with neither, so both are left alone.
func resealColumnFromOldKey(ctx context.Context, tx *sql.Tx, c encryptedColumn, oldKM, newKM *AgentKeyManager, plan *rotationPlan) error {
	stored, err := readColumn(ctx, tx, c)
	if err != nil {
		return err
	}
	for id, val := range stored {
		plain, decErr := oldKM.decryptKey(val)
		if decErr != nil {
			continue
		}
		newEnc, encErr := newKM.EncryptKey(plain)
		if encErr != nil {
			return fmt.Errorf("re-encrypt late write %s id=%s: %w", c, id, encErr)
		}
		plan.updates = append(plan.updates, rotationUpdate{
			col: c, id: id, oldValue: val, newValue: newEnc,
			plainHash: sha256.Sum256([]byte(plain)),
		})
	}
	return nil
}

func writeRotationResponse(w http.ResponseWriter, plan *rotationPlan, late int, converged bool) {
	resp := map[string]interface{}{
		"success":       true,
		"reencrypted":   len(plan.updates),
		"verified":      plan.verified,
		"scanned":       plan.scanned,
		"skipped":       plan.skipped,
		"columns":       len(plan.stats),
		"late_resealed": late,
		"by_column":     plan.byColumn(),
		// Retained for API compatibility. The rotation is all-or-nothing: on
		// success there are no errors, and any error aborts with HTTP 500.
		"errors":      []string{},
		"error_count": 0,
	}
	if !converged {
		resp["warning"] = "The rotation committed, but the sweep for values written during the rotation window " +
			"did not complete. Check the gateway log for [Encryption] CRITICAL entries."
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// backupSecretsEnv captures the current secrets file so a failed COMMIT can put
// it back. The bool reports whether the file existed at all.
func backupSecretsEnv() ([]byte, bool) {
	content, err := os.ReadFile(agentSecretsFile)
	if err != nil {
		return nil, false
	}
	return content, true
}

// restoreSecretsEnv undoes saveMasterKeyToSecretsEnv after a failed COMMIT.
// Best effort: a failure here is logged loudly because it leaves the persisted
// key out of step with the database.
func restoreSecretsEnv(backup []byte, existed bool) {
	if !existed {
		if err := os.Remove(agentSecretsFile); err != nil && !os.IsNotExist(err) {
			logger.Error("[Encryption] CRITICAL: failed to remove secrets.env written by an aborted rotation: %v", err)
		}
		return
	}
	if err := os.WriteFile(agentSecretsFile, backup, 0600); err != nil {
		logger.Error("[Encryption] CRITICAL: failed to restore secrets.env after an aborted rotation: %v. "+
			"The persisted master key may no longer match the database; restore it from backup before restarting.", err)
	}
}

// HandleReReadKeysFromAgents reads keys from WireGuard on agents and re-encrypts
func (g *Gateway) HandleReReadKeysFromAgents(w http.ResponseWriter, r *http.Request) {
	logger.Info("[Encryption] Starting re-read of all WireGuard keys from agents")

	db := g.connectionPool.GetDB()

	// Get all interfaces grouped by agent (exclude overlay providers -- no live peers)
	rows, err := db.QueryContext(r.Context(), `
		SELECT DISTINCT wi.interface_name, wi.agent_id
		FROM wireguard_interfaces wi
		JOIN wireguard_peers wp ON wp.interface_id = wi.id
		WHERE wp.preshared_key_encrypted IS NOT NULL AND wp.preshared_key_encrypted <> ''
		AND wi.interface_role NOT IN ('overlay_providers', 'overlay')`)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query interfaces", nil)
		return
	}

	type ifaceInfo struct {
		Name    string
		AgentID string
	}
	var ifaces []ifaceInfo
	for rows.Next() {
		var info ifaceInfo
		_ = rows.Scan(&info.Name, &info.AgentID)
		ifaces = append(ifaces, info)
	}
	if err := rows.Err(); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query interfaces", nil)
		return
	}
	_ = rows.Close()

	updated := 0
	errors := []string{}

	for _, iface := range ifaces {
		// Send command to agent to read PSKs
		result, err := g.SendCommandAndWait(iface.AgentID, "read_wireguard_preshared_keys", map[string]interface{}{
			"interface": iface.Name,
		}, 30*time.Second)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s@%s: agent command failed: %v", iface.Name, iface.AgentID, err))
			continue
		}

		// Result is nested under "result" key from CommandResult
		resultData, ok := result["result"].(map[string]interface{})
		if !ok {
			errors = append(errors, fmt.Sprintf("%s@%s: no result data in response", iface.Name, iface.AgentID))
			continue
		}
		pskMap, ok := resultData["preshared_keys"].(map[string]interface{})
		if !ok {
			errors = append(errors, fmt.Sprintf("%s@%s: invalid response format", iface.Name, iface.AgentID))
			continue
		}

		for pubKey, pskVal := range pskMap {
			psk, ok := pskVal.(string)
			if !ok || psk == "" || psk == "(none)" {
				continue
			}

			// Encrypt with current master key
			encrypted, err := g.agentKeyManager.EncryptKey(psk)
			if err != nil {
				errors = append(errors, fmt.Sprintf("encrypt PSK for %s: %v", pubKey, err))
				continue
			}

			// Update DB
			result, err := db.ExecContext(r.Context(), `UPDATE wireguard_peers SET preshared_key_encrypted = $1
				WHERE public_key = $2 AND interface_id IN (
					SELECT id FROM wireguard_interfaces WHERE interface_name = $3 AND agent_id = $4
				)`, encrypted, pubKey, iface.Name, iface.AgentID)
			if err != nil {
				errors = append(errors, fmt.Sprintf("DB update for %s: %v", pubKey, err))
				continue
			}
			rowsAffected, _ := result.RowsAffected()
			updated += int(rowsAffected)
		}
	}

	logger.Info("[Encryption] Re-read complete: %d PSKs updated, %d errors", updated, len(errors))

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"updated":     updated,
		"errors":      errors,
		"error_count": len(errors),
	})
}

// storeDerivedMasterKey adds the derived key to secrets.env. It never replaces one:
// a gateway started by hand, without the environment of its service, does not know
// the key in the file, and everything encrypted depends on that one.
func storeDerivedMasterKey(key string) error {
	content, err := os.ReadFile(agentSecretsFile)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(content), "\n") {
		if stored, found := strings.CutPrefix(strings.TrimPrefix(strings.TrimSpace(line), "export "), "PRIVYCS_MASTER_KEY="); found && stored != "" {
			return errors.New("the file contains a key that this process was not started with")
		}
	}
	return saveMasterKeyToSecretsEnv(key)
}

func saveMasterKeyToSecretsEnv(newKey string) error {
	// #nosec G101 -- filesystem path to the secrets file, not a credential value
	secretsPath := agentSecretsFile
	// A test must point agentSecretsFile at a temp dir; never write the
	// installed secrets.env from go test.
	if testing.Testing() && strings.HasPrefix(filepath.Clean(secretsPath), "/etc/") {
		return fmt.Errorf("refusing to write %s under go test", secretsPath)
	}

	content, err := os.ReadFile(secretsPath)
	if err != nil {
		// Create new file
		content = []byte("# Privycs Secrets - DO NOT COMMIT TO GIT\n")
	}

	lines := strings.Split(string(content), "\n")
	found := false
	for i, line := range lines {
		if strings.HasPrefix(line, "PRIVYCS_MASTER_KEY=") {
			lines[i] = "PRIVYCS_MASTER_KEY=" + newKey
			found = true
			break
		}
	}
	if !found {
		lines = append(lines, "PRIVYCS_MASTER_KEY="+newKey)
	}

	// Atomic: a half-written secrets.env would lose every key in it at the
	// next start, not only the master key.
	if err := writeFileAtomic(secretsPath, []byte(strings.Join(lines, "\n")), 0600); err != nil {
		return err
	}
	// The running process now uses this key too; the status reports its source
	// from the environment.
	return os.Setenv("PRIVYCS_MASTER_KEY", newKey)
}

// keyManagerForKeyString derives the AES-256 key from a master key STRING exactly
// as NewAgentKeyManager does (SHA-256 of the key material), so that a key rotated
// through this endpoint is byte-identical to the same key loaded at startup.
func keyManagerForKeyString(keyStr string) *AgentKeyManager {
	hash := sha256.Sum256([]byte(keyStr))
	return &AgentKeyManager{masterKey: hash[:]}
}

// encryptWithKey encrypts plaintext using a specific key string (for key rotation)
// Derives the AES key via SHA-256 hash, same as NewAgentKeyManager
func encryptWithKey(keyStr, plaintext string) (string, error) {
	return keyManagerForKeyString(keyStr).EncryptKey(plaintext)
}
