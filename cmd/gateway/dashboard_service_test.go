package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetDashboardStats(t *testing.T) {
	tests := []struct {
		name           string
		setupAgents    func(*Gateway)
		setupDB        func() (*sql.DB, sqlmock.Sqlmock, error)
		expectDBStatus bool
		expectAgents   int
		noDBManager    bool
	}{
		{
			name: "no agents connected, healthy database",
			setupAgents: func(g *Gateway) {
				// No agents
			},
			setupDB: func() (*sql.DB, sqlmock.Sqlmock, error) {
				db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
				if err != nil {
					return nil, nil, err
				}
				mock.ExpectPing().WillReturnError(nil)
				return db, mock, nil
			},
			expectDBStatus: true,
			expectAgents:   0,
		},
		{
			name: "multiple agents connected, healthy database",
			setupAgents: func(g *Gateway) {
				g.agents["agent1"] = &AgentConnection{ID: "agent1"}
				g.agents["agent2"] = &AgentConnection{ID: "agent2"}
				g.agents["agent3"] = &AgentConnection{ID: "agent3"}
			},
			setupDB: func() (*sql.DB, sqlmock.Sqlmock, error) {
				db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
				if err != nil {
					return nil, nil, err
				}
				mock.ExpectPing().WillReturnError(nil)
				return db, mock, nil
			},
			expectDBStatus: true,
			expectAgents:   3,
		},
		{
			name: "agents connected, unhealthy database",
			setupAgents: func(g *Gateway) {
				g.agents["agent1"] = &AgentConnection{ID: "agent1"}
			},
			setupDB: func() (*sql.DB, sqlmock.Sqlmock, error) {
				db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
				if err != nil {
					return nil, nil, err
				}
				mock.ExpectPing().WillReturnError(sql.ErrConnDone)
				return db, mock, nil
			},
			expectDBStatus: false,
			expectAgents:   1,
		},
		{
			name: "no database manager",
			setupAgents: func(g *Gateway) {
				g.agents["agent1"] = &AgentConnection{ID: "agent1"}
			},
			noDBManager:    true,
			expectDBStatus: false,
			expectAgents:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &Gateway{
				agents:      make(map[string]*AgentConnection),
				agentsMutex: sync.RWMutex{},
			}

			if !tt.noDBManager {
				db, mock, err := tt.setupDB()
				require.NoError(t, err)
				defer func() {
					if err := db.Close(); err != nil {
						// Failed to close db
					}
				}()

				g.dbManager = &DatabaseManager{
					connectionPool: &ConnectionPoolManager{currentDB: db},
				}
				defer mock.ExpectationsWereMet()
			}

			tt.setupAgents(g)

			stats := g.GetDashboardStats(context.Background())

			assert.Equal(t, tt.expectAgents, stats["active_agents"])
			assert.Equal(t, tt.expectAgents, stats["total_servers"])
			assert.Equal(t, tt.expectDBStatus, stats["database_status"])
			assert.Equal(t, "operational", stats["gateway_status"])
			assert.Equal(t, 0, stats["active_vpns"])
			assert.Equal(t, 0, stats["total_users"])
		})
	}
}

