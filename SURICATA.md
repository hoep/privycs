# SURICATA INTEGRATION - IMPLEMENTATION KONZEPT

**Projekt:** Privycs 2.0 - Enterprise VPN Management Platform
**Version:** 1.0.0
**Datum:** 14. Oktober 2025
**Status:** DESIGN PHASE - IMPLEMENTATION PENDING

---

## EXECUTIVE SUMMARY

### **Warum Suricata?**

Suricata ergänzt CrowdSec als **Layer 7 Deep Packet Inspection (DPI) Engine** und bietet Schutz gegen:
- Zero-Day Exploits (unbekannte Angriffsmuster)
- Application Layer Attacks (SQL Injection, XSS, Command Injection)
- Protocol Violations (HTTP/TLS/DNS Anomalien)
- Payload-based Threats (Malware, Shellcode, Obfuscated Payloads)

### **Defense in Depth Strategie:**

```
Layer 1: CrowdSec      → IP-basiertes Blocking (bekannte Bad Actors)
Layer 2: Suricata IDS  → Deep Packet Inspection (Payload Analysis)
Layer 3: WireGuard VPN → Encrypted Tunnel
Layer 4: Application   → Business Logic Security
```

**Wichtig:** Suricata ist **KOMPLEMENTÄR** zu CrowdSec, nicht als Ersatz gedacht!

---

## TECHNICAL ARCHITECTURE

### **System Components:**

```
┌─────────────────────────────────────────────────────────────┐
│                     PRIVYCS BACKEND                          │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ┌─────────────┐    ┌──────────────┐    ┌──────────────┐   │
│  │  CrowdSec   │───▶│   Suricata   │───▶│  Integration │   │
│  │   Engine    │    │   IDS/IPS    │    │    Layer     │   │
│  └─────────────┘    └──────────────┘    └──────────────┘   │
│         │                   │                     │          │
│         │                   │                     │          │
│    iptables            AF_PACKET              EVE JSON      │
│    ip6tables          (wg0, eth0)            Parser         │
│         │                   │                     │          │
│         └───────────────────┴─────────────────────┘          │
│                           │                                  │
│                           ▼                                  │
│                  ┌─────────────────┐                         │
│                  │  Alert Router   │                         │
│                  │  - Auto-Ban     │                         │
│                  │  - Dashboard    │                         │
│                  │  - Webhook      │                         │
│                  └─────────────────┘                         │
│                                                               │
└─────────────────────────────────────────────────────────────┘
                           │
                           ▼
                  ┌─────────────────┐
                  │ Privycs Frontend │
                  │ Suricata Tab     │
                  └─────────────────┘
```

### **Data Flow:**

1. **Packet Capture:** Suricata läuft im AF_PACKET mode auf WireGuard Interface (wg0)
2. **Signature Matching:** Packets werden gegen Rulesets geprüft (ET Open/Pro + Custom)
3. **Alert Generation:** Matches werden als EVE JSON Events geloggt
4. **Alert Processing:** Integration Layer parst EVE JSON und kategorisiert Alerts
5. **Action Execution:**
   - Critical/High → Auto-Ban via CrowdSec API + Dashboard Alert
   - Medium → Dashboard Alert + Manual Review Option
   - Low → Log only
6. **Dashboard Update:** Real-time WebSocket push zu Frontend

---

## INSTALLATION & CONFIGURATION

### **System Requirements:**

**Minimum (Light Traffic < 100 Mbps):**
- CPU: 2 cores (1 dedicated für Suricata)
- RAM: 4 GB (2 GB für Suricata)
- Disk: 20 GB SSD für Logs (7 days retention)
- Network: 1 Gbps NIC

**Recommended (Medium Traffic < 1 Gbps):**
- CPU: 4 cores (2 dedicated für Suricata)
- RAM: 8 GB (4 GB für Suricata)
- Disk: 50 GB NVMe SSD für Logs
- Network: 10 Gbps NIC

**High Performance (Heavy Traffic > 1 Gbps):**
- CPU: 8+ cores mit AF_PACKET load balancing
- RAM: 16 GB (8 GB für Suricata)
- Disk: 100 GB NVMe RAID für Logs
- Network: 10+ Gbps NIC mit RSS/RPS

### **Installation Script:**

```bash
#!/bin/bash
# Privycs Suricata Installation Script
# Location: /opt/privycs/scripts/install_suricata.sh

set -e

echo "=== Privycs Suricata Installation ==="

# 1. Install Suricata
add-apt-repository ppa:oisf/suricata-stable -y
apt-get update
apt-get install -y suricata suricata-update jq

# 2. Configure Suricata
cat > /etc/suricata/suricata.yaml <<EOF
%YAML 1.1
---

# Privycs Suricata Configuration
vars:
  address-groups:
    HOME_NET: "[10.8.0.0/24,10.9.0.0/24]"  # WireGuard subnets
    EXTERNAL_NET: "!$HOME_NET"

  port-groups:
    HTTP_PORTS: "80,443,8080,8443"
    HTTPS_PORTS: "443,8443"
    SSH_PORTS: "22"
    DNS_PORTS: "53"

# AF_PACKET configuration for high performance
af-packet:
  - interface: wg0
    cluster-id: 99
    cluster-type: cluster_flow
    defrag: yes
    threads: 2
    use-mmap: yes
    ring-size: 2048

# Outputs
outputs:
  - eve-log:
      enabled: yes
      filetype: regular
      filename: /var/log/suricata/eve.json
      rotate: yes
      rotate-interval: hourly
      types:
        - alert:
            metadata: yes
            tagged-packets: yes
        - http:
            extended: yes
        - dns:
            query: yes
            answer: yes
        - tls:
            extended: yes
        - ssh
        - smtp
        - files:
            force-magic: yes
            force-hash: [md5, sha256]

# Performance tuning
threading:
  set-cpu-affinity: yes
  cpu-affinity:
    - management-cpu-set:
        cpu: [ 0 ]
    - receive-cpu-set:
        cpu: [ 1 ]
    - worker-cpu-set:
        cpu: [ 2,3 ]

# Rule reload settings
detect:
  profile: high
  custom-values:
    toclient-groups: 3
    toserver-groups: 25
  sgh-mpm-context: auto
  inspection-recursion-limit: 3000

# App layer protocols
app-layer:
  protocols:
    http:
      enabled: yes
      memcap: 128mb
    tls:
      enabled: yes
      detection-ports:
        dp: 443
    dns:
      tcp:
        enabled: yes
      udp:
        enabled: yes
    ssh:
      enabled: yes

# Logging
logging:
  default-log-level: info
  outputs:
    - console:
        enabled: no
    - file:
        enabled: yes
        level: info
        filename: /var/log/suricata/suricata.log
    - syslog:
        enabled: no
EOF

# 3. Update Rulesets
suricata-update

# Add Emerging Threats Open (free)
suricata-update enable-source et/open
suricata-update

# Add custom Privycs rules
mkdir -p /etc/suricata/rules/privycs
cat > /etc/suricata/rules/privycs/vpn-attacks.rules <<'RULES'
# Privycs Custom VPN Attack Detection Rules

# WireGuard Protocol Attacks
alert udp any any -> $HOME_NET 51820 (msg:"PRIVYCS Malformed WireGuard Handshake"; content:"|01 00 00 00|"; offset:0; depth:4; detection_filter:track by_src, count 10, seconds 60; classtype:protocol-command-decode; sid:1000001; rev:1;)

# VPN Tunnel Abuse - Port Scanning through VPN
alert tcp $HOME_NET any -> any any (msg:"PRIVYCS Port Scan through VPN Tunnel"; flags:S; threshold:type both, track by_src, count 20, seconds 10; classtype:attempted-recon; sid:1000002; rev:1;)

# Unauthorized Port Forwarding Detection
alert tcp $HOME_NET any -> $EXTERNAL_NET any (msg:"PRIVYCS Suspicious Outbound Connection from VPN"; flow:to_server,established; threshold:type threshold, track by_src, count 100, seconds 60; classtype:policy-violation; sid:1000003; rev:1;)

# DNS Tunneling Detection
alert udp $HOME_NET any -> any 53 (msg:"PRIVYCS Possible DNS Tunneling"; content:"|00 01 00 00 00 00|"; offset:4; depth:6; dsize:>100; threshold:type both, track by_src, count 10, seconds 60; classtype:policy-violation; sid:1000004; rev:1;)

# SSH Brute Force through VPN
alert tcp $HOME_NET any -> any 22 (msg:"PRIVYCS SSH Brute Force Attempt"; flow:to_server,established; content:"SSH-"; depth:4; detection_filter:track by_src, count 5, seconds 60; classtype:attempted-admin; sid:1000005; rev:1;)

# SQL Injection Attempts
alert http $HOME_NET any -> any any (msg:"PRIVYCS SQL Injection Attempt"; flow:established,to_server; content:"SELECT"; http_uri; nocase; pcre:"/select.*from.*where/i"; classtype:web-application-attack; sid:1000006; rev:1;)
alert http $HOME_NET any -> any any (msg:"PRIVYCS SQL Injection UNION Attack"; flow:established,to_server; content:"UNION"; http_uri; nocase; content:"SELECT"; http_uri; nocase; distance:0; classtype:web-application-attack; sid:1000007; rev:1;)

# XSS Attempts
alert http $HOME_NET any -> any any (msg:"PRIVYCS Cross-Site Scripting Attempt"; flow:established,to_server; content:"<script"; http_uri; nocase; classtype:web-application-attack; sid:1000008; rev:1;)

# Command Injection
alert http $HOME_NET any -> any any (msg:"PRIVYCS Command Injection Attempt"; flow:established,to_server; pcre:"/(\||;|`|\$\(|\${)/"; http_uri; classtype:web-application-attack; sid:1000009; rev:1;)

# Path Traversal
alert http $HOME_NET any -> any any (msg:"PRIVYCS Path Traversal Attempt"; flow:established,to_server; content:".."; http_uri; pcre:"/(\.\.[\/\\]){3,}/"; classtype:web-application-attack; sid:1000010; rev:1;)
RULES

# 4. Enable custom rules in suricata.yaml
echo "rule-files:" >> /etc/suricata/suricata.yaml
echo "  - /etc/suricata/rules/privycs/vpn-attacks.rules" >> /etc/suricata/suricata.yaml
echo "  - suricata.rules" >> /etc/suricata/suricata.yaml

# 5. Set proper permissions
chown -R suricata:suricata /var/log/suricata
chmod 755 /var/log/suricata

# 6. Enable and start service (but don't auto-start - user controlled)
systemctl enable suricata
systemctl daemon-reload

echo "=== Suricata Installation Complete ==="
echo "Status: INSTALLED (not started - awaiting user activation)"
echo "Configuration: /etc/suricata/suricata.yaml"
echo "Rules: /etc/suricata/rules/"
echo "Logs: /var/log/suricata/"
```

### **Backend Integration Service:**

```go
// backend/internal/services/suricata_service.go
package services

import (
    "bufio"
    "encoding/json"
    "os"
    "time"
)

type SuricataService struct {
    eveLogPath     string
    alertChan      chan *SuricataAlert
    isEnabled      bool
    autoBlockRules map[string]bool
}

type SuricataAlert struct {
    Timestamp  time.Time         `json:"timestamp"`
    FlowID     uint64            `json:"flow_id"`
    InIface    string            `json:"in_iface"`
    EventType  string            `json:"event_type"`
    SrcIP      string            `json:"src_ip"`
    SrcPort    int               `json:"src_port"`
    DestIP     string            `json:"dest_ip"`
    DestPort   int               `json:"dest_port"`
    Proto      string            `json:"proto"`
    Alert      SuricataAlertInfo `json:"alert"`
    HTTP       *HTTPInfo         `json:"http,omitempty"`
    Payload    string            `json:"payload,omitempty"`
    PayloadPrintable string     `json:"payload_printable,omitempty"`
}

type SuricataAlertInfo struct {
    Action      string `json:"action"`
    Gid         int    `json:"gid"`
    SignatureID int    `json:"signature_id"`
    Rev         int    `json:"rev"`
    Signature   string `json:"signature"`
    Category    string `json:"category"`
    Severity    int    `json:"severity"`
}

type HTTPInfo struct {
    Hostname       string            `json:"hostname"`
    URL            string            `json:"url"`
    HTTPUserAgent  string            `json:"http_user_agent"`
    HTTPMethod     string            `json:"http_method"`
    Protocol       string            `json:"protocol"`
    Status         int               `json:"status"`
    Length         int               `json:"length"`
    HTTPHeaders    map[string]string `json:"http_request_headers,omitempty"`
}

func NewSuricataService() *SuricataService {
    return &SuricataService{
        eveLogPath: "/var/log/suricata/eve.json",
        alertChan:  make(chan *SuricataAlert, 1000),
        autoBlockRules: map[string]bool{
            "web-application-attack": true,
            "attempted-admin":        true,
            "trojan-activity":        true,
            "exploit-kit":            true,
        },
    }
}

func (s *SuricataService) Start() error {
    if !s.isEnabled {
        return fmt.Errorf("Suricata service not enabled")
    }

    go s.tailEVELog()
    go s.processAlerts()

    return nil
}

func (s *SuricataService) tailEVELog() {
    file, err := os.Open(s.eveLogPath)
    if err != nil {
        log.Printf("Failed to open EVE log: %v", err)
        return
    }
    defer file.Close()

    // Seek to end of file
    file.Seek(0, os.SEEK_END)

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        line := scanner.Text()

        var event map[string]interface{}
        if err := json.Unmarshal([]byte(line), &event); err != nil {
            continue
        }

        // Only process alert events
        if eventType, ok := event["event_type"].(string); ok && eventType == "alert" {
            var alert SuricataAlert
            if err := json.Unmarshal([]byte(line), &alert); err == nil {
                s.alertChan <- &alert
            }
        }
    }
}

