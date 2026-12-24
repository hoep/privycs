package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"sync"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// IPSec post-quantum preshared keys (RFC 8784), one per client.
//
// The PPK is mixed into the IKE_AUTH key derivation next to the classical
// (EC)DH exchange, so recorded traffic stays confidential even if (EC)DH is
// broken later. Each client (ipsec_connections row) has its own key: strongSwan
// as responder finds it by the PPK identity the client sends, and a leaked
// profile exposes only that client.
//
// Modes per interface:
//   - off:      no PPKs are loaded or handed out.
//   - optional: PPKs are loaded and in every profile; a client without one
//     (Windows IKEv2, older Apple clients) still connects, classical only.
//   - required: a client that does not use its PPK is refused.

const (
	ppkModeOff      = "off"
	ppkModeOptional = "optional"
	ppkModeRequired = "required"
)

// ppkModeOf maps the stored policy to its mode name.
func ppkModeOf(p repository.IPSecPPKPolicy) string {
	switch {
	case !p.PQSafe:
		return ppkModeOff
	case p.Required:
		return ppkModeRequired
	default:
		return ppkModeOptional
	}
}

// ppkPolicyFor maps a mode name to the stored columns.
func ppkPolicyFor(mode string) (pqSafe, required bool, err error) {
	switch mode {
	case ppkModeOff:
		return false, false, nil
	case ppkModeOptional:
		return true, false, nil
	case ppkModeRequired:
		return true, true, nil
	}
	return false, false, fmt.Errorf("mode must be %q, %q or %q", ppkModeOff, ppkModeOptional, ppkModeRequired)
}

// ipsecPPKLocks serializes PPK changes per interface, so two requests cannot
// hand the same client two different keys.
var ipsecPPKLocks sync.Map

