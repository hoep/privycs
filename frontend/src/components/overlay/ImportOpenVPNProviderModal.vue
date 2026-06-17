<template>
  <TransitionRoot :show="show" as="template">
    <Dialog as="div" class="relative z-50" @close="handleClose">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 ovp-backdrop transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="set-scope ovp-panel w-full max-w-3xl transform transition-all">
              <div class="ovp-body">
                <!-- Close Button -->
                <button
                  type="button"
                  class="ovp-close"
                  @click="handleClose"
                >
                  <span class="sr-only">Close</span>
                  <XMarkIcon class="h-5 w-5" />
                </button>

                <!-- Header -->
                <div class="kick" style="margin-bottom:6px">[ IMPORT OPENVPN PROVIDER ]</div>
                <DialogTitle as="h3" class="ttl ovp-title">
                  Import OpenVPN Provider
                </DialogTitle>
                <p class="txt ovp-sub">
                  Upload an OpenVPN configuration file (.ovpn) to add a new overlay provider.
                </p>

                <!-- Step Indicator -->
                <nav class="ovp-steps" aria-label="Progress">
                  <ol class="ovp-steps-row">
                    <li
                      v-for="(stepItem, index) in steps"
                      :key="stepItem.name"
                      class="ovp-step"
                      :class="{ done: step > index + 1, current: step === index + 1 }"
                    >
                      <div v-if="index !== 0" class="ovp-step-line" aria-hidden="true" />
                      <div class="ovp-step-dot">
                        <CheckIcon v-if="step > index + 1" class="h-4 w-4" aria-hidden="true" />
                        <span v-else>{{ index + 1 }}</span>
                      </div>
                      <span class="ovp-step-name">{{ stepItem.name }}</span>
                    </li>
                  </ol>
                </nav>

              <!-- Step 1: File Upload -->
              <div v-if="step === 1" class="ovp-stepbody">
                <div
                  class="ovp-drop"
                  :class="{ 'is-drag': isDragging }"
                  @drop.prevent="handleDrop"
                  @dragover.prevent="isDragging = true"
                  @dragleave="isDragging = false"
                >
                  <div class="ovp-drop-inner">
                    <DocumentArrowUpIcon class="ovp-drop-icon" />
                    <div class="ovp-drop-cta">
                      <label for="ovpn-file-upload" class="ovp-drop-link">
                        <span>Upload .ovpn file</span>
                        <input
                          id="ovpn-file-upload"
                          name="ovpn-file-upload"
                          type="file"
                          accept=".ovpn,.conf"
                          class="sr-only"
                          @change="handleFileSelect"
                        />
                      </label>
                      <span>or drag and drop</span>
                    </div>
                    <p class="fh">OpenVPN .ovpn or .conf files</p>
                  </div>
                </div>

                <!-- Selected File Info -->
                <div v-if="selectedFile" class="ovp-file">
                  <CheckCircleIcon class="h-5 w-5 ovp-file-icon" />
                  <div class="ovp-file-meta">
                    <p class="ttl">{{ selectedFile.name }}</p>
                    <p class="txt-xs">{{ formatFileSize(selectedFile.size) }}</p>
                  </div>
                  <button type="button" class="ovp-file-x" @click="clearFile">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <!-- Analysis Result -->
                <div v-if="analysis" class="ovp-analysis">
                  <div class="ttl ovp-analysis-title">Configuration Analysis</div>
                  <dl class="ovp-analysis-grid">
                    <div>
                      <dt class="txt-xs">Provider</dt>
                      <dd class="ttl">{{ analysis.provider.name }}</dd>
                    </div>
                    <div>
                      <dt class="txt-xs">Server</dt>
                      <dd class="ttl">{{ analysis.config.remotes[0]?.host || 'N/A' }}</dd>
                    </div>
                    <div>
                      <dt class="txt-xs">Protocol</dt>
                      <dd class="ttl">{{ analysis.summary.protocol.toUpperCase() }} {{ analysis.summary.port }}</dd>
                    </div>
                    <div>
                      <dt class="txt-xs">Cipher</dt>
                      <dd class="ttl">{{ analysis.summary.cipher || 'Default' }}</dd>
                    </div>
                    <div v-if="analysis.geo.countryName">
                      <dt class="txt-xs">Location</dt>
                      <dd class="ttl">
                        {{ analysis.geo.city ? analysis.geo.city + ', ' : '' }}{{ analysis.geo.countryName }}
                      </dd>
                    </div>
                    <div>
                      <dt class="txt-xs">Auth Type</dt>
                      <dd class="ttl">{{ analysis.summary.authType }}</dd>
                    </div>
                  </dl>

                  <!-- Warnings -->
                  <div v-if="analysis.validation.warnings.length > 0" class="ovp-warn">
                    <p class="ovp-warn-title">Notes:</p>
                    <ul class="ovp-warn-list">
                      <li v-for="warning in analysis.validation.warnings" :key="warning">{{ warning }}</li>
                    </ul>
                  </div>
                </div>
              </div>

              <!-- Step 2: External Files & Credentials -->
              <div v-if="step === 2" class="ovp-stepbody ovp-stack">
                <!-- External Files Upload (if needed) -->
                <div v-if="analysis?.validation.hasExternalFiles" class="ovp-stack-sm">
                  <div class="ttl">Upload External Files</div>
                  <p class="txt">
                    Your configuration references external files. Please upload them:
                  </p>

                  <!-- CA Certificate -->
                  <div v-if="analysis.config.ca.file && !analysis.config.ca.inline">
                    <label class="fl">
                      CA Certificate ({{ analysis.config.ca.file }}) <span class="ovp-req">*</span>
                    </label>
                    <div class="flex items-center gap-2">
                      <AppFileButton
                        accept=".crt,.pem,.cer"
                        @change="handleCaFileSelect"
                        label="Choose CA certificate"
                      />
                      <CheckCircleIcon v-if="form.caCertificate" class="h-5 w-5 ovp-ok-icon" />
                    </div>
                  </div>

                  <!-- TLS Auth Key -->
                  <div v-if="analysis.config.tlsAuth.file && !analysis.config.tlsAuth.inline">
                    <label class="fl">
                      TLS Auth Key ({{ analysis.config.tlsAuth.file }})
                    </label>
                    <div class="flex items-center gap-2">
                      <AppFileButton
                        accept=".key,.pem"
                        @change="handleTlsAuthFileSelect"
                        label="Choose TLS auth key"
                      />
                      <CheckCircleIcon v-if="form.tlsAuthKey" class="h-5 w-5 ovp-ok-icon" />
                    </div>
                  </div>
                </div>

                <!-- Credentials -->
                <div class="ovp-stack-sm">
                  <div class="ovp-cred-head">
                    <div class="ttl">Authentication Credentials</div>
                    <a
                      v-if="authHints.helpUrl"
                      :href="authHints.helpUrl"
                      target="_blank"
                      class="ovp-cred-link"
                    >
                      Get credentials <ArrowTopRightOnSquareIcon class="h-3 w-3" />
                    </a>
                  </div>

                  <!-- Provider-specific hint box -->
                  <div v-if="authHints.example" class="ovp-hint">
                    <InformationCircleIcon class="h-5 w-5 ovp-hint-icon" />
                    <div class="ovp-hint-text">
                      <p>
                        <strong>{{ authHints.name }}</strong>: {{ authHints.usernameHint }}
                      </p>
                      <p class="ovp-hint-example">
                        Example: Username = <code>{{ authHints.example.username }}</code>,
                        Password = <code>{{ authHints.example.password }}</code>
                      </p>
                    </div>
                  </div>

                  <div class="sgrid2">
                    <div>
                      <label class="fl">
                        {{ authHints.usernameLabel || 'Username' }} <span class="ovp-req">*</span>
                      </label>
                      <input
                        type="text"
                        v-model="form.username"
                        :placeholder="authHints.usernameHint"
                        class="inp"
                      />
                    </div>
                    <div>
                      <label class="fl">
                        {{ authHints.passwordLabel || 'Password' }} <span class="ovp-req">*</span>
                      </label>
                      <div class="ovp-pw">
                        <input
                          :type="showPassword ? 'text' : 'password'"
                          v-model="form.password"
                          :placeholder="authHints.passwordHint"
                          class="inp ovp-pw-input"
                        />
                        <button
                          type="button"
                          @click="showPassword = !showPassword"
                          class="ovp-pw-toggle"
                        >
                          <EyeIcon v-if="!showPassword" class="h-5 w-5" />
                          <EyeSlashIcon v-else class="h-5 w-5" />
                        </button>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Step 3: Provider Settings -->
              <div v-if="step === 3" class="ovp-stepbody">
                <div class="sgrid2">
                  <div class="ovp-col2">
                    <label class="fl">
                      Provider Name <span class="ovp-req">*</span>
                    </label>
                    <input
                      type="text"
                      v-model="form.providerName"
                      placeholder="e.g., Mullvad Vienna"
                      class="inp"
                    />
                  </div>

                  <div class="ovp-col2">
                    <label class="fl">Description</label>
                    <input
                      type="text"
                      v-model="form.description"
                      placeholder="Optional description"
                      class="inp"
                    />
                  </div>

                  <div>
                    <label class="fl">
                      Country Code <span class="ovp-req">*</span>
                    </label>
                    <input
                      type="text"
                      v-model="form.countryCode"
                      maxlength="2"
                      placeholder="DE, US, AT..."
                      class="inp ovp-cc"
                    />
                  </div>

                  <div>
                    <label class="fl">City</label>
                    <input
                      type="text"
                      v-model="form.city"
                      placeholder="Vienna, Frankfurt..."
                      class="inp"
                    />
                  </div>

                  <div>
                    <label class="fl">Agent</label>
                    <AppListbox
                      v-model="form.agentId"
                      :options="agents.map(a => ({ value: a.agent_id, label: a.agent_id }))"
                      placeholder="Select agent..."
                    />
                  </div>

                  <div class="ovp-switches">
                    <AppSwitch v-model="form.useDco" label="Enable DCO" />
                    <AppSwitch v-model="form.autostart" label="Autostart Exit" />
                  </div>
                </div>
              </div>

              <!-- Error Display -->
              <div v-if="error" class="ovp-error">
                <ExclamationCircleIcon class="h-5 w-5 ovp-error-icon" />
                <p class="txt ovp-error-text">{{ error }}</p>
              </div>

              <!-- Action Buttons -->
              <div class="ovp-actions">
                <button
                  v-if="step > 1"
                  type="button"
                  @click="step--"
                  class="btn btn-ghost btn-sm"
                >
                  <ArrowLeftIcon class="h-4 w-4 mr-1" />
                  Back
                </button>
                <div v-else></div>

                <div class="ovp-actions-r">
                  <button
                    type="button"
                    :disabled="importing"
                    @click="handleClose"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    v-if="step < 3"
                    type="button"
                    :disabled="!canProceed"
                    @click="step++"
                    class="btn btn-primary btn-sm"
                  >
                    Next
                    <ArrowRightIcon class="h-4 w-4 ml-1" />
                  </button>
                  <button
                    v-else
                    type="button"
                    :disabled="!canImport || importing"
                    @click="handleImport"
                    class="btn btn-primary btn-sm"
                  >
                    <span v-if="importing" class="flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Importing...
                    </span>
                    <span v-else>Import Provider</span>
                  </button>
                </div>
              </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionChild,
  TransitionRoot
} from '@headlessui/vue'
import {
  XMarkIcon,
  DocumentArrowUpIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  CheckIcon,
  ArrowLeftIcon,
  ArrowRightIcon,
  EyeIcon,
  EyeSlashIcon,
  InformationCircleIcon,
  ArrowTopRightOnSquareIcon
} from '@heroicons/vue/24/outline'
import {
  analyzeOpenVPNConfig,
  extractProviderData,
  extractExitData,
  PROVIDER_AUTH_HINTS
} from '@/utils/openvpnConfigParser'
import { apiRequest } from '@/config/api'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppFileButton from '@/components/ui/AppFileButton.vue'

