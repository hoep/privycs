// ============================================================================
// ARCHITECTURE FLOW DIAGRAMS
// All diagrams normalized to 800px width for consistent rendering
// ============================================================================

// 1. tech-connect: Connect Client Enrollment Flow
export const connectEnrollFlow = {
  width: 800, height: 340,
  nodes: [
    { id: 'enroll', x: 300, y: 10, w: 200, h: 36, label: 'privycs-connect enroll', variant: 'primary', fontSize: 12 },
    { id: 'post', x: 300, y: 60, w: 200, h: 36, label: 'POST /connect/enroll', variant: 'secondary', fontSize: 12 },
    { id: 'validate', x: 300, y: 110, w: 200, h: 36, label: 'Validate Token', fontSize: 12 },
    { id: 'allocate', x: 300, y: 160, w: 200, h: 36, label: 'Allocate IP + Keys', fontSize: 12 },
    { id: 'peer', x: 300, y: 210, w: 200, h: 36, label: 'Create Peer + JWT', variant: 'accent', fontSize: 12 },
    { id: 'save', x: 300, y: 260, w: 200, h: 36, label: 'Save Config Files', fontSize: 12 },
    { id: 'up', x: 300, y: 310, w: 200, h: 36, label: 'wg-quick up', variant: 'primary', fontSize: 12 },
  ],
  edges: [
    { path: 'M400,46 L400,60', primary: true },
    { path: 'M400,96 L400,110' },
    { path: 'M400,146 L400,160' },
    { path: 'M400,196 L400,210' },
    { path: 'M400,246 L400,260' },
    { path: 'M400,296 L400,310', primary: true },
  ]
}

// 4. tech-architecture: System Overview
export const systemOverview = {
  width: 800, height: 340,
  nodes: [
    { id: 'browser', x: 310, y: 10, w: 180, h: 38, label: 'Browser', subtitle: 'Vue 3 SPA', variant: 'secondary', fontSize: 12 },
    { id: 'gateway', x: 310, y: 90, w: 180, h: 42, label: 'Gateway', variant: 'primary', fontSize: 13 },
    { id: 'db', x: 580, y: 90, w: 140, h: 42, label: 'PostgreSQL', variant: 'accent', shape: 'database', fontSize: 12 },
    { id: 'agentA', x: 60, y: 200, w: 180, h: 38, label: 'Agent A', subtitle: 'WireGuard', variant: 'primary', fontSize: 12 },
    { id: 'agentB', x: 310, y: 200, w: 180, h: 38, label: 'Agent B', subtitle: 'OpenVPN', variant: 'warning', fontSize: 12 },
    { id: 'agentC', x: 560, y: 200, w: 180, h: 38, label: 'Agent C', subtitle: 'IPSec', variant: 'danger', fontSize: 12 },
    { id: 'connect', x: 60, y: 290, w: 180, h: 38, label: 'Privycs Connect', variant: 'secondary', fontSize: 12 },
  ],
  edges: [
    { path: 'M400,48 L400,90', label: 'HTTPS + WS', labelX: 440, labelY: 72, primary: true },
    { path: 'M490,111 L580,111', label: 'SQL', labelX: 535, labelY: 104 },
    { path: 'M350,132 L150,200', label: 'TLS WS', labelX: 220, labelY: 168, primary: true },
    { path: 'M400,132 L400,200', primary: true },
    { path: 'M450,132 L650,200', label: 'TLS WS', labelX: 580, labelY: 168, primary: true },
    { path: 'M150,238 L150,290', label: 'WireGuard', labelX: 195, labelY: 268, dashed: true },
    { path: 'M200,309 L350,132', label: 'Enroll', labelX: 255, labelY: 225, dashed: true },
  ]
}

