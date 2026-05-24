<template>
  <div class="card p-6">
    <!-- Header -->
    <div class="mb-6">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-text">NAT Traversal</h2>
          <p class="mt-2 text-sm text-text-secondary">
            Configure TCP tunnel servers for clients behind strict firewalls that block all UDP traffic.
            Each WireGuard interface can have its own TCP tunnel.
          </p>
        </div>
        <div v-if="!isLoading" class="flex items-center space-x-2">
          <span
            class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
            :class="activeTunnelCount > 0
              ? 'bg-success-100 text-success-800 dark:bg-success-900/40 dark:text-success-300'
              : 'bg-surface-tertiary text-text-secondary'"
          >
            <span class="w-1.5 h-1.5 rounded-full mr-1.5" :class="activeTunnelCount > 0 ? 'bg-success-500' : 'bg-text-tertiary'"></span>
            {{ activeTunnelCount > 0 ? `${activeTunnelCount} Active` : 'No Tunnels' }}
          </span>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-2 border-primary-500 border-t-transparent"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="loadError" class="bg-error-50 dark:bg-error-900/20 border border-error-200 dark:border-error-800 rounded-lg p-4">
      <p class="text-sm text-error-700 dark:text-error-300">{{ loadError }}</p>
      <button @click="loadData" class="mt-2 text-sm font-medium text-primary-600 hover:text-primary-700">Retry</button>
    </div>

    <!-- Content -->
    <div v-else class="space-y-6">

      <!-- TCP Tunnels Card -->
      <div class="bg-surface border border-border rounded-xl">
        <div class="px-6 py-4 border-b border-border bg-surface-secondary/50 rounded-t-xl">
          <div class="flex items-center justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 bg-primary-600 rounded-lg">
                <SignalIcon class="h-5 w-5 text-white" />
              </div>
              <div>
                <h4 class="text-base font-semibold text-text">TCP Tunnel Servers</h4>
                <p class="text-xs text-text-secondary">UDP-over-TCP bridge per WireGuard interface</p>
              </div>
            </div>

            <!-- Add Tunnel Dropdown -->
            <Menu as="div" class="relative">
              <MenuButton
                :disabled="availableInterfaces.length === 0"
                class="inline-flex items-center px-3 py-2 text-sm font-medium text-white bg-primary-600 rounded-lg shadow-sm hover:bg-primary-700 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-surface disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
              >
                <PlusIcon class="h-4 w-4 mr-1.5" />
                Add Tunnel
              </MenuButton>

              <transition
                enter-active-class="transition duration-100 ease-out"
                enter-from-class="transform scale-95 opacity-0"
                enter-to-class="transform scale-100 opacity-100"
                leave-active-class="transition duration-75 ease-in"
                leave-from-class="transform scale-100 opacity-100"
                leave-to-class="transform scale-95 opacity-0"
              >
                <MenuItems class="absolute right-0 z-[9999] mt-2 w-80 origin-top-right rounded-lg bg-surface border border-border shadow-lg ring-1 ring-black/5 focus:outline-none">
                  <div class="px-3 py-2 border-b border-border">
                    <p class="text-xs font-medium text-text-secondary">Select WireGuard Interface</p>
                  </div>
                  <div class="py-1 max-h-60 overflow-y-auto">
                    <MenuItem
                      v-for="iface in availableInterfaces"
                      :key="iface.id"
                      v-slot="{ active, close }"
                    >
                      <div
                        :class="[
                          active ? 'bg-surface-secondary' : '',
                          'w-full px-3 py-2.5 text-sm'
                        ]"
                      >
                        <div class="flex items-center justify-between">
                          <div>
                            <span class="font-medium text-text">{{ iface.interface_name }}</span>
                            <span class="text-text-tertiary ml-2">UDP :{{ iface.listen_port || 51820 }}</span>
                          </div>
                          <div class="flex items-center gap-2">
                            <label class="text-[10px] text-text-tertiary">TCP:</label>
                            <input
                              type="number"
                              v-model.number="newTunnelPorts[iface.id]"
                              min="1"
                              max="65535"
                              class="w-20 px-2 py-1 text-xs font-mono bg-surface border border-border rounded text-text focus:ring-1 focus:ring-primary-500 focus:border-primary-500 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                              @click.stop
                              @keydown.stop
                            />
                            <button
                              @click.stop="addTunnel(iface, close)"
                              class="px-2 py-1 text-xs font-medium text-white bg-primary-600 rounded hover:bg-primary-700 transition-colors"
                            >
                              Add
                            </button>
                          </div>
                        </div>
                      </div>
                    </MenuItem>
                    <div v-if="availableInterfaces.length === 0" class="px-3 py-4 text-center text-xs text-text-tertiary">
                      All interfaces already have TCP tunnels
                    </div>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
          </div>
        </div>

        <!-- Tunnel List -->
        <div class="divide-y divide-border">
          <!-- Empty State -->
          <div v-if="tunnels.length === 0" class="px-6 py-10 text-center">
            <SignalIcon class="mx-auto h-10 w-10 text-text-tertiary" />
            <p class="mt-3 text-sm text-text-secondary">No TCP tunnels configured</p>
            <p class="mt-1 text-xs text-text-tertiary">Add a tunnel for a WireGuard interface to enable UDP-over-TCP fallback</p>
          </div>

          <!-- Tunnel Rows -->
          <div v-for="tunnel in tunnels" :key="tunnel.id" class="px-6 py-4">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-4 flex-1 min-w-0">
                <!-- Enable/Disable Toggle -->
                <Switch
                  :model-value="tunnel.enabled"
                  @update:model-value="toggleTunnel(tunnel, $event)"
                  :class="tunnel.enabled ? 'bg-primary-600' : 'bg-surface-tertiary'"
                  class="relative inline-flex h-5 w-9 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 dark:focus:ring-offset-surface"
                >
                  <span
                    :class="tunnel.enabled ? 'translate-x-4' : 'translate-x-0'"
                    class="pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                  />
                </Switch>

                <!-- Interface Info -->
                <div class="min-w-0 flex-1">
                  <div class="flex items-center space-x-2">
                    <span class="text-sm font-semibold text-text">{{ tunnel.interface_name }}</span>
                    <span
                      class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-medium"
                      :class="tunnel.enabled
                        ? 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-300'
                        : 'bg-surface-tertiary text-text-tertiary'"
                    >
                      {{ tunnel.enabled ? 'Active' : 'Disabled' }}
                    </span>
                  </div>
                  <div class="flex items-center gap-1.5 mt-0.5 text-xs text-text-secondary">
                    <span class="font-mono">UDP :{{ tunnel.wg_port }}</span>
                  </div>
                </div>
              </div>

              <!-- TCP Port (editable) -->
              <div class="flex items-center gap-3">
                <div class="flex items-center gap-2">
                  <label class="text-xs text-text-tertiary">TCP Port</label>
                  <input
                    type="number"
                    :value="editPorts[tunnel.id] ?? tunnel.tcp_port"
                    @input="editPorts[tunnel.id] = parseInt($event.target.value)"
                    @blur="savePort(tunnel)"
                    @keydown.enter="$event.target.blur()"
                    min="1"
                    max="65535"
                    class="w-24 px-2.5 py-1.5 text-sm font-mono bg-surface border border-border rounded-lg text-text text-center focus:ring-2 focus:ring-primary-500 focus:border-primary-500 transition-colors [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
                  />
                </div>

                <!-- Delete Button -->
                <AppTooltip text="Remove tunnel">
                <button
                  @click="removeTunnel(tunnel)"
                  class="p-1.5 text-text-tertiary hover:text-error-500 rounded-md hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                 
                >
                  <TrashIcon class="h-4 w-4" />
                </button>
                </AppTooltip>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- How it works -->
      <div v-if="tunnels.length > 0" class="bg-surface-secondary border border-border rounded-lg p-4">
        <h5 class="text-xs font-semibold text-text mb-2">How it works</h5>
        <div class="flex items-center gap-2 text-xs text-text-secondary flex-wrap">
          <span class="font-mono bg-surface-tertiary rounded px-1.5 py-0.5">Client</span>
          <span>TCP connect</span>
          <ArrowRightIcon class="w-3 h-3 text-text-tertiary" />
          <span class="font-mono bg-surface-tertiary rounded px-1.5 py-0.5">TCP Tunnel</span>
          <span>unwrap frames</span>
          <ArrowRightIcon class="w-3 h-3 text-text-tertiary" />
          <span class="font-mono bg-surface-tertiary rounded px-1.5 py-0.5">WireGuard</span>
          <span>UDP localhost</span>
        </div>
      </div>

      <!-- Fallback Chain Info -->
      <div class="bg-surface-secondary border border-border rounded-xl p-5">
        <h4 class="text-sm font-medium text-text mb-3">NAT Traversal Fallback Chain</h4>
        <p class="text-xs text-text-secondary mb-4">
          privycs-connect tries each method in order. TCP Tunnel is the last resort when all UDP traffic is blocked.
        </p>
        <div class="flex items-center gap-2 text-xs flex-wrap">
          <span class="inline-flex items-center px-2.5 py-1 rounded-md bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-300 font-medium">1. Direct UDP</span>
          <ArrowRightIcon class="w-3 h-3 text-text-tertiary" />
          <span class="inline-flex items-center px-2.5 py-1 rounded-md bg-info-100 dark:bg-info-900/30 text-info-700 dark:text-info-300 font-medium">2. STUN</span>
          <ArrowRightIcon class="w-3 h-3 text-text-tertiary" />
          <span class="inline-flex items-center px-2.5 py-1 rounded-md bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-300 font-medium">3. TURN Relay</span>
          <ArrowRightIcon class="w-3 h-3 text-text-tertiary" />
          <span
            class="inline-flex items-center px-2.5 py-1 rounded-md font-medium"
            :class="activeTunnelCount > 0
              ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300 ring-1 ring-primary-500/30'
              : 'bg-surface-tertiary text-text-tertiary line-through'"
          >
            4. TCP Tunnel
          </span>
        </div>
      </div>

    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { Switch } from '@headlessui/vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { SignalIcon, ArrowRightIcon, PlusIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { getTCPTunnels, createTCPTunnel, updateTCPTunnel, deleteTCPTunnel } from '@/services/natTraversalApi'
