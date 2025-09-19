<template>
  <div class="space-y-8">
    <!-- SSL Status Card -->
    <div class="bg-surface rounded-lg shadow border border-border">
      <div class="px-6 py-4 border-b border-border">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg font-medium text-text">SSL Certificate Status</h3>
            <p class="mt-1 text-sm text-text-secondary">Current certificate status and configuration</p>
          </div>
          <div class="flex items-center space-x-3">
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                  :class="certificateStatusClass">
              <span class="w-2 h-2 mr-1.5 rounded-full" :class="certificateStatusDot"></span>
              {{ certificateStatus }}
            </span>
            <button @click="refreshStatus" 
                    :disabled="isLoading"
                    class="btn btn-secondary btn-sm">
              <ArrowPathIcon class="w-4 h-4 mr-1.5" />
              {{ isLoading ? 'Loading...' : 'Refresh' }}
            </button>
          </div>
        </div>
      </div>
      
      <div class="px-6 py-4">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <div>
            <dt class="text-sm font-medium text-text-secondary">Domain</dt>
            <dd class="mt-1 text-sm text-text">{{ config.domain || 'Not configured' }}</dd>
          </div>
          <div>
            <dt class="text-sm font-medium text-text-secondary">Expires</dt>
            <dd class="mt-1 text-sm text-text">{{ expiryDate || 'N/A' }}</dd>
          </div>
          <div>
            <dt class="text-sm font-medium text-text-secondary">Auto-Renewal</dt>
            <dd class="mt-1 text-sm text-text">{{ config.autoRenewal ? 'Enabled' : 'Disabled' }}</dd>
          </div>
        </div>
      </div>
    </div>

    <!-- Configuration Form -->
    <div class="grid grid-cols-1 gap-8 lg:grid-cols-2">
      <!-- Domain & Provider Settings -->
      <div class="bg-surface rounded-lg shadow border border-border">
        <div class="px-6 py-4 border-b border-border">
          <h3 class="text-lg font-medium text-text">Domain & Provider</h3>
          <p class="mt-1 text-sm text-text-secondary">Configure your domain and DNS provider settings</p>
        </div>
        <div class="px-6 py-4 space-y-6">
          <div>
            <label class="block text-sm font-medium text-text mb-2">Domain Name</label>
            <input 
              type="text" 
              v-model="config.domain"
              class="input"
              placeholder="privycs.com" 
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-2">Contact Email</label>
            <input 
              type="email" 
              v-model="config.email"
              class="input"
              placeholder="admin@privycs.com" 
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-2">DNS Provider</label>
            <select v-model="config.dnsProvider" class="input">
              <option value="">Select DNS Provider</option>
              <option value="cloudflare">Cloudflare</option>
              <option value="route53">AWS Route 53</option>
              <option value="digitalocean">DigitalOcean</option>
            </select>
          </div>

          <div v-if="config.dnsProvider" class="space-y-4">
            <div>
              <label class="block text-sm font-medium text-text mb-2">API Token</label>
              <div class="relative">
                <input 
                  :type="showApiToken ? 'text' : 'password'" 
                  v-model="config.apiToken"
                  class="input pr-10"
                  placeholder="Enter API token" 
                />
                <button
                  type="button"
                  @click="toggleApiTokenVisibility"
                  class="absolute inset-y-0 right-0 pr-3 flex items-center"
                >
                  <EyeIcon v-if="!showApiToken" class="h-5 w-5 text-text-tertiary" />
                  <EyeSlashIcon v-else class="h-5 w-5 text-text-tertiary" />
                </button>
              </div>
            </div>
            
            <div v-if="config.dnsProvider === 'cloudflare'">
              <label class="block text-sm font-medium text-text mb-2">Account ID</label>
              <input 
                type="text" 
                v-model="config.accountId"
                class="input"
                placeholder="Enter Cloudflare Account ID" 
              />
            </div>
          </div>
        </div>
        <div class="px-6 py-4 border-t border-border bg-surface-secondary">
          <button 
            @click="saveConfiguration" 
            :disabled="isSaving"
            class="btn btn-primary mr-3"
          >
            {{ isSaving ? 'Saving...' : 'Save Configuration' }}
          </button>
          <button 
            @click="testConfiguration" 
            :disabled="isTesting"
            class="btn btn-secondary"
          >
            {{ isTesting ? 'Testing...' : 'Test Configuration' }}
          </button>
        </div>
      </div>

      <!-- Certificate Settings -->
      <div class="bg-surface rounded-lg shadow border border-border">
        <div class="px-6 py-4 border-b border-border">
          <h3 class="text-lg font-medium text-text">Certificate Settings</h3>
          <p class="mt-1 text-sm text-text-secondary">Configure certificate generation options</p>
        </div>
        <div class="px-6 py-4 space-y-6">
          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-text">Auto-Renewal</label>
              <p class="text-xs text-text-secondary">Automatically renew certificates before expiration</p>
            </div>
            <input 
              type="checkbox" 
              v-model="config.autoRenewal"
              class="h-4 w-4 text-primary border-border rounded"
            />
          </div>

          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium text-text">Wildcard Certificate</label>
              <p class="text-xs text-text-secondary">Generate wildcard certificate for subdomains</p>
            </div>
            <input 
              type="checkbox" 
              v-model="config.wildcard"
              class="h-4 w-4 text-primary border-border rounded"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-2">Key Size</label>
            <select v-model="config.keySize" class="input">
              <option value="2048">2048 bits</option>
              <option value="4096">4096 bits</option>
            </select>
          </div>
        </div>
      </div>
    </div>

    <!-- Actions Section -->
    <div class="space-y-4">
      <!-- Certificate Options -->
      <div class="space-y-3">
        <!-- Dry Run Option -->
        <div class="flex items-center justify-end">
          <div class="flex items-center space-x-2">
            <input 
              id="dryRun" 
              v-model="dryRun" 
              type="checkbox" 
              class="h-4 w-4 text-primary border-border rounded"
            />
            <label for="dryRun" class="text-sm font-medium text-text-secondary cursor-pointer">
              Dry Run (Test Mode)
            </label>
            <div class="group relative ml-1">
              <QuestionMarkCircleIcon class="w-4 h-4 text-text-secondary cursor-help" />
              <div class="opacity-0 group-hover:opacity-100 absolute z-50 p-3 bg-surface border border-border rounded-lg shadow-lg text-xs text-text w-72 -top-20 -left-64 transition-opacity pointer-events-none">
                Validates configuration without creating actual certificates. Recommended for testing DNS and API connectivity.
              </div>
            </div>
          </div>
        </div>

        <!-- Force Creation Option -->
        <div class="flex items-center justify-end">
          <div class="flex items-center space-x-2">
            <input 
              id="forceCreation" 
              v-model="forceCreation" 
              type="checkbox" 
              class="h-4 w-4 text-warning-500 border-border rounded"
              :disabled="dryRun"
            />
            <label for="forceCreation" class="text-sm font-medium cursor-pointer" :class="dryRun ? 'text-text-tertiary' : 'text-text-secondary'">
              Force Creation
            </label>
            <div class="group relative ml-1">
              <QuestionMarkCircleIcon class="w-4 h-4 text-text-secondary cursor-help" />
              <div class="opacity-0 group-hover:opacity-100 absolute z-50 p-3 bg-surface border border-border rounded-lg shadow-lg text-xs text-text w-72 -top-20 -left-64 transition-opacity pointer-events-none">
                <span class="text-warning-600 font-medium">⚠️ Use with caution:</span> Forces new certificate creation even if the existing certificate is not yet due for renewal.
              </div>
            </div>
          </div>
        </div>

        <!-- Auto-Renewal Option -->
        <div class="flex items-center justify-end">
          <div class="flex items-center space-x-2">
            <input 
              id="autoRenewal" 
              v-model="config.autoRenewal" 
              type="checkbox" 
              class="h-4 w-4 text-success-500 border-border rounded"
              @change="updateAutoRenewal"
            />
            <label for="autoRenewal" class="text-sm font-medium text-text-secondary cursor-pointer">
              Auto-Renewal
            </label>
            <div class="group relative ml-1">
              <QuestionMarkCircleIcon class="w-4 h-4 text-text-secondary cursor-help" />
              <div class="opacity-0 group-hover:opacity-100 absolute z-50 p-3 bg-surface border border-border rounded-lg shadow-lg text-xs text-text w-72 -top-20 -left-64 transition-opacity pointer-events-none">
                Automatically renew SSL certificates when they are within 30 days of expiration. Runs daily at 2 AM.
              </div>
            </div>
            <span v-if="autoRenewalStatus.enabled" class="text-xs text-success-600 font-medium">
              ✓ Scheduled: {{ autoRenewalStatus.schedule || '0 2 * * *' }}
            </span>
          </div>
        </div>
      </div>
      
      <!-- Action Buttons -->
      <div class="flex justify-end space-x-3">
        <button 
          @click="generateCertificate" 
          :disabled="isGenerating || !config.domain || !config.dnsProvider" 
          class="btn btn-primary"
        >
          <LockClosedIcon class="w-4 h-4 mr-2" />
          {{ isGenerating ? (dryRun ? 'Testing...' : 'Generating...') : (dryRun ? 'Test Certificate' : 'Generate Certificate') }}
        </button>
        
        <button 
          @click="deployCertificate" 
          :disabled="isDeploying || certificateStatus !== 'Valid'" 
          class="btn btn-success"
        >
          <ArrowPathIcon class="w-4 h-4 mr-2" />
          {{ isDeploying ? 'Deploying...' : 'Deploy Certificate' }}
        </button>
      </div>
      
      <!-- Live Output Terminal -->
      <div v-if="showLiveOutput" class="mt-6">
        <div class="bg-gray-900 rounded-lg p-4 font-mono text-sm text-green-400 max-h-64 overflow-y-auto" ref="outputContainer">
          <div class="flex items-center justify-between mb-2">
            <span class="text-white font-semibold">SSL Operation Output</span>
            <button @click="clearOutput" class="text-gray-400 hover:text-white">
              <XMarkIcon class="w-4 h-4" />
            </button>
          </div>
          <div v-for="(line, index) in liveOutput" :key="index" class="leading-relaxed">
            {{ line }}
          </div>
          <div v-if="isGenerating || isDeploying" class="flex items-center mt-2">
            <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-green-400 mr-2"></div>
            <span>Processing...</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Recent Activity -->
    <div class="bg-surface rounded-lg shadow border border-border">
      <div class="px-6 py-4 border-b border-border">
        <h3 class="text-lg font-medium text-text">Recent Activity</h3>
        <p class="mt-1 text-sm text-text-secondary">SSL certificate operations history</p>
      </div>
      <div class="px-6 py-4">
        <div class="flow-root">
          <ul class="-mb-8">
            <li v-for="(activity, index) in recentActivity" :key="index">
              <div class="relative pb-8" v-if="index !== recentActivity.length - 1">
                <span class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-border"></span>
                <div class="relative flex space-x-3">
                  <div>
                    <span :class="[
                      'h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-background',
                      activity.type === 'success' ? 'bg-green-500' : 
                      activity.type === 'error' ? 'bg-red-500' : 'bg-blue-500'
                    ]">
                      <CheckCircleIcon v-if="activity.type === 'success'" class="h-5 w-5 text-white" />
                      <ExclamationTriangleIcon v-else-if="activity.type === 'error'" class="h-5 w-5 text-white" />
                      <InformationCircleIcon v-else class="h-5 w-5 text-white" />
                    </span>
                  </div>
                  <div class="min-w-0 flex-1 pt-1.5">
                    <div>
                      <p class="text-sm text-text">{{ activity.message }}</p>
                      <p class="mt-0.5 text-xs text-text-secondary">{{ activity.timestamp }}</p>
                    </div>
                  </div>
                </div>
              </div>
              <div v-else class="relative flex space-x-3 pb-6">
                <div>
                  <span :class="[
                    'h-8 w-8 rounded-full flex items-center justify-center ring-8 ring-background',
                    activity.type === 'success' ? 'bg-green-500' : 
                    activity.type === 'error' ? 'bg-red-500' : 'bg-blue-500'
                  ]">
                    <CheckCircleIcon v-if="activity.type === 'success'" class="h-5 w-5 text-white" />
                    <ExclamationTriangleIcon v-else-if="activity.type === 'error'" class="h-5 w-5 text-white" />
                    <InformationCircleIcon v-else class="h-5 w-5 text-white" />
                  </span>
                </div>
                <div class="min-w-0 flex-1 pt-1.5">
                  <div>
                    <p class="text-sm text-text">{{ activity.message }}</p>
                    <p class="mt-0.5 text-xs text-text-secondary">{{ activity.timestamp }}</p>
                  </div>
                </div>
              </div>
            </li>
          </ul>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, nextTick, watch } from 'vue'
