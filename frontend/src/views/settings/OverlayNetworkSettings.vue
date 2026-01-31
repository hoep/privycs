<template>
  <div class="card p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-text">Overlay Network Configuration</h2>
      <p class="mt-2 text-sm text-text-secondary">
        Configure the internal veth subnet used for VPN exit namespace communication
      </p>
    </div>

    <!-- Info Banner -->
    <div class="mb-6 p-4 rounded-lg bg-primary-50 dark:bg-primary-900/20 border border-primary-200 dark:border-primary-800">
      <div class="flex">
        <InformationCircleIcon class="h-5 w-5 text-info-500 flex-shrink-0 mt-0.5" />
        <div class="ml-3">
          <h3 class="text-sm font-medium text-info-800 dark:text-info-200">About Overlay Networks</h3>
          <p class="mt-1 text-sm text-primary-700 dark:text-primary-300">
            The veth subnet is used for internal communication between the host and VPN exit namespaces.
            Each VPN provider peer gets a /{{ config.overlay_veth_prefix_length || 30 }} subnet within this range.
            Changes will apply to new namespace connections.
          </p>
        </div>
      </div>
    </div>

    <!-- Agent Selection -->
    <div class="mb-6">
      <label class="block text-sm font-medium text-text mb-2">Select Agent</label>
      <ThemedSelect
        v-model="selectedAgentId"
        :options="agentOptions"
        @change="loadConfig"
        class="w-full md:w-96"
        placeholder="Select an agent..."
      />
      <p class="mt-1 text-xs text-text-tertiary">Choose the agent to configure overlay network settings for</p>
    </div>

    <div v-if="selectedAgentId" class="space-y-6">
      <!-- Veth Base Subnet -->
      <div>
        <label class="block text-sm font-medium text-text mb-2">Veth Base Subnet</label>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <div class="relative">
              <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                <GlobeAltIcon class="h-5 w-5 text-text-tertiary" />
              </div>
              <input
                type="text"
                v-model="config.overlay_veth_base_subnet"
                placeholder="10.200.0.0/16"
                class="input w-full pl-10"
              />
            </div>
            <p class="mt-1 text-xs text-text-tertiary">Base CIDR range for veth pair subnets (e.g., 10.200.0.0/16)</p>
          </div>
          <div>
            <div class="relative">
              <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3 z-10">
                <HashtagIcon class="h-5 w-5 text-text-tertiary" />
              </div>
              <NumberInput
                v-model="config.overlay_veth_prefix_length"
                :min="24"
                :max="32"
                placeholder="30"
                inputClass="pl-10"
              />
            </div>
            <p class="mt-1 text-xs text-text-tertiary">Subnet size for each veth pair (30 = /30 = 4 IPs per namespace)</p>
          </div>
        </div>
      </div>

      <!-- Calculated Values -->
      <div class="subcard p-4">
        <h4 class="text-sm font-medium text-text mb-3">Calculated Values</h4>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div class="flex items-center space-x-2">
            <span class="text-sm text-text-secondary">Available Subnets:</span>
            <span class="text-sm font-medium text-text">{{ calculatedSubnets }}</span>
          </div>
          <div class="flex items-center space-x-2">
            <span class="text-sm text-text-secondary">Example Veth IPs:</span>
            <span class="text-sm font-medium text-text font-mono">{{ exampleVethIPs }}</span>
          </div>
        </div>
      </div>

      <!-- Status Message -->
      <div v-if="message" class="p-4 rounded-lg" :class="[
        messageType === 'success'
          ? 'bg-primary-50 dark:bg-primary-900/20 text-primary-800 dark:text-primary-200 border border-primary-200 dark:border-primary-800'
          : 'bg-primary-50 dark:bg-primary-900/20 text-error-800 dark:text-error-200 border border-error-200 dark:border-error-800'
      ]">
        <div class="flex items-center">
          <CheckCircleIcon v-if="messageType === 'success'" class="h-5 w-5 mr-2" />
          <ExclamationCircleIcon v-else class="h-5 w-5 mr-2" />
          {{ message }}
        </div>
      </div>

      <!-- Action Buttons -->
      <div class="flex items-center space-x-3 pt-4 border-t border-border">
        <button
          @click="resetConfig"
          :disabled="isLoading"
          class="inline-flex items-center px-4 py-2.5 bg-surface-secondary hover:bg-surface-tertiary text-text text-sm font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-border focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <ArrowPathIcon class="h-4 w-4 mr-2" />
          Reset to Defaults
        </button>
        <button
          @click="refreshConfig"
          :disabled="isLoading"
          class="inline-flex items-center px-4 py-2.5 bg-surface-tertiary hover:bg-surface-secondary text-text text-sm font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-border focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <ArrowPathIcon :class="['h-4 w-4 mr-2', { 'animate-spin': isLoading }]" />
          {{ isLoading ? 'Loading...' : 'Refresh' }}
        </button>
        <button
          @click="saveConfig"
          :disabled="isSaving || !hasChanges"
          class="inline-flex items-center px-4 py-2.5 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          <ArrowPathIcon v-if="isSaving" class="animate-spin h-4 w-4 mr-2" />
          <CheckIcon v-else class="h-4 w-4 mr-2" />
          {{ isSaving ? 'Saving...' : 'Save Configuration' }}
        </button>
      </div>
    </div>

    <!-- No Agent Selected State -->
    <div v-else class="text-center py-8">
      <ServerIcon class="mx-auto h-12 w-12 text-text-tertiary" />
      <h3 class="mt-2 text-sm font-medium text-text">No Agent Selected</h3>
      <p class="mt-1 text-sm text-text-secondary">
        Select an agent from the dropdown above to configure overlay network settings.
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import {
  ArrowPathIcon,
  CheckIcon,
  GlobeAltIcon,
  HashtagIcon,
  InformationCircleIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  ServerIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import ThemedSelect from '@/components/ui/ThemedSelect.vue'
import NumberInput from '@/components/ui/NumberInput.vue'

const isLoading = ref(false)
const isSaving = ref(false)
const selectedAgentId = ref('')
const agents = ref([])
const config = reactive({
  overlay_veth_base_subnet: '10.200.0.0/16',
  overlay_veth_prefix_length: 30
})
const originalConfig = ref({})
const message = ref('')
const messageType = ref('')

const hasChanges = computed(() => {
  return JSON.stringify(config) !== JSON.stringify(originalConfig.value)
})

// Agent options for ThemedSelect
const agentOptions = computed(() => {
  const options = [{ value: '', label: 'Select an agent...', disabled: true }]
  agents.value.forEach(agent => {
    options.push({
      value: agent.agent_id,
      label: `${agent.agent_id} (${agent.agent_hostname || 'Unknown'})`
    })
  })
  return options
})

const calculatedSubnets = computed(() => {
  try {
    const baseParts = config.overlay_veth_base_subnet.split('/')
    if (baseParts.length !== 2) return 'Invalid subnet'
    const basePrefixLength = parseInt(baseParts[1])
    const vethPrefixLength = config.overlay_veth_prefix_length || 30
    if (vethPrefixLength <= basePrefixLength) return 'Invalid configuration'
    const numSubnets = Math.pow(2, vethPrefixLength - basePrefixLength)
    return numSubnets.toLocaleString() + ' subnets'
  } catch {
    return 'Invalid subnet'
  }
})

const exampleVethIPs = computed(() => {
  try {
    const baseParts = config.overlay_veth_base_subnet.split('/')[0].split('.')
    if (baseParts.length !== 4) return 'Invalid'
    return `${baseParts[0]}.${baseParts[1]}.1.1 / ${baseParts[0]}.${baseParts[1]}.1.2`
  } catch {
    return 'Invalid'
  }
})

async function loadAgents() {
  try {
    const response = await apiRequest('/api/v1/agents', { method: 'GET' })
    // API returns array directly, not wrapped in object
    agents.value = Array.isArray(response) ? response : (response.agents || [])
    if (agents.value.length > 0 && !selectedAgentId.value) {
      selectedAgentId.value = agents.value[0].agent_id
    }
  } catch (err) {
    console.error('Failed to load agents:', err)
    showMessage('Failed to load agents', 'error')
  }
}

async function loadConfig() {
  if (!selectedAgentId.value) return

  isLoading.value = true
  clearMessage()

  try {
    const response = await apiRequest(`/api/v1/agent/${selectedAgentId.value}/overlay-config`, {
      method: 'GET'
    })
    if (response.overlay_config) {
      Object.assign(config, response.overlay_config)
      originalConfig.value = { ...response.overlay_config }
    }
  } catch (err) {
    console.error('Failed to load overlay config:', err)
    showMessage('Failed to load configuration', 'error')
  } finally {
    isLoading.value = false
  }
}

async function saveConfig() {
  if (!selectedAgentId.value) return

  isSaving.value = true
  clearMessage()

  try {
    await apiRequest(`/api/v1/agent/${selectedAgentId.value}/overlay-config`, {
      method: 'PUT',
      data: {
        overlay_veth_base_subnet: config.overlay_veth_base_subnet,
        overlay_veth_prefix_length: config.overlay_veth_prefix_length
      }
    })
    originalConfig.value = { ...config }
    showMessage('Configuration saved successfully. Changes will apply to new namespace connections.', 'success')
  } catch (err) {
    console.error('Failed to save overlay config:', err)
    showMessage(err.message || 'Failed to save configuration', 'error')
  } finally {
    isSaving.value = false
  }
}

function resetConfig() {
  config.overlay_veth_base_subnet = '10.200.0.0/16'
  config.overlay_veth_prefix_length = 30
}

function refreshConfig() {
  loadConfig()
}

function showMessage(text, type) {
  message.value = text
  messageType.value = type
  setTimeout(() => {
    clearMessage()
  }, 5000)
}

function clearMessage() {
  message.value = ''
  messageType.value = ''
}

watch(selectedAgentId, () => {
  if (selectedAgentId.value) {
    loadConfig()
  }
})

onMounted(async () => {
  await loadAgents()
  if (selectedAgentId.value) {
    await loadConfig()
  }
})
</script>