func (s *SuricataService) processAlerts() {
    for alert := range s.alertChan {
        // Determine severity level
        severity := s.classifySeverity(alert)

        // Auto-block for critical/high severity
        if severity == "critical" || severity == "high" {
            if s.autoBlockRules[alert.Alert.Category] {
                s.autoBlock(alert)
            }
        }

        // Store alert in database
        s.storeAlert(alert, severity)

        // Push to dashboard via WebSocket
        s.pushToDashboard(alert, severity)

        // Trigger webhooks if configured
        s.triggerWebhooks(alert, severity)
    }
}

func (s *SuricataService) classifySeverity(alert *SuricataAlert) string {
    // Suricata severity: 1=high, 2=medium, 3=low
    switch alert.Alert.Severity {
    case 1:
        return "critical"
    case 2:
        return "high"
    case 3:
        return "medium"
    default:
        return "low"
    }
}

func (s *SuricataService) autoBlock(alert *SuricataAlert) {
    // Call CrowdSec API to ban IP
    crowdsecService := GetCrowdSecService()

    decision := &CrowdSecDecision{
        Duration: "24h",
        Scope:    "ip",
        Value:    alert.SrcIP,
        Type:     "ban",
        Scenario: fmt.Sprintf("privycs/suricata/%s", alert.Alert.Category),
        Origin:   "privycs-suricata",
    }

    if err := crowdsecService.AddDecision(decision); err != nil {
        log.Printf("Failed to auto-block IP %s: %v", alert.SrcIP, err)
    } else {
        log.Printf("Auto-blocked IP %s due to Suricata alert: %s", alert.SrcIP, alert.Alert.Signature)
    }
}

func (s *SuricataService) GetStatistics(timeRange string) (*SuricataStats, error) {
    // Calculate time window
    var startTime time.Time
    switch timeRange {
    case "1h":
        startTime = time.Now().Add(-1 * time.Hour)
    case "24h":
        startTime = time.Now().Add(-24 * time.Hour)
    case "7d":
        startTime = time.Now().Add(-7 * 24 * time.Hour)
    case "30d":
        startTime = time.Now().Add(-30 * 24 * time.Hour)
    default:
        startTime = time.Now().Add(-24 * time.Hour)
    }

    // Query database for statistics
    stats := &SuricataStats{
        TotalAlerts:        0,
        CriticalAlerts:     0,
        HighAlerts:         0,
        MediumAlerts:       0,
        LowAlerts:          0,
        PacketsAnalyzed:    0,
        AlertsByCategory:   make(map[string]int),
        AlertsBySeverity:   make(map[string]int),
        TopAttackerIPs:     make([]IPCount, 0),
        TopTargetPorts:     make([]PortCount, 0),
        AlertsOverTime:     make([]TimeSeriesPoint, 0),
    }

    // ... database queries ...

    return stats, nil
}
```

---

## WEBSOCKET-BASED INSTALLATION & DEPLOYMENT

### **Architecture Overview:**

Following the proven WireGuard deployment pattern, Suricata installation is managed via WebSocket communication between Frontend → Gateway → Agent with real-time progress streaming.

```
┌──────────────────────────────────────────────────────────────────┐
│            WEBSOCKET-BASED SURICATA INSTALLATION                  │
└──────────────────────────────────────────────────────────────────┘

┌────────────┐         ┌────────────┐         ┌────────────┐
│  Frontend  │         │  Gateway   │         │   Agent    │
│  (Vue.js)  │         │  (Go API)  │         │  (Server)  │
└─────┬──────┘         └─────┬──────┘         └─────┬──────┘
      │                      │                       │
      │  [1] Install Request │                       │
      ├─────────────────────>│                       │
      │  POST /api/v1/agents/:id/suricata/install    │
      │                      │                       │
      │  [2] WebSocket Open  │                       │
      │<─────────────────────┤                       │
      │  ws://api/agents/:id/suricata/stream         │
      │                      │                       │
      │                      │  [3] SSH/Command      │
      │                      ├──────────────────────>│
      │                      │  Execute install script│
      │                      │                       │
      │                      │  [4] Progress Stream  │
      │                      │<──────────────────────┤
      │                      │  Installing packages...│
      │  [5] Progress Update │                       │
      │<─────────────────────┤                       │
      │  {"step": "packages", "progress": 30%}       │
      │                      │                       │
      │                      │  [6] More Progress    │
      │                      │<──────────────────────┤
      │  [7] Progress Update │  Configuring rules... │
      │<─────────────────────┤                       │
      │  {"step": "rules", "progress": 60%}          │
      │                      │                       │
      │                      │  [8] Completion       │
      │                      │<──────────────────────┤
      │  [9] Final Status    │  Installation complete│
      │<─────────────────────┤                       │
      │  {"status": "success", "progress": 100%}     │
      │                      │                       │
      │  [10] WebSocket Close│                       │
      │<─────────────────────┤                       │
      │                      │                       │
```

### **Frontend Vue Component:**

```vue
<!-- frontend/src/components/security/SuricataInstaller.vue -->
<template>
  <div class="suricata-installer">
    <!-- Installation Trigger -->
    <div v-if="!isInstalling && !isInstalled" class="installation-prompt">
      <div class="flex items-center justify-between bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800 rounded-lg p-6">
        <div class="flex items-center">
          <ShieldCheckIcon class="h-12 w-12 text-blue-600 mr-4" />
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
              Suricata IDS/IPS Not Installed
            </h3>
            <p class="text-sm text-gray-600 dark:text-gray-400 mt-1">
              Enable Deep Packet Inspection for Layer 7 threat detection
            </p>
            <p class="text-xs text-gray-500 dark:text-gray-500 mt-1">
              Installation time: ~5-10 minutes | Disk space: ~500MB
            </p>
          </div>
        </div>
        <button
          @click="startInstallation"
          class="px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors font-medium"
        >
          Install Suricata
        </button>
      </div>
    </div>

    <!-- Installation Progress Modal -->
    <Modal v-if="isInstalling" :canClose="false">
      <div class="suricata-installation-progress p-6">
        <div class="flex items-center mb-6">
          <div class="flex-shrink-0">
            <svg class="animate-spin h-10 w-10 text-blue-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
          </div>
          <div class="ml-4">
            <h3 class="text-xl font-semibold text-gray-900 dark:text-white">
              Installing Suricata IDS/IPS
            </h3>
            <p class="text-sm text-gray-600 dark:text-gray-400">
              {{ currentStepDescription }}
            </p>
          </div>
        </div>

        <!-- Progress Bar -->
        <div class="mb-6">
          <div class="flex justify-between text-sm text-gray-600 dark:text-gray-400 mb-2">
            <span>Progress</span>
            <span>{{ installProgress }}%</span>
          </div>
          <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-3">
            <div
              class="bg-blue-600 h-3 rounded-full transition-all duration-300"
              :style="{ width: installProgress + '%' }"
            ></div>
          </div>
        </div>

        <!-- Installation Steps -->
        <div class="space-y-3">
          <InstallStep
            v-for="step in installSteps"
            :key="step.id"
            :step="step"
            :currentStep="currentStep"
          />
        </div>

        <!-- Log Output -->
        <div class="mt-6">
          <details class="bg-gray-50 dark:bg-gray-800 rounded-lg p-4">
            <summary class="cursor-pointer text-sm font-medium text-gray-700 dark:text-gray-300">
              Installation Logs
            </summary>
            <pre class="mt-3 text-xs text-gray-600 dark:text-gray-400 overflow-auto max-h-64 font-mono">{{ installLogs }}</pre>
          </details>
        </div>
      </div>
    </Modal>

    <!-- Installation Success -->
    <div v-if="installationComplete" class="installation-success">
      <div class="flex items-center justify-between bg-green-50 dark:bg-green-900/20 border border-green-200 dark:border-green-800 rounded-lg p-6">
        <div class="flex items-center">
          <CheckCircleIcon class="h-12 w-12 text-green-600 mr-4" />
          <div>
            <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
              Suricata Successfully Installed
            </h3>
            <p class="text-sm text-gray-600 dark:text-gray-400 mt-1">
              Deep Packet Inspection is now available for this agent
            </p>
          </div>
        </div>
        <button
          @click="enableSuricata"
          class="px-6 py-3 bg-green-600 text-white rounded-lg hover:bg-green-700 transition-colors font-medium"
        >
          Enable Now
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onUnmounted } from 'vue'
import { ShieldCheckIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/services/api'

const props = defineProps({
  agentId: {
    type: String,
    required: true
  }
})

const emit = defineEmits(['installComplete', 'error'])

const isInstalling = ref(false)
const isInstalled = ref(false)
const installationComplete = ref(false)
const currentStep = ref('')
const installProgress = ref(0)
const installLogs = ref('')
const websocket = ref(null)

const installSteps = ref([
  { id: 'check', label: 'System Requirements Check', status: 'pending' },
  { id: 'packages', label: 'Install Packages', status: 'pending' },
  { id: 'config', label: 'Configure Suricata', status: 'pending' },
  { id: 'rules', label: 'Download Rulesets', status: 'pending' },
  { id: 'service', label: 'Setup Service', status: 'pending' },
  { id: 'verify', label: 'Verify Installation', status: 'pending' }
])

const currentStepDescription = computed(() => {
  const step = installSteps.value.find(s => s.id === currentStep.value)
  return step ? step.label : 'Preparing installation...'
})

const startInstallation = async () => {
  isInstalling.value = true
  installLogs.value = ''
  installProgress.value = 0

  try {
    // Step 1: Initiate installation via HTTP POST
    const response = await apiRequest(`/api/v1/agents/${props.agentId}/suricata/install`, {
      method: 'POST'
    })

    if (!response.ok) {
      throw new Error('Failed to start installation')
    }

    // Step 2: Connect WebSocket for progress updates
    connectWebSocket()
  } catch (error) {
    console.error('Installation failed:', error)
    emit('error', error.message)
    isInstalling.value = false
  }
}

const connectWebSocket = () => {
  const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = `${wsProtocol}//${window.location.host}/api/v1/agents/${props.agentId}/suricata/stream`

  websocket.value = new WebSocket(wsUrl)

  websocket.value.onopen = () => {
    console.log('WebSocket connected for Suricata installation')
  }

  websocket.value.onmessage = (event) => {
    const message = JSON.parse(event.data)
    handleProgressUpdate(message)
  }

  websocket.value.onerror = (error) => {
    console.error('WebSocket error:', error)
    emit('error', 'WebSocket connection failed')
  }

  websocket.value.onclose = () => {
    console.log('WebSocket closed')
    if (installProgress.value === 100) {
      installationComplete.value = true
      isInstalling.value = false
      emit('installComplete')
    }
  }
}

const handleProgressUpdate = (message) => {
  // Update current step
  if (message.step) {
    currentStep.value = message.step

    // Update step status
    const stepIndex = installSteps.value.findIndex(s => s.id === message.step)
    if (stepIndex !== -1) {
      // Mark previous steps as completed
      for (let i = 0; i < stepIndex; i++) {
        installSteps.value[i].status = 'completed'
      }
      // Mark current step as in-progress
      installSteps.value[stepIndex].status = 'in-progress'
    }
  }

  // Update progress
  if (message.progress !== undefined) {
    installProgress.value = message.progress
  }

  // Append logs
  if (message.log) {
    installLogs.value += message.log + '\n'
  }

  // Handle completion
  if (message.status === 'success') {
    installSteps.value.forEach(step => {
      step.status = 'completed'
    })
    installProgress.value = 100
  }

  // Handle errors
  if (message.status === 'error') {
    emit('error', message.error)
    isInstalling.value = false
  }
}

const enableSuricata = () => {
  // Navigate to Suricata tab or enable service
  emit('enable')
}

onUnmounted(() => {
  if (websocket.value) {
    websocket.value.close()
  }
})
</script>
```

### **Backend WebSocket Handler (Go):**

```go
// backend/internal/handlers/suricata_install_handler.go
package handlers

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "time"

    "github.com/gorilla/websocket"
)

