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

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/lib/pq"
)

// ============================================================================
// IPSec PKI API Handlers (Certificate Authorities & Certificates)
// ============================================================================

// HandleGetIPSecCAs returns all IPSec Certificate Authorities.
// GET /api/v1/ipsec/ca
func (g *Gateway) HandleGetIPSecCAs(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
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

	cas, total, err := g.getIPSecCAs(r.Context(), agentID, limit, offset)
	if err != nil {
		logger.Error("Failed to get IPSec CAs: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CAs", nil)
		return
	}

	response := make([]IPSecCAResponse, 0, len(cas))
	for _, ca := range cas {
		response = append(response, convertIPSecCAToResponse(ca))
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"cas":    response,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetIPSecCA returns a single IPSec CA by ID.
// GET /api/v1/ipsec/ca/{id}
func (g *Gateway) HandleGetIPSecCA(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	ca, err := g.getIPSecCAByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "CA not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, convertIPSecCAToResponse(*ca))
}

// HandleCreateIPSecCA creates a new IPSec Certificate Authority.
// POST /api/v1/ipsec/ca
func (g *Gateway) HandleCreateIPSecCA(w http.ResponseWriter, r *http.Request) {
	var req CreateIPSecCARequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate required fields
	if req.AgentID == "" || req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id and name are required", nil)
		return
	}
	if req.CommonName == "" {
		respondWithError(w, http.StatusBadRequest, "common_name is required", nil)
		return
	}

	// Set defaults
	if req.KeyType == "" {
		req.KeyType = "rsa"
	}
	if req.KeySize == 0 {
		req.KeySize = 4096
	}
	if req.ValidityDays == 0 {
		req.ValidityDays = 3650 // 10 years
	}

	// Verify agent exists
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondWithError(w, http.StatusNotFound, "Agent not found or not connected", nil)
		return
	}

	// Generate real CA certificate and private key
	certPEM, keyPEM, err := generateIPSecCACertKeyPair(&req)
	if err != nil {
		logger.Error("Failed to generate IPSec CA certificate: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate CA certificate", nil)
		return
	}

	// Set on request so createIPSecCA stores real PEM data
	req.CACertificate = certPEM
	req.CAKey = keyPEM

	// Create CA in database
	created, err := g.createIPSecCA(r.Context(), &req)
	if err != nil {
		logger.Error("Failed to create IPSec CA: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create CA", nil)
		return
	}

	// Deploy CA certificate to agent (fire-and-forget)
	if deployErr := g.deployIPSecCAToAgent(req.AgentID, created.ID, created.Name, certPEM); deployErr != nil {
		logger.Warning("Failed to deploy CA cert to agent (can retry later): %v", deployErr)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, convertIPSecCAToResponse(*created))
}

// HandleDeleteIPSecCA deletes an IPSec CA.
// DELETE /api/v1/ipsec/ca/{id}
func (g *Gateway) HandleDeleteIPSecCA(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	// Get existing CA
	_, err = g.getIPSecCAByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "CA not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}

	// Delete CA
	if err := g.deleteIPSecCA(r.Context(), id); err != nil {
		logger.Error("Failed to delete IPSec CA: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete CA", nil)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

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
	if req.CommonName == "" {
		respondWithError(w, http.StatusBadRequest, "common_name is required", nil)
		return
	}
	if req.CertificateType == "" {
		req.CertificateType = "client" // Default to client cert
	}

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
	if req.ValidityDays == 0 {
		req.ValidityDays = 365 // 1 year
	}

	// Inherit CRL Distribution Points from CA if not explicitly set on request.
	// This ensures end-entity certs include a CDP so Windows IKEv2 can verify revocation.
	if len(req.CRLDistributionPoints) == 0 && len(ca.CRLDistributionPoints) > 0 {
		req.CRLDistributionPoints = ca.CRLDistributionPoints
	}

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

// HandleRevokeIPSecCertificate revokes a certificate.
// DELETE /api/v1/ipsec/certificates/{id}
func (g *Gateway) HandleRevokeIPSecCertificate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid certificate ID", nil)
		return
	}

	reason := r.URL.Query().Get("reason")
	if reason == "" {
		reason = "unspecified"
	}

	// Get existing certificate
	_, err = g.getIPSecCertificateByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Certificate not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec certificate %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve certificate", nil)
		return
	}

	// Revoke certificate
	if err := g.revokeIPSecCertificate(r.Context(), id, reason); err != nil {
		logger.Error("Failed to revoke IPSec certificate: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to revoke certificate", nil)
		return
	}

	// Twin propagation: best-effort async revoke of the matched clone-side
	// certs (by CN through the twin chain). IPSec has no agent-side CRL
	// push — strongSwan reads revocation state from the DB at swanctl
	// reload time, so flipping the clone DB flag is sufficient.
	go g.propagateIPSecCertRevocationToTwins(context.Background(), id, reason)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Certificate revoked",
		"reason":  reason,
	})
}