const props = defineProps({
  show: {
    type: Boolean,
    required: true
  }
})

const emit = defineEmits(['close', 'imported'])

// Step management
const step = ref(1)
const steps = [
  { name: 'Upload' },
  { name: 'Credentials' },
  { name: 'Settings' }
]

// File handling
const selectedFile = ref(null)
const configContent = ref('')
const analysis = ref(null)
const isDragging = ref(false)

// Form data
const form = ref({
  providerName: '',
  description: '',
  countryCode: '',
  city: '',
  agentId: '',
  username: '',
  password: '',
  caCertificate: '',
  tlsAuthKey: '',
  useDco: true,
  autostart: false
})

// UI state
const error = ref(null)
const importing = ref(false)
const showPassword = ref(false)
const agents = ref([])

// Computed
const authHints = computed(() => {
  if (!analysis.value) return PROVIDER_AUTH_HINTS.custom
  return PROVIDER_AUTH_HINTS[analysis.value.provider.type] || PROVIDER_AUTH_HINTS.custom
})

const canProceed = computed(() => {
  if (step.value === 1) {
    return selectedFile.value && analysis.value && analysis.value.validation.valid
  }
  if (step.value === 2) {
    // Check external files
    if (analysis.value?.config.ca.file && !analysis.value?.config.ca.inline && !form.value.caCertificate) {
      return false
    }
    // Check credentials
    return form.value.username && form.value.password
  }
  return true
})

