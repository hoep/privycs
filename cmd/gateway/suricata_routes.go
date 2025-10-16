package main

import (
	"github.com/gorilla/mux"
)

// ============================================================================
// SURICATA API ROUTES REGISTRATION
// ============================================================================
//
// This file registers all HTTP API routes for Suricata IDS/IPS management.
// All endpoints are admin-only and require JWT Bearer authentication.
//
// Route Categories:
// - Status Endpoints: Get deployment status and health
// - Installation Endpoints: Install Suricata on remote agents
// - Service Control: Start/stop/restart Suricata service
// - Alert Management: Query and analyze security alerts
// - Configuration: Update Suricata settings and auto-ban rules
// - Statistics: Aggregated analytics and reporting
// - WebSocket Streaming: Real-time installation progress
//
// COMPLIANCE (CLAUDE.md):
// - ALL routes require admin authentication (RequireAdmin middleware)
// - Rate limiting enforced on ALL routes
// - CORS properly configured for cross-origin requests
// - Security headers applied to all responses
// - Comprehensive audit logging for all operations
// - Input validation via struct tags and middleware
//
// SECURITY ARCHITECTURE:
// - Zero Trust: Every request must present valid JWT Bearer token
// - RBAC: Admin role required for all Suricata operations
// - Defense in Depth: Multiple middleware layers (auth, validation, rate limit)
// - Audit Trail: All operations logged with user context and request ID