import { getInterfaces } from '@/services/interfacesApi'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  serverId: {
    type: String,
    required: true
  }
})

const { showToast } = useToast()

const isLoading = ref(true)
const loadError = ref(null)

const tunnels = ref([])
const interfaces = ref([])
const editPorts = reactive({})       // tunnel.id -> edited port value
const newTunnelPorts = reactive({})   // iface.id -> port for new tunnel
const nextAutoPort = ref(8443)

const activeTunnelCount = computed(() => tunnels.value.filter(t => t.enabled).length)

// Interfaces that don't already have a TCP tunnel
const availableInterfaces = computed(() => {
  const tunnelInterfaceIds = new Set(tunnels.value.map(t => t.interface_id))
  return interfaces.value.filter(i => !tunnelInterfaceIds.has(i.id))
})

onMounted(() => {
  loadData()
})

function computeNextAutoPort() {
  if (tunnels.value.length === 0) return 8443
  const maxPort = Math.max(...tunnels.value.map(t => t.tcp_port))
  return maxPort + 1
}

async function loadData() {
  isLoading.value = true
  loadError.value = null

  try {
    const [tunnelData, ifaceData] = await Promise.all([
      getTCPTunnels(props.serverId),
      getInterfaces({ agent_id: props.serverId })
    ])
    tunnels.value = Array.isArray(tunnelData) ? tunnelData : []
    // Filter to WireGuard interfaces only, exclude VPN provider interfaces
    const allIfaces = Array.isArray(ifaceData) ? ifaceData : (ifaceData?.interfaces || [])
    interfaces.value = allIfaces.filter(i =>
      (i.type === 'wireguard' || (i.interface_name && i.interface_name.startsWith('wg')))
      && i.interface_role !== 'overlay_providers'
    )
    // Pre-fill default ports for available interfaces
    nextAutoPort.value = computeNextAutoPort()
    interfaces.value.forEach((iface, idx) => {
      if (!(iface.id in newTunnelPorts)) {
        newTunnelPorts[iface.id] = nextAutoPort.value + idx
      }
    })
  } catch (err) {
    loadError.value = err.message || 'Failed to load NAT traversal configuration'
  } finally {
    isLoading.value = false
  }
}

