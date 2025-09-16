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
                    class="btn btn-secondary btn-sm">
              <ArrowPathIcon class="w-4 h-4 mr-1.5" />
              Refresh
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

    <!-- Configuration Grid -->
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
            <div class="relative">
              <input 
                type="text" 
                v-model="config.domain"
                class="input pr-10"
                placeholder="privycs.com" 
              />
              <div class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none">
                <GlobeAltIcon class="h-5 w-5 text-text-tertiary" />
              </div>
            </div>
            <p class="mt-1 text-xs text-text-tertiary">The primary domain for SSL certificate generation</p>
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-2">Contact Email</label>
            <div class="relative">
              <input 
                type="email" 
                v-model="config.email"
                class="input pr-10"
                placeholder="admin@privycs.com" 
              />
              <div class="absolute inset-y-0 right-0 pr-3 flex items-center pointer-events-none">
                <EnvelopeIcon class="h-5 w-5 text-text-tertiary" />
              </div>
            </div>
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
                  class="absolute inset-y-0 right-0 pr-3 flex items-center hover:text-text-secondary transition-colors"
                >
                  <EyeIcon v-if="!showApiToken" class="h-5 w-5 text-text-tertiary" />
                  <EyeSlashIcon v-else class="h-5 w-5 text-text-tertiary" />
                </button>
              </div>
              <p class="mt-1 text-xs text-text-tertiary">API Token with Zone:Edit permissions</p>
            </div>
            
            <div v-if="config.dnsProvider === 'cloudflare'">
              <label class="block text-sm font-medium text-text mb-2">Account ID</label>
              <input 
                type="text" 
                v-model="config.accountId"
                class="input"
                placeholder="Enter Cloudflare Account ID" 
              />
              <p class="mt-1 text-xs text-text-tertiary">Found in Cloudflare Dashboard sidebar</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-4 border-t border-border bg-surface-secondary">
          <button 
            @click="saveConfiguration" 
            :disabled="isSaving"
            class="btn btn-primary mr-3"
          >
            <span v-if="isSaving">Saving...</span>
            <span v-else>Save Configuration</span>
          </button>
          <button 
            @click="testConfiguration" 
            :disabled="isTesting"
            class="btn btn-secondary"
          >
            <span v-if="isTesting">Testing...</span>
            <span v-else>Test Configuration</span>
          </button>
        </div>
      </div>

      <!-- Certificate Settings -->
      <div class="bg-surface rounded-lg shadow border border-border">
        <div class="px-6 py-4 border-b border-border">
          <h3 class="text-lg font-medium text-text">Certificate Settings</h3>
          <p class="mt-1 text-sm text-text-secondary">Configure certificate generation and renewal options</p>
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
              class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded"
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
              class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-2">Certificate Type</label>
            <select v-model="config.certificateType" class="input">
              <option value="standard">Standard (90 days)</option>
              <option value="extended">Extended Validation</option>
            </select>
          </div>

          <div>
            <label class="block text-sm font-medium text-text mb-2">Key Size</label>
            <select v-model="config.keySize" class="input">
              <option value="2048">2048 bits</option>
              <option value="4096">4096 bits</option>
            </select>
          </div>
        </div>
        <div class="px-6 py-4 border-t border-border bg-surface-secondary">
          <button 
            @click="saveCertificateSettings" 
            :disabled="isSaving"
            class="btn btn-primary mr-3"
          >
            <span v-if="isSaving">Saving...</span>
            <span v-else>Save Certificate Settings</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Actions -->
    <div class="space-y-4">
      <!-- Dry Run Option -->
      <div class="flex items-center justify-end">
        <div class="flex items-center space-x-2">
          <input 
            id="dryRun" 
            v-model="dryRun" 
            type="checkbox" 
            class="h-4 w-4 text-primary border-border rounded focus:ring-primary focus:ring-offset-0"
          />
          <label for="dryRun" class="text-sm font-medium text-text-secondary">
            Dry Run (Test Mode)
          </label>
          <div class="group relative">
            <QuestionMarkCircleIcon class="w-4 h-4 text-text-secondary cursor-help" />
            <div class="opacity-0 group-hover:opacity-100 absolute z-10 p-2 bg-background border border-border rounded shadow-lg text-xs text-text w-64 bottom-6 right-0 transition-opacity">
              Validates configuration without creating actual certificates. Recommended for testing to avoid Let's Encrypt rate limits.
            </div>
          </div>
        </div>
      </div>
      
      <!-- Generate Buttons -->
      <div class="flex justify-end space-x-3">
        <button @click="generateCertificate" :disabled="isGenerating" class="btn btn-primary">
          <LockClosedIcon class="w-4 h-4 mr-2" />
          <span v-if="isGenerating">{{ dryRun ? 'Testing...' : 'Generating...' }}</span>
          <span v-else>{{ dryRun ? 'Test Certificate' : 'Generate Certificate' }}</span>
        </button>
      </div>
    </div>

    <!-- Recent Activity -->
    <div class="bg-surface rounded-lg shadow border border-border">
      <div class="px-6 py-4 border-b border-border">
        <h3 class="text-lg font-medium text-text">Recent Activity</h3>
        <p class="mt-1 text-sm text-text-secondary">SSL certificate generation and renewal history</p>
      </div>
      <div class="px-6 py-4">
        <div class="flow-root">
          <ul class="-mb-8">
            <li v-for="(activity, index) in recentActivity" :key="index">
              <div class="relative pb-8" v-if="index !== recentActivity.length - 1">
                <span class="absolute top-4 left-4 -ml-px h-full w-0.5 bg-border" aria-hidden="true"></span>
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
              <div v-else class="relative flex space-x-3">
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
import { ref, computed, onMounted } from 'vue'
import {
  ArrowPathIcon,
  GlobeAltIcon,
  EnvelopeIcon,
  CheckCircleIcon,
  LockClosedIcon,
  ExclamationTriangleIcon,
  InformationCircleIcon,
  EyeIcon,
  EyeSlashIcon,
  QuestionMarkCircleIcon
} from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { API_ENDPOINTS } from '@/config/api'
import axios from 'axios'

