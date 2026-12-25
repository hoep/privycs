<template>
  <div class="set-pane">
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ SECURITY ]</span>
        <h2>Threat Intelligence</h2>
        <p>External APIs for IP reputation lookups across your security pipeline.</p>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin w-6 h-6 border-2 border-primary-600 border-t-transparent rounded-full" />
    </div>

    <template v-else>
      <!-- Provider cards -->
      <div v-for="p in providers" :key="p.key" class="scard">
        <div class="scard-h">
          <span class="ci"><component :is="p.icon" /></span>
          <div><b>{{ p.name }}</b><div class="sub">{{ p.desc }}</div></div>
          <span v-if="hasKey(p)" class="keytag" style="margin-left:auto">Key configured</span>
          <AppSwitch v-model="config[p.enabledField]" :disabled="!hasKey(p)" size="md" :style="hasKey(p) ? 'margin-left:12px' : 'margin-left:auto'" />
        </div>
        <div class="scard-b">
          <label class="fl">API Key</label>
          <div class="btnbar" style="margin-top:0">
            <input :type="p.show.value ? 'text' : 'password'" v-model="config[p.keyField]" :placeholder="keyPlaceholder(p)" autocomplete="new-password" class="inp mono" style="flex:1" />
            <button type="button" @click="p.show.value = !p.show.value" class="btn btn-ghost btn-sm" style="padding:9px 11px">
              <EyeIcon v-if="!p.show.value" class="h-4 w-4" />
              <EyeSlashIcon v-else class="h-4 w-4" />
            </button>
          </div>
          <p class="fh">
            Get a free API key at <a :href="p.url" target="_blank" class="text-primary-600 hover:underline">{{ p.host }}</a> · <span :class="p.limitWarn ? 'text-warning-600' : ''">{{ p.limit }}</span>
          </p>
        </div>
      </div>

      <!-- Cache Settings -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" /></svg></span>
          <div><b>Cache Settings</b><div class="sub">Result caching to reduce API calls</div></div>
        </div>
        <div class="scard-b">
          <label class="fl">Cache TTL — {{ config.cache_ttl_hours }} hours</label>
          <div class="flex items-center gap-4">
            <AppSlider v-model="config.cache_ttl_hours" :min="1" :max="168" />
            <span class="inp mono" style="width:64px;text-align:center;flex:none">{{ config.cache_ttl_hours }}h</span>
          </div>
          <p class="fh">Range 1–168h. Longer = fewer API calls, less fresh data.</p>

          <div v-if="status" class="setrow" style="margin-top:6px">
            <div><div class="t">Cached entries</div><div class="d">{{ status.cache_size }} result(s) cached locally.</div></div>
            <button @click="clearCache" :disabled="isClearingCache || status.cache_size === 0" class="btn btn-danger btn-sm">
              <TrashIcon class="h-4 w-4" /> {{ isClearingCache ? 'Clearing…' : 'Clear Cache' }}
            </button>
          </div>
        </div>
      </div>

      <!-- Status Message -->
      <div v-if="message" class="p-3 rounded-lg text-sm mb-4" :class="messageType === 'success'
        ? 'bg-success-50 dark:bg-success-900/20 text-success-700 dark:text-success-300 border border-success-200 dark:border-success-800'
        : 'bg-error-50 dark:bg-error-900/20 text-error-700 dark:text-error-300 border border-error-200 dark:border-error-800'">
        {{ message }}
      </div>

      <!-- Action Buttons -->
      <div class="btnbar">
        <button @click="testConnection" :disabled="isTesting || !hasAnyEnabled" class="btn btn-ghost btn-sm">
          <ArrowPathIcon v-if="isTesting" class="animate-spin h-4 w-4" /><BeakerIcon v-else class="h-4 w-4" />
          {{ isTesting ? 'Testing…' : 'Test Connection' }}
        </button>
        <span class="sp"></span>
        <button @click="saveSettings" :disabled="isSaving" class="btn btn-primary btn-sm">
          <ArrowPathIcon v-if="isSaving" class="animate-spin h-4 w-4" />
          {{ isSaving ? 'Saving…' : 'Save Settings' }}
        </button>
      </div>

      <!-- Test Results -->
      <div v-if="testResults" class="scard" style="margin-top:18px">
        <div class="scard-h">
          <span class="ci"><svg viewBox="0 0 24 24"><path d="M9 3h6M10 3v4l-5 9a3 3 0 0 0 3 4h8a3 3 0 0 0 3-4l-5-9V3" /></svg></span>
          <div><b>Test Results</b><div class="sub">Test IP: {{ testResults.test_ip }}</div></div>
        </div>
        <div class="scard-b">
          <div v-for="(result, service) in testResults.service_results" :key="service" class="setrow">
            <div class="t">{{ formatServiceName(service) }}<div v-if="result.error" class="fh">{{ result.error }}</div></div>
            <span class="keytag" :style="result.success ? '' : 'color:var(--danger-fg);background:rgba(238,66,61,.12);border-color:rgba(238,66,61,.3)'">{{ result.success ? 'OK' : 'Failed' }}</span>
          </div>
          <div v-if="testResults.risk_level && Object.values(testResults.service_results || {}).some(r => r.success)" class="setrow">
            <div class="t">Risk Score</div>
            <span :class="['px-2 py-1 rounded text-sm font-medium', getRiskLevelClass(testResults.risk_level)]">{{ testResults.risk_score }}% ({{ testResults.risk_level }})</span>
          </div>
          <div v-if="!testResults.service_results" class="text-error-600 dark:text-error-400 text-sm">{{ testResults.error }}</div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, reactive, computed, onMounted } from 'vue'