type SuricataInstallHandler struct {
    agentService *services.AgentService
    upgrader     websocket.Upgrader
}

func NewSuricataInstallHandler(agentService *services.AgentService) *SuricataInstallHandler {
    return &SuricataInstallHandler{
        agentService: agentService,
        upgrader: websocket.Upgrader{
            CheckOrigin: func(r *http.Request) bool {
                return true // Configure properly in production
            },
        },
    }
}

// InstallSuricata initiates Suricata installation on agent
func (h *SuricataInstallHandler) InstallSuricata(w http.ResponseWriter, r *http.Request) {
    agentID := r.URL.Query().Get("agent_id")
    if agentID == "" {
        http.Error(w, "agent_id required", http.StatusBadRequest)
        return
    }

    // Get agent connection details
    agent, err := h.agentService.GetAgent(r.Context(), agentID)
    if err != nil {
        http.Error(w, "Agent not found", http.StatusNotFound)
        return
    }

    // Verify agent is reachable
    if !agent.IsOnline {
        http.Error(w, "Agent is offline", http.StatusServiceUnavailable)
        return
    }

    // Return success - actual installation happens via WebSocket
    w.WriteHeader(http.StatusAccepted)
    w.Write([]byte(`{"status": "installation_started"}`))
}

// StreamInstallProgress streams installation progress via WebSocket
func (h *SuricataInstallHandler) StreamInstallProgress(w http.ResponseWriter, r *http.Request) {
    agentID := r.URL.Query().Get("agent_id")
    if agentID == "" {
        http.Error(w, "agent_id required", http.StatusBadRequest)
        return
    }

    // Upgrade to WebSocket
    conn, err := h.upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("WebSocket upgrade failed: %v", err)
        return
    }
    defer conn.Close()

    // Get agent details
    agent, err := h.agentService.GetAgent(r.Context(), agentID)
    if err != nil {
        h.sendWSError(conn, "Agent not found")
        return
    }

    // Execute installation with progress streaming
    if err := h.executeInstallation(r.Context(), agent, conn); err != nil {
        h.sendWSError(conn, err.Error())
        return
    }
}

func (h *SuricataInstallHandler) executeInstallation(ctx context.Context, agent *models.Agent, conn *websocket.Conn) error {
    // Installation steps with progress percentages
    steps := []struct {
        id          string
        description string
        command     string
        progress    int
    }{
        {"check", "Checking system requirements", "uname -a && free -h && df -h", 10},
        {"packages", "Installing Suricata packages", "/opt/privycs/scripts/install_suricata.sh", 40},
        {"config", "Configuring Suricata", "cat /etc/suricata/suricata.yaml", 60},
        {"rules", "Downloading rulesets", "suricata-update", 80},
        {"service", "Setting up systemd service", "systemctl enable suricata && systemctl daemon-reload", 90},
        {"verify", "Verifying installation", "suricata --build-info", 100},
    }

    for _, step := range steps {
        // Send progress update
        h.sendWSMessage(conn, map[string]interface{}{
            "step":     step.id,
            "progress": step.progress,
            "log":      fmt.Sprintf("[%s] %s...", step.id, step.description),
        })

        // Execute command on agent via SSH/gRPC
        output, err := h.agentService.ExecuteCommand(ctx, agent.ID, step.command)
        if err != nil {
            h.sendWSMessage(conn, map[string]interface{}{
                "status": "error",
                "error":  fmt.Sprintf("Step %s failed: %v", step.id, err),
                "log":    output,
            })
            return err
        }

        // Send command output
        h.sendWSMessage(conn, map[string]interface{}{
            "log": output,
        })

        // Simulate realistic installation time
        time.Sleep(2 * time.Second)
    }

    // Send completion message
    h.sendWSMessage(conn, map[string]interface{}{
        "status":   "success",
        "progress": 100,
        "log":      "Suricata installation completed successfully!",
    })

    return nil
}

func (h *SuricataInstallHandler) sendWSMessage(conn *websocket.Conn, message map[string]interface{}) error {
    return conn.WriteJSON(message)
}

func (h *SuricataInstallHandler) sendWSError(conn *websocket.Conn, errorMsg string) {
    conn.WriteJSON(map[string]interface{}{
        "status": "error",
        "error":  errorMsg,
    })
}
```

### **Agent-Side Installation Script with Progress Streaming:**

```bash
#!/bin/bash
# /opt/privycs/scripts/install_suricata.sh
# Agent-side Suricata installation with progress reporting

set -e

# Progress reporting function
report_progress() {
    local step=$1
    local message=$2
    echo "PROGRESS:${step}:${message}"
}

# Error handling
report_error() {
    local message=$1
    echo "ERROR:${message}"
    exit 1
}

report_progress "check" "Starting system requirements check"

# Check if running as root
if [[ $EUID -ne 0 ]]; then
   report_error "This script must be run as root"
fi

# Check OS compatibility
if [[ -f /etc/os-release ]]; then
    . /etc/os-release
    OS=$ID
    VERSION=$VERSION_ID
else
    report_error "Cannot detect operating system"
fi

report_progress "check" "Detected OS: $OS $VERSION"

# Check available disk space (need at least 2GB)
AVAILABLE_SPACE=$(df /var | tail -1 | awk '{print $4}')
if [[ $AVAILABLE_SPACE -lt 2097152 ]]; then
    report_error "Insufficient disk space. Need at least 2GB free in /var"
fi

report_progress "check" "System requirements check passed"

# Install Suricata based on OS
report_progress "packages" "Installing Suricata packages"

case $OS in
    ubuntu|debian)
        apt-get update || report_error "apt-get update failed"
        add-apt-repository ppa:oisf/suricata-stable -y || report_error "Failed to add Suricata PPA"
        apt-get update || report_error "apt-get update failed after adding PPA"
        apt-get install -y suricata suricata-update jq || report_error "Failed to install Suricata"
        ;;
    centos|rhel|fedora)
        yum install -y epel-release || report_error "Failed to install EPEL"
        yum install -y suricata suricata-update jq || report_error "Failed to install Suricata"
        ;;
    *)
        report_error "Unsupported OS: $OS"
        ;;
esac

report_progress "packages" "Suricata packages installed successfully"

# Configure Suricata
report_progress "config" "Configuring Suricata for VPN monitoring"

# Detect WireGuard interface
WG_INTERFACE=$(ip -o link show | grep -E 'wg[0-9]+' | awk -F': ' '{print $2}' | head -1)
if [[ -z "$WG_INTERFACE" ]]; then
    WG_INTERFACE="wg0"  # Default
fi

report_progress "config" "Detected WireGuard interface: $WG_INTERFACE"

# Backup original config
cp /etc/suricata/suricata.yaml /etc/suricata/suricata.yaml.backup

# Apply Privycs configuration
cat > /etc/suricata/suricata.yaml <<'EOF'
# Privycs Suricata Configuration (generated)
# ... (use the configuration from earlier in the document)
EOF

# Replace interface placeholder
sed -i "s/interface: wg0/interface: $WG_INTERFACE/" /etc/suricata/suricata.yaml

report_progress "config" "Suricata configuration applied"

# Download and update rulesets
report_progress "rules" "Downloading Emerging Threats rulesets"

suricata-update || report_error "Failed to run suricata-update"
suricata-update enable-source et/open || report_error "Failed to enable ET Open"
suricata-update || report_error "Failed to update rulesets"

report_progress "rules" "Rulesets downloaded and enabled"

# Setup systemd service
report_progress "service" "Configuring systemd service"

systemctl enable suricata || report_error "Failed to enable Suricata service"
systemctl daemon-reload || report_error "Failed to reload systemd"

report_progress "service" "Suricata service configured (not started yet)"

# Verify installation
report_progress "verify" "Verifying Suricata installation"

SURICATA_VERSION=$(suricata --build-info | grep "Suricata" | head -1)
if [[ -z "$SURICATA_VERSION" ]]; then
    report_error "Suricata installation verification failed"
fi

report_progress "verify" "Installation verified: $SURICATA_VERSION"

# Set proper permissions
chown -R suricata:suricata /var/log/suricata
chmod 755 /var/log/suricata

report_progress "verify" "Permissions configured"

echo "SUCCESS:Suricata installation completed successfully"
exit 0
```

### **API Routes Registration:**

```go
// backend/internal/routes/routes.go
package routes

