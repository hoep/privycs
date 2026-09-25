package main

// Tests for 3 small "tail" repos with 2 funcs each at 0%%:
//   network_access_repository.go:    ListAllNetworkAccess, ListNetworks
//   security_metrics_repository.go:  GetBanStatistics, GetBanReleaseStatistics
//   site_gateway_latency_repository: GetServerHealthRanking, GetAllAgentsHealthRanking
// Bundled in one file because each is small and reuses a similar pattern.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// NetworkAccessRepository.ListAllNetworkAccess
// ============================================================================

var listAllNetworkAccessCols = []string{
	"id", "user_id", "network_id", "access_type",
	"allowed_protocols", "allowed_ports", "denied_ports",
	"is_active", "priority", "starts_at", "expires_at",
	"created_at", "updated_at", "created_by", "updated_by",
	"user_email", "network_name", "network_cidr",
}

func TestNetworkAccessRepo_ListAllNetworkAccess_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewNetworkAccessRepository(db)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM user_network_access una\s+LEFT JOIN users.*LEFT JOIN networks.*WHERE una\.is_active = TRUE`).
		WillReturnRows(sqlmock.NewRows(listAllNetworkAccessCols).
			AddRow("g1", "u1", "n1", "full",
				"{tcp,udp}", "{22,80}", "{}",
				true, 100, nil, nil,
				now, now, nil, nil,
				"alice@example.com", "prod", "10.0.0.0/24"))
	got, err := r.ListAllNetworkAccess(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
	if got[0].UserEmail != "alice@example.com" || len(got[0].AllowedProtocols) != 2 {
		t.Errorf("got = %+v", got[0])
	}
}

func TestNetworkAccessRepo_ListAllNetworkAccess_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewNetworkAccessRepository(db)
	mock.ExpectQuery(`FROM user_network_access`).WillReturnError(errors.New("boom"))
	if _, err := r.ListAllNetworkAccess(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestNetworkAccessRepo_ListAllNetworkAccess_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewNetworkAccessRepository(db)
	mock.ExpectQuery(`FROM user_network_access`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("g1"))
	if _, err := r.ListAllNetworkAccess(context.Background()); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// NetworkAccessRepository.ListNetworks
// ============================================================================

var listNetworksCols = []string{
	"id", "network_name", "network_cidr", "network_type",
	"location", "description", "tags", "is_active",
	"created_at", "updated_at", "vlan_id",
}

func TestNetworkAccessRepo_ListNetworks_HappyAllFieldsPopulated(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewNetworkAccessRepository(db)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM networks\s+WHERE is_active = true\s+ORDER BY network_name`).
		WillReturnRows(sqlmock.NewRows(listNetworksCols).AddRow(
			"n1", "prod", "10.0.0.0/24", "private",
			"berlin", "Production network", "{prod,backup}", true,
			now, now, int64(100),
		))
	got, err := r.ListNetworks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
	n := got[0]
	// All 3 alias keys plus 'name'/'cidr'/'type' for frontend compat.
	if n["network_name"] != "prod" || n["name"] != "prod" {
		t.Errorf("name/network_name mismatch: %+v", n)
	}
	if n["location"] != "berlin" || n["description"] != "Production network" {
		t.Errorf("optional fields not unwrapped: %+v", n)
	}
	if n["vlan_id"] != 100 {
		t.Errorf("vlan_id not unwrapped: %v", n["vlan_id"])
	}
	if tags, ok := n["tags"].([]string); !ok || len(tags) != 2 {
		t.Errorf("tags = %v", n["tags"])
	}
}

func TestNetworkAccessRepo_ListNetworks_HappyAllNullsOmitted(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewNetworkAccessRepository(db)
	now := time.Now()
	mock.ExpectQuery(`FROM networks`).
		WillReturnRows(sqlmock.NewRows(listNetworksCols).AddRow(
			"n1", "prod", "10.0.0.0/24", "private",
			nil, nil, "{}", true,
			now, now, nil, // NULL optional fields + empty tags
		))
	got, err := r.ListNetworks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// Optional fields should be ABSENT from the map (not present as nil values).
	if _, exists := got[0]["location"]; exists {
		t.Errorf("location key should be omitted when NULL")
	}
	if _, exists := got[0]["vlan_id"]; exists {
		t.Errorf("vlan_id key should be omitted when NULL")
	}
}

