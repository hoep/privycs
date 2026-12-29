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

	// Validate required fields + apply key-param defaults (extracted to services;
	// messages and defaults unchanged).
	if ve := services.ValidateIPSecCACreate(req.AgentID, req.Name, req.CommonName); ve != nil {
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		return
	}
	req.KeyType, req.KeySize, req.ValidityDays = services.DefaultIPSecCAKeyParams(req.KeyType, req.KeySize, req.ValidityDays)

	// Verify agent exists
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondSiteOffline(w)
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

	users, err := repository.NewIPSecSQL(g.dbManager.GetDB()).ListCertificateAuthorityUsers(r.Context(), id)
	if err != nil {
		logger.Error("Failed to check the use of IPSec CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to check whether the CA is in use", nil)
		return
	}
	if len(users) > 0 {
		respondWithError(w, http.StatusConflict,
			"The certificate authority is in use by "+strings.Join(users, ", ")+". Delete these first or give them another CA.", nil)
		return
	}

	// The file names are only known while the certificates are in the database.
	files, err := g.ipsecCredFilesOfCA(r.Context(), ca.AgentID, id)
	if err != nil {
		logger.Error("Failed to list the files of IPSec CA %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete CA", nil)
		return
	}

	// Delete CA
	if err := g.deleteIPSecCA(r.Context(), id); err != nil {
		logger.Error("Failed to delete IPSec CA: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete CA", nil)
		return
	}
	g.removeIPSecCredFiles(ca.AgentID, ca.Name, files)

	w.WriteHeader(http.StatusNoContent)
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
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())
	filter := repository.IPSecCAListFilter{AgentID: agentID, Limit: limit, Offset: offset}

	total, err := repo.CountCertificateAuthoritiesFiltered(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	rows, err := repo.ListCertificateAuthoritiesRows(ctx, filter)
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
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return cas, total, nil
}

func (g *Gateway) getIPSecCAByID(ctx context.Context, id int) (*IPSecCertificateAuthority, error) {
	var ca IPSecCertificateAuthority
	// issued_at / expires_at are nullable, and older cloned CA rows can
	// have them NULL — scan via sql.NullTime so the load never crashes
	// on "converting NULL to time.Time" (which surfaced as a 400
	// "failed to load CA" on twin-clone config downloads).
	var issuedAt, expiresAt sql.NullTime
	err := repository.NewIPSecSQL(g.dbManager.GetDB()).GetCertificateAuthorityByIDRow(ctx, id).Scan(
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

	var id int
	var createdAt, updatedAt time.Time
	err := repository.NewIPSecSQL(db).InsertCertificateAuthorityRow(ctx,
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

	// The certificates go with the CA, or both stay.
	return repo.DeleteCertificateAuthority(ctx, id)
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
	// The stored number is the gateway's own; users compare with the one in the
	// certificate.
	if serial := certificateSerial(c.Certificate); serial != nil {
		c.SerialNumber = serial.Text(16)
	}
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

const (
	// trackedPKIDispatchTimeout bounds the tracked dispatch itself -- the
	// `commands` INSERT plus the hand-off to the agent's send queue -- NOT the
	// agent-side work, which is governed by the per-type execution budget in
	// commandExecutionTimeoutsMs.
	//
	// It is deliberately derived from context.Background() rather than from the
	// caller's request context. These helpers are invoked both from HTTP handlers
	// and from background workers (twin_autosync, peer_clone_move), and binding a
	// credential deploy to the HTTP request would mean a client that hangs up
	// mid-request cancels the INSERT -- reintroducing the untracked push this
	// change exists to remove.
	trackedPKIDispatchTimeout = 5 * time.Second

	// The IPSec PKI deploy helpers have no user context to carry: they are called
	// from background reconcilers as well as operator handlers, and Command.Validate
	// requires a non-empty initiator on every tracked command. They are attributed
	// to the seeded "system" identity (auth_seeder.go), which is the convention
	// already used for gateway-initiated work elsewhere in this package.
	trackedPKIInitiatorUserID   = "system"
	trackedPKIInitiatorUsername = "system"
)

// deployIPSecCAToAgent sends the CA certificate to the agent for deployment
// to /etc/swanctl/x509ca/.
//
// TRACKED DISPATCH. This was a fire-and-forget agent.SendMessage and every caller
// only logs a warning on error, so a frame lost after the send (WebSocket torn
// down, agent restarted before it applied) left the CA row in the database and
// nothing in the agent's swanctl store -- permanently, because regular
// (non-twin) PKI has no periodic reconciler and IPSec has no incremental
// re-push. The command is now persisted as a `commands` row BEFORE it leaves the
// gateway, so that loss becomes a recorded outcome instead of a silent success.
//
// The signature and error contract are unchanged, so all ten callers -- HTTP
// handlers and background workers alike -- keep their existing behaviour. An
// offline agent still returns an error; the difference is that the command row
// now exists, times out, and is visible.
func (g *Gateway) deployIPSecCAToAgent(agentID string, caID int, name, certPEM string) error {
	ctx, cancel := context.WithTimeout(context.Background(), trackedPKIDispatchTimeout)
	defer cancel()

	// Payload keys are exactly the ones the agent's ipsecLoadCertCommand reads
	// (type, name, data). type=x509ca selects /etc/swanctl/x509ca as the target.
	if _, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandTypeIPSecLoadCA,
		Payload: CommandPayload{
			"type": "x509ca",
			"name": services.SanitizeCertName(name),
			"data": certPEM,
		},
		AgentID:  agentID,
		UserID:   trackedPKIInitiatorUserID,
		Username: trackedPKIInitiatorUsername,
	}); err != nil {
		return fmt.Errorf("failed to send CA cert to agent: %w", err)
	}

	logger.Info("Deploying IPSec CA %q (id=%d) to agent %s", name, caID, agentID)
	return nil
}
