<template>
  <div>
    <!-- Published Services Section -->
    <div class="pnl" style="margin:0">
      <div class="pnl-h">
        <div class="pt">
          <b>Published Services</b>
          <span>Inbound port-forwards exposing internal services through this relay agent</span>
        </div>
        <div class="ph-act">
          <button
            @click="loadForwards()"
            :disabled="loading"
            class="btn btn-ghost btn-sm"
          >
            <ArrowPathIcon :class="['h-4 w-4', loading ? 'animate-spin' : '']" />
            Refresh
          </button>
          <button
            @click="openCreateModal"
            class="btn btn-primary btn-sm"
          >
            <PlusIcon class="h-4 w-4" />
            Publish Service
          </button>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="pnl-b">
        <div class="empty2">
          <div class="ei">
            <ArrowPathIcon class="animate-spin" style="width:26px;height:26px" />
          </div>
          <h3>Loading published services...</h3>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else-if="forwards.length === 0" class="pnl-b">
        <div class="empty2">
          <div class="ei">
            <GlobeAltIcon style="width:26px;height:26px" />
          </div>
          <h3>No published services</h3>
          <p>Publish an internal service to make it reachable from the internet through this relay.</p>
          <button @click="openCreateModal" class="btn btn-primary btn-sm">
            <PlusIcon class="h-4 w-4" />
            Publish First Service
          </button>
        </div>
      </div>

      <!-- Forwards Table -->
      <template v-else>
        <div class="overflow-x-auto"><table class="tbl">
          <thead>
            <tr>
              <th>Proto</th>
              <th>Listen Port</th>
              <th>Target</th>
              <th>Interface</th>
              <th>Preserve Source</th>
              <th>Enabled</th>
              <th>State</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="fwd in forwards"
              :key="fwd.id"
            >
              <td>
                <span class="pill on" style="text-transform:uppercase">{{ fwd.protocol }}</span>
              </td>
              <td class="ip">{{ fwd.listen_port }}<span style="color:var(--fg-4)"> / {{ getListenFamilyName(fwd.listen_family) }}</span></td>
              <td class="ip" style="color:var(--teal)">{{ fwd.dest_ip }}:{{ fwd.dest_port }}<span v-if="fwd.dest_ipv6" style="display:block;color:var(--fg-3)">{{ fwd.dest_ipv6 }}:{{ fwd.dest_port }}</span></td>
              <td class="ip">{{ fwd.wg_interface || 'N/A' }}</td>
              <td>
                <span :class="['pill', fwd.preserve_source ? 'on' : 'off']">
                  <span class="pdot"></span>
                  {{ fwd.preserve_source ? 'Yes' : 'No' }}
                </span>
              </td>
              <td>
                <AppSwitch
                  :model-value="!!fwd.enabled"
                  size="md"
                  :disabled="togglingId === fwd.id"
                  @update:model-value="(val) => toggleEnabled(fwd, val)"
                />
              </td>
              <td>
                <span :class="['pill', forwardState(fwd).kind]">
                  <span class="pdot"></span>
                  {{ forwardState(fwd).label }}
                </span>
                <div v-if="forwardState(fwd).reason" style="margin-top:4px;font-size:12px;color:var(--fg-3);max-width:320px;white-space:normal">
                  {{ forwardState(fwd).reason }}
                </div>
              </td>
              <td>
                <div class="rowact">
                  <button @click="openEditModal(fwd)" title="Edit published service">
                    <PencilSquareIcon style="width:15px;height:15px" />
                  </button>
                  <button @click="removeForward(fwd)" title="Remove published service">
                    <TrashIcon style="width:15px;height:15px;color:var(--danger-fg)" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table></div>
        <div class="tbl-tools">
          <span style="font-family:var(--mono);font-size:12px;color:var(--fg-4)">
            {{ forwards.length }} service(s)
          </span>
        </div>
      </template>
    </div>

    <!-- Create / Edit Modal -->
    <TransitionRoot as="template" :show="isModalOpen">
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
          <div class="fixed inset-0 bg-overlay transition-opacity" />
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
              <DialogPanel class="dlg dlg--md">
                <div class="dlg-head">
                  <span class="gi">
                    <GlobeAltIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> INGRESS · PORT-FORWARD <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ isEditing ? 'Edit Published Service' : 'Publish Service' }}</DialogTitle>
                    <p class="sub">Expose an internal service through {{ serverId }}</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <form @submit.prevent="handleSave">
                  <div class="dlg-body">
                    <div class="f2">
                      <!-- Protocol -->
                      <div>
                        <label class="flabel">Protocol <span class="req">*</span></label>
                        <AppListbox
                          v-model="form.protocol"
                          :options="protocolOptions"
                          placeholder="Select protocol..."
                        />
                      </div>

                      <!-- Listen family -->
                      <div>
                        <label class="flabel">Listen Family <span class="req">*</span></label>
                        <AppListbox
                          v-model="form.listen_family"
                          :options="listenFamilyOptions"
                          placeholder="Select family..."
                        />
                      </div>

                      <!-- Listen port -->
                      <div>
                        <label class="flabel">Listen Port <span class="req">*</span></label>
                        <NumberInput
                          v-model="form.listen_port"
                          :min="1"
                          :max="65535"
                          placeholder="e.g., 443"
                          inputClass="w-full"
                        />
                      </div>

                      <!-- WireGuard interface -->
                      <div>
                        <label class="flabel">Egress Interface <span class="req">*</span></label>
                        <input
                          v-model="form.wg_interface"
                          type="text"
                          placeholder="e.g., wg0"
                          class="inp mono"
                        />
                      </div>

                      <!-- Destination IP -->
                      <div>
                        <label class="flabel">Target IP <span class="req">*</span></label>
                        <input
                          v-model="form.dest_ip"
                          type="text"
                          placeholder="e.g., 10.8.0.5"
                          class="inp mono"
                        />
                      </div>

                      <!-- Optional IPv6 target (dual-stack) -->
                      <div>
                        <label class="flabel">IPv6 Target <span style="color:var(--fg-3);font-weight:400">(optional — dual-stack)</span></label>
                        <input
                          v-model="form.dest_ipv6"
                          type="text"
                          placeholder="e.g., fd00::5 — leave blank for IPv4-only"
                          class="inp mono"
                        />
                      </div>

                      <!-- Destination port -->
                      <div>
                        <label class="flabel">Target Port <span class="req">*</span></label>
                        <NumberInput
                          v-model="form.dest_port"
                          :min="1"
                          :max="65535"
                          placeholder="e.g., 8080"
                          inputClass="w-full"
                        />
                      </div>

                      <!-- Source CIDR allowlist -->
                      <div style="grid-column:1 / -1">
                        <label class="flabel">Source Allowlist (CIDR)</label>
                        <input
                          v-model="form.source_cidr"
                          type="text"
                          placeholder="Optional, e.g., 203.0.113.0/24, 2001:db8::/32"
                          class="inp mono"
                        />
                        <div class="fhint">Leave empty to allow any source. Separate several entries with commas.</div>
                      </div>

                      <!-- Description -->
                      <div style="grid-column:1 / -1">
                        <label class="flabel">Description</label>
                        <input
                          v-model="form.description"
                          type="text"
                          placeholder="Optional label for this service"
                          class="inp"
                        />
                      </div>
                    </div>

                    <!-- Advanced options -->
                    <div class="dlg-sec" style="border-top:1px solid var(--line);padding-top:20px;margin-top:20px">
                      <div class="sec-t">Options</div>
                      <div class="sec-d">Control how the return path is handled and whether the service is active.</div>

                      <!-- Preserve source -->
                      <div style="display:flex;align-items:center;justify-content:space-between;gap:12px;margin-top:14px">
                        <div>
                          <label class="flabel" style="margin-bottom:2px">Preserve Source IP</label>
                          <div class="fhint" style="margin-top:0">The target sees the visitor's real IP. At a connected site, Privycs sets up the way back; a server behind that site must use it as its gateway. Any other target must send its replies through this site.</div>
                        </div>
                        <AppSwitch v-model="form.preserve_source" size="md" />
                      </div>

                      <!-- Enabled -->
                      <div style="display:flex;align-items:center;justify-content:space-between;gap:12px;margin-top:14px">
                        <div>
                          <label class="flabel" style="margin-bottom:2px">Enabled</label>
                          <div class="fhint" style="margin-top:0">Push this forward to the agent immediately.</div>
                        </div>
                        <AppSwitch v-model="form.enabled" size="md" />
                      </div>
                    </div>
                  </div>

                  <!-- Form Actions -->
                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button type="button" class="btn btn-ghost" @click="closeModal">
                        Cancel
                      </button>
                      <button
                        type="submit"
                        :disabled="isSaving || !isFormValid"
                        :class="['btn', 'btn-primary', (isSaving || !isFormValid) ? 'btn-disabled' : '']"
                      >
                        <span v-if="isSaving">Saving...</span>
                        <span v-else>{{ isEditing ? 'Save Changes' : 'Publish Service' }}</span>
                      </button>
                    </div>
                  </div>
                </form>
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
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import {
  GlobeAltIcon,
  PlusIcon,
  ArrowPathIcon,
  TrashIcon,
  PencilSquareIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import {
  listPortForwards,
  createPortForward,
  updatePortForward,
  setPortForwardEnabled,
  deletePortForward,
  protocolOptions,
  listenFamilyOptions,
  getListenFamilyName
} from '@/services/portForwardApi'
import NumberInput from '@/components/ui/NumberInput.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import { apiErrorText } from '@/utils/apiErrorText'

const { showConfirm } = useDialog()
const { showToast } = useToast()

const props = defineProps<{
  serverId: string
}>()

interface PortForward {
  id: number
  protocol: string
  listen_port: number
  listen_family: string
  source_cidr?: string
  target_kind?: string
  target_ref?: string
  dest_ip: string
  dest_ipv6?: string
  dest_port: number
  wg_interface: string
  preserve_source: boolean
  enabled: boolean
  description?: string
  apply_state?: { success: boolean; error?: string; note?: string } | null
}

const forwards = ref<PortForward[]>([])
const loading = ref(false)
const isSaving = ref(false)
const isModalOpen = ref(false)
const isEditing = ref(false)
const editingId = ref<number | null>(null)
const togglingId = ref<number | null>(null)

const emptyForm = () => ({
  protocol: 'tcp',
  listen_port: null as number | null,
  listen_family: 'v4',
  source_cidr: '',
  dest_ip: '',
  dest_ipv6: '',
  dest_port: null as number | null,
  wg_interface: '',
  preserve_source: false,
  description: '',
  enabled: true
})

const form = ref(emptyForm())

const isFormValid = computed(() =>
  !!form.value.protocol &&
  !!form.value.listen_family &&
  !!form.value.listen_port &&
  !!form.value.dest_ip &&
  !!form.value.dest_port &&
  !!form.value.wg_interface
)

// What the site made of a service: enabled only says what was asked for.
function forwardState(fwd: PortForward) {
  if (!fwd.enabled) return { kind: 'off', label: tr('Off'), reason: '' }
  const state = fwd.apply_state
  if (!state) return { kind: 'off', label: tr('Waiting for the site'), reason: '' }
  if (!state.success) return { kind: 'err', label: tr('Not published'), reason: state.error || '' }
  if (state.note) return { kind: 'warn', label: tr('Check'), reason: state.note }
  return { kind: 'on', label: tr('Published'), reason: '' }
}

let recheckTimer: ReturnType<typeof setTimeout> | undefined
onUnmounted(() => clearTimeout(recheckTimer))

// Tells what a change means and looks at the answer of the site shortly after.
async function changed(resp: { site_offline?: boolean } | undefined, message: string) {
  if (resp?.site_offline) {
    showToast(tr('{0}. The site is offline, it takes effect when it reconnects.', [message]), 'warning')
  } else {
    showToast(message, 'success')
    clearTimeout(recheckTimer)
    recheckTimer = setTimeout(() => loadForwards(true), 3000)
  }
  await loadForwards(true)
}

async function loadForwards(quiet = false) {
  if (!quiet) loading.value = true
  try {
    const resp = await listPortForwards(props.serverId)
    // The gateway answers { success, data: [...], count }; a raw array is
    // accepted too.
    forwards.value = Array.isArray(resp) ? resp : (Array.isArray(resp?.data) ? resp.data : [])
  } catch (error) {
    console.error('Failed to load port-forwards:', error)
    if (quiet) return
    forwards.value = []
    showToast(tr('Failed to load published services: {0}', [apiErrorText(error)]), 'error')
  } finally {
    loading.value = false
  }
}

function openCreateModal() {
  isEditing.value = false
  editingId.value = null
  form.value = emptyForm()
  isModalOpen.value = true
}

function openEditModal(fwd: PortForward) {
  isEditing.value = true
  editingId.value = fwd.id
  form.value = {
    protocol: fwd.protocol,
    listen_port: fwd.listen_port,
    listen_family: fwd.listen_family,
    source_cidr: fwd.source_cidr ?? '',
    dest_ip: fwd.dest_ip,
    dest_ipv6: fwd.dest_ipv6 ?? '',
    dest_port: fwd.dest_port,
    wg_interface: fwd.wg_interface,
    preserve_source: !!fwd.preserve_source,
    description: fwd.description ?? '',
    enabled: !!fwd.enabled
  }
  isModalOpen.value = true
}

function closeModal() {
  isModalOpen.value = false
}

function buildPayload() {
  return {
    protocol: form.value.protocol,
    listen_port: form.value.listen_port,
    listen_family: form.value.listen_family,
    source_cidr: form.value.source_cidr || '',
    target_kind: 'ip',
    dest_ip: form.value.dest_ip,
    dest_ipv6: form.value.dest_ipv6 || null,
    dest_port: form.value.dest_port,
    wg_interface: form.value.wg_interface,
    preserve_source: form.value.preserve_source,
    description: form.value.description || '',
    enabled: form.value.enabled
  }
}

async function handleSave() {
  if (!isFormValid.value) return

  isSaving.value = true
  try {
    if (isEditing.value && editingId.value !== null) {
      const resp = await updatePortForward(props.serverId, editingId.value, buildPayload())
      closeModal()
      await changed(resp, tr('Published service updated'))
    } else {
      const resp = await createPortForward(props.serverId, buildPayload())
      closeModal()
      await changed(resp, tr('Service saved'))
    }
  } catch (error: any) {
    console.error('Failed to save port-forward:', error)
    showToast(tr('Failed to save published service: {0}', [apiErrorText(error)]), 'error')
  } finally {
    isSaving.value = false
  }
}

async function toggleEnabled(fwd: PortForward, val: boolean) {
  togglingId.value = fwd.id
  try {
    const resp = await setPortForwardEnabled(props.serverId, fwd.id, val)
    await changed(resp, val ? tr('Service enabled') : tr('Service disabled'))
  } catch (error: any) {
    console.error('Failed to toggle port-forward:', error)
    showToast(tr('Failed to update service: {0}', [apiErrorText(error)]), 'error')
    // Reload to resync the toggle with the true server state.
    await loadForwards()
  } finally {
    togglingId.value = null
  }
}

async function removeForward(fwd: PortForward) {
  const confirmed = await showConfirm({
    title: tr('Remove Published Service'),
    message: tr('Remove the {0} forward on port {1} to {2}:{3}? This tears down the ingress rules on the agent.', [fwd.protocol.toUpperCase(), fwd.listen_port, fwd.dest_ip, fwd.dest_port]),
    confirmText: tr('Remove'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    const resp = await deletePortForward(props.serverId, fwd.id)
    await changed(resp, tr('Published service removed'))
  } catch (error: any) {
    console.error('Failed to delete port-forward:', error)
    showToast(tr('Failed to remove service: {0}', [apiErrorText(error)]), 'error')
  }
}

onMounted(() => {
  loadForwards()
})
</script>
