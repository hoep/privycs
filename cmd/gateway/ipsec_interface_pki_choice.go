package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/hoep/privycs/pkg/logger"
)

// ipsecPKIChoiceError is a rejected CA or certificate choice for an IPsec
// interface: status and a message for the operator.
type ipsecPKIChoiceError struct {
	status  int
	message string
}

func (e *ipsecPKIChoiceError) Error() string { return e.message }

// validateIPSecPKIChoice checks the CA and local certificate chosen for an
// IPsec interface on agentID: both must exist and belong to that site, and a
// chosen certificate must have been issued by the chosen CA. The site only
// has its own CAs' files, so another site's CA or certificate cannot work
// there. It returns the CA to link: the chosen one, or the certificate's CA
// when only a certificate was chosen (nil when neither was chosen).
func (g *Gateway) validateIPSecPKIChoice(ctx context.Context, agentID string, caID, certID *int) (*int, error) {
	if caID != nil {
		ca, err := g.getIPSecCAByID(ctx, *caID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &ipsecPKIChoiceError{http.StatusBadRequest, fmt.Sprintf("the chosen CA (%d) does not exist", *caID)}
		}
		if err != nil {
			return nil, fmt.Errorf("load CA %d: %w", *caID, err)
		}
		if ca.AgentID != agentID {
			return nil, &ipsecPKIChoiceError{http.StatusBadRequest, fmt.Sprintf("the CA %q belongs to another site; choose a CA of this site", ca.Name)}
		}
	}
	if certID == nil {
		return caID, nil
	}

	cert, err := g.getIPSecCertificateByID(ctx, *certID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &ipsecPKIChoiceError{http.StatusBadRequest, fmt.Sprintf("the chosen certificate (%d) does not exist", *certID)}
	}
	if err != nil {
		return nil, fmt.Errorf("load certificate %d: %w", *certID, err)
	}
	if caID != nil {
		if cert.CAID != *caID {
			return nil, &ipsecPKIChoiceError{http.StatusBadRequest, fmt.Sprintf("the certificate %q was not issued by the chosen CA", cert.CommonName)}
		}
		return caID, nil
	}
	certCA, err := g.getIPSecCAByID(ctx, cert.CAID)
	if err != nil {
		return nil, fmt.Errorf("load CA %d of certificate %d: %w", cert.CAID, *certID, err)
	}
	if certCA.AgentID != agentID {
		return nil, &ipsecPKIChoiceError{http.StatusBadRequest, fmt.Sprintf("the certificate %q belongs to another site; choose a certificate of this site", cert.CommonName)}
	}
	linked := cert.CAID
	return &linked, nil
}

// respondIPSecPKIChoiceError answers a failed validateIPSecPKIChoice.
func respondIPSecPKIChoiceError(w http.ResponseWriter, err error) {
	var choiceErr *ipsecPKIChoiceError
	if errors.As(err, &choiceErr) {
		respondWithError(w, choiceErr.status, choiceErr.message, nil)
		return
	}
	logger.Error("IPSec CA/certificate check failed: %v", err)
	respondWithError(w, http.StatusInternalServerError, "Failed to check the chosen CA and certificate", nil)
}

// provisionIPSecServerCertFromCA issues the server certificate of a new
// IPsec interface from the CA the operator chose, when no certificate was
// chosen with it. Before, the wizard's CA choice never reached the gateway
// and every interface got a new CA of its own; the wizard instead issued a
// client-type certificate that was then left unused.
//
// The certificate is a server certificate with the interface's local
// identity as subject alternative name, like the one the automatic PKI
// issues. Failures are logged; the interface stays linked to the CA and can
// get a certificate later, as with the automatic PKI.
func (g *Gateway) provisionIPSecServerCertFromCA(ctx context.Context, req *CreateIPSecInterfaceRequest, interfaceID int) {
	ca, err := g.getIPSecCAByID(ctx, *req.CAID)
	if err != nil {
		logger.Warning("IPSec %s: chosen CA %d not loaded, no server certificate issued: %v", req.InterfaceName, *req.CAID, err)
		return
	}
	if ca.CACertificate == "" || ca.CAKeyEncrypted == "" {
		logger.Warning("IPSec %s: CA %q has no certificate or key, no server certificate issued", req.InterfaceName, ca.Name)
		return
	}
	caKey, err := g.decryptIPSecKey(ca.AgentID, ca.CAKeyEncrypted)
	if err != nil {
		logger.Warning("IPSec %s: CA %q key not readable, no server certificate issued: %v", req.InterfaceName, ca.Name, err)
		return
	}
	// The site needs the CA to send the chain and check clients' certificates.
	if deployErr := g.deployIPSecCAToAgent(req.AgentID, ca.ID, ca.Name, ca.CACertificate); deployErr != nil {
		logger.Warning("IPSec %s: CA %q not deployed to the site (can retry later): %v", req.InterfaceName, ca.Name, deployErr)
	}
	g.issueIPSecInterfaceServerCert(ctx, req.AgentID, req.InterfaceName, req, interfaceID, ca, ca.CACertificate, caKey)
}