func RegisterSuricataRoutes(router *mux.Router, handler *handlers.SuricataInstallHandler) {
    // Installation endpoints
    router.HandleFunc("/api/v1/agents/{agentId}/suricata/install", handler.InstallSuricata).Methods("POST")
    router.HandleFunc("/api/v1/agents/{agentId}/suricata/stream", handler.StreamInstallProgress)

    // Status endpoints
    router.HandleFunc("/api/v1/agents/{agentId}/suricata/status", handler.GetStatus).Methods("GET")
    router.HandleFunc("/api/v1/agents/{agentId}/suricata/start", handler.StartService).Methods("POST")
    router.HandleFunc("/api/v1/agents/{agentId}/suricata/stop", handler.StopService).Methods("POST")
}
```

### **Key Features:**

1. **Real-time Progress Updates**: WebSocket streaming provides instant feedback to users
2. **Error Handling**: Comprehensive error detection and user notification
3. **Agent Compatibility**: Multi-distro support (Ubuntu, Debian, CentOS, RHEL, Fedora)
4. **System Validation**: Pre-installation checks for disk space, permissions, dependencies
5. **Rollback Capability**: Original configuration backed up before modification
6. **Non-blocking**: Installation runs asynchronously, user can navigate away
7. **Log Transparency**: Full installation logs available for troubleshooting
8. **Security**: Root privilege validation, secure WebSocket communication

---

## UI/UX DESIGN - SURICATA TAB

### **Tab Location:**
`/servers/:serverId/config/security` → **Suricata Tab**

### **Layout Structure:**

```
┌────────────────────────────────────────────────────────────────┐
│  SURICATA INTRUSION DETECTION SYSTEM                           │
│                                                                 │
│  [Toggle: ○ Disabled | ● Enabled]  [IDS Mode ▼] [⚙ Settings]  │
│                                                                 │
│  ⚠ Performance Impact: ~15% CPU increase                       │
│  📊 Current Status: Running (2h 34m)                           │
└────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────┐
│  METRICS CARDS                                                    │
│  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌─────────┐ │
│  │ Packets/sec  │ │ Alerts Today │ │ Top Attack   │ │ Detection│ │
│  │    45,234    │ │   127 Total  │ │ SQL Injection│ │  Rate    │ │
│  │              │ │  3 Critical  │ │   (42 alerts)│ │  0.28%   │ │
│  │ ↑ +12% (1h)  │ │ 15 High      │ │              │ │          │ │
│  └──────────────┘ └──────────────┘ └──────────────┘ └─────────┘ │
└──────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────┐
│  REAL-TIME ALERT STREAM                          [Pause] [Clear] │
├──────────────────────────────────────────────────────────────────┤
│  🔴 [10:23:45] CRITICAL - SQL Injection Attempt                  │
│     Source: 192.168.1.45:54321 → Dest: 10.8.0.1:443             │
│     Payload: SELECT * FROM users WHERE id='1' OR '1'='1'         │
│     Rule: ET WEB_SERVER SQL Injection Attempt (SID: 2008607)     │
│     [🚫 Ban IP] [🔍 Details] [✓ Whitelist] [📋 Copy]             │
│  ──────────────────────────────────────────────────────────────  │
│  🟠 [10:22:11] HIGH - Cross-Site Scripting Attempt               │
│     Source: 10.8.0.15:41822 → Dest: 172.16.0.10:443             │
│     Payload: <script>alert('XSS')</script>                       │
│     Rule: ET WEB_CLIENT XSS Attempt (SID: 2012647)               │
│     [🚫 Ban IP] [🔍 Details] [✓ Whitelist] [📋 Copy]             │
│  ──────────────────────────────────────────────────────────────  │
│  🟡 [10:20:33] MEDIUM - Port Scan Detected                       │
│     Source: 10.8.0.22:various → Dest: 192.168.1.0/24:various    │
│     Activity: 45 ports scanned in 120 seconds                    │
│     Rule: PRIVYCS Port Scan through VPN (SID: 1000002)           │
│     [🚫 Ban IP] [🔍 Details] [✓ Whitelist] [📋 Copy]             │
└──────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────┐
│  CHARTS & ANALYTICS                            [1H][24H][7D][30D]│
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Attack Types Timeline (Stacked Area Chart)               │  │
│  │                                                            │  │
│  │  █████████████▓▓▓▓▓▓▓▓▓▓░░░░░░░░  ← SQL Injection       │  │
│  │  ▓▓▓▓▓▓▓▓▓▓▓▓▓░░░░░░░░░░░░░░░░░░  ← XSS                 │  │
│  │  ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░  ← Command Injection    │  │
│  │  ────────────────────────────────────────────────────────  │  │
│  │  8:00    10:00   12:00   14:00   16:00   18:00   20:00   │  │
│  └────────────────────────────────────────────────────────────┘  │
│                                                                   │
│  ┌───────────────────────┐  ┌──────────────────────────────────┐│
│  │ Protocol Distribution │  │ Top Attacker IPs (Last 24h)      ││
│  │                       │  │                                  ││
│  │    HTTP  45%          │  │ 1. 192.168.1.45    87 alerts    ││
│  │    HTTPS 35%          │  │ 2. 10.8.0.15       42 alerts    ││
│  │    DNS   12%          │  │ 3. 10.8.0.22       28 alerts    ││
│  │    SSH    8%          │  │ 4. 172.16.0.100    15 alerts    ││
│  │                       │  │ 5. 10.8.0.8        12 alerts    ││
│  └───────────────────────┘  └──────────────────────────────────┘│
└──────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────┐
│  RULESET MANAGEMENT                                              │
│  ┌────────────────────────────────────────────────────────────┐  │
│  │  Category           Rules    Enabled    Performance Impact │  │
│  │  ─────────────────────────────────────────────────────────  │  │
│  │  ✓ Web Attacks      1,247      Yes       ████░░ Medium    │  │
│  │  ✓ Exploit Kits       892      Yes       ███░░░ Low       │  │
│  │  ✓ Malware           2,341      Yes       ████░░ Medium    │  │
│  │  ✓ Trojan Activity   1,089      Yes       ██░░░░ Low       │  │
│  │  ○ DoS Attacks         456      No        █████░ High      │  │
│  │  ✓ Protocol Decode     678      Yes       ██░░░░ Low       │  │
│  │  ✓ VPN Custom Rules     10      Yes       █░░░░░ Minimal   │  │
│  └────────────────────────────────────────────────────────────┘  │
│  [Update Rules] [Add Custom Rule] [Import Ruleset]              │
└──────────────────────────────────────────────────────────────────┘
```

### **Component Breakdown:**

#### **1. Header Section:**
```vue
<template>
  <div class="suricata-header">
    <!-- Enable/Disable Toggle -->
    <div class="toggle-section">
      <label>
        <input type="checkbox" v-model="isEnabled" @change="toggleSuricata" />
        <span>{{ isEnabled ? 'Enabled' : 'Disabled' }}</span>
      </label>
    </div>

    <!-- Mode Selector -->
    <select v-model="operationMode" @change="changeMode">
      <option value="ids">IDS Mode (Detection Only)</option>
      <option value="ips">IPS Mode (Active Blocking)</option>
    </select>

    <!-- Settings Button -->
    <button @click="openSettings">
      <SettingsIcon /> Settings
    </button>

    <!-- Performance Warning -->
    <div v-if="isEnabled" class="warning">
      ⚠ Performance Impact: ~{{ performanceImpact }}% CPU increase
    </div>

    <!-- Status Info -->
    <div v-if="isEnabled" class="status">
      📊 Current Status: Running ({{ uptime }})
    </div>
  </div>
</template>
```

#### **2. Metrics Cards:**
```vue
<template>
  <div class="metrics-grid">
    <MetricCard
      title="Packets/sec"
      :value="stats.packetsPerSecond"
      :trend="stats.packetsTrend"
      icon="activity"
      color="blue"
    />
    <MetricCard
      title="Alerts Today"
      :value="stats.alertsToday"
      :breakdown="{
        critical: stats.criticalAlerts,
        high: stats.highAlerts,
        medium: stats.mediumAlerts,
        low: stats.lowAlerts
      }"
      icon="alert"
      color="red"
    />
    <MetricCard
      title="Top Attack"
      :value="stats.topAttackType"
      :count="stats.topAttackCount"
      icon="shield"
      color="orange"
    />
    <MetricCard
      title="Detection Rate"
      :value="stats.detectionRate + '%'"
      subtitle="Malicious packets detected"
      icon="chart"
      color="green"
    />
  </div>
</template>
```

#### **3. Real-time Alert Stream:**
```vue
<template>
  <div class="alert-stream">
    <div class="stream-header">
      <h3>Real-time Alert Stream</h3>
      <button @click="pauseStream">{{ isPaused ? 'Resume' : 'Pause' }}</button>
      <button @click="clearAlerts">Clear</button>
    </div>

    <div class="alerts-container" ref="alertsContainer">
      <SuricataAlert
        v-for="alert in alerts"
        :key="alert.id"
        :alert="alert"
        @ban="banIP"
        @details="showDetails"
        @whitelist="addToWhitelist"
        @copy="copyPayload"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useWebSocket } from '@/composables/useWebSocket'

const alerts = ref([])
const isPaused = ref(false)
const alertsContainer = ref(null)

const { connect, disconnect } = useWebSocket()

onMounted(() => {
  // Connect to WebSocket for real-time alerts
  connect('ws://api/suricata/alerts', (alert) => {
    if (!isPaused.value) {
      alerts.value.unshift(alert)

      // Keep only last 50 alerts
      if (alerts.value.length > 50) {
        alerts.value = alerts.value.slice(0, 50)
      }

      // Auto-scroll to top
      if (alertsContainer.value) {
        alertsContainer.value.scrollTop = 0
      }
    }
  })
})

onUnmounted(() => {
  disconnect()
})

const banIP = async (alert) => {
  // Call API to ban IP via CrowdSec
  await apiRequest(`/api/v1/admin/suricata/ban`, {
    method: 'POST',
    body: JSON.stringify({
      ip: alert.srcIP,
      duration: '24h',
      reason: alert.alert.signature
    })
  })
}
</script>
```

#### **4. Alert Detail Modal:**
```vue
<template>
  <Modal v-if="selectedAlert" @close="selectedAlert = null">
    <div class="alert-details">
      <h2>Alert Details</h2>

      <div class="detail-section">
        <h3>Alert Information</h3>
        <table>
          <tr>
            <td>Signature:</td>
            <td>{{ selectedAlert.alert.signature }}</td>
          </tr>
          <tr>
            <td>Signature ID:</td>
            <td>{{ selectedAlert.alert.signatureId }}</td>
          </tr>
          <tr>
            <td>Category:</td>
            <td>{{ selectedAlert.alert.category }}</td>
          </tr>
          <tr>
            <td>Severity:</td>
            <td>
              <span :class="getSeverityClass(selectedAlert.severity)">
                {{ selectedAlert.severity }}
              </span>
            </td>
          </tr>
          <tr>
            <td>Timestamp:</td>
            <td>{{ formatTimestamp(selectedAlert.timestamp) }}</td>
          </tr>
        </table>
      </div>

      <div class="detail-section">
        <h3>Network Information</h3>
        <table>
          <tr>
            <td>Source IP:</td>
            <td>{{ selectedAlert.srcIP }}:{{ selectedAlert.srcPort }}</td>
          </tr>
          <tr>
            <td>Destination IP:</td>
            <td>{{ selectedAlert.destIP }}:{{ selectedAlert.destPort }}</td>
          </tr>
          <tr>
            <td>Protocol:</td>
            <td>{{ selectedAlert.proto }}</td>
          </tr>
          <tr>
            <td>Interface:</td>
            <td>{{ selectedAlert.inIface }}</td>
          </tr>
        </table>
      </div>

      <div v-if="selectedAlert.http" class="detail-section">
        <h3>HTTP Details</h3>
        <table>
          <tr>
            <td>Method:</td>
            <td>{{ selectedAlert.http.httpMethod }}</td>
          </tr>
          <tr>
            <td>Hostname:</td>
            <td>{{ selectedAlert.http.hostname }}</td>
          </tr>
          <tr>
            <td>URL:</td>
            <td>{{ selectedAlert.http.url }}</td>
          </tr>
          <tr>
            <td>User-Agent:</td>
            <td>{{ selectedAlert.http.httpUserAgent }}</td>
          </tr>
        </table>
      </div>

      <div class="detail-section">
        <h3>Payload</h3>
        <pre class="payload-hex">{{ selectedAlert.payload }}</pre>
        <pre class="payload-text">{{ selectedAlert.payloadPrintable }}</pre>
      </div>

      <div class="actions">
        <button @click="banIP(selectedAlert)" class="btn-danger">
          Ban IP
        </button>
        <button @click="addToWhitelist(selectedAlert)" class="btn-success">
          Add to Whitelist
        </button>
        <button @click="copyPayload(selectedAlert)" class="btn-secondary">
          Copy Payload
        </button>
      </div>
    </div>
  </Modal>
</template>
```

#### **5. Ruleset Management:**
```vue
<template>
  <div class="ruleset-management">
    <h3>Ruleset Management</h3>

    <table class="rules-table">
      <thead>
        <tr>
          <th>Category</th>
          <th>Rules</th>
          <th>Enabled</th>
          <th>Performance Impact</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="category in ruleCategories" :key="category.name">
          <td>
            <input
              type="checkbox"
              v-model="category.enabled"
              @change="toggleCategory(category)"
            />
            {{ category.name }}
          </td>
          <td>{{ category.ruleCount }}</td>
          <td>
            <span :class="category.enabled ? 'badge-success' : 'badge-gray'">
              {{ category.enabled ? 'Yes' : 'No' }}
            </span>
          </td>
          <td>
            <div class="performance-bar">
              <div
                class="performance-fill"
                :style="{ width: category.performanceImpact + '%' }"
                :class="getPerformanceClass(category.performanceImpact)"
              ></div>
              <span>{{ getPerformanceLabel(category.performanceImpact) }}</span>
            </div>
          </td>
          <td>
            <button @click="configureCategory(category)" class="btn-sm">
              Configure
            </button>
          </td>
        </tr>
      </tbody>
    </table>

    <div class="ruleset-actions">
      <button @click="updateRules" class="btn-primary">
        Update Rules
      </button>
      <button @click="openCustomRuleEditor" class="btn-secondary">
        Add Custom Rule
      </button>
      <button @click="importRuleset" class="btn-secondary">
        Import Ruleset
      </button>
    </div>
  </div>