func lockIPSecPPK(interfaceID int) func() {
	m, _ := ipsecPPKLocks.LoadOrStore(interfaceID, &sync.Mutex{})
	mu := m.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

var ppkHexPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// generateConnectionPPK gives one client a new PPK, sealed with the gateway
// master key (the same key the twin copies and the profile path open).
func (g *Gateway) generateConnectionPPK(ctx context.Context, repo *repository.IPSecSQL, connectionID int) error {
	if g.agentKeyManager == nil {
		return errors.New("no key manager")
	}
	id, secretHex, err := services.GenerateIPSecPPK()
	if err != nil {
		return err
	}
	enc, err := g.agentKeyManager.EncryptKey(secretHex)
	if err != nil {
		return fmt.Errorf("seal PPK: %w", err)
	}
	return repo.SetConnectionPPK(ctx, connectionID, id, enc)
}

// ensureConnectionPPKs gives every client of the interface that has none a
// PPK. Callers hold the interface lock.
func (g *Gateway) ensureConnectionPPKs(ctx context.Context, repo *repository.IPSecSQL, interfaceID int) (int, error) {
	ids, err := repo.ListConnectionsWithoutPPK(ctx, interfaceID)
	if err != nil {
		return 0, err
	}
	for i, id := range ids {
		if err := g.generateConnectionPPK(ctx, repo, id); err != nil {
			return i, fmt.Errorf("client %d: %w", id, err)
		}
	}
	return len(ids), nil
}

// openPPKSecret decrypts a stored PPK. The master key is tried first; the
// agent-key fallback covers a value re-sealed by an older clone path. A value
// that does not open to a 256-bit hex key is an error, never forwarded: charon
// would mix the raw envelope in as the key and every handshake would fail.
func (g *Gateway) openPPKSecret(agentID, enc string) (string, error) {
	secret, err := g.agentKeyManager.decryptKey(enc)
	if err != nil {
		secret, err = g.agentKeyManager.DecryptWithAnyAgentKey(agentID, enc)
	}
	if err != nil {
		return "", err
	}
	if !ppkHexPattern.MatchString(secret) {
		return "", errors.New("decrypted PPK is not a 256-bit hex key")
	}
	return secret, nil
}

// clientPPKPayload returns the PPK fields of the agent start payload. On the
// source interface, clients still without a PPK get one first, so every
// insert path (wizard, enrollment, peer clone) converges on the next deploy.
// A managed twin clone only receives the source's keys through twin sync.
func (g *Gateway) clientPPKPayload(ctx context.Context, iface *IPSecInterface) (required bool, ppks []map[string]string, err error) {
	db := g.dbManager.GetDB()
	repo := repository.NewIPSecSQL(db)
	policy, err := repo.GetInterfacePPKPolicy(ctx, iface.ID)
	if err != nil || !policy.PQSafe {
		return false, nil, err
	}
	if !isManagedTwinClone(ctx, db, "ipsec", iface.ID) {
		unlock := lockIPSecPPK(iface.ID)
		n, ensureErr := g.ensureConnectionPPKs(ctx, repo, iface.ID)
		unlock()
		if ensureErr != nil {
			logger.Error("IPSec interface %s: PPK for new clients failed: %v", iface.InterfaceName, ensureErr)
		} else if n > 0 {
			logger.Info("IPSec interface %s: generated PPK for %d client(s)", iface.InterfaceName, n)
		}
	}
	stored, err := repo.ListInterfacePPKs(ctx, iface.ID)
	if err != nil {
		return false, nil, err
	}
	for _, p := range stored {
		secret, openErr := g.openPPKSecret(iface.AgentID, p.SecretEncrypted)
		if openErr != nil {
			logger.Error("IPSec interface %s: PPK of client %d cannot be opened (%v), left out; that client connects only if PPK is optional",
				iface.InterfaceName, p.ConnectionID, openErr)
			continue
		}
		ppks = append(ppks, map[string]string{"id": p.PPKID, "secret": secret})
	}
	return policy.Required, ppks, nil
}

// applyClientPPKs adds the PPK fields to an agent start payload. A failure
// leaves them out, so the interface starts classical-only, and is logged.
func (g *Gateway) applyClientPPKs(ctx context.Context, startData map[string]interface{}, iface *IPSecInterface) {
	required, ppks, err := g.clientPPKPayload(ctx, iface)
	if err != nil {
		// Fail closed: the mode is unknown, so the interface must not fall back
		// to accepting classical-only clients. Clients are refused until the
		// next deploy reads the keys.
		logger.Error("IPSec interface %s: PPK data not loaded (%v); requiring a PPK without loading any (fail closed)", iface.InterfaceName, err)
		startData["ppk_required"] = true
		return
	}
	if required {
		startData["ppk_required"] = true
	}
	if len(ppks) > 0 {
		startData["ppks"] = ppks
	}
	logger.Info("IPSec interface %s: %d client PPK(s), required=%v", iface.InterfaceName, len(ppks), required)
}

// redeployIfRunning applies a PPK change to strongSwan. A stopped interface is
// left stopped: ipsec_start_interface would start it.
func (g *Gateway) redeployIfRunning(ctx context.Context, interfaceID int, running bool) (applied bool, err error) {
	if !running {
		return false, nil
	}
	if err := g.deployIPSecInterfaceToAgent(ctx, interfaceID); err != nil {
		return false, err
	}
	return true, nil
}

// ipsecPPKStatus is the response of the PPK endpoints.
type ipsecPPKStatus struct {
	Mode           string `json:"mode"`
	ClientsTotal   int    `json:"clients_total"`
	ClientsWithPPK int    `json:"clients_with_ppk"`
	Applied        bool   `json:"applied"`
	ApplyError     string `json:"apply_error,omitempty"`
}

func (g *Gateway) ipsecPPKStatusOf(ctx context.Context, interfaceID int) (ipsecPPKStatus, repository.IPSecPPKPolicy, error) {
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())
	policy, err := repo.GetInterfacePPKPolicy(ctx, interfaceID)
	if err != nil {
		return ipsecPPKStatus{}, policy, err
	}
	total, with, err := repo.CountInterfacePPKs(ctx, interfaceID)
	if err != nil {
		return ipsecPPKStatus{}, policy, err
	}
	return ipsecPPKStatus{Mode: ppkModeOf(policy), ClientsTotal: total, ClientsWithPPK: with}, policy, nil
}

