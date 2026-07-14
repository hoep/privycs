package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestNoGatewayCallerUsesNilResealEAPSync pins the invariant that the live
// incident violated.
//
// ipsec_eap_users.password_encrypted is MASTER-KEY field encryption, NOT
// agent-bound key material. The create path seals it with the master key
// (EncryptedString.Value), encryption_backfill.go lists it in
// masterKeyEncryptedColumns, and the ONLY reader — getIPSecEAPUsers, which builds
// the eap_users block of the ipsec_start_interface payload — goes through
// EncryptedString.Scan, which tries the MASTER key and NOTHING else. On failure it
// does not error: it passes the raw stored blob through VERBATIM, so strongSwan is
// handed base64 as the EAP secret and every EAP login fails with "credentials
// invalid", silently.
//
// The master key is GLOBAL, so a master envelope is agent-independent: copying one
// verbatim onto a clone that lives on another agent is perfectly openable there.
// Byte-identical source and clone blobs are therefore CORRECT, not a defect — this
// column has no per-agent envelope to re-seal to.
//
// The defect is the opposite: an AGENT-KEY envelope reaching this column. The twin
// CREATE path used to run it through reEncryptKeyMaterial on the false premise that
// it shared the envelope of ipsec_connections.eap_password_encrypted (which IS
// agent-key material). It does not. That sealed the clone's row with the TARGET
// AGENT's key, which the master-key-only reader above cannot open at all.
//
// Hence the wiring rule this test enforces. repository.SyncEAPUsersToClone is the
// thin wrapper that calls SyncEAPUsersToCloneWithReseal(..., nil), and a nil seam
// means "return stored unchanged" — a verbatim copy. That is safe for a source row
// that is already a master envelope, but it silently PROPAGATES a source row that
// is itself agent-key sealed. Every cmd/gateway path that reconciles EAP users onto
// a CLONE must therefore go through g.syncIPSecEAPUsers, which recovers the
// plaintext with the tolerant accessor, re-seals it with the MASTER key (the one
// envelope the deploy-time reader can open, on any agent), repairs a clone row that
// is already agent-key sealed, and REFUSES to write a secret it cannot re-seal.
//
// This is a source-level guard on purpose: the defect is not a wrong value that
// a value-assertion could catch, it is a wrong CALL — picking the nil-seam
// overload. That is only observable at the call site, and it is invisible at
// runtime because the corrupt write succeeds.
//
// Live evidence this guard exists for (md5 of password_encrypted; all four rows
// hold the SAME plaintext, verified against the live DB):
//
//	ipsShield1  source, agent-privycs-dev         md5 b761e4e6  MASTER envelope  -> correct
//	ipsShield2  clone,  agent-privycs-edge2  md5 b761e4e6  MASTER envelope  -> correct (byte-identical is fine: a master blob is agent-independent)
//	ipsShield3  clone,  agent-privycs-edge-arm     md5 bb7acf1f  AGENT-key sealed -> THE DEFECT
//	ipsShieldUS clone,  agent-privycs-us          md5 8ed1abbe  AGENT-key sealed -> THE DEFECT
func TestNoGatewayCallerUsesNilResealEAPSync(t *testing.T) {
	// Matches the nil-seam wrapper but NOT SyncEAPUsersToCloneWithReseal: after
	// "Clone" the resealing overload continues with "WithReseal", not "(".
	nilSeamCall := regexp.MustCompile(`SyncEAPUsersToClone\(`)

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read cmd/gateway: %v", err)
	}

	var offenders []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Clean(name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			if nilSeamCall.MatchString(line) {
				offenders = append(offenders,
					name+":"+itoa(i+1)+": "+strings.TrimSpace(line))
			}
		}
	}

	if len(offenders) > 0 {
		t.Errorf("cmd/gateway reconciles IPSec EAP users onto a clone through the NIL-reseal wrapper "+
			"repository.SyncEAPUsersToClone, which copies the source agent's ciphertext verbatim onto a "+
			"clone on a different agent (the clone can never decrypt it, and the write does not error).\n"+
			"Use the resealing path g.syncIPSecEAPUsers(ctx, db, srcID, cloneID) instead.\n"+
			"Offending call sites:\n  %s", strings.Join(offenders, "\n  "))
	}
}

// itoa avoids pulling strconv in for a single line number.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