const canImport = computed(() => {
  return form.value.providerName && form.value.countryCode && form.value.agentId
})

// Methods
const handleFileSelect = (event) => {
  const file = event.target.files[0]
  if (file) processFile(file)
}

const handleDrop = (event) => {
  isDragging.value = false
  const file = event.dataTransfer.files[0]
  if (file) processFile(file)
}

const processFile = async (file) => {
  error.value = null

  if (!file.name.endsWith('.ovpn') && !file.name.endsWith('.conf')) {
    error.value = 'Please select a valid OpenVPN .ovpn or .conf file'
    return
  }

  if (file.size > 1024 * 1024) {
    error.value = 'File size must be less than 1MB'
    return
  }

  selectedFile.value = file

  // Read and analyze
  const reader = new FileReader()
  reader.onload = (e) => {
    configContent.value = e.target.result
    try {
      analysis.value = analyzeOpenVPNConfig(configContent.value)

      // Pre-fill form with detected values
      form.value.providerName = analysis.value.provider.name
      if (analysis.value.geo.countryCode) {
        form.value.countryCode = analysis.value.geo.countryCode
      }
      if (analysis.value.geo.city) {
        form.value.city = analysis.value.geo.city
      }

      // Set CA cert if inline
      if (analysis.value.config.ca.inline) {
        form.value.caCertificate = analysis.value.config.ca.inline
      }

      // Set TLS auth if inline
      if (analysis.value.config.tlsAuth.inline) {
        form.value.tlsAuthKey = analysis.value.config.tlsAuth.inline
      }

      if (!analysis.value.validation.valid) {
        error.value = analysis.value.validation.errors.join(', ')
      }
    } catch (err) {
      error.value = `Failed to parse configuration: ${err.message}`
    }
  }
  reader.onerror = () => {
    error.value = 'Failed to read file'
  }
  reader.readAsText(file)
}