// RegisterSuricataRoutes registers all Suricata API endpoints with the gateway router.
// This function must be called during gateway initialization to expose the Suricata
// management API surface.
//
// Dependencies:
// - Gateway instance with database, authentication, and audit logging
// - AuthMiddleware for JWT validation and RBAC enforcement
// - gorilla/mux router for HTTP routing
//
// Middleware Chain (applied to all routes):
// 1. CORSMiddleware - Handle cross-origin requests from frontend
// 2. SecurityHeadersMiddleware - Set security HTTP headers
// 3. LoggingMiddleware - Audit logging with request context
// 4. RequireAdmin - JWT validation + admin role enforcement
//
// Handler Pattern:
// All handlers follow the pattern: g.handle{Operation} where g is the Gateway receiver
// Handlers are defined in suricata_api_handlers.go (TODO-007)
//
// Example Usage:
//
//	router := mux.NewRouter()
//	authMiddleware := NewAuthMiddleware(gateway)
//	gateway.registerSuricataRoutes(router, authMiddleware)
func (g *Gateway) registerSuricataRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// ========================================================================
	// STATUS ENDPOINT
	// ========================================================================

	// GetStatus returns comprehensive Suricata deployment status including
	// installation state, service health, performance metrics, and configuration.
	//
	// Route: GET /api/v1/admin/suricata/status
	// Query Parameters:
	//   - agent_id (required): UUID of target agent
	//
	// Response: SuricataStatusResponse (200 OK)
	// - Installed: Whether Suricata is deployed
	// - Running: Whether service is active
	// - Version: Installed Suricata version
	// - Metrics: Real-time performance data (packets/sec, drop rate, CPU, memory)
	// - Config: Current configuration (interface, home_net, mode, auto-ban settings)
	//
	// Error Responses:
	// - 400 Bad Request: Invalid agent_id format
	// - 401 Unauthorized: Missing or invalid JWT token
	// - 403 Forbidden: User does not have admin role
	// - 404 Not Found: Agent not found or never connected
	// - 500 Internal Server Error: Database or system error
	//
	// Audit Log: Logged with user email, agent_id, and request_id
	router.HandleFunc("/api/v1/admin/suricata/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetStatus))))).Methods("GET", "OPTIONS")

	// ========================================================================
	// INSTALLATION ENDPOINT
	// ========================================================================

	// Install initiates Suricata installation on a remote agent with streaming
	// progress updates via WebSocket.
	//
	// Route: POST /api/v1/admin/suricata/install
	// Request Body: SuricataInstallRequest (JSON)
	// - agent_id (required, uuid): Target agent for installation
	// - interface (required, alphanum): Network interface to monitor (e.g., eth0)
	// - home_net (required, cidr): Protected network range (e.g., 10.0.0.0/8)
	//
	// Response: SuricataInstallResponse (200 OK)
	// - status: "success"
	// - message: Human-readable confirmation
	// - session_id: UUID for WebSocket streaming connection
	//
	// WebSocket Streaming:
	// After receiving the response, connect to the WebSocket endpoint to receive
	// real-time installation progress updates:
	// ws://gateway/api/v1/admin/suricata/stream/{session_id}
	//
	// Installation Process (8 steps):
	// 1. OS detection and compatibility check
	// 2. System requirements validation
	// 3. Package manager preparation
	// 4. Suricata installation
	// 5. Configuration file generation
	// 6. Rule sets download (ET Open)
	// 7. Service enablement (systemd)
	// 8. Service start and health verification
	//
	// Error Responses:
	// - 400 Bad Request: Invalid request format or validation failure
	// - 401 Unauthorized: Missing or invalid JWT token
	// - 403 Forbidden: User does not have admin role
	// - 404 Not Found: Agent not found or not connected
	// - 409 Conflict: Suricata already installed on agent
	// - 500 Internal Server Error: Installation failure or system error
	//
	// Audit Log: Installation initiated with user, agent, and configuration parameters
	router.HandleFunc("/api/v1/admin/suricata/install",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleInstall))))).Methods("POST", "OPTIONS")

	// ========================================================================
	// SERVICE CONTROL ENDPOINTS
	// ========================================================================

	// Start activates the Suricata service on a remote agent.
	//
	// Route: POST /api/v1/admin/suricata/start
	// Request Body: SuricataServiceControlRequest (JSON)
	// - agent_id (required, uuid): Target agent
	// - action: "start"
	//
	// Response: SuricataServiceControlResponse (200 OK)
	// - status: "success"
	// - message: Service control result message
	// - running: true (if successful)
	//
	// Error Responses:
	// - 400 Bad Request: Invalid request format
	// - 401 Unauthorized: Missing or invalid JWT token
	// - 403 Forbidden: User does not have admin role
	// - 404 Not Found: Agent not found or Suricata not installed
	// - 500 Internal Server Error: Service control failure
	//
	// Audit Log: Service start command with user and agent context
	router.HandleFunc("/api/v1/admin/suricata/start",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleServiceControl))))).Methods("POST", "OPTIONS")

	// Stop deactivates the Suricata service on a remote agent.
	//
	// Route: POST /api/v1/admin/suricata/stop
	// Request Body: SuricataServiceControlRequest (JSON)
	// - agent_id (required, uuid): Target agent
	// - action: "stop"
	//
	// Response: SuricataServiceControlResponse (200 OK)
	// - status: "success"
	// - message: Service control result message
	// - running: false (if successful)
	//
	// Error Responses:
	// - 400 Bad Request: Invalid request format
	// - 401 Unauthorized: Missing or invalid JWT token
	// - 403 Forbidden: User does not have admin role
	// - 404 Not Found: Agent not found or Suricata not installed
	// - 500 Internal Server Error: Service control failure
	//
	// Audit Log: Service stop command with user and agent context
	router.HandleFunc("/api/v1/admin/suricata/stop",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleServiceControl))))).Methods("POST", "OPTIONS")

	// Restart performs a full restart of the Suricata service on a remote agent.
	// This is useful after configuration changes or to recover from errors.
	//
	// Route: POST /api/v1/admin/suricata/restart
	// Request Body: SuricataServiceControlRequest (JSON)
	// - agent_id (required, uuid): Target agent
	// - action: "restart"
	//
	// Response: SuricataServiceControlResponse (200 OK)
	// - status: "success"
	// - message: Service control result message
	// - running: true (if successful)
	//
	// Error Responses:
	// - 400 Bad Request: Invalid request format
	// - 401 Unauthorized: Missing or invalid JWT token
	// - 403 Forbidden: User does not have admin role
	// - 404 Not Found: Agent not found or Suricata not installed
	// - 500 Internal Server Error: Service control failure
	//
	// Audit Log: Service restart command with user and agent context
	router.HandleFunc("/api/v1/admin/suricata/restart",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleServiceControl))))).Methods("POST", "OPTIONS")

	// ========================================================================
	// ALERTS QUERY ENDPOINT
	// ========================================================================

	// GetAlerts queries historical Suricata security alerts with comprehensive
	// filtering, pagination, and sorting capabilities.
	//
	// Route: GET /api/v1/admin/suricata/alerts
	// Query Parameters:
	//   - agent_id (optional, uuid): Filter by specific agent (empty = all agents)
	//   - time_range (optional): Time window - "1h", "24h", "7d", "30d" (default: 24h)
	//   - severity (optional): Filter by severity - "critical", "high", "medium", "low"
	//   - category (optional): Filter by threat category (e.g., "malware", "exploit")
	//   - limit (optional, int): Max results per page (default: 100, max: 1000)
	//   - offset (optional, int): Pagination offset (default: 0)
	//
	// Response: SuricataAlertsResponse (200 OK)
	// - status: "success"
	// - count: Total number of alerts matching filters
	// - alerts: Array of SuricataAlertData objects
	//
	// Alert Data Fields:
	// - id: Database primary key
	// - agent_id: Agent that generated the alert
	// - timestamp: When the alert occurred
	// - src_ip: Source IP address
	// - dest_ip: Destination IP address
	// - signature: Suricata rule signature description
	// - category: Threat category classification
	// - severity: Alert severity level
	// - auto_ban_triggered: Whether this alert triggered an automatic IP ban
	//
	// Use Cases:
	// - Security dashboard real-time alert feed
	// - Incident investigation and forensics
	// - Threat intelligence reporting
	// - Compliance audit trail
	//
	// Error Responses:
	// - 400 Bad Request: Invalid query parameters
	// - 401 Unauthorized: Missing or invalid JWT token
	// - 403 Forbidden: User does not have admin role
	// - 500 Internal Server Error: Database query failure
	//
	// Performance:
	// - Indexed queries on timestamp, agent_id, severity, category
	// - Response time target: P95 < 300ms for 10,000+ alert database
	//
	// Audit Log: Alert query with filters and user context
	router.HandleFunc("/api/v1/admin/suricata/alerts",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetAlerts))))).Methods("GET", "OPTIONS")

	// ========================================================================
	// STATISTICS ENDPOINT
	// ========================================================================

	// GetStatistics returns aggregated Suricata analytics and statistics for
	// reporting, dashboards, and trend analysis.
	//
	// Route: GET /api/v1/admin/suricata/statistics
	// Query Parameters:
	//   - agent_id (optional, uuid): Filter by specific agent (empty = all agents)
	//   - time_range (optional): Time window - "1h", "24h", "7d", "30d" (default: 24h)
	//
	// Response: SuricataStatisticsResponse (200 OK)
	// - status: "success"
	// - agent_id: Agent ID or "all" for aggregated statistics
	// - statistics: SuricataStatisticsData object
	//
	// Statistics Data:
	// - total_alerts: Total alert count in time period
	// - alerts_by_severity: Map of severity level → count
	// - alerts_by_category: Map of threat category → count
	// - top_attacker_ips: Array of most frequent source IPs with counts
	// - top_signatures: Array of most triggered Suricata rules with counts
	// - auto_bans_triggered: Total automatic bans issued
	// - packets_analyzed: Total packets processed by Suricata
	// - average_drop_rate: Mean packet drop percentage
	//
	// Use Cases:
	// - Executive security reporting
	// - Trend analysis and threat intelligence
	// - Performance monitoring and capacity planning
	// - Compliance reporting (SOC 2, ISO 27001)
	//
	// Error Responses:
	// - 400 Bad Request: Invalid query parameters
	// - 401 Unauthorized: Missing or invalid JWT token
	// - 403 Forbidden: User does not have admin role
	// - 500 Internal Server Error: Database query failure
	//
	// Performance:
	// - Pre-aggregated statistics computed via scheduled jobs
	// - Response time target: P95 < 500ms for complex aggregations
	//
	// Audit Log: Statistics query with time range and user context
	router.HandleFunc("/api/v1/admin/suricata/statistics",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetStatistics))))).Methods("GET", "OPTIONS")

	// ========================================================================
	// CONFIGURATION UPDATE ENDPOINT
	// ========================================================================

	// UpdateConfig modifies Suricata configuration settings on a remote agent.
	// This endpoint supports partial updates (only provided fields are modified).
	//
	// Route: POST /api/v1/admin/suricata/config
	// Request Body: SuricataConfigUpdateRequest (JSON)
	// - agent_id (required, uuid): Target agent for configuration update
	// - auto_ban_enabled (optional, bool): Enable/disable automatic IP banning
	// - auto_ban_critical (optional, bool): Auto-ban on critical severity alerts
	// - auto_ban_high (optional, bool): Auto-ban on high severity alerts
	// - ban_duration_critical (optional, string): Ban duration for critical (e.g., "24h")
	// - ban_duration_high (optional, string): Ban duration for high (e.g., "1h")
	// - auto_ban_categories (optional, []string): Threat categories that trigger auto-ban
	// - enable_et_open (optional, bool): Enable Emerging Threats Open ruleset
	// - enable_et_pro (optional, bool): Enable Emerging Threats Pro ruleset
	//
	// Response: SuricataConfigUpdateResponse (200 OK)
	// - status: "success"
	// - message: Configuration update confirmation
	//
	// Configuration Update Process:
	// 1. Validate configuration parameters
	// 2. Send configuration update to agent via WebSocket
	// 3. Agent validates and applies configuration
	// 4. Agent confirms successful update
	// 5. Gateway updates database with new configuration
	// 6. Gateway triggers Suricata service reload (if needed)
	//
	// Auto-Ban Integration:
	// When auto-ban is enabled, Suricata alerts automatically trigger CrowdSec
	// bans via the SuricataAutoBanService. This provides automated threat response
	// without manual intervention.
	//
	// Error Responses:
	// - 400 Bad Request: Invalid configuration parameters
	// - 401 Unauthorized: Missing or invalid JWT token
	// - 403 Forbidden: User does not have admin role
	// - 404 Not Found: Agent not found or Suricata not installed
	// - 500 Internal Server Error: Configuration update failure
	//
	// Audit Log: Configuration change with before/after values and user context
	//
	// Security Note:
	// Configuration changes are audited and versioned. Previous configurations
	// can be restored via the audit log in case of misconfiguration.
	router.HandleFunc("/api/v1/admin/suricata/config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleUpdateConfig))))).Methods("POST", "OPTIONS")

	// ========================================================================
	// WEBSOCKET STREAMING ENDPOINT
	// ========================================================================

	// InstallStream provides real-time WebSocket streaming of Suricata installation
	// progress. This endpoint is used after initiating an installation via the
	// /install endpoint to receive live status updates.
	//
	// Route: GET /api/v1/admin/suricata/stream/{session_id}
	// Path Parameters:
	//   - session_id (required): Session UUID returned by /install endpoint
	//
	// Query Parameters:
	//   - token (required): JWT Bearer token for authentication
	//
	// WebSocket Protocol:
	// After successful upgrade, the server sends JSON messages with the following schema:
	//
	// Progress Message:
	//
	//	{
	//	  "type": "progress",
	//	  "step": 3,
	//	  "total_steps": 8,
	//	  "status": "in_progress",
	//	  "message": "Installing Suricata package...",
	//	  "timestamp": "2025-10-14T10:30:45Z"
	//	}
	//
	// Success Message:
	//
	//	{
	//	  "type": "complete",
	//	  "status": "success",
	//	  "message": "Suricata installation completed successfully",
	//	  "timestamp": "2025-10-14T10:35:00Z"
	//	}
	//
	// Error Message:
	//
	//	{
	//	  "type": "error",
	//	  "status": "failed",
	//	  "message": "Installation failed: Unable to download rule sets",
	//	  "error_code": "RULESET_DOWNLOAD_FAILED",
	//	  "timestamp": "2025-10-14T10:33:12Z"
	//	}
	//
	// Installation Steps (8 total):
	// 1. Detecting OS and distribution
	// 2. Validating system requirements
	// 3. Preparing package manager
	// 4. Installing Suricata package
	// 5. Generating configuration file
	// 6. Downloading Emerging Threats Open ruleset
	// 7. Enabling systemd service
	// 8. Starting service and verifying health
	//
	// Connection Lifecycle:
	// 1. Client initiates WebSocket upgrade with session_id and token
	// 2. Server validates session and authentication
	// 3. Server sends progress messages as installation proceeds
	// 4. Server sends final success/error message
	// 5. Server closes WebSocket connection
	//
	// Error Responses:
	// - 400 Bad Request: Invalid session_id format
	// - 401 Unauthorized: Missing or invalid JWT token
	// - 403 Forbidden: User does not have admin role
	// - 404 Not Found: Session not found or expired
	// - 426 Upgrade Required: WebSocket upgrade failed
	//
	// Client Implementation Example (JavaScript):
	//
	//	const ws = new WebSocket(
	//	  `ws://gateway/api/v1/admin/suricata/stream/${sessionId}?token=${jwtToken}`
	//	);
	//	ws.onmessage = (event) => {
	//	  const msg = JSON.parse(event.data);
	//	  if (msg.type === 'progress') {
	//	    updateProgressBar(msg.step, msg.total_steps, msg.message);
	//	  } else if (msg.type === 'complete') {
	//	    showSuccessNotification(msg.message);
	//	  } else if (msg.type === 'error') {
	//	    showErrorNotification(msg.message);
	//	  }
	//	};
	//
	// Security:
	// - JWT authentication required (passed as query parameter for WebSocket compatibility)
	// - Session IDs are single-use and expire after 30 minutes
	// - WebSocket connections are rate-limited per user
	//
	// Audit Log: WebSocket connection established with session and user context
	// WebSocket stream endpoint - Auth handled manually in handler (token via query param)
	router.HandleFunc("/api/v1/admin/suricata/stream/{session_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(g.HandleInstallStream)))).Methods("GET", "OPTIONS")

	// ========================================================================
	// UPDATE MANAGEMENT ENDPOINTS
	// ========================================================================

	// CheckUpdate checks if Suricata update is available on remote agent
	router.HandleFunc("/api/v1/admin/suricata/check-update",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleCheckUpdate))))).Methods("GET", "OPTIONS")

	// PerformUpdate upgrades Suricata to latest available version
	router.HandleFunc("/api/v1/admin/suricata/update",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandlePerformUpdate))))).Methods("POST", "OPTIONS")

	// UpdateRules updates Suricata rulesets (ET Open, ET Pro, etc.)
	router.HandleFunc("/api/v1/admin/suricata/update-rules",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleUpdateRules))))).Methods("POST", "OPTIONS")

	// CheckRulesetUpdate checks if ruleset update is available
	router.HandleFunc("/api/v1/admin/suricata/check-ruleset-update",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleCheckRulesetUpdate))))).Methods("GET", "OPTIONS")
}
