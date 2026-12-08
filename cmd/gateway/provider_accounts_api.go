package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/providercatalog"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// Provider accounts API (admin). The account number is write-only: it is
// encrypted on arrival and never returned, only its last four digits.
//
//	GET    /api/v1/overlay/providers/accounts            accounts with devices
//	POST   /api/v1/overlay/providers/accounts            {provider, label, account_number}
//	DELETE /api/v1/overlay/providers/accounts/{id}
//	POST   /api/v1/overlay/providers/accounts/{id}/sync  read the account now

var accountLabelRe = regexp.MustCompile(`^[A-Za-z0-9 ._-]{1,64}$`)

type providerAccountRequest struct {
	Provider      string `json:"provider"`
	Label         string `json:"label"`
	AccountNumber string `json:"account_number"`
}

// validate normalises the request; returns the reader of the provider.
func (r *providerAccountRequest) validate() (providercatalog.AccountReader, error) {
	r.Provider = strings.ToLower(strings.TrimSpace(r.Provider))
	r.Label = strings.TrimSpace(r.Label)
	r.AccountNumber = strings.Join(strings.Fields(r.AccountNumber), "")
	reader, ok := providercatalog.Get(r.Provider).(providercatalog.AccountReader)
	if !ok {
		return nil, errors.New("provider has no account interface")
	}
	if !accountLabelRe.MatchString(r.Label) {
		return nil, errors.New("label: 1-64 letters, digits, space, dot, dash, underscore")
	}
	if !reader.ValidAccountNumber(r.AccountNumber) {
		return nil, errors.New("invalid account number")
	}
	return reader, nil
}

type accountDeviceItem struct {
	Name        string     `json:"name"`
	PublicKey   string     `json:"public_key"`
	KeyPrefix   string     `json:"key_prefix"`
	IPv4        string     `json:"ipv4_address"`
	IPv6        string     `json:"ipv6_address"`
	Created     *time.Time `json:"created,omitempty"`
	ActiveExits int        `json:"active_exits"` // reachable exits on all agents (last catalog run)
}

type providerAccountItem struct {
	ID          int                 `json:"id"`
	Provider    string              `json:"provider"`
	Label       string              `json:"label"`
	AccountHint string              `json:"account_hint"`
	Expiry      *time.Time          `json:"expiry,omitempty"`
	LastSyncAt  *time.Time          `json:"last_sync_at,omitempty"`
	LastError   string              `json:"last_error"`
	MaxDevices  int                 `json:"max_devices"`
	Devices     []accountDeviceItem `json:"devices"`
}