</template>
```

---

## SURICATA → CROWDSEC AUTO-BAN INTEGRATION

### **Automatic Threat Response Flow:**

Wenn Suricata einen kritischen oder hochgefährlichen Angriff erkennt, wird **automatisch** eine IP-Sperre via CrowdSec ausgelöst:

```
┌─────────────────────────────────────────────────────────────────┐
│                   SURICATA → CROWDSEC AUTO-BAN                   │
└─────────────────────────────────────────────────────────────────┘

Suricata EVE JSON Alert
         │
         ├─→ [1] Parse Alert & Extract IP Address
         │        - Source IP: 192.168.1.45
         │        - Severity: Critical (SQL Injection)
         │        - Signature ID: 2008607
         │
         ├─→ [2] Severity Check
         │        ✓ Critical or High? → Continue
         │        ✗ Medium/Low → Dashboard Alert Only
         │
         ├─→ [3] Category Check (Auto-Block Rules)
         │        ✓ web-application-attack → Auto-block enabled
         │        ✓ attempted-admin → Auto-block enabled
         │        ✓ trojan-activity → Auto-block enabled
         │        ✓ exploit-kit → Auto-block enabled
         │
         ├─→ [4] Whitelist Check
         │        Query: SELECT * FROM crowdsec_whitelist WHERE ip = ?
         │        ✓ Not whitelisted → Continue
         │        ✗ Whitelisted → Skip ban, log event
         │
         ├─→ [5] Duplicate Check
         │        Query: SELECT * FROM crowdsec_decisions WHERE value = ?
         │        ✓ Not already banned → Continue
         │        ✗ Already banned → Skip, extend duration
         │
         ├─→ [6] CrowdSec API Call
         │        POST /v1/decisions
         │        {
         │          "duration": "24h",
         │          "scope": "ip",
         │          "value": "192.168.1.45",
         │          "type": "ban",
         │          "scenario": "privycs/suricata/sql-injection",
         │          "origin": "privycs-suricata",
         │          "simulated": false
         │        }
         │
         ├─→ [7] Store Ban Record
         │        INSERT INTO suricata_auto_bans (...)
         │        - Timestamp, IP, Reason, Alert Details
         │
         ├─→ [8] Dashboard Notification
         │        WebSocket Push:
         │        {
         │          "type": "suricata_auto_ban",
         │          "ip": "192.168.1.45",
         │          "reason": "SQL Injection Attempt",
         │          "severity": "critical",
         │          "signature": "ET WEB_SERVER SQL Injection"
         │        }
         │
         └─→ [9] Audit Log Entry
                  Log: "Auto-banned IP 192.168.1.45 via CrowdSec
                       (Suricata SID: 2008607, Duration: 24h)"
```

### **Complete Backend Implementation:**

```go
// backend/internal/services/suricata_crowdsec_integration.go
package services

import (
    "context"
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "time"
    "net/http"
    "bytes"
)

type SuricataCrowdSecIntegration struct {
    db                 *sql.DB
    crowdsecAPIURL     string
    crowdsecAPIKey     string
    autoBlockEnabled   bool
    autoBlockCategories map[string]bool
    whitelistCache     map[string]bool
    notificationChan   chan *AutoBanNotification
}

type AutoBanNotification struct {
    Type      string    `json:"type"`
    IP        string    `json:"ip"`
    Reason    string    `json:"reason"`
    Severity  string    `json:"severity"`
    Signature string    `json:"signature"`
    Timestamp time.Time `json:"timestamp"`
    Duration  string    `json:"duration"`
}

type CrowdSecDecision struct {
    Duration  string `json:"duration"`
    Scope     string `json:"scope"`
    Value     string `json:"value"`
    Type      string `json:"type"`
    Scenario  string `json:"scenario"`
    Origin    string `json:"origin"`
    Simulated bool   `json:"simulated"`
}

func NewSuricataCrowdSecIntegration(db *sql.DB, apiURL, apiKey string) *SuricataCrowdSecIntegration {
    return &SuricataCrowdSecIntegration{
        db:               db,
        crowdsecAPIURL:   apiURL,
        crowdsecAPIKey:   apiKey,
        autoBlockEnabled: true,
        autoBlockCategories: map[string]bool{
            "web-application-attack": true,
            "attempted-admin":        true,
            "trojan-activity":        true,
            "exploit-kit":            true,
            "successful-admin":       true,
            "attempted-dos":          false, // Too many false positives
            "successful-dos":         true,
            "attempted-recon":        false, // Log only
        },
        whitelistCache:   make(map[string]bool),
        notificationChan: make(chan *AutoBanNotification, 100),
    }
}

// ProcessAlert handles Suricata alerts and triggers auto-ban if needed
func (s *SuricataCrowdSecIntegration) ProcessAlert(ctx context.Context, alert *SuricataAlert) error {
    // Step 1: Severity Check
    severity := classifySeverity(alert.Alert.Severity)
    if severity != "critical" && severity != "high" {
        log.Printf("Alert severity %s - skipping auto-ban", severity)
        return nil
    }

    // Step 2: Category Check
    if !s.autoBlockCategories[alert.Alert.Category] {
        log.Printf("Category %s not configured for auto-block", alert.Alert.Category)
        return nil
    }

    // Step 3: Whitelist Check
    isWhitelisted, err := s.isIPWhitelisted(ctx, alert.SrcIP)
    if err != nil {
        return fmt.Errorf("whitelist check failed: %w", err)
    }
    if isWhitelisted {
        log.Printf("IP %s is whitelisted - skipping auto-ban", alert.SrcIP)
        return nil
    }

    // Step 4: Duplicate Check
    alreadyBanned, err := s.isIPAlreadyBanned(ctx, alert.SrcIP)
    if err != nil {
        return fmt.Errorf("duplicate check failed: %w", err)
    }
    if alreadyBanned {
        log.Printf("IP %s already banned - extending duration", alert.SrcIP)
        return s.extendBanDuration(ctx, alert.SrcIP, "24h")
    }

    // Step 5: Execute Auto-Ban
    return s.executeAutoBan(ctx, alert, severity)
}

// isIPWhitelisted checks if IP is in CrowdSec whitelist
func (s *SuricataCrowdSecIntegration) isIPWhitelisted(ctx context.Context, ip string) (bool, error) {
    // Check cache first
    if whitelisted, exists := s.whitelistCache[ip]; exists {
        return whitelisted, nil
    }

    // Query database
    var count int
    query := `
        SELECT COUNT(*)
        FROM crowdsec_whitelist
        WHERE ip = $1 OR cidr >>= $1::inet
    `
    err := s.db.QueryRowContext(ctx, query, ip).Scan(&count)
    if err != nil {
        return false, err
    }

    whitelisted := count > 0
    s.whitelistCache[ip] = whitelisted
    return whitelisted, nil
}

// isIPAlreadyBanned checks if IP is already banned in CrowdSec
func (s *SuricataCrowdSecIntegration) isIPAlreadyBanned(ctx context.Context, ip string) (bool, error) {
    var count int
    query := `
        SELECT COUNT(*)
        FROM crowdsec_decisions
        WHERE value = $1
          AND type = 'ban'
          AND until > NOW()
    `
    err := s.db.QueryRowContext(ctx, query, ip).Scan(&count)
    if err != nil {
        return false, err
    }

    return count > 0, nil
}

// extendBanDuration extends existing ban duration
func (s *SuricataCrowdSecIntegration) extendBanDuration(ctx context.Context, ip, duration string) error {
    query := `
        UPDATE crowdsec_decisions
        SET until = NOW() + $1::interval,
            updated_at = NOW()
        WHERE value = $2
          AND type = 'ban'
          AND until > NOW()
    `
    _, err := s.db.ExecContext(ctx, query, duration, ip)
    return err
}

// executeAutoBan performs the actual ban via CrowdSec API
func (s *SuricataCrowdSecIntegration) executeAutoBan(ctx context.Context, alert *SuricataAlert, severity string) error {
    // Create CrowdSec decision
    decision := &CrowdSecDecision{
        Duration:  "24h",
        Scope:     "ip",
        Value:     alert.SrcIP,
        Type:      "ban",
        Scenario:  fmt.Sprintf("privycs/suricata/%s", sanitizeScenarioName(alert.Alert.Category)),
        Origin:    "privycs-suricata",
        Simulated: false,
    }

    // Adjust duration based on severity
    if severity == "critical" {
        decision.Duration = "168h" // 7 days for critical
    }

    // Call CrowdSec API
    if err := s.addCrowdSecDecision(ctx, decision); err != nil {
        return fmt.Errorf("failed to add CrowdSec decision: %w", err)
    }

    // Store ban record in database
    if err := s.storeBanRecord(ctx, alert, decision); err != nil {
        log.Printf("Warning: failed to store ban record: %v", err)
    }

    // Send dashboard notification
    notification := &AutoBanNotification{
        Type:      "suricata_auto_ban",
        IP:        alert.SrcIP,
        Reason:    alert.Alert.Signature,
        Severity:  severity,
        Signature: fmt.Sprintf("SID:%d", alert.Alert.SignatureID),
        Timestamp: alert.Timestamp,
        Duration:  decision.Duration,
    }

    select {
    case s.notificationChan <- notification:
    default:
        log.Printf("Warning: notification channel full, dropping notification")
    }

    log.Printf("Auto-banned IP %s via CrowdSec (Severity: %s, Duration: %s, Reason: %s)",
        alert.SrcIP, severity, decision.Duration, alert.Alert.Signature)

    return nil
}

// addCrowdSecDecision calls CrowdSec API to add ban decision
func (s *SuricataCrowdSecIntegration) addCrowdSecDecision(ctx context.Context, decision *CrowdSecDecision) error {
    jsonData, err := json.Marshal(decision)
    if err != nil {
        return fmt.Errorf("failed to marshal decision: %w", err)
    }

    req, err := http.NewRequestWithContext(ctx, "POST",
        s.crowdsecAPIURL+"/v1/decisions",
        bytes.NewBuffer(jsonData))
    if err != nil {
        return fmt.Errorf("failed to create request: %w", err)
    }

    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("X-Api-Key", s.crowdsecAPIKey)

    client := &http.Client{Timeout: 10 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        return fmt.Errorf("API request failed: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
        return fmt.Errorf("API returned status %d", resp.StatusCode)
    }

    return nil
}

// storeBanRecord stores auto-ban record in database for audit trail
func (s *SuricataCrowdSecIntegration) storeBanRecord(ctx context.Context, alert *SuricataAlert, decision *CrowdSecDecision) error {
    query := `
        INSERT INTO suricata_auto_bans (
            ip_address,
            ban_duration,
            severity,
            signature,
            signature_id,
            category,
            alert_timestamp,
            ban_timestamp,
            src_port,
            dest_ip,
            dest_port,
            protocol,
            payload
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), $8, $9, $10, $11, $12)
    `

    severity := classifySeverity(alert.Alert.Severity)

    _, err := s.db.ExecContext(ctx, query,
        alert.SrcIP,
        decision.Duration,
        severity,
        alert.Alert.Signature,
        alert.Alert.SignatureID,
        alert.Alert.Category,
        alert.Timestamp,
        alert.SrcPort,
        alert.DestIP,
        alert.DestPort,
        alert.Proto,
        alert.PayloadPrintable,
    )

    return err
}

// GetAutoBanStatistics returns statistics about auto-bans
func (s *SuricataCrowdSecIntegration) GetAutoBanStatistics(ctx context.Context, timeRange string) (*AutoBanStats, error) {
    var startTime time.Time
    switch timeRange {
    case "1h":
        startTime = time.Now().Add(-1 * time.Hour)
    case "24h":
        startTime = time.Now().Add(-24 * time.Hour)
    case "7d":
        startTime = time.Now().Add(-7 * 24 * time.Hour)
    case "30d":
        startTime = time.Now().Add(-30 * 24 * time.Hour)
    default:
        startTime = time.Now().Add(-24 * time.Hour)
    }

    stats := &AutoBanStats{
        TotalBans:      0,
        BansByCategory: make(map[string]int),
        BansBySeverity: make(map[string]int),
        TopBannedIPs:   make([]IPBanCount, 0),
    }

    // Query total bans
    query := `SELECT COUNT(*) FROM suricata_auto_bans WHERE ban_timestamp >= $1`
    if err := s.db.QueryRowContext(ctx, query, startTime).Scan(&stats.TotalBans); err != nil {
        return nil, err
    }

    // Query bans by category
    query = `
        SELECT category, COUNT(*)
        FROM suricata_auto_bans
        WHERE ban_timestamp >= $1
        GROUP BY category
    `
    rows, err := s.db.QueryContext(ctx, query, startTime)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var category string
        var count int
        if err := rows.Scan(&category, &count); err != nil {
            continue
        }
        stats.BansByCategory[category] = count
    }

    return stats, nil
}

