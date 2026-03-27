<template>
  <div>
    <label class="block text-sm font-medium text-text mb-2" :title="helpText">
      {{ label }}
      <span v-if="required" class="text-error-500">*</span>
      <span v-else class="text-xs text-text-tertiary ml-1">(Optional)</span>
    </label>
    <div class="border border-border rounded-lg bg-background">
      <!-- Selected Networks Display -->
      <div class="p-3 min-h-[60px]">
        <div v-if="selectedNetworks.length === 0" class="text-sm text-text-tertiary">
          No bypass networks selected - all traffic routed through VPN
        </div>
        <div v-else class="flex flex-wrap gap-2">
          <span
            v-for="network in selectedNetworks"
            :key="network.id || network.network_cidr"
            class="inline-flex items-center gap-1 px-2 py-1 text-xs font-medium bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300 rounded-md"
          >
            <NoSymbolIcon class="h-3 w-3" />
            <span>{{ network.network_name }}</span>
            <span class="text-primary-600 dark:text-primary-400 font-mono">{{ network.network_cidr }}</span>
            <button
              @click="removeNetwork(network)"
              class="ml-1 hover:text-error-600 dark:hover:text-error-400"
              type="button"
            >
              <XMarkIcon class="h-3 w-3" />
            </button>
          </span>
        </div>
      </div>

      <!-- Add Button -->
      <div class="border-t border-border p-2">
        <button
          @click="showSelector = !showSelector"
          type="button"
          class="text-sm text-primary-600 dark:text-primary-400 hover:text-primary-700 dark:hover:text-primary-300 flex items-center gap-1"
        >
          <PlusIcon class="h-4 w-4" />
          <span>{{ showSelector ? 'Hide' : 'Add' }} Bypass Networks</span>
        </button>
      </div>

      <!-- Network Picker -->
      <div v-if="showSelector" class="border-t border-border p-3 bg-surface-secondary max-h-64 overflow-y-auto">
        <div v-if="loading" class="text-center py-4">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-primary-600 mx-auto"></div>
        </div>
        <div v-else-if="availableNetworks.length === 0" class="text-sm text-text-tertiary text-center py-4">
          All networks selected or no networks defined
        </div>
        <div v-else class="space-y-1">
          <button
            v-for="network in availableNetworks"
            :key="network.id"
            @click="addNetwork(network)"
            type="button"
            class="w-full flex items-center justify-between p-2 rounded hover:bg-surface text-left transition-colors"
          >
            <div class="flex items-center gap-2">
              <NoSymbolIcon class="h-4 w-4 text-warning-500" />
              <div>
                <p class="text-sm font-medium text-text">{{ network.network_name }}</p>
                <p class="text-xs text-text-tertiary font-mono">{{ network.network_cidr }}</p>
              </div>
            </div>
            <PlusCircleIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
          </button>
        </div>
      </div>
    </div>
    <p class="mt-1 text-xs text-text-tertiary">{{ helpText }}</p>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { NoSymbolIcon, PlusIcon, PlusCircleIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'

const props = defineProps({
  modelValue: {
    type: String,
    default: ''
  },
  label: {
    type: String,
    default: 'Bypass Networks'
  },
  helpText: {
    type: String,
    default: 'Networks that bypass the overlay exit tunnel. Traffic flow: Client -> VPN Tunnel -> Agent -> eth0 (standard interface) instead of Agent -> Overlay Exit. Used for local resources or geo-dependent content.'
  },
  required: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue'])

const loading = ref(false)
const allNetworks = ref([])
const selectedNetworks = ref([])
const showSelector = ref(false)

// Parse comma-separated CIDRs to network objects
function parseNetworksInput(input) {
  if (!input) return []

  const cidrs = input.split(',').map(c => c.trim()).filter(c => c)

  // Match against known networks or create ad-hoc entries
  return cidrs.map(cidr => {
    const known = allNetworks.value.find(n => n.network_cidr === cidr)
    if (known) return known
    // Create ad-hoc entry for unknown CIDRs (e.g., manually entered)
    return { id: `custom-${cidr}`, network_name: 'Custom', network_cidr: cidr }
  })
}

// Convert network objects to comma-separated CIDR string
function networksToString(networks) {
  if (!networks || networks.length === 0) return ''
  return networks.map(n => n.network_cidr).join(', ')
}

// Available networks (not yet selected)
const availableNetworks = computed(() => {
  const selectedCidrs = selectedNetworks.value.map(n => n.network_cidr)
  return allNetworks.value.filter(n => !selectedCidrs.includes(n.network_cidr))
})

onMounted(async () => {
  await loadNetworks()
  selectedNetworks.value = parseNetworksInput(props.modelValue)
})

// Watch for external changes
watch(() => props.modelValue, (newVal) => {
  selectedNetworks.value = parseNetworksInput(newVal)
})

async function loadNetworks() {
  loading.value = true
  try {
    const data = await apiRequest('/api/v1/networks', { method: 'GET' })
    allNetworks.value = data.networks || []
  } catch (err) {
    console.error('Failed to load networks:', err)
    allNetworks.value = []
  } finally {
    loading.value = false
  }
}

function addNetwork(network) {
  selectedNetworks.value.push(network)
  emit('update:modelValue', networksToString(selectedNetworks.value))
}

function removeNetwork(network) {
  selectedNetworks.value = selectedNetworks.value.filter(
    n => n.network_cidr !== network.network_cidr
  )
  emit('update:modelValue', networksToString(selectedNetworks.value))
}
</script>
