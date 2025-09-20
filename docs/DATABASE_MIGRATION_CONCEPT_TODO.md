# 📋 HYBRID DATABASE + WEBSOCKET MIGRATION TODO

**Implementation plan for Hybrid Architecture: Agent VPN data → Database, Gateway system data → WebSocket**

---

## **🔧 BACKEND IMPLEMENTATION (Tasks 1-6)**

### **Task 1: Create agent_metrics_api.go**
- [ ] Create new file: `cmd/gateway/agent_metrics_api.go`
- [ ] Implement `AgentMetricsHandler` struct
- [ ] Add constructor `NewAgentMetricsHandler(gateway *Gateway)`
- [ ] Set up basic HTTP handler structure

### **Task 2: Implement /api/v1/agents/summary endpoint**
- [ ] Add `HandleAgentSummary(w http.ResponseWriter, r *http.Request)` method
- [ ] Query active agents from last 2 minutes
- [ ] Aggregate: total agents, VPN endpoints, connected clients
- [ ] Return JSON response with summary data

### **Task 3: Implement /api/v1/agents/vpn/aggregated endpoint**
- [ ] Add `HandleVpnAggregated(w http.ResponseWriter, r *http.Request)` method
- [ ] Aggregate VPN bandwidth across all active agents
- [ ] Calculate total traffic (RX + TX bytes)
- [ ] Include WireGuard vs OpenVPN breakdown

### **Task 4: Implement /api/v1/agents/status endpoint**
- [ ] Add `HandleAgentStatus(w http.ResponseWriter, r *http.Request)` method
- [ ] Return per-agent breakdown with status (online/warning/offline)
- [ ] Include last_seen timestamp for each agent
- [ ] Show individual agent metrics

### **Task 5: Add database manager methods**
- [ ] Add `GetActiveAgentSummary()` method to database manager
- [ ] Add `GetAgentVpnAggregated()` method
- [ ] Add `GetAgentStatusBreakdown()` method
- [ ] Implement SQL queries with 2-minute active window

### **Task 6: Register routes in gateway_core.go**
- [ ] Create AgentMetricsHandler instance
- [ ] Register `/api/v1/agents/summary` route
- [ ] Register `/api/v1/agents/vpn/aggregated` route
- [ ] Register `/api/v1/agents/status` route

---

## **🎨 FRONTEND IMPLEMENTATION (Tasks 7-12)**

### **Task 7: Create useHybridMetrics.js composable**
- [ ] Create new file: `frontend/src/composables/useHybridMetrics.js`
- [ ] Integrate existing `useRealtimeMetrics` for Gateway data
- [ ] Add database API calls for Agent data
- [ ] Combine both data sources in single composable

### **Task 8: Create useAgentMetrics.js composable**
- [ ] Create new file: `frontend/src/composables/useAgentMetrics.js`
- [ ] Implement `fetchAgentSummary()` function
- [ ] Implement `fetchVpnAggregated()` function
- [ ] Implement `fetchAgentStatus()` function
- [ ] Add 5-second auto-refresh functionality

### **Task 9: Update DashboardView.vue**
- [ ] Replace `useRealtimeMetrics` with `useHybridMetrics`
- [ ] Update VPN cards to use Agent database data
- [ ] Keep Gateway system metrics on WebSocket
- [ ] Update stat calculations to use hybrid data

### **Task 10: Update ServersView.vue**
- [ ] Import `useAgentMetrics` composable
- [ ] Replace VPN Endpoints card with database data
- [ ] Replace Connected Clients with database data
- [ ] Keep Active Servers from existing `/api/servers`

### **Task 11: Replace WebSocket agent VPN data**
- [ ] Identify all WebSocket VPN data usage in frontend
- [ ] Replace with database API calls
- [ ] Remove VPN-related reactive watches on WebSocket data
- [ ] Test data consistency

### **Task 12: Keep Gateway WebSocket metrics**
- [ ] Ensure Gateway CPU/Memory stays on WebSocket
- [ ] Ensure Gateway Network metrics stay on WebSocket
- [ ] Verify performance metrics remain real-time
- [ ] Maintain existing WebSocket connection logic

---

## **⚙️ CONFIGURATION & TESTING (Tasks 13-18)**

### **Task 13: Add user settings for update intervals**
- [ ] Add dashboard_update_interval to user preferences
- [ ] Create settings UI with options: 1s, 2s, 5s, 10s, 30s
- [ ] Implement reactive interval changes
- [ ] Save settings to database via existing API