import {
  ArrowPathIcon,
  CheckCircleIcon,
  LockClosedIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  EyeIcon,
  EyeSlashIcon,
  QuestionMarkCircleIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { API_ENDPOINTS, buildApiUrl } from '@/config/api'
import axios from 'axios'

const { addToast } = useToast()

// Loading states
const isLoading = ref(false)
const isSaving = ref(false)
const isTesting = ref(false)
const isGenerating = ref(false)
const isDeploying = ref(false)

// UI states
const showApiToken = ref(false)
const dryRun = ref(true)
const forceCreation = ref(false)
const showLiveOutput = ref(false)

// Auto-renewal state
const autoRenewalStatus = ref({
  enabled: false,
  schedule: '0 2 * * *'
})

// Watch dryRun to disable forceCreation when in test mode
watch(dryRun, (newVal) => {
  if (newVal) {
    forceCreation.value = false
  }
})

// Live output
const liveOutput = ref([])
const outputContainer = ref(null)
let websocket = null

// Configuration data
const config = ref({
  domain: '',
  email: '',
  dnsProvider: '',
  apiToken: '',
  accountId: '',
  autoRenewal: true,
  wildcard: false,
  keySize: '2048'
})

// Status data
const certificateStatus = ref('Not configured')
const expiryDate = ref(null)

// Recent activity
const recentActivity = ref([
  {
    type: 'info',
    message: 'SSL configuration page loaded',
    timestamp: 'Just now'
  }
])

// Computed properties
const certificateStatusClass = computed(() => {
  switch (certificateStatus.value) {
    case 'Valid':
      return 'bg-green-100 text-green-800 dark:bg-green-900/20 dark:text-green-400'
    case 'Expiring':
      return 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/20 dark:text-yellow-400'
    case 'Expired':
      return 'bg-red-100 text-red-800 dark:bg-red-900/20 dark:text-red-400'
    default:
      return 'bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-300'
  }
})

const certificateStatusDot = computed(() => {
  switch (certificateStatus.value) {
    case 'Valid':
      return 'bg-green-500'
    case 'Expiring':
      return 'bg-yellow-500'
    case 'Expired':
      return 'bg-red-500'
    default:
      return 'bg-gray-400'
  }
})

// Methods
const toggleApiTokenVisibility = () => {
  showApiToken.value = !showApiToken.value
}

const addActivity = (type, message) => {
  recentActivity.value.unshift({
    type,
    message,
    timestamp: 'Just now'
  })
  
  // Keep only last 10 activities
  if (recentActivity.value.length > 10) {
    recentActivity.value = recentActivity.value.slice(0, 10)
  }
}

const addOutputLine = (line) => {
  liveOutput.value.push(line)
  nextTick(() => {
    if (outputContainer.value) {
      outputContainer.value.scrollTop = outputContainer.value.scrollHeight
    }
  })
}

const clearOutput = () => {
  liveOutput.value = []
}

const connectWebSocket = () => {
  try {
    const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    // Use nginx routing for WebSocket - ALWAYS use app domain
    const hostname = window.location.hostname
    const wsUrl = hostname.includes('privycs.com') 
      ? `${wsProtocol}//${hostname}/ws/ssl-output`  // nginx routing
      : `${wsProtocol}//${hostname}:8090/ws/ssl-output`  // local dev
    
    websocket = new WebSocket(wsUrl)
    
    websocket.onopen = () => {
      addOutputLine('Connected to SSL output stream...')
    }
    
    websocket.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data)
        if (data.type === 'output' && data.message) {
          addOutputLine(data.message)
        }
      } catch (error) {
        addOutputLine(event.data)
      }
    }
    
    websocket.onclose = () => {
      addOutputLine('SSL operation completed.')
    }
    
    websocket.onerror = () => {
      addOutputLine('Note: Live output streaming requires backend WebSocket support.')
    }
  } catch (error) {
    addOutputLine('Note: Live output streaming requires backend WebSocket support.')
  }
}