// HandleRegenerateIPSecCertificate revokes the given certificate and issues
// a new one with the same Common Name, type, Subject Alternative Names and
// validity window — but a fresh key pair, fresh serial number, and whatever
// extensions the current code path emits (EKU, KeyUsage, CRL DP, etc.).
//
// This exists because IPSec client certs issued by older gateway code may
// lack the Enhanced Key Usage "Client Authentication" extension that Windows
// IKEv2 requires. Re-issuing through the current generateIPSecCertKeyPair
// path fixes those stale certs without forcing the admin to delete and
// recreate the whole IPSec connection (and lose its Peer-Settings).
//
// POST /api/v1/ipsec/certificates/{id}/regenerate
func (g *Gateway) HandleRegenerateIPSecCertificate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid certificate ID", nil)
		return
	}

	// Load existing certificate to copy its parameters.
	existing, err := g.getIPSecCertificateByID(r.Context(), id)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Certificate not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to load IPSec cert %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve certificate", nil)
		return
	}

	// Recover the original validity window in days so the regenerated cert
	// has the same lifetime (rounded down).
	validityDays := int(existing.ExpiresAt.Sub(existing.IssuedAt).Hours() / 24)
	if validityDays <= 0 {
		validityDays = 365
	}

	req := CreateIPSecCertificateRequest{
		CAID:            existing.CAID,
		CommonName:      existing.CommonName,
		CertificateType: existing.CertificateType,
		SubjectAltNames: existing.SubjectAltNames,
		KeyUsage:        existing.KeyUsage,
		ExtKeyUsage:     existing.ExtKeyUsage,
		ValidityDays:    validityDays,
	}

	// Backfill SANs for pre-Issue-#9 client certs. Old client certs were
	// issued with empty SubjectAltNames and Windows IKEv2 rejects them
	// with error 13801. The connection that uses this cert carries the
	// IKE-ID (remote_id) and its interface carries the server identity
	// (local_id); together they reconstruct the SANs autoIssueClientCert
	// would build today. Best-effort: a cert that isn't bound to a
	// connection (or whose interface has no local_id) is regenerated
	// with whatever SANs existed before — no worse than the status quo.
	if strings.EqualFold(req.CertificateType, "client") && len(req.SubjectAltNames) == 0 {
		var remoteID, localID sql.NullString
		_ = g.dbManager.GetDB().QueryRowContext(r.Context(), `
			SELECT c.remote_id, i.local_id
			FROM ipsec_connections c
			JOIN ipsec_interfaces i ON c.interface_id = i.id
			WHERE c.remote_cert_id = $1 LIMIT 1`, id,
		).Scan(&remoteID, &localID)
		if remoteID.Valid && localID.Valid {
			sans := buildIPSecClientCertSANs(req.CommonName, localID.String, remoteID.String)
			if len(sans) > 0 {
				req.SubjectAltNames = sans
				logger.Info("Regen cert %d: backfilled SANs from connection (cn=%s, local_id=%s, remote_id=%s) -> %v",
					id, req.CommonName, localID.String, remoteID.String, sans)
			}
		}
	}

	// Load CA so we can sign with its key.
	ca, err := g.getIPSecCAByID(r.Context(), existing.CAID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "CA not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get IPSec CA %d: %v", existing.CAID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve CA", nil)
		return
	}
	if ca.CACertificate == "" || ca.CAKeyEncrypted == "" {
		respondWithError(w, http.StatusPreconditionFailed, "CA has no certificate data", nil)
		return
	}

	// Inherit CRL Distribution Points from CA so the regenerated cert has a
	// CDP that Windows IKEv2 can use for revocation checks.
	if len(ca.CRLDistributionPoints) > 0 {
		req.CRLDistributionPoints = ca.CRLDistributionPoints
	}

	// Revoke the old cert BEFORE issuing the new one with reason "superseded"
	// (RFC 5280 code 4). The mobile-profile generator picks the most recent
	// non-revoked client cert by CA, so clients downloading a fresh .sswan
	// after this call will get the new cert.
	if err := g.revokeIPSecCertificate(r.Context(), id, "superseded"); err != nil {
		logger.Error("Failed to revoke existing IPSec cert %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to revoke existing certificate", nil)
		return
	}

	nextSerial, err := g.getAndIncrementCASerial(r.Context(), existing.CAID)
	if err != nil {
		logger.Error("Failed to allocate serial for IPSec cert regen: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to allocate serial number", nil)
		return
	}

	caKeyPlainRe, caKeyReErr := g.decryptIPSecKey(ca.AgentID, ca.CAKeyEncrypted)
	if caKeyReErr != nil {
		logger.Error("Failed to decrypt CA key for cert regen: %v", caKeyReErr)
		respondWithError(w, http.StatusInternalServerError, "Failed to access CA key", nil)
		return
	}
	certPEM, keyPEM, err := generateIPSecCertKeyPair(ca.CACertificate, caKeyPlainRe, &req, nextSerial)
	if err != nil {
		logger.Error("Failed to generate regenerated IPSec certificate: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to generate certificate", nil)
		return
	}

	created, err := g.createIPSecCertificate(r.Context(), &req, certPEM, keyPEM)
	if err != nil {
		logger.Error("Failed to store regenerated IPSec certificate: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to persist certificate", nil)
		return
	}

	// Redirect all foreign-key references from the old cert to the new one.
	// Critical: the mobile-profile generator prefers an explicitly set
	// ipsec_connections.remote_cert_id over the "latest non-revoked" fallback.
	// Without this step a freshly regenerated cert is ignored and clients
	// continue to download the old (now-revoked) PKCS#12 bundle.
	if err := g.repointIPSecCertReferences(r.Context(), id, created.ID); err != nil {
		// Not fatal — we still issued the new cert, but warn loudly so an
		// admin can rebind manually or regenerate again.
		logger.Warning("Failed to repoint references from old cert %d to new cert %d: %v", id, created.ID, err)
	}

	// Deploy new cert to agent (fire-and-forget; agent can fetch on next sync
	// if the push fails now).
	if deployErr := g.deployIPSecCertToAgent(ca.AgentID, created.ID, req.CommonName, certPEM, keyPEM); deployErr != nil {
		logger.Warning("Failed to deploy regenerated cert to agent (can retry later): %v", deployErr)
	}

	// Twin propagation: best-effort async. The revoke of the OLD cert
	// (id) is propagated first so the clone's old cert is marked revoked,
	// then the regen propagation creates a new clone-side cert with the
	// same PEM (re-keyed for clone agent) and repoints the matched clone
	// connection — so the clone is NEVER left without a valid cert.
	go g.propagateIPSecCertRevocationToTwins(context.Background(), id, "superseded")
	go g.propagateIPSecCertRegenToTwins(context.Background(), created.ID)

	logger.Info("IPSec cert regenerated: old_id=%d -> new_id=%d CN=%s", id, created.ID, req.CommonName)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, map[string]interface{}{
		"success":             true,
		"message":             "Certificate regenerated",
		"revoked_certificate": id,
		"new_certificate":     convertIPSecCertificateToResponse(*created),
	})
}

