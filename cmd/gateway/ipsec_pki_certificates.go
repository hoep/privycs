package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// IPSec Certificate Issue / List Handlers
// ============================================================================

// HandleGetIPSecCertificates returns all certificates for a CA.
// GET /api/v1/ipsec/ca/{id}/certificates
func (g *Gateway) HandleGetIPSecCertificates(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	caID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	certType := r.URL.Query().Get("type")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 100
	offset := 0
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	certs, total, err := g.getIPSecCertificates(r.Context(), caID, certType, limit, offset)
	if err != nil {
		logger.Error("Failed to get IPSec certificates: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve certificates", nil)
		return
	}

	response := make([]IPSecCertificateResponse, 0, len(certs))
	for _, cert := range certs {
		response = append(response, convertIPSecCertificateToResponse(cert))
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"certificates": response,
		"total":        total,
		"limit":        limit,
		"offset":       offset,
	})
}

// HandleIssueIPSecCertificate issues a new certificate from a CA.
// POST /api/v1/ipsec/ca/{id}/certificates
func (g *Gateway) HandleIssueIPSecCertificate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	caID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	var req CreateIPSecCertificateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Override CA ID from path
	req.CAID = caID

	// Validate required fields
	if ve := services.ValidateIPSecCertIssue(req.CommonName); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}
	req.CertificateType = services.DefaultIPSecCertType(req.CertificateType)

	// Verify CA exists
	ca, err := g.getIPSecCAByID(r.Context(), caID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "CA not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec CA %d: %v", caID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	// Set defaults
	if req.ValidityDays == 0 && strings.EqualFold(req.CertificateType, "client") {
		req.ValidityDays = g.deviceCertDays(r.Context(), ca.CACertificate)
	}
	req.ValidityDays = services.DefaultIPSecCertValidityDays(req.ValidityDays)

	// Inherit CRL Distribution Points from CA if not explicitly set on request.
	// This ensures end-entity certs include a CDP so Windows IKEv2 can verify revocation.
	req.CRLDistributionPoints = services.InheritCRLDistributionPoints(req.CRLDistributionPoints, ca.CRLDistributionPoints)

	// Verify CA has real certificate and key data
	if ca.CACertificate == "" || ca.CAKeyEncrypted == "" {
		logger.Error("CA %d has no certificate or key data", caID)
		respondWithError(w, http.StatusPreconditionFailed, "CA has no certificate data - regenerate the CA first", nil)
		return
	}

	// Get next serial number from CA
	nextSerial, err := g.getAndIncrementCASerial(r.Context(), caID)
	if err != nil {
		logger.Error("Failed to get next serial for CA %d: %v", caID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to allocate serial number", nil)
		return
	}

	// Generate real certificate signed by the CA (CA key decrypted at use)
	caKeyPlain, caKeyErr := g.decryptIPSecKey(ca.AgentID, ca.CAKeyEncrypted)
	if caKeyErr != nil {
		logger.Error("Failed to decrypt CA key for cert issuance: %v", caKeyErr)
		respondWithError(w, http.StatusInternalServerError, "Failed to access CA key", nil)
		return
	}
	certPEM, keyPEM, err := generateIPSecCertKeyPair(ca.CACertificate, caKeyPlain, &req, nextSerial)
	if err != nil {
		logger.Error("Failed to generate IPSec certificate: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate certificate", nil)
		return
	}

	// Create certificate in database with real PEM data
	created, err := g.createIPSecCertificate(r.Context(), &req, certPEM, keyPEM)
	if err != nil {
		logger.Error("Failed to create IPSec certificate: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to issue certificate", nil)
		return
	}

	// Deploy certificate and key to agent (fire-and-forget)
	if deployErr := g.deployIPSecCertToAgent(ca.AgentID, created.ID, req.CommonName, certPEM, keyPEM); deployErr != nil {
		logger.Warning("Failed to deploy cert to agent (can retry later): %v", deployErr)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, convertIPSecCertificateToResponse(*created))
}

// ============================================================================
// Database Operations - Certificates
// ============================================================================

func (g *Gateway) getIPSecCertificates(ctx context.Context, caID int, certType string, limit, offset int) ([]IPSecCertificate, int, error) {
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())
	filter := repository.IPSecCertificateListFilter{
		CAID:            caID,
		CertificateType: certType,
		Limit:           limit,
		Offset:          offset,
	}

	total, err := repo.CountCertificatesFiltered(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	rows, err := repo.ListCertificatesRows(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	certs := []IPSecCertificate{}
	for rows.Next() {
		var c IPSecCertificate
		err := rows.Scan(
			&c.ID, &c.CAID, &c.CommonName, &c.CertificateType, &c.SerialNumber,
			&c.Certificate, &c.PrivateKeyEncrypted,
			&c.IssuedAt, &c.ExpiresAt, &c.RevokedAt, &c.RevocationReason,
			&c.CreatedAt,
			&c.CAName,
		)
		if err != nil {
			logger.Error("Failed to scan IPSec certificate: %v", err)
			continue
		}
		// Set UpdatedAt to CreatedAt since the column doesn't exist
		c.UpdatedAt = c.CreatedAt
		certs = append(certs, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return certs, total, nil
}

func (g *Gateway) getIPSecCertificateByID(ctx context.Context, id int) (*IPSecCertificate, error) {
	var c IPSecCertificate
	err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetCertificateByIDRow(ctx, id).Scan(
		&c.ID, &c.CAID, &c.CommonName, &c.CertificateType, &c.SerialNumber,
		&c.Certificate, &c.PrivateKeyEncrypted,
		&c.IssuedAt, &c.ExpiresAt, &c.RevokedAt, &c.RevocationReason,
		&c.CreatedAt,
		&c.CAName,
	)
	if err != nil {
		return nil, err
	}
	// Set UpdatedAt to CreatedAt since the column doesn't exist
	c.UpdatedAt = c.CreatedAt

	return &c, nil
}

func (g *Gateway) createIPSecCertificate(ctx context.Context, req *CreateIPSecCertificateRequest, certPEM, keyPEM string) (*IPSecCertificate, error) {
	db := g.dbManager.GetDB()

	// Generate serial number
	serialNumber := fmt.Sprintf("%d", time.Now().UnixNano())

	// Calculate issued_at and expires_at
	issuedAt := time.Now()
	expiresAt := issuedAt.AddDate(0, 0, req.ValidityDays)
	// The CA may end before that, and the certificate with it.
	if cert := parseCertificatePEM(certPEM); cert != nil {
		expiresAt = cert.NotAfter
	}

	// Envelope the cert private key at rest (agent resolved via CA).
	storedKey := keyPEM
	if keyPEM != "" {
		agentID := g.ipsecAgentIDForCA(ctx, db, req.CAID)
		enc, encErr := g.encryptIPSecKey(agentID, keyPEM)
		if encErr != nil {
			return nil, fmt.Errorf("encrypt cert key: %w", encErr)
		}
		storedKey = enc
	}

	var id int
	var createdAt time.Time
	err := repository.NewIPSecSQL(db).InsertCertificateRow(ctx,
		req.CAID, req.CommonName, req.CertificateType, serialNumber,
		certPEM, storedKey,
		issuedAt, expiresAt,
	).Scan(&id, &createdAt)
	if err != nil {
		return nil, err
	}

	return g.getIPSecCertificateByID(ctx, id)
}

// ============================================================================
// Agent Deployment Helpers - Certificates
// ============================================================================

// deployIPSecCertToAgent sends a certificate and its private key to the agent
// for deployment to /etc/swanctl/x509/ and /etc/swanctl/private/.
//
// TRACKED DISPATCH, for the reasons on deployIPSecCAToAgent. This site is the
// highest-value one in the wave: the cert and the key are a NON-ATOMIC PAIR sent
// with no ack awaited between them, so a frame lost between the two used to
// strand a leaf certificate on the agent with no matching private key -- IPSec
// then cannot authenticate, while the gateway reported success. Both halves are
// now persisted before they leave, so each loss is a recorded outcome.
//
// The cert is dispatched first and a failure short-circuits before the key, as
// before: pushing a private key for a certificate that never arrived has no
// value. Both types are on the DLQ blacklist -- a PEM snapshot has no generation
// stamp, so a replay cannot be told apart from a newer one and would revert a
// reissue or re-arm a revoked credential (see dlqNeverRetryCommandTypes).
//
// The signature and error contract are unchanged; all callers keep their
// existing behaviour.
func (g *Gateway) deployIPSecCertToAgent(agentID string, certID int, name, certPEM, keyPEM string) error {
	ctx, cancel := context.WithTimeout(context.Background(), trackedPKIDispatchTimeout)
	defer cancel()

	safeName := services.SanitizeCertName(name)

	// Payload keys are exactly the ones the agent's ipsecLoadCertCommand reads
	// (type, name, data). type=x509 selects /etc/swanctl/x509 as the target.
	if _, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandTypeIPSecLoadCert,
		Payload: CommandPayload{
			"type": "x509",
			"name": safeName,
			"data": certPEM,
		},
		AgentID:  agentID,
		UserID:   trackedPKIInitiatorUserID,
		Username: trackedPKIInitiatorUsername,
	}); err != nil {
		return fmt.Errorf("failed to send cert to agent: %w", err)
	}

	logger.Info("Deploying IPSec cert %q (id=%d) to agent %s", name, certID, agentID)

	// Payload keys are exactly the ones the agent's ipsecLoadKeyCommand reads
	// (type, name, data). type=rsa selects /etc/swanctl/private as the target.
	if _, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandTypeIPSecLoadKey,
		Payload: CommandPayload{
			"type": "rsa",
			"name": safeName,
			"data": keyPEM,
		},
		AgentID:  agentID,
		UserID:   trackedPKIInitiatorUserID,
		Username: trackedPKIInitiatorUsername,
	}); err != nil {
		return fmt.Errorf("failed to send private key to agent: %w", err)
	}

	return nil
}