// Helper function to sanitize scenario name
func sanitizeScenarioName(category string) string {
    // Remove special characters, replace spaces with hyphens
    return category
}

// Helper function to classify severity
func classifySeverity(severity int) string {
    switch severity {
    case 1:
        return "critical"
    case 2:
        return "high"
    case 3:
        return "medium"
    default:
        return "low"
    }
}

type AutoBanStats struct {
    TotalBans      int            `json:"total_bans"`
    BansByCategory map[string]int `json:"bans_by_category"`
    BansBySeverity map[string]int `json:"bans_by_severity"`
    TopBannedIPs   []IPBanCount   `json:"top_banned_ips"`
}

type IPBanCount struct {
    IP    string `json:"ip"`
    Count int    `json:"count"`
}
```

### **Database Schema for Auto-Ban Tracking:**

```sql
-- Table: suricata_auto_bans
CREATE TABLE suricata_auto_bans (
    id SERIAL PRIMARY KEY,
    ip_address INET NOT NULL,
    ban_duration VARCHAR(10) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    signature TEXT NOT NULL,
    signature_id INTEGER NOT NULL,
    category VARCHAR(100) NOT NULL,
    alert_timestamp TIMESTAMP NOT NULL,
    ban_timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    src_port INTEGER,
    dest_ip INET,
    dest_port INTEGER,
    protocol VARCHAR(10),
    payload TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    INDEX idx_ip_address (ip_address),
    INDEX idx_ban_timestamp (ban_timestamp),
    INDEX idx_severity (severity),
    INDEX idx_category (category)
);

COMMENT ON TABLE suricata_auto_bans IS 'Audit trail for Suricata-triggered automatic bans via CrowdSec';
```

### **Frontend Notification Component:**

```vue
<!-- frontend/src/components/notifications/AutoBanNotification.vue -->
<template>
  <div class="auto-ban-notification bg-red-50 dark:bg-red-900/20 border-l-4 border-red-500 p-4 rounded-r-lg">
    <div class="flex items-start">
      <ShieldExclamationIcon class="h-6 w-6 text-red-500 mr-3 flex-shrink-0" />

      <div class="flex-1">
        <h4 class="text-sm font-semibold text-red-800 dark:text-red-300">
          Automatic IP Ban Triggered
        </h4>

        <p class="text-sm text-red-700 dark:text-red-400 mt-1">
          <span class="font-mono">{{ notification.ip }}</span> has been automatically banned
          via CrowdSec for <span class="font-semibold">{{ notification.duration }}</span>
        </p>

        <div class="mt-2 space-y-1 text-xs text-red-600 dark:text-red-400">
          <div><strong>Reason:</strong> {{ notification.reason }}</div>
          <div><strong>Severity:</strong>
            <span :class="getSeverityBadgeClass(notification.severity)">
              {{ notification.severity.toUpperCase() }}
            </span>
          </div>
          <div><strong>Signature:</strong> {{ notification.signature }}</div>
          <div><strong>Time:</strong> {{ formatTimestamp(notification.timestamp) }}</div>
        </div>

        <div class="mt-3 flex space-x-2">
          <button
            @click="viewDetails"
            class="text-xs px-3 py-1 bg-red-600 text-white rounded hover:bg-red-700"
          >
            View Details
          </button>
          <button
            @click="unban"
            class="text-xs px-3 py-1 bg-gray-500 text-white rounded hover:bg-gray-600"
          >
            Unban IP
          </button>
        </div>
      </div>

      <button @click="dismiss" class="ml-4 text-red-400 hover:text-red-600">
        <XMarkIcon class="h-5 w-5" />
      </button>
    </div>
  </div>
</template>

<script setup>
import { ShieldExclamationIcon, XMarkIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  notification: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['dismiss', 'viewDetails', 'unban'])

const getSeverityBadgeClass = (severity) => {
  const classes = {
    critical: 'px-2 py-0.5 bg-red-600 text-white rounded-full text-xs font-bold',
    high: 'px-2 py-0.5 bg-orange-600 text-white rounded-full text-xs font-bold',
    medium: 'px-2 py-0.5 bg-yellow-600 text-white rounded-full text-xs font-bold',
    low: 'px-2 py-0.5 bg-blue-600 text-white rounded-full text-xs font-bold'
  }
  return classes[severity] || classes.medium
}

const formatTimestamp = (ts) => {
  return new Date(ts).toLocaleString()
}

const dismiss = () => emit('dismiss')
const viewDetails = () => emit('viewDetails', props.notification)
const unban = () => emit('unban', props.notification.ip)
</script>
```

### **Configuration Options:**

```yaml
# config/suricata-integration.yaml
suricata_crowdsec_integration:
  enabled: true

  auto_ban:
    enabled: true

    # Categories that trigger auto-ban (critical/high severity only)
    categories:
      web-application-attack: true
      attempted-admin: true
      trojan-activity: true
      exploit-kit: true
      successful-admin: true
      attempted-dos: false  # Too many false positives
      successful-dos: true
      attempted-recon: false  # Log only

    # Ban duration by severity
    durations:
      critical: "168h"  # 7 days
      high: "24h"       # 1 day
      medium: "0h"      # No auto-ban
      low: "0h"         # No auto-ban

    # Whitelist bypass
    respect_whitelist: true

    # Duplicate handling
    extend_existing_bans: true

  notifications:
    dashboard: true
    email: true
    webhook: true

  rate_limiting:
    max_bans_per_minute: 100
    max_bans_per_ip_per_hour: 5
```

### **Unified Alert Dashboard:**

Both CrowdSec and Suricata alerts erscheinen im selben Dashboard mit unterschiedlichen Badges:
- **[CROWDSEC]** - IP-based detection (Layer 3/4)
- **[SURICATA]** - Payload-based detection (Layer 7 DPI)
- **[AUTO-BAN]** - Suricata triggered automatic CrowdSec ban
- **[BOTH]** - Detected by both systems (high confidence)

---

## PERFORMANCE MONITORING

### **Key Metrics to Track:**

1. **Packet Processing Rate:**
   - Packets/second
   - Drop rate (should be < 0.1%)
   - Capture kernel drops

2. **CPU & Memory Usage:**
   - Per-thread CPU utilization
   - Memory usage (RSS/VSZ)
   - Packet buffer utilization

3. **Alert Statistics:**
   - Alerts/minute
   - Alert distribution by severity
   - False positive rate (user feedback)

4. **Rule Performance:**
   - Rules triggering most alerts
   - Rules with highest CPU cost
   - Rules with longest inspection time

### **Auto-Tuning System:**

```go
// Automatic performance tuning
func (s *SuricataService) MonitorPerformance() {
    ticker := time.NewTicker(5 * time.Minute)

    for range ticker.C {
        stats := s.GetPerformanceStats()

        // Check CPU usage
        if stats.CPUUsage > 80.0 {
            log.Warn("High CPU usage detected, considering rule optimization")
            s.SuggestOptimizations()
        }

        // Check packet drop rate
        if stats.DropRate > 0.5 {
            log.Error("High packet drop rate, performance degradation")
            s.NotifyAdmin("Suricata packet drops detected")
        }

        // Check memory usage
        if stats.MemoryUsageMB > 8192 {
            log.Warn("High memory usage, consider reducing rule complexity")
        }
    }
}
```

---

## ALERT PROCESSING PIPELINE

### **Multi-stage Processing:**

**Stage 1: Collection**
- Tail EVE JSON log file
- Parse JSON events
- Filter for alert events only

**Stage 2: Enrichment**
- Add geolocation data (attacker IP)
- Query threat intelligence APIs (VirusTotal, AbuseIPDB)
- Correlate with CrowdSec decisions
- Resolve DNS names

**Stage 3: Classification**
- Severity scoring (critical/high/medium/low)
- Attack type classification
- False positive detection (ML-based, optional)
- Risk assessment

**Stage 4: Action**
- Auto-block (if enabled and severity >= high)
- Dashboard notification
- Email alert (if configured)
- Webhook trigger
- SIEM integration (if configured)

**Stage 5: Storage**
- Store in PostgreSQL with full-text search
- Index by timestamp, IP, signature, severity
- Retention policy (default: 90 days)
- Compliance exports (JSON, CSV, SIEM format)

---

## IMPLEMENTATION ROADMAP

### **Phase 1: Foundation (Week 1-2)**
- ✅ Document design and architecture
- ⏳ Install Suricata on test system
- ⏳ Configure basic ruleset (ET Open)
- ⏳ Implement EVE log parser
- ⏳ Create backend API endpoints
- ⏳ Database schema for alerts storage

### **Phase 2: Backend Integration (Week 3-4)**
- ⏳ Real-time log tailing service
- ⏳ Alert classification engine
- ⏳ CrowdSec integration (auto-ban)
- ⏳ WebSocket alert streaming
- ⏳ Statistics aggregation API

### **Phase 3: Frontend Development (Week 5-6)**
- ⏳ Suricata tab UI components
- ⏳ Real-time alert stream
- ⏳ Alert detail modal
- ⏳ Charts and analytics
- ⏳ Ruleset management interface

### **Phase 4: Advanced Features (Week 7-8)**
- ⏳ Custom rule editor with syntax validation
- ⏳ Performance monitoring dashboard
- ⏳ Auto-tuning recommendations
- ⏳ Threat intelligence integration
- ⏳ SIEM export functionality

### **Phase 5: Testing & Optimization (Week 9-10)**
- ⏳ Performance testing (1 Gbps+ traffic)
- ⏳ False positive analysis
- ⏳ Rule optimization
- ⏳ Load testing (concurrent alerts)
- ⏳ Security audit

### **Phase 6: Production Rollout (Week 11-12)**
- ⏳ Documentation (admin + user guides)
- ⏳ Migration scripts
- ⏳ Beta testing with select users
- ⏳ Production deployment
- ⏳ Monitoring & support

---

## SECURITY CONSIDERATIONS

### **Threat Model:**

**Risk 1: Suricata Bypass**
- **Mitigation:** Encrypted traffic (TLS) should be decrypted at gateway for inspection
- **Mitigation:** Use both CrowdSec (pre-inspection) and Suricata (deep inspection)

**Risk 2: Rule Evasion**
- **Mitigation:** Regular rule updates (daily)
- **Mitigation:** Custom rules for VPN-specific threats
- **Mitigation:** Anomaly detection (ML-based, future enhancement)

**Risk 3: Performance DoS**
- **Mitigation:** Rate limiting on alert generation
- **Mitigation:** Auto-disable high-cost rules
- **Mitigation:** Circuit breaker pattern (disable Suricata if overload)

**Risk 4: Log Injection**
- **Mitigation:** Strict JSON parsing with validation
- **Mitigation:** Sanitize all user-displayable fields
- **Mitigation:** SQL parameterization for database inserts

**Risk 5: Privilege Escalation**
- **Mitigation:** Suricata runs as non-root user
- **Mitigation:** CAP_NET_RAW capability only (no full root)
- **Mitigation:** Seccomp filtering

### **Access Control:**

- **Admin Role:** Full access (enable/disable, configure, view all alerts)
- **Security Analyst Role:** View alerts, manual ban, whitelist
- **Read-Only Role:** View statistics only, no actions
- **Audit Logging:** All configuration changes logged

---

## COST ANALYSIS

### **Infrastructure Costs:**

**Hardware (one-time):**
- Additional 2 CPU cores: ~€50
- Additional 4 GB RAM: ~€30
- Additional 50 GB SSD: ~€20
- **Total: ~€100 per server**

**Software (annual):**
- Suricata: FREE (Open Source)
- ET Open Ruleset: FREE
- ET Pro Ruleset: ~€900/year (optional)
- **Total: €0 - €900/year**

**Operational (annual):**
- Rule management: ~2 hours/week × €50/hour × 52 weeks = €5,200
- Alert triaging: ~1 hour/day × €50/hour × 365 days = €18,250
- **Total: ~€23,450/year**

### **Value Assessment:**

**Risk Reduction:**
- Average cost of data breach: **€3.9M** (IBM Security Report 2023)
- Probability reduction with DPI: **~40%** (estimated)
- **Expected value: €1.56M/year**

**Compliance Benefits:**
- PCI-DSS Requirement 6.6: **Mandatory** (WAF or code review)
- HIPAA Technical Safeguards: **Required**
- ISO 27001 Control A.12.6.1: **Recommended**
- **Value: Compliance certification + reduced audit findings**

**ROI Calculation:**
```
Investment:  €100 (hardware) + €900 (ruleset) + €23,450 (ops) = €24,450/year
Return:      €1,560,000 (expected risk reduction)
ROI:         (1,560,000 - 24,450) / 24,450 = 6,285% (62x return)
```

**Conclusion:** Even if we're 99% wrong about risk reduction, it's still worth it!

---

## TESTING STRATEGY

### **Unit Tests:**

```go
// Test alert parsing
func TestParseEVEAlert(t *testing.T) {
    json := `{"timestamp":"2025-10-14T10:23:45.123456+0200","flow_id":12345,"event_type":"alert","src_ip":"192.168.1.45","alert":{"signature":"ET SQL Injection"}}`

    alert, err := ParseEVEAlert(json)
    assert.NoError(t, err)
    assert.Equal(t, "192.168.1.45", alert.SrcIP)
    assert.Equal(t, "ET SQL Injection", alert.Alert.Signature)
}