// 6. tech-architecture: Aggregation Pipeline
export const aggregationPipeline = {
  width: 800, height: 120,
  nodes: [
    { id: 'raw', x: 20, y: 35, w: 160, h: 42, label: 'Raw Data', subtitle: '6-24h', variant: 'danger', fontSize: 12 },
    { id: '1min', x: 220, y: 35, w: 160, h: 42, label: '1-Min Buckets', subtitle: '7 days', variant: 'warning', fontSize: 12 },
    { id: '5min', x: 420, y: 35, w: 160, h: 42, label: '5-Min Buckets', subtitle: '30 days', variant: 'secondary', fontSize: 12 },
    { id: 'hourly', x: 620, y: 35, w: 160, h: 42, label: 'Hourly Buckets', subtitle: '365 days', variant: 'primary', fontSize: 12 },
  ],
  edges: [
    { path: 'M180,56 L220,56', label: 'SUM/AVG', labelX: 200, labelY: 28, primary: true },
    { path: 'M380,56 L420,56', label: 'Aggregate', labelX: 400, labelY: 28, primary: true },
    { path: 'M580,56 L620,56', label: 'Aggregate', labelX: 600, labelY: 28, primary: true },
  ]
}

// 7. overlay-privacy: Privacy Overlay Traffic Flow
export const overlayPrivacyFlow = {
  width: 800, height: 280,
  nodes: [
    { id: 'client', x: 300, y: 10, w: 200, h: 36, label: 'Client Device', variant: 'secondary', fontSize: 12 },
    { id: 'agent', x: 300, y: 70, w: 200, h: 36, label: 'Privycs Agent', variant: 'primary', fontSize: 12 },
    { id: 'ns', x: 300, y: 130, w: 200, h: 36, label: 'Network Namespace', variant: 'accent', fontSize: 12 },
    { id: 'provider', x: 300, y: 190, w: 200, h: 36, label: 'VPN Provider Exit', variant: 'warning', fontSize: 12 },
    { id: 'internet', x: 300, y: 250, w: 200, h: 36, label: 'Destination', fontSize: 12 },
  ],
  edges: [
    { path: 'M400,46 L400,70', label: 'WireGuard Tunnel', labelX: 400, labelY: 62, primary: true },
    { path: 'M400,106 L400,130', label: 'Policy Routing', labelX: 400, labelY: 122 },
    { path: 'M400,166 L400,190', label: 'Provider Tunnel', labelX: 400, labelY: 182 },
    { path: 'M400,226 L400,250', label: 'Provider IP', labelX: 400, labelY: 242, dashed: true },
  ]
}

// 8. tech-agent: Agent Startup Sequence
export const agentStartupFlow = {
  width: 800, height: 320,
  nodes: [
    { id: 'main', x: 330, y: 10, w: 140, h: 36, label: 'main()', variant: 'primary', fontSize: 12 },
    { id: 'config', x: 330, y: 56, w: 140, h: 36, label: 'Load Config', fontSize: 12 },
    { id: 'ws', x: 330, y: 102, w: 140, h: 36, label: 'Start WebSocket', variant: 'secondary', fontSize: 12 },
    { id: 'mon', x: 330, y: 148, w: 140, h: 36, label: 'Start Monitoring', fontSize: 12 },
    // Goroutines
    { id: 'cs', x: 15, y: 210, w: 95, h: 32, label: 'CrowdSec', subtitle: '5min', variant: 'danger', fontSize: 10 },
    { id: 'sur', x: 120, y: 210, w: 95, h: 32, label: 'Suricata', subtitle: 'RT', variant: 'danger', fontSize: 10 },
    { id: 'sec', x: 225, y: 210, w: 95, h: 32, label: 'Security', subtitle: '10s', variant: 'warning', fontSize: 10 },
    { id: 'wgk', x: 330, y: 210, w: 95, h: 32, label: 'WG Kernel', subtitle: '5s', variant: 'primary', fontSize: 10 },
    { id: 'shield', x: 435, y: 210, w: 95, h: 32, label: 'Shield', subtitle: '30s', variant: 'accent', fontSize: 10 },
    { id: 'posture', x: 540, y: 210, w: 95, h: 32, label: 'Posture', subtitle: '5min', variant: 'secondary', fontSize: 10 },
    { id: 'traffic', x: 645, y: 210, w: 95, h: 32, label: 'Traffic', subtitle: '60s', fontSize: 10 },
    // Wait + shutdown
    { id: 'wait', x: 300, y: 265, w: 200, h: 36, label: 'Wait SIGINT/SIGTERM', variant: 'warning', fontSize: 12 },
    { id: 'shutdown', x: 300, y: 315, w: 200, h: 36, label: 'Graceful Shutdown', variant: 'danger', fontSize: 12 },
  ],
  edges: [
    { path: 'M400,46 L400,56', primary: true },
    { path: 'M400,92 L400,102', primary: true },
    { path: 'M400,138 L400,148' },
    // Fan out from monitoring
    { path: 'M350,184 L62,210' },
    { path: 'M360,184 L167,210' },
    { path: 'M380,184 L272,210' },
    { path: 'M400,184 L377,210' },
    { path: 'M420,184 L482,210' },
    { path: 'M440,184 L587,210' },
    { path: 'M450,184 L692,210' },
    // Converge
    { path: 'M400,242 L400,265', dashed: true },
    { path: 'M400,301 L400,315', primary: true },
  ]
}

