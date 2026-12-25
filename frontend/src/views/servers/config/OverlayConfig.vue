<template>
  <div>
    <div class="sec-head">
      <h2>Overlay Network</h2>
      <p>Configure the internal veth subnet used for VPN exit namespace communication.</p>
    </div>

    <!-- Overlay Network Settings -->
    <div class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>
        </span>
        <div class="pt">
          <b>Overlay Network Configuration</b>
          <span>Configure the internal veth subnet used for VPN exit namespace communication</span>
        </div>
      </div>
      <div class="pnl-b">
        <!-- Info Banner -->
        <div class="note">
          <span class="ni">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/></svg>
          </span>
          <div class="nb">
            <b>About Overlay Networks.</b> The veth subnet is used for internal communication between the host and VPN exit namespaces.
            Each VPN provider peer gets a /{{ config.overlay_veth_prefix_length || 30 }} subnet within this range.
            Changes apply to exits created from now on; existing exits keep their subnets.
          </div>
        </div>

        <!-- Veth Base Subnet -->
        <div class="row2">
          <div class="fld">
            <label class="fl">Veth Base Subnet</label>
            <input
              type="text"
              v-model="config.overlay_veth_base_subnet"
              placeholder="10.200.0.0/16"
              class="inp mono"
            />
            <div class="fh">Base CIDR range for veth pair subnets (e.g., 10.200.0.0/16)</div>
          </div>
          <div class="fld">
            <label class="fl">Subnet Size</label>
            <NumberInput
              v-model="config.overlay_veth_prefix_length"
              :min="24"
              :max="30"
              placeholder="30"
              size="md"
            />
            <div class="fh">Subnet size for each veth pair (30 = /30 = 4 IPs per namespace)</div>
          </div>
        </div>

        <!-- Calculated Values -->
        <div class="calc">
          <div class="ch">Calculated Values</div>
          <div class="crow"><span>Available Subnets</span><b>{{ calculatedSubnets }}</b></div>
          <div class="crow"><span>Example Veth IPs</span><b class="mono">{{ exampleVethIPs }}</b></div>
        </div>

        <!-- Status Message -->
        <div
          v-if="message"
          class="note"
          :style="messageType === 'success'
            ? 'border-color:var(--line-teal);background:rgba(43,168,156,.10)'
            : 'border-color:var(--danger-fg);background:rgba(238,66,61,.10)'"
        >
          <span class="ni" :style="messageType === 'success' ? 'color:var(--teal)' : 'color:var(--danger-fg)'">
            <svg v-if="messageType === 'success'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M8 12l3 3 5-6"/></svg>
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 8v5M12 16h.01"/></svg>
          </span>
          <div class="nb">{{ message }}</div>
        </div>

        <!-- Action Buttons -->
        <div class="btnrow">
          <button
            @click="resetConfig"
            :disabled="isLoading"
            class="btn btn-ghost btn-sm"
          >
            Reset to Defaults
          </button>
          <button
            @click="loadConfig"
            :disabled="isLoading"
            class="btn btn-ghost btn-sm"
          >
            {{ isLoading ? 'Loading...' : 'Refresh' }}
          </button>
          <button
            @click="saveConfig"
            :disabled="isSaving || !hasChanges"
            class="btn btn-primary btn-sm"
          >
            {{ isSaving ? 'Saving...' : 'Save Configuration' }}
          </button>
        </div>
      </div>
    </div>

  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import NumberInput from '@/components/ui/NumberInput.vue'
import { apiRequest } from '@/config/api'

const props = defineProps({
  serverId: {
    type: String,
    required: true
  }
})

const route = useRoute()
const agentId = computed(() => props.serverId || route.params.serverId)

const isLoading = ref(false)
const isSaving = ref(false)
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

const calculatedSubnets = computed(() => {
  try {
    const baseParts = config.overlay_veth_base_subnet.split('/')
    if (baseParts.length !== 2) return tr('Invalid subnet')
    const basePrefixLength = parseInt(baseParts[1])
    const vethPrefixLength = config.overlay_veth_prefix_length || 30
    if (vethPrefixLength <= basePrefixLength) return tr('Invalid configuration')
    // The allocator uses the first /16 of a wider base (first two octets).
    const usedPrefixLength = Math.max(basePrefixLength, 16)
    const numSubnets = Math.pow(2, vethPrefixLength - usedPrefixLength)
    return tr('{0} subnets{1}', [numSubnets.toLocaleString(), (basePrefixLength < 16 ? tr(' (first /16 of the base is used)') : '')])
  } catch {
    return tr('Invalid subnet')
  }
})

const exampleVethIPs = computed(() => {
  try {
    const baseParts = config.overlay_veth_base_subnet.split('/')[0].split('.')
    if (baseParts.length !== 4) return tr('Invalid')
    return `${baseParts[0]}.${baseParts[1]}.1.1 / ${baseParts[0]}.${baseParts[1]}.1.2`
  } catch {
    return tr('Invalid')
  }
})

async function loadConfig() {
  if (!agentId.value) return

  isLoading.value = true
  clearMessage()

  try {
    const response = await apiRequest(`/api/v1/agent/${agentId.value}/overlay-config`, {
      method: 'GET'
    })
    if (response.overlay_config) {
      Object.assign(config, response.overlay_config)
      originalConfig.value = { ...response.overlay_config }
    }
  } catch (err) {
    console.error('Failed to load overlay config:', err)
    showMessage(tr('Failed to load configuration'), 'error')
  } finally {
    isLoading.value = false
  }
}

async function saveConfig() {
  if (!agentId.value) return

  isSaving.value = true
  clearMessage()

  try {
    await apiRequest(`/api/v1/agent/${agentId.value}/overlay-config`, {
      method: 'PUT',
      data: {
        overlay_veth_base_subnet: config.overlay_veth_base_subnet,
        overlay_veth_prefix_length: config.overlay_veth_prefix_length
      }
    })
    originalConfig.value = { ...config }
    showMessage(tr('Configuration saved. It applies to exits created from now on; existing exits keep their subnets.'), 'success')
  } catch (err) {
    console.error('Failed to save overlay config:', err)
    showMessage(err.message || tr('Failed to save configuration'), 'error')
  } finally {
    isSaving.value = false
  }
}

function resetConfig() {
  config.overlay_veth_base_subnet = '10.200.0.0/16'
  config.overlay_veth_prefix_length = 30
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

onMounted(async () => {
  await loadConfig()
})
</script>