### **Task 14: Test multi-agent aggregation**
- [ ] Connect 2+ agents to Gateway
- [ ] Verify agent summary shows correct total count
- [ ] Verify VPN metrics aggregate across all agents
- [ ] Test bandwidth summation accuracy

### **Task 15: Test disconnected agent exclusion**
- [ ] Disconnect one agent
- [ ] Verify it's excluded after 2-minute window
- [ ] Verify metrics update correctly without disconnected agent
- [ ] Test agent reconnection detection

### **Task 16: Verify hybrid architecture**
- [ ] Confirm Agent VPN data comes from database
- [ ] Confirm Gateway system data comes from WebSocket
- [ ] Verify no data source conflicts
- [ ] Test both update independently

### **Task 17: Build and deploy implementation**
- [ ] Run frontend build: `npm run build`
- [ ] Test backend compilation
- [ ] Deploy to production environment
- [ ] Verify all APIs respond correctly

### **Task 18: Create v0.6.1.45 commit**
- [ ] Stage all modified files
- [ ] Create commit with detailed message
- [ ] Tag as v0.6.1.45
- [ ] Push to GitHub with tag

---

## **📊 IMPLEMENTATION DETAILS**

### **SQL Queries (Reference)**

```sql
-- Agent Summary Query
WITH active_agents AS (
    SELECT DISTINCT agent_id, MAX(time) as last_seen
    FROM wireguard_metrics_timeseries 
    WHERE time >= NOW() - INTERVAL '5 minutes'
    GROUP BY agent_id
    HAVING MAX(time) >= NOW() - INTERVAL '2 minutes'
)
SELECT 
    COUNT(DISTINCT w.agent_id) as total_agents,
    SUM(w.connected_peers) as total_vpn_clients,
    SUM(w.rx_rate_bytes_per_sec + w.tx_rate_bytes_per_sec) as total_bandwidth_bps,
    COUNT(DISTINCT w.interface_name) as total_vpn_endpoints,
    COUNT(DISTINCT CASE WHEN w.interface_name LIKE 'wg%' THEN w.interface_name END) as wireguard_endpoints,
    COUNT(DISTINCT CASE WHEN w.interface_name LIKE 'tun%' THEN w.interface_name END) as openvpn_endpoints
FROM wireguard_metrics_timeseries w
INNER JOIN active_agents a ON w.agent_id = a.agent_id
WHERE w.time >= NOW() - INTERVAL '2 minutes';
```

### **API Response Format (Reference)**

```json
{
  "timestamp": "2025-01-19T10:30:00Z",
  "agent_summary": {
    "total_agents": 3,
    "total_vpn_clients": 45,
    "total_bandwidth_mbps": 67.5,
    "total_vpn_endpoints": 8,
    "wireguard_endpoints": 5,
    "openvpn_endpoints": 3
  },
  "source": "database_aggregated",
  "query_window": "2 minutes"
}
```

### **Frontend Integration (Reference)**

```javascript
// useHybridMetrics.js
export function useHybridMetrics() {
    // Gateway WebSocket (unchanged)
    const { performanceMetrics, systemMetrics } = useRealtimeMetrics()
    
    // Agent Database (new)
    const { agentSummary, vpnAggregated } = useAgentMetrics()
    
    return {
        // Gateway data (WebSocket)
        gatewayCpu: performanceMetrics.cpu_usage,
        gatewayMemory: performanceMetrics.memory_usage,
        gatewayNetwork: systemMetrics.network,
        
        // Agent data (Database)  
        totalAgents: agentSummary.total_agents,
        totalVpnClients: agentSummary.total_vpn_clients,
        totalBandwidth: vpnAggregated.bandwidth_mbps
    }
}
```

---

## **⏱️ ESTIMATED TIMELINE**

- **Backend (Tasks 1-6)**: 2-3 hours
- **Frontend (Tasks 7-12)**: 2-3 hours  
- **Testing & Config (Tasks 13-18)**: 1-2 hours
- **Total Estimated**: 5-8 hours

---

## **🎯 SUCCESS CRITERIA**

1. ✅ Agent VPN metrics aggregated from database
2. ✅ Gateway system metrics remain on WebSocket
3. ✅ Multi-agent summation works correctly
4. ✅ Disconnected agents excluded automatically
5. ✅ 5-second updates configurable by user
6. ✅ No performance degradation
7. ✅ Fallback to v0.6.1.44 available if needed

---

**Start with Task 1: Create agent_metrics_api.go**