// getAndIncrementCASerial atomically reads and increments the CA serial counter.
func (g *Gateway) getAndIncrementCASerial(ctx context.Context, caID int) (int64, error) {
	serial, err := repository.NewIPSecSQL(g.dbManager.GetDB()).IncrementAndReturnCASerial(ctx, caID)
	if err != nil {
		return 0, fmt.Errorf("failed to increment CA serial: %w", err)
	}
	return serial, nil
}

// ============================================================================
// Certificate Download Handler
// ============================================================================

// HandleDownloadIPSecCertificate returns a certificate bundle for client configuration.
// GET /api/v1/ipsec/certificates/{id}/download
func (g *Gateway) HandleDownloadIPSecCertificate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid certificate ID", nil)
		return
	}

	// Get certificate
	cert, err := g.getIPSecCertificateByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Certificate not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec certificate %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve certificate", nil)
		return
	}

	// Verify certificate has PEM data
	if cert.Certificate == "" {
		respondWithError(w, http.StatusPreconditionFailed, "Certificate has no PEM data", nil)
		return
	}

	// Get CA certificate for the bundle
	ca, err := g.getIPSecCAByID(r.Context(), cert.CAID)
	if err != nil {
		logger.Error("Failed to get CA for certificate %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA certificate", nil)
		return
	}

	// Build response bundle
	bundle := map[string]interface{}{
		"certificate_id":   cert.ID,
		"common_name":      cert.CommonName,
		"certificate_type": cert.CertificateType,
		"ca_name":          ca.Name,
		"ca_certificate":   ca.CACertificate,
		"certificate":      cert.Certificate,
		"issued_at":        cert.IssuedAt,
		"expires_at":       cert.ExpiresAt,
	}

	// Include private key only for the certificate owner. The key is
	// stored AES-GCM enveloped — decrypt it to a usable PEM (tolerant of
	// any legacy plaintext-PEM rows) rather than serving the envelope.
	if cert.PrivateKeyEncrypted != nil && *cert.PrivateKeyEncrypted != "" {
		bundle["private_key"] = g.decryptKeyMaterial(ca.AgentID, *cert.PrivateKeyEncrypted)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, bundle)
}
