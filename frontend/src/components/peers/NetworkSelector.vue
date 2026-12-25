<template>
  <div class="space-y-4">
    <!-- Server Networks Selector -->
    <div>
      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5" :title="serverHelpText">
        {{ serverLabel }} <span v-if="required" class="text-error-500">*</span>
      </label>
      <div class="border border-[var(--line-2)] rounded-[10px] bg-[var(--surface-2)]">
        <!-- Selected Networks Display -->
        <div class="p-3 min-h-[60px]">
          <div v-if="selectedServerNetworks.length === 0" class="text-sm text-text-tertiary">
            No networks selected
          </div>
          <div v-else class="flex flex-wrap gap-2">
            <span
              v-for="network in selectedServerNetworks"
              :key="network.id"
              class="inline-flex items-center gap-1 px-2 py-1 text-xs font-medium bg-[rgba(0,205,171,0.12)] text-[var(--teal)] rounded-md"
            >
              <span v-if="network.network_name">{{ network.network_name }}</span>
              <span class="text-[var(--teal)] font-mono">{{ network.network_cidr }}</span>
              <button
                @click="removeServerNetwork(network)"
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
            @click="showServerSelector = !showServerSelector"
            type="button"
            class="text-sm text-[var(--teal)] hover:opacity-80 flex items-center gap-1"
          >
            <PlusIcon class="h-4 w-4" />
            <span>{{ showServerSelector ? 'Hide Networks' : 'Add Networks' }}</span>
          </button>
        </div>

        <!-- Network Picker -->
        <div v-if="showServerSelector" class="border-t border-border p-3 bg-[rgba(127,127,127,0.06)] max-h-64 overflow-y-auto">
          <div v-if="loading" class="text-center py-4">
            <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-[var(--teal)] mx-auto"></div>
          </div>
          <div v-else-if="availableServerNetworks.length === 0" class="text-sm text-text-tertiary text-center py-4">
            All networks selected
          </div>
          <div v-else class="space-y-1">
            <button
              v-for="network in availableServerNetworks"
              :key="network.id"
              @click="addServerNetwork(network)"
              type="button"
              class="w-full flex items-center justify-between p-2 rounded hover:bg-surface-secondary text-left"
            >
              <div class="flex items-center gap-2">
                <GlobeAltIcon class="h-4 w-4 text-text-tertiary" />
                <div>
                  <p class="text-sm font-medium text-text">{{ network.network_name }}</p>
                  <p class="text-xs text-text-tertiary font-mono">{{ network.network_cidr }}</p>
                </div>
              </div>
              <PlusCircleIcon class="h-5 w-5 text-[var(--teal)]" />
            </button>
          </div>
        </div>
      </div>
      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">{{ serverHelpText }}</p>
    </div>

    <!-- Peer Networks Selector (hidden for site-to-site: each side's networks are
         already captured by the OTHER side's server list, so a separate peer list
         would be redundant) -->
    <div v-if="!hidePeerSection">
      <label class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5" :title="peerHelpText">
        {{ peerLabel }} <span v-if="required" class="text-error-500">*</span>
      </label>
      <div class="border border-[var(--line-2)] rounded-[10px] bg-[var(--surface-2)]">
        <!-- Selected Networks Display -->
        <div class="p-3 min-h-[60px]">
          <div v-if="selectedPeerNetworks.length === 0" class="text-sm text-text-tertiary">
            No networks selected
          </div>
          <div v-else class="flex flex-wrap gap-2">
            <span
              v-for="network in selectedPeerNetworks"
              :key="network.id"
              class="inline-flex items-center gap-1 px-2 py-1 text-xs font-medium bg-[rgba(0,205,171,0.12)] text-[var(--teal)] rounded-md"
            >
              <span v-if="network.network_name">{{ network.network_name }}</span>
              <span class="text-[var(--teal)] font-mono">{{ network.network_cidr }}</span>
              <button
                @click="removePeerNetwork(network)"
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
            @click="showPeerSelector = !showPeerSelector"
            type="button"
            class="text-sm text-[var(--teal)] hover:opacity-80 flex items-center gap-1"
          >
            <PlusIcon class="h-4 w-4" />
            <span>{{ showPeerSelector ? 'Hide Networks' : 'Add Networks' }}</span>
          </button>
        </div>

        <!-- Network Picker -->
        <div v-if="showPeerSelector" class="border-t border-border p-3 bg-[rgba(127,127,127,0.06)] max-h-64 overflow-y-auto">
          <div v-if="loading" class="text-center py-4">
            <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-[var(--teal)] mx-auto"></div>
          </div>
          <div v-else-if="availablePeerNetworks.length === 0" class="text-sm text-text-tertiary text-center py-4">
            All networks selected
          </div>
          <div v-else class="space-y-1">
            <button
              v-for="network in availablePeerNetworks"
              :key="network.id"
              @click="addPeerNetwork(network)"
              type="button"
              class="w-full flex items-center justify-between p-2 rounded hover:bg-surface-secondary text-left"
            >
              <div class="flex items-center gap-2">
                <GlobeAltIcon class="h-4 w-4 text-text-tertiary" />
                <div>
                  <p class="text-sm font-medium text-text">{{ network.network_name }}</p>
                  <p class="text-xs text-text-tertiary font-mono">{{ network.network_cidr }}</p>
                </div>
              </div>
              <PlusCircleIcon class="h-5 w-5 text-[var(--teal)]" />
            </button>
          </div>
        </div>
      </div>
      <p class="mt-1.5 text-[11.5px] text-[var(--fg-4)]">{{ peerHelpText }}</p>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted } from 'vue'
