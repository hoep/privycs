<template>
  <div class="space-y-6">
    <!-- Header with Create Button -->
    <div class="if-tools">
      <div class="if-search" style="flex:1;max-width:none">
        <h3 class="text-base font-semibold" style="color:var(--fg);margin:0">Site-to-Site Links</h3>
        <p class="text-sm" style="color:var(--fg-3);margin:2px 0 0">WireGuard tunnels between agents for inter-site routing</p>
      </div>
      <button @click="showWizard = true" class="btn btn-primary btn-sm">
        <PlusIcon class="h-4 w-4" />
        New Link
      </button>
    </div>

    <!-- Empty State -->
    <div v-if="!loading && links.length === 0" class="panel">
      <div class="empty">
        <div class="ic"><LinkIcon /></div>
        <h3>No site-to-site links</h3>
        <p>Connect two agents with an encrypted tunnel in seconds.</p>
        <button @click="showWizard = true" class="btn btn-primary btn-sm">
          <PlusIcon class="h-4 w-4" />
          Create First Link
        </button>
      </div>
    </div>

    <!-- Links Cards -->
    <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <div v-for="link in links" :key="link.id" class="panel" style="margin:0">
        <!-- Link Header -->
        <div class="ph">
          <span class="hl"><span class="gi"><LinkIcon /></span> {{ link.link_name }}</span>
          <div class="flex items-center" style="gap:8px">
            <span :class="[
              'pill',
              link.status === 'connected' ? 'on' :
              link.status === 'deploying' ? 'warn' :
              link.status === 'error' ? 'err' : 'off'
            ]">
              <span class="pdot"></span>
              <span>{{ link.status }}</span>
            </span>
            <AppTooltip text="Edit link">
              <button @click="openEdit(link)" class="btn btn-ghost btn-sm" style="padding:6px">
                <PencilIcon class="h-4 w-4" />
              </button>
            </AppTooltip>
            <AppTooltip text="Delete link">
              <button @click="confirmDelete(link)" class="btn btn-ghost btn-sm" style="padding:6px;color:var(--danger-fg)">
                <TrashIcon class="h-4 w-4" />
              </button>
            </AppTooltip>
          </div>
        </div>

        <div class="pb">
          <!-- Visual Diagram -->
          <div class="flex items-center justify-between">
            <div class="text-center flex-1">
              <ServerIcon class="h-6 w-6 mx-auto mb-1" style="color:var(--fg-3)" />
              <p class="text-xs font-semibold" style="color:var(--fg)">{{ link.site_a_hostname }}</p>
              <p class="ip" style="font-size:11px">{{ link.site_a_subnet }}</p>
              <span v-if="(link.server_side ?? 'a') === 'a'" class="rb server" style="margin-top:2px">Server</span>
              <span v-else class="rb clients" style="margin-top:2px">Client</span>
            </div>
            <div class="px-3">
              <ArrowsRightLeftIcon class="h-5 w-5" style="color:var(--teal)" />
            </div>
            <div class="text-center flex-1">
              <ServerIcon class="h-6 w-6 mx-auto mb-1" style="color:var(--fg-3)" />
              <p class="text-xs font-semibold" style="color:var(--fg)">{{ link.site_b_hostname }}</p>
              <p class="ip" style="font-size:11px">{{ link.site_b_subnet }}</p>
              <span v-if="(link.server_side ?? 'a') === 'b'" class="rb server" style="margin-top:2px">Server</span>
              <span v-else class="rb clients" style="margin-top:2px">Client</span>
            </div>
          </div>

          <!-- Error -->
          <div v-if="link.error_message" class="mt-3 p-2 rounded text-xs"
            style="background:rgba(238,66,61,.1);color:var(--danger-fg)">
            {{ link.error_message }}
          </div>
        </div>
      </div>
    </div>

    <!-- Create Wizard Modal -->
    <SiteToSiteLinkWizard
      :is-open="showWizard"
      @close="showWizard = false"
      @created="onCreated"
    />

    <!-- Edit Modal -->
    <div v-if="showEditModal" class="fixed inset-0 z-50 overflow-y-auto">
      <div class="flex min-h-screen items-center justify-center p-4">
        <div class="fixed inset-0 bg-overlay" @click="closeEdit"></div>
        <div class="relative panel shadow-xl w-full max-w-4xl" style="margin:0">
          <!-- Modal Header -->
          <div class="ph">
            <span class="hl"><span class="gi"><PencilIcon /></span> Edit Link</span>
            <button @click="closeEdit" class="btn btn-ghost btn-sm" style="padding:6px">
              <XMarkIcon class="h-5 w-5" />
            </button>
          </div>

          <!-- Modal Body -->
          <div class="pb space-y-5">
            <p class="hint" style="margin-top:0">Update tunnel addresses, LAN routes and tunnel role</p>
            <!-- Link Name -->
            <div class="field">
              <label>Link Name</label>
              <input v-model="editForm.link_name" type="text" placeholder="e.g. HQ-to-Branch" />
            </div>

            <!-- Read-only Agent IDs -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div class="field">
                <label>Site A Agent (read-only)</label>
                <div class="ip select-all" style="background:var(--surface-2);border:1px solid var(--line-2);border-radius:10px;padding:11px 13px">
                  {{ editTarget?.site_a_agent_id }}
                </div>
              </div>
              <div class="field">
                <label>Site B Agent (read-only)</label>
                <div class="ip select-all" style="background:var(--surface-2);border:1px solid var(--line-2);border-radius:10px;padding:11px 13px">
                  {{ editTarget?.site_b_agent_id }}
                </div>
              </div>
            </div>

            <!-- Server/Client Selector -->
            <div class="field">
              <label>Tunnel Role</label>
              <p class="hint" style="margin-top:0;margin-bottom:10px">
                The server side listens; the client side dials out.
              </p>
              <div class="grid grid-cols-2 gap-3">
                <button
                  type="button"
                  @click="editForm.server_side = 'a'"
                  class="flex flex-col items-start p-3 text-left"
                  :style="editForm.server_side === 'a'
                    ? 'border:2px solid var(--teal);background:rgba(0,205,171,.08);border-radius:12px;cursor:pointer'
                    : 'border:2px solid var(--line-2);background:var(--surface-2);border-radius:12px;cursor:pointer'"
                >
                  <div class="flex items-center space-x-2 mb-1">
                    <ArrowDownTrayIcon class="h-4 w-4" :style="{ color: editForm.server_side === 'a' ? 'var(--teal)' : 'var(--fg-3)' }" />
                    <span class="text-sm font-semibold" :style="{ color: editForm.server_side === 'a' ? 'var(--teal)' : 'var(--fg)' }">
                      Site A — Server
                    </span>
                  </div>
                  <p class="text-xs" style="color:var(--fg-3)">{{ editTarget?.site_a_hostname || 'Site A' }} listens</p>
                </button>

                <button
                  type="button"
                  @click="editForm.server_side = 'b'"
                  class="flex flex-col items-start p-3 text-left"
                  :style="editForm.server_side === 'b'
                    ? 'border:2px solid var(--teal);background:rgba(0,205,171,.08);border-radius:12px;cursor:pointer'
                    : 'border:2px solid var(--line-2);background:var(--surface-2);border-radius:12px;cursor:pointer'"
                >
                  <div class="flex items-center space-x-2 mb-1">
                    <ArrowDownTrayIcon class="h-4 w-4" :style="{ color: editForm.server_side === 'b' ? 'var(--teal)' : 'var(--fg-3)' }" />
                    <span class="text-sm font-semibold" :style="{ color: editForm.server_side === 'b' ? 'var(--teal)' : 'var(--fg)' }">
                      Site B — Server
                    </span>
                  </div>
                  <p class="text-xs" style="color:var(--fg-3)">{{ editTarget?.site_b_hostname || 'Site B' }} listens</p>
                </button>
              </div>
            </div>

            <!-- Network Config per Site -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <!-- Site A -->
              <div class="space-y-3" style="background:var(--surface-2);border:1px solid var(--line-2);border-radius:12px;padding:16px">
                <div class="flex items-center space-x-2">
                  <h4 class="text-sm font-semibold" style="color:var(--fg)">
                    {{ editTarget?.site_a_hostname || 'Site A' }}
                  </h4>
                  <span v-if="editForm.server_side === 'a'" class="rb server">Server</span>
                  <span v-else class="rb clients">Client</span>
                </div>
                <div class="field">
                  <label>Tunnel Address (CIDR)</label>
                  <input v-model="editForm.site_a.tunnel_address" type="text" placeholder="10.100.50.254/24" />
                  <p class="hint">
                    This gateway's IP within the shared tunnel network. Both sides must share the same prefix.
                  </p>
                </div>
                <NetworkSelector
                  v-model:serverNetworks="editForm.site_a.lan_networks_str"
                  v-model:peerNetworks="editSiteADummy"
                  :hidePeerSection="true"
                  serverLabel="Networks behind this site"
                  serverHelpText="LAN networks reachable through this site that remote agents should route here."
                />
              </div>

              <!-- Site B -->
              <div class="space-y-3" style="background:var(--surface-2);border:1px solid var(--line-2);border-radius:12px;padding:16px">
                <div class="flex items-center space-x-2">
                  <h4 class="text-sm font-semibold" style="color:var(--fg)">
                    {{ editTarget?.site_b_hostname || 'Site B' }}
                  </h4>
                  <span v-if="editForm.server_side === 'b'" class="rb server">Server</span>
                  <span v-else class="rb clients">Client</span>
                </div>
                <div class="field">
                  <label>Tunnel Address (CIDR)</label>
                  <input v-model="editForm.site_b.tunnel_address" type="text" placeholder="10.100.50.253/24" />
                  <p class="hint">
                    Must be in the same network as Site A's tunnel address.
                  </p>
                </div>
                <NetworkSelector
                  v-model:serverNetworks="editForm.site_b.lan_networks_str"
                  v-model:peerNetworks="editSiteBDummy"
                  :hidePeerSection="true"
                  serverLabel="Networks behind this site"
                  serverHelpText="LAN networks reachable through this site that remote agents should route here."
                />
              </div>
            </div>

            <!-- Tunnel address validation error -->
            <div v-if="editTunnelAddressError" class="p-3 rounded-lg"
              style="background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.3)">
              <p class="text-sm" style="color:var(--danger-fg)">{{ editTunnelAddressError }}</p>
            </div>

            <!-- Advanced Options -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div class="field">
                <label>Persistent Keepalive (seconds)</label>
                <NumberInput v-model="editForm.persistent_keepalive" :min="0" :max="65535" input-class="w-full" />
              </div>
              <div class="field">
                <label>MTU</label>
                <NumberInput v-model="editForm.mtu" :min="576" :max="9000" input-class="w-full" />
              </div>
            </div>

            <!-- Save Error -->
            <div v-if="editError" class="p-3 rounded-lg"
              style="background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.3)">
              <p class="text-sm" style="color:var(--danger-fg)">{{ editError }}</p>
            </div>
          </div>

          <!-- Modal Footer -->
          <div class="flex items-center justify-end space-x-3" style="padding:14px 18px;border-top:1px solid var(--line)">
            <button @click="closeEdit" class="btn btn-ghost btn-sm">
              Cancel
            </button>
            <button @click="saveEdit" :disabled="editSaving || !editFormValid" class="btn btn-primary btn-sm">
              <ArrowPathIcon v-if="editSaving" class="h-4 w-4 animate-spin" />
              {{ editSaving ? 'Saving...' : 'Save Changes' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <ConfirmationModal
      :is-open="deleteConfirmOpen"
      title="Delete site-to-site link"
      :message="`Delete link &quot;${deleteTarget?.link_name || ''}&quot;? This removes interfaces on both agents.`"
      confirm-text="Delete"
      variant="danger"
      @confirm="executeDelete"
      @cancel="deleteConfirmOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import {
  PlusIcon,
  LinkIcon,
  ServerIcon,
  ArrowsRightLeftIcon,
  TrashIcon,
  PencilIcon,
  XMarkIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon
} from '@heroicons/vue/24/outline'
import SiteToSiteLinkWizard from '@/components/connectivity/SiteToSiteLinkWizard.vue'
import NetworkSelector from '@/components/peers/NetworkSelector.vue'
import { listLinks, deleteLink, updateLink, type SiteToSiteLink } from '@/services/siteToSiteApi'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import NumberInput from '@/components/ui/NumberInput.vue'
import { useToast } from '@/composables/useToast'

const emit = defineEmits(['count-updated'])

const { success: toastSuccess, error: toastError } = useToast()

const links = ref<SiteToSiteLink[]>([])
const loading = ref(true)
const showWizard = ref(false)

const fetchLinks = async () => {
  loading.value = true
  try {
    links.value = await listLinks()
    emit('count-updated', links.value.length)
  } catch (err) {
    console.error('Failed to load S2S links:', err)
  } finally {
    loading.value = false
  }
}

const onCreated = () => {
  setTimeout(fetchLinks, 1000)
}

// ── Delete ────────────────────────────────────────────────────────────────────

const deleteConfirmOpen = ref(false)
const deleteTarget = ref<SiteToSiteLink | null>(null)

const confirmDelete = (link: SiteToSiteLink) => {
  deleteTarget.value = link
  deleteConfirmOpen.value = true
}

const executeDelete = async () => {
  deleteConfirmOpen.value = false
  const t = deleteTarget.value
  if (!t) return
  try {
    await deleteLink(t.id)
    await fetchLinks()
  } catch (err: any) {
    console.error('Failed to delete link:', err)
  } finally {
    deleteTarget.value = null
  }
}

// ── Edit ──────────────────────────────────────────────────────────────────────

const showEditModal = ref(false)
const editTarget = ref<SiteToSiteLink | null>(null)
const editSaving = ref(false)
const editError = ref('')

// Throwaway dummy refs — NetworkSelector requires a peerNetworks binding but
// the peer-half is unused in the S2S edit context.
const editSiteADummy = ref('')
const editSiteBDummy = ref('')

// Parse a comma-separated CIDR string into a clean string array.
const parseCIDRList = (raw: string): string[] =>
  (raw || '').split(',').map(s => s.trim()).filter(s => s.length > 0)

// Lightweight CIDR parser shared by validation.
interface ParsedCIDR {
  networkAddr: string
  prefix: number
  hostIp: string
}

const parseCIDR = (cidr: string): ParsedCIDR | null => {
  const match = cidr.trim().match(/^(\d{1,3}(?:\.\d{1,3}){3})\/(\d{1,2})$/)
  if (!match) return null
  const parts = match[1].split('.').map(Number)
  const prefix = parseInt(match[2], 10)
  if (parts.some(p => p > 255) || prefix > 32) return null

  const ipInt = (parts[0] << 24) | (parts[1] << 16) | (parts[2] << 8) | parts[3]
  const mask = prefix === 0 ? 0 : (~0 << (32 - prefix)) >>> 0
  const networkInt = (ipInt & mask) >>> 0
  const networkAddr = [
    (networkInt >>> 24) & 0xff,
    (networkInt >>> 16) & 0xff,
    (networkInt >>> 8) & 0xff,
    networkInt & 0xff
  ].join('.')
  return { networkAddr, prefix, hostIp: match[1] }
}

interface EditForm {
  link_name: string
  server_side: 'a' | 'b'
  site_a: { tunnel_address: string; lan_networks_str: string }
  site_b: { tunnel_address: string; lan_networks_str: string }
  persistent_keepalive: number | null
  mtu: number | null
}

const editForm = ref<EditForm>({
  link_name: '',
  server_side: 'a',
  site_a: { tunnel_address: '', lan_networks_str: '' },
  site_b: { tunnel_address: '', lan_networks_str: '' },
  persistent_keepalive: null,
  mtu: null
})

// Same CIDR cross-check as in the wizard.
const editTunnelAddressError = computed((): string => {
  const a = editForm.value.site_a.tunnel_address.trim()
  const b = editForm.value.site_b.tunnel_address.trim()
  if (!a || !b) return ''
  const pa = parseCIDR(a)
  const pb = parseCIDR(b)
  if (!pa) return 'Site A tunnel address is not a valid CIDR (e.g. 10.100.50.254/24).'
  if (!pb) return 'Site B tunnel address is not a valid CIDR (e.g. 10.100.50.253/24).'
  if (pa.prefix !== pb.prefix) return `Prefix lengths differ (/${pa.prefix} vs /${pb.prefix}). Both sides must use the same tunnel network.`
  if (pa.networkAddr !== pb.networkAddr) return `Network addresses differ (${pa.networkAddr}/${pa.prefix} vs ${pb.networkAddr}/${pb.prefix}). Both tunnel addresses must be in the same network.`
  if (pa.hostIp === pb.hostIp) return 'Both sites have the same host IP. Each gateway needs a distinct IP within the tunnel network.'
  return ''
})

const editFormValid = computed(() =>
  editForm.value.link_name.trim() !== '' &&
  editForm.value.site_a.tunnel_address.trim() !== '' &&
  editForm.value.site_b.tunnel_address.trim() !== '' &&
  editTunnelAddressError.value === ''
)

const openEdit = (link: SiteToSiteLink) => {
  editTarget.value = link
  editError.value = ''
  editSiteADummy.value = ''
  editSiteBDummy.value = ''
  const lanA = Array.isArray(link.site_a_lan_networks) ? link.site_a_lan_networks.join(', ') : ''
  const lanB = Array.isArray(link.site_b_lan_networks) ? link.site_b_lan_networks.join(', ') : ''
  editForm.value = {
    link_name: link.link_name,
    // backend stores the tunnel address in site_a_subnet / site_b_subnet
    server_side: link.server_side ?? 'a',
    site_a: {
      tunnel_address: link.site_a_subnet,
      lan_networks_str: lanA
    },
    site_b: {
      tunnel_address: link.site_b_subnet,
      lan_networks_str: lanB
    },
    persistent_keepalive: link.persistent_keepalive ?? 25,
    mtu: link.mtu ?? 1420
  }
  showEditModal.value = true
}

const closeEdit = () => {
  if (editSaving.value) return
  showEditModal.value = false
  editTarget.value = null
  editError.value = ''
}

const saveEdit = async () => {
  if (!editTarget.value || !editFormValid.value) return
  editSaving.value = true
  editError.value = ''
  try {
    await updateLink(editTarget.value.id, {
      link_name: editForm.value.link_name.trim(),
      server_side: editForm.value.server_side,
      site_a: {
        tunnel_address: editForm.value.site_a.tunnel_address.trim(),
        lan_networks: parseCIDRList(editForm.value.site_a.lan_networks_str)
      },
      site_b: {
        tunnel_address: editForm.value.site_b.tunnel_address.trim(),
        lan_networks: parseCIDRList(editForm.value.site_b.lan_networks_str)
      },
      ...(editForm.value.persistent_keepalive !== null && { persistent_keepalive: editForm.value.persistent_keepalive }),
      ...(editForm.value.mtu !== null && { mtu: editForm.value.mtu })
    })
    toastSuccess('Link updated successfully')
    showEditModal.value = false
    editTarget.value = null
    await fetchLinks()
  } catch (err: any) {
    const msg = err?.message || 'Failed to save changes'
    editError.value = msg
    toastError(msg)
  } finally {
    editSaving.value = false
  }
}

// ── Lifecycle ─────────────────────────────────────────────────────────────────

watch(() => links.value.length, (count) => {
  emit('count-updated', count)
})

onMounted(fetchLinks)

defineExpose({ refresh: fetchLinks })
</script>
