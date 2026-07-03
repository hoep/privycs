package main

import (
	"context"
	"database/sql"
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
// IPSec Certificate Revocation / Regeneration / CRL Handlers
// ============================================================================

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
		_ = repository.NewIPSecSQL(g.dbManager.GetDB()).
			GetCertSANSourceRow(r.Context(), id).Scan(&remoteID, &localID)
		if remoteID.Valid && localID.Valid {
			sans := services.BuildIPSecClientCertSANs(req.CommonName, localID.String, remoteID.String)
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
// Database Operations - Revocation
// ============================================================================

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
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())
	if err := repo.RepointCertRefOnConnectionRemote(ctx, newID, oldID); err != nil {
		return fmt.Errorf("repoint ipsec_connections.remote_cert_id: %w", err)
	}
	if err := repo.RepointCertRefOnInterfaceLocal(ctx, newID, oldID); err != nil {
		return fmt.Errorf("repoint ipsec_interfaces.local_cert_id: %w", err)
	}
	if err := repo.RepointCertRefOnInterfaceRemote(ctx, newID, oldID); err != nil {
		return fmt.Errorf("repoint ipsec_interfaces.remote_cert_id: %w", err)
	}
	return nil
}

func (g *Gateway) revokeIPSecCertificate(ctx context.Context, id int, reason string) error {
	return repository.NewIPSecSQL(g.dbManager.GetDB()).RevokeCertificate(ctx, id, reason)
}

func (g *Gateway) getIPSecRevokedCertificates(ctx context.Context, caID int) ([]string, error) {
	return repository.NewIPSecSQL(g.dbManager.GetDB()).ListRevokedSerials(ctx, caID)
}
