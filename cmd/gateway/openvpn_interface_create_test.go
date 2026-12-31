package main

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/pem"
	"math/big"
	"net/http"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/testutil"
)

// Only a CA of the same site that can sign may be used for a new server.
func TestOpenvpnCAForNewServer(t *testing.T) {
	t.Parallel()
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	_, ecKey := testOpenVPNCA(t)
	pair := func(signer crypto.Signer, until time.Duration) (string, string) {
		tmpl := &x509.Certificate{
			SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"},
			NotBefore: time.Now().Add(-2 * time.Hour), NotAfter: time.Now().Add(until),
			IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, signer.Public(), signer)
		if err != nil {
			t.Fatal(err)
		}
		keyDER, err := x509.MarshalPKCS8PrivateKey(signer)
		if err != nil {
			t.Fatal(err)
		}
		return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
			string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
	}

	for _, tc := range []struct {
		name, agent string
		signer      crypto.Signer
		until       time.Duration
		missing     bool
		want        int
	}{
		{name: "usable", agent: "agent-1", signer: rsaKey, until: time.Hour},
		{name: "other site", agent: "agent-2", signer: rsaKey, until: time.Hour, want: http.StatusBadRequest},
		{name: "expired", agent: "agent-1", signer: rsaKey, until: -time.Hour, want: http.StatusBadRequest},
		{name: "key the agent cannot use", agent: "agent-1", signer: ecKey, until: time.Hour, want: http.StatusBadRequest},
		{name: "missing", agent: "agent-1", missing: true, want: http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := testutil.NewSQLMock(t)
			g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}
			query := mock.ExpectQuery(`FROM openvpn_certificate_authorities ca.*WHERE ca\.id`).WithArgs(1)
			var cert, key string
			if tc.missing {
				query.WillReturnError(sql.ErrNoRows)
			} else {
				cert, key = pair(tc.signer, tc.until)
				query.WillReturnRows(caRowFullWith(cert, key, "the CA's list"))
			}
			ca, status, err := g.openvpnCAForNewServer(context.Background(), tc.agent, 1)
			if status != tc.want || (err != nil) != (tc.want != 0) {
				t.Fatalf("status %d, error %v; want status %d", status, err, tc.want)
			}
			if tc.want == 0 && (ca.cert != cert || ca.key != key || ca.crl != "the CA's list") {
				t.Fatal("CA, key or revocation list not taken from the row")
			}
		})
	}
}

// What the operator set reaches the site; what is left out stays left out, so
// that the site and the row use the same defaults.
func TestOpenvpnCreateData(t *testing.T) {
	t.Parallel()
	d := openvpnCreateData(&OpenVPNInterfaceCreateRequest{InterfaceName: "ovpn1"}, nil, "", nil)
	for _, key := range []string{"auth_digest", "keepalive_interval", "keepalive_timeout", "max_clients", "log_verbosity", "ca_cert", "ca_key", "ca_crl"} {
		if _, ok := d[key]; ok {
			t.Errorf("%s sent although not set", key)
		}
	}
	d = openvpnCreateData(&OpenVPNInterfaceCreateRequest{AuthDigest: "SHA512", KeepaliveInterval: 5, KeepaliveTimeout: 30, MaxClients: 7, LogVerbosity: 4},
		nil, "", &openvpnSharedCA{cert: "c", key: "k", crl: "l"})
	for key, want := range map[string]interface{}{"auth_digest": "SHA512", "keepalive_interval": 5, "keepalive_timeout": 30,
		"max_clients": 7, "log_verbosity": 4, "ca_cert": "c", "ca_key": "k", "ca_crl": "l"} {
		if d[key] != want {
			t.Errorf("%s = %v, want %v", key, d[key], want)
		}
	}
}