func TestGetServerList(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	tests := []struct {
		name           string
		setupDB        func(sqlmock.Sqlmock)
		setupAgents    func(*Gateway)
		expectCount    int
		expectError    bool
		expectFallback bool
	}{
		{
			name: "successful query with production agents",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"agent_id", "agent_hostname", "agent_public_ip", "status",
					"last_seen", "public_ipv4", "public_ipv6", "public_fqdn",
					"location",
				}).
					AddRow("agent-privycs-prod", "privycs-prod-01.example.com", "1.2.3.4", "active",
						time.Now(), "1.2.3.4", "2001:db8::1", "server1.fqdn.com", "").
					AddRow("agent-privycs-staging", "privycs-staging-01.example.com", "5.6.7.8", "active",
						time.Now(), "5.6.7.8", nil, nil, "")

				mock.ExpectQuery("SELECT agent_id, COALESCE").WillReturnRows(rows)
			},
			setupAgents: func(g *Gateway) {
				g.agents["agent-privycs-prod"] = &AgentConnection{
					ID:            "agent-privycs-prod",
					ConnectedAt:   time.Now(),
					LastHeartbeat: time.Now(),
					RemoteAddr:    "1.2.3.4:5000",
					Authenticated: true,
				}
			},
			expectCount: 2,
			expectError: false,
		},
		{
			name: "database query error, fallback to connected agents",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT agent_id, COALESCE").
					WillReturnError(sql.ErrConnDone)
			},
			setupAgents: func(g *Gateway) {
				g.agents["agent-privycs-prod"] = &AgentConnection{
					ID:            "agent-privycs-prod",
					Location:      "privycs-prod-01",
					ConnectedAt:   time.Now(),
					LastHeartbeat: time.Now(),
				}
			},
			expectCount:    1,
			expectFallback: true,
		},
		{
			name: "empty database results",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"agent_id", "agent_hostname", "agent_public_ip", "status",
					"last_seen", "public_ipv4", "public_ipv6", "public_fqdn",
					"location",
				})
				mock.ExpectQuery("SELECT agent_id, COALESCE").WillReturnRows(rows)
			},
			setupAgents: func(g *Gateway) {},
			expectCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() {
				if err := db.Close(); err != nil {
					// Failed to close db
				}
			}()

			g := &Gateway{
				dbManager: &DatabaseManager{
					connectionPool: &ConnectionPoolManager{currentDB: db},
				},
				agents:      make(map[string]*AgentConnection),
				agentsMutex: sync.RWMutex{},
			}

			tt.setupDB(mock)
			tt.setupAgents(g)

			servers := g.GetServerList(context.Background())

			assert.Equal(t, tt.expectCount, len(servers))
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetConfiguredAgentsFromDB(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	tests := []struct {
		name         string
		setupDB      func(sqlmock.Sqlmock)
		expectCount  int
		expectError  bool
		noDBManager  bool
		setupAgents  func(*Gateway)
		expectFields map[string]interface{}
	}{
		{
			name: "successful agent retrieval with all fields",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"agent_id", "agent_hostname", "agent_public_ip", "status",
					"last_seen", "public_ipv4", "public_ipv6", "public_fqdn",
					"location",
				}).AddRow(
					"agent1", "server1.example.com", "1.2.3.4", "active",
					time.Now(), "1.2.3.4", "2001:db8::1", "server1.fqdn.com",
					"",
				)
				mock.ExpectQuery("SELECT agent_id, COALESCE").WillReturnRows(rows)
			},
			expectCount: 1,
			expectFields: map[string]interface{}{
				"id":          "agent1",
				"location":    "server1.example.com",
				"status":      "active",
				"public_ip":   "1.2.3.4",
				"public_ipv4": "1.2.3.4",
				"public_ipv6": "2001:db8::1",
				"public_fqdn": "server1.fqdn.com",
				"connected":   false,
			},
		},
		{
			name: "agent with null optional fields",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"agent_id", "agent_hostname", "agent_public_ip", "status",
					"last_seen", "public_ipv4", "public_ipv6", "public_fqdn",
					"location",
				}).AddRow(
					"agent2", "server2.example.com", nil, "active",
					time.Now(), nil, nil, nil,
					"",
				)
				mock.ExpectQuery("SELECT agent_id, COALESCE").WillReturnRows(rows)
			},
			expectCount: 1,
			expectFields: map[string]interface{}{
				"id":        "agent2",
				"location":  "server2.example.com",
				"status":    "active",
				"connected": false,
			},
		},
		{
			name:        "no database manager, fallback to connected agents",
			noDBManager: true,
			setupAgents: func(g *Gateway) {
				g.agents["agent1"] = &AgentConnection{ID: "agent1"}
			},
			expectCount: 1,
		},
		{
			name: "database query failure",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT agent_id, COALESCE").
					WillReturnError(sql.ErrConnDone)
			},
			setupAgents: func(g *Gateway) {
				g.agents["fallback1"] = &AgentConnection{ID: "fallback1"}
			},
			expectCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &Gateway{
				agents:      make(map[string]*AgentConnection),
				agentsMutex: sync.RWMutex{},
			}

			if !tt.noDBManager {
				db, mock, err := sqlmock.New()
				require.NoError(t, err)
				defer func() {
					if err := db.Close(); err != nil {
						// Failed to close db
					}
				}()

				if tt.setupDB != nil {
					tt.setupDB(mock)
				}

				g.dbManager = &DatabaseManager{
					connectionPool: &ConnectionPoolManager{currentDB: db},
				}
			}

			if tt.setupAgents != nil {
				tt.setupAgents(g)
			}

			agents := g.getConfiguredAgentsFromDB(context.Background())

			assert.Equal(t, tt.expectCount, len(agents))

			if tt.expectFields != nil && len(agents) > 0 {
				agent := agents[0]
				for key, expected := range tt.expectFields {
					assert.Equal(t, expected, agent[key], "field %s should match", key)
				}
			}
		})
	}
}