// 9. tech-gateway: Gateway Message Router
export const gatewayMessageRouter = {
  width: 800, height: 300,
  nodes: [
    { id: 'agent', x: 10, y: 115, w: 130, h: 42, label: 'Agent WebSocket', variant: 'primary', fontSize: 11 },
    { id: 'pre', x: 175, y: 115, w: 120, h: 42, label: 'Pre-Processing', fontSize: 11 },
    { id: 'switch', x: 335, y: 105, w: 100, h: 60, label: 'msg.Type', subtitle: 'switch', variant: 'warning', shape: 'diamond', fontSize: 11 },
    // Handlers
    { id: 'mw', x: 490, y: 10, w: 120, h: 34, label: 'Metric Writer', variant: 'secondary', fontSize: 10 },
    { id: 'ph', x: 490, y: 56, w: 120, h: 34, label: 'Peer Handler', variant: 'primary', fontSize: 10 },
    { id: 'sh', x: 490, y: 102, w: 120, h: 34, label: 'Security Handler', variant: 'danger', fontSize: 10 },
    { id: 'posth', x: 490, y: 148, w: 120, h: 34, label: 'Posture Handler', variant: 'accent', fontSize: 10 },
    { id: 'rh', x: 490, y: 194, w: 120, h: 34, label: 'Routing Handler', variant: 'warning', fontSize: 10 },
    { id: 'other', x: 490, y: 240, w: 120, h: 34, label: '75+ more...', fontSize: 10 },
    // Outputs
    { id: 'db', x: 670, y: 50, w: 110, h: 44, label: 'PostgreSQL', variant: 'accent', shape: 'database', fontSize: 10 },
    { id: 'bc', x: 670, y: 140, w: 110, h: 34, label: 'Browser WS', variant: 'secondary', fontSize: 10 },
    { id: 'notif', x: 670, y: 200, w: 110, h: 34, label: 'Notifications', variant: 'danger', fontSize: 10 },
  ],
  edges: [
    { path: 'M140,136 L175,136', primary: true },
    { path: 'M295,136 L335,136' },
    { path: 'M435,115 L490,27', label: 'metrics', labelX: 458, labelY: 60 },
    { path: 'M435,125 L490,73', label: 'peer', labelX: 458, labelY: 95 },
    { path: 'M435,136 L490,119' },
    { path: 'M435,145 L490,165' },
    { path: 'M435,150 L490,211' },
    { path: 'M435,158 L490,257', dashed: true },
    // To outputs
    { path: 'M610,27 L670,65' },
    { path: 'M610,73 L670,75' },
    { path: 'M610,73 L670,152', dashed: true },
    { path: 'M610,119 L670,85' },
    { path: 'M610,119 L670,210', dashed: true },
  ]
}

// ============================================================================
// SEQUENCE DIAGRAMS
// ============================================================================