// HandleGetIPSecCRL returns the Certificate Revocation List for a CA.
// GET /api/v1/ipsec/ca/{id}/crl
func (g *Gateway) HandleGetIPSecCRL(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	caID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid CA ID", nil)
		return
	}

	// Get CA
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

	// Get revoked certificates
	revokedCerts, err := g.getIPSecRevokedCertificates(r.Context(), caID)
	if err != nil {
		logger.Error("Failed to get revoked certificates: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve revoked certificates", nil)
		return
	}

	// Return revoked certificate list as JSON (CRL generation requires CA private key
	// which is encrypted at rest -- full DER/PEM CRL generation is a future enhancement)
	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"ca_id":            ca.ID,
		"ca_name":          ca.Name,
		"revoked_count":    len(revokedCerts),
		"revoked_serials":  revokedCerts,
		"generated_at":     time.Now(),
		"crl_distribution": ca.CRLDistributionPoints,
	})
}

// ============================================================================
// Request/Response Types
// ============================================================================

// CreateIPSecCARequest is the API request for creating a CA
type CreateIPSecCARequest struct {
	AgentID               string   `json:"agent_id" validate:"required"`
	Name                  string   `json:"name" validate:"required"`
	CommonName            string   `json:"common_name" validate:"required"`
	Organization          *string  `json:"organization,omitempty"`
	OrganizationalUnit    *string  `json:"organizational_unit,omitempty"`
	Country               *string  `json:"country,omitempty"`
	State                 *string  `json:"state,omitempty"`
	Locality              *string  `json:"locality,omitempty"`
	KeyType               string   `json:"key_type,omitempty"`
	KeySize               int      `json:"key_size,omitempty"`
	ValidityDays          int      `json:"validity_days,omitempty"`
	CACertificate         string   `json:"ca_certificate,omitempty"`
	CAKey                 string   `json:"ca_key,omitempty"`
	CRLDistributionPoints []string `json:"crl_distribution_points,omitempty"`
}

