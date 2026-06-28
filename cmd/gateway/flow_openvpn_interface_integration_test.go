//go:build integration

package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"
)

// TestFlowOpenVPNInterface drives the OpenVPN INTERFACE + CLIENT persistence
// flow end-to-end against a REAL PostgreSQL container booted by
// newIntegrationGateway. It is the sibling of TestFlowOpenVPNCert: that test
// owns the CA/cert/revoke/CRL state machine, so this one deliberately does NOT
// re-exercise revocation/CRL and instead focuses on the create+persist+read-back
// loop the real HandleCreateOpenVPNInterface / HandleCreateOpenVPNClient handlers
// delegate to:
//
//  1. AGENT PRESENCE -- register an in-memory AgentConnection{ID,Authenticated}
//     in g.agents and assert g.GetAgentByID resolves it. Both create handlers
//     short-circuit at this exact presence check (404 "Agent not found or not
//     connected") before any DB work, so this is the real gate the flow passes.
//  2. SEED CA        -- generate a real self-signed CA (Go crypto/x509) and
//     persist it via the real OpenVPNCARepository.Create. The client-create
//     handler requires iface.CAID != nil, so the interface must carry a CA.
//  3. CREATE IFACE   -- GetByName (the handler's duplicate guard, expect none)
//     then OpenVPNInterfacesRepository.Create bound to the CA. Assert the
//     openvpn_interfaces row landed with the expected agent_id/name/type/role,
//     CA link, listen_port/protocol/server_network, and default 'inactive'
//     status, and that GetByName now resolves it.
//  4. CREATE CLIENT  -- GetByName (duplicate guard) then
//     OpenVPNClientsRepository.Create -- the "initial client entry (without
//     cert)" the handler inserts -- followed by UpdateCertificate, which is the
//     exact mutation the handler runs after the agent returns the signed cert.
//     The cert is a real client cert signed by the seeded CA (Go crypto/x509),
//     so the persisted PEM is a genuine artifact, not a placeholder. Assert the
//     openvpn_clients row: interface FK, name/type, assigned_ip, persistent
//     tunnel, then the cert columns (serial/CN/PEM/unrevoked) after the update.
//  5. READ-BACK      -- GetByID, GetByName, and GetByInterfaceID all return the
//     persisted client, tying the repository read paths the handlers use back to
//     the row this flow wrote.
//
// SKIPPED (no live agent + no agent-side exec in this harness):
//   - HandleCreateOpenVPNInterface / HandleCreateOpenVPNClient HTTP handlers
//     themselves: each calls g.sendCommandWithTimeout to make the agent run
//     easyrsa/openssl (CA + DH + server cert for the interface; the client cert
//     for the client). With no WebSocket-connected agent that send blocks then
//     errors, and the interface handler also fires openvpn_generate_tls_crypt_v2
//     for the default tls-crypt-v2 mode. We drive the real DB + real crypto the
//     handlers persist around that WS round-trip -- the mock-free critical state
//     -- and substitute an in-memory AgentConnection for the presence check the
//     handlers perform first. Noted per task constraints.
func TestFlowOpenVPNInterface(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()

	const (
		agentID       = "flow-ovpn-iface-agent-01"
		caName        = "flow-ovpn-iface-ca"
		caCommonName  = "Flow OpenVPN Interface Root CA"
		ifaceName     = "flowovpnif0"
		listenPort    = 11194
		protocol      = "udp"
		serverNetwork = "10.99.7.0/24"
		clientName    = "flow-iface-client-01"
		clientCN      = "flow-iface-client-01"
		clientSerial  = "73"
		clientAssigIP = "10.99.7.2"
	)

	// ---- Step 1: in-memory agent presence (the handlers' first gate) --------
	// Both create handlers reject with 404 before any DB work when GetAgentByID
	// returns nil. Register a minimal authenticated connection (no live socket)
	// so the presence check the real flow performs passes; the WS dispatch that
	// would follow is out of scope (see SKIPPED note).
	g.agents = map[string]*AgentConnection{
		agentID: {ID: agentID, Authenticated: true},
	}
	if agent := g.GetAgentByID(agentID); agent == nil {
		t.Fatalf("GetAgentByID(%q) returned nil; handlers would 404 here", agentID)
	} else if !agent.Authenticated {
		t.Fatalf("registered agent should be Authenticated")
	}
	if g.GetAgentByID("no-such-agent") != nil {
		t.Fatal("GetAgentByID for an unknown agent must return nil")
	}

	// ---- Step 2: seed a real CA (interface needs a CA for client create) ----
	caKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate CA key: %v", err)
	}
	caTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: caCommonName},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("create CA cert: %v", err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatalf("parse CA cert: %v", err)
	}
	caCertPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}))

	caRepo := NewOpenVPNCARepository(g.dbManager.GetDB())
	ca, err := caRepo.Create(ctx, &CreateOpenVPNCARequest{
		Name:           caName,
		AgentID:        agentID,
		CACert:         caCertPEM,
		CAKeyEncrypted: "encrypted-ca-key-placeholder", // stored encrypted in prod; opaque here
		CASerial:       1,
		OVPNCAConfig:   OVPNCAConfig{KeySize: 2048, Digest: "sha256", DaysValid: 3650},
		OVPNCASubject:  OVPNCASubject{CommonName: caCommonName},
	})
	if err != nil {
		t.Fatalf("CA Create: %v", err)
	}
	if ca.ID == 0 {
		t.Fatalf("CA Create returned zero id: %+v", ca)
	}

	// ---- Step 3: create the interface via the real repository ---------------
	ifaceRepo := NewOpenVPNInterfacesRepository(g.dbManager.GetDB())

	// Duplicate guard the handler runs first -- nothing exists yet.
	if dup, _ := ifaceRepo.GetByName(ctx, agentID, ifaceName); dup != nil {
		t.Fatalf("interface %q must not exist before create, got id=%d", ifaceName, dup.ID)
	}

	caID := ca.ID
	srvNet := serverNetwork
	iface, err := ifaceRepo.Create(ctx, &CreateOpenVPNInterfaceRequest{
		AgentID:       agentID,
		InterfaceName: ifaceName,
		InterfaceType: "server",
		InterfaceRole: "server",
		InterfaceMode: "server",
		OVPNInterfaceNetwork: OVPNInterfaceNetwork{
			ListenPort:    listenPort,
			Protocol:      protocol,
			ServerNetwork: &srvNet,
		},
		OVPNInterfacePKI: OVPNInterfacePKI{CAID: &caID, CRLVerify: true},
	})
	if err != nil {
		t.Fatalf("interface Create: %v", err)
	}
	if iface.ID == 0 {
		t.Fatalf("interface Create returned zero id: %+v", iface)
	}

	// Assert the interface row really landed in the real DB with the expected
	// identity, CA link, network config, and default status the INSERT pins.
	var (
		dbAgentID, dbIfaceName, dbType, dbRole, dbProto, dbStatus string
		dbCAID                                                    *int
		dbListenPort                                              int
		dbServerNetwork                                           *string
	)
	if err := db.QueryRowContext(ctx,
		`SELECT agent_id, interface_name, interface_type, interface_role,
		        protocol, status, ca_id, listen_port, server_network
		   FROM openvpn_interfaces WHERE id = $1`,
		iface.ID,
	).Scan(&dbAgentID, &dbIfaceName, &dbType, &dbRole, &dbProto, &dbStatus, &dbCAID, &dbListenPort, &dbServerNetwork); err != nil {
		t.Fatalf("read interface from DB: %v", err)
	}
	if dbAgentID != agentID || dbIfaceName != ifaceName {
		t.Fatalf("interface identity mismatch: agent=%q name=%q", dbAgentID, dbIfaceName)
	}
	if dbType != "server" || dbRole != "server" {
		t.Fatalf("interface type/role mismatch: type=%q role=%q", dbType, dbRole)
	}
	if dbProto != protocol {
		t.Fatalf("interface protocol: expected %q, got %q", protocol, dbProto)
	}
	if dbStatus != "inactive" {
		t.Fatalf("freshly created interface status: expected 'inactive', got %q", dbStatus)
	}
	if dbCAID == nil || *dbCAID != ca.ID {
		t.Fatalf("interface ca_id: expected %d, got %v", ca.ID, dbCAID)
	}
	if dbListenPort != listenPort {
		t.Fatalf("interface listen_port: expected %d, got %d", listenPort, dbListenPort)
	}
	if dbServerNetwork == nil || *dbServerNetwork != serverNetwork {
		t.Fatalf("interface server_network: expected %q, got %v", serverNetwork, dbServerNetwork)
	}

	// GetByName must now resolve the persisted interface (the duplicate guard
	// would fire on a second create attempt with the same name).
	byName, err := ifaceRepo.GetByName(ctx, agentID, ifaceName)
	if err != nil {
		t.Fatalf("GetByName after create: %v", err)
	}
	if byName == nil || byName.ID != iface.ID {
		t.Fatalf("GetByName: expected interface id=%d, got %+v", iface.ID, byName)
	}

	// ---- Step 4: create the client + persist its certificate ----------------
	clientRepo := NewOpenVPNClientsRepository(g.dbManager.GetDB())

	// Duplicate guard the handler runs first -- nothing exists yet.
	if dup, _ := clientRepo.GetByName(ctx, iface.ID, clientName); dup != nil {
		t.Fatalf("client %q must not exist before create, got id=%d", clientName, dup.ID)
	}

	// The handler inserts the client row WITHOUT a cert first, then updates it
	// after the agent signs. Mirror that two-phase write.
	assignedIP := clientAssigIP
	created, err := clientRepo.Create(ctx, &CreateOpenVPNClientRequest{
		InterfaceID:      iface.ID,
		ClientName:       clientName,
		ClientType:       "user",
		PersistentTunnel: true,
		OVPNClientNetwork: OVPNClientNetwork{
			AssignedIP: &assignedIP,
		},
	})
	if err != nil {
		t.Fatalf("client Create: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("client Create returned zero id: %+v", created)
	}

	// Pre-cert assertions: row exists, FK to interface, no cert yet, unrevoked.
	var (
		preIfaceID  int
		preName     string
		preType     string
		prePersist  bool
		preAssigned *string
		preCertPEM  *string
		preRevoked  bool
	)
	if err := db.QueryRowContext(ctx,
		`SELECT interface_id, client_name, client_type, persistent_tunnel,
		        host(assigned_ip), certificate_pem, certificate_revoked
		   FROM openvpn_clients WHERE id = $1`,
		created.ID,
	).Scan(&preIfaceID, &preName, &preType, &prePersist, &preAssigned, &preCertPEM, &preRevoked); err != nil {
		t.Fatalf("read freshly created client from DB: %v", err)
	}
	if preIfaceID != iface.ID {
		t.Fatalf("client interface_id: expected %d, got %d", iface.ID, preIfaceID)
	}
	if preName != clientName || preType != "user" {
		t.Fatalf("client identity mismatch: name=%q type=%q", preName, preType)
	}
	if !prePersist {
		t.Fatal("client persistent_tunnel should be TRUE as created")
	}
	if preAssigned == nil || *preAssigned != clientAssigIP {
		t.Fatalf("client assigned_ip: expected %q, got %v", clientAssigIP, preAssigned)
	}
	if preCertPEM != nil {
		t.Fatalf("freshly created client must have no certificate yet, got %q", *preCertPEM)
	}
	if preRevoked {
		t.Fatal("freshly created client must be unrevoked")
	}

	// Sign a real client cert with the seeded CA and persist it via the exact
	// path the handler takes after the agent ACK: repo.UpdateCertificate.
	clientKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate client key: %v", err)
	}
	serialBig, ok := new(big.Int).SetString(clientSerial, 10)
	if !ok {
		t.Fatalf("parse client serial %q", clientSerial)
	}
	clientTemplate := &x509.Certificate{
		SerialNumber: serialBig,
		Subject:      pkix.Name{CommonName: clientCN},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	clientDER, err := x509.CreateCertificate(rand.Reader, clientTemplate, caCert, &clientKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("sign client cert: %v", err)
	}
	clientCertPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: clientDER}))

	issuedAt := time.Now()
	expiresAt := time.Now().Add(365 * 24 * time.Hour)
	if err := clientRepo.UpdateCertificate(ctx, created.ID, &UpdateCertificateRequest{
		CertificatePEM:      clientCertPEM,
		PrivateKeyEncrypted: "encrypted-client-key-placeholder",
		CertificateCN:       clientCN,
		CertificateSerial:   clientSerial,
		Fingerprint:         "aa:bb:cc:dd",
		IssuedAt:            issuedAt,
		ExpiresAt:           expiresAt,
	}); err != nil {
		t.Fatalf("UpdateCertificate: %v", err)
	}

	// Post-cert assertions: the cert columns now reflect the signed artifact.
	var (
		postSerial  string
		postCN      string
		postCertPEM string
		postRevoked bool
	)
	if err := db.QueryRowContext(ctx,
		`SELECT certificate_serial, certificate_cn, certificate_pem, certificate_revoked
		   FROM openvpn_clients WHERE id = $1`,
		created.ID,
	).Scan(&postSerial, &postCN, &postCertPEM, &postRevoked); err != nil {
		t.Fatalf("read client cert from DB: %v", err)
	}
	if postSerial != clientSerial {
		t.Fatalf("client serial: expected %q, got %q", clientSerial, postSerial)
	}
	if postCN != clientCN {
		t.Fatalf("client CN: expected %q, got %q", clientCN, postCN)
	}
	if postCertPEM != clientCertPEM {
		t.Fatal("client cert PEM not persisted intact")
	}
	if postRevoked {
		t.Fatal("client must remain unrevoked after issuing a cert")
	}

	// The persisted PEM must verify under the seeded CA -- closing the loop so
	// the stored cert is a real, CA-signed artifact rather than opaque bytes.
	block, _ := pem.Decode([]byte(postCertPEM))
	if block == nil {
		t.Fatal("stored client cert is not valid PEM")
	}
	parsed, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("parse stored client cert: %v", err)
	}
	if err := parsed.CheckSignatureFrom(caCert); err != nil {
		t.Fatalf("stored client cert does not verify under seeded CA: %v", err)
	}

	// ---- Step 5: read-back via the repository accessors the handlers use ----
	byID, err := clientRepo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID after create: %v", err)
	}
	if byID.ID != created.ID || byID.ClientName != clientName || byID.InterfaceID != iface.ID {
		t.Fatalf("GetByID mismatch: %+v", byID.OVPNClientIdentity)
	}
	if byID.AgentID != agentID {
		t.Fatalf("GetByID joined agent_id: expected %q, got %q", agentID, byID.AgentID)
	}
	if byID.InterfaceName != ifaceName {
		t.Fatalf("GetByID joined interface_name: expected %q, got %q", ifaceName, byID.InterfaceName)
	}

	clientByName, err := clientRepo.GetByName(ctx, iface.ID, clientName)
	if err != nil {
		t.Fatalf("GetByName after create: %v", err)
	}
	if clientByName == nil || clientByName.ID != created.ID {
		t.Fatalf("GetByName: expected client id=%d, got %+v", created.ID, clientByName)
	}

	list, err := clientRepo.GetByInterfaceID(ctx, iface.ID)
	if err != nil {
		t.Fatalf("GetByInterfaceID: %v", err)
	}
	if len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("GetByInterfaceID: expected exactly the created client, got %d rows", len(list))
	}

	// clientKey was used to mint a real CA-signed cert; assert it is a usable
	// RSA key so the "real crypto" claim is not vacuous.
	if clientKey.N.BitLen() < 2048 {
		t.Fatalf("client key unexpectedly small: %d bits", clientKey.N.BitLen())
	}
}