const handleCaFileSelect = async (event) => {
  const file = event.target.files[0]
  if (!file) return

  const reader = new FileReader()
  reader.onload = (e) => {
    form.value.caCertificate = e.target.result
  }
  reader.readAsText(file)
}

const handleTlsAuthFileSelect = async (event) => {
  const file = event.target.files[0]
  if (!file) return

  const reader = new FileReader()
  reader.onload = (e) => {
    form.value.tlsAuthKey = e.target.result
  }
  reader.readAsText(file)
}

const clearFile = () => {
  selectedFile.value = null
  configContent.value = ''
  analysis.value = null
  error.value = null
  step.value = 1
  form.value = {
    providerName: '',
    description: '',
    countryCode: '',
    city: '',
    agentId: form.value.agentId, // Keep agent selection
    username: '',
    password: '',
    caCertificate: '',
    tlsAuthKey: '',
    useDco: true,
    autostart: false
  }
}

const handleImport = async () => {
  if (!analysis.value || !canImport.value) return

  importing.value = true
  error.value = null

  try {
    // 1. Create provider
    const providerData = {
      agent_id: form.value.agentId,
      name: form.value.providerName,
      description: form.value.description || `${form.value.providerName} OpenVPN Provider`,
      provider_type: analysis.value.provider.type,
      auth_type: analysis.value.summary.authType,
      ca_certificate: form.value.caCertificate,
      tls_auth_key: form.value.tlsAuthKey || '',
      tls_auth_direction: analysis.value.config.tlsAuth.direction?.toString() || '',
      username: form.value.username,
      password: form.value.password,
      default_cipher: analysis.value.config.cipher || 'AES-256-GCM',
      default_auth: analysis.value.config.auth || 'SHA512',
      use_dco: form.value.useDco,
      extra_options: analysis.value.config.extraOptions.join('\n'),
      enabled: true
    }

    const providerResult = await apiRequest('/api/v1/openvpn-overlay/providers', {
      method: 'POST',
      body: JSON.stringify(providerData)
    })

    if (!providerResult.success) {
      throw new Error(providerResult.message || 'Failed to create provider')
    }

    const providerId = providerResult.id

    // 2. Create exit points for each remote
    const exitPromises = analysis.value.config.remotes.map(async (remote, index) => {
      const geo = extractExitData(analysis.value.config, providerId, {
        countryCode: form.value.countryCode,
        countryName: getCountryName(form.value.countryCode),
        city: form.value.city,
        autostart: form.value.autostart && index === 0 // Only autostart first exit
      })[index]

      return apiRequest('/api/v1/openvpn-overlay/exits', {
        method: 'POST',
        body: JSON.stringify(geo)
      })
    })

    await Promise.all(exitPromises)

    emit('imported', {
      providerId,
      providerName: form.value.providerName,
      exitCount: analysis.value.config.remotes.length
    })

    handleClose()
  } catch (err) {
    error.value = err.message || 'Failed to import provider'
  } finally {
    importing.value = false
  }
}

