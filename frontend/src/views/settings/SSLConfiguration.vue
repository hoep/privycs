<template>
  <div class="grid grid-cols-1 gap-x-8 gap-y-8 py-10 md:grid-cols-3">
    <div class="px-4 sm:px-0">
      <h2 class="text-base/7 font-semibold text-text">SSL/TLS Configuration</h2>
      <p class="mt-1 text-sm/6 text-text-secondary">Configure SSL certificates, domain settings, and automatic renewal for secure connections.</p>
    </div>

    <form class="bg-surface rounded-lg shadow border border-border sm:rounded-xl md:col-span-2">
      <div class="px-4 py-6 sm:p-8">
        <div class="grid max-w-2xl grid-cols-1 gap-x-6 gap-y-8 sm:grid-cols-6">
          
          <!-- SSL Status Section -->
          <div class="col-span-full">
            <h3 class="text-base/7 font-semibold text-text">Certificate Status</h3>
            <p class="mt-1 text-sm/6 text-text-secondary">Current SSL certificate status and validity information.</p>
          </div>

          <div class="col-span-full">
            <div class="rounded-lg border border-border p-4 bg-surface-secondary">
              <div class="flex items-center justify-between">
                <div class="flex items-center space-x-3">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                        :class="certificateStatusClass">
                    <span class="w-2 h-2 mr-1.5 rounded-full" :class="certificateStatusDot"></span>
                    {{ certificateStatus }}
                  </span>
                  <span class="text-sm text-text-secondary">{{ expiryDate || 'No certificate configured' }}</span>
                </div>
                <button @click="refreshStatus" 
                        :disabled="isLoading"
                        class="rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text border border-border hover:bg-surface-tertiary disabled:opacity-50">
                  <ArrowPathIcon class="w-4 h-4 mr-1.5 inline" />
                  {{ isLoading ? 'Loading...' : 'Refresh' }}
                </button>
              </div>
            </div>
          </div>

          <!-- Domain Configuration -->
          <div class="col-span-full">
            <h3 class="text-base/7 font-semibold text-text">Domain Configuration</h3>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure your domain and contact information for SSL certificates.</p>
          </div>

          <div class="sm:col-span-3">
            <label for="domain" class="block text-sm/6 font-medium text-text">Domain Name</label>
            <div class="mt-2">
              <input 
                type="text" 
                id="domain"
                v-model="config.domain"
                class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                placeholder="privycs.com" 
              />
            </div>
          </div>

          <div class="sm:col-span-3">
            <label for="email" class="block text-sm/6 font-medium text-text">Contact Email</label>
            <div class="mt-2">
              <input 
                type="email" 
                id="email"
                v-model="config.email"
                class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                placeholder="admin@privycs.com" 
              />
            </div>
          </div>

          <!-- DNS Provider Configuration -->
          <div class="col-span-full">
            <h3 class="text-base/7 font-semibold text-text">DNS Provider</h3>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure your DNS provider for automatic domain validation.</p>
          </div>

          <div class="sm:col-span-3">
            <label for="dns_provider" class="block text-sm/6 font-medium text-text">DNS Provider</label>
            <div class="mt-2">
              <select 
                id="dns_provider"
                v-model="config.dnsProvider" 
                class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
              >
                <option value="">Select DNS Provider</option>
                <option value="cloudflare">Cloudflare</option>
                <option value="route53">AWS Route 53</option>
                <option value="digitalocean">DigitalOcean</option>
              </select>
            </div>
          </div>

          <div v-if="config.dnsProvider" class="sm:col-span-3">
            <label for="api_token" class="block text-sm/6 font-medium text-text">API Token</label>
            <div class="mt-2 relative">
              <input 
                :type="showApiToken ? 'text' : 'password'" 
                id="api_token"
                v-model="config.apiToken"
                class="block w-full rounded-md bg-background px-3 py-1.5 pr-10 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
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

          <div v-if="config.dnsProvider === 'cloudflare'" class="col-span-full">
            <label for="account_id" class="block text-sm/6 font-medium text-text">Account ID</label>
            <div class="mt-2">
              <input 
                type="text" 
                id="account_id"
                v-model="config.accountId"
                class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border placeholder:text-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
                placeholder="Enter Cloudflare Account ID" 
              />
            </div>
          </div>

          <!-- Certificate Options -->
          <div class="col-span-full">
            <h3 class="text-base/7 font-semibold text-text">Certificate Options</h3>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure SSL certificate generation and renewal settings.</p>
          </div>

          <div class="sm:col-span-6">
            <div class="flex items-start">
              <div class="flex h-6 items-center">
                <input 
                  id="auto_renewal" 
                  type="checkbox" 
                  v-model="config.autoRenewal"
                  @change="updateAutoRenewal"
                  class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600" 
                />
              </div>
              <div class="ml-3">
                <label for="auto_renewal" class="text-sm font-medium text-text">Enable Auto-Renewal</label>
                <p class="text-sm text-text-secondary">Automatically renew certificates before expiration</p>
              </div>
            </div>
          </div>

          <div class="sm:col-span-6">
            <div class="flex items-start">
              <div class="flex h-6 items-center">
                <input 
                  id="wildcard" 
                  type="checkbox" 
                  v-model="config.wildcard"
                  class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600" 
                />
              </div>
              <div class="ml-3">
                <label for="wildcard" class="text-sm font-medium text-text">Wildcard Certificate</label>
                <p class="text-sm text-text-secondary">Generate wildcard certificate for subdomains</p>
              </div>
            </div>
          </div>

          <div class="sm:col-span-3">
            <label for="key_size" class="block text-sm/6 font-medium text-text">Key Size</label>
            <div class="mt-2">
              <select 
                id="key_size"
                v-model="config.keySize" 
                class="block w-full rounded-md bg-background px-3 py-1.5 text-base text-text border border-border focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-primary-500 sm:text-sm/6"
              >
                <option value="2048">2048 bits</option>
                <option value="4096">4096 bits</option>
              </select>
            </div>
          </div>

          <!-- Operation Options -->
          <div class="col-span-full">
            <h3 class="text-base/7 font-semibold text-text">Operation Options</h3>
            <p class="mt-1 text-sm/6 text-text-secondary">Configure certificate generation behavior and testing options.</p>
          </div>

          <div class="sm:col-span-6">
            <div class="flex items-start">
              <div class="flex h-6 items-center">
                <input 
                  id="dry_run" 
                  v-model="dryRun" 
                  type="checkbox" 
                  class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-600"
                />
              </div>
              <div class="ml-3">
                <label for="dry_run" class="text-sm font-medium text-text">Dry Run (Test Mode)</label>
                <p class="text-sm text-text-secondary">Validates configuration without creating actual certificates</p>
              </div>
            </div>
          </div>

          <div class="sm:col-span-6">
            <div class="flex items-start">
              <div class="flex h-6 items-center">
                <input 
                  id="force_creation" 
                  v-model="forceCreation" 
                  type="checkbox" 
                  :disabled="dryRun"
                  class="h-4 w-4 rounded border-border text-warning-600 focus:ring-warning-600 disabled:opacity-50"
                />
              </div>
              <div class="ml-3">
                <label for="force_creation" class="text-sm font-medium text-text" :class="dryRun ? 'opacity-50' : ''">Force Creation</label>
                <p class="text-sm text-text-secondary" :class="dryRun ? 'opacity-50' : ''">Forces new certificate creation even if not due for renewal</p>
              </div>
            </div>
          </div>

        </div>
      </div>
      <div class="flex items-center justify-end gap-x-6 border-t border-border px-4 py-4 sm:px-8">
        <button 
          type="button"
          @click="testConfiguration" 
          :disabled="isTesting || !config.domain || !config.dnsProvider" 
          class="rounded-md bg-surface-secondary px-3 py-2 text-sm font-semibold text-text border border-border hover:bg-surface-tertiary disabled:opacity-50"
        >
          {{ isTesting ? 'Testing...' : 'Test Configuration' }}
        </button>
        <button 
          type="button"
          @click="saveConfiguration" 
          :disabled="isSaving"
          class="rounded-md bg-surface-secondary px-3 py-2 text-sm font-semibold text-text border border-border hover:bg-surface-tertiary disabled:opacity-50"
        >
          {{ isSaving ? 'Saving...' : 'Save Configuration' }}
        </button>
        <button 
          type="button"
          @click="generateCertificate" 
          :disabled="isGenerating || !config.domain || !config.dnsProvider" 
          class="rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 disabled:opacity-50"
        >
          <LockClosedIcon class="w-4 h-4 mr-2 inline" />
          {{ isGenerating ? (dryRun ? 'Testing...' : 'Generating...') : (dryRun ? 'Test Certificate' : 'Generate Certificate') }}
        </button>
      </div>
    </form>

    <!-- Live Output Section -->
    <div v-if="showLiveOutput" class="md:col-span-3">
      <div class="bg-surface rounded-lg shadow border border-border">
        <div class="px-6 py-4 border-b border-border">
          <div class="flex items-center justify-between">
            <h3 class="text-lg font-medium text-text">SSL Operation Output</h3>
            <button @click="clearOutput" class="text-text-secondary hover:text-text">
              <XMarkIcon class="w-4 h-4" />
            </button>
          </div>
        </div>
        <div class="px-6 py-4">
          <div class="bg-gray-900 rounded-lg p-4 font-mono text-sm text-green-400 max-h-64 overflow-y-auto" ref="outputContainer">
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
    </div>

    <!-- Recent Activity Section -->
    <div class="md:col-span-3">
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