// 2. tech-connect: Enrollment Sequence Detail
export const connectEnrollSequence = {
  width: 800, height: 480,
  actorW: 100,
  actors: [
    { label: 'Admin' },
    { label: 'Gateway', primary: true },
    { label: 'PostgreSQL' },
    { label: 'Agent' },
    { label: 'Connect Client' },
  ],
  messages: [
    { from: 0, to: 1, y: 82, label: 'POST /enrollment-tokens' },
    { from: 1, to: 2, y: 102, label: 'Create token' },
    { from: 1, to: 0, y: 122, label: 'Token value', dashed: true },
    { from: 4, to: 1, y: 162, label: 'POST /enroll {token}' },
    { from: 1, to: 2, y: 182, label: 'Validate token' },
    { from: 1, to: 2, y: 202, label: 'Allocate next IP' },
    { from: 1, to: 3, y: 226, label: 'generate_keypair' },
    { from: 3, to: 1, y: 248, label: '{priv_key, pub_key}', dashed: true },
    { from: 1, to: 2, y: 272, label: 'Create peer (encrypted)' },
    { from: 1, to: 3, y: 296, label: 'peer.add (wg set)' },
    { from: 3, to: 1, y: 316, label: 'Success', dashed: true },
    { from: 1, to: 2, y: 340, label: 'Create JWT credential' },
    { from: 1, to: 4, y: 364, label: 'Config + JWT', dashed: true },
    { from: 4, to: 3, y: 420, label: 'wg-quick up (WireGuard)' },
    { from: 3, to: 4, y: 444, label: 'VPN Tunnel Active', dashed: true },
  ],
  notes: [
    { x: 280, y: 138, w: 220, text: 'Admin shares token with user' },
    { x: 430, y: 384, w: 230, text: 'Saves to /etc/privycs/connect/' },
  ]
}

// 3. tech-websocket: WebSocket Authentication Flow
export const websocketAuthSequence = {
  width: 650, height: 420,
  actorW: 100,
  actors: [
    { label: 'Agent' },
    { label: 'Gateway', primary: true },
    { label: 'PostgreSQL' },
  ],
  messages: [
    { from: 0, to: 1, y: 80, label: 'WebSocket Connect (TLS 1.3)' },
    { from: 1, to: 0, y: 100, label: 'Connection Upgraded', dashed: true },
    { from: 0, to: 1, y: 128, label: '{auth, agent_id, token}' },
    { from: 1, to: 2, y: 148, label: 'Validate credentials' },
    { from: 2, to: 1, y: 168, label: 'Agent found', dashed: true },
    { from: 1, to: 0, y: 190, label: '{authenticated: true}', dashed: true },
    { from: 1, to: 0, y: 218, label: 'routing_sync' },
    { from: 1, to: 0, y: 238, label: 'dns_config_sync' },
    { from: 1, to: 0, y: 258, label: 'domain_routing_sync' },
    { from: 0, to: 1, y: 305, label: 'Ping' },
    { from: 1, to: 0, y: 325, label: 'Pong', dashed: true },
    { from: 0, to: 1, y: 370, label: 'metrics (system/VPN)' },
    { from: 1, to: 2, y: 390, label: 'Store metrics' },
  ],
  loops: [
    { x: 80, y: 282, w: 370, h: 60, label: 'Every 20s' },
    { x: 80, y: 352, w: 470, h: 58, label: 'Every 30-60s' },
  ]
}

// 5. tech-architecture: Communication Patterns
export const commPatternsSequence = {
  width: 500, height: 420,
  actorW: 110,
  actors: [
    { label: 'Gateway', primary: true },
    { label: 'Agent' },
  ],
  messages: [
    { from: 0, to: 1, y: 95, label: 'command (request_id)' },
    { from: 1, to: 0, y: 115, label: 'response (request_id)', dashed: true },
    { from: 0, to: 1, y: 168, label: 'command (command_id)' },
    { from: 1, to: 0, y: 188, label: 'command_ack', dashed: true },
    { from: 1, to: 0, y: 208, label: 'command_start', dashed: true },
    { from: 1, to: 0, y: 228, label: 'command_complete', dashed: true },
    { from: 1, to: 0, y: 278, label: 'peer_connected' },
    { from: 1, to: 0, y: 298, label: 'crowdsec_alert' },
    { from: 1, to: 0, y: 318, label: 'posture_report' },
    { from: 0, to: 1, y: 368, label: 'routing_sync' },
    { from: 1, to: 0, y: 388, label: 'routing_sync (ack)', dashed: true },
  ],
  notes: [
    { x: 110, y: 72, w: 220, text: 'Request-Response Pattern' },
    { x: 110, y: 145, w: 220, text: 'Enterprise C&C Pattern' },
    { x: 110, y: 255, w: 220, text: 'Event Streaming' },
    { x: 110, y: 345, w: 220, text: 'Config Push' },
  ]
}