const handleClose = () => {
  if (!importing.value) {
    clearFile()
    emit('close')
  }
}

const formatFileSize = (bytes) => {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i]
}

const getCountryName = (code) => {
  const countries = {
    'AT': 'Austria', 'AU': 'Australia', 'BE': 'Belgium', 'BR': 'Brazil',
    'CA': 'Canada', 'CH': 'Switzerland', 'CZ': 'Czech Republic', 'DE': 'Germany',
    'DK': 'Denmark', 'ES': 'Spain', 'FI': 'Finland', 'FR': 'France',
    'GB': 'United Kingdom', 'HK': 'Hong Kong', 'HU': 'Hungary', 'IE': 'Ireland',
    'IL': 'Israel', 'IN': 'India', 'IT': 'Italy', 'JP': 'Japan',
    'KR': 'South Korea', 'LU': 'Luxembourg', 'MX': 'Mexico', 'NL': 'Netherlands',
    'NO': 'Norway', 'NZ': 'New Zealand', 'PL': 'Poland', 'PT': 'Portugal',
    'RO': 'Romania', 'RS': 'Serbia', 'RU': 'Russia', 'SE': 'Sweden',
    'SG': 'Singapore', 'UA': 'Ukraine', 'US': 'United States', 'ZA': 'South Africa'
  }
  return countries[code?.toUpperCase()] || code
}

const loadAgents = async () => {
  try {
    const data = await apiRequest('/api/v1/agents')
    agents.value = data.agents || []
    // Auto-select first agent if only one
    if (agents.value.length === 1) {
      form.value.agentId = agents.value[0].agent_id
    }
  } catch (err) {
    console.error('Failed to load agents:', err)
  }
}

onMounted(() => {
  loadAgents()
})
</script>

<style scoped>
/* Dim backdrop (per console modal spec). */
.ovp-backdrop { background: rgba(0, 0, 0, .55); }

/* Panel surface — console token styling (no overflow:hidden so the
   AppListbox dropdown is not clipped). */
.ovp-panel {
  position: relative;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  box-shadow: 0 30px 80px -30px rgba(0, 0, 0, .65);
  max-height: 90vh;
  overflow-y: auto;
  scrollbar-width: none;
}
.ovp-panel::-webkit-scrollbar { width: 0; height: 0; display: none; }
.ovp-body { padding: 24px; }
.ovp-title { font-size: 16px; margin-bottom: 6px; }
.ovp-sub { margin-bottom: 4px; }

.ovp-close {
  position: absolute;
  top: 16px;
  right: 16px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border-radius: 9px;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  cursor: pointer;
  transition: .16s;
  z-index: 1;
}
.ovp-close:hover { color: var(--fg); background: var(--surface-2); }

.ovp-req { color: var(--danger-fg); }
.ovp-ok-icon { color: var(--ok-fg); flex: none; }

