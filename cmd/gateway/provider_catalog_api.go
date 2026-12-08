package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/providercatalog"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// Provider catalog settings and results (see provider_catalog_worker.go).
//
//	GET  /api/v1/overlay/providers/interfaces/{id}/catalog  settings, catalogs, last result
//	PUT  /api/v1/overlay/providers/interfaces/{id}/catalog  store settings, trigger a check
//	GET  /api/v1/overlay/providers/catalog-status           per-exit results
//	PUT  /api/v1/overlay/providers/interfaces/{id}/catalog/exits/{exitId}  exclude/include one exit

// maxConnectionsPerKeyLimit bounds the configurable warning threshold.
const maxConnectionsPerKeyLimit = 1000

type catalogOption struct {
	Name                        string `json:"name"`
	DefaultMaxConnectionsPerKey int    `json:"default_max_connections_per_key"`
}

type catalogSettingsResponse struct {
	InterfaceID               int             `json:"interface_id"`
	InterfaceName             string          `json:"interface_name"`
	AgentID                   string          `json:"agent_id"`
	ProviderCatalog           string          `json:"provider_catalog"`
	CatalogAutoUpdateEndpoint bool            `json:"catalog_auto_update_endpoint"`
	MaxConnectionsPerKey      int             `json:"max_connections_per_key"`
	CatalogAutoFixAddress     bool            `json:"catalog_auto_fix_address"`
	AvailableCatalogs         []catalogOption `json:"available_catalogs"`
	LastCheck                 *catalogSummary `json:"last_check,omitempty"`
}

type catalogSettingsRequest struct {
	ProviderCatalog           string `json:"provider_catalog"`
	CatalogAutoUpdateEndpoint bool   `json:"catalog_auto_update_endpoint"`
	MaxConnectionsPerKey      int    `json:"max_connections_per_key"`
	CatalogAutoFixAddress     bool   `json:"catalog_auto_fix_address"`
}

// validate normalises the request and rejects unknown catalogs and bad limits.
func (r *catalogSettingsRequest) validate() error {
	r.ProviderCatalog = strings.ToLower(strings.TrimSpace(r.ProviderCatalog))
	if r.ProviderCatalog != "" && providercatalog.Get(r.ProviderCatalog) == nil {
		return errors.New("unknown provider_catalog")
	}
	if r.MaxConnectionsPerKey < 0 || r.MaxConnectionsPerKey > maxConnectionsPerKeyLimit {
		return errors.New("max_connections_per_key must be between 0 and 1000")
	}
	return nil
}

func availableCatalogs() []catalogOption {
	out := []catalogOption{}
	for _, n := range providercatalog.Names() {
		out = append(out, catalogOption{Name: n, DefaultMaxConnectionsPerKey: providercatalog.Get(n).DefaultMaxConnectionsPerKey()})
	}
	return out
}

func catalogInterfaceID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	return id, err == nil && id > 0
}

func writeCatalogJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (api *SimplifiedOverlayProviderAPI) catalogSettingsResponse(r *http.Request, id int) (*catalogSettingsResponse, error) {
	ci, err := repository.NewProviderCatalogSQL(api.getDB()).GetCatalogSettings(r.Context(), id)
	if err != nil {
		return nil, err
	}
	resp := &catalogSettingsResponse{
		InterfaceID: ci.ID, InterfaceName: ci.InterfaceName, AgentID: ci.AgentID,
		ProviderCatalog: ci.Catalog, CatalogAutoUpdateEndpoint: ci.AutoUpdateEndpoint,
		MaxConnectionsPerKey: ci.MaxConnectionsPerKey, CatalogAutoFixAddress: ci.AutoFixAddress,
		AvailableCatalogs: availableCatalogs(),
	}
	if providerCatalog != nil {
		if s, ok := providerCatalog.Summary(id); ok {
			resp.LastCheck = &s
		}
	}
	return resp, nil
}

// HandleGetProviderCatalog returns the catalog settings of a provider interface.
func (api *SimplifiedOverlayProviderAPI) HandleGetProviderCatalog(w http.ResponseWriter, r *http.Request) {
	id, ok := catalogInterfaceID(r)
	if !ok {
		respondWithError(w, http.StatusBadRequest, "invalid interface id", nil)
		return
	}
	resp, err := api.catalogSettingsResponse(r, id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "not an overlay provider interface", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to load catalog settings", nil)
		return
	}
	writeCatalogJSON(w, resp)
}