import { GlobeAltIcon, PlusIcon, PlusCircleIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'

const props = defineProps({
  serverNetworks: {
    type: [String, Array],
    default: ''
  },
  peerNetworks: {
    type: [String, Array],
    default: ''
  },
  serverLabel: {
    type: String,
    default: tr('Server Networks')
  },
  peerLabel: {
    type: String,
    default: tr('Networks Behind Peer')
  },
  serverHelpText: {
    type: String,
    default: tr('Routes pushed to the client. Traffic for these networks goes through the VPN tunnel. Format: one route per line (CIDR or \'route network netmask\').')
  },
  peerHelpText: {
    type: String,
    default: tr('Networks that exist behind this client (e.g., a branch office LAN). The server routes traffic for these networks through this client\'s tunnel.')
  },
  required: {
    type: Boolean,
    default: false
  },
  // When true, only the server-networks list is rendered (used by site-to-site,
  // where the peer half is redundant). Defaults to false so the peer dialogs are
  // unchanged.
  hidePeerSection: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:serverNetworks', 'update:peerNetworks'])

// Helper function to parse CIDR strings to network objects
function parseNetworksInput(input) {
  if (!input) return []

  // If already array of objects, return as-is
  if (Array.isArray(input) && input.length > 0 && typeof input[0] === 'object') {
    return input
  }

  // A string holds one network per line or comma. An entry that is not in the
  // catalogue stays selected: dropping it here would delete it on the next change.
  const cidrs = typeof input === 'string'
    ? [...new Set(input.split(/[\n,]/).map(c => c.trim()).filter(c => c))]
    : []

  return cidrs.map(cidr =>
    allNetworks.value.find(n => n.network_cidr === cidr) ||
    { id: `custom:${cidr}`, network_name: '', network_cidr: cidr }
  )
}

// Helper function to convert network objects to CIDR string
function networksToString(networks) {
  if (!networks || networks.length === 0) return ''
  return networks.map(n => n.network_cidr).join(',')
}

const loading = ref(false)
const allNetworks = ref([])
const selectedServerNetworks = ref([])
const selectedPeerNetworks = ref([])
const showServerSelector = ref(false)
const showPeerSelector = ref(false)

// Available networks (not yet selected)
const availableServerNetworks = computed(() => {
  const selectedIds = selectedServerNetworks.value.map(n => n.id)
  return allNetworks.value.filter(n => !selectedIds.includes(n.id))
})

const availablePeerNetworks = computed(() => {
  const selectedIds = selectedPeerNetworks.value.map(n => n.id)
  return allNetworks.value.filter(n => !selectedIds.includes(n.id))
})

// Load available networks first
onMounted(async () => {
  await loadNetworks()
  // Initialize selected networks after loading all networks
  selectedServerNetworks.value = parseNetworksInput(props.serverNetworks)
  selectedPeerNetworks.value = parseNetworksInput(props.peerNetworks)
})

// Watch for external changes
watch(() => props.serverNetworks, (newVal) => {
  selectedServerNetworks.value = parseNetworksInput(newVal)
})

watch(() => props.peerNetworks, (newVal) => {
  selectedPeerNetworks.value = parseNetworksInput(newVal)
})

async function loadNetworks() {
  loading.value = true
  try {
    const data = await apiRequest('/api/v1/networks', {
      method: 'GET'
    })
    allNetworks.value = data.networks || []
  } catch (err) {
    console.error('Failed to load networks:', err)
    allNetworks.value = []
  } finally {
    loading.value = false
  }
}

function addServerNetwork(network) {
  selectedServerNetworks.value.push(network)
  emit('update:serverNetworks', networksToString(selectedServerNetworks.value))
}

function removeServerNetwork(network) {
  selectedServerNetworks.value = selectedServerNetworks.value.filter(n => n.id !== network.id)
  emit('update:serverNetworks', networksToString(selectedServerNetworks.value))
}

function addPeerNetwork(network) {
  selectedPeerNetworks.value.push(network)
  emit('update:peerNetworks', networksToString(selectedPeerNetworks.value))
}

function removePeerNetwork(network) {
  selectedPeerNetworks.value = selectedPeerNetworks.value.filter(n => n.id !== network.id)
  emit('update:peerNetworks', networksToString(selectedPeerNetworks.value))
}
</script>
