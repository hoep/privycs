package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// createOpenVPNCAAPIRequest is the body of POST /api/v1/openvpn/cas. The
// validity comes under three names from the different callers.
type createOpenVPNCAAPIRequest struct {
	Name         string `json:"name"`
	AgentID      string `json:"agent_id"`
	CommonName   string `json:"common_name"`
	KeyType      string `json:"key_type"`
	KeySize      int    `json:"key_size"`
	DaysValid    int    `json:"days_valid"`
	ValidityDays int    `json:"validity_days"`
	ValidDays    int    `json:"valid_days"`

	Organization       string `json:"organization"`
	OrganizationalUnit string `json:"organizational_unit"`
	Country            string `json:"country"`
	State              string `json:"state"`
	Locality           string `json:"locality"`
	Email              string `json:"email"`
}

var countryCodeRegex = regexp.MustCompile(`^[A-Za-z]{2}$`)

// normalize fills in the defaults and says, in words for the user, what is
// wrong with the request; "" when nothing is.
func (r *createOpenVPNCAAPIRequest) normalize() string {
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" || r.AgentID == "" {
		return "name and agent_id are required"
	}
	if ve := services.ValidateOpenVPNCAName(r.Name); ve != nil {
		return ve.Msg
	}
	if r.KeyType != "" && !strings.EqualFold(r.KeyType, "rsa") {
		return "OpenVPN certificate authorities use RSA keys"
	}
	if r.KeySize == 0 {
		r.KeySize = 4096
	}
	if r.KeySize != 2048 && r.KeySize != 4096 {
		return "The key size must be 2048 or 4096"
	}
	for _, days := range []int{r.ValidityDays, r.ValidDays, 3650} {
		if r.DaysValid == 0 {
			r.DaysValid = days
		}
	}
	if r.DaysValid < 1 || r.DaysValid > 36500 {
		return "The validity must be between 1 and 36500 days"
	}
	if r.Country != "" && !countryCodeRegex.MatchString(r.Country) {
		return "The country must be a two-letter code"
	}
	r.Country = strings.ToUpper(r.Country)
	if r.CommonName = strings.TrimSpace(r.CommonName); r.CommonName == "" {
		r.CommonName = r.Name
	}
	for _, text := range []string{r.CommonName, r.Organization, r.OrganizationalUnit, r.State, r.Locality, r.Email} {
		if len(text) > 64 || strings.ContainsFunc(text, func(c rune) bool { return c < ' ' }) {
			return "The certificate fields must be single lines of at most 64 characters"
		}
	}
	return ""
}

// agentFailure is the reason a site gave for not doing what it was asked, ""
// when it did it.
func agentFailure(response *GatewayMessage) string {
	if response == nil || response.Data == nil {
		return "it sent an empty answer"
	}
	if ok, _ := response.Data["success"].(bool); ok {
		return ""
	}
	if reason, _ := response.Data["error"].(string); reason != "" {
		return reason
	}
	return "it gave no reason"
}

// certificateExpiry is the end of a certificate's validity, nil when it cannot
// be read.
func certificateExpiry(certPEM string) *time.Time {
	if cert := parseCertificatePEM(certPEM); cert != nil {
		return &cert.NotAfter
	}
	return nil
}

// HandleCreateOpenVPNCA has the site generate a certificate authority and
// stores it. The private key never leaves the gateway.
// POST /api/v1/openvpn/cas
func (g *Gateway) HandleCreateOpenVPNCA(w http.ResponseWriter, r *http.Request) {
	var req createOpenVPNCAAPIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if problem := req.normalize(); problem != "" {
		respondWithError(w, http.StatusBadRequest, problem, nil)
		return
	}
	agent := g.GetAgentByID(req.AgentID)
	if agent == nil {
		respondSiteOffline(w)
		return
	}

	repo := NewOpenVPNCARepository(g.dbManager.GetDB())
	if _, err := repo.GetByName(r.Context(), req.AgentID, req.Name); err == nil {
		respondWithError(w, http.StatusConflict, "The site already has a certificate authority with this name", nil)
		return
	}

	response, err := g.sendCommandWithTimeout(agent, GatewayMessage{
		Type:      "openvpn_create_ca",
		AgentID:   req.AgentID,
		Timestamp: time.Now(),
		RequestID: uuid.New().String(),
		Data: map[string]interface{}{
			"name":                req.Name,
			"common_name":         req.CommonName,
			"key_size":            req.KeySize,
			"days_valid":          req.DaysValid,
			"organization":        req.Organization,
			"organizational_unit": req.OrganizationalUnit,
			"country":             req.Country,
			"state":               req.State,
			"locality":            req.Locality,
			"email":               req.Email,
		},
	}, 60*time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create CA", err)
		return
	}
	if failure := agentFailure(response); failure != "" {
		respondWithError(w, http.StatusBadGateway, "The site could not create the certificate authority: "+failure, nil)
		return
	}

	caReq, err := g.openVPNCAFromAgent(&req, response)
	if err != nil {
		logger.Error("OpenVPN CA %s of %s: %v", req.Name, req.AgentID, err)
		respondWithError(w, http.StatusBadGateway, "The site did not return a usable certificate authority", nil)
		return
	}
	created, err := repo.Create(r.Context(), caReq)
	if err != nil {
		logger.Error("Failed to store OpenVPN CA %s of %s: %v", req.Name, req.AgentID, err)
		respondWithError(w, http.StatusInternalServerError, "The certificate authority could not be stored", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, map[string]interface{}{
		"success":    true,
		"message":    "Certificate authority created",
		"id":         created.ID,
		"name":       created.Name,
		"agent_id":   created.AgentID,
		"expires_at": certificateExpiry(created.CACert),
	})
}

// openVPNCAFromAgent turns the site's answer into the row to store. What the
// certificate says counts, not what was asked for: older sites ignore some of
// the fields.
func (g *Gateway) openVPNCAFromAgent(req *createOpenVPNCAAPIRequest, response *GatewayMessage) (*CreateOpenVPNCARequest, error) {
	result, _ := response.Data["result"].(map[string]interface{})
	certPEM, _ := result["ca_cert"].(string)
	keyPEM, _ := result["ca_key"].(string)
	cert := parseCertificatePEM(certPEM)
	if cert == nil || !cert.IsCA || keyPEM == "" {
		return nil, errors.New("no CA certificate and key in the answer")
	}
	if g.agentKeyManager == nil {
		return nil, errors.New("no key manager to encrypt the CA key")
	}
	encrypted, err := g.agentKeyManager.EncryptKey(keyPEM)
	if err != nil {
		return nil, err
	}
	first := func(values []string) *string {
		if len(values) == 0 {
			return nil
		}
		return &values[0]
	}
	var email *string
	if req.Email != "" {
		email = &req.Email
	}
	return &CreateOpenVPNCARequest{
		Name:           req.Name,
		AgentID:        req.AgentID,
		CACert:         certPEM,
		CAKeyEncrypted: encrypted,
		OVPNCAConfig: OVPNCAConfig{
			KeySize: req.KeySize, Digest: "sha256",
			DaysValid: int(cert.NotAfter.Sub(cert.NotBefore).Hours() / 24),
		},
		OVPNCASubject: OVPNCASubject{
			Country: first(cert.Subject.Country), State: first(cert.Subject.Province), Locality: first(cert.Subject.Locality),
			Organization: first(cert.Subject.Organization), OrganizationalUnit: first(cert.Subject.OrganizationalUnit),
			CommonName: cert.Subject.CommonName, Email: email,
		},
	}, nil
}
