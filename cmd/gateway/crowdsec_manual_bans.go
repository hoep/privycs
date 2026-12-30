package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Manual bans: what may be banned, how a ban is applied to one site, and how a
// site that was offline catches up.

// parseBanTarget reads an address or a network. A network is returned with its
// network address, whatever host address it was written with.
func parseBanTarget(input string) (*net.IPNet, error) {
	input = strings.TrimSpace(input)
	if strings.Contains(input, "/") {
		_, network, err := net.ParseCIDR(input)
		if err != nil {
			return nil, fmt.Errorf("invalid network %q", input)
		}
		return network, nil
	}
	ip := net.ParseIP(input)
	if ip == nil {
		return nil, fmt.Errorf("invalid IP address %q", input)
	}
	if v4 := ip.To4(); v4 != nil {
		return &net.IPNet{IP: v4, Mask: net.CIDRMask(32, 32)}, nil
	}
	return &net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)}, nil
}

// isSingleAddress reports whether the network is one address (/32 or /128).
func isSingleAddress(n *net.IPNet) bool {
	ones, bits := n.Mask.Size()
	return ones == bits
}

// banTargetText writes an address without its prefix and a network with it, the
// form cscli and the console use.
func banTargetText(n *net.IPNet) string {
	if isSingleAddress(n) {
		return n.IP.String()
	}
	return n.String()
}

func networksOverlap(a, b *net.IPNet) bool {
	return a.Contains(b.IP) || b.Contains(a.IP)
}

// networkCovers reports whether every address of inner is in outer.
func networkCovers(outer, inner *net.IPNet) bool {
	outerOnes, outerBits := outer.Mask.Size()
	innerOnes, innerBits := inner.Mask.Size()
	return outerBits == innerBits && outerOnes <= innerOnes && outer.Contains(inner.IP)
}

// decisionNetwork returns what a stored decision bans.
func decisionNetwork(d *CrowdSecDecision) *net.IPNet {
	if d.CIDRRange != nil && *d.CIDRRange != "" {
		if n, err := parseBanTarget(*d.CIDRRange); err == nil {
			return n
		}
	}
	n, err := parseBanTarget(d.IPAddress.String())
	if err != nil {
		return &net.IPNet{IP: d.IPAddress, Mask: net.CIDRMask(128, 128)}
	}
	return n
}

// Shortest prefixes a ban may have. One typo in a prefix must not lock out
// everybody on every site.
const (
	minBanPrefixV4 = 8
	minBanPrefixV6 = 16
)