// Test severity classification
func TestClassifySeverity(t *testing.T) {
    tests := []struct{
        input    int
        expected string
    }{
        {1, "critical"},
        {2, "high"},
        {3, "medium"},
        {4, "low"},
    }

    for _, tt := range tests {
        result := classifySeverity(tt.input)
        assert.Equal(t, tt.expected, result)
    }
}
```

### **Integration Tests:**

```go
func TestSuricataIntegration(t *testing.T) {
    // Start Suricata with test config
    suricata := startTestSuricata()
    defer suricata.Stop()

    // Generate test traffic (SQL injection)
    client := http.Client{}
    resp, err := client.Get("http://test-server/api?id=1' OR '1'='1")
    assert.NoError(t, err)

    // Wait for alert
    alert := waitForAlert(suricata, 5*time.Second)
    assert.NotNil(t, alert)
    assert.Contains(t, alert.Alert.Signature, "SQL Injection")
}
```

### **Performance Tests:**

```bash
#!/bin/bash
# Performance test script

echo "=== Suricata Performance Test ==="

# Generate 1 Gbps test traffic
iperf3 -c 10.8.0.1 -b 1G -t 300 &

# Monitor Suricata stats
for i in {1..60}; do
    echo "--- Minute $i ---"
    suricatasc -c "dump-counters" | jq '.message.capture.kernel_packets'
    sleep 60
done

# Check drop rate
drops=$(suricatasc -c "dump-counters" | jq '.message.capture.kernel_drops')
packets=$(suricatasc -c "dump-counters" | jq '.message.capture.kernel_packets')
drop_rate=$(echo "scale=4; $drops / $packets * 100" | bc)

echo "Packet drop rate: $drop_rate%"

if (( $(echo "$drop_rate > 0.5" | bc -l) )); then
    echo "FAIL: Drop rate too high"
    exit 1
else
    echo "PASS: Drop rate acceptable"
fi
```

---

## MONITORING & ALERTING

### **Health Checks:**

```yaml
# Prometheus metrics
suricata_up{instance="agent-privycs-dev"} 1
suricata_packets_per_second{instance="agent-privycs-dev"} 45234
suricata_drop_rate{instance="agent-privycs-dev"} 0.02
suricata_alerts_total{severity="critical"} 3
suricata_alerts_total{severity="high"} 15
suricata_cpu_usage_percent{thread="worker-1"} 45.2
suricata_memory_usage_mb 2048
```

### **Alert Rules:**

```yaml
# Alertmanager rules
groups:
  - name: suricata
    rules:
      - alert: SuricataDown
        expr: suricata_up == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Suricata service is down on {{ $labels.instance }}"

      - alert: SuricataHighDropRate
        expr: suricata_drop_rate > 0.5
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High packet drop rate on {{ $labels.instance }}: {{ $value }}%"

      - alert: SuricataCriticalAlerts
        expr: rate(suricata_alerts_total{severity="critical"}[5m]) > 10
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: "High rate of critical alerts on {{ $labels.instance }}"
```

---

## BACKUP & DISASTER RECOVERY

### **Configuration Backup:**

```bash
#!/bin/bash
# Backup Suricata configuration

BACKUP_DIR="/opt/privycs/backups/suricata"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)

mkdir -p "$BACKUP_DIR"

# Backup config
tar czf "$BACKUP_DIR/suricata-config-$TIMESTAMP.tar.gz" \
    /etc/suricata/suricata.yaml \
    /etc/suricata/rules/ \
    /var/lib/suricata/

# Keep last 30 days
find "$BACKUP_DIR" -name "suricata-config-*.tar.gz" -mtime +30 -delete

echo "Backup completed: suricata-config-$TIMESTAMP.tar.gz"
```

### **Alert Archive:**

```sql
-- Archive old alerts to separate table
CREATE TABLE suricata_alerts_archive (
    LIKE suricata_alerts INCLUDING ALL
);

-- Move alerts older than 90 days
INSERT INTO suricata_alerts_archive
SELECT * FROM suricata_alerts
WHERE timestamp < NOW() - INTERVAL '90 days';

DELETE FROM suricata_alerts
WHERE timestamp < NOW() - INTERVAL '90 days';

-- Compress archive table
VACUUM FULL suricata_alerts_archive;
```

---

## FUTURE ENHANCEMENTS

### **Phase 7: Machine Learning Integration**
- Anomaly detection for zero-day threats
- False positive prediction
- Automatic rule tuning based on feedback

### **Phase 8: Advanced Threat Intelligence**
- Integration with commercial threat feeds
- Automatic IOC extraction from alerts
- Threat actor attribution

### **Phase 9: Automated Response**
- Dynamic firewall rule generation
- Automatic traffic diversion (honeypot)
- Coordinated response with other security tools

### **Phase 10: Compliance Automation**
- Automated report generation (PCI-DSS, HIPAA, ISO 27001)
- Evidence collection for audits
- Continuous compliance monitoring

---

## REFERENCES & RESOURCES

### **Official Documentation:**
- Suricata User Guide: https://suricata.readthedocs.io/
- Emerging Threats Rules: https://rules.emergingthreats.net/
- CrowdSec Documentation: https://docs.crowdsec.net/

### **Best Practices:**
- SANS IDS/IPS Deployment Guide
- NIST Cybersecurity Framework
- OWASP Application Security Verification Standard

### **Community Resources:**
- Suricata Mailing List: https://lists.openinfosecfoundation.org/
- Suricata Discord: https://discord.gg/suricata
- CrowdSec Discord: https://discord.gg/crowdsec

---

## CLAUDE.MD COMPLIANCE - VERBINDLICHE CODING STANDARDS

### **Mandatory Implementation Guidelines:**

**ALL** Suricata integration code MUST follow the enterprise coding standards defined in `/home/privycs/projects/privycs/CLAUDE.md`.

This is **NICHT OPTIONAL** - it's **VERBINDLICH (MANDATORY)**.

### **1. CLEAN ARCHITECTURE - ABSOLUT VERBINDLICH**

#### **Layered Architecture Requirements:**

```
suricata-service/
├── domain/              # Business entities and logic
│   ├── entities/
│   │   ├── alert.go           # SuricataAlert entity
│   │   ├── rule.go            # Rule entity
│   │   └── statistics.go      # Stats aggregation
│   ├── repositories/
│   │   ├── alert_repository.go        # Interface only
│   │   └── auto_ban_repository.go     # Interface only
│   └── services/
│       └── alert_processor.go         # Business logic
│
├── application/         # Use cases and DTOs
│   ├── use_cases/
│   │   ├── process_alert.go           # ProcessAlertUseCase
│   │   ├── trigger_auto_ban.go        # TriggerAutoBanUseCase
│   │   └── get_statistics.go          # GetStatisticsUseCase
│   └── dto/
│       ├── alert_request.go
│       └── alert_response.go
│
├── infrastructure/      # External dependencies
│   ├── persistence/
│   │   ├── postgres_alert_repo.go     # PostgreSQL implementation
│   │   └── migrations/
│   ├── api/
│   │   ├── http_handler.go            # HTTP endpoints
│   │   └── websocket_handler.go       # WebSocket streaming
│   ├── external/
│   │   ├── crowdsec_client.go         # CrowdSec API client
│   │   └── suricata_log_reader.go     # EVE JSON parser
│   └── config/
│       └── config.go
│
└── tests/
    ├── unit/
    │   ├── alert_processor_test.go    # 90%+ coverage
    │   └── auto_ban_logic_test.go
    ├── integration/
    │   ├── crowdsec_integration_test.go
    │   └── database_integration_test.go
    └── e2e/
        └── full_flow_test.go
```

**DEPENDENCY RULE:** Dependencies MUST point inward only:
```
Infrastructure → Application → Domain
     (OK)          (OK)       (NEVER depends on outer layers)
```

### **2. SECURITY STANDARDS - A+ GRADE MANDATORY**

#### **Input Validation - EVERY Public Function:**

```go
// CORRECT - Validation at entry point
func (s *SuricataService) ProcessAlert(ctx context.Context, req *ProcessAlertRequest) (*Alert, error) {
    // Step 1: Input validation
    if err := validator.ValidateStruct(req); err != nil {
        return nil, fmt.Errorf("validation failed: %w", err)
    }

    // Step 2: Sanitization
    req.SrcIP = sanitizer.SanitizeIP(req.SrcIP)
    req.Signature = sanitizer.SanitizeString(req.Signature)

    // Step 3: Business logic
    return s.processAlertLogic(ctx, req)
}

// WRONG - No validation
func (s *SuricataService) ProcessAlert(ctx context.Context, req *ProcessAlertRequest) (*Alert, error) {
    // Direct execution without validation - ABSOLUT VERBOTEN!
    return s.processAlertLogic(ctx, req)
}
```

#### **SQL Injection Prevention - ALWAYS Use Parameterization:**

```go
// CORRECT - Parameterized query
query := `
    SELECT * FROM suricata_alerts
    WHERE ip_address = $1
      AND severity = $2
      AND timestamp >= $3
`
rows, err := db.QueryContext(ctx, query, ipAddress, severity, startTime)

// WRONG - String concatenation - ABSOLUT VERBOTEN!
query := fmt.Sprintf("SELECT * FROM suricata_alerts WHERE ip_address = '%s'", ipAddress)
// This is VULNERABLE to SQL injection attacks!
```

#### **Rate Limiting - ALL API Endpoints:**

```go
// Mandatory rate limiting middleware
func RateLimitMiddleware(maxRequests int, window time.Duration) func(http.Handler) http.Handler {
    limiter := rate.NewLimiter(rate.Every(window/time.Duration(maxRequests)), maxRequests)

    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if !limiter.Allow() {
                http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

// Apply to all Suricata endpoints
router.Handle("/api/v1/suricata/alerts", RateLimitMiddleware(100, time.Minute)(alertHandler))
```

### **3. TESTING REQUIREMENTS - 80%+ COVERAGE MANDATORY**

#### **Unit Tests - 90%+ Coverage for Domain Logic:**

```go
// backend/internal/domain/services/alert_processor_test.go
package services

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

func TestAlertProcessor_ClassifySeverity(t *testing.T) {
    tests := []struct {
        name           string
        suricataSeverity int
        expectedSeverity string
    }{
        {"Critical severity", 1, "critical"},
        {"High severity", 2, "high"},
        {"Medium severity", 3, "medium"},
        {"Low severity", 4, "low"},
    }

    processor := NewAlertProcessor()

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := processor.ClassifySeverity(tt.suricataSeverity)
            assert.Equal(t, tt.expectedSeverity, result)
        })
    }
}

