package main

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

const s2sTestPSK = "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=" // 32 bytes, base64

func s2sPSKHandler(t *testing.T) (*SiteToSiteWizardHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	gw := &Gateway{
		connectionPool:  &ConnectionPoolManager{currentDB: db},
		agentKeyManager: &AgentKeyManager{masterKey: []byte("0123456789abcdef0123456789abcdef")},
	}
	return &SiteToSiteWizardHandler{gateway: gw}, mock
}

// GUARANTEE: the [Peer] block of every link side carries the preshared key,
// for the listening and for the dialing side.
func TestS2SPeerConfig_CarriesPresharedKey(t *testing.T) {
	server := s2sPeerConfig(linkSideParams{peerPubKey: "PUB", isServer: true, presharedKey: s2sTestPSK}, "10.0.0.2/32")
	client := s2sPeerConfig(linkSideParams{peerPubKey: "PUB", peerEndpoint: "198.51.100.1:51830", presharedKey: s2sTestPSK}, "10.0.0.1/32")
	for name, conf := range map[string]string{"server": server, "client": client} {
		if !strings.Contains(conf, "PublicKey = PUB\nPresharedKey = "+s2sTestPSK+"\n") {
			t.Errorf("%s: PresharedKey missing or misplaced:\n%s", name, conf)
		}
	}
	if !strings.Contains(client, "Endpoint = 198.51.100.1:51830") || strings.Contains(server, "Endpoint") {
		t.Errorf("endpoint handling changed:\nserver=%s\nclient=%s", server, client)
	}
	if strings.Contains(s2sPeerConfig(linkSideParams{peerPubKey: "PUB", isServer: true}, "10.0.0.2/32"), "PresharedKey") {
		t.Error("no PresharedKey line expected without a key")
	}
}

// GUARANTEE: an uploaded device config dictates the key (also "none");
// every other link gets a fresh key, except two external devices of which
// one keeps its own config.
func TestMixedLinkPSK(t *testing.T) {
	upload := func(psk string) quickLinkRequest {
		return quickLinkRequest{SiteA: quickLinkSide{PrivateKey: "PRIV", PresharedKey: psk}}
	}
	if got, err := mixedLinkPSK(upload(s2sTestPSK), mixedSide{}, mixedSide{external: true}); err != nil || got != s2sTestPSK {
		t.Fatalf("upload with key: got %q, %v", got, err)
	}
	if got, err := mixedLinkPSK(upload(""), mixedSide{}, mixedSide{external: true}); err != nil || got != "" {
		t.Fatalf("upload without key: got %q, %v", got, err)
	}
	if _, err := mixedLinkPSK(upload("not-a-key"), mixedSide{}, mixedSide{external: true}); err == nil {
		t.Fatal("invalid uploaded key accepted")
	}
	got, err := mixedLinkPSK(quickLinkRequest{}, mixedSide{}, mixedSide{external: true})
	if err != nil || !isWGPresharedKey(got) {
		t.Fatalf("agent + external: got %q, %v", got, err)
	}
	if got, _ := mixedLinkPSK(quickLinkRequest{}, mixedSide{external: true, generated: true}, mixedSide{external: true}); got != "" {
		t.Fatalf("external + ingested external must not get a key, got %q", got)
	}
}

var linkContextQuery = regexp.QuoteMeta(`SELECT site_a_agent_id, site_a_interface_id, site_b_agent_id, site_b_interface_id`)

func expectAgentLink(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(linkContextQuery).WithArgs("L1").WillReturnRows(
		sqlmock.NewRows([]string{"a", "ai", "b", "bi", "n", "t"}).AddRow("agent-a", 11, "agent-b", 22, "FSN-X", ""))
	mock.ExpectQuery(`SELECT COALESCE\(interface_name`).WithArgs(11).WillReturnRows(
		sqlmock.NewRows([]string{"n", "p"}).AddRow("wg_FSN_X", "PUBA"))
	mock.ExpectQuery(`SELECT COALESCE\(interface_name`).WithArgs(22).WillReturnRows(
		sqlmock.NewRows([]string{"n", "p"}).AddRow("wg_FSN_X", "PUBB"))
	mock.ExpectQuery(`SELECT preshared_key_encrypted FROM wireguard_peers`).WithArgs(11, "PUBB").WillReturnRows(
		sqlmock.NewRows([]string{"psk"}).AddRow(nil))
	mock.ExpectQuery(`SELECT preshared_key_encrypted FROM wireguard_peers`).WithArgs(22, "PUBA").WillReturnRows(
		sqlmock.NewRows([]string{"psk"}).AddRow(nil))
}

const pskUpdate = `UPDATE wireguard_peers SET preshared_key_encrypted`

// expectRestore expects both DB rows to be written back to "no key".
func expectRestore(mock sqlmock.Sqlmock) {
	mock.ExpectExec(pskUpdate).WithArgs(11, "PUBB", "").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(pskUpdate).WithArgs(22, "PUBA", "").WillReturnResult(sqlmock.NewResult(0, 1))
}

func swapPSKSender(t *testing.T, fn func(agentID string, args map[string]interface{}) error) {
	t.Helper()
	orig := sendPeerPSKCommand
	sendPeerPSKCommand = func(_ *Gateway, agentID string, args map[string]interface{}) error { return fn(agentID, args) }
	t.Cleanup(func() { sendPeerPSKCommand = orig })
}