func TestEnrichWithConnectionStatus(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name            string
		agentData       map[string]interface{}
		setupConnection func(*Gateway)
		expectConnected bool
		expectFields    []string
	}{
		{
			name: "agent connected with full data",
			agentData: map[string]interface{}{
				"id":       "agent1",
				"location": "server1",
			},
			setupConnection: func(g *Gateway) {
				g.agents["agent1"] = &AgentConnection{
					ID:            "agent1",
					ConnectedAt:   now,
					LastHeartbeat: now,
					RemoteAddr:    "1.2.3.4:5000",
					Authenticated: true,
				}
			},
			expectConnected: true,
			expectFields:    []string{"connected_at", "last_heartbeat", "remote_addr", "authenticated"},
		},
		{
			name: "agent not connected",
			agentData: map[string]interface{}{
				"id":       "agent2",
				"location": "server2",
			},
			setupConnection: func(g *Gateway) {
				// No agent connection
			},
			expectConnected: false,
			expectFields:    []string{},
		},
		{
			name: "invalid agent ID type",
			agentData: map[string]interface{}{
				"id":       123, // Wrong type
				"location": "server3",
			},
			setupConnection: func(g *Gateway) {},
			expectConnected: false,
			expectFields:    []string{}, // connected field not set (early return)
		},
		{
			name: "missing agent ID",
			agentData: map[string]interface{}{
				"location": "server4",
			},
			setupConnection: func(g *Gateway) {},
			expectConnected: false,
			expectFields:    []string{}, // connected field not set (early return)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &Gateway{
				agents:      make(map[string]*AgentConnection),
				agentsMutex: sync.RWMutex{},
			}

			tt.setupConnection(g)
			g.enrichWithConnectionStatus(tt.agentData)

			// Check if connected field exists
			connectedValue, hasConnected := tt.agentData["connected"]

			// For invalid ID or missing ID cases, connected field won't be set
			if tt.name == "invalid agent ID type" || tt.name == "missing agent ID" {
				assert.False(t, hasConnected, "connected field should not be set for invalid/missing ID")
			} else {
				assert.True(t, hasConnected, "connected field should be set")
				assert.Equal(t, tt.expectConnected, connectedValue)
			}

			for _, field := range tt.expectFields {
				assert.Contains(t, tt.agentData, field, "should contain field %s", field)
			}

			if !tt.expectConnected && hasConnected {
				for _, field := range []string{"connected_at", "last_heartbeat", "remote_addr", "authenticated"} {
					if _, exists := tt.agentData[field]; exists && field != "connected" {
						t.Errorf("field %s should not be present when not connected", field)
					}
				}
			}
		})
	}
}