// banRefusal says why an address must not be banned; nil means it may.
// requester is the address the admin is connected from, "" when nobody asks.
func (g *Gateway) banRefusal(ctx context.Context, target *net.IPNet, requester string) (string, error) {
	ones, bits := target.Mask.Size()
	minPrefix := minBanPrefixV4
	if bits == 128 {
		minPrefix = minBanPrefixV6
	}
	if ones < minPrefix {
		return fmt.Sprintf("%s covers too many addresses. The largest network that can be banned is a /%d.", target, minPrefix), nil
	}
	if target.IP.IsLoopback() || target.IP.IsUnspecified() || target.IP.IsMulticast() || target.IP.IsLinkLocalUnicast() {
		return fmt.Sprintf("%s is not an address of a remote host.", banTargetText(target)), nil
	}
	if ip := net.ParseIP(requester); ip != nil && !ip.IsLoopback() && target.Contains(ip) {
		return fmt.Sprintf("%s includes %s, the address you are connected from. The ban would lock you out.", banTargetText(target), ip), nil
	}

	db := g.dbManager.GetDB()
	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(NULLIF(a.agent_hostname, ''), a.agent_id), v.address
		FROM agent_configurations a
		CROSS JOIN LATERAL (VALUES (a.public_ipv4::text), (a.public_ipv6::text)) AS v(address)
		WHERE COALESCE(v.address, '') <> ''`)
	if err != nil {
		return "", fmt.Errorf("failed to read site addresses: %w", err)
	}
	refusal, err := firstProtected(rows, target, func(name, address, _ string) string {
		return fmt.Sprintf("%s includes %s, the address of the site %s.", banTargetText(target), address, name)
	})
	if err != nil || refusal != "" {
		return refusal, err
	}

	rows, err = db.QueryContext(ctx, `
		SELECT COALESCE(NULLIF(a.agent_hostname, ''), w.agent_id), w.cidr_notation, COALESCE(w.reason, '')
		FROM crowdsec_whitelist w
		LEFT JOIN agent_configurations a ON a.agent_id = w.agent_id
		WHERE w.is_active
		ORDER BY w.id`)
	if err != nil {
		return "", fmt.Errorf("failed to read the whitelist: %w", err)
	}
	return firstProtected(rows, target, func(name, address, reason string) string {
		if reason != "" {
			reason = " (" + reason + ")"
		}
		return fmt.Sprintf("%s overlaps with %s, which is on the whitelist of the site %s%s. Remove that entry first.",
			banTargetText(target), address, name, reason)
	})
}

// firstProtected returns the message for the first row whose address overlaps
// with target. Rows are (site, address[, reason]).
func firstProtected(rows *sql.Rows, target *net.IPNet, message func(name, address, reason string) string) (string, error) {
	defer func() { _ = rows.Close() }()
	columns, err := rows.Columns()
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var name, address, reason string
		dest := []interface{}{&name, &address, &reason}
		if err := rows.Scan(dest[:len(columns)]...); err != nil {
			return "", fmt.Errorf("failed to read a protected address: %w", err)
		}
		if n, err := parseBanTarget(address); err == nil && networksOverlap(target, n) {
			return message(name, address, reason), nil
		}
	}
	return "", rows.Err()
}

// banExpiryTolerance: a renewed ban that ends less than this later than the
// active one is not worth a command to the site.
const banExpiryTolerance = time.Minute

// banCoveredBy reports whether the active decision already bans target for at
// least as long as expiresAt (nil = for good).
func banCoveredBy(existing *CrowdSecDecision, target *net.IPNet, expiresAt *time.Time) bool {
	if !networkCovers(decisionNetwork(existing), target) {
		return false
	}
	if existing.ExpiresAt == nil || time.Until(*existing.ExpiresAt) > permanentBanFrom {
		return true
	}
	return expiresAt != nil && !existing.ExpiresAt.Add(banExpiryTolerance).Before(*expiresAt)
}

// applyManualBan bans target on one site and records it. The site confirms
// first, the row is written second, so a row never claims a ban the site does
// not have. It returns the decision that was there already when that one lasts
// at least as long; otherwise the new ban takes its place.
func (g *Gateway) applyManualBan(ctx context.Context, agentID string, target *net.IPNet, req CrowdSecDecisionRequest, username string, banConfig *banDurationConfig) (decision, existing *CrowdSecDecision, err error) {
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	req.IPAddress = banTargetText(target)

	existing, err = repo.GetDecisionByIP(ctx, agentID, target.IP)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to check existing bans: %w", err)
	}
	var expiresAt *time.Time
	if banConfig != nil {
		expiresAt = banConfig.expiresAt
	}
	if existing != nil {
		if banCoveredBy(existing, target, expiresAt) {
			return nil, existing, nil
		}
		// A ban of the same address needs no removal: the site enforces the
		// longer one. One of a different size shares the row with the new one
		// and would stay on the site without a row.
		if old := decisionNetwork(existing); old.String() != target.String() {
			if err := sendUnblockCommandToAgent(g, agentID, banTargetText(old)); err != nil {
				return nil, nil, fmt.Errorf("the ban of %s could not be replaced: %w", old, err)
			}
		}
	}

	if err := sendBlockCommandToAgent(g, agentID, req); err != nil {
		return nil, nil, err
	}

	decision = createDecision(agentID, target.IP, req, username, banConfig)
	if err := storeDecision(ctx, g, agentID, decision); err != nil {
		// The rule IS on the host now. Take it back, so that the site and the
		// database agree again.
		logger.Error("Ban for %s applied on agent %s but NOT stored: %v - rolling back on the agent", target, agentID, err)
		if rollbackErr := sendUnblockCommandToAgent(g, agentID, req.IPAddress); rollbackErr != nil {
			logger.Error("Rollback of the unrecorded ban for %s on agent %s FAILED: %v - the host still blocks it with no decision row", target, agentID, rollbackErr)
			return nil, nil, fmt.Errorf("the ban was applied but could not be recorded, and removing it failed too: %w", err)
		}
		return nil, nil, fmt.Errorf("the ban was applied but could not be recorded, so it was removed again: %w", err)
	}
	return decision, nil, nil
}

// vanishedAfter is how long a site has to report a ban as missing before it is
// believed. A list that was read before the ban was made does not have it. A
// site sends its list every 10 minutes, so the second one without it decides.
const vanishedAfter = 8 * time.Minute

// banTracker remembers per site and address since when something is the case.
type banTracker struct {
	mu    sync.Mutex
	since map[string]time.Time
}

// overdue notes key at now and reports whether it was first noted at least
// after ago.
func (t *banTracker) overdue(key string, now time.Time, after time.Duration) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.since == nil {
		t.since = make(map[string]time.Time)
	}
	first, ok := t.since[key]
	if !ok {
		t.since[key] = now
		return false
	}
	return now.Sub(first) >= after
}

// keepOnly forgets the keys with prefix that are not in keep.
func (t *banTracker) keepOnly(prefix string, keep map[string]bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for key := range t.since {
		if strings.HasPrefix(key, prefix) && !keep[key] {
			delete(t.since, key)
		}
	}
}

var (
	vanishedDecisions banTracker
	missingManualBans banTracker
	manualBanRetries  sync.Map // site|network -> time.Time of the last attempt
	manualBanCatchUps sync.Map // site -> struct{}, one run at a time
)

// deactivateVanishedDecisions ends Suricata and CLI bans the site has not had
// for a while. reported are the addresses of the current full sync.
func (g *Gateway) deactivateVanishedDecisions(agentID string, reported map[string]bool) {
	if len(reported) == 0 {
		return // more likely an unreadable list than a site without any ban
	}
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	missing, err := repo.ListUnreportedDecisionIPs(context.Background(), agentID, reported)
	if err != nil {
		logger.Error("Failed to compare the bans of agent %s: %v", agentID, err)
		return
	}
	now := time.Now()
	keep := make(map[string]bool, len(missing))
	var gone []string
	for _, ip := range missing {
		key := agentID + "|" + ip
		keep[key] = true
		if vanishedDecisions.overdue(key, now, vanishedAfter) {
			gone = append(gone, ip)
		}
	}
	vanishedDecisions.keepOnly(agentID+"|", keep)
	if len(gone) == 0 {
		return
	}
	n, err := repo.DeactivateDecisions(context.Background(), agentID, gone)
	if err != nil {
		logger.Error("Failed to end %d bans agent %s no longer has: %v", len(gone), agentID, err)
		return
	}
	logger.Info("Ended %d bans agent %s no longer has", n, agentID)
}

const (
	// manualBanCatchUpWindow: how old a ban or unban may be for a site that
	// was offline to still catch up with it.
	manualBanCatchUpWindow = 30 * 24 * time.Hour
	// manualBanRetryAfter: pause between two attempts for the same ban.
	manualBanRetryAfter = 30 * time.Minute
)

// manualBanEvent is the last thing an admin decided about a network.
type manualBanEvent struct {
	target    *net.IPNet
	banned    bool
	at        time.Time
	expiresAt *time.Time
	row       ManualBanRow
}

// latestManualBanEvents reduces the rows of all sites to the newest decision
// per network. A row that ended by its duration is not a decision.
func latestManualBanEvents(rows []ManualBanRow) map[string]manualBanEvent {
	events := make(map[string]manualBanEvent)
	for _, row := range rows {
		target, err := parseBanTarget(row.Target)
		if err != nil {
			continue
		}
		e := manualBanEvent{target: target, banned: row.Active, at: row.CreatedAt, expiresAt: row.ExpiresAt, row: row}
		if !row.Active {
			if row.DeletedAt == nil {
				continue
			}
			e.at = *row.DeletedAt
		}
		key := target.String()
		if current, ok := events[key]; !ok || e.at.After(current.at) {
			events[key] = e
		}
	}
	return events
}

// catchUpManualBans applies what an admin banned or unbanned while the site
// could not be reached. reported are the addresses the site bans now.
func (g *Gateway) catchUpManualBans(agentID string, reported map[string]bool) {
	if _, running := manualBanCatchUps.LoadOrStore(agentID, struct{}{}); running {
		return
	}
	defer manualBanCatchUps.Delete(agentID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	repo := NewCrowdSecRepository(g.dbManager.GetDB)
	rows, err := repo.ListManualBans(ctx, time.Now().Add(-manualBanCatchUpWindow))
	if err != nil {
		logger.Error("[BAN-SYNC] Failed to read manual bans for agent %s: %v", agentID, err)
		return
	}
	own := make(map[string]ManualBanRow)
	for _, row := range rows {
		if row.AgentID != agentID || !row.Active {
			continue
		}
		if target, err := parseBanTarget(row.Target); err == nil {
			own[target.String()] = row
		}
	}

	now := time.Now()
	keep := make(map[string]bool)
	for key, event := range latestManualBanEvents(rows) {
		mine, have := own[key]
		tracked := agentID + "|" + key
		switch {
		case event.banned && have && reported[event.target.IP.String()]:
			continue
		case event.banned && have:
			// Recorded, but the site does not have it.
			keep[tracked] = true
			if len(reported) == 0 || !missingManualBans.overdue(tracked, now, vanishedAfter) {
				continue
			}
		case !event.banned && (!have || !mine.CreatedAt.Before(event.at)):
			continue
		}
		if last, ok := manualBanRetries.Load(tracked); ok && now.Sub(last.(time.Time)) < manualBanRetryAfter {
			continue
		}
		manualBanRetries.Store(tracked, now)
		if event.banned {
			g.catchUpManualBan(ctx, repo, agentID, event, have)
		} else {
			g.catchUpManualUnban(ctx, repo, agentID, event)
		}
	}
	missingManualBans.keepOnly(agentID+"|", keep)
}

func (g *Gateway) catchUpManualBan(ctx context.Context, repo *CrowdSecRepository, agentID string, event manualBanEvent, recorded bool) {
	refusal, err := g.banRefusal(ctx, event.target, "")
	if err != nil || refusal != "" {
		logger.Warning("[BAN-SYNC] %s is not banned on agent %s: %s (%v)", event.target, agentID, refusal, err)
		return
	}
	duration, banConfig := remainingBan(event.expiresAt)
	req := CrowdSecDecisionRequest{IPAddress: banTargetText(event.target), DecisionType: event.row.DecisionType, Duration: &duration, Reason: event.row.Reason}
	if recorded {
		// The row is right, only the site lost the ban.
		err = sendBlockCommandToAgent(g, agentID, req)
	} else {
		var decision *CrowdSecDecision
		decision, _, err = g.applyManualBan(ctx, agentID, event.target, req, event.row.CreatedBy, banConfig)
		if decision != nil {
			broadcastDecisionUpdates(g, decision)
		}
	}
	if err != nil {
		logger.Warning("[BAN-SYNC] Manual ban of %s could not be made up for on agent %s: %v", event.target, agentID, err)
		return
	}
	logger.Info("[BAN-SYNC] Manual ban of %s made up for on agent %s", event.target, agentID)
}

func (g *Gateway) catchUpManualUnban(ctx context.Context, repo *CrowdSecRepository, agentID string, event manualBanEvent) {
	if err := sendUnblockCommandToAgent(g, agentID, banTargetText(event.target)); err != nil {
		logger.Warning("[BAN-SYNC] Unban of %s could not be made up for on agent %s: %v", event.target, agentID, err)
		return
	}
	if err := repo.DeleteDecision(ctx, agentID, event.target.IP); err != nil {
		logger.Error("[BAN-SYNC] %s was unbanned on agent %s but its record could not be removed: %v", event.target, agentID, err)
		return
	}
	g.broadcastActiveBansCount()
	logger.Info("[BAN-SYNC] Unban of %s made up for on agent %s", event.target, agentID)
}

// permanentBanFrom: a site stores a permanent ban as one of 100 years.
const permanentBanFrom = 50 * 365 * 24 * time.Hour

// remainingBan returns the duration and the stored form of a ban that ends at
// expiresAt.
func remainingBan(expiresAt *time.Time) (string, *banDurationConfig) {
	if expiresAt == nil || time.Until(*expiresAt) > permanentBanFrom {
		return "0", &banDurationConfig{}
	}
	left := time.Until(*expiresAt).Round(time.Second)
	return left.String(), &banDurationConfig{duration: &left, expiresAt: expiresAt}
}

// coveringBan returns the network of an active ban of the site that includes
// the address without being a ban of the address itself, "" if there is none.
func (g *Gateway) coveringBan(r *http.Request, agentID string, ip net.IP) (string, error) {
	rows, err := g.dbManager.GetDB().QueryContext(r.Context(), `
		SELECT cidr_range FROM crowdsec_decisions
		WHERE agent_id = $1 AND is_active AND cidr_range IS NOT NULL
		  AND (expires_at IS NULL OR expires_at > NOW())`, agentID)
	if err != nil {
		return "", err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return "", err
		}
		if n, err := parseBanTarget(text); err == nil && !isSingleAddress(n) && n.Contains(ip) {
			return n.String(), nil
		}
	}
	return "", rows.Err()
}