// 10. peer-health-reporting: Agent-Side Health Reporting Architecture
export const peerHealthFlow = {
  width: 800, height: 300,
  nodes: [
    { id: 'reporter', x: 60, y: 10, w: 200, h: 40, label: 'PeerHealthReporter', subtitle: 'Agent (local)', variant: 'primary', fontSize: 12 },
    { id: 'ping', x: 10, y: 80, w: 140, h: 34, label: 'Ping namespace', fontSize: 11 },
    { id: 'handshake', x: 160, y: 80, w: 140, h: 34, label: 'WG handshake', fontSize: 11 },
    { id: 'latency', x: 10, y: 130, w: 140, h: 34, label: 'Measure latency', fontSize: 11 },
    { id: 'discover', x: 160, y: 130, w: 140, h: 34, label: 'Discover ns', fontSize: 11 },
    { id: 'handler', x: 500, y: 10, w: 220, h: 40, label: 'handlePeerHealthReport', subtitle: 'Gateway (central)', variant: 'accent', fontSize: 12 },
    { id: 'wg', x: 460, y: 80, w: 150, h: 34, label: 'wireguard_peers', variant: 'secondary', fontSize: 11 },
    { id: 'ovpn', x: 630, y: 80, w: 150, h: 34, label: 'openvpn_exits', variant: 'warning', fontSize: 11 },
    { id: 'ipsec', x: 460, y: 130, w: 150, h: 34, label: 'ipsec_exits', variant: 'danger', fontSize: 11 },
    { id: 'broadcast', x: 630, y: 130, w: 150, h: 34, label: 'Frontend broadcast', variant: 'primary', fontSize: 11 },
    { id: 'reroute', x: 540, y: 200, w: 180, h: 34, label: 'Immediate reroute', subtitle: 'on offline/unhealthy', variant: 'danger', fontSize: 11 },
  ],
  edges: [
    { path: 'M110,50 L80,80' },
    { path: 'M210,50 L230,80' },
    { path: 'M110,50 L80,130' },
    { path: 'M210,50 L230,130' },
    { path: 'M260,30 L500,30', label: 'peer_health_report', labelX: 370, labelY: 22, primary: true },
    { path: 'M570,50 L535,80' },
    { path: 'M650,50 L705,80' },
    { path: 'M570,50 L535,130' },
    { path: 'M650,50 L705,130' },
    { path: 'M630,164 L630,200', dashed: true },
  ]
}

