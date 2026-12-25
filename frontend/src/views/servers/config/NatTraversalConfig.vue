<template>
  <div>
    <!-- Header -->
    <div class="sec-head">
      <h2>NAT Traversal</h2>
      <p>
        Configure TCP tunnel servers for clients behind strict firewalls that block all UDP traffic.
        Each WireGuard interface can have its own TCP tunnel.
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-2 border-primary-500 border-t-transparent"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="loadError" class="bg-error-50 dark:bg-error-900/20 border border-error-200 dark:border-error-800 rounded-lg p-4">
      <p class="text-sm text-error-700 dark:text-error-300">{{ loadError }}</p>
      <button @click="loadData" class="mt-2 text-sm font-medium text-primary-600 hover:text-[var(--teal)]">Retry</button>
    </div>

    <!-- Content -->
    <template v-else>
      <!-- NAT Traversal panel -->
      <div class="pnl">
        <div class="pnl-h">
          <span class="pi">
            <SignalIcon />
          </span>
          <div class="pt">
            <b>NAT Traversal</b>
            <span>Each WireGuard interface can have its own TCP tunnel</span>
          </div>
          <div class="ph-act">
            <span v-if="activeTunnelCount > 0" class="dx-live">
              <span class="pdot"></span> {{ activeTunnelCount }} Active
            </span>

            <!-- Add Tunnel (opens modal) -->
            <button
              :disabled="availableInterfaces.length === 0"
              class="btn btn-primary btn-sm disabled:opacity-50 disabled:cursor-not-allowed"
              @click="showAddModal = true"
            >
              <PlusIcon class="h-4 w-4 mr-1.5" />
              Add Tunnel
            </button>
          </div>
        </div>

        <div class="pnl-b">
          <!-- TCP Tunnel Servers row -->
          <div class="setrow" style="padding-top: 0;">
            <div class="si">
              <b>TCP Tunnel Servers</b>
              <span>UDP-over-TCP bridge per WireGuard interface</span>
            </div>

            <!-- Add Tunnel (opens modal) -->
            <button
              :disabled="availableInterfaces.length === 0"
              class="btn btn-primary btn-sm disabled:opacity-50 disabled:cursor-not-allowed"
              @click="showAddModal = true"
            >
              <PlusIcon class="h-4 w-4 mr-1.5" />
              Add Tunnel
            </button>
          </div>

          <!-- Empty State -->
          <div v-if="tunnels.length === 0" class="px-6 py-10 text-center" style="margin-top: 14px;">
            <SignalIcon class="mx-auto h-10 w-10 text-text-tertiary" />
            <p class="mt-3 text-sm text-text-secondary">No TCP tunnels configured</p>
            <p class="mt-1 text-xs text-text-tertiary">Add a tunnel for a WireGuard interface to enable UDP-over-TCP fallback</p>
          </div>

          <!-- Tunnel Rows (one card per WireGuard interface tunnel) -->
          <div
            v-for="tunnel in tunnels"
            :key="tunnel.id"
            class="nat-tunnel"
          >
            <!-- Enable/Disable Toggle -->
            <AppSwitch
              :model-value="tunnel.enabled"
              size="md"
              @update:model-value="toggleTunnel(tunnel, $event)"
            />

            <!-- Interface Info -->
            <div class="nat-tunnel-info">
              <div class="nat-tunnel-name">
                {{ tunnel.interface_name }}
                <span :class="tunnel.enabled ? 'nat-state-active' : 'nat-state-off'">
                  {{ tunnel.enabled ? 'Active' : 'Disabled' }}
                </span>
              </div>
              <div class="nat-tunnel-udp">UDP :{{ tunnel.wg_port }}</div>
            </div>

            <!-- TCP Port (editable) -->
            <div class="nat-tunnel-port">
              <label class="nat-tunnel-port-label">TCP Port</label>
              <input
                class="inp mono"
                style="width: 90px;"
                inputmode="numeric"
                :value="editPorts[tunnel.id] ?? tunnel.tcp_port"
                @input="editPorts[tunnel.id] = Number($event.target.value)"
                @change="savePort(tunnel)"
              />

              <!-- Delete Button -->
              <AppTooltip text="Remove tunnel">
                <button
                  type="button"
                  class="p-1.5 text-text-tertiary hover:text-error-500 rounded-md hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                  @click="removeTunnel(tunnel)"
                >
                  <TrashIcon class="h-4 w-4" />
                </button>
              </AppTooltip>
            </div>
          </div>

          <!-- How it works -->
          <div v-if="tunnels.length > 0" class="nat-howto">
            <h5 class="nat-howto-h">How it works</h5>
            <div class="nat-howto-row">
              <span class="nat-chip">Client</span>
              <span>TCP connect</span>
              <ArrowRightIcon class="w-3 h-3 text-text-tertiary" />
              <span class="nat-chip">TCP Tunnel</span>
              <span>unwrap frames</span>
              <ArrowRightIcon class="w-3 h-3 text-text-tertiary" />
              <span class="nat-chip">WireGuard</span>
              <span>UDP localhost</span>
            </div>
          </div>

          <!-- Fallback Chain Info -->
          <div class="calc">
            <div class="ch">NAT Traversal Fallback Chain</div>
            <div style="font-size: 12.5px; color: var(--fg-3); margin-bottom: 6px;">
              privycs-connect tries each method in order. TCP Tunnel is the last resort when all UDP traffic is blocked.
            </div>
            <div class="chain">
              <span class="step done">1. Direct UDP</span>
              <span class="arr">&rarr;</span>
              <span class="step done">2. STUN</span>
              <span class="arr">&rarr;</span>
              <span class="step active">3. TURN Relay</span>
              <span class="arr">&rarr;</span>
              <span class="step" :class="activeTunnelCount > 0 ? 'done' : ''">4. TCP Tunnel</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Add Tunnel modal (teleported, centered — never clipped) -->
      <Teleport to="body">
        <div v-if="showAddModal" class="nat-ov" @click.self="showAddModal = false">
          <div class="cfg-scope nat-modal">
            <div class="nat-modal-h">
              <div>
                <span class="nat-mk">[ NAT TRAVERSAL ]</span>
                <b>Add TCP Tunnel</b>
              </div>
              <button class="nat-modal-x" @click="showAddModal = false" aria-label="Close">
                <XMarkIcon class="h-4 w-4" />
              </button>
            </div>
            <div class="nat-modal-b">
              <p class="fh" style="margin:0 0 14px">Pick a WireGuard interface and the TCP port its UDP-over-TCP bridge should listen on.</p>
              <div v-if="sortedAvailableInterfaces.length === 0" class="empty2" style="padding:28px 16px">
                <p style="margin:0">All interfaces already have TCP tunnels.</p>
              </div>
              <div v-else class="nat-picklist">
                <div v-for="iface in sortedAvailableInterfaces" :key="iface.id" class="nat-pick">
                  <div class="nat-pick-info">
                    <b>{{ iface.interface_name }}</b>
                    <span>UDP :{{ iface.listen_port || 51820 }}</span>
                  </div>
                  <div class="nat-pick-act">
                    <label class="nat-pick-lbl">TCP</label>
                    <input
                      class="inp mono"
                      style="width:108px"
                      inputmode="numeric"
                      :value="newTunnelPorts[iface.id]"
                      @input="newTunnelPorts[iface.id] = Number($event.target.value)"
                    />
                    <button class="btn btn-primary btn-sm" @click="addTunnel(iface)">Add</button>
                  </div>
                </div>
              </div>
            </div>
            <div class="nat-modal-f">
              <button class="btn btn-ghost btn-sm" @click="showAddModal = false">Close</button>
            </div>
          </div>
        </div>
      </Teleport>
    </template>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, reactive, computed, onMounted } from 'vue'