func TestGetAgentHealthStatus(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name            string
		agentID         string
		setupDB         func(sqlmock.Sqlmock)
		expectNil       bool
		expectHealthy   int
		expectTotal     int
		expectPercent   float64
		expectState     string
		expectUnhealthy []string
		noDBManager     bool
	}{
		{
			name:    "healthy agent with all services up",
			agentID: "agent1",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"healthy_services", "total_services", "health_percentage",
					"deployment_state", "unhealthy_services", "time",
				}).AddRow(5, 5, 100.0, "deployed", pq.StringArray{}, now)

				mock.ExpectQuery("SELECT healthy_services, total_services").
					WithArgs("agent1").WillReturnRows(rows)
			},
			expectNil:       false,
			expectHealthy:   5,
			expectTotal:     5,
			expectPercent:   100.0,
			expectState:     "deployed",
			expectUnhealthy: []string{},
		},
		{
			name:    "partially healthy agent",
			agentID: "agent2",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"healthy_services", "total_services", "health_percentage",
					"deployment_state", "unhealthy_services", "time",
				}).AddRow(3, 5, 60.0, "degraded",
					pq.StringArray{"wireguard", "crowdsec"}, now)

				mock.ExpectQuery("SELECT healthy_services, total_services").
					WithArgs("agent2").WillReturnRows(rows)
			},
			expectNil:       false,
			expectHealthy:   3,
			expectTotal:     5,
			expectPercent:   60.0,
			expectState:     "degraded",
			expectUnhealthy: []string{"wireguard", "crowdsec"},
		},
		{
			name:    "no health data available",
			agentID: "agent3",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT healthy_services, total_services").
					WithArgs("agent3").WillReturnError(sql.ErrNoRows)
			},
			expectNil: true,
		},
		{
			name:        "no database manager",
			agentID:     "agent4",
			noDBManager: true,
			expectNil:   true,
		},
		{
			name:    "database error",
			agentID: "agent5",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT healthy_services, total_services").
					WithArgs("agent5").WillReturnError(sql.ErrConnDone)
			},
			expectNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var g *Gateway

			if tt.noDBManager {
				g = &Gateway{dbManager: nil}
			} else {
				db, mock, err := sqlmock.New()
				require.NoError(t, err)
				defer func() {
					if err := db.Close(); err != nil {
						// Failed to close db
					}
				}()

				tt.setupDB(mock)
				g = &Gateway{dbManager: &DatabaseManager{
					connectionPool: &ConnectionPoolManager{currentDB: db},
				}}
			}

			result := g.getAgentHealthStatus(context.Background(), tt.agentID)

			if tt.expectNil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.Equal(t, tt.expectHealthy, result["healthy_services"])
				assert.Equal(t, tt.expectTotal, result["total_services"])
				assert.Equal(t, tt.expectPercent, result["health_percentage"])
				assert.Equal(t, tt.expectState, result["deployment_state"])

				// unhealthy_services is pq.StringArray type, convert for comparison
				unhealthyServices, ok := result["unhealthy_services"].(pq.StringArray)
				require.True(t, ok, "unhealthy_services should be pq.StringArray type")
				assert.Equal(t, tt.expectUnhealthy, []string(unhealthyServices))

				assert.NotNil(t, result["last_check"])
			}
		})
	}
}

