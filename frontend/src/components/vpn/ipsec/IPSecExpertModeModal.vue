<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="closeModal">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-black/50 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden modal text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-4xl">
              <!-- Header -->
              <div class="px-4 py-5 border-b border-border sm:px-6">
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-3">
                    <div class="w-10 h-10 rounded-lg flex items-center justify-center bg-info-600">
                      <StrongSwanIcon class="w-6 h-6 text-white" />
                    </div>
                    <div>
                      <h2 class="text-lg font-semibold text-text">Create IPSec/IKEv2 Interface</h2>
                      <p class="text-sm text-text-secondary">Expert Mode - Full Configuration</p>
                    </div>
                  </div>
                  <button
                    type="button"
                    class="rounded-md text-text-secondary hover:text-text"
                    @click="closeModal"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Content -->
              <div class="px-4 py-6 sm:px-6 max-h-[70vh] overflow-y-auto">
                <div class="space-y-8">
                  <!-- Section: Basic -->
                  <div>
                    <h3 class="text-base font-semibold text-text border-b border-border pb-2 mb-4">Basic Configuration</h3>
                    <div class="grid grid-cols-2 gap-4">
                      <!-- Agent Selection -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Agent <span class="text-error-500">*</span></label>
                        <ThemedSelect
                          v-model="formData.agent_id"
                          :options="agentOptions"
                          placeholder="Select agent..."
                        />
                      </div>

                      <!-- Interface Name -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Interface Name <span class="text-error-500">*</span></label>
                        <input
                          v-model="formData.interface_name"
                          type="text"
                          placeholder="e.g., vpn-provider-us"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- Interface Type -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Interface Type <span class="text-error-500">*</span></label>
                        <ThemedSelect
                          v-model="formData.interface_type"
                          :options="interfaceTypeOptions"
                          placeholder="Select type..."
                        />
                      </div>

                      <!-- IKE Version -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">IKE Version</label>
                        <ThemedSelect
                          v-model="formData.ike_version"
                          :options="ikeVersionOptions"
                          placeholder="Select version..."
                        />
                      </div>
                    </div>
                  </div>

                  <!-- Section: Network -->
                  <div>
                    <h3 class="text-base font-semibold text-text border-b border-border pb-2 mb-4">Network Configuration</h3>
                    <div class="grid grid-cols-2 gap-4">
                      <!-- Server VPN Address (for roadwarrior and overlay_clients) -->
                      <div v-if="formData.interface_type === 'roadwarrior' || formData.interface_type === 'overlay_clients'" class="col-span-2">
                        <label class="block text-sm font-medium text-text mb-2">Server VPN Address</label>
                        <input
                          v-model="formData.address"
                          type="text"
                          placeholder="e.g., 10.100.125.254/24"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono"
                        />
                        <p class="mt-1 text-xs text-text-secondary">Server's IP in CIDR. Defines gateway (10.100.125.254) and client pool (.0/24)</p>
                      </div>

                      <!-- Local Addresses -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Local Addresses</label>
                        <input
                          v-model="formData.local_addrs"
                          type="text"
                          placeholder="%any (default)"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                        <p class="mt-1 text-xs text-text-secondary">Comma-separated IPs or %any</p>
                      </div>

                      <!-- Remote Addresses -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Remote Addresses <span class="text-error-500">*</span></label>
                        <input
                          v-model="formData.remote_addrs"
                          type="text"
                          placeholder="vpn.provider.com"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                        <p class="mt-1 text-xs text-text-secondary">Gateway hostname or IP</p>
                      </div>

                      <!-- Local Port -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Local IKE Port</label>
                        <input
                          v-model.number="formData.local_port"
                          type="number"
                          placeholder="500"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- Remote Port -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Remote IKE Port</label>
                        <input
                          v-model.number="formData.remote_port"
                          type="number"
                          placeholder="500"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- Local Traffic Selector -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Local Traffic Selector</label>
                        <input
                          v-model="formData.local_ts"
                          type="text"
                          placeholder="0.0.0.0/0"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono text-sm"
                        />
                      </div>

                      <!-- Remote Traffic Selector -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Remote Traffic Selector</label>
                        <input
                          v-model="formData.remote_ts"
                          type="text"
                          placeholder="0.0.0.0/0"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono text-sm"
                        />
                      </div>

                      <!-- UDP Encapsulation -->
                      <div class="col-span-2">
                        <label class="flex items-center">
                          <input
                            v-model="formData.encap"
                            type="checkbox"
                            class="h-4 w-4 rounded border-border text-info-600 focus:ring-info-600"
                          />
                          <span class="ml-2 text-sm text-text">Force UDP encapsulation (NAT-T)</span>
                        </label>
                      </div>
                    </div>
                  </div>

                  <!-- Section: Authentication -->
                  <div>
                    <h3 class="text-base font-semibold text-text border-b border-border pb-2 mb-4">Authentication</h3>
                    <div class="grid grid-cols-2 gap-4">
                      <!-- Auth Method -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Auth Method <span class="text-error-500">*</span></label>
                        <ThemedSelect
                          v-model="formData.auth_method"
                          :options="authMethodOptions"
                          placeholder="Select method..."
                        />
                      </div>

                      <!-- Local Identity -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Local Identity <span class="text-error-500">*</span></label>
                        <input
                          v-model="formData.local_id"
                          type="text"
                          placeholder="user@provider.com"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- Remote Identity -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Remote Identity</label>
                        <input
                          v-model="formData.remote_id"
                          type="text"
                          placeholder="Optional"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- PSK -->
                      <div v-if="formData.auth_method === 'psk'">
                        <label class="block text-sm font-medium text-text mb-2">Pre-Shared Key <span class="text-error-500">*</span></label>
                        <div class="relative">
                          <input
                            v-model="formData.psk"
                            :type="showPsk ? 'text' : 'password'"
                            placeholder="Enter PSK"
                            class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 pr-10 font-mono"
                          />
                          <button
                            type="button"
                            @click="showPsk = !showPsk"
                            class="absolute inset-y-0 right-0 flex items-center pr-3"
                          >
                            <EyeIcon v-if="!showPsk" class="h-5 w-5 text-text-secondary" />
                            <EyeSlashIcon v-else class="h-5 w-5 text-text-secondary" />
                          </button>
                        </div>
                      </div>

                      <!-- EAP Username -->
                      <div v-if="formData.auth_method === 'eap-mschapv2'">
                        <label class="block text-sm font-medium text-text mb-2">EAP Username <span class="text-error-500">*</span></label>
                        <input
                          v-model="formData.eap_identity"
                          type="text"
                          placeholder="VPN username"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- EAP Password -->
                      <div v-if="formData.auth_method === 'eap-mschapv2'">
                        <label class="block text-sm font-medium text-text mb-2">EAP Password <span class="text-error-500">*</span></label>
                        <div class="relative">
                          <input
                            v-model="formData.eap_secret"
                            :type="showEapSecret ? 'text' : 'password'"
                            placeholder="VPN password"
                            class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 pr-10"
                          />
                          <button
                            type="button"
                            @click="showEapSecret = !showEapSecret"
                            class="absolute inset-y-0 right-0 flex items-center pr-3"
                          >
                            <EyeIcon v-if="!showEapSecret" class="h-5 w-5 text-text-secondary" />
                            <EyeSlashIcon v-else class="h-5 w-5 text-text-secondary" />
                          </button>
                        </div>
                      </div>

                      <!-- Certificate Selection (pubkey) -->
                      <div v-if="formData.auth_method === 'pubkey'">
                        <label class="block text-sm font-medium text-text mb-2">Local Certificate</label>
                        <ThemedSelect
                          v-model="formData.local_cert_id"
                          :options="certificateOptions"
                          placeholder="Select certificate..."
                        />
                      </div>

                      <div v-if="formData.auth_method === 'pubkey'">
                        <label class="block text-sm font-medium text-text mb-2">CA Certificate</label>
                        <ThemedSelect
                          v-model="formData.ca_cert_id"
                          :options="caOptions"
                          placeholder="Select CA..."
                        />
                      </div>
                    </div>
                  </div>

                  <!-- Section: Crypto -->
                  <div>
                    <h3 class="text-base font-semibold text-text border-b border-border pb-2 mb-4">Cryptographic Settings</h3>
                    <div class="grid grid-cols-2 gap-4">
                      <!-- IKE Proposals -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">IKE Proposals</label>
                        <input
                          v-model="formData.ike_proposals"
                          type="text"
                          placeholder="aes256gcm16-sha384-ecp384"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono text-sm"
                        />
                        <p class="mt-1 text-xs text-text-secondary">Comma-separated cipher suites</p>
                      </div>

                      <!-- ESP Proposals -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">ESP Proposals</label>
                        <input
                          v-model="formData.esp_proposals"
                          type="text"
                          placeholder="aes256gcm16-sha384"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500 font-mono text-sm"
                        />
                        <p class="mt-1 text-xs text-text-secondary">Comma-separated cipher suites</p>
                      </div>

                      <!-- IKE Lifetime -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">IKE Lifetime</label>
                        <input
                          v-model="formData.ike_lifetime"
                          type="text"
                          placeholder="4h"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- ESP Lifetime -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">ESP Lifetime</label>
                        <input
                          v-model="formData.esp_lifetime"
                          type="text"
                          placeholder="1h"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>
                    </div>
                  </div>

                  <!-- Section: DPD & Actions -->
                  <div>
                    <h3 class="text-base font-semibold text-text border-b border-border pb-2 mb-4">Dead Peer Detection & Actions</h3>
                    <div class="grid grid-cols-3 gap-4">
                      <!-- DPD Delay -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">DPD Delay</label>
                        <input
                          v-model="formData.dpd_delay"
                          type="text"
                          placeholder="30s"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- DPD Timeout -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">DPD Timeout</label>
                        <input
                          v-model="formData.dpd_timeout"
                          type="text"
                          placeholder="120s"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>

                      <!-- DPD Action -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">DPD Action</label>
                        <ThemedSelect
                          v-model="formData.dpd_action"
                          :options="dpdActionOptions"
                          placeholder="Select..."
                        />
                      </div>

                      <!-- Start Action -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Start Action</label>
                        <ThemedSelect
                          v-model="formData.start_action"
                          :options="startActionOptions"
                          placeholder="Select..."
                        />
                      </div>

                      <!-- Close Action -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Close Action</label>
                        <ThemedSelect
                          v-model="formData.close_action"
                          :options="closeActionOptions"
                          placeholder="Select..."
                        />
                      </div>

                      <!-- Rekey Time -->
                      <div>
                        <label class="block text-sm font-medium text-text mb-2">Rekey Time</label>
                        <input
                          v-model="formData.rekey_time"
                          type="text"
                          placeholder="4h"
                          class="w-full rounded-md border-border bg-surface text-text shadow-sm focus:border-info-500 focus:ring-info-500"
                        />
                      </div>
                    </div>

                    <!-- Toggles -->
                    <div class="flex flex-wrap gap-6 mt-4">
                      <label class="flex items-center">
                        <input
                          v-model="formData.mobike"
                          type="checkbox"
                          class="h-4 w-4 rounded border-border text-info-600 focus:ring-info-600"
                        />
                        <span class="ml-2 text-sm text-text">Enable MOBIKE</span>
                      </label>
                      <label class="flex items-center">
                        <input
                          v-model="formData.autostart"
                          type="checkbox"
                          class="h-4 w-4 rounded border-border text-info-600 focus:ring-info-600"
                        />
                        <span class="ml-2 text-sm text-text">Auto-start on boot</span>
                      </label>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="bg-surface-secondary/50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6 gap-3 border-t border-border">
                <button
                  type="button"
                  :disabled="!canCreate || creating"
                  class="inline-flex w-full justify-center rounded-md bg-info-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-info-500 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                  @click="createInterface"
                >
                  {{ creating ? 'Creating...' : 'Create Interface' }}
                </button>
                <button
                  type="button"
                  class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:mt-0 sm:w-auto"
                  @click="closeModal"
                >
                  Cancel
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { Dialog, DialogPanel, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  XMarkIcon,
  EyeIcon,
  EyeSlashIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'
import { createIPSecInterface, getIPSecCAs, getIPSecCertificates } from '@/services/ipsecApi'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  agents: {
    type: Array,
    default: () => []
  },
  existingInterfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'complete'])