// CreateIPSecCertificateRequest is the API request for issuing a certificate
type CreateIPSecCertificateRequest struct {
	CAID                  int      `json:"ca_id" validate:"required"`
	CommonName            string   `json:"common_name" validate:"required"`
	CertificateType       string   `json:"certificate_type" validate:"required,oneof=server client"`
	SubjectAltNames       []string `json:"subject_alt_names,omitempty"`
	KeyUsage              []string `json:"key_usage,omitempty"`
	ExtKeyUsage           []string `json:"ext_key_usage,omitempty"`
	ValidityDays          int      `json:"validity_days,omitempty"`
	CRLDistributionPoints []string `json:"crl_distribution_points,omitempty"`
}

// IPSecCAResponse is the API response for a CA
type IPSecCAResponse struct {
	ID                    int       `json:"id"`
	AgentID               string    `json:"agent_id"`
	Name                  string    `json:"name"`
	CommonName            string    `json:"common_name"`
	Organization          *string   `json:"organization,omitempty"`
	KeyType               string    `json:"key_type"`
	KeySize               int       `json:"key_size"`
	ValidityDays          int       `json:"validity_days"`
	IssuedAt              time.Time `json:"issued_at"`
	ExpiresAt             time.Time `json:"expires_at"`
	CertificateCount      int       `json:"certificate_count"`
	CRLDistributionPoints []string  `json:"crl_distribution_points,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

// IPSecCertificateResponse is the API response for a certificate
type IPSecCertificateResponse struct {
	ID               int        `json:"id"`
	CAID             int        `json:"ca_id"`
	CAName           string     `json:"ca_name,omitempty"`
	CommonName       string     `json:"common_name"`
	CertificateType  string     `json:"certificate_type"`
	SerialNumber     string     `json:"serial_number"`
	SubjectAltNames  []string   `json:"subject_alt_names,omitempty"`
	IssuedAt         time.Time  `json:"issued_at"`
	ExpiresAt        time.Time  `json:"expires_at"`
	RevokedAt        *time.Time `json:"revoked_at,omitempty"`
	RevocationReason *string    `json:"revocation_reason,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// ============================================================================
// Database Operations - CAs
// ============================================================================

func (g *Gateway) getIPSecCAs(ctx context.Context, agentID string, limit, offset int) ([]IPSecCertificateAuthority, int, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT ca.id, ca.agent_id, ca.name, ca.common_name, ca.organization, ca.organizational_unit,
		       ca.country, ca.state, ca.locality, ca.key_type, ca.key_size, ca.validity_days,
		       ca.ca_certificate, ca.ca_key_encrypted, COALESCE(ca.ca_serial, 1),
		       ca.crl_distribution_points,
		       ca.issued_at, ca.expires_at, ca.created_at, ca.updated_at,
		       COALESCE((SELECT COUNT(*) FROM ipsec_certificates c WHERE c.ca_id = ca.id), 0) as certificate_count
		FROM ipsec_certificate_authorities ca
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if agentID != "" {
		query += fmt.Sprintf(" AND ca.agent_id = $%d", argIdx)
		args = append(args, agentID)
		argIdx++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM ipsec_certificate_authorities ca WHERE 1=1"
	countArgs := []interface{}{}
	if agentID != "" {
		countQuery += " AND ca.agent_id = $1"
		countArgs = append(countArgs, agentID)
	}

	var total int
	if err := db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Add pagination
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY ca.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	cas := []IPSecCertificateAuthority{}
	for rows.Next() {
		var ca IPSecCertificateAuthority
		// issued_at / expires_at can be NULL on legacy/cloned CA rows
		// (the IPSec twin-clone path predating the issued_at backfill);
		// scan them as sql.NullTime so the LIST query does not skip
		// those rows with "unsupported Scan, storing driver.Value type
		// <nil> into type *time.Time" -- which made the CA invisible
		// in the frontend interface-detail dropdown.
		var issuedAt, expiresAt sql.NullTime
		err := rows.Scan(
			&ca.ID, &ca.AgentID, &ca.Name, &ca.CommonName, &ca.Organization, &ca.OrganizationalUnit,
			&ca.Country, &ca.State, &ca.Locality, &ca.KeyType, &ca.KeySize, &ca.ValidityDays,
			&ca.CACertificate, &ca.CAKeyEncrypted, &ca.CASerial,
			pq.Array(&ca.CRLDistributionPoints),
			&issuedAt, &expiresAt, &ca.CreatedAt, &ca.UpdatedAt,
			&ca.CertificateCount,
		)
		if err != nil {
			logger.Error("Failed to scan IPSec CA: %v", err)
			continue
		}
		ca.IssuedAt = issuedAt.Time
		ca.ExpiresAt = expiresAt.Time
		cas = append(cas, ca)
	}

	return cas, total, nil
}

func (g *Gateway) getIPSecCAByID(ctx context.Context, id int) (*IPSecCertificateAuthority, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT ca.id, ca.agent_id, ca.name, ca.common_name, ca.organization, ca.organizational_unit,
		       ca.country, ca.state, ca.locality, ca.key_type, ca.key_size, ca.validity_days,
		       ca.ca_certificate, ca.ca_key_encrypted, COALESCE(ca.ca_serial, 1),
		       ca.crl_distribution_points,
		       ca.issued_at, ca.expires_at, ca.created_at, ca.updated_at,
		       COALESCE((SELECT COUNT(*) FROM ipsec_certificates c WHERE c.ca_id = ca.id), 0) as certificate_count
		FROM ipsec_certificate_authorities ca
		WHERE ca.id = $1
	`

	var ca IPSecCertificateAuthority
	// issued_at / expires_at are nullable, and older cloned CA rows can
	// have them NULL — scan via sql.NullTime so the load never crashes
	// on "converting NULL to time.Time" (which surfaced as a 400
	// "failed to load CA" on twin-clone config downloads).
	var issuedAt, expiresAt sql.NullTime
	err := db.QueryRowContext(ctx, query, id).Scan(
		&ca.ID, &ca.AgentID, &ca.Name, &ca.CommonName, &ca.Organization, &ca.OrganizationalUnit,
		&ca.Country, &ca.State, &ca.Locality, &ca.KeyType, &ca.KeySize, &ca.ValidityDays,
		&ca.CACertificate, &ca.CAKeyEncrypted, &ca.CASerial,
		pq.Array(&ca.CRLDistributionPoints),
		&issuedAt, &expiresAt, &ca.CreatedAt, &ca.UpdatedAt,
		&ca.CertificateCount,
	)
	if err != nil {
		return nil, err
	}
	ca.IssuedAt = issuedAt.Time
	ca.ExpiresAt = expiresAt.Time

	return &ca, nil
}

func (g *Gateway) createIPSecCA(ctx context.Context, req *CreateIPSecCARequest) (*IPSecCertificateAuthority, error) {
	db := g.dbManager.GetDB()

	// Calculate issued_at and expires_at
	issuedAt := time.Now()
	expiresAt := issuedAt.AddDate(0, 0, req.ValidityDays)

	// Envelope the CA private key at rest with the agent's AES-256-GCM key.
	caKeyEncrypted := req.CAKey
	if req.CAKey != "" {
		enc, encErr := g.encryptIPSecKey(req.AgentID, req.CAKey)
		if encErr != nil {
			return nil, fmt.Errorf("encrypt CA key: %w", encErr)
		}
		caKeyEncrypted = enc
	}

	query := `
		INSERT INTO ipsec_certificate_authorities (
			agent_id, name, common_name, organization, organizational_unit,
			country, state, locality, key_type, key_size, validity_days,
			ca_certificate, ca_key_encrypted, crl_distribution_points,
			issued_at, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id, created_at, updated_at
	`

	var id int
	var createdAt, updatedAt time.Time
	err := db.QueryRowContext(ctx, query,
		req.AgentID, req.Name, req.CommonName, req.Organization, req.OrganizationalUnit,
		req.Country, req.State, req.Locality, req.KeyType, req.KeySize, req.ValidityDays,
		req.CACertificate, caKeyEncrypted, pq.Array(req.CRLDistributionPoints),
		issuedAt, expiresAt,
	).Scan(&id, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	return g.getIPSecCAByID(ctx, id)
}

func (g *Gateway) deleteIPSecCA(ctx context.Context, id int) error {
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())

	// Delete certificates first. The original handler logs a warning if this
	// fails but still proceeds with the CA delete; preserved verbatim.
	if err := repo.DeleteCertificatesByCAID(ctx, id); err != nil {
		logger.Warning("Failed to delete certificates for CA %d: %v", id, err)
	}

	// Delete CA
	return repo.DeleteCertificateAuthority(ctx, id)
}

// ============================================================================
// Database Operations - Certificates
// ============================================================================

func (g *Gateway) getIPSecCertificates(ctx context.Context, caID int, certType string, limit, offset int) ([]IPSecCertificate, int, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT c.id, c.ca_id, c.common_name, c.certificate_type, c.serial_number,
		       c.certificate_pem, c.private_key_encrypted,
		       c.issued_at, c.expires_at, c.revoked_at, c.revocation_reason,
		       c.created_at,
		       ca.name as ca_name
		FROM ipsec_certificates c
		JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id
		WHERE c.ca_id = $1
	`
	args := []interface{}{caID}
	argIdx := 2

	if certType != "" {
		query += fmt.Sprintf(" AND c.certificate_type = $%d", argIdx)
		args = append(args, certType)
		argIdx++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM ipsec_certificates WHERE ca_id = $1"
	countArgs := []interface{}{caID}
	if certType != "" {
		countQuery += " AND certificate_type = $2"
		countArgs = append(countArgs, certType)
	}

	var total int
	if err := db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Add pagination
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	query += fmt.Sprintf(" ORDER BY c.created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := db.QueryContext(ctx, query, args...)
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

	return certs, total, nil
}

func (g *Gateway) getIPSecCertificateByID(ctx context.Context, id int) (*IPSecCertificate, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT c.id, c.ca_id, c.common_name, c.certificate_type, c.serial_number,
		       c.certificate_pem, c.private_key_encrypted,
		       c.issued_at, c.expires_at, c.revoked_at, c.revocation_reason,
		       c.created_at,
		       ca.name as ca_name
		FROM ipsec_certificates c
		JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id
		WHERE c.id = $1
	`

	var c IPSecCertificate
	err := db.QueryRowContext(ctx, query, id).Scan(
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

	query := `
		INSERT INTO ipsec_certificates (
			ca_id, common_name, certificate_type, serial_number,
			certificate_pem, private_key_encrypted,
			issued_at, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`

	var id int
	var createdAt time.Time
	err := db.QueryRowContext(ctx, query,
		req.CAID, req.CommonName, req.CertificateType, serialNumber,
		certPEM, storedKey,
		issuedAt, expiresAt,
	).Scan(&id, &createdAt)
	if err != nil {
		return nil, err
	}

	return g.getIPSecCertificateByID(ctx, id)
}

// repointIPSecCertReferences updates every foreign key that pointed at the
// old certificate so it now points at the regenerated one. Covers:
//   - ipsec_connections.remote_cert_id
//   - ipsec_interfaces.local_cert_id
//   - ipsec_interfaces.remote_cert_id
//
// Called from HandleRegenerateIPSecCertificate immediately after the new
// cert is persisted. If this step is skipped, the mobile-profile generator
// will keep serving the revoked PKCS#12 because the explicit cert reference
// on the connection/interface wins over the "latest non-revoked" fallback.
func (g *Gateway) repointIPSecCertReferences(ctx context.Context, oldID, newID int) error {
	db := g.dbManager.GetDB()

	updates := []struct {
		table  string
		column string
	}{
		{"ipsec_connections", "remote_cert_id"},
		{"ipsec_interfaces", "local_cert_id"},
		{"ipsec_interfaces", "remote_cert_id"},
	}
	for _, u := range updates {
		// #nosec G201 -- table/column identifiers are hardcoded literals, not user input
		query := fmt.Sprintf("UPDATE %s SET %s = $1 WHERE %s = $2", u.table, u.column, u.column)
		if _, err := db.ExecContext(ctx, query, newID, oldID); err != nil {
			return fmt.Errorf("repoint %s.%s: %w", u.table, u.column, err)
		}
	}
	return nil
}

func (g *Gateway) revokeIPSecCertificate(ctx context.Context, id int, reason string) error {
	db := g.dbManager.GetDB()

	// NOTE: ipsec_certificates does not have an updated_at column. Older code
	// referenced it here and failed silently for callers that discarded errors.
	// Also set revoked=true (not just revoked_at) so queries that filter on
	// "revoked = false" (e.g. ipsec_mobile_profiles_api.go) correctly skip
	// revoked certs.
	_, err := db.ExecContext(ctx,
		"UPDATE ipsec_certificates SET revoked = true, revoked_at = NOW(), revocation_reason = $2 WHERE id = $1",
		id, reason,
	)
	return err
}

func (g *Gateway) getIPSecRevokedCertificates(ctx context.Context, caID int) ([]string, error) {
	db := g.dbManager.GetDB()

	query := "SELECT serial_number FROM ipsec_certificates WHERE ca_id = $1 AND revoked_at IS NOT NULL"
	rows, err := db.QueryContext(ctx, query, caID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	serials := []string{}
	for rows.Next() {
		var serial string
		if err := rows.Scan(&serial); err != nil {
			continue
		}
		serials = append(serials, serial)
	}

	return serials, nil
}

// ============================================================================
// Helper Functions
// ============================================================================

func convertIPSecCAToResponse(ca IPSecCertificateAuthority) IPSecCAResponse {
	return IPSecCAResponse{
		ID:                    ca.ID,
		AgentID:               ca.AgentID,
		Name:                  ca.Name,
		CommonName:            ca.CommonName,
		Organization:          ca.Organization,
		KeyType:               ca.KeyType,
		KeySize:               ca.KeySize,
		ValidityDays:          ca.ValidityDays,
		IssuedAt:              ca.IssuedAt,
		ExpiresAt:             ca.ExpiresAt,
		CertificateCount:      ca.CertificateCount,
		CRLDistributionPoints: ca.CRLDistributionPoints,
		CreatedAt:             ca.CreatedAt,
		UpdatedAt:             ca.UpdatedAt,
	}
}

func convertIPSecCertificateToResponse(c IPSecCertificate) IPSecCertificateResponse {
	return IPSecCertificateResponse{
		ID:               c.ID,
		CAID:             c.CAID,
		CAName:           c.CAName,
		CommonName:       c.CommonName,
		CertificateType:  c.CertificateType,
		SerialNumber:     c.SerialNumber,
		SubjectAltNames:  c.SubjectAltNames,
		IssuedAt:         c.IssuedAt,
		ExpiresAt:        c.ExpiresAt,
		RevokedAt:        c.RevokedAt,
		RevocationReason: c.RevocationReason,
		CreatedAt:        c.CreatedAt,
		UpdatedAt:        c.UpdatedAt,
	}
}

// ============================================================================
// Agent Deployment Helpers
// ============================================================================

// deployIPSecCAToAgent sends the CA certificate to the agent for deployment
// to /etc/swanctl/x509ca/. Fire-and-forget: logs errors but doesn't block.
func (g *Gateway) deployIPSecCAToAgent(agentID string, caID int, name, certPEM string) error {
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", agentID)
	}

	msg := GatewayMessage{
		Type:      "ipsec_load_cert",
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"type": "x509ca",
			"name": sanitizeCertName(name),
			"data": certPEM,
		},
	}

	logger.Info("Deploying IPSec CA %q (id=%d) to agent %s", name, caID, agentID)
	if err := agent.SendMessage(msg); err != nil {
		return fmt.Errorf("failed to send CA cert to agent: %w", err)
	}
	return nil
}

// deployIPSecCertToAgent sends a certificate and its private key to the agent
// for deployment to /etc/swanctl/x509/ and /etc/swanctl/private/.
func (g *Gateway) deployIPSecCertToAgent(agentID string, certID int, name, certPEM, keyPEM string) error {
	agent := g.GetAgentByID(agentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", agentID)
	}

	safeName := sanitizeCertName(name)

	// Deploy certificate
	certMsg := GatewayMessage{
		Type:      "ipsec_load_cert",
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"type": "x509",
			"name": safeName,
			"data": certPEM,
		},
	}

	logger.Info("Deploying IPSec cert %q (id=%d) to agent %s", name, certID, agentID)
	if err := agent.SendMessage(certMsg); err != nil {
		return fmt.Errorf("failed to send cert to agent: %w", err)
	}

	// Deploy private key
	keyMsg := GatewayMessage{
		Type:      "ipsec_load_key",
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"type": "rsa",
			"name": safeName,
			"data": keyPEM,
		},
	}

	if err := agent.SendMessage(keyMsg); err != nil {
		return fmt.Errorf("failed to send private key to agent: %w", err)
	}

	return nil
}

// getAndIncrementCASerial atomically reads and increments the CA serial counter.
func (g *Gateway) getAndIncrementCASerial(ctx context.Context, caID int) (int64, error) {
	db := g.dbManager.GetDB()

	var serial int64
	err := db.QueryRowContext(ctx,
		`UPDATE ipsec_certificate_authorities
		 SET ca_serial = ca_serial + 1, updated_at = NOW()
		 WHERE id = $1
		 RETURNING ca_serial`,
		caID,
	).Scan(&serial)
	if err != nil {
		return 0, fmt.Errorf("failed to increment CA serial: %w", err)
	}

	return serial, nil
}

// sanitizeCertName produces a safe filename component from a certificate name.
func sanitizeCertName(name string) string {
	safe := make([]byte, 0, len(name))
	for _, c := range []byte(name) {
		switch {
		case c >= 'a' && c <= 'z',
			c >= 'A' && c <= 'Z',
			c >= '0' && c <= '9',
			c == '-', c == '_', c == '.':
			safe = append(safe, c)
		case c == ' ':
			safe = append(safe, '_')
		default:
			safe = append(safe, '_')
		}
	}
	if len(safe) == 0 {
		return "cert"
	}
	return string(safe)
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
