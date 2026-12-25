<template>
  <div>
    <div class="sec-head">
      <h2>Public Endpoints</h2>
      <p>Configure public endpoints for WireGuard peer configuration generation.</p>
    </div>

    <div class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>
        </span>
        <div class="pt">
          <b>Public Endpoints Configuration</b>
          <span>Used as WireGuard peer endpoints when generating client configs</span>
        </div>
      </div>
      <div class="pnl-b">
        <!-- IPv4 / IPv6 -->
        <div class="row2">
          <!-- Public IPv4 -->
          <div class="fld">
            <label class="fl">Public IPv4 Address</label>
            <input
              v-model="endpoints.ipv4"
              type="text"
              placeholder="203.0.113.42"
              @blur="validateIPv4"
              class="inp mono"
              :style="ipv4Error ? 'border-color:var(--danger-fg);box-shadow:0 0 0 3px rgba(238,66,61,.14)' : ''"
            />
            <div v-if="ipv4Error" class="fh" style="color:var(--danger-fg)">{{ ipv4Error }}</div>
          </div>

          <!-- Public IPv6 -->
          <div class="fld">
            <label class="fl">Public IPv6 Address</label>
            <input
              v-model="endpoints.ipv6"
              type="text"
              placeholder="2001:db8::1"
              @blur="validateIPv6"
              class="inp mono"
              :style="ipv6Error ? 'border-color:var(--danger-fg);box-shadow:0 0 0 3px rgba(238,66,61,.14)' : ''"
            />
            <div v-if="ipv6Error" class="fh" style="color:var(--danger-fg)">{{ ipv6Error }}</div>
          </div>
        </div>

        <!-- FQDN / Preferred Endpoint -->
        <div class="row2">
          <!-- Public FQDN -->
          <div class="fld">
            <label class="fl">Public FQDN (Domain Name)</label>
            <div style="position:relative">
              <input
                v-model="endpoints.fqdn"
                type="text"
                placeholder="vpn.example.com"
                @blur="handleFQDNBlur"
                @input="dnsLookupFailed = false"
                class="inp mono"
                :style="(fqdnError || dnsLookupFailed) ? 'border-color:var(--danger-fg);box-shadow:0 0 0 3px rgba(238,66,61,.14)' : ''"
              />
              <div v-if="isCheckingDNS" style="position:absolute;right:11px;top:9px">
                <div class="animate-spin" style="width:18px;height:18px;border:2px solid var(--teal);border-top-color:transparent;border-radius:50%"></div>
              </div>
            </div>
            <div v-if="fqdnError" class="fh" style="color:var(--danger-fg)">{{ fqdnError }}</div>
            <div v-if="dnsLookupResult" class="calc" style="margin-top:10px">
              <div class="ch" style="margin-bottom:9px">DNS Lookup Results</div>
              <div v-if="dnsLookupResult.ipv4" class="crow"><span>IPv4</span><b>{{ dnsLookupResult.ipv4 }}</b></div>
              <div v-if="dnsLookupResult.ipv6" class="crow"><span>IPv6</span><b>{{ dnsLookupResult.ipv6 }}</b></div>
            </div>
          </div>

          <!-- Endpoint Preference -->
          <div class="fld">
            <label class="fl">Preferred Endpoint</label>
            <AppListbox
              v-model="endpoints.preference"
              :options="preferenceOptions"
              placeholder="Select endpoint preference"
            />
          </div>
        </div>

        <!-- Info Box -->
        <div class="note">
          <span class="ni">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/></svg>
          </span>
          <div class="nb">
            <b>Auto-Detection Enabled.</b> These values are used as WireGuard peer endpoints when generating client configurations. Until you save here, the agent reports its public IPs when it connects and they are filled in automatically; once you save, your values are kept and auto-detection no longer changes them until you click Reset to Agent Values.
          </div>
        </div>

        <!-- Action Buttons -->
        <div class="btnrow">
          <button
            @click="resetToDefaults"
            :disabled="isDetecting"
            class="btn btn-ghost btn-sm"
            style="disabled:opacity-50"
          >
            <span v-if="isDetecting">Detecting IP...</span>
            <span v-else>Reset to Agent Values</span>
          </button>
          <button
            @click="saveConfiguration"
            :disabled="isSaving || hasValidationErrors"
            class="btn btn-primary btn-sm"
          >
            <span v-if="isSaving">Saving...</span>
            <span v-else>Save Configuration</span>
          </button>
        </div>
      </div>
    </div>

    <!-- DNS Mismatch Confirmation Modal -->
    <TransitionRoot as="template" :show="showDNSMismatchModal">
      <Dialog as="div" class="relative z-50" @close="showDNSMismatchModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-overlay transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95">
              <DialogPanel class="dlg dlg--md cfg-scope">
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi">
                    <GlobeAltIcon class="h-5 w-5" aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> ENDPOINTS · DNS MISMATCH <span class="br">]</span></span>
                    <DialogTitle as="h2">DNS Lookup Mismatch Detected</DialogTitle>
                    <p class="sub">Resolved addresses differ from the configured endpoint values.</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showDNSMismatchModal = false">
                    <XMarkIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>

                <!-- ================= BODY ================= -->
                <div class="dlg-body">
                  <div class="calc" style="margin-top:0">
                    <div class="ch" style="margin-bottom:9px">DNS Resolution Results</div>
                    <div v-if="dnsLookupResult?.ipv4" class="crow">
                      <span>IPv4</span>
                      <b>
                        {{ dnsLookupResult.ipv4 }}
                        <span v-if="endpoints.ipv4 && dnsLookupResult.ipv4 !== endpoints.ipv4" style="color:var(--warn-fg)">
                          (Current: {{ endpoints.ipv4 }})
                        </span>
                      </b>
                    </div>
                    <div v-if="dnsLookupResult?.ipv6" class="crow">
                      <span>IPv6</span>
                      <b>
                        {{ dnsLookupResult.ipv6 }}
                        <span v-if="endpoints.ipv6 && dnsLookupResult.ipv6 !== endpoints.ipv6" style="color:var(--warn-fg)">
                          (Current: {{ endpoints.ipv6 }})
                        </span>
                      </b>
                    </div>
                  </div>
                  <p class="mt-4 text-sm" style="color:var(--fg-3)">
                    The DNS lookup results do not match the configured IP addresses. Do you want to continue saving with the current values, or update them to match the DNS lookup?
                  </p>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot dlg-foot--end">
                  <button
                    type="button"
                    @click="showDNSMismatchModal = false"
                    class="btn btn-ghost"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="confirmManualOverride"
                    class="btn btn-ghost"
                  >
                    Keep Manual Values
                  </button>
                  <button
                    type="button"
                    @click="updateFromDNS"
                    class="btn btn-primary"
                  >
                    Update from DNS
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import {
  GlobeAltIcon,
  HashtagIcon,
  Square3Stack3DIcon,
  SparklesIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import AppListbox from '@/components/ui/AppListbox.vue'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'

const preferenceOptions = [
  { value: 'auto', label: tr('Auto (Prefer FQDN → IPv4 → IPv6)') },
  { value: 'fqdn', label: tr('FQDN only') },
  { value: 'ipv4', label: tr('IPv4 only') },
  { value: 'ipv6', label: tr('IPv6 only') }
]

const toast = useToast()

const props = defineProps<{
  serverId: string
}>()

const endpoints = ref({
  ipv4: '',
  ipv6: '',
  fqdn: '',
  preference: 'auto'
})

const originalFQDN = ref('')
const originalEndpoints = ref({
  ipv4: '',
  ipv6: '',
  fqdn: '',
  preference: 'auto'
})
const ipv4Error = ref('')
const ipv6Error = ref('')
const fqdnError = ref('')
const isSaving = ref(false)
const isCheckingDNS = ref(false)
const dnsLookupResult = ref<{ ipv4?: string; ipv6?: string } | null>(null)
const showDNSMismatchModal = ref(false)
const dnsLookupFailed = ref(false)

const hasValidationErrors = computed(() => {
  return !!(ipv4Error.value || ipv6Error.value || fqdnError.value)
})

// IP validation functions
const validateIPv4 = () => {
  if (!endpoints.value.ipv4) {
    ipv4Error.value = ''
    return true
  }

  const ipv4Regex = /^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/
  if (!ipv4Regex.test(endpoints.value.ipv4)) {
    ipv4Error.value = tr('Invalid IPv4 address format')
    return false
  }

  ipv4Error.value = ''
  return true
}

const validateIPv6 = () => {
  if (!endpoints.value.ipv6) {
    ipv6Error.value = ''
    return true
  }

  // Simplified IPv6 validation
  const ipv6Regex = /^(([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|::)$/
  if (!ipv6Regex.test(endpoints.value.ipv6)) {
    ipv6Error.value = tr('Invalid IPv6 address format')
    return false
  }

  ipv6Error.value = ''
  return true
}

const validateFQDN = () => {
  if (!endpoints.value.fqdn) {
    fqdnError.value = ''
    return true
  }

  const fqdnRegex = /^(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$/
  if (!fqdnRegex.test(endpoints.value.fqdn)) {
    fqdnError.value = tr('Invalid FQDN format (e.g., vpn.example.com)')
    return false
  }

  fqdnError.value = ''
  return true
}

// DNS lookup function
const performDNSLookup = async (fqdn: string) => {
  isCheckingDNS.value = true
  dnsLookupResult.value = null
  dnsLookupFailed.value = false

  try {
    const response = await apiRequest(`/api/v1/dns/lookup?fqdn=${encodeURIComponent(fqdn)}`)

    if (response.success) {
      // Backend returns arrays, take first element
      const ipv4Array = response.ipv4 || []
      const ipv6Array = response.ipv6 || []

      dnsLookupResult.value = {
        ipv4: ipv4Array.length > 0 ? ipv4Array[0] : undefined,
        ipv6: ipv6Array.length > 0 ? ipv6Array[0] : undefined
      }

      toast.success(tr('DNS resolved: {0} IPv4, {1} IPv6 addresses found', [ipv4Array.length, ipv6Array.length]))
      isCheckingDNS.value = false
      dnsLookupFailed.value = false
      return true
    } else {
      toast.error(response.error || tr('DNS lookup failed'))
      isCheckingDNS.value = false
      dnsLookupFailed.value = true
      return false
    }
  } catch (error) {
    console.error('DNS lookup failed:', error)
    toast.error(tr('DNS lookup failed: {0}', [(error.message || tr('Unknown error'))]))
    isCheckingDNS.value = false
    dnsLookupFailed.value = true
    return false
  }
}

const handleFQDNBlur = async () => {
  if (!validateFQDN()) {
    return
  }

  // Only perform DNS lookup if FQDN changed
  if (endpoints.value.fqdn && endpoints.value.fqdn !== originalFQDN.value) {
    const dnsSuccess = await performDNSLookup(endpoints.value.fqdn)

    // Show DNS result for 3 seconds before auto-saving
    if (dnsSuccess) {
      await new Promise(resolve => setTimeout(resolve, 3000))
      await saveConfiguration()
    }
  }
}

const checkDNSMismatch = () => {
  if (!dnsLookupResult.value) return false

  const ipv4Mismatch = dnsLookupResult.value.ipv4 &&
                       endpoints.value.ipv4 &&
                       dnsLookupResult.value.ipv4 !== endpoints.value.ipv4

  const ipv6Mismatch = dnsLookupResult.value.ipv6 &&
                       endpoints.value.ipv6 &&
                       dnsLookupResult.value.ipv6 !== endpoints.value.ipv6

  return ipv4Mismatch || ipv6Mismatch
}

const updateFromDNS = () => {
  if (dnsLookupResult.value) {
    if (dnsLookupResult.value.ipv4) {
      endpoints.value.ipv4 = dnsLookupResult.value.ipv4
    }
    if (dnsLookupResult.value.ipv6) {
      endpoints.value.ipv6 = dnsLookupResult.value.ipv6
    }
  }
  showDNSMismatchModal.value = false
  proceedWithSave()
}

const confirmManualOverride = () => {
  showDNSMismatchModal.value = false
  proceedWithSave()
}

const proceedWithSave = async () => {
  isSaving.value = true
  try {
    await apiRequest(`/api/v1/admin/agent/${props.serverId}/endpoints`, {
      method: 'POST',
      data: {
        public_ipv4: endpoints.value.ipv4 || null,
        public_ipv6: endpoints.value.ipv6 || null,
        public_fqdn: endpoints.value.fqdn || null,
        endpoint_preference: endpoints.value.preference || 'auto'
      }
    })

    originalFQDN.value = endpoints.value.fqdn
    // Keep dnsLookupResult visible so user can see what DNS resolved to

    // Emit event to notify parent component to refresh server data
    window.dispatchEvent(new CustomEvent('endpoint-config-updated', {
      detail: {
        agentId: props.serverId,
        public_ipv4: endpoints.value.ipv4,
        public_ipv6: endpoints.value.ipv6,
        public_fqdn: endpoints.value.fqdn,
        endpoint_preference: endpoints.value.preference
      }
    }))

    toast.success(tr('Configuration saved successfully!'))
  } catch (error) {
    console.error('Failed to save configuration:', error)
    toast.error(tr('Failed to save configuration: {0}', [(error.message || tr('Unknown error'))]))
  } finally {
    isSaving.value = false
  }
}

const saveConfiguration = async () => {
  // Check if DNS lookup failed
  if (dnsLookupFailed.value) {
    toast.error(tr('Cannot save: DNS lookup failed. Please fix the FQDN or remove it.'))
    return
  }

  // Validate all fields
  const ipv4Valid = validateIPv4()
  const ipv6Valid = validateIPv6()
  const fqdnValid = validateFQDN()

  if (!ipv4Valid || !ipv6Valid || !fqdnValid) {
    toast.error(tr('Please fix validation errors before saving'))
    return
  }

  // Check for DNS mismatch
  if (endpoints.value.fqdn && checkDNSMismatch()) {
    showDNSMismatchModal.value = true
    return
  }

  await proceedWithSave()
}

const isDetecting = ref(false)

const resetToDefaults = async () => {
  isDetecting.value = true
  try {
    // Trigger IP detection on agent
    toast.info(tr('Triggering public IP detection on agent...'))

    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/endpoints/detect`, {
      method: 'POST'
    })

    if (response.success) {
      toast.success(tr('IP detection triggered successfully'))

      // Wait 3 seconds for agent to detect and report new IPs
      await new Promise(resolve => setTimeout(resolve, 3000))

      // Reload configuration from gateway
      await loadConfiguration()

      toast.success(tr('Configuration refreshed with detected values'))
    } else {
      toast.error(response.message || tr('Failed to trigger IP detection'))

      // Fallback: reset to original values
      endpoints.value = { ...originalEndpoints.value }
      originalFQDN.value = originalEndpoints.value.fqdn
      dnsLookupResult.value = null
      ipv4Error.value = ''
      ipv6Error.value = ''
      fqdnError.value = ''
    }
  } catch (error) {
    console.error('Failed to trigger IP detection:', error)
    toast.error(tr('Failed to trigger IP detection: {0}', [(error.message || tr('Unknown error'))]))

    // Fallback: reset to original values
    endpoints.value = { ...originalEndpoints.value }
    originalFQDN.value = originalEndpoints.value.fqdn
    dnsLookupResult.value = null
    ipv4Error.value = ''
    ipv6Error.value = ''
    fqdnError.value = ''
  } finally {
    isDetecting.value = false
  }
}

const getPreferenceLabel = (pref: string) => {
  const labels = {
    'auto': tr('Auto (Prefer FQDN → IPv4 → IPv6)'),
    'fqdn': tr('FQDN Only'),
    'ipv4': tr('IPv4 Only'),
    'ipv6': tr('IPv6 Only')
  }
  return labels[pref] || tr('Auto')
}

const getPreferenceIcon = (pref: string) => {
  const icons = {
    'auto': SparklesIcon,
    'fqdn': GlobeAltIcon,
    'ipv4': HashtagIcon,
    'ipv6': Square3Stack3DIcon
  }
  return icons[pref] || SparklesIcon
}

const loadConfiguration = async () => {
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/config`)
    if (response.agent) {
      const loadedEndpoints = {
        ipv4: response.agent.public_ipv4 || '',
        ipv6: response.agent.public_ipv6 || '',
        fqdn: response.agent.public_fqdn || '',
        preference: response.agent.endpoint_preference || 'auto'
      }
      endpoints.value = { ...loadedEndpoints }
      originalEndpoints.value = { ...loadedEndpoints }
      originalFQDN.value = loadedEndpoints.fqdn
    }
  } catch (error) {
    console.error('Failed to load configuration:', error)
  }
}

onMounted(() => {
  loadConfiguration()
})
</script>