const { showToast } = useToast()

const creating = ref(false)
const showPsk = ref(false)
const showEapSecret = ref(false)

// Data for certificates
const certificates = ref([])
const cas = ref([])

// Form Data with all options
const formData = ref({
  agent_id: '',
  interface_name: '',
  interface_type: 'roadwarrior',
  ike_version: 2,
  address: '', // Server VPN address in CIDR (e.g., 10.100.125.254/24)
  local_addrs: '',
  remote_addrs: '',
  local_port: null,
  remote_port: null,
  local_ts: '',
  remote_ts: '',
  encap: false,
  auth_method: 'psk',
  local_id: '',
  remote_id: '',
  psk: '',
  eap_identity: '',
  eap_secret: '',
  local_cert_id: '',
  ca_cert_id: '',
  ike_proposals: '',
  esp_proposals: '',
  ike_lifetime: '',
  esp_lifetime: '',
  dpd_delay: '',
  dpd_timeout: '',
  dpd_action: 'restart',
  start_action: 'none',
  close_action: 'none',
  rekey_time: '',
  mobike: true,
  autostart: false
})

// Select options
const agentOptions = computed(() => {
  return props.agents.map(agent => ({
    value: agent.agent_id || agent.id,
    label: agent.hostname || agent.name || agent.agent_id || agent.id
  }))
})