// HandleGetIPSecInterfacePPK returns the PPK mode of an interface.
// GET /api/v1/ipsec/interfaces/{id}/ppk
func (g *Gateway) HandleGetIPSecInterfacePPK(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}
	status, _, err := g.ipsecPPKStatusOf(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if err != nil {
		logger.Error("IPSec PPK status of interface %d: %v", id, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to read PPK status", nil)
		return
	}
	g.respondJSON(w, status)
}

// HandleSetIPSecInterfacePPK sets the PPK mode of an interface, gives every
// client without a PPK one and applies the change to a running interface.
// PUT /api/v1/ipsec/interfaces/{id}/ppk  {"mode": "off|optional|required"}
func (g *Gateway) HandleSetIPSecInterfacePPK(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid interface ID", nil)
		return
	}
	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	pqSafe, required, err := ppkPolicyFor(req.Mode)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "ipsec", id) {
		return
	}
	status, setErr := g.setIPSecPPKMode(r.Context(), id, pqSafe, required)
	g.auditIPSecPPK(r, "ipsec_ppk_mode_changed", "ipsec_interface", id, req.Mode, setErr)
	if errors.Is(setErr, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}
	if setErr != nil {
		logger.Error("IPSec PPK mode of interface %d: %v", id, setErr)
		respondWithError(w, http.StatusInternalServerError, "Failed to set PPK mode", nil)
		return
	}
	g.respondJSON(w, status)
}

func (g *Gateway) setIPSecPPKMode(ctx context.Context, interfaceID int, pqSafe, required bool) (ipsecPPKStatus, error) {
	running, err := g.storeIPSecPPKMode(ctx, interfaceID, pqSafe, required)
	if err != nil {
		return ipsecPPKStatus{}, err
	}
	return g.ppkStatusAfterChange(ctx, interfaceID, running)
}

// storeIPSecPPKMode writes the mode under the interface lock. The deploy runs
// after the lock is released: it takes the same lock (clientPPKPayload).
func (g *Gateway) storeIPSecPPKMode(ctx context.Context, interfaceID int, pqSafe, required bool) (running bool, err error) {
	unlock := lockIPSecPPK(interfaceID)
	defer unlock()
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())
	policy, err := repo.GetInterfacePPKPolicy(ctx, interfaceID)
	if err != nil {
		return false, err
	}
	if pqSafe {
		// Keys first: a "required" interface must never be live without them.
		if _, err := g.ensureConnectionPPKs(ctx, repo, interfaceID); err != nil {
			return false, err
		}
	}
	if err := repo.SetInterfacePPKPolicy(ctx, interfaceID, pqSafe, required); err != nil {
		return false, err
	}
	return policy.IsRunning, nil
}

// ppkStatusAfterChange applies a stored change to a running interface and
// reports the result. A failed apply keeps the stored change; the next start
// or deploy applies it.
func (g *Gateway) ppkStatusAfterChange(ctx context.Context, interfaceID int, running bool) (ipsecPPKStatus, error) {
	status, _, err := g.ipsecPPKStatusOf(ctx, interfaceID)
	if err != nil {
		return ipsecPPKStatus{}, err
	}
	status.Applied, err = g.redeployIfRunning(ctx, interfaceID, running)
	if err != nil {
		status.ApplyError = err.Error()
	}
	return status, nil
}

// HandleRotateIPSecConnectionPPK gives one client a new PPK. The client needs
// a fresh profile afterwards.
// POST /api/v1/ipsec/connections/{id}/ppk/rotate
func (g *Gateway) HandleRotateIPSecConnectionPPK(w http.ResponseWriter, r *http.Request) {
	connID, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid connection ID", nil)
		return
	}
	conn, err := g.getIPSecConnectionByID(r.Context(), connID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Connection not found", nil)
		return
	}
	if err != nil {
		logger.Error("IPSec PPK rotate: load connection %d: %v", connID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load connection", nil)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, "ipsec", conn.InterfaceID) {
		return
	}
	status, rotErr := g.rotateConnectionPPK(r.Context(), conn.InterfaceID, connID)
	g.auditIPSecPPK(r, "ipsec_client_ppk_rotated", "ipsec_connection", connID, "", rotErr)
	if errors.Is(rotErr, errPPKOff) {
		respondWithError(w, http.StatusConflict, "Post-quantum PPK is off for this interface", nil)
		return
	}
	if rotErr != nil {
		logger.Error("IPSec PPK rotate of connection %d: %v", connID, rotErr)
		respondWithError(w, http.StatusInternalServerError, "Failed to rotate PPK", nil)
		return
	}
	g.respondJSON(w, status)
}

var errPPKOff = errors.New("ppk off for interface")

func (g *Gateway) rotateConnectionPPK(ctx context.Context, interfaceID, connID int) (ipsecPPKStatus, error) {
	running, err := g.storeRotatedPPK(ctx, interfaceID, connID)
	if err != nil {
		return ipsecPPKStatus{}, err
	}
	return g.ppkStatusAfterChange(ctx, interfaceID, running)
}