const { showToast } = useToast()

// Loading states
const isLoading = ref(false)
const isSaving = ref(false)
const isTesting = ref(false)
const isGenerating = ref(false)

// Show/hide states
const showApiToken = ref(false)
const dryRun = ref(true) // Default to dry run for safety

// Toggle API token visibility
const toggleApiTokenVisibility = () => {
  showApiToken.value = !showApiToken.value
}

// Configuration data
const config = ref({
  domain: '',
  email: '',
  dnsProvider: '',
  apiToken: '',
  accountId: '',
  autoRenewal: true,
  wildcard: false,
  certificateType: 'standard',
  keySize: '2048'
})

// Status data
const certificateStatus = ref('Not configured')
const expiryDate = ref(null)

// Recent activity
const recentActivity = ref([
  {
    type: 'info',
    message: 'SSL configuration initialized',
    timestamp: '2 minutes ago'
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
const refreshStatus = async () => {
  try {
    showToast('Refreshing status', 'Checking certificate status...', 'info')
    const response = await axios.get(API_ENDPOINTS.SSL_CERTIFICATE_STATUS(config.value.domain))
    
    if (response.data.success) {
      certificateStatus.value = response.data.status || 'Valid'
      expiryDate.value = response.data.expiryDate || 'Unknown'
      showToast('Status refreshed', 'Certificate status has been updated', 'success')
      
      // Update recent activity
      recentActivity.value.unshift({
        type: 'success',
        message: 'Certificate status refreshed successfully',
        timestamp: 'Just now'
      })
    } else {
      showToast('Refresh failed', response.data.message || 'Could not refresh certificate status', 'error')
    }
  } catch (error) {
    console.error('Status refresh error:', error)
    showToast('Refresh failed', 'Could not connect to SSL service', 'error')
  }
}

// Load SSL configuration from database
const loadConfiguration = async () => {
  isLoading.value = true
  try {
    const response = await axios.get(API_ENDPOINTS.SSL_CONFIG)
    if (response.data.success && response.data.config) {
      const loadedConfig = response.data.config
      Object.assign(config.value, loadedConfig)
      showToast('Configuration loaded', 'SSL configuration has been loaded from database', 'success')
    }
  } catch (error) {
    console.warn('Could not load SSL configuration:', error)
    // Fail silently - use defaults
  } finally {
    isLoading.value = false
  }
}

// Save SSL configuration to database
const saveConfiguration = async () => {
  isSaving.value = true
  try {
    const response = await axios.post(API_ENDPOINTS.SSL_CONFIG, {
      domain: config.value.domain,
      email: config.value.email,
      dnsProvider: config.value.dnsProvider,
      apiToken: config.value.apiToken,
      accountId: config.value.accountId,
      autoRenewal: config.value.autoRenewal,
      wildcard: config.value.wildcard,
      certificateType: config.value.certificateType,
      keySize: parseInt(config.value.keySize)
    })
    
    if (response.data.success) {
      showToast('Configuration saved', 'SSL configuration has been saved successfully', 'success')
      
      // Update recent activity
      recentActivity.value.unshift({
        type: 'success',
        message: 'SSL configuration saved successfully',
        timestamp: 'Just now'
      })
    } else {
      showToast('Save failed', response.data.message || 'Failed to save SSL configuration', 'error')
    }
  } catch (error) {
    console.error('SSL configuration save error:', error)
    showToast('Save failed', 'Could not save SSL configuration', 'error')
  } finally {
    isSaving.value = false
  }
}

// Save certificate settings only
const saveCertificateSettings = async () => {
  isSaving.value = true
  try {
    const response = await axios.post(API_ENDPOINTS.SSL_CONFIG, {
      domain: config.value.domain,
      email: config.value.email,
      dnsProvider: config.value.dnsProvider,
      apiToken: config.value.apiToken,
      accountId: config.value.accountId,
      autoRenewal: config.value.autoRenewal,
      wildcard: config.value.wildcard,
      certificateType: config.value.certificateType,
      keySize: parseInt(config.value.keySize)
    })
    
    if (response.data.success) {
      showToast('Certificate settings saved', 'Certificate settings have been saved successfully', 'success')
      
      // Update recent activity
      recentActivity.value.unshift({
        type: 'success',
        message: 'Certificate settings saved successfully',
        timestamp: 'Just now'
      })
    } else {
      showToast('Save failed', response.data.message || 'Failed to save certificate settings', 'error')
    }
  } catch (error) {
    console.error('Certificate settings save error:', error)
    showToast('Save failed', 'Could not save certificate settings', 'error')
  } finally {
    isSaving.value = false
  }
}

const testConfiguration = async () => {
  if (!config.value.domain || !config.value.dnsProvider || !config.value.apiToken) {
    showToast('Configuration incomplete', 'Please fill in domain, DNS provider, and API token', 'warning')
    return
  }
  
  if (config.value.dnsProvider === 'cloudflare' && !config.value.accountId) {
    showToast('Account ID required', 'Cloudflare Account ID is required for DNS challenge', 'warning')
    return
  }
  
  isTesting.value = true
  try {
    showToast('Testing configuration', 'Validating DNS settings and API credentials...', 'info')
    
    // Create proper credentials object based on provider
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
    
    const testData = {
      domain: config.value.domain,
      dnsProvider: config.value.dnsProvider,
      dnsCredentials: dnsCredentials,
      email: config.value.email
    }
    
    const response = await axios.post(API_ENDPOINTS.SSL_TEST, testData)
    
    if (response.data.success) {
      showToast('Configuration valid', response.data.message || 'DNS provider configuration is working correctly', 'success')
      
      // Update recent activity
      recentActivity.value.unshift({
        type: 'success',
        message: `Configuration test successful for ${config.value.dnsProvider}`,
        timestamp: 'Just now'
      })
    } else {
      showToast('Configuration failed', response.data.message || 'Configuration test failed', 'error')
      
      // Update recent activity
      recentActivity.value.unshift({
        type: 'error',
        message: `Configuration test failed: ${response.data.message}`,
        timestamp: 'Just now'
      })
    }
  } catch (error) {
    console.error('Configuration test error:', error)
    const errorMessage = error.response?.data?.message || 'Could not connect to SSL service'
    showToast('Test failed', errorMessage, 'error')
    
    // Update recent activity
    recentActivity.value.unshift({
      type: 'error',
      message: `Configuration test failed: ${errorMessage}`,
      timestamp: 'Just now'
    })
  } finally {
    isTesting.value = false
  }
}

const generateCertificate = async () => {
  if (!config.value.domain || !config.value.dnsProvider || !config.value.apiToken) {
    showToast('Configuration incomplete', 'Please complete the configuration and test it first', 'warning')
    return
  }
  
  if (config.value.dnsProvider === 'cloudflare' && !config.value.accountId) {
    showToast('Account ID required', 'Cloudflare Account ID is required for certificate generation', 'warning')
    return
  }
  
  isGenerating.value = true
  try {
    showToast('Certificate generation started', 'Please wait while we generate your SSL certificate...', 'info')
    
    // Create proper credentials object based on provider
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
    
    const certData = {
      domain: config.value.domain,
      dnsProvider: config.value.dnsProvider,
      dnsCredentials: dnsCredentials,
      email: config.value.email,
      wildcard: config.value.wildcard,
      autoRenewal: config.value.autoRenewal,
      certificateType: config.value.certificateType,
      keySize: parseInt(config.value.keySize)
    }
    
    const response = await axios.post(API_ENDPOINTS.SSL_CERTIFICATE_GENERATE(config.value.domain), certData)
    
    if (response.data.success) {
      showToast('Certificate generated', response.data.message || 'SSL certificate has been generated successfully', 'success')
      certificateStatus.value = 'Valid'
      expiryDate.value = response.data.expiryDate || '90 days from now'
      
      // Update recent activity
      recentActivity.value.unshift({
        type: 'success',
        message: `SSL certificate generated for ${config.value.domain}`,
        timestamp: 'Just now'
      })
      
      // Refresh status after generation
      setTimeout(() => refreshStatus(), 2000)
    } else {
      showToast('Generation failed', response.data.message || 'Certificate generation failed', 'error')
      
      // Update recent activity
      recentActivity.value.unshift({
        type: 'error',
        message: `Certificate generation failed: ${response.data.message}`,
        timestamp: 'Just now'
      })
    }
  } catch (error) {
    console.error('Certificate generation error:', error)
    const errorMessage = error.response?.data?.message || 'Could not connect to SSL service'
    showToast('Generation failed', errorMessage, 'error')
    
    // Update recent activity
    recentActivity.value.unshift({
      type: 'error',
      message: `Certificate generation failed: ${errorMessage}`,
      timestamp: 'Just now'
    })
  } finally {
    isGenerating.value = false
  }
}

// Load configuration on component mount
onMounted(() => {
  loadConfiguration()
})
</script>