/* Step indicator */
.ovp-steps { margin-top: 22px; }
.ovp-steps-row { display: flex; align-items: center; gap: 0; }
.ovp-step {
  position: relative;
  display: flex;
  align-items: center;
  flex: 1;
}
.ovp-step:last-child { flex: 0 0 auto; }
.ovp-step-line {
  flex: 1;
  height: 2px;
  background: var(--line);
  margin: 0 8px;
}
.ovp-step.done .ovp-step-line,
.ovp-step.current .ovp-step-line { background: var(--teal); }
.ovp-step-dot {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border-radius: 50%;
  border: 2px solid var(--line);
  background: var(--surface-2);
  color: var(--fg-3);
  font-size: 13px;
  font-weight: 600;
  flex: none;
}
.ovp-step.current .ovp-step-dot { border-color: var(--teal); color: var(--teal); }
.ovp-step.done .ovp-step-dot { border-color: var(--teal); background: var(--teal); color: #fff; }
.ovp-step-name {
  margin-left: 9px;
  font-size: 12px;
  color: var(--fg-3);
  white-space: nowrap;
}
.ovp-step.current .ovp-step-name,
.ovp-step.done .ovp-step-name { color: var(--fg); }

/* Step bodies */
.ovp-stepbody { margin-top: 26px; }
.ovp-stack { display: flex; flex-direction: column; gap: 24px; }
.ovp-stack-sm { display: flex; flex-direction: column; gap: 14px; }
.ovp-col2 { grid-column: 1 / -1; }
.ovp-cc { text-transform: uppercase; }
.ovp-switches { display: flex; align-items: center; gap: 18px; }

/* Drag-and-drop zone */
.ovp-drop {
  position: relative;
  border: 2px dashed var(--line-2);
  border-radius: 14px;
  padding: 26px;
  transition: .2s;
}
.ovp-drop:hover { border-color: var(--line-teal); }
.ovp-drop.is-drag { border-color: var(--teal); background: rgba(0, 205, 171, .08); }
.ovp-drop-inner { text-align: center; }
.ovp-drop-icon { width: 44px; height: 44px; margin: 0 auto; color: var(--fg-3); }
.ovp-drop-cta {
  margin-top: 14px;
  display: flex;
  justify-content: center;
  gap: 5px;
  font-size: 14px;
  color: var(--fg-2);
}
.ovp-drop-link { font-weight: 600; color: var(--teal); cursor: pointer; }
.ovp-drop-link:hover { text-decoration: underline; }

/* Selected file chip */
.ovp-file {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 14px;
  padding: 13px 15px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--surface-2);
}
.ovp-file-icon { color: var(--ok-fg); flex: none; }
.ovp-file-meta { flex: 1; min-width: 0; }
.ovp-file-x {
  display: inline-flex;
  padding: 6px;
  border-radius: 8px;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  cursor: pointer;
  transition: .16s;
  flex: none;
}
.ovp-file-x:hover { color: var(--fg); background: var(--surface-3); }

/* Analysis card */
.ovp-analysis {
  margin-top: 14px;
  padding: 16px 18px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--surface-2);
}
.ovp-analysis-title { margin-bottom: 12px; }
.ovp-analysis-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px 18px;
}
.ovp-analysis-grid dt { color: var(--fg-3); }
.ovp-analysis-grid dd { margin: 2px 0 0; }
.ovp-warn { margin-top: 14px; border-top: 1px solid var(--line); padding-top: 12px; }
.ovp-warn-title { font-size: 12px; font-weight: 600; color: var(--warn-fg); margin-bottom: 4px; }
.ovp-warn-list { font-size: 12px; color: var(--warn-fg); list-style: disc; padding-left: 18px; }

/* Credentials head + help link */
.ovp-cred-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.ovp-cred-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--teal);
}
.ovp-cred-link:hover { text-decoration: underline; }

/* Hint box */
.ovp-hint {
  display: flex;
  gap: 10px;
  padding: 12px 14px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: rgba(245, 158, 11, .08);
}
.ovp-hint-icon { color: var(--warn-fg); flex: none; }
.ovp-hint-text { font-size: 13px; color: var(--fg-2); }
.ovp-hint-example { margin-top: 4px; color: var(--fg-3); }
.ovp-hint-text code {
  font-family: var(--mono);
  font-size: 12px;
  background: var(--surface-3);
  padding: 1px 5px;
  border-radius: 5px;
}

/* Password field */
.ovp-pw { position: relative; }
.ovp-pw-input { padding-right: 40px; }
.ovp-pw-toggle {
  position: absolute;
  inset: 0 0 0 auto;
  display: flex;
  align-items: center;
  padding: 0 11px;
  color: var(--fg-3);
  background: transparent;
  border: 0;
  cursor: pointer;
}
.ovp-pw-toggle:hover { color: var(--fg); }

/* Error banner */
.ovp-error {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-top: 16px;
  padding: 13px 15px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: rgba(239, 68, 68, .08);
}
.ovp-error-icon { color: var(--danger-fg); flex: none; }
.ovp-error-text { color: var(--danger-fg); }

/* Footer */
.ovp-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 26px;
}
.ovp-actions-r { display: flex; gap: 12px; }

@media (max-width: 640px) {
  .ovp-analysis-grid { grid-template-columns: 1fr; }
  .ovp-step-name { display: none; }
}
</style>