const disconnectWebSocket = () => {
  if (websocket) {
    websocket.close()
    websocket = null
  }
}

const refreshStatus = async () => {
  if (!config.value.domain) {
    addToast('Domain required', 'Please configure a domain first', 'warning')
    return
  }
  
  isLoading.value = true
  try {
    const response = await axios.get(buildApiUrl(API_ENDPOINTS.SSL_CERTIFICATE_STATUS(config.value.domain)))
    
    // Das Backend liefert direkt die Certificate-Daten
    if (response.data.exists && response.data.isValid) {
      certificateStatus.value = response.data.daysLeft > 30 ? 'Valid' : 'Expiring'
      expiryDate.value = response.data.notAfter || null
      addToast('Status refreshed', 'Certificate status updated', 'success')
      addActivity('success', 'Certificate status refreshed')
    } else {
      certificateStatus.value = 'Not configured'
      expiryDate.value = null
      addToast('Status refreshed', 'No valid certificate found', 'warning')
      addActivity('warning', 'No valid certificate found')
    }
  } catch (error) {
    console.error('Status refresh error:', error)
    addToast('Refresh failed', 'Could not connect to SSL service', 'error')
    addActivity('error', 'Could not connect to SSL service')
  } finally {
    isLoading.value = false
  }
}

const loadConfiguration = async () => {
  try {
    const response = await axios.get(buildApiUrl(API_ENDPOINTS.SSL_CONFIG))
    if (response.data.success && response.data.config) {
      Object.assign(config.value, response.data.config)
      // Automatisch Status laden wenn Domain konfiguriert ist
      if (config.value.domain) {
        await refreshStatus()
      }
    }
  } catch (error) {
    console.warn('Could not load SSL configuration:', error)
  }
}

