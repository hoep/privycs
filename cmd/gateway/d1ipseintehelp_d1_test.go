package main

import (
	"context"
	"testing"
)

func TestD1IpseInteHelp_resolveIPSecCertPaths_dbErrorNoAppends(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	localCertID := 10
	caID := 20
	iface := &IPSecInterface{
		IPSecInterfaceAuth: IPSecInterfaceAuth{
			LocalCertID: &localCertID,
			CAID:        &caID,
		},
	}

	localCerts, caCerts := gw.resolveIPSecCertPaths(context.Background(), iface)
	if len(localCerts) != 0 {
		t.Fatalf("expected no local certs on DB error, got %+v", localCerts)
	}
	if len(caCerts) != 0 {
		t.Fatalf("expected no CA certs on DB error, got %+v", caCerts)
	}
}

func TestD1IpseInteHelp_linkCertToInterface_bothBranchesNoPanic(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	// certID > 0 branch (SetInterfaceCAAndCert)
	gw.linkCertToInterface(context.Background(), 1, 2, 3)
	// certID <= 0 branch (SetInterfaceCA)
	gw.linkCertToInterface(context.Background(), 1, 2, 0)
}

func TestD1IpseInteHelp_buildIPSecConnectionTSOverrides_dbErrorReturnsNil(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	overrides, _ := gw.buildIPSecConnectionTSOverrides(context.Background(), 1)
	if overrides != nil {
		t.Fatalf("expected nil overrides on DB error, got %+v", overrides)
	}
}

func TestD1IpseInteHelp_extractCertSubjectDN_dbErrorReturnsEmpty(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}

	dn := gw.extractCertSubjectDN(context.Background(), 1)
	if dn != "" {
		t.Fatalf("expected empty DN on DB error, got %q", dn)
	}
}
