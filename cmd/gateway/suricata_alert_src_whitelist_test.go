package main

// Tests for suricata_alert_src_whitelist.go -- the per-agent source-IP
// suppression cache that silences Suricata alerts whose SrcIP is on the
// CrowdSec whitelist.
//
// The pure cache (get/set/TTL) and the IP-containment logic are exercised
// directly. loadAgentWhitelistNets is driven through sqlmock against the
// real WhitelistRepository query so the CIDR-normalisation branches
// (bare-IP -> /32 or /128, malformed entries skipped) are covered.

import (
	"database/sql"
	"net"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// whitelistColumns mirrors the SELECT column list of GetActiveEntries.
var srcWlColumns = []string{
	"id", "agent_id", "ip_address", "cidr_notation", "whitelist_type",
	"reason", "created_by", "created_at", "updated_at", "is_active",
	"source", "sync_status",
}

func mustParseCIDR(t *testing.T, s string) *net.IPNet {
	t.Helper()
	_, n, err := net.ParseCIDR(s)
	require.NoError(t, err)
	return n
}

// ============================================================================
// srcWhitelistCache get/set + TTL
// ============================================================================

func TestSrcWhitelistCache_SetThenGet(t *testing.T) {
	c := &srcWhitelistCache{perAgent: make(map[string]*srcWhitelistEntry)}
	nets := []*net.IPNet{mustParseCIDR(t, "10.0.0.0/24")}
	c.set("agent-1", nets)

	got, ok := c.get("agent-1")
	assert.True(t, ok, "entry must be present immediately after set")
	assert.Len(t, got, 1)
}

func TestSrcWhitelistCache_MissForUnknownAgent(t *testing.T) {
	c := &srcWhitelistCache{perAgent: make(map[string]*srcWhitelistEntry)}
	got, ok := c.get("nope")
	assert.False(t, ok)
	assert.Nil(t, got)
}

// CONTRACT PIN: an expired entry must report a miss so the hot path
// reloads from the DB rather than serving stale whitelist data.
func TestSrcWhitelistCache_ExpiredEntryReportsMiss(t *testing.T) {
	c := &srcWhitelistCache{perAgent: make(map[string]*srcWhitelistEntry)}
	c.perAgent["agent-1"] = &srcWhitelistEntry{
		nets:    []*net.IPNet{mustParseCIDR(t, "10.0.0.0/24")},
		expires: time.Now().Add(-time.Second), // already expired
	}
	_, ok := c.get("agent-1")
	assert.False(t, ok, "expired entry must be treated as a miss")
}

// ============================================================================
// isSuricataSrcWhitelisted -- containment + nil-IP guard
// ============================================================================

// CONTRACT PIN: a non-parsable SrcIP returns false WITHOUT touching the
// DB/cache (fail-open on garbage input -> do not suppress).
func TestIsSuricataSrcWhitelisted_InvalidIPReturnsFalse(t *testing.T) {
	g := &Gateway{}
	assert.False(t, g.isSuricataSrcWhitelisted("agent-x", "not-an-ip"))
}

func TestIsSuricataSrcWhitelisted_CacheHitMatchAndNoMatch(t *testing.T) {
	// Pre-populate the package cache so no DB is consulted.
	suricataSrcWhitelistCache.set("agent-cache-test", []*net.IPNet{
		mustParseCIDR(t, "192.168.5.0/24"),
	})
	defer delete(suricataSrcWhitelistCache.perAgent, "agent-cache-test")

	g := &Gateway{}
	assert.True(t, g.isSuricataSrcWhitelisted("agent-cache-test", "192.168.5.42"), "IP inside whitelisted subnet must match")
	assert.False(t, g.isSuricataSrcWhitelisted("agent-cache-test", "10.9.9.9"), "IP outside whitelisted subnet must not match")
}

// ============================================================================
// loadAgentWhitelistNets -- DB-backed CIDR normalisation
// ============================================================================

func loadNetsGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
	}, mock
}

// CONTRACT PIN: bare IPv4 -> /32, bare IPv6 -> /128, already-CIDR kept,
// and a malformed entry is silently skipped (parse failure must not
// abort the whole load).
func TestLoadAgentWhitelistNets_NormalisesAndSkips(t *testing.T) {
	g, mock := loadNetsGateway(t)
	now := time.Now()
	rows := sqlmock.NewRows(srcWlColumns).
		AddRow(1, "agent-1", "10.0.0.5", "10.0.0.5", "ip", nil, nil, now, nil, true, nil, nil).               // bare v4 -> /32
		AddRow(2, "agent-1", "2001:db8::1", "2001:db8::1", "ip", nil, nil, now, nil, true, nil, nil).         // bare v6 -> /128
		AddRow(3, "agent-1", "172.16.0.0/16", "172.16.0.0/16", "subnet", nil, nil, now, nil, true, nil, nil). // CIDR kept
		AddRow(4, "agent-1", "garbage", "garbage", "ip", nil, nil, now, nil, true, nil, nil)                  // skipped
	mock.ExpectQuery(`FROM crowdsec_whitelist\s+WHERE agent_id = \$1 AND is_active = true`).
		WithArgs("agent-1").
		WillReturnRows(rows)

	nets := g.loadAgentWhitelistNets("agent-1")
	require.Len(t, nets, 3, "the malformed 'garbage' entry must be dropped")

	// Verify normalisation produced usable masks.
	assert.True(t, nets[0].Contains(net.ParseIP("10.0.0.5")))
	assert.True(t, nets[1].Contains(net.ParseIP("2001:db8::1")))
	assert.True(t, nets[2].Contains(net.ParseIP("172.16.200.9")))
	assert.NoError(t, mock.ExpectationsWereMet())
}

// CONTRACT PIN: a DB error is fail-open -> returns a non-nil EMPTY slice
// (never nil) so callers do not suppress alerts on a transient DB fault.
func TestLoadAgentWhitelistNets_DBErrorFailsOpen(t *testing.T) {
	g, mock := loadNetsGateway(t)
	mock.ExpectQuery(`FROM crowdsec_whitelist`).
		WithArgs("agent-err").
		WillReturnError(sql.ErrConnDone)

	nets := g.loadAgentWhitelistNets("agent-err")
	assert.NotNil(t, nets, "must return non-nil slice on error (fail-open)")
	assert.Empty(t, nets)
}
