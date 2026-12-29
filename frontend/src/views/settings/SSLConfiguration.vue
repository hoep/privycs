<template>
  <div class="set-pane">
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ SECURITY ]</span>
        <h2>SSL / TLS Configuration</h2>
        <p>Certificates, domain settings and automatic renewal for secure connections.</p>
      </div>
    </div>

    <!-- Certificate status -->
    <div class="scard glow">
      <div class="scard-h">
        <span class="ci"><svg viewBox="0 0 24 24"><path d="M12 2l8 3v5c0 5-3.5 8-8 10-4.5-2-8-5-8-10V5z" /><path d="M9 11l2 2 4-4" /></svg></span>
        <div><b>Certificate Status</b><div class="sub">{{ expiryDate || 'No certificate configured' }}</div></div>
        <span class="st" :class="certificateStatus === tr('Valid') ? 'active' : [tr('Expiring'), tr('Expired')].includes(certificateStatus) ? 'warn' : ''" style="margin-left:auto">{{ certificateStatus }}</span>
        <button @click="refreshStatus()" :disabled="isLoading" class="btn btn-ghost btn-sm" style="margin-left:12px">
          <ArrowPathIcon class="w-4 h-4" /> {{ isLoading ? 'Loading…' : 'Refresh' }}
        </button>
      </div>
    </div>

    <!-- Domain -->
    <div class="scard">
      <div class="scard-h">
        <span class="ci"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9" /><path d="M3 12h18M12 3a14 14 0 0 1 0 18" /></svg></span>
        <div><b>Domain Configuration</b><div class="sub">Domain &amp; contact for issued certificates</div></div>
      </div>
      <div class="scard-b">
        <div class="sgrid2">
          <div><label class="fl">Domain Name</label><input type="text" v-model="config.domain" class="inp mono" placeholder="vpn.example.com" /></div>
          <div><label class="fl">Contact Email</label><input type="email" v-model="config.email" class="inp mono" placeholder="admin@example.com" /></div>
        </div>
      </div>
    </div>

    <!-- DNS provider -->
    <div class="scard">
      <div class="scard-h">
        <span class="ci"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9" /><path d="M3 12h18M12 3a14 14 0 0 1 0 18" /></svg></span>
        <div><b>DNS Provider &amp; Validation</b><div class="sub">Automatic domain validation</div></div>
      </div>
      <div class="scard-b">
        <div class="sgrid3">
          <div><label class="fl">DNS Provider</label><AppListbox v-model="config.dnsProvider" :options="dnsProviderOptions" /></div>
          <div v-if="config.dnsProvider">
            <label class="fl">API Token</label>
            <div class="btnbar" style="margin-top:0">
              <input :type="showApiToken ? 'text' : 'password'" v-model="config.apiToken" class="inp mono" style="flex:1" :placeholder="tokenPlaceholder" autocomplete="off" />
              <button type="button" @click="toggleApiTokenVisibility" class="btn btn-ghost btn-sm" style="padding:9px 11px">
                <EyeIcon v-if="!showApiToken" class="h-4 w-4" /><EyeSlashIcon v-else class="h-4 w-4" />
              </button>
            </div>
          </div>
          <div v-if="config.dnsProvider === 'cloudflare'"><label class="fl">Account ID</label><input type="text" v-model="config.accountId" class="inp mono" placeholder="Cloudflare Account ID" /></div>
        </div>
      </div>
    </div>

    <!-- Certificate options -->
    <div class="scard">
      <div class="scard-h">
        <span class="ci"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="3" /><path d="M19.4 13a1.7 1.7 0 0 0 .3 1.9 2 2 0 1 1-2.8 2.8 1.7 1.7 0 0 0-2.9 1.2 2 2 0 1 1-4 0 1.7 1.7 0 0 0-2.9-1.2 2 2 0 1 1-2.8-2.8A1.7 1.7 0 0 0 4.6 13a2 2 0 1 1 0-4 1.7 1.7 0 0 0 1.2-2.9 2 2 0 1 1 2.8-2.8A1.7 1.7 0 0 0 11 4.6a2 2 0 1 1 4 0 1.7 1.7 0 0 0 2.9 1.2 2 2 0 1 1 2.8 2.8A1.7 1.7 0 0 0 19.4 11a2 2 0 1 1 0 4z" /></svg></span>
        <div><b>Certificate Options</b><div class="sub">Generation &amp; renewal behaviour</div></div>
      </div>
      <div class="scard-b">
        <div class="setrow"><div><div class="t">Enable Auto-Renewal</div><div class="d">Automatically renew certificates before expiration.</div></div><AppSwitch v-model="config.autoRenewal" @update:model-value="updateAutoRenewal" /></div>
        <div class="setrow"><div><div class="t">Wildcard Certificate</div><div class="d">Generate a wildcard certificate for subdomains.</div></div><AppSwitch v-model="config.wildcard" /></div>
        <div class="sgrid3" style="margin-top:14px"><div><label class="fl">Key Size</label><AppListbox v-model="config.keySize" :options="keySizeOptions" /></div></div>
      </div>
    </div>

    <!-- Operation options -->
    <div class="scard">
      <div class="scard-h">
        <span class="ci"><svg viewBox="0 0 24 24"><path d="M9 3h6M10 3v4l-5 9a3 3 0 0 0 3 4h8a3 3 0 0 0 3-4l-5-9V3" /></svg></span>
        <div><b>Operation Options</b><div class="sub">Generation behaviour &amp; testing</div></div>
      </div>
      <div class="scard-b">
        <div class="setrow"><div><div class="t">Dry Run (Test Mode)</div><div class="d">Runs the complete validation against the Let&rsquo;s Encrypt test server without creating a certificate.</div></div><AppSwitch v-model="dryRun" /></div>
        <div class="setrow"><div><div class="t">Force Creation</div><div class="d">Forces new certificate creation even if not due for renewal.</div></div><AppSwitch v-model="forceCreation" :disabled="dryRun" /></div>
      </div>
    </div>

    <!-- Actions -->
    <div class="btnbar">
      <button type="button" @click="testConfiguration" :disabled="isTesting || !config.domain || !config.dnsProvider" class="btn btn-ghost btn-sm">{{ isTesting ? 'Testing…' : 'Test Configuration' }}</button>
      <button type="button" @click="saveConfiguration" :disabled="isSaving" class="btn btn-ghost btn-sm">{{ isSaving ? 'Saving…' : 'Save Configuration' }}</button>
      <span class="sp"></span>
      <button type="button" @click="generateCertificate" :disabled="isGenerating || !config.domain || !config.dnsProvider" class="btn btn-primary btn-sm">
        <LockClosedIcon class="w-4 h-4" /> {{ isGenerating ? (dryRun ? 'Testing…' : 'Generating…') : (dryRun ? 'Test Certificate' : 'Generate Certificate') }}
      </button>
    </div>

    <!-- Live output -->
    <div v-if="showLiveOutput" class="scard" style="margin-top:18px">
      <div class="scard-h">
        <span class="ci"><svg viewBox="0 0 24 24"><rect x="3" y="4" width="18" height="16" rx="2" /><path d="M7 9l3 3-3 3M13 15h4" /></svg></span>
        <div><b>SSL Operation Output</b></div>
        <button @click="clearOutput" class="btn btn-ghost btn-sm" style="margin-left:auto;padding:9px 11px"><XMarkIcon class="w-4 h-4" /></button>
      </div>
      <div class="scard-b">
        <div class="codebox" style="max-height:256px" ref="outputContainer">
          <div v-for="(line, index) in liveOutput" :key="index" style="line-height:1.7">{{ line }}</div>
          <div v-if="isGenerating || isDeploying" class="flex items-center mt-2">
            <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-success-400 mr-2"></div><span>Processing…</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Recent activity -->
    <div class="scard" style="margin-top:18px">
      <div class="scard-h">
        <span class="ci"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" /></svg></span>
        <div><b>Recent Activity</b><div class="sub">SSL certificate operations history</div></div>
      </div>
      <div class="scard-b">
        <div v-for="(activity, index) in recentActivity" :key="index" class="setrow">
          <div style="display:flex;align-items:center;gap:11px">
            <span :class="['h-7 w-7 rounded-lg flex items-center justify-center flex-none', activity.type === 'success' ? 'bg-success-500' : activity.type === 'error' ? 'bg-error-500' : 'bg-info-500']">
              <CheckCircleIcon v-if="activity.type === 'success'" class="h-4 w-4 text-white" />
              <ExclamationTriangleIcon v-else-if="activity.type === 'error'" class="h-4 w-4 text-white" />
              <InformationCircleIcon v-else class="h-4 w-4 text-white" />
            </span>
            <div><div class="t">{{ activity.message }}</div><div class="d">{{ activity.timestamp }}</div></div>
          </div>
        </div>
      </div>
    </div>

    <DeviceCertificateSettings />
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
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
import sslConfigAPI from '@/services/sslConfigApi'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { API_ENDPOINTS, apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import AppListbox from '@/components/ui/AppListbox.vue'
import DeviceCertificateSettings from '@/components/settings/DeviceCertificateSettings.vue'

const { addToast } = useToast()

const dnsProviderOptions = [
  { value: '', label: tr('Select DNS Provider') },
  { value: 'cloudflare', label: tr('Cloudflare') },
  { value: 'route53', label: tr('AWS Route 53 (not supported yet)'), disabled: true },
  { value: 'digitalocean', label: tr('DigitalOcean (not supported yet)'), disabled: true }
]

const keySizeOptions = [
  { value: '2048', label: tr('2048 bits') },
  { value: '4096', label: tr('4096 bits') }
]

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
  // The stored token is never sent to the browser; these say whether one is
  // saved and show its last characters. Leave the field empty to keep it.
  apiTokenSet: false,
  apiTokenHint: '',
  accountId: '',
  autoRenewal: true,
  wildcard: false,
  keySize: '2048'
})

