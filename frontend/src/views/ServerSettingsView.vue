<template>
  <div class="min-h-screen bg-background">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="py-6">
          <div class="md:flex md:items-center md:justify-between">
            <div class="flex-1 min-w-0">
              <h1 class="text-2xl font-bold leading-7 text-text sm:text-3xl sm:truncate">
                Server Settings
              </h1>
              <p class="mt-1 text-sm text-text-secondary">
                Configure server infrastructure, SSL certificates, and system settings
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Horizontal Tabs -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <nav class="-mb-px flex space-x-8" aria-label="Tabs">
          <button
            v-for="tab in serverSettingsTabs"
            :key="tab.id"
            @click="activeTab = tab.id"
            :class="[
              'group inline-flex items-center py-4 px-1 border-b-2 font-medium text-sm whitespace-nowrap',
              activeTab === tab.id
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:text-text hover:border-border-secondary'
            ]"
          >
            <component 
              :is="tab.icon" 
              :class="[
                'mr-2 h-5 w-5',
                activeTab === tab.id
                  ? 'text-primary-500 dark:text-primary-400'
                  : 'text-text-tertiary group-hover:text-text-secondary'
              ]" 
            />
            {{ tab.name }}
          </button>
        </nav>
      </div>
    </div>

    <!-- Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- SSL Configuration -->
      <div v-if="activeTab === 'ssl'">
        <SSLConfiguration />
      </div>

      <!-- System Configuration -->
      <div v-if="activeTab === 'system'" class="space-y-6">
        <div class="bg-surface rounded-lg shadow border border-border">
          <div class="px-6 py-4 border-b border-border">
            <h3 class="text-lg font-medium text-text">System Configuration</h3>
            <p class="mt-1 text-sm text-text-secondary">Configure basic system settings and preferences</p>
          </div>
          <div class="px-6 py-4 space-y-6">
            <div>
              <label class="block text-sm font-medium text-text mb-2">Server Hostname</label>
              <input 
                type="text" 
                v-model="serverSettings.system.hostname"
                class="input" 
                placeholder="server.privycs.com" 
              />
              <p class="mt-1 text-xs text-text-tertiary">The hostname for this server instance</p>
            </div>

            <div>
              <label class="block text-sm font-medium text-text mb-2">System Timezone</label>
              <select v-model="serverSettings.system.timezone" class="input">
                <option value="UTC">UTC</option>
                <option value="Europe/Berlin">Europe/Berlin</option>
                <option value="America/New_York">America/New_York</option>
              </select>
            </div>

            <div>
              <label class="block text-sm font-medium text-text mb-2">Log Level</label>
              <select v-model="serverSettings.system.logLevel" class="input">
                <option value="info">Info</option>
                <option value="debug">Debug</option>
                <option value="warning">Warning</option>
                <option value="error">Error</option>
              </select>
            </div>
          </div>
          <div class="px-6 py-4 border-t border-border bg-surface-secondary">
            <button 
              @click="saveSystemSettings" 
              :disabled="isSaving"
              class="btn btn-primary"
            >
              <span v-if="isSaving">Saving...</span>
              <span v-else>Save System Settings</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Network Configuration -->
      <div v-if="activeTab === 'network'" class="space-y-6">
        <div class="bg-surface rounded-lg shadow border border-border">
          <div class="px-6 py-4 border-b border-border">
            <h3 class="text-lg font-medium text-text">Network Configuration</h3>
            <p class="mt-1 text-sm text-text-secondary">Configure network settings and DNS</p>
          </div>
          <div class="px-6 py-4 space-y-6">
            <div>
              <label class="block text-sm font-medium text-text mb-2">Primary DNS</label>
              <input 
                type="text" 
                v-model="serverSettings.network.primaryDns"
                class="input" 
                placeholder="1.1.1.1" 
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-text mb-2">Secondary DNS</label>
              <input 
                type="text" 
                v-model="serverSettings.network.secondaryDns"
                class="input" 
                placeholder="8.8.8.8" 
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-text mb-2">Default Gateway</label>
              <input 
                type="text" 
                v-model="serverSettings.network.defaultGateway"
                class="input" 
                placeholder="10.0.0.1" 
              />
            </div>
          </div>
          <div class="px-6 py-4 border-t border-border bg-surface-secondary">
            <button 
              @click="saveNetworkSettings" 
              :disabled="isSaving"
              class="btn btn-primary"
            >
              <span v-if="isSaving">Saving...</span>
              <span v-else>Save Network Settings</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Security Configuration -->
      <div v-if="activeTab === 'security'" class="space-y-6">
        <div class="bg-surface rounded-lg shadow border border-border">
          <div class="px-6 py-4 border-b border-border">
            <h3 class="text-lg font-medium text-text">Security Configuration</h3>
            <p class="mt-1 text-sm text-text-secondary">Configure security settings and policies</p>
          </div>
          <div class="px-6 py-4 space-y-6">
            <div class="flex items-center justify-between">
              <div>
                <label class="text-sm font-medium text-text">Firewall Enabled</label>
                <p class="text-xs text-text-secondary">Enable server firewall protection</p>
              </div>
              <input 
                type="checkbox" 
                v-model="serverSettings.security.firewallEnabled"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded" 
              />
            </div>

            <div class="flex items-center justify-between">
              <div>
                <label class="text-sm font-medium text-text">Auto Security Updates</label>
                <p class="text-xs text-text-secondary">Automatically install security patches</p>
              </div>
              <input 
                type="checkbox" 
                v-model="serverSettings.security.autoSecurityUpdates"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded" 
              />
            </div>

            <div class="flex items-center justify-between">
              <div>
                <label class="text-sm font-medium text-text">SSH Key Authentication</label>
                <p class="text-xs text-text-secondary">Require SSH keys for server access</p>
              </div>
              <input 
                type="checkbox" 
                v-model="serverSettings.security.sshKeyAuthentication"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded" 
              />
            </div>
          </div>
          <div class="px-6 py-4 border-t border-border bg-surface-secondary">
            <button 
              @click="saveSecuritySettings" 
              :disabled="isSaving"
              class="btn btn-primary"
            >
              <span v-if="isSaving">Saving...</span>
              <span v-else>Save Security Settings</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Backup Configuration -->
      <div v-if="activeTab === 'backup'" class="space-y-6">
        <div class="bg-surface rounded-lg shadow border border-border">
          <div class="px-6 py-4 border-b border-border">
            <h3 class="text-lg font-medium text-text">Backup Configuration</h3>
            <p class="mt-1 text-sm text-text-secondary">Configure backup settings and retention policies</p>
          </div>
          <div class="px-6 py-4 space-y-6">
            <div class="flex items-center justify-between">
              <div>
                <label class="text-sm font-medium text-text">Automatic Backups</label>
                <p class="text-xs text-text-secondary">Enable daily configuration backups</p>
              </div>
              <input 
                type="checkbox" 
                v-model="serverSettings.backup.automaticBackups"
                class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded" 
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-text mb-2">Backup Retention</label>
              <select v-model="serverSettings.backup.backupRetention" class="input">
                <option value="7">7 days</option>
                <option value="30">30 days</option>
                <option value="90">90 days</option>
                <option value="365">1 year</option>
              </select>
            </div>

            <div>
              <label class="block text-sm font-medium text-text mb-2">Backup Location</label>
              <input 
                type="text" 
                v-model="serverSettings.backup.backupLocation"
                class="input" 
                placeholder="/var/backups/privycs" 
              />
            </div>
          </div>
          <div class="px-6 py-4 border-t border-border bg-surface-secondary">
            <button 
              @click="saveBackupSettings" 
              :disabled="isSaving"
              class="btn btn-primary"
            >
              <span v-if="isSaving">Saving...</span>
              <span v-else>Save Backup Settings</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import {
  LockClosedIcon,
  Cog6ToothIcon,
  GlobeAltIcon,
  ShieldCheckIcon,
  DocumentArrowDownIcon
} from '@heroicons/vue/24/outline'
import SSLConfiguration from './settings/SSLConfiguration.vue'
import { useToast } from '@/composables/useToast'
import { getAPIConfigAsync } from '@/config/api'
import axios from 'axios'

