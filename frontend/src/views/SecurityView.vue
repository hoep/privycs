<template>
  <div class="page-container">
    <div class="page-header">
      <h1 class="page-title">Security Center</h1>
      <p class="page-subtitle">Monitor security events and manage protection settings</p>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-4 gap-6">
      <!-- Security Overview -->
      <div class="lg:col-span-4 grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div class="stat-card">
          <div class="stat-icon bg-primary-100 text-primary-600">
            <ShieldCheckIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ securityScore }}</div>
            <div class="stat-label">Security Score</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-danger-100 text-danger-600">
            <ExclamationTriangleIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ threats }}</div>
            <div class="stat-label">Active Threats</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-warning-100 text-warning-600">
            <ShieldExclamationIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ blockedAttacks }}</div>
            <div class="stat-label">Blocked Today</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon bg-secondary-100 text-secondary-600">
            <EyeIcon class="h-6 w-6" />
          </div>
          <div>
            <div class="stat-value">{{ monitoring }}</div>
            <div class="stat-label">Monitoring</div>
          </div>
        </div>
      </div>

      <!-- Security Events -->
      <div class="lg:col-span-3">
        <div class="card mb-6">
          <div class="card-header">
            <h2 class="card-title">Recent Security Events</h2>
            <button class="btn btn-secondary btn-sm">
              <ArrowPathIcon class="h-4 w-4 mr-2" />
              Refresh
            </button>
          </div>
          <div class="card-content">
            <div class="space-y-4">
              <div
                v-for="event in securityEvents"
                :key="event.id"
                class="security-event"
                :class="getSeverityClass(event.severity)"
              >
                <div class="flex items-start">
                  <div class="event-icon" :class="getSeverityIconClass(event.severity)">
                    <component :is="getSeverityIcon(event.severity)" class="h-4 w-4" />
                  </div>
                  <div class="ml-3 flex-1">
                    <h4 class="text-sm font-medium text-text">{{ event.title }}</h4>
                    <p class="text-xs text-text-muted">{{ event.description }}</p>
                    <div class="flex items-center space-x-4 mt-2">
                      <span class="text-xs text-text-muted">{{ event.timestamp }}</span>
                      <span class="text-xs text-text-muted">{{ event.source }}</span>
                    </div>
                  </div>
                </div>
                <span class="badge" :class="getSeverityBadgeClass(event.severity)">
                  {{ event.severity }}
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Firewall Status -->
        <div class="card">
          <div class="card-header">
            <h2 class="card-title">Firewall Rules</h2>
            <button class="btn btn-primary btn-sm">
              <PlusIcon class="h-4 w-4 mr-2" />
              Add Rule
            </button>
          </div>
          <div class="card-content">
            <div class="space-y-3">
              <div
                v-for="rule in firewallRules"
                :key="rule.id"
                class="firewall-rule"
              >
                <div>
                  <h4 class="text-sm font-medium text-text">{{ rule.name }}</h4>
                  <p class="text-xs text-text-muted">{{ rule.description }}</p>
                </div>
                <div class="flex items-center space-x-2">
                  <span class="badge" :class="rule.status === 'active' ? 'badge-success' : 'badge-secondary'">
                    {{ rule.status }}
                  </span>
                  <span class="text-xs text-text-muted">{{ rule.action }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Security Tools -->
      <div class="lg:col-span-1">
        <div class="card mb-6">
          <div class="card-header">
            <h2 class="card-title">Security Tools</h2>
          </div>
          <div class="card-content">
            <div class="space-y-3">
              <button class="action-button">
                <ShieldCheckIcon class="h-5 w-5" />
                <span>Security Scan</span>
              </button>
              <button class="action-button">
                <ShieldExclamationIcon class="h-5 w-5" />
                <span>Threat Detection</span>
              </button>
              <button class="action-button">
                <LockClosedIcon class="h-5 w-5" />
                <span>Encryption</span>
              </button>
              <button class="action-button">
                <EyeIcon class="h-5 w-5" />
                <span>Monitoring</span>
              </button>
              <button class="action-button">
                <DocumentIcon class="h-5 w-5" />
                <span>Security Report</span>
              </button>
            </div>
          </div>
        </div>

        <!-- Security Settings -->
        <div class="card">
          <div class="card-header">
            <h2 class="card-title">Settings</h2>
          </div>
          <div class="card-content">
            <div class="space-y-4">
              <div class="setting-item">
                <label class="text-sm font-medium text-text">Auto-block threats</label>
                <input type="checkbox" checked class="toggle" />
              </div>
              <div class="setting-item">
                <label class="text-sm font-medium text-text">Real-time monitoring</label>
                <input type="checkbox" checked class="toggle" />
              </div>
              <div class="setting-item">
                <label class="text-sm font-medium text-text">Email alerts</label>
                <input type="checkbox" class="toggle" />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import {
  ShieldCheckIcon,
  ExclamationTriangleIcon,
  ShieldExclamationIcon,
  EyeIcon,
  ArrowPathIcon,
  PlusIcon,
  LockClosedIcon,
  DocumentIcon,
  CheckCircleIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'

const securityEvents = ref([
  {
    id: 1,
    title: 'Suspicious Login Attempt',
    description: 'Multiple failed login attempts from IP 192.168.1.100',
    severity: 'high',
    timestamp: '2 minutes ago',
    source: 'Login System'
  },
  {
    id: 2,
    title: 'Firewall Rule Triggered',
    description: 'Blocked connection attempt on port 22',
    severity: 'medium',
    timestamp: '5 minutes ago',
    source: 'Firewall'
  },
  {
    id: 3,
    title: 'Certificate Renewed',
    description: 'SSL certificate automatically renewed',
    severity: 'low',
    timestamp: '1 hour ago',
    source: 'Certificate Manager'
  }
])

const firewallRules = ref([
  {
    id: 1,
    name: 'Block SSH Brute Force',
    description: 'Blocks IPs after 5 failed SSH attempts',
    status: 'active',
    action: 'BLOCK'
  },
  {
    id: 2,
    name: 'Allow VPN Traffic',
    description: 'Allows WireGuard VPN connections',
    status: 'active',
    action: 'ALLOW'
  },
  {
    id: 3,
    name: 'Rate Limit API',
    description: 'Limits API requests per IP',
    status: 'inactive',
    action: 'LIMIT'
  }
])

const securityScore = ref(92)
const threats = ref(0)
const blockedAttacks = ref(47)
const monitoring = ref('Active')

function getSeverityClass(severity: string) {
  switch (severity) {
    case 'high':
      return 'border-l-4 border-l-red-500'
    case 'medium':
      return 'border-l-4 border-l-yellow-500'
    case 'low':
      return 'border-l-4 border-l-green-500'
    default:
      return 'border-l-4 border-l-gray-500'
  }
}

function getSeverityIconClass(severity: string) {
  switch (severity) {
    case 'high':
      return 'bg-red-100 text-red-600'
    case 'medium':
      return 'bg-yellow-100 text-yellow-600'
    case 'low':
      return 'bg-green-100 text-green-600'
    default:
      return 'bg-gray-100 text-gray-600'
  }
}

function getSeverityIcon(severity: string) {
  switch (severity) {
    case 'high':
      return XCircleIcon
    case 'medium':
      return ExclamationTriangleIcon
    case 'low':
      return CheckCircleIcon
    default:
      return EyeIcon
  }
}

function getSeverityBadgeClass(severity: string) {
  switch (severity) {
    case 'high':
      return 'badge-danger'
    case 'medium':
      return 'badge-warning'
    case 'low':
      return 'badge-success'
    default:
      return 'badge-secondary'
  }
}
</script>

<style scoped>
.security-event {
  @apply flex items-start justify-between p-3 rounded-lg border border-border hover:bg-surface-secondary transition-colors;
}

.event-icon {
  @apply w-8 h-8 rounded-full flex items-center justify-center;
}

.firewall-rule {
  @apply flex items-center justify-between p-2 rounded border border-border;
}

.setting-item {
  @apply flex items-center justify-between;
}

.toggle {
  @apply form-checkbox h-4 w-4 text-primary-600 rounded border-border focus:ring-primary-500;
}

.action-button {
  @apply w-full flex items-center space-x-3 px-3 py-2 text-left text-sm text-text-secondary hover:text-text hover:bg-surface-secondary rounded-md transition-colors;
}
</style>