const refreshStatus = async () => {
  if (!config.value.domain) {
    addToast('Domain required', 'Please configure a domain first', 'warning')
    return
  }
  
  isLoading.value = true
  try {
    const response = await axios.get(buildApiUrl(API_ENDPOINTS.SSL_CERTIFICATE_STATUS(config.value.domain)))
    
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
  
  try {
    const action = dryRun.value ? 'Testing certificate configuration' : 'Generating SSL certificate'
    addToast('Operation started', action, 'info')
    addOutputLine(`Starting ${action.toLowerCase()}...`)
    addActivity('info', action)
    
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
      domain: config.value.domain,
      dnsProvider: config.value.dnsProvider,
      dnsCredentials: dnsCredentials
    } : {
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
    
    let finalResult = response.data
    if (typeof response.data === 'string') {
      const lines = response.data.trim().split('\n')
      for (const line of lines) {
        try {
          const parsed = JSON.parse(line)
          if (parsed.type === 'output' && parsed.message) {
            addOutputLine(parsed.message)
          } else if (parsed.type === 'progress' && parsed.message) {
            addOutputLine(parsed.message)
          } else if (parsed.type === 'success' || parsed.type === 'error' || parsed.type === 'info' || parsed.success !== undefined) {
            finalResult = parsed
          }
        } catch (e) {
          if (line.trim()) {
            addOutputLine(line)
          }
        }
      }
    }
    
    if (finalResult.success || finalResult.type === 'success' || finalResult.type === 'info') {
      let message, toastType, operation, outputIcon
      
      if (dryRun.value) {
        message = finalResult.message || 'Certificate test completed successfully'
        toastType = 'success'
        operation = 'Configuration test'
        outputIcon = '✓'
      } else if (finalResult.type === 'info') {
        message = finalResult.message || 'Certificate not yet due for renewal'
        toastType = 'info'
        operation = 'Certificate status'
        outputIcon = 'ℹ'
      } else {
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
      config.value.autoRenewal = !config.value.autoRenewal
      addToast('Configuration failed', response.data.message || 'Failed to update auto-renewal', 'error')
    }
  } catch (error) {
    console.error('Auto-renewal configuration error:', error)
    config.value.autoRenewal = !config.value.autoRenewal
    const errorMessage = error.response?.data?.message || 'Could not update auto-renewal configuration'
    addToast('Update failed', errorMessage, 'error')
  }
}

// Load configuration on component mount
onMounted(() => {
  loadConfiguration()
})
</script>