func (g *Gateway) storeRotatedPPK(ctx context.Context, interfaceID, connID int) (running bool, err error) {
	unlock := lockIPSecPPK(interfaceID)
	defer unlock()
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())
	policy, err := repo.GetInterfacePPKPolicy(ctx, interfaceID)
	if err != nil {
		return false, err
	}
	if !policy.PQSafe {
		return false, errPPKOff
	}
	if err := g.generateConnectionPPK(ctx, repo, connID); err != nil {
		return false, err
	}
	return policy.IsRunning, nil
}

// afterIPSecClientChange loads a client's PPK into strongSwan right after the
// client was added (a new key) or deleted (its key must go). Only interfaces
// with PPKs on are affected; errors are logged, the next deploy retries.
func (g *Gateway) afterIPSecClientChange(ctx context.Context, interfaceID int) {
	repo := repository.NewIPSecSQL(g.dbManager.GetDB())
	policy, err := repo.GetInterfacePPKPolicy(ctx, interfaceID)
	if err != nil || !policy.PQSafe {
		return
	}
	// Key first, so a profile downloaded right away carries it even if the
	// deploy below fails.
	if !isManagedTwinClone(ctx, g.dbManager.GetDB(), "ipsec", interfaceID) {
		unlock := lockIPSecPPK(interfaceID)
		_, ensureErr := g.ensureConnectionPPKs(ctx, repo, interfaceID)
		unlock()
		if ensureErr != nil {
			logger.Error("IPSec interface %d: PPK for new client failed: %v", interfaceID, ensureErr)
		}
	}
	if _, err := g.redeployIfRunning(ctx, interfaceID, policy.IsRunning); err != nil {
		logger.Error("IPSec interface %d: applying client PPKs after a client change failed: %v", interfaceID, err)
	}
}

func (g *Gateway) auditIPSecPPK(r *http.Request, action, resourceType string, resourceID int, mode string, opErr error) {
	markAudited(r.Context())
	userID, username := auditActorFromRequest(r)
	event := NewAuditEvent(action, EventCategoryConfigChange, EventSeverityInfo, userID, username, opErr == nil).
		WithUserContext(extractClientIP(r), r.UserAgent()).
		WithResource(resourceType, strconv.Itoa(resourceID), "ppk").
		WithTag("configuration")
	if mode != "" {
		event = event.WithTag("ppk_mode:" + mode)
	}
	if opErr != nil {
		event.ErrorMessage = opErr.Error()
	}
	ctx, cancel := context.WithTimeout(context.Background(), configAuditTimeout)
	defer cancel()
	if err := NewAuditLogger(g.dbManager.GetDB()).LogConfigurationChange(ctx, event); err != nil {
		logger.Error("[IPSec PPK] audit record for %s %d failed: %v", resourceType, resourceID, err)
	}
}

// ensureClientPPKForProfile gives a client on a PPK interface its key before
// its profile is built, so a profile never lacks a key the client should have.
// A managed twin clone only carries the source's keys.
func (g *Gateway) ensureClientPPKForProfile(ctx context.Context, interfaceID int) {
	db := g.dbManager.GetDB()
	repo := repository.NewIPSecSQL(db)
	policy, err := repo.GetInterfacePPKPolicy(ctx, interfaceID)
	if err != nil || !policy.PQSafe || isManagedTwinClone(ctx, db, "ipsec", interfaceID) {
		return
	}
	unlock := lockIPSecPPK(interfaceID)
	defer unlock()
	if n, err := g.ensureConnectionPPKs(ctx, repo, interfaceID); err != nil {
		logger.Error("IPSec interface %d: PPK before profile download failed: %v", interfaceID, err)
	} else if n > 0 {
		// strongSwan learns the key with the next deploy; until then the client
		// connects classical-only (optional) or is refused (required).
		logger.Info("IPSec interface %d: generated PPK for %d client(s) at profile download", interfaceID, n)
	}
}

// ipsecDeployLocks serializes full deploys per interface, so an older payload
// (built before a key rotation) can never reach the agent after a newer one.
// Separate from ipsecPPKLocks: the payload build takes that one.
var ipsecDeployLocks sync.Map

func lockIPSecDeploy(interfaceID int) func() {
	m, _ := ipsecDeployLocks.LoadOrStore(interfaceID, &sync.Mutex{})
	mu := m.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}