const interfaceTypeOptions = [
  { value: 'roadwarrior', label: 'Road Warrior (Remote Access)' },
  { value: 'site_to_site', label: 'Site-to-Site' },
  { value: 'overlay_providers', label: 'Overlay Provider' },
  { value: 'overlay_clients', label: 'Overlay Client' }
]

const ikeVersionOptions = [
  { value: 2, label: 'IKEv2 (Recommended)' },
  { value: 1, label: 'IKEv1 (Legacy)' }
]

const authMethodOptions = [
  { value: 'psk', label: 'Pre-Shared Key (PSK)' },
  { value: 'pubkey', label: 'X.509 Certificate' },
  { value: 'eap-mschapv2', label: 'EAP-MSCHAPv2' },
  { value: 'eap-tls', label: 'EAP-TLS' }
]

const dpdActionOptions = [
  { value: 'restart', label: 'Restart' },
  { value: 'clear', label: 'Clear' },
  { value: 'trap', label: 'Trap' },
  { value: 'none', label: 'None' }
]

const startActionOptions = [
  { value: 'none', label: 'None' },
  { value: 'trap', label: 'Trap (on-demand)' },
  { value: 'start', label: 'Start (immediate)' }
]

const closeActionOptions = [
  { value: 'none', label: 'None' },
  { value: 'trap', label: 'Trap' },
  { value: 'restart', label: 'Restart' }
]