const saveConfiguration = async () => {
  isSaving.value = true
  try {
    const response = await axios.post(buildApiUrl(API_ENDPOINTS.SSL_CONFIG), {
      domain: config.value.domain,
      email: config.value.email,
      dnsProvider: config.value.dnsProvider,
      apiToken: config.value.apiToken,
      accountId: config.value.accountId,
      autoRenewal: config.value.autoRenewal,
      wildcard: config.value.wildcard,
      keySize: parseInt(config.value.keySize)
    })
    
    if (response.data.success) {
      addToast('Configuration saved', 'SSL configuration saved successfully', 'success')
      addActivity('success', 'SSL configuration saved')
    } else {
      addToast('Save failed', response.data.message || 'Failed to save configuration', 'error')
      addActivity('error', `Configuration save failed: ${response.data.message}`)
    }
  } catch (error) {
    console.error('SSL configuration save error:', error)
    addToast('Save failed', 'Could not save SSL configuration', 'error')
    addActivity('error', 'Could not save SSL configuration')
  } finally {
    isSaving.value = false
  }
}

const testConfiguration = async () => {
  if (!config.value.domain || !config.value.dnsProvider || !config.value.apiToken) {
    addToast('Configuration incomplete', 'Please fill in domain, DNS provider, and API token', 'warning')
    return
  }
  
  isTesting.value = true
  try {
    let dnsCredentials = {}
    if (config.value.dnsProvider === 'cloudflare') {
      dnsCredentials = {
        apiToken: config.value.apiToken,
        accountId: config.value.accountId
      }
    } else if (config.value.dnsProvider === 'route53') {
      dnsCredentials = {
        accessKeyId: config.value.apiToken,
        secretAccessKey: config.value.apiSecret
      }
    } else if (config.value.dnsProvider === 'digitalocean') {
      dnsCredentials = {
        token: config.value.apiToken
      }
    }
    
    const response = await axios.post(buildApiUrl(API_ENDPOINTS.SSL_TEST), {
      domain: config.value.domain,
      dnsProvider: config.value.dnsProvider,
      dnsCredentials: dnsCredentials,
      email: config.value.email
    })
    
    if (response.data.success) {
      addToast('Configuration valid', 'DNS provider configuration is working', 'success')
      addActivity('success', `Configuration test successful for ${config.value.dnsProvider}`)
    } else {
      addToast('Configuration failed', response.data.message || 'Configuration test failed', 'error')
      addActivity('error', `Configuration test failed: ${response.data.message}`)
    }
  } catch (error) {
    console.error('Configuration test error:', error)
    const errorMessage = error.response?.data?.message || 'Could not connect to SSL service'
    addToast('Test failed', errorMessage, 'error')
    addActivity('error', `Configuration test failed: ${errorMessage}`)
  } finally {
    isTesting.value = false
  }
}