// A token counts as present when one is typed or one is stored.
const hasToken = computed(() => !!config.value.apiToken || config.value.apiTokenSet)
const tokenPlaceholder = computed(() =>
  config.value.apiTokenSet
    ? tr('Token stored{0} - leave empty to keep', [config.value.apiTokenHint ? ' (' + config.value.apiTokenHint + ')' : ''])
    : tr('Enter API token'))

// Status data
const certificateStatus = ref(tr('Not configured'))
const expiryDate = ref(null)

// Recent activity
const recentActivity = ref([
  {
    type: 'info',
    message: tr('SSL configuration page loaded'),
    timestamp: tr('Just now')
  }
])

// Computed properties
const certificateStatusClass = computed(() => {
  switch (certificateStatus.value) {
    case tr('Valid'):
      return 'bg-success-100 text-success-800 dark:bg-success-900/20 dark:text-success-400'
    case tr('Expiring'):
      return 'bg-warning-100 text-warning-800 dark:bg-warning-900/20 dark:text-warning-400'
    case tr('Expired'):
      return 'bg-error-100 text-error-800 dark:bg-error-900/20 dark:text-error-400'
    default:
      return 'bg-surface-secondary text-text-secondary'
  }
})

const certificateStatusDot = computed(() => {
  switch (certificateStatus.value) {
    case tr('Valid'):
      return 'bg-primary-500'
    case tr('Expiring'):
      return 'bg-primary-500'
    case tr('Expired'):
      return 'bg-primary-500'
    default:
      return 'bg-text-tertiary'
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
    timestamp: tr('Just now')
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

const refreshStatus = async (announce = true) => {
  if (!config.value.domain) {
    addToast(tr('Domain required'), tr('Please configure a domain first'), 'warning')
    return
  }

  isLoading.value = true
  try {
    const response = await sslConfigAPI.getCertificateStatus(config.value.domain)

    if (response?.exists) {
      certificateStatus.value = !response.isValid ? tr('Expired') : response.daysLeft > 30 ? tr('Valid') : tr('Expiring')
      expiryDate.value = response.notAfter ? tr('Valid until {0}', [response.notAfter]) : null
      if (announce) {
        addToast(tr('Status refreshed'), tr('Certificate status updated'), 'success')
      }
    } else {
      certificateStatus.value = tr('Not configured')
      expiryDate.value = null
      if (announce) {
        addToast(tr('Status refreshed'), tr('No certificate found'), 'warning')
      }
    }
  } catch (error) {
    console.error('Status refresh error:', error)
    addToast(tr('Refresh failed'), apiErrorText(error) || tr('Could not read the certificate status'), 'error')
  } finally {
    isLoading.value = false
  }
}

const loadConfiguration = async () => {
  try {
    // Discover the configured domain domain-agnostically: the installer seeds the
    // ssl_configurations row under the real install FQDN, which the client cannot
    // guess. The by-domain endpoint returns empty defaults (HTTP 200) for an
    // unknown domain, so guessing a domain silently shows "not configured". Ask the
    // default endpoint (most-recent active row) for the real domain first, then load
    // it by domain (falls back to the served host when nothing is configured yet).
    let domain = config.value.domain
    if (!domain) {
      const def = await sslConfigAPI.getDefaultConfiguration()
      domain = def?.config?.domain || ''
    }
    const response = await sslConfigAPI.getConfiguration(domain || undefined)
    if (response) {
      // Extract basic fields
      Object.assign(config.value, response)

      // Extract DNS credentials from JSONB object to top-level fields
      if (response.dnsCredentials) {
        const creds = response.dnsCredentials
        if (creds.accountId) {
          config.value.accountId = creds.accountId
        }
        // Secrets are write-only: only "is set" and a hint come back.
        config.value.apiToken = ''
        config.value.apiTokenSet = !!(creds.apiTokenSet || creds.accessKeyIdSet || creds.tokenSet)
        config.value.apiTokenHint = creds.apiTokenHint || creds.accessKeyIdHint || creds.tokenHint || ''
      }

      // Older rows hold a number; the list offers strings.
      config.value.keySize = String(config.value.keySize || '2048')
      savedSettings.value = settingsKey()

      if (config.value.domain) {
        await Promise.all([refreshStatus(false), loadAutoRenewal()])
      }
    }
  } catch (error) {
    console.warn('Could not load SSL configuration:', error)
  }
}

// The switch shows what certbot does with the certificate, not what was stored.
const loadAutoRenewal = async () => {
  try {
    const status = await apiRequest(API_ENDPOINTS.SSL_AUTO_RENEWAL_STATUS(config.value.domain))
    if (typeof status?.enabled === 'boolean') {
      config.value.autoRenewal = status.enabled
    }
  } catch (error) {
    console.warn('Could not load the auto-renewal state:', error)
  }
}

// The server issues with the stored settings, so changes must be saved first.
const settingsKey = () => {
  const c = config.value
  return JSON.stringify([c.domain, c.email, c.dnsProvider, c.accountId, !!c.wildcard, String(c.keySize)])
}
const savedSettings = ref('')
const hasUnsavedSettings = () => !!config.value.apiToken || savedSettings.value !== settingsKey()

const saveConfiguration = async () => {
  isSaving.value = true
  try {
    const response = await sslConfigAPI.saveConfiguration({
      domain: config.value.domain,
      email: config.value.email,
      dnsProvider: config.value.dnsProvider,
      apiToken: config.value.apiToken,
      accountId: config.value.accountId,
      autoRenewal: config.value.autoRenewal,
      wildcard: config.value.wildcard,
      keySize: parseInt(config.value.keySize)
    })

    if (response) {
      savedSettings.value = settingsKey()
      // The saved token stays on the server; the field goes back to empty.
      if (config.value.apiToken) {
        const t = config.value.apiToken
        config.value.apiTokenSet = true
        config.value.apiTokenHint = t.length >= 12 ? '...' + t.slice(-4) : ''
        config.value.apiToken = ''
      }
      addToast(tr('Configuration saved'), tr('SSL configuration saved successfully'), 'success')
      addActivity('success', tr('SSL configuration saved'))
    } else {
      addToast(tr('Save failed'), tr('Failed to save configuration'), 'error')
      addActivity('error', tr('Configuration save failed'))
    }
  } catch (error) {
    console.error('SSL configuration save error:', error)
    addToast(tr('Save failed'), apiErrorText(error) || tr('Could not save SSL configuration'), 'error')
    addActivity('error', tr('Could not save SSL configuration'))
  } finally {
    isSaving.value = false
  }
}

const testConfiguration = async () => {
  if (!config.value.domain || !config.value.dnsProvider || !hasToken.value) {
    addToast(tr('Configuration incomplete'), tr('Please fill in domain, DNS provider, and API token'), 'warning')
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

    const response = await sslConfigAPI.testConfiguration({
      domain: config.value.domain,
      dnsProvider: config.value.dnsProvider,
      dnsCredentials: dnsCredentials,
      email: config.value.email
    })

    if (response?.success) {
      addToast(tr('Configuration valid'), response.message || tr('DNS provider configuration is working'), 'success')
      addActivity('success', tr('Configuration test successful for {0}', [config.value.dnsProvider]))
    } else {
      const reason = response?.message || tr('Configuration test failed')
      addToast(tr('Configuration failed'), reason, 'error')
      addActivity('error', reason)
    }
  } catch (error) {
    console.error('Configuration test error:', error)
    const errorMessage = apiErrorText(error) || tr('Could not connect to SSL service')
    addToast(tr('Test failed'), errorMessage, 'error')
    addActivity('error', tr('Configuration test failed: {0}', [errorMessage]))
  } finally {
    isTesting.value = false
  }
}

const generateCertificate = async () => {
  if (!config.value.domain || !config.value.dnsProvider || !hasToken.value) {
    addToast(tr('Configuration incomplete'), tr('Please complete the configuration and test it first'), 'warning')
    return
  }
  if (hasUnsavedSettings()) {
    addToast(tr('Unsaved changes'), tr('Save the configuration first; certificates are issued with the saved settings'), 'warning')
    return
  }

  isGenerating.value = true
  showLiveOutput.value = true
  liveOutput.value = []
  const isTest = dryRun.value
  const operation = isTest ? tr('Certificate test') : tr('Certificate generation')

  const showOutput = (text) => {
    for (const line of (text || '').split('\n')) {
      if (line.trim()) {
        addOutputLine(line.trim())
      }
    }
  }

  try {
    addOutputLine(tr('{0} started. The DNS validation takes one to two minutes...', [operation]))
    const result = await sslConfigAPI.generateCertificate(config.value.domain, {
      force: forceCreation.value,
      dryRun: isTest
    })

    showOutput(result.output)
    const type = result.warning ? 'warning' : result.type === 'info' ? 'info' : 'success'
    const message = result.warning ? tr('{0}, but {1}', [result.message, result.warning]) : result.message
    addToast(operation, message, type)
    addOutputLine(message)
    addActivity(type, message)
    if (!isTest) {
      await Promise.all([refreshStatus(false), loadAutoRenewal()])
    }
  } catch (error) {
    console.error('Certificate operation error:', error)
    const message = apiErrorText(error) || tr('Could not connect to SSL service')
    showOutput(error.output)
    addToast(tr('{0} failed', [operation]), message, 'error')
    addOutputLine(message)
    addActivity('error', message)
  } finally {
    isGenerating.value = false
  }
}

const updateAutoRenewal = async () => {
  if (!config.value.domain) {
    addToast(tr('Domain required'), tr('Please configure a domain first'), 'warning')
    config.value.autoRenewal = false
    return
  }

  try {
    const response = await apiRequest(API_ENDPOINTS.SSL_AUTO_RENEWAL_CONFIGURE, {
      method: 'POST',
      data: {
        domain: config.value.domain,
        enabled: config.value.autoRenewal
      }
    })

    if (response.success) {
      const action = config.value.autoRenewal ? tr('enabled') : tr('disabled')
      addToast(tr('Auto-renewal {0}', [action]), response.message, 'success')
      addActivity('success', tr('Auto-renewal {0} for {1}', [action, config.value.domain]))
    } else {
      config.value.autoRenewal = !config.value.autoRenewal
      addToast(tr('Configuration failed'), response.message || tr('Failed to update auto-renewal'), 'error')
    }
  } catch (error) {
    console.error('Auto-renewal configuration error:', error)
    config.value.autoRenewal = !config.value.autoRenewal
    const errorMessage = apiErrorText(error) || tr('Could not update auto-renewal configuration')
    addToast(tr('Update failed'), errorMessage, 'error')
  }
}

// Load configuration on component mount
onMounted(() => {
  loadConfiguration()
})
</script>