const certificateOptions = computed(() => {
  return certificates.value.map(cert => ({
    value: cert.id,
    label: `${cert.common_name} (${cert.issuer_cn || 'self-signed'})`
  }))
})

const caOptions = computed(() => {
  return cas.value.map(ca => ({
    value: ca.id,
    label: `${ca.name} (${ca.common_name})`
  }))
})

// Validation
const canCreate = computed(() => {
  if (!formData.value.agent_id || !formData.value.interface_name || !formData.value.remote_addrs) {
    return false
  }
  if (!formData.value.auth_method || !formData.value.local_id) {
    return false
  }
  if (formData.value.auth_method === 'psk' && !formData.value.psk) {
    return false
  }
  if (formData.value.auth_method === 'pubkey' && !formData.value.local_cert_id) {
    return false
  }
  if (formData.value.auth_method === 'eap-mschapv2' && (!formData.value.eap_identity || !formData.value.eap_secret)) {
    return false
  }
  return true
})

// Methods
const closeModal = () => {
  showPsk.value = false
  showEapSecret.value = false
  formData.value = {
    agent_id: '',
    interface_name: '',
    interface_type: 'roadwarrior',
    ike_version: 2,
    address: '',
    local_addrs: '',
    remote_addrs: '',
    local_port: null,
    remote_port: null,
    local_ts: '',
    remote_ts: '',
    encap: false,
    auth_method: 'psk',
    local_id: '',
    remote_id: '',
    psk: '',
    eap_identity: '',
    eap_secret: '',
    local_cert_id: '',
    ca_cert_id: '',
    ike_proposals: '',
    esp_proposals: '',
    ike_lifetime: '',
    esp_lifetime: '',
    dpd_delay: '',
    dpd_timeout: '',
    dpd_action: 'restart',
    start_action: 'none',
    close_action: 'none',
    rekey_time: '',
    mobike: true,
    autostart: false
  }
  emit('close')
}