const generateCertificate = async () => {
  if (!config.value.domain || !config.value.dnsProvider || !config.value.apiToken) {
    addToast('Configuration incomplete', 'Please complete the configuration and test it first', 'warning')
    return
  }
  
  isGenerating.value = true
  showLiveOutput.value = true
  liveOutput.value = []
  
  // Note: WebSocket SSL output not yet implemented in backend
  // connectWebSocket()
  
  try {
    const action = dryRun.value ? 'Testing certificate configuration' : 'Generating SSL certificate'
    addToast('Operation started', action, 'info')
    addOutputLine(`Starting ${action.toLowerCase()}...`)
    addActivity('info', action)
    
    // Prepare DNS credentials based on provider
    let dnsCredentials = {}
    if (config.value.dnsProvider === 'cloudflare') {
      dnsCredentials = {
        apiToken: config.value.apiToken,
        accountId: config.value.accountId
      }
    } else if (config.value.dnsProvider === 'route53') {
      dnsCredentials = {
        accessKeyId: config.value.apiToken,
        secretAccessKey: config.value.apiSecret
      }
    } else if (config.value.dnsProvider === 'digitalocean') {
      dnsCredentials = {
        token: config.value.apiToken
      }
    }

    const certData = dryRun.value ? {
      // Test endpoint expects this format
      domain: config.value.domain,
      dnsProvider: config.value.dnsProvider,
      dnsCredentials: dnsCredentials
    } : {
      // Generate endpoint expects this format  
      domain: config.value.domain,
      email: config.value.email,
      dns_provider: config.value.dnsProvider,
      api_token: config.value.apiToken,
      wildcard: config.value.wildcard,
      autoRenewal: config.value.autoRenewal,
      keySize: parseInt(config.value.keySize),
      dryRun: false,
      force: forceCreation.value
    }
    
    const endpoint = dryRun.value 
      ? API_ENDPOINTS.SSL_TEST
      : API_ENDPOINTS.SSL_CERTIFICATE_GENERATE(config.value.domain)
    
    addOutputLine('Contacting certificate authority...')
    addOutputLine('Validating domain ownership...')
    
    const response = await axios.post(buildApiUrl(endpoint), certData)
    
    // Handle streaming response - parse all lines and show output
    let finalResult = response.data
    if (typeof response.data === 'string') {
      // Parse streaming response - show all output and get final result
      const lines = response.data.trim().split('\n')
      for (const line of lines) {
        try {
          const parsed = JSON.parse(line)
          if (parsed.type === 'output' && parsed.message) {
            // Show raw Certbot output
            addOutputLine(parsed.message)
          } else if (parsed.type === 'progress' && parsed.message) {
            // Show progress messages
            addOutputLine(parsed.message)
          } else if (parsed.type === 'success' || parsed.type === 'error' || parsed.type === 'info' || parsed.success !== undefined) {
            // This is the final result
            finalResult = parsed
          }
        } catch (e) {
          // Skip invalid JSON lines or show as raw text
          if (line.trim()) {
            addOutputLine(line)
          }
        }
      }
    }
    
    if (finalResult.success || finalResult.type === 'success' || finalResult.type === 'info') {
      let message, toastType, operation, outputIcon
      
      if (dryRun.value) {
        // For dry run, show the actual API message
        message = finalResult.message || 'Certificate test completed successfully'
        toastType = 'success'
        operation = 'Configuration test'
        outputIcon = '✓'
      } else if (finalResult.type === 'info') {
        // Certificate exists but is not due for renewal (info type from backend)
        message = finalResult.message || 'Certificate not yet due for renewal'
        toastType = 'info'
        operation = 'Certificate status'
        outputIcon = 'ℹ'
      } else {
        // New certificate generated or existing certificate check by message content
        const isNotDueForRenewal = finalResult.message && finalResult.message.includes('not yet due for renewal')
        if (isNotDueForRenewal) {
          message = 'Certificate not yet due for renewal - existing certificate is still valid'
          toastType = 'info'
          operation = 'Certificate check'
          outputIcon = 'ℹ'
        } else {
          message = finalResult.message || 'SSL certificate generated successfully'
          toastType = 'success'
          operation = 'Operation completed'
          outputIcon = '✓'
        }
      }
      
      addToast(operation, message, toastType)
      addOutputLine(`${outputIcon} ${message}`)
      addActivity(toastType, message)
      
      if (!dryRun.value && finalResult.type !== 'info' && !message.includes('not yet due for renewal')) {
        // Only update status if certificate was actually generated
        certificateStatus.value = 'Valid'
        expiryDate.value = response.data.expiryDate || '90 days from now'
        setTimeout(() => refreshStatus(), 2000)
      }
    } else {
      const operation = dryRun.value ? 'Test' : 'Generation'
      const message = finalResult.message || `Certificate ${operation.toLowerCase()} failed`
      addToast(`${operation} failed`, message, 'error')
      addOutputLine(`✗ ${message}`)
      addActivity('error', message)
    }
  } catch (error) {
    console.error('Certificate operation error:', error)
    const errorMessage = error.response?.data?.message || 'Could not connect to SSL service'
    const operation = dryRun.value ? 'Test' : 'Generation'
    addToast(`${operation} failed`, errorMessage, 'error')
    addOutputLine(`✗ ${errorMessage}`)
    addActivity('error', errorMessage)
  } finally {
    isGenerating.value = false
    setTimeout(() => {
      disconnectWebSocket()
    }, 3000)
  }
}

