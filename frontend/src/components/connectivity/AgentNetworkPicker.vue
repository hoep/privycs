<template>
  <div class="space-y-2">
    <label class="block text-xs font-medium text-text-secondary">
      Routable Networks
    </label>

    <!-- Loading state -->
    <div v-if="loading" class="flex items-center space-x-2 py-2 text-xs text-text-secondary">
      <svg class="animate-spin h-4 w-4 text-primary-500 flex-shrink-0" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 22 6.477 22 12h-4z" />
      </svg>
      <span>Loading discovered networks...</span>
    </div>

    <!-- Error state -->
    <div v-else-if="fetchError" class="p-2 bg-error-50 dark:bg-error-900/10 border border-error-200 dark:border-error-800 rounded text-xs text-error-700 dark:text-error-300">
      Could not load networks: {{ fetchError }}
    </div>

    <!-- Network list -->
    <div v-else class="border border-border rounded-lg overflow-hidden">
      <!-- Discovered networks -->
      <div v-if="networks.length > 0" class="divide-y divide-border max-h-44 overflow-y-auto">
        <label
          v-for="net in networks"
          :key="net.cidr"
          class="flex items-center space-x-3 px-3 py-2 hover:bg-surface-secondary cursor-pointer select-none"
        >
          <input
            type="checkbox"
            :value="net.cidr"
            :checked="modelValue.includes(net.cidr)"
            @change="toggle(net.cidr)"
            class="h-4 w-4 rounded border-border text-primary-600 focus:ring-primary-500 focus:ring-offset-0 bg-surface"
          />
          <span class="flex-1 min-w-0">
            <span class="font-mono text-sm text-text">{{ net.cidr }}</span>
            <span v-if="net.name || net.iface" class="ml-2 text-xs text-text-tertiary">
              <span v-if="net.name">{{ net.name }}</span>
              <span v-if="net.name && net.iface"> &middot; </span>
              <span v-if="net.iface" class="font-mono">{{ net.iface }}</span>
            </span>
          </span>
        </label>
      </div>

      <!-- Empty — no routes discovered yet -->
      <div v-else class="px-3 py-3 text-xs text-text-tertiary">
        No networks discovered for this agent yet.
        Use the custom input below to add CIDRs manually.
      </div>

      <!-- Custom CIDR input row -->
      <div class="border-t border-border px-3 py-2 bg-surface-secondary flex items-center space-x-2">
        <input
          v-model="customInput"
          type="text"
          placeholder="Add custom CIDR (e.g. 192.168.1.0/24)"
          @keydown.enter.prevent="addCustom"
          class="flex-1 px-2 py-1 text-xs bg-surface border border-border rounded text-text placeholder:text-text-tertiary focus:outline-none focus:ring-1 focus:ring-primary-500 font-mono"
        />
        <button
          type="button"
          @click="addCustom"
          :disabled="!customInput.trim()"
          class="inline-flex items-center px-2 py-1 text-xs font-medium rounded border border-border text-text-secondary hover:text-text hover:bg-surface transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
        >
          <PlusIcon class="h-3.5 w-3.5 mr-1" />
          Add
        </button>
      </div>
    </div>

    <!-- Custom (manual) CIDRs that were added outside the discovered list -->
    <div v-if="customCidrs.length > 0" class="flex flex-wrap gap-1.5 mt-1">
      <span
        v-for="cidr in customCidrs"
        :key="cidr"
        class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-xs font-mono bg-surface-tertiary text-text border border-border"
      >
        {{ cidr }}
        <button
          type="button"
          @click="removeCustom(cidr)"
          class="ml-0.5 text-text-tertiary hover:text-error-500 transition-colors"
          aria-label="Remove custom CIDR"
        >
          <XMarkIcon class="h-3 w-3" />
        </button>
      </span>
    </div>

    <!-- Selection summary -->
    <p v-if="modelValue.length > 0" class="text-xs text-text-tertiary">
      {{ modelValue.length }} network{{ modelValue.length !== 1 ? 's' : '' }} selected
    </p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { PlusIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { getAgentNetworks, type AgentNetwork } from '@/services/siteToSiteApi'

const props = defineProps<{
  agentId: string
  /** Array of selected CIDRs — maps to subnet (first) + lan_networks (rest) */
  modelValue: string[]
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: string[]): void
}>()

const networks = ref<AgentNetwork[]>([])
const loading = ref(false)
const fetchError = ref('')
const customInput = ref('')

// CIDRs in modelValue that are NOT in the discovered list (i.e. manually typed)
const customCidrs = computed(() =>
  props.modelValue.filter(cidr => !networks.value.some(n => n.cidr === cidr))
)

const toggle = (cidr: string) => {
  const current = [...props.modelValue]
  const idx = current.indexOf(cidr)
  if (idx === -1) {
    current.push(cidr)
  } else {
    current.splice(idx, 1)
  }
  emit('update:modelValue', current)
}

const addCustom = () => {
  const cidr = customInput.value.trim()
  if (!cidr) return
  if (!props.modelValue.includes(cidr)) {
    emit('update:modelValue', [...props.modelValue, cidr])
  }
  customInput.value = ''
}

const removeCustom = (cidr: string) => {
  emit('update:modelValue', props.modelValue.filter(c => c !== cidr))
}

const loadNetworks = async (id: string) => {
  if (!id) {
    networks.value = []
    return
  }
  loading.value = true
  fetchError.value = ''
  try {
    networks.value = await getAgentNetworks(id)
  } catch (err: any) {
    fetchError.value = err?.message || 'Unknown error'
    networks.value = []
  } finally {
    loading.value = false
  }
}

watch(() => props.agentId, (id) => {
  loadNetworks(id)
}, { immediate: true })
</script>