// 11. pq-safety: Decision Tree (which protocol gives PQ-Safety per client?)
export const pqSafetyDecisionTree = {
  width: 800, height: 380,
  nodes: [
    { id: 'q1', x: 240, y: 10, w: 320, h: 42, label: 'Which client is the user running?', variant: 'primary', fontSize: 13 },
    // Row 1: client categories
    { id: 'desktop', x: 10, y: 100, w: 180, h: 40, label: 'Privycs Desktop', subtitle: 'Linux / macOS / Windows', variant: 'secondary', fontSize: 12 },
    { id: 'mobile', x: 210, y: 100, w: 180, h: 40, label: 'Privycs Mobile', subtitle: 'Android / iOS', variant: 'secondary', fontSize: 12 },
    { id: 'connect', x: 410, y: 100, w: 180, h: 40, label: 'Privycs Connect', subtitle: 'server-side daemon', variant: 'secondary', fontSize: 12 },
    { id: 'native', x: 610, y: 100, w: 180, h: 40, label: 'Native OS VPN', subtitle: 'iOS / Win / macOS', variant: 'warning', fontSize: 12 },
    // Row 2: WG verdicts
    { id: 'wg-desktop', x: 10, y: 200, w: 180, h: 36, label: 'WireGuard: PQ-Safe', subtitle: 'PSK default-on', variant: 'primary', fontSize: 11 },
    { id: 'wg-mobile', x: 210, y: 200, w: 180, h: 36, label: 'WireGuard: PQ-Safe', subtitle: 'iOS pending impl.', variant: 'primary', fontSize: 11 },
    { id: 'wg-connect', x: 410, y: 200, w: 180, h: 36, label: 'WireGuard: PQ-Safe', subtitle: 'wg-quick honours PSK', variant: 'primary', fontSize: 11 },
    { id: 'wg-native', x: 610, y: 200, w: 180, h: 36, label: 'WireGuard: PQ-Safe', subtitle: 'official WG apps only', variant: 'primary', fontSize: 11 },
    // Row 3: IPSec verdicts
    { id: 'ipsec-desktop', x: 10, y: 270, w: 180, h: 36, label: 'IPSec: Linux only', subtitle: 'mac/win = no PPK', variant: 'warning', fontSize: 11 },
    { id: 'ipsec-mobile', x: 210, y: 270, w: 180, h: 36, label: 'IPSec: Verify Android', subtitle: 'iOS NEVPN = no PPK', variant: 'warning', fontSize: 11 },
    { id: 'ipsec-connect', x: 410, y: 270, w: 180, h: 36, label: 'IPSec: Linux only', subtitle: 'mac/win = no PPK', variant: 'warning', fontSize: 11 },
    { id: 'ipsec-native', x: 610, y: 270, w: 180, h: 36, label: 'IPSec: Classical', subtitle: 'OS native lacks PPK', variant: 'danger', fontSize: 11 },
    // Recommendation
    { id: 'rec', x: 200, y: 340, w: 400, h: 36, label: 'For long-lived sensitive data: use WireGuard', variant: 'accent', fontSize: 13 },
  ],
  edges: [
    // q1 fan-out to four client categories
    { path: 'M310,52 L100,100' },
    { path: 'M370,52 L300,100' },
    { path: 'M430,52 L500,100' },
    { path: 'M490,52 L700,100', dashed: true },
    // each category to WG verdict
    { path: 'M100,140 L100,200', primary: true },
    { path: 'M300,140 L300,200', primary: true },
    { path: 'M500,140 L500,200', primary: true },
    { path: 'M700,140 L700,200', primary: true },
    // each WG to IPSec verdict
    { path: 'M100,236 L100,270', dashed: true },
    { path: 'M300,236 L300,270', dashed: true },
    { path: 'M500,236 L500,270', dashed: true },
    { path: 'M700,236 L700,270', dashed: true },
    // converge to recommendation (use WG)
    { path: 'M100,236 L300,340', primary: true },
    { path: 'M300,236 L380,340', primary: true },
    { path: 'M500,236 L420,340', primary: true },
    { path: 'M700,236 L500,340', primary: true },
  ]
}

// 12. pq-safety: PPK Distribution Path (operator click -> wire)
export const pqSafetyPpkDistribution = {
  width: 800, height: 480,
  actorW: 120,
  actors: [
    { label: 'Operator' },
    { label: 'Gateway', primary: true },
    { label: 'PostgreSQL' },
    { label: 'Agent' },
    { label: 'strongSwan' },
  ],
  messages: [
    { from: 0, to: 1, y: 80, label: 'Toggle PQ-Safe + Save' },
    { from: 1, to: 1, y: 110, label: 'generateIPSecPPK()  ->  id + 256-bit secret' },
    { from: 1, to: 1, y: 134, label: 'EncryptKey(secret)  ->  AES-256-GCM ciphertext' },
    { from: 1, to: 2, y: 160, label: 'INSERT pq_safe=true, ppk_id, ppk_secret_encrypted' },
    { from: 2, to: 1, y: 184, label: 'OK', dashed: true },
    { from: 0, to: 1, y: 226, label: 'Start Interface' },
    { from: 1, to: 2, y: 248, label: 'SELECT ipsec_interfaces' },
    { from: 2, to: 1, y: 270, label: 'row + encrypted PPK', dashed: true },
    { from: 1, to: 1, y: 296, label: 'DecryptWithAnyAgentKey()  ->  cleartext hex' },
    { from: 1, to: 3, y: 322, label: 'WSS ipsec_start_interface { ppk_id, ppk_secret }' },
    { from: 3, to: 3, y: 352, label: 'writeSecret() ppk { id; secret = 0x... }' },
    { from: 3, to: 3, y: 376, label: 'writeAuth() ppk_id; ppk_required = yes' },
    { from: 3, to: 4, y: 408, label: 'swanctl --load-all' },
    { from: 4, to: 4, y: 440, label: 'IKE_AUTH mixes PPK into SK_d (RFC 8784)' },
  ],
  notes: [
    { x: 510, y: 60, w: 280, text: 'Cleartext PPK exists only between decrypt and WSS send' },
    { x: 510, y: 332, w: 280, text: 'Agent renders to /etc/swanctl/conf.d, file present only while interface is up' },
  ]
}