func TestNetworkAccessRepo_ListNetworks_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewNetworkAccessRepository(db)
	mock.ExpectQuery(`FROM networks`).WillReturnError(errors.New("boom"))
	if _, err := r.ListNetworks(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestNetworkAccessRepo_ListNetworks_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewNetworkAccessRepository(db)
	mock.ExpectQuery(`FROM networks`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("n1"))
	if _, err := r.ListNetworks(context.Background()); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// SecurityMetricsRepository.GetBanStatistics -- 2 sequential queries
// (crowdsec_decisions + suricata_auto_bans) merged into one []BanStatistic
// ============================================================================

func newSecurityMetricsRepoForTest(t *testing.T) (*SecurityMetricsRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewSecurityMetricsRepository(func() *sql.DB { return db }), mock
}

func TestSecurityMetricsRepo_GetBanStatistics_HappyMergesBothSources(t *testing.T) {
	t.Parallel()
	r, mock := newSecurityMetricsRepoForTest(t)
	now := time.Now().Truncate(time.Hour)
	from := now.Add(-24 * time.Hour)
	to := now
	// Step 1: CrowdSec query
	mock.ExpectQuery(`FROM crowdsec_decisions.*AND origin != 'suricata'`).
		WithArgs("1 hour", "agent-1", from, to).
		WillReturnRows(sqlmock.NewRows([]string{"time_bucket", "ban_count"}).
			AddRow(now.Add(-2*time.Hour), 10).
			AddRow(now.Add(-1*time.Hour), 5))
	// Step 2: Suricata query
	mock.ExpectQuery(`FROM suricata_auto_bans`).
		WithArgs("1 hour", "agent-1", from, to).
		WillReturnRows(sqlmock.NewRows([]string{"time_bucket", "ban_count"}).
			AddRow(now.Add(-1*time.Hour), 3))
	stats, err := r.GetBanStatistics(context.Background(), "agent-1", from, to, "1 hour")
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 3 {
		t.Fatalf("len = %d want 3", len(stats))
	}
	// Sources mixed: 2 crowdsec + 1 suricata, source field correctly tagged.
	crowdsecCount := 0
	suricataCount := 0
	for _, s := range stats {
		if s.Source == "crowdsec" {
			crowdsecCount++
		} else if s.Source == "suricata" {
			suricataCount++
		}
	}
	if crowdsecCount != 2 || suricataCount != 1 {
		t.Errorf("source split wrong: crowdsec=%d suricata=%d", crowdsecCount, suricataCount)
	}
}

func TestSecurityMetricsRepo_GetBanStatistics_CrowdSecError(t *testing.T) {
	t.Parallel()
	r, mock := newSecurityMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_decisions`).WillReturnError(errors.New("crowdsec boom"))
	from := time.Now().Add(-time.Hour)
	to := time.Now()
	if _, err := r.GetBanStatistics(context.Background(), "agent-1", from, to, "5 minutes"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSecurityMetricsRepo_GetBanStatistics_SuricataError(t *testing.T) {
	t.Parallel()
	r, mock := newSecurityMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_decisions`).
		WillReturnRows(sqlmock.NewRows([]string{"time_bucket", "ban_count"}))
	mock.ExpectQuery(`FROM suricata_auto_bans`).WillReturnError(errors.New("suricata boom"))
	from := time.Now().Add(-time.Hour)
	if _, err := r.GetBanStatistics(context.Background(), "agent-1", from, time.Now(), "5 minutes"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSecurityMetricsRepo_GetBanStatistics_CrowdSecScanError(t *testing.T) {
	t.Parallel()
	r, mock := newSecurityMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_decisions`).
		WillReturnRows(sqlmock.NewRows([]string{"time_bucket"}).AddRow(time.Now()))
	from := time.Now().Add(-time.Hour)
	if _, err := r.GetBanStatistics(context.Background(), "agent-1", from, time.Now(), "5 minutes"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// SecurityMetricsRepository.GetBanReleaseStatistics
// ============================================================================

func TestSecurityMetricsRepo_GetBanReleaseStatistics_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSecurityMetricsRepoForTest(t)
	now := time.Now().Truncate(time.Hour)
	from := now
	to := now.Add(24 * time.Hour)
	mock.ExpectQuery(`FROM crowdsec_decisions.*AND expires_at IS NOT NULL`).
		WillReturnRows(sqlmock.NewRows([]string{"time_bucket", "ban_count"}).
			AddRow(now.Add(time.Hour), 8))
	mock.ExpectQuery(`FROM suricata_auto_bans.*ban_timestamp \+ ban_duration::interval`).
		WillReturnRows(sqlmock.NewRows([]string{"time_bucket", "ban_count"}).
			AddRow(now.Add(2*time.Hour), 4))
	stats, err := r.GetBanReleaseStatistics(context.Background(), "agent-1", from, to, "1 hour")
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 2 {
		t.Errorf("len = %d", len(stats))
	}
}

func TestSecurityMetricsRepo_GetBanReleaseStatistics_CrowdSecError(t *testing.T) {
	t.Parallel()
	r, mock := newSecurityMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_decisions`).WillReturnError(errors.New("boom"))
	from := time.Now()
	if _, err := r.GetBanReleaseStatistics(context.Background(), "a", from, from, "5 minutes"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSecurityMetricsRepo_GetBanReleaseStatistics_SuricataError(t *testing.T) {
	t.Parallel()
	r, mock := newSecurityMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_decisions`).
		WillReturnRows(sqlmock.NewRows([]string{"time_bucket", "ban_count"}))
	mock.ExpectQuery(`FROM suricata_auto_bans`).WillReturnError(errors.New("boom"))
	from := time.Now()
	if _, err := r.GetBanReleaseStatistics(context.Background(), "a", from, from, "5 minutes"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSecurityMetricsRepo_GetBanReleaseStatistics_ScanError(t *testing.T) {
	t.Parallel()
	r, mock := newSecurityMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_decisions`).
		WillReturnRows(sqlmock.NewRows([]string{"time_bucket"}).AddRow(time.Now()))
	from := time.Now()
	if _, err := r.GetBanReleaseStatistics(context.Background(), "a", from, from, "5 minutes"); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// repository.SiteGatewayLatencyRepository.GetServerHealthRanking
// ============================================================================

// serverHealthCols are the twelve columns GetAllAgentsHealthRanking selects. Its
// query computes disk_usage_percent and disk_total_gb from latest_system.
var serverHealthCols = []string{
	"agent_id", "gateway_id", "hostname",
	"latency_ms", "packet_loss_percent",
	"cpu_usage_percent", "memory_usage_percent",
	"disk_usage_percent", "disk_total_gb",
	"vpn_active_connections", "vpn_total_peers",
	"health_score",
}

// siteHealthViewCols are the TEN columns GetServerHealthRanking selects from
// v_site_health_ranking. The view exposes no disk figures.
//
// Both tests shared serverHealthCols until 2026-09-25, which meant the
// single-agent test fed the scan two columns the view never returns. The scan
// listed twelve destinations to match, so it passed here and failed against the
// real database on every row -- dropped by a bare continue, so the endpoint
// returned an empty ranking and logged one Info line. A mock must not invent
// output its dependency does not produce.
var siteHealthViewCols = []string{
	"agent_id", "gateway_id", "hostname",
	"latency_ms", "packet_loss_percent",
	"cpu_usage_percent", "memory_usage_percent",
	"vpn_active_connections", "vpn_total_peers",
	"health_score",
}

func newSiteGatewayLatencyRepoForTest(t *testing.T) (*repository.SiteGatewayLatencyRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return repository.NewSiteGatewayLatencyRepository(func() *sql.DB { return db }), mock
}

func TestSiteGatewayLatencyRepo_GetServerHealthRanking_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSiteGatewayLatencyRepoForTest(t)
	mock.ExpectQuery(`FROM v_site_health_ranking\s+WHERE agent_id = \$1\s+ORDER BY health_score ASC\s+LIMIT 50`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(siteHealthViewCols).
			AddRow("agent-1", "gw-1", "host-1",
				5.0, 0.1,
				20.5, 35.0,
				10, 12,
				15.5).
			AddRow("agent-1", "gw-2", "host-2",
				50.0, 5.0,
				80.0, 90.0,
				5, 100,
				85.0))
	got, err := r.GetServerHealthRanking(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d", len(got))
	}
	// Rank should be assigned sequentially 1, 2.
	if got[0].Rank != 1 || got[1].Rank != 2 {
		t.Errorf("ranks: %d, %d", got[0].Rank, got[1].Rank)
	}
	// Status derived from health score (uses GetStatus method on repository.ServerHealthScore).
	if got[0].Status == "" {
		t.Error("Status should be derived from health score")
	}
}

func TestSiteGatewayLatencyRepo_GetServerHealthRanking_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newSiteGatewayLatencyRepoForTest(t)
	mock.ExpectQuery(`FROM v_site_health_ranking`).WillReturnError(errors.New("boom"))
	if _, err := r.GetServerHealthRanking(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSiteGatewayLatencyRepo_GetServerHealthRanking_ScanErrorContinues(t *testing.T) {
	t.Parallel()
	r, mock := newSiteGatewayLatencyRepoForTest(t)
	// Bad row -> production LOGS Info + continues -> empty slice returned.
	mock.ExpectQuery(`FROM v_site_health_ranking`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("a"))
	got, err := r.GetServerHealthRanking(context.Background(), "a")
	if err != nil {
		t.Fatalf("scan errors should be tolerated, got %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty after scan failure, got %d", len(got))
	}
}

// ============================================================================
// repository.SiteGatewayLatencyRepository.GetAllAgentsHealthRanking -- complex CTE query
// ============================================================================

func TestSiteGatewayLatencyRepo_GetAllAgentsHealthRanking_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSiteGatewayLatencyRepoForTest(t)
	mock.ExpectQuery(`WITH latest_latency.*latest_system.*latest_vpn.*FROM latest_latency l\s+LEFT JOIN agent_configurations`).
		WillReturnRows(sqlmock.NewRows(serverHealthCols).
			AddRow("agent-1", "gw-1", "host-1",
				5.0, 0.1, 20.5, 35.0, 50.0, 100.0,
				10, 12, 15.5).
			AddRow("agent-2", "gw-2", "host-2",
				50.0, 5.0, 80.0, 90.0, 95.0, 100.0,
				5, 100, 85.0).
			AddRow("agent-3", "gw-3", "host-3",
				100.0, 10.0, 95.0, 99.0, 100.0, 100.0,
				1, 50, 200.0))
	got, err := r.GetAllAgentsHealthRanking(context.Background(), "1h")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d", len(got))
	}
	// Ranks 1, 2, 3 -- ORDER BY health_score ASC means lowest score (best) ranks first.
	if got[0].Rank != 1 || got[1].Rank != 2 || got[2].Rank != 3 {
		t.Errorf("ranks: %d, %d, %d", got[0].Rank, got[1].Rank, got[2].Rank)
	}
}

func TestSiteGatewayLatencyRepo_GetAllAgentsHealthRanking_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newSiteGatewayLatencyRepoForTest(t)
	mock.ExpectQuery(`WITH latest_latency`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAllAgentsHealthRanking(context.Background(), "1h"); err == nil {
		t.Fatal("expected error")
	}
}

func TestSiteGatewayLatencyRepo_GetAllAgentsHealthRanking_ScanErrorContinues(t *testing.T) {
	t.Parallel()
	r, mock := newSiteGatewayLatencyRepoForTest(t)
	mock.ExpectQuery(`WITH latest_latency`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("a"))
	got, err := r.GetAllAgentsHealthRanking(context.Background(), "1h")
	if err != nil {
		t.Fatalf("scan errors should be tolerated, got %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty after scan failure, got %d", len(got))
	}
}