const { showToast } = useToast()

const activeTab = ref('ssl')

// Server settings data
const serverSettings = ref({
  system: {
    hostname: '',
    timezone: 'UTC',
    logLevel: 'info'
  },
  network: {
    primaryDns: '',
    secondaryDns: '',
    defaultGateway: ''
  },
  security: {
    firewallEnabled: true,
    autoSecurityUpdates: true,
    sshKeyAuthentication: false
  },
  backup: {
    automaticBackups: true,
    backupRetention: '30',
    backupLocation: '/var/backups/privycs'
  }
})

// Loading state
const isLoading = ref(false)
const isSaving = ref(false)

const serverSettingsTabs = [
  {
    id: 'ssl',
    name: 'SSL/TLS Configuration',
    icon: LockClosedIcon
  },
  {
    id: 'system',
    name: 'System Configuration',
    icon: Cog6ToothIcon
  },
  {
    id: 'network',
    name: 'Network Configuration',
    icon: GlobeAltIcon
  },
  {
    id: 'security',
    name: 'Security Configuration',
    icon: ShieldCheckIcon
  },
  {
    id: 'backup',
    name: 'Backup Configuration',
    icon: DocumentArrowDownIcon
  },
]

// Load settings on component mount
const loadSettings = async () => {
  isLoading.value = true
  try {
    const { API_BASE_URL } = await getAPIConfigAsync()
    const response = await axios.get(`${API_BASE_URL}/api/v1/server/settings`)
    if (response.data.success) {
      // Merge loaded settings with defaults
      if (response.data.settings.system) {
        Object.assign(serverSettings.value.system, response.data.settings.system)
      }
      if (response.data.settings.network) {
        Object.assign(serverSettings.value.network, response.data.settings.network)
      }
      if (response.data.settings.security) {
        Object.assign(serverSettings.value.security, response.data.settings.security)
      }
      if (response.data.settings.backup) {
        Object.assign(serverSettings.value.backup, response.data.settings.backup)
      }
    }
  } catch (error) {
    console.warn('Could not load server settings:', error)
    // Fail silently - use defaults
  } finally {
    isLoading.value = false
  }
}