const deployCertificate = async () => {
  if (certificateStatus.value !== 'Valid') {
    addToast('No valid certificate', 'Please generate a valid certificate first', 'warning')
    return
  }
  
  isDeploying.value = true
  showLiveOutput.value = true
  liveOutput.value = []
  
  // Note: WebSocket SSL output not yet implemented in backend
  // connectWebSocket()
  
  try {
    addToast('Deploying certificate', 'Deploying SSL certificate to server', 'info')
    addOutputLine('Starting certificate deployment...')
    addActivity('info', 'Certificate deployment started')
    
    const response = await axios.post(buildApiUrl(API_ENDPOINTS.SSL_CERTIFICATE_DEPLOY(config.value.domain)), {
      domain: config.value.domain,
      reloadServices: true
    })
    
    addOutputLine('Installing certificate files...')
    addOutputLine('Reloading web server...')
    
    if (response.data.success) {
      addToast('Certificate deployed', 'SSL certificate deployed successfully', 'success')
      addOutputLine('✓ Certificate deployed successfully')
      addActivity('success', 'Certificate deployed successfully')
      setTimeout(() => refreshStatus(), 2000)
    } else {
      const message = response.data.message || 'Certificate deployment failed'
      addToast('Deployment failed', message, 'error')
      addOutputLine(`✗ ${message}`)
      addActivity('error', message)
    }
  } catch (error) {
    console.error('Certificate deployment error:', error)
    const errorMessage = error.response?.data?.message || 'Could not connect to SSL service'
    addToast('Deployment failed', errorMessage, 'error')
    addOutputLine(`✗ ${errorMessage}`)
    addActivity('error', errorMessage)
  } finally {
    isDeploying.value = false
    setTimeout(() => {
      disconnectWebSocket()
    }, 3000)
  }
}