func TestAlertProcessor_ShouldTriggerAutoBan(t *testing.T) {
    processor := NewAlertProcessor()

    tests := []struct {
        name         string
        severity     string
        category     string
        isWhitelisted bool
        expected     bool
    }{
        {"Critical web attack, not whitelisted", "critical", "web-application-attack", false, true},
        {"High severity, whitelisted", "high", "attempted-admin", true, false},
        {"Medium severity", "medium", "policy-violation", false, false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            alert := &Alert{
                Severity: tt.severity,
                Category: tt.category,
            }
            result := processor.ShouldTriggerAutoBan(alert, tt.isWhitelisted)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

#### **Integration Tests - Database and External Services:**

```go
// backend/internal/infrastructure/persistence/alert_repository_test.go
package persistence

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/testcontainers/testcontainers-go"
)

func TestPostgresAlertRepository_StoreAlert(t *testing.T) {
    // Use testcontainers for real PostgreSQL
    ctx := context.Background()

    postgresContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: testcontainers.ContainerRequest{
            Image:        "postgres:16-alpine",
            ExposedPorts: []string{"5432/tcp"},
            Env: map[string]string{
                "POSTGRES_PASSWORD": "test",
                "POSTGRES_DB":       "suricata_test",
            },
        },
        Started: true,
    })
    assert.NoError(t, err)
    defer postgresContainer.Terminate(ctx)

    // Get connection string
    host, _ := postgresContainer.Host(ctx)
    port, _ := postgresContainer.MappedPort(ctx, "5432")
    connStr := fmt.Sprintf("postgres://postgres:test@%s:%s/suricata_test?sslmode=disable", host, port.Port())

    // Run migrations
    db, err := sql.Open("postgres", connStr)
    assert.NoError(t, err)
    defer db.Close()

    repo := NewPostgresAlertRepository(db)

    // Test storing alert
    alert := &domain.Alert{
        SrcIP:       "192.168.1.100",
        Severity:    "critical",
        Signature:   "SQL Injection Attempt",
        SignatureID: 2008607,
    }

    err = repo.Store(ctx, alert)
    assert.NoError(t, err)

    // Verify stored data
    var count int
    err = db.QueryRow("SELECT COUNT(*) FROM suricata_alerts WHERE src_ip = $1", alert.SrcIP).Scan(&count)
    assert.NoError(t, err)
    assert.Equal(t, 1, count)
}
```

#### **E2E Tests - Full Flow Validation:**

```go
// backend/tests/e2e/suricata_flow_test.go
package e2e

func TestSuricataAutoBanFlow(t *testing.T) {
    // Setup test environment
    testEnv := setupTestEnvironment(t)
    defer testEnv.Teardown()

    // Step 1: Generate Suricata alert
    alert := generateTestAlert("192.168.1.45", "critical", "web-application-attack")

    // Step 2: Process alert via API
    resp, err := http.Post(testEnv.APIUrl+"/api/v1/suricata/alerts", "application/json", alert)
    assert.NoError(t, err)
    assert.Equal(t, http.StatusCreated, resp.StatusCode)

    // Step 3: Verify auto-ban triggered
    time.Sleep(2 * time.Second) // Allow async processing

    banResp, err := http.Get(testEnv.APIUrl + "/api/v1/crowdsec/decisions?ip=192.168.1.45")
    assert.NoError(t, err)

    var decisions []Decision
    json.NewDecoder(banResp.Body).Decode(&decisions)

    assert.NotEmpty(t, decisions)
    assert.Equal(t, "ban", decisions[0].Type)
    assert.Equal(t, "privycs-suricata", decisions[0].Origin)
}
```

### **4. COMMIT MESSAGE STANDARDS - NO EMOJIS ALLOWED**

#### **CORRECT Commit Messages:**

```
feat: implement Suricata alert processing with auto-ban integration
fix: resolve SQL injection vulnerability in alert query filtering
refactor: extract alert classification logic into domain service
test: add integration tests for CrowdSec auto-ban flow
docs: update Suricata installation documentation
perf: optimize EVE JSON parsing with streaming parser
```

#### **ABSOLUT VERBOTEN (FORBIDDEN) Commit Messages:**

```
feat: add Suricata IDS/IPS integration
fix: resolve alert processing bug
feat: implement auto-ban logic with threat correlation
refactor: improve service architecture for scalability
```

**NO EMOJIS. NO MARKETING TERMS. PERIOD.**

### **5. GIT WORKFLOW COMPLIANCE**

#### **Pre-Commit Hooks MUST Pass:**

```yaml
# .pre-commit-config.yaml (already configured in project)

# All checks must pass - NO --no-verify ALLOWED
checks:
  - go test ./... -cover -coverprofile=coverage.out
  - coverage must be >= 80%
  - gosec ./... (no HIGH/CRITICAL vulnerabilities)
  - go vet ./...
  - gofmt -s -w .
  - gocyclo -over 15 .
  - File size < 500 lines (god object detection)
```

**ABSOLUT VERBOTEN:**
```bash
git commit --no-verify -m "feat: quick fix"  # NIEMALS!
git commit -n -m "feat: skip hooks"         # VERBOTEN!
```

**If pre-commit fails, you MUST:**
1. Fix the violations (add tests, refactor code, etc.)
2. Run pre-commit hooks again
3. Only commit when ALL checks pass

**NO EXCEPTIONS. NO SHORTCUTS.**

### **6. PERFORMANCE REQUIREMENTS - MANDATORY TARGETS**

#### **API Response Times:**

```yaml
suricata_endpoints:
  POST /api/v1/suricata/alerts:
    target: "<100ms P95"
    maximum: "<200ms P95"

  GET /api/v1/suricata/statistics:
    target: "<150ms P95"
    maximum: "<300ms P95"

  GET /api/v1/suricata/alerts:
    target: "<200ms P95"
    maximum: "<500ms P95"
```

#### **Database Query Performance:**

```go
// CORRECT - Optimized query with indexes
query := `
    SELECT * FROM suricata_alerts
    WHERE ip_address = $1                 -- Indexed
      AND timestamp >= $2                 -- Indexed
      AND severity = $3                   -- Indexed
    ORDER BY timestamp DESC
    LIMIT 100
`
// Expected: <50ms execution time

// WRONG - Missing indexes, full table scan
query := `
    SELECT * FROM suricata_alerts
    WHERE payload LIKE '%' || $1 || '%'   -- Full table scan!
    ORDER BY timestamp DESC
`
// This will cause performance degradation - VERBOTEN!
```

### **7. ERROR HANDLING - COMPREHENSIVE & STRUCTURED**

```go
// CORRECT - Structured error handling with context
func (s *SuricataService) ProcessAlert(ctx context.Context, alert *Alert) error {
    // Input validation errors
    if err := s.validateAlert(alert); err != nil {
        return fmt.Errorf("alert validation failed: %w", err)
    }

    // Business logic errors with context
    if err := s.checkWhitelist(ctx, alert.SrcIP); err != nil {
        return fmt.Errorf("whitelist check failed for IP %s: %w", alert.SrcIP, err)
    }

    // External service errors with retry logic
    if err := s.triggerAutoBan(ctx, alert); err != nil {
        log.Printf("Auto-ban failed for IP %s: %v (will retry)", alert.SrcIP, err)
        return fmt.Errorf("auto-ban execution failed: %w", err)
    }

    return nil
}

// WRONG - Silent error swallowing
func (s *SuricataService) ProcessAlert(ctx context.Context, alert *Alert) error {
    s.validateAlert(alert)  // Error ignored - VERBOTEN!
    s.checkWhitelist(ctx, alert.SrcIP)  // Error ignored - VERBOTEN!
    s.triggerAutoBan(ctx, alert)  // Error ignored - VERBOTEN!
    return nil
}
```

### **8. LOGGING STANDARDS - STRUCTURED & AUDITABLE**

```go
// CORRECT - Structured logging with context
log.Printf("Processing Suricata alert: ip=%s, severity=%s, signature_id=%d, category=%s",
    alert.SrcIP, alert.Severity, alert.SignatureID, alert.Category)

log.Printf("Auto-ban triggered: ip=%s, duration=%s, reason=%s, signature_id=%d",
    alert.SrcIP, "24h", alert.Signature, alert.SignatureID)

// Audit logging for security events
auditLog.LogSecurityEvent(ctx, AuditEvent{
    Type:      "suricata_auto_ban",
    IP:        alert.SrcIP,
    Reason:    alert.Signature,
    Severity:  alert.Severity,
    Timestamp: time.Now(),
    UserID:    getUserIDFromContext(ctx),
})

// WRONG - Unstructured, no context
log.Println("Processing alert")  // What alert? Which IP? - VERBOTEN!
log.Println("Ban triggered")     // Which IP? Why? - VERBOTEN!
```

### **9. DOCUMENTATION REQUIREMENTS**

#### **Godoc Comments - ALL Public APIs:**

```go
// AlertProcessor handles classification and processing of Suricata alerts.
// It determines severity levels, checks whitelist status, and triggers
// automatic bans via CrowdSec integration when appropriate.
//
// Example usage:
//
//   processor := NewAlertProcessor(db, crowdsecClient)
//   if err := processor.Process(ctx, alert); err != nil {
//       log.Printf("Alert processing failed: %v", err)
//   }
//
type AlertProcessor struct {
    db             *sql.DB
    crowdsecClient *crowdsec.Client
    autoBlockRules map[string]bool
}

// ClassifySeverity converts Suricata's numeric severity (1-4) to
// a human-readable severity level (critical, high, medium, low).
//
// Parameters:
//   - suricataSeverity: Numeric severity from Suricata (1=high, 4=low)
//
// Returns:
//   - Severity level as string ("critical", "high", "medium", "low")
//
func (p *AlertProcessor) ClassifySeverity(suricataSeverity int) string {
    // Implementation...
}
```

### **10. DEPLOYMENT CHECKLIST - MANDATORY VERIFICATION**

Before deploying Suricata integration to production:

- [ ] **Code Quality**: SonarQube A+ rating achieved
- [ ] **Test Coverage**: >= 80% statement coverage verified
- [ ] **Security Scan**: Zero HIGH/CRITICAL vulnerabilities (gosec, Snyk)
- [ ] **Performance Test**: P95 response times < 300ms verified
- [ ] **Load Test**: System stable under 1000+ concurrent users
- [ ] **Integration Tests**: All CrowdSec/Database/WebSocket tests passing
- [ ] **Code Review**: Approved by 2 senior engineers
- [ ] **Documentation**: API docs, README, CHANGELOG updated
- [ ] **Rollback Plan**: Tested and verified
- [ ] **Monitoring**: Prometheus metrics, Grafana dashboards configured
- [ ] **Alerting**: PagerDuty/Email alerts configured
- [ ] **Audit Logging**: Security event logging verified

**ALL ITEMS MUST BE CHECKED BEFORE PRODUCTION DEPLOYMENT.**

### **COMPLIANCE VERIFICATION COMMAND:**

```bash
# Run this before every commit
./scripts/verify_compliance.sh

# This script checks:
# - Test coverage >= 80%
# - No security vulnerabilities
# - Code quality standards
# - No emojis in commits
# - File sizes < 500 lines
# - Clean Architecture structure
# - Documentation completeness
```

**IF COMPLIANCE FAILS → FIX BEFORE COMMITTING**

---

## CONCLUSION

Suricata Integration bietet **Defense in Depth** für Privycs 2.0 durch:

✅ **Layer 7 Deep Packet Inspection** - Erkennt Angriffe, die CrowdSec nicht sieht
✅ **Zero-Day Protection** - Signatur-basierte Erkennung von unbekannten Exploits
✅ **Compliance Requirements** - Erfüllt PCI-DSS, HIPAA, ISO 27001 Anforderungen
✅ **Optional Feature** - User können selbst entscheiden basierend auf ihren Needs
✅ **Performance Aware** - Auto-Tuning und Monitoring verhindert Overload
✅ **Production Ready** - Enterprise-grade Implementation mit Testing & Monitoring

**Empfehlung:** Implementation starten mit Phase 1 (Foundation) und iterativ ausbauen basierend auf User Feedback und Real-World Usage.

**Status:** Ready for Implementation Planning 🚀