// Save individual setting categories
const saveSystemSettings = async () => {
  isSaving.value = true
  try {
    const { API_BASE_URL } = await getAPIConfigAsync()
    const response = await axios.post(`${API_BASE_URL}/api/v1/server/settings/system`, {
      settings: serverSettings.value.system
    })
    
    if (response.data.success) {
      showToast('System settings saved', 'System configuration has been saved successfully', 'success')
    } else {
      showToast('Save failed', response.data.message || 'Failed to save system settings', 'error')
    }
  } catch (error) {
    console.error('System settings save error:', error)
    showToast('Save failed', 'Could not save system settings', 'error')
  } finally {
    isSaving.value = false
  }
}

const saveNetworkSettings = async () => {
  isSaving.value = true
  try {
    const { API_BASE_URL } = await getAPIConfigAsync()
    const response = await axios.post(`${API_BASE_URL}/api/v1/server/settings/network`, {
      settings: serverSettings.value.network
    })
    
    if (response.data.success) {
      showToast('Network settings saved', 'Network configuration has been saved successfully', 'success')
    } else {
      showToast('Save failed', response.data.message || 'Failed to save network settings', 'error')
    }
  } catch (error) {
    console.error('Network settings save error:', error)
    showToast('Save failed', 'Could not save network settings', 'error')
  } finally {
    isSaving.value = false
  }
}

const saveSecuritySettings = async () => {
  isSaving.value = true
  try {
    const { API_BASE_URL } = await getAPIConfigAsync()
    const response = await axios.post(`${API_BASE_URL}/api/v1/server/settings/security`, {
      settings: serverSettings.value.security
    })
    
    if (response.data.success) {
      showToast('Security settings saved', 'Security configuration has been saved successfully', 'success')
    } else {
      showToast('Save failed', response.data.message || 'Failed to save security settings', 'error')
    }
  } catch (error) {
    console.error('Security settings save error:', error)
    showToast('Save failed', 'Could not save security settings', 'error')
  } finally {
    isSaving.value = false
  }
}

const saveBackupSettings = async () => {
  isSaving.value = true
  try {
    const { API_BASE_URL } = await getAPIConfigAsync()
    const response = await axios.post(`${API_BASE_URL}/api/v1/server/settings/backup`, {
      settings: serverSettings.value.backup
    })
    
    if (response.data.success) {
      showToast('Backup settings saved', 'Backup configuration has been saved successfully', 'success')
    } else {
      showToast('Save failed', response.data.message || 'Failed to save backup settings', 'error')
    }
  } catch (error) {
    console.error('Backup settings save error:', error)
    showToast('Save failed', 'Could not save backup settings', 'error')
  } finally {
    isSaving.value = false
  }
}

// Load settings when component mounts
onMounted(() => {
  loadSettings()
})
</script>

<style scoped>
.setting-group {
  @apply border-b border-border pb-6 last:border-b-0 last:pb-0;
}

.setting-label {
  @apply block text-sm font-medium text-text mb-1;
}

.form-input {
  @apply block w-full px-3 py-2 border border-border rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 bg-background text-text;
}

.form-select {
  @apply block px-3 py-2 border border-border rounded-md shadow-sm focus:outline-none focus:ring-primary-500 focus:border-primary-500 bg-background text-text;
}

.toggle {
  @apply form-checkbox h-5 w-5 text-primary-600 rounded border-border focus:ring-primary-500;
}
</style>