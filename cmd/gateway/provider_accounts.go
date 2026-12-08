package main

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/hoep/privycs/internal/gateway/providercatalog"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// Provider accounts: before each catalog run the worker reads, never changes,
// the devices of every registered provider account (providercatalog
// AccountReader). The catalog check then knows for each exit key which tunnel
// address the provider assigned to it and whether the key exists at all.

// Expiry warning thresholds in days (largest first).
var accountExpiryWarnDays = []int{30, 7}

// accountMinReadInterval: an account is read at most this often. Every read
// logs in at the provider, and Mullvad throttles (HTTP 429) frequent logins;
// several catalog runs in a row (adding accounts, saving settings) would
// otherwise all log in again. In between, the stored device list is used.
const accountMinReadInterval = 15 * time.Minute

// accountReadDue reports whether an account should be read now: never read,
// or the last read (successful or not) is older than accountMinReadInterval.
func accountReadDue(a repository.ProviderAccount, now time.Time) bool {
	return !a.LastSyncAt.Valid || now.Sub(a.LastSyncAt.Time) >= accountMinReadInterval
}

// accountInventory is the device list of all registered accounts.
type accountInventory struct {
	byKey map[string]repository.AccountDeviceRow // public key -> device
	// complete[provider]: every account of that provider was read in this run,
	// so a key missing from byKey is really in none of them.
	complete map[string]bool
}

func (inv *accountInventory) device(pub string) (repository.AccountDeviceRow, bool) {
	if inv == nil {
		return repository.AccountDeviceRow{}, false
	}
	d, ok := inv.byKey[pub]
	return d, ok
}

// readProviderAccount reads one account; a DI seam for tests.
var readProviderAccount = func(ctx context.Context, r providercatalog.AccountReader, number string) (providercatalog.AccountInfo, error) {
	return r.ReadAccount(ctx, number)
}

// syncProviderAccounts reads every registered account and returns the device
// inventory (nil when no account is registered).
func (w *ProviderCatalogWorker) syncProviderAccounts(ctx context.Context, repo *repository.ProviderCatalogSQL) *accountInventory {
	accounts, err := repo.ListProviderAccounts(ctx)
	if err != nil || len(accounts) == 0 {
		if err != nil {
			logger.Warning("[ProviderAccounts] listing accounts failed: %v", err)
		}
		return nil
	}
	complete := map[string]bool{}
	for _, a := range accounts {
		if _, seen := complete[a.Provider]; !seen {
			complete[a.Provider] = true
		}
		if !accountReadDue(a, time.Now()) {
			// Read recently: keep the stored devices; a stored error still
			// means the device list may be incomplete.
			if a.LastError != "" {
				complete[a.Provider] = false
			}
			continue
		}
		if !w.syncAccount(ctx, repo, a) {
			complete[a.Provider] = false
		}
	}
	devices, err := repo.ListAccountDevices(ctx)
	if err != nil {
		logger.Warning("[ProviderAccounts] listing devices failed: %v", err)
		return nil
	}
	inv := &accountInventory{byKey: map[string]repository.AccountDeviceRow{}, complete: complete}
	for _, d := range devices {
		inv.byKey[d.PublicKey] = d
	}
	return inv
}

// syncAccount reads one account and stores its devices. Returns success.
func (w *ProviderCatalogWorker) syncAccount(ctx context.Context, repo *repository.ProviderCatalogSQL, a repository.ProviderAccount) bool {
	fail := func(msg string) bool {
		logger.Warning("[ProviderAccounts] account %s (%s): %s", a.Label, a.Provider, msg)
		_ = repo.RecordAccountSyncError(ctx, a.ID, msg)
		return false
	}
	reader, ok := providercatalog.Get(a.Provider).(providercatalog.AccountReader)
	if !ok {
		return fail("provider has no account interface")
	}
	if w.g == nil || w.g.agentKeyManager == nil {
		return fail("no key manager")
	}
	number, err := w.g.agentKeyManager.decryptKey(a.EncAccountNumber)
	if err != nil {
		return fail("account number cannot be decrypted")
	}
	info, err := readProviderAccount(ctx, reader, number)
	if err != nil {
		return fail(err.Error())
	}
	rows := make([]repository.AccountDeviceRow, 0, len(info.Devices))
	for _, d := range info.Devices {
		row := repository.AccountDeviceRow{Name: d.Name, PublicKey: d.PublicKey, IPv4: d.IPv4, IPv6: d.IPv6}
		if !d.Created.IsZero() {
			row.Created.Time, row.Created.Valid = d.Created, true
		}
		rows = append(rows, row)
	}
	if err := repo.ReplaceAccountDevices(ctx, a.ID, info.Expiry, rows); err != nil {
		return fail("storing devices failed")
	}
	w.warnAccountExpiry(ctx, repo, a, info.Expiry)
	return true
}