func TestGetNetworkInterfaces(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name        string
		setupDB     func(sqlmock.Sqlmock)
		expectCount int
		expectPeers map[int]int // interfaceID -> peer count
		noDBManager bool
		dbNil       bool
	}{
		{
			name: "interfaces with peers",
			setupDB: func(mock sqlmock.Sqlmock) {
				peersJSON1 := `[{"id":1,"peer_name":"peer1","public_key":"key1","allowed_ips":"10.0.0.1/32"}]`
				peersJSON2 := `[{"id":2,"peer_name":"peer2","public_key":"key2","allowed_ips":"10.0.0.2/32"}]`

				rows := sqlmock.NewRows([]string{
					"id", "agent_id", "interface_name", "interface_type", "listen_port",
					"public_key", "address", "dns", "mtu", "status", "created_at", "updated_at", "peers",
				}).
					AddRow(1, "agent1", "wg0", "wireguard", 51820,
						"pubkey1", "10.0.0.0/24", "8.8.8.8", 1420, "active", now, now, []byte(peersJSON1)).
					AddRow(2, "agent1", "wg1", "wireguard", 51821,
						"pubkey2", "10.0.1.0/24", "8.8.4.4", 1420, "active", now, now, []byte(peersJSON2))

				mock.ExpectQuery("SELECT(.+)FROM wireguard_interfaces").WillReturnRows(rows)
			},
			expectCount: 2,
			expectPeers: map[int]int{1: 1, 2: 1},
		},
		{
			name: "interface with no peers",
			setupDB: func(mock sqlmock.Sqlmock) {
				peersJSON := `[]`

				rows := sqlmock.NewRows([]string{
					"id", "agent_id", "interface_name", "interface_type", "listen_port",
					"public_key", "address", "dns", "mtu", "status", "created_at", "updated_at", "peers",
				}).
					AddRow(1, "agent1", "wg0", "wireguard", 51820,
						"pubkey1", "10.0.0.0/24", "8.8.8.8", 1420, "active", now, now, []byte(peersJSON))

				mock.ExpectQuery("SELECT(.+)FROM wireguard_interfaces").WillReturnRows(rows)
			},
			expectCount: 1,
			expectPeers: map[int]int{1: 0},
		},
		{
			name:        "no database manager",
			noDBManager: true,
			expectCount: 0,
		},
		{
			name:        "nil database connection",
			dbNil:       true,
			expectCount: 0,
		},
		{
			name: "database query error",
			setupDB: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT(.+)FROM wireguard_interfaces").
					WillReturnError(sql.ErrConnDone)
			},
			expectCount: 0,
		},
		{
			name: "invalid peers JSON",
			setupDB: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "agent_id", "interface_name", "interface_type", "listen_port",
					"public_key", "address", "dns", "mtu", "status", "created_at", "updated_at", "peers",
				}).
					AddRow(1, "agent1", "wg0", "wireguard", 51820,
						"pubkey1", "10.0.0.0/24", "8.8.8.8", 1420, "active", now, now, []byte(`invalid json`))

				mock.ExpectQuery("SELECT(.+)FROM wireguard_interfaces").WillReturnRows(rows)
			},
			expectCount: 1,
			expectPeers: map[int]int{1: 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var g *Gateway

			if tt.noDBManager {
				g = &Gateway{dbManager: nil}
			} else if tt.dbNil {
				g = &Gateway{dbManager: &DatabaseManager{connectionPool: nil}}
			} else {
				db, mock, err := sqlmock.New()
				require.NoError(t, err)
				defer func() {
					if err := db.Close(); err != nil {
						// Failed to close db
					}
				}()

				tt.setupDB(mock)
				g = &Gateway{dbManager: &DatabaseManager{
					connectionPool: &ConnectionPoolManager{currentDB: db},
				}}
			}

			interfaces := g.GetNetworkInterfaces(context.Background())

			assert.Equal(t, tt.expectCount, len(interfaces))

			for ifaceID, expectedPeerCount := range tt.expectPeers {
				found := false
				for _, iface := range interfaces {
					if iface["id"] == ifaceID {
						found = true
						peers := iface["peers"].([]interface{})
						assert.Equal(t, expectedPeerCount, len(peers), "interface %d should have %d peers", ifaceID, expectedPeerCount)
					}
				}
				if !found && tt.expectCount > 0 {
					t.Errorf("interface %d not found in results", ifaceID)
				}
			}
		})
	}
}

func TestIsProductionAgent(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	tests := []struct {
		name   string
		agent  map[string]interface{}
		expect bool
	}{
		{
			name: "production agent with privycs pattern",
			agent: map[string]interface{}{
				"id":       "agent-privycs-prod",
				"status":   "active",
				"location": "privycs-prod-server",
			},
			expect: true,
		},
		{
			name: "production agent with staging pattern",
			agent: map[string]interface{}{
				"id":       "agent-staging-01",
				"status":   "active",
				"location": "privycs-staging",
			},
			expect: true,
		},
		{
			// The name-based test-agent blacklist was removed: a real host may
			// legitimately contain "test" in its name (e.g. "privycs-test-rhel"),
			// so such an agent is production, not filtered.
			name: "agent whose name contains test is still production",
			agent: map[string]interface{}{
				"id":       "agent-privycs-test-rhel-local",
				"status":   "active",
				"location": "privycs-test-rhel.local",
			},
			expect: true,
		},
		{
			name: "any well-formed agent is production",
			agent: map[string]interface{}{
				"id":       "agent1",
				"status":   "active",
				"location": "server1",
			},
			expect: true,
		},
		{
			name: "row with non-string id is rejected",
			agent: map[string]interface{}{
				"id":       123,
				"status":   "active",
				"location": "server1",
			},
			expect: false,
		},
		{
			name: "row with missing location is rejected",
			agent: map[string]interface{}{
				"id":     "agent1",
				"status": "active",
			},
			expect: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &Gateway{}
			result := g.isProductionAgent(tt.agent)
			assert.Equal(t, tt.expect, result)
		})
	}
}