// HandleUpdateProviderCatalog stores the catalog settings and triggers a check.
func (api *SimplifiedOverlayProviderAPI) HandleUpdateProviderCatalog(w http.ResponseWriter, r *http.Request) {
	id, ok := catalogInterfaceID(r)
	if !ok {
		respondWithError(w, http.StatusBadRequest, "invalid interface id", nil)
		return
	}
	var req catalogSettingsRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}
	if err := req.validate(); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	updated, err := repository.NewProviderCatalogSQL(api.getDB()).UpdateCatalogSettings(r.Context(), id,
		req.ProviderCatalog, req.CatalogAutoUpdateEndpoint, req.MaxConnectionsPerKey, req.CatalogAutoFixAddress)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to store catalog settings", nil)
		return
	}
	if !updated {
		respondWithError(w, http.StatusNotFound, "not an overlay provider interface", nil)
		return
	}
	if api.gateway != nil {
		_ = api.gateway.LogSystemEvent(&SystemActivityEvent{
			EventType: "provider_catalog_settings_changed", EventCategory: "configuration", Severity: "info", Success: true,
			TargetType: "wireguard_interface", TargetID: strconv.Itoa(id),
			Metadata: map[string]interface{}{"provider_catalog": req.ProviderCatalog,
				"auto_update_endpoint": req.CatalogAutoUpdateEndpoint, "max_connections_per_key": req.MaxConnectionsPerKey,
				"auto_fix_address": req.CatalogAutoFixAddress},
		})
	}
	if providerCatalog != nil && req.ProviderCatalog != "" {
		providerCatalog.Trigger()
	}
	resp, err := api.catalogSettingsResponse(r, id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to load catalog settings", nil)
		return
	}
	writeCatalogJSON(w, resp)
}

type exitCatalogStatusItem struct {
	ExitID      int        `json:"exit_id"`
	ExitName    string     `json:"exit_name"`
	InterfaceID int        `json:"interface_id"`
	AgentID     string     `json:"agent_id"`
	Status      string     `json:"catalog_status"`
	Note        string     `json:"catalog_note"`
	CheckedAt   *time.Time `json:"catalog_checked_at,omitempty"`
}

// HandleListExitCatalogStatus returns the catalog result of every checked exit.
func (api *SimplifiedOverlayProviderAPI) HandleListExitCatalogStatus(w http.ResponseWriter, r *http.Request) {
	rows, err := repository.NewProviderCatalogSQL(api.getDB()).ListExitCatalogStatus(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to load catalog status", nil)
		return
	}
	items := make([]exitCatalogStatusItem, 0, len(rows))
	for _, s := range rows {
		it := exitCatalogStatusItem{ExitID: s.ExitID, ExitName: s.ExitName, InterfaceID: s.InterfaceID,
			AgentID: s.AgentID, Status: s.Status, Note: s.Note}
		if s.CheckedAt.Valid {
			t := s.CheckedAt.Time
			it.CheckedAt = &t
		}
		items = append(items, it)
	}
	writeCatalogJSON(w, map[string]interface{}{"exits": items, "total": len(items)})
}

type exitCatalogExcludeRequest struct {
	Excluded bool `json:"excluded"`
}

// HandleSetExitCatalogExcluded excludes one exit of a provider interface from
// the catalog check (an own server next to provider servers), or includes it
// again. Including triggers a check so the exit gets a fresh result.
//
//	PUT /api/v1/overlay/providers/interfaces/{id}/catalog/exits/{exitId}  {"excluded": true}
func (api *SimplifiedOverlayProviderAPI) HandleSetExitCatalogExcluded(w http.ResponseWriter, r *http.Request) {
	id, ok := catalogInterfaceID(r)
	exitID, err := strconv.Atoi(mux.Vars(r)["exitId"])
	if !ok || err != nil || exitID <= 0 {
		respondWithError(w, http.StatusBadRequest, "invalid interface or exit id", nil)
		return
	}
	var req exitCatalogExcludeRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}
	updated, err := repository.NewProviderCatalogSQL(api.getDB()).SetExitCatalogExcluded(r.Context(), id, exitID, req.Excluded)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to store exclusion", nil)
		return
	}
	if !updated {
		respondWithError(w, http.StatusNotFound, "exit not found on this overlay provider interface", nil)
		return
	}
	if api.gateway != nil {
		_ = api.gateway.LogSystemEvent(&SystemActivityEvent{
			EventType: "provider_catalog_exit_exclusion_changed", EventCategory: "configuration", Severity: "info", Success: true,
			TargetType: "wireguard_peer", TargetID: strconv.Itoa(exitID),
			Metadata: map[string]interface{}{"interface_id": id, "excluded": req.Excluded},
		})
	}
	if providerCatalog != nil && !req.Excluded {
		providerCatalog.Trigger()
	}
	writeCatalogJSON(w, map[string]interface{}{"exit_id": exitID, "interface_id": id, "excluded": req.Excluded})
}