import { SignalIcon, ArrowRightIcon, PlusIcon, TrashIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { useToast } from '@/composables/useToast'
import { getTCPTunnels, createTCPTunnel, updateTCPTunnel, deleteTCPTunnel } from '@/services/natTraversalApi'
import { getInterfaces } from '@/services/interfacesApi'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'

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

// Add-Tunnel modal (centered dialog — robust, never clipped by a card/container)
const showAddModal = ref(false)

const activeTunnelCount = computed(() => tunnels.value.filter(t => t.enabled).length)

// Interfaces that don't already have a TCP tunnel
const availableInterfaces = computed(() => {
  const tunnelInterfaceIds = new Set(tunnels.value.map(t => t.interface_id))
  return interfaces.value.filter(i => !tunnelInterfaceIds.has(i.id))
})

// Alphabetically sorted copy for the interface picker dropdown
const sortedAvailableInterfaces = computed(() =>
  [...availableInterfaces.value].sort((a, b) =>
    String(a.interface_name ?? '').localeCompare(String(b.interface_name ?? ''), undefined, { sensitivity: 'base', numeric: true })
  )
)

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
    loadError.value = err.message || tr('Failed to load NAT traversal configuration')
  } finally {
    isLoading.value = false
  }
}

async function addTunnel(iface) {
  const port = newTunnelPorts[iface.id]
  if (port < 1 || port > 65535) {
    showToast(tr('TCP port must be between 1 and 65535'), 'error')
    return
  }
  try {
    const tunnel = await createTCPTunnel(props.serverId, {
      interface_id: iface.id,
      tcp_port: port
    })
    tunnels.value.push(tunnel)
    nextAutoPort.value = computeNextAutoPort()
    showToast(tr('TCP tunnel created for {0} on port {1}', [iface.interface_name, tunnel.tcp_port]), 'success')
    // Close the modal once every interface has a tunnel; otherwise keep it open to add more.
    if (availableInterfaces.value.length === 0) showAddModal.value = false
  } catch (err) {
    showToast(err.message || tr('Failed to create TCP tunnel'), 'error')
  }
}