async function addTunnel(iface, closeFn) {
  const port = newTunnelPorts[iface.id]
  if (port < 1 || port > 65535) {
    showToast('TCP port must be between 1 and 65535', 'error')
    return
  }
  try {
    const tunnel = await createTCPTunnel(props.serverId, {
      interface_id: iface.id,
      tcp_port: port
    })
    tunnels.value.push(tunnel)
    nextAutoPort.value = computeNextAutoPort()
    showToast(`TCP tunnel created for ${iface.interface_name} on port ${tunnel.tcp_port}`, 'success')
    if (closeFn) closeFn()
  } catch (err) {
    showToast(err.message || 'Failed to create TCP tunnel', 'error')
  }
}

async function toggleTunnel(tunnel, enabled) {
  try {
    await updateTCPTunnel(tunnel.id, { enabled })
    tunnel.enabled = enabled
  } catch (err) {
    showToast(err.message || 'Failed to update tunnel', 'error')
  }
}

async function savePort(tunnel) {
  const newPort = editPorts[tunnel.id]
  if (newPort === undefined || newPort === tunnel.tcp_port) {
    delete editPorts[tunnel.id]
    return
  }
  if (newPort < 1 || newPort > 65535 || isNaN(newPort)) {
    showToast('TCP port must be between 1 and 65535', 'error')
    delete editPorts[tunnel.id]
    return
  }
  try {
    await updateTCPTunnel(tunnel.id, { tcp_port: newPort })
    tunnel.tcp_port = newPort
    delete editPorts[tunnel.id]
    showToast(`TCP port updated to ${newPort} for ${tunnel.interface_name}`, 'success')
  } catch (err) {
    showToast(err.message || 'Failed to update TCP port', 'error')
    delete editPorts[tunnel.id]
  }
}

async function removeTunnel(tunnel) {
  try {
    await deleteTCPTunnel(tunnel.id)
    tunnels.value = tunnels.value.filter(t => t.id !== tunnel.id)
    nextAutoPort.value = computeNextAutoPort()
    showToast(`TCP tunnel for ${tunnel.interface_name} removed`, 'success')
  } catch (err) {
    showToast(err.message || 'Failed to delete tunnel', 'error')
  }
}
</script>