// Auto-renewal functions
const loadAutoRenewalStatus = async () => {
  if (!config.value.domain) return
  
  try {
    const response = await axios.get(buildApiUrl(API_ENDPOINTS.SSL_AUTO_RENEWAL_STATUS(config.value.domain)))
    if (response.data.success) {
      autoRenewalStatus.value.enabled = response.data.enabled
      autoRenewalStatus.value.schedule = response.data.schedule || '0 2 * * *'
      config.value.autoRenewal = response.data.enabled
    }
  } catch (error) {
    console.warn('Could not load auto-renewal status:', error)
    // Don't show error to user - auto-renewal status is optional
  }
}

const updateAutoRenewal = async () => {
  if (!config.value.domain) {
    addToast('Domain required', 'Please configure a domain first', 'warning')
    config.value.autoRenewal = false
    return
  }
  
  try {
    const response = await axios.post(buildApiUrl(API_ENDPOINTS.SSL_AUTO_RENEWAL_CONFIGURE), {
      domain: config.value.domain,
      enabled: config.value.autoRenewal,
      schedule: autoRenewalStatus.value.schedule
    })
    
    if (response.data.success) {
      autoRenewalStatus.value.enabled = config.value.autoRenewal
      const action = config.value.autoRenewal ? 'enabled' : 'disabled'
      addToast(`Auto-renewal ${action}`, response.data.message, 'success')
      addActivity('success', `Auto-renewal ${action} for ${config.value.domain}`)
    } else {
      config.value.autoRenewal = !config.value.autoRenewal // Revert on failure
      addToast('Configuration failed', response.data.message || 'Failed to update auto-renewal', 'error')
    }
  } catch (error) {
    console.error('Auto-renewal configuration error:', error)
    config.value.autoRenewal = !config.value.autoRenewal // Revert on failure
    const errorMessage = error.response?.data?.message || 'Could not update auto-renewal configuration'
    addToast('Update failed', errorMessage, 'error')
  }
}

// Load configuration on component mount
onMounted(() => {
  loadConfiguration()
  setTimeout(() => {
    loadAutoRenewalStatus()
  }, 500) // Load after main config
})
</script>