async function toggleTunnel(tunnel, enabled) {
  try {
    await updateTCPTunnel(tunnel.id, { enabled })
    tunnel.enabled = enabled
  } catch (err) {
    showToast(err.message || tr('Failed to update tunnel'), 'error')
  }
}

async function savePort(tunnel) {
  const newPort = editPorts[tunnel.id]
  if (newPort === undefined || newPort === tunnel.tcp_port) {
    delete editPorts[tunnel.id]
    return
  }
  if (newPort < 1 || newPort > 65535 || isNaN(newPort)) {
    showToast(tr('TCP port must be between 1 and 65535'), 'error')
    delete editPorts[tunnel.id]
    return
  }
  try {
    await updateTCPTunnel(tunnel.id, { tcp_port: newPort })
    tunnel.tcp_port = newPort
    delete editPorts[tunnel.id]
    showToast(tr('TCP port updated to {0} for {1}', [newPort, tunnel.interface_name]), 'success')
  } catch (err) {
    showToast(err.message || tr('Failed to update TCP port'), 'error')
    delete editPorts[tunnel.id]
  }
}

async function removeTunnel(tunnel) {
  try {
    await deleteTCPTunnel(tunnel.id)
    tunnels.value = tunnels.value.filter(t => t.id !== tunnel.id)
    nextAutoPort.value = computeNextAutoPort()
    showToast(tr('TCP tunnel for {0} removed', [tunnel.interface_name]), 'success')
  } catch (err) {
    showToast(err.message || tr('Failed to delete tunnel'), 'error')
  }
}
</script>

<style scoped>
/* Per-interface tunnel card — mirrors the design reference flex card */
.nat-tunnel {
  display: flex;
  align-items: center;
  gap: 14px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--surface-2);
  padding: 14px 18px;
  margin-top: 14px;
}

.nat-tunnel-info {
  min-width: 0;
}

.nat-tunnel-name {
  font-size: 14px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 8px;
}

.nat-state-active {
  color: var(--ok-fg);
  font-family: var(--mono);
  font-size: 11px;
}

.nat-state-off {
  color: var(--fg-4);
  font-family: var(--mono);
  font-size: 11px;
}

.nat-tunnel-udp {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-4);
  margin-top: 2px;
}

.nat-tunnel-port {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 11px;
}

.nat-tunnel-port-label {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-4);
}

/* How it works strip */
.nat-howto {
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--surface-2);
  padding: 14px 16px;
  margin-top: 18px;
}

.nat-howto-h {
  font-size: 12px;
  font-weight: 600;
  color: var(--fg);
  margin: 0 0 8px;
}

.nat-howto-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 12px;
  color: var(--fg-3);
}

.nat-chip {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-2);
  background: var(--surface-3);
  border-radius: 6px;
  padding: 3px 7px;
}

/* Add-Tunnel modal */
.nat-ov {
  position: fixed;
  inset: 0;
  z-index: 9999;
  background: rgba(0, 0, 0, .55);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}
.nat-modal {
  width: 100%;
  max-width: 520px;
  max-height: 85vh;
  display: flex;
  flex-direction: column;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  box-shadow: 0 24px 60px -20px rgba(0, 0, 0, .55);
}
.nat-modal-h {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 18px 20px;
  border-bottom: 1px solid var(--line);
}
.nat-mk {
  display: block;
  font-family: var(--mono);
  font-size: 10px;
  letter-spacing: .16em;
  text-transform: uppercase;
  color: var(--teal);
  margin-bottom: 5px;
}
.nat-modal-h b {
  font-size: 16px;
  font-weight: 700;
}
.nat-modal-x {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: transparent;
  color: var(--fg-3);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
}
.nat-modal-x:hover {
  border-color: var(--line-teal);
  color: var(--teal);
}
.nat-modal-b {
  padding: 18px 20px;
  overflow-y: auto;
}
.nat-picklist {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.nat-pick {
  display: flex;
  align-items: center;
  gap: 14px;
  border: 1px solid var(--line);
  border-radius: 11px;
  background: var(--surface-2);
  padding: 12px 14px;
}
.nat-pick-info {
  min-width: 0;
  flex: 1;
}
.nat-pick-info b {
  font-size: 14px;
  font-weight: 600;
  display: block;
}
.nat-pick-info span {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-4);
}
.nat-pick-act {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: none;
}
.nat-pick-lbl {
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-4);
}
.nat-modal-f {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 14px 20px;
  border-top: 1px solid var(--line);
}
</style>