import {
  ShieldCheckIcon,
  SignalIcon,
  GlobeAltIcon,
  EyeIcon,
  EyeSlashIcon,
  ArrowPathIcon,
  BeakerIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import { useThreatIntel, type ThreatIntelStatus, type ThreatIntelSettings } from '@/composables/useThreatIntel'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppSlider from '@/components/ui/AppSlider.vue'

const {
  getSettings,
  updateSettings,
  testConnection: testThreatIntelConnection,
  clearServerCache,
  getRiskLevelClass,
  checkThreatIntelStatus,
  threatIntelStatus
} = useThreatIntel()

// Form state
const config = reactive({
  abuseipdb_api_key: '',
  abuseipdb_enabled: false,
  greynoise_api_key: '',
  greynoise_enabled: false,
  otx_api_key: '',
  otx_enabled: false,
  cache_ttl_hours: 24
})

// The stored keys are write-only: the gateway only says whether each is set
// (and its last characters). An empty field keeps the stored key.
const keyState = reactive<Record<string, { set: boolean; hint: string }>>({})

const hasKey = (p: { keyField: string }) => !!config[p.keyField as keyof typeof config] || !!keyState[p.keyField]?.set

const keyPlaceholder = (p: { keyField: string; name: string }) => {
  const st = keyState[p.keyField]
  if (st?.set) return tr('Key stored{0} - leave empty to keep', [st.hint ? ' (' + st.hint + ')' : ''])
  return tr('Enter your {0} API key', [p.name])
}

// UI state
const isLoading = ref(true)
const isSaving = ref(false)
const isTesting = ref(false)
const isClearingCache = ref(false)
const message = ref('')
const messageType = ref<'success' | 'error'>('success')
const status = ref<ThreatIntelStatus | null>(null)
const testResults = ref<any>(null)

// Key visibility toggles
const showAbuseIPDBKey = ref(false)
const showGreyNoiseKey = ref(false)
const showOTXKey = ref(false)

// Provider table drives the three identical provider cards in the template.
const providers = [
  { key: 'abuseipdb', name: 'AbuseIPDB', desc: tr('IP abuse reports and confidence scores'), icon: ShieldCheckIcon, keyField: 'abuseipdb_api_key', enabledField: 'abuseipdb_enabled', show: showAbuseIPDBKey, url: 'https://www.abuseipdb.com/account/api', host: 'abuseipdb.com', limit: tr('1,000 requests/day (free tier)'), limitWarn: false },
  { key: 'greynoise', name: 'GreyNoise', desc: tr('Internet background noise classification'), icon: SignalIcon, keyField: 'greynoise_api_key', enabledField: 'greynoise_enabled', show: showGreyNoiseKey, url: 'https://viz.greynoise.io/account/api-key', host: 'greynoise.io', limit: tr('50 requests/day (Community API — very limited!)'), limitWarn: true },
  { key: 'otx', name: tr('OTX AlienVault'), desc: tr('Open Threat Exchange pulse data'), icon: GlobeAltIcon, keyField: 'otx_api_key', enabledField: 'otx_enabled', show: showOTXKey, url: 'https://otx.alienvault.com/api', host: 'otx.alienvault.com', limit: tr('Unlimited requests (free)'), limitWarn: false },
] as const

// Computed
const hasAnyEnabled = computed(() =>
  config.abuseipdb_enabled || config.greynoise_enabled || config.otx_enabled
)

// Load settings
const loadSettings = async () => {
  isLoading.value = true
  try {
    const settings = await getSettings()
    if (settings) {
      // Keys never come back; only whether they are stored.
      for (const f of ['abuseipdb_api_key', 'greynoise_api_key', 'otx_api_key']) {
        keyState[f] = { set: !!settings[f + '_set'], hint: settings[f + '_hint'] || '' }
      }
      config.abuseipdb_api_key = ''
      config.abuseipdb_enabled = settings.abuseipdb_enabled
      config.greynoise_api_key = ''
      config.greynoise_enabled = settings.greynoise_enabled
      config.otx_api_key = ''
      config.otx_enabled = settings.otx_enabled
      config.cache_ttl_hours = settings.cache_ttl_hours || 24
    }

    await checkThreatIntelStatus()
    status.value = threatIntelStatus.value
  } catch (error) {
    console.error('[ThreatIntelSettings] Failed to load settings:', error)
    showMessage(tr('Failed to load settings'), 'error')
  } finally {
    isLoading.value = false
  }
}

// Save settings
const saveSettings = async () => {
  isSaving.value = true
  try {
    const success = await updateSettings({
      abuseipdb_api_key: config.abuseipdb_api_key || undefined,
      abuseipdb_enabled: config.abuseipdb_enabled,
      greynoise_api_key: config.greynoise_api_key || undefined,
      greynoise_enabled: config.greynoise_enabled,
      otx_api_key: config.otx_api_key || undefined,
      otx_enabled: config.otx_enabled,
      cache_ttl_hours: config.cache_ttl_hours
    })

    if (success) {
      showMessage(tr('Settings saved successfully'), 'success')
      // Reload settings and status from server
      await loadSettings()
    } else {
      showMessage(tr('Failed to save settings'), 'error')
    }
  } catch (error) {
    console.error('[ThreatIntelSettings] Failed to save settings:', error)
    showMessage(tr('Failed to save settings'), 'error')
  } finally {
    isSaving.value = false
  }
}

// Test connection
const testConnection = async () => {
  isTesting.value = true
  testResults.value = null
  try {
    const result = await testThreatIntelConnection()
    testResults.value = result
    if (result.success) {
      showMessage(tr('Connection test successful!'), 'success')
    } else {
      showMessage(tr('Connection test failed: {0}', [result.error]), 'error')
    }
  } catch (error) {
    console.error('[ThreatIntelSettings] Connection test failed:', error)
    showMessage(tr('Connection test failed'), 'error')
  } finally {
    isTesting.value = false
  }
}

// Clear cache
const clearCache = async () => {
  isClearingCache.value = true
  try {
    const success = await clearServerCache()
    if (success) {
      showMessage(tr('Cache cleared successfully'), 'success')
      // Reload status
      await checkThreatIntelStatus()
      status.value = threatIntelStatus.value
    } else {
      showMessage(tr('Failed to clear cache'), 'error')
    }
  } catch (error) {
    console.error('[ThreatIntelSettings] Failed to clear cache:', error)
    showMessage(tr('Failed to clear cache'), 'error')
  } finally {
    isClearingCache.value = false
  }
}

// Helpers
const showMessage = (msg: string, type: 'success' | 'error') => {
  message.value = msg
  messageType.value = type
  setTimeout(() => {
    message.value = ''
  }, 5000)
}

const formatServiceName = (service: string): string => {
  switch (service) {
    case 'abuseipdb':
      return 'AbuseIPDB'
    case 'greynoise':
      return 'GreyNoise'
    case 'otx':
      return tr('OTX AlienVault')
    default:
      return service
  }
}

// Initialize
onMounted(() => {
  loadSettings()
})
</script>