func nullTime(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

// keyTotals returns the reachable exits per key prefix from the last run.
func keyTotals() map[string]int {
	out := map[string]int{}
	if providerCatalog == nil {
		return out
	}
	providerCatalog.mu.Lock()
	defer providerCatalog.mu.Unlock()
	for _, s := range providerCatalog.summary {
		for _, k := range s.KeyLoad {
			out[k.KeyPrefix] = k.TotalActive
		}
	}
	return out
}

// HandleListProviderAccounts returns all accounts with their devices.
func (api *SimplifiedOverlayProviderAPI) HandleListProviderAccounts(w http.ResponseWriter, r *http.Request) {
	repo := repository.NewProviderCatalogSQL(api.getDB())
	accounts, err := repo.ListProviderAccounts(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to load provider accounts", nil)
		return
	}
	devices, err := repo.ListAccountDevices(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to load provider account devices", nil)
		return
	}
	totals := keyTotals()
	byAccount := map[int][]accountDeviceItem{}
	for _, d := range devices {
		byAccount[d.AccountID] = append(byAccount[d.AccountID], accountDeviceItem{
			Name: d.Name, PublicKey: d.PublicKey, KeyPrefix: keyPrefix(d.PublicKey), IPv4: d.IPv4, IPv6: d.IPv6,
			Created: nullTime(d.Created), ActiveExits: totals[keyPrefix(d.PublicKey)],
		})
	}
	items := make([]providerAccountItem, 0, len(accounts))
	for _, a := range accounts {
		it := providerAccountItem{ID: a.ID, Provider: a.Provider, Label: a.Label, AccountHint: a.Hint,
			Expiry: nullTime(a.Expiry), LastSyncAt: nullTime(a.LastSyncAt), LastError: a.LastError,
			Devices: byAccount[a.ID]}
		if it.Devices == nil {
			it.Devices = []accountDeviceItem{}
		}
		if reader, ok := providercatalog.Get(a.Provider).(providercatalog.AccountReader); ok {
			it.MaxDevices = reader.MaxDevicesPerAccount()
		}
		items = append(items, it)
	}
	providers := []string{}
	for _, n := range providercatalog.Names() {
		if _, ok := providercatalog.Get(n).(providercatalog.AccountReader); ok {
			providers = append(providers, n)
		}
	}
	writeCatalogJSON(w, map[string]interface{}{"accounts": items, "providers": providers})
}

// HandleCreateProviderAccount registers an account and reads it soon.
func (api *SimplifiedOverlayProviderAPI) HandleCreateProviderAccount(w http.ResponseWriter, r *http.Request) {
	var req providerAccountRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}
	if _, err := req.validate(); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if api.gateway == nil || api.gateway.agentKeyManager == nil {
		respondWithError(w, http.StatusServiceUnavailable, "encryption not available", nil)
		return
	}
	enc, err := api.gateway.agentKeyManager.EncryptKey(req.AccountNumber)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to encrypt account number", nil)
		return
	}
	hint := req.AccountNumber[len(req.AccountNumber)-4:]
	id, err := repository.NewProviderCatalogSQL(api.getDB()).CreateProviderAccount(r.Context(), req.Provider, req.Label, enc, hint)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			respondWithError(w, http.StatusConflict, "an account with this label already exists", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "failed to store provider account", nil)
		return
	}
	_ = api.gateway.LogSystemEvent(&SystemActivityEvent{
		EventType: "provider_account_added", EventCategory: "configuration", Severity: "info", Success: true,
		TargetType: "provider_account", TargetID: strconv.Itoa(id), TargetName: req.Label,
		Metadata: map[string]interface{}{"provider": req.Provider, "account_hint": hint},
	})
	if providerCatalog != nil {
		providerCatalog.Trigger()
	}
	w.WriteHeader(http.StatusCreated)
	writeCatalogJSON(w, map[string]interface{}{"id": id, "provider": req.Provider, "label": req.Label, "account_hint": hint})
}

func providerAccountID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	return id, err == nil && id > 0
}

// HandleDeleteProviderAccount removes an account and its device list.
func (api *SimplifiedOverlayProviderAPI) HandleDeleteProviderAccount(w http.ResponseWriter, r *http.Request) {
	id, ok := providerAccountID(r)
	if !ok {
		respondWithError(w, http.StatusBadRequest, "invalid account id", nil)
		return
	}
	deleted, err := repository.NewProviderCatalogSQL(api.getDB()).DeleteProviderAccount(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to delete provider account", nil)
		return
	}
	if !deleted {
		respondWithError(w, http.StatusNotFound, "provider account not found", nil)
		return
	}
	if api.gateway != nil {
		_ = api.gateway.LogSystemEvent(&SystemActivityEvent{
			EventType: "provider_account_removed", EventCategory: "configuration", Severity: "info", Success: true,
			TargetType: "provider_account", TargetID: strconv.Itoa(id),
		})
	}
	writeCatalogJSON(w, map[string]interface{}{"id": id, "deleted": true})
}

// HandleSyncProviderAccount reads this account at the next run, which starts
// now (the per-account minimum read interval is lifted for it).
func (api *SimplifiedOverlayProviderAPI) HandleSyncProviderAccount(w http.ResponseWriter, r *http.Request) {
	id, ok := providerAccountID(r)
	if !ok {
		respondWithError(w, http.StatusBadRequest, "invalid account id", nil)
		return
	}
	found, err := repository.NewProviderCatalogSQL(api.getDB()).MarkAccountDue(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to schedule the read", nil)
		return
	}
	if !found {
		respondWithError(w, http.StatusNotFound, "provider account not found", nil)
		return
	}
	if providerCatalog != nil {
		providerCatalog.Trigger()
	}
	w.WriteHeader(http.StatusAccepted)
	writeCatalogJSON(w, map[string]interface{}{"id": id, "scheduled": true})
}