// GUARANTEE: both ends get the SAME new key for the OTHER end's public key,
// and the key is stored encrypted on both peer rows.
func TestRotateLinkPSK_SetsSameKeyOnBothEnds(t *testing.T) {
	h, mock := s2sPSKHandler(t)
	expectAgentLink(mock)
	mock.ExpectExec(`UPDATE wireguard_peers SET preshared_key_encrypted`).WithArgs(11, "PUBB", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE wireguard_peers SET preshared_key_encrypted`).WithArgs(22, "PUBA", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))

	sent := map[string]map[string]interface{}{}
	swapPSKSender(t, func(agentID string, args map[string]interface{}) error { sent[agentID] = args; return nil })

	if err := h.rotateLinkPSK(context.Background(), "L1"); err != nil {
		t.Fatal(err)
	}
	a, b := sent["agent-a"], sent["agent-b"]
	if a["public_key"] != "PUBB" || b["public_key"] != "PUBA" || a["interface"] != "wg_FSN_X" {
		t.Fatalf("wrong peers: %v / %v", a, b)
	}
	psk, _ := a["preshared_key"].(string)
	if !isWGPresharedKey(psk) || b["preshared_key"] != psk {
		t.Fatal("both ends must get the same valid key")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: when an end fails (its outcome is unknown), BOTH ends and both
// DB rows are set back to their previous key (here: none).
func TestRotateLinkPSK_RestoresBothEnds(t *testing.T) {
	h, mock := s2sPSKHandler(t)
	expectAgentLink(mock)
	expectRestore(mock)
	var calls []string
	swapPSKSender(t, func(agentID string, args map[string]interface{}) error {
		calls = append(calls, agentID+":"+args["preshared_key"].(string))
		if agentID == "agent-b" {
			return errors.New("offline")
		}
		return nil
	})
	if err := h.rotateLinkPSK(context.Background(), "L1"); err == nil {
		t.Fatal("expected error")
	}
	if len(calls) != 4 || calls[2] != "agent-a:" || calls[3] != "agent-b:" {
		t.Fatalf("calls = %q, want both ends restored to no key", calls)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: a DB store failure after both agents applied the key also
// restores both ends, so live state and DB never disagree.
func TestRotateLinkPSK_StoreFailureRestores(t *testing.T) {
	h, mock := s2sPSKHandler(t)
	expectAgentLink(mock)
	mock.ExpectExec(pskUpdate).WithArgs(11, "PUBB", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(pskUpdate).WithArgs(22, "PUBA", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 0))
	expectRestore(mock)
	var restored []string
	swapPSKSender(t, func(agentID string, args map[string]interface{}) error {
		if args["preshared_key"] == "" {
			restored = append(restored, agentID)
		}
		return nil
	})
	if err := h.rotateLinkPSK(context.Background(), "L1"); err == nil {
		t.Fatal("expected error (0 rows updated)")
	}
	if strings.Join(restored, ",") != "agent-a,agent-b" {
		t.Fatalf("restored = %v", restored)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: links with an external device are refused (its config is not
// ours to change); no agent is contacted.
func TestRotateLinkPSK_RefusesExternalLink(t *testing.T) {
	h, mock := s2sPSKHandler(t)
	mock.ExpectQuery(linkContextQuery).WithArgs("L2").WillReturnRows(
		sqlmock.NewRows([]string{"a", "ai", "b", "bi", "n", "t"}).AddRow("agent-a", 11, "", nil, "BOX", ""))
	swapPSKSender(t, func(string, map[string]interface{}) error { t.Fatal("agent contacted"); return nil })
	err := h.rotateLinkPSK(context.Background(), "L2")
	if err == nil || !strings.Contains(err.Error(), "two agents") {
		t.Fatalf("err = %v", err)
	}
}

// GUARANTEE: a stored key that cannot be decrypted is an error, never an
// empty key (that would render a config the other end rejects).
func TestLoadS2SPeerPSK(t *testing.T) {
	h, mock := s2sPSKHandler(t)
	enc, err := h.gateway.agentKeyManager.EncryptKey(s2sTestPSK)
	if err != nil {
		t.Fatal(err)
	}
	q := `SELECT preshared_key_encrypted FROM wireguard_peers`
	mock.ExpectQuery(q).WithArgs(1, "P").WillReturnRows(sqlmock.NewRows([]string{"p"}).AddRow(enc))
	mock.ExpectQuery(q).WithArgs(1, "P").WillReturnRows(sqlmock.NewRows([]string{"p"}).AddRow("garbage"))
	mock.ExpectQuery(q).WithArgs(1, "P").WillReturnRows(sqlmock.NewRows([]string{"p"}))

	if got, err := h.loadS2SPeerPSK(context.Background(), "agent-a", 1, "P"); err != nil || got != s2sTestPSK {
		t.Fatalf("decrypt: got %q, %v", got, err)
	}
	if _, err := h.loadS2SPeerPSK(context.Background(), "agent-a", 1, "P"); err == nil {
		t.Fatal("undecryptable key accepted")
	}
	if got, err := h.loadS2SPeerPSK(context.Background(), "agent-a", 1, "P"); err != nil || got != "" {
		t.Fatalf("missing peer: got %q, %v", got, err)
	}
}