const createInterface = async () => {
  try {
    creating.value = true

    // Build request payload with all provided values
    const payload = {
      agent_id: formData.value.agent_id,
      interface_name: formData.value.interface_name,
      interface_type: formData.value.interface_type,
      ike_version: formData.value.ike_version,
      auth_method: formData.value.auth_method,
      local_id: formData.value.local_id,
      mobike: formData.value.mobike,
      autostart: formData.value.autostart
    }

    // Network settings
    if (formData.value.address) {
      payload.address = formData.value.address
    }
    if (formData.value.local_addrs) {
      payload.local_addrs = formData.value.local_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.remote_addrs) {
      payload.remote_addrs = formData.value.remote_addrs.split(',').map(s => s.trim())
    }
    if (formData.value.local_port) payload.local_port = formData.value.local_port
    if (formData.value.remote_port) payload.remote_port = formData.value.remote_port
    if (formData.value.local_ts) {
      payload.local_ts = formData.value.local_ts.split(',').map(s => s.trim())
    }
    if (formData.value.remote_ts) {
      payload.remote_ts = formData.value.remote_ts.split(',').map(s => s.trim())
    }
    if (formData.value.encap) payload.encap = true
    if (formData.value.remote_id) payload.remote_id = formData.value.remote_id

    // Authentication
    if (formData.value.auth_method === 'psk') {
      payload.psk = formData.value.psk
    } else if (formData.value.auth_method === 'pubkey') {
      // API expects local_certs and ca_certs as arrays
      if (formData.value.local_cert_id) {
        payload.local_certs = [formData.value.local_cert_id]
      }
      if (formData.value.ca_cert_id) {
        payload.ca_certs = [formData.value.ca_cert_id]
      }
    } else if (formData.value.auth_method === 'eap-mschapv2') {
      payload.eap_identity = formData.value.eap_identity
      payload.eap_secret = formData.value.eap_secret
    }

    // Crypto settings
    if (formData.value.ike_proposals) {
      payload.ike_proposals = formData.value.ike_proposals.split(',').map(s => s.trim())
    }
    if (formData.value.esp_proposals) {
      payload.esp_proposals = formData.value.esp_proposals.split(',').map(s => s.trim())
    }
    if (formData.value.ike_lifetime) payload.ike_lifetime = formData.value.ike_lifetime
    if (formData.value.esp_lifetime) payload.esp_lifetime = formData.value.esp_lifetime

    // DPD and actions
    if (formData.value.dpd_delay) payload.dpd_delay = formData.value.dpd_delay
    if (formData.value.dpd_timeout) payload.dpd_timeout = formData.value.dpd_timeout
    if (formData.value.dpd_action) payload.dpd_action = formData.value.dpd_action
    if (formData.value.start_action) payload.start_action = formData.value.start_action
    if (formData.value.close_action) payload.close_action = formData.value.close_action
    if (formData.value.rekey_time) payload.rekey_time = formData.value.rekey_time

    const response = await createIPSecInterface(payload)

    showToast(`IPSec interface "${formData.value.interface_name}" created successfully`, 'success')
    emit('complete', response)
    closeModal()
  } catch (error) {
    console.error('Failed to create IPSec interface:', error)
    showToast('Failed to create interface: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    creating.value = false
  }
}

// Fetch CAs and certificates
const fetchCAsAndCerts = async () => {
  try {
    const caResponse = await getIPSecCAs()
    cas.value = caResponse.cas || []

    if (cas.value.length > 0) {
      const allCerts = []
      for (const ca of cas.value) {
        try {
          const certResponse = await getIPSecCertificates(ca.id)
          allCerts.push(...(certResponse.certificates || []))
        } catch (err) {
          console.warn(`Failed to fetch certificates for CA ${ca.id}:`, err)
        }
      }
      certificates.value = allCerts
    }
  } catch (error) {
    console.warn('Failed to fetch CAs:', error)
  }
}

// Initialize on open
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    fetchCAsAndCerts()
  }
}, { immediate: true })
</script>