// warnAccountExpiry notifies once per threshold before an account expires and
// re-arms when the account was renewed.
func (w *ProviderCatalogWorker) warnAccountExpiry(ctx context.Context, repo *repository.ProviderCatalogSQL, a repository.ProviderAccount, expiry time.Time) {
	if expiry.IsZero() {
		return
	}
	days := int(math.Floor(time.Until(expiry).Hours() / 24))
	threshold := 0
	for _, t := range accountExpiryWarnDays {
		if days <= t {
			threshold = t
		}
	}
	if threshold == 0 {
		if a.ExpiryWarnedDays != 0 {
			_ = repo.SetAccountExpiryWarned(ctx, a.ID, 0) // renewed: warn again next time
		}
		return
	}
	if a.ExpiryWarnedDays != 0 && a.ExpiryWarnedDays <= threshold {
		return // already warned at this or a closer threshold
	}
	msg := fmt.Sprintf("Provider account %s (%s) expires on %s (in %d days). Exits using its keys stop working then.",
		a.Label, a.Provider, expiry.Format("2006-01-02"), days)
	if w.g.notificationDispatcher != nil {
		w.g.notificationDispatcher.Dispatch(NotificationEvent{
			Type: "provider_account_expiring", Title: "Provider account expires soon", Message: msg,
			Severity: SeverityWarning, Category: "maintenance", Source: a.Label, SourceID: fmt.Sprint(a.ID),
		})
	}
	_ = w.g.LogSystemEvent(&SystemActivityEvent{
		EventType: "provider_account_expiring", EventCategory: "configuration", Severity: "warning",
		TargetType: "provider_account", TargetID: fmt.Sprint(a.ID), TargetName: a.Label, ErrorMessage: msg,
	})
	_ = repo.SetAccountExpiryWarned(ctx, a.ID, threshold)
}

// Account statuses (stored in wireguard_peers.catalog_status).
const (
	catalogStatusKeyUnregistered = "key_unregistered" // key is in none of the registered accounts
	catalogStatusAddressMismatch = "address_mismatch" // tunnel address is not the key's own
	catalogStatusAddressUpdated  = "address_updated"  // tunnel address corrected automatically
)

// accountCheck compares one deployed exit with the account inventory. It
// returns a status and note when the key is unknown or the tunnel address is
// not the key's own (correcting it when the interface allows); ok=false when
// there is nothing to report.
func (w *ProviderCatalogWorker) accountCheck(ctx context.Context, repo *repository.ProviderCatalogSQL,
	ci repository.CatalogInterface, e repository.CatalogExit, inv *accountInventory, reapplied *int) (string, string, bool) {
	if inv == nil || !e.Active || e.EncPrivateKey == "" {
		return "", "", false
	}
	pub, err := w.exitPublicKey(ci.AgentID, e)
	if err != nil {
		return "", "", false
	}
	dev, found := inv.device(pub)
	if !found {
		if inv.complete[ci.Catalog] {
			return catalogStatusKeyUnregistered, fmt.Sprintf("key %s is in none of the registered %s accounts", keyPrefix(pub), ci.Catalog), true
		}
		return "", "", false
	}
	want := providercatalog.DeviceAddress(providercatalog.AccountDevice{IPv4: dev.IPv4, IPv6: dev.IPv6})
	if want == "" || providercatalog.SameTunnelAddress(e.TunnelAddress, providercatalog.AccountDevice{IPv4: dev.IPv4}) {
		return "", "", false
	}
	note := fmt.Sprintf("tunnel address %s is not the one of key %s (%s, account %s): %s",
		orDashStr(e.TunnelAddress), keyPrefix(pub), dev.Name, dev.AccountLabel, want)
	if !ci.AutoFixAddress || *reapplied >= providerCatalogMaxReapply {
		return catalogStatusAddressMismatch, note, true
	}
	changed, err := repo.UpdateExitAddress(ctx, e.ID, e.TunnelAddress, want)
	if err != nil || !changed {
		return catalogStatusAddressMismatch, note, true
	}
	*reapplied++
	if err := reapplyExitConfig(w.g, ctx, e.ID, ci.ID); err != nil {
		logger.Warning("[ProviderAccounts] %s: address stored, re-apply failed: %v", e.Name, err)
	}
	_ = w.g.LogSystemEvent(&SystemActivityEvent{
		EventType: "provider_exit_address_updated", EventCategory: "configuration", Severity: "info", Success: true,
		TargetType: "wireguard_peer", TargetID: fmt.Sprint(e.ID), TargetName: e.Name,
		Metadata: map[string]interface{}{"agent_id": ci.AgentID, "old": e.TunnelAddress, "new": want, "key": keyPrefix(pub)},
	})
	return catalogStatusAddressUpdated, fmt.Sprintf("tunnel address corrected %s -> %s on %s",
		orDashStr(e.TunnelAddress), want, time.Now().Format("2006-01-02")), true
}

func orDashStr(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