// MockDatabaseManager for testing
type MockDatabaseManager struct {
	DatabaseManager
	healthy bool
}

func (m *MockDatabaseManager) HealthCheck() bool {
	return m.healthy
}

func TestScanConfiguredAgent(t *testing.T) {
	tests := []struct {
		name        string
		setupRow    func() *mockScanner
		expectNil   bool
		expectAgent map[string]interface{}
	}{
		{
			name: "valid agent with all fields",
			setupRow: func() *mockScanner {
				return &mockScanner{
					values: []interface{}{
						"agent1",
						"server1.example.com",
						stringPtrDash("1.2.3.4"),
						"active",
						time.Now(),
						stringPtrDash("1.2.3.4"),
						stringPtrDash("2001:db8::1"),
						stringPtrDash("server1.fqdn.com"),
					},
				}
			},
			expectNil: false,
			expectAgent: map[string]interface{}{
				"id":          "agent1",
				"location":    "server1.example.com",
				"status":      "active",
				"connected":   false,
				"public_ip":   "1.2.3.4",
				"public_ipv4": "1.2.3.4",
				"public_ipv6": "2001:db8::1",
				"public_fqdn": "server1.fqdn.com",
			},
		},
		{
			name: "agent with null optional fields",
			setupRow: func() *mockScanner {
				return &mockScanner{
					values: []interface{}{
						"agent2",
						"server2.example.com",
						(*string)(nil),
						"active",
						time.Now(),
						(*string)(nil),
						(*string)(nil),
						(*string)(nil),
					},
				}
			},
			expectNil: false,
			expectAgent: map[string]interface{}{
				"id":        "agent2",
				"location":  "server2.example.com",
				"status":    "active",
				"connected": false,
			},
		},
		{
			name: "scan error",
			setupRow: func() *mockScanner {
				return &mockScanner{
					scanError: sql.ErrNoRows,
				}
			},
			expectNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := &Gateway{}
			scanner := tt.setupRow()

			agent := g.scanConfiguredAgent(scanner)

			if tt.expectNil {
				assert.Nil(t, agent)
			} else {
				require.NotNil(t, agent)
				for key, expected := range tt.expectAgent {
					if _, exists := agent[key]; exists {
						assert.Equal(t, expected, agent[key], "field %s should match", key)
					} else if expected != nil {
						t.Errorf("expected field %s to exist", key)
					}
				}
			}
		})
	}
}

// mockScanner implements a scanner interface for testing
type mockScanner struct {
	values    []interface{}
	scanError error
}

func (m *mockScanner) Scan(dest ...interface{}) error {
	if m.scanError != nil {
		return m.scanError
	}
	for i, v := range m.values {
		if i >= len(dest) {
			break
		}
		switch d := dest[i].(type) {
		case *string:
			if str, ok := v.(string); ok {
				*d = str
			}
		case **string:
			if v == nil {
				*d = nil
			} else if str, ok := v.(*string); ok {
				*d = str
			}
		case *interface{}:
			*d = v
		}
	}
	return nil
}

func stringPtrDash(s string) *string {
	return &s
}

func TestDashboardServiceJSONMarshaling(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	// Mock successful ping for health check
	mock.ExpectPing().WillReturnError(nil)

	g := &Gateway{
		agents:      make(map[string]*AgentConnection),
		agentsMutex: sync.RWMutex{},
		dbManager: &DatabaseManager{
			connectionPool: &ConnectionPoolManager{currentDB: db},
		},
	}

	g.agents["agent1"] = &AgentConnection{ID: "agent1"}

	stats := g.GetDashboardStats(context.Background())

	jsonData, err := json.Marshal(stats)
	require.NoError(t, err)

	var unmarshaled map[string]interface{}
	err = json.Unmarshal(jsonData, &unmarshaled)
	require.NoError(t, err)

	assert.Equal(t, float64(1), unmarshaled["active_agents"])
	assert.Equal(t, true, unmarshaled["database_status"])
	assert.Equal(t, "operational", unmarshaled["gateway_status"])

	assert.NoError(t, mock.ExpectationsWereMet())
}
