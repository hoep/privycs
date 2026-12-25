<template>
  <div>
    <!-- ============================================================ -->
    <!-- Header                                                       -->
    <!-- ============================================================ -->
    <div class="sec-head">
      <h2>IP Rules (Policy Routing)</h2>
      <p>Per-agent ip rule entries control which routing table the kernel consults for a packet.</p>
    </div>

    <!-- ============================================================ -->
    <!-- Rules panel                                                  -->
    <!-- ============================================================ -->
    <div class="pnl">
      <div class="pnl-h">
        <span class="pi">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 3l8 4v5c0 4.5-3 7.5-8 9-5-1.5-8-4.5-8-9V7z"/></svg>
        </span>
        <div class="pt">
          <b>IP Rules (Policy Routing)</b>
          <span>Source-based routing, fwmark diversion, or blackhole specific traffic</span>
        </div>
        <div class="ph-act">
          <button
            type="button"
            @click="refreshRules()"
            :disabled="loading"
            class="btn btn-ghost btn-sm"
            style="opacity:1"
            :style="loading ? 'opacity:.5' : ''"
          >
            <ArrowPathIcon :class="['h-4 w-4', loading && 'animate-spin']" />
            Refresh
          </button>
          <AppTooltip text="Push all enabled rules to the agent now">
            <button
              type="button"
              @click="triggerSync"
              :disabled="syncing"
              class="btn btn-ghost btn-sm"
              :style="syncing ? 'opacity:.5' : ''"
            >
              <CloudArrowUpIcon :class="['h-4 w-4', syncing && 'animate-pulse']" />
              Sync Now
            </button>
          </AppTooltip>
          <button
            type="button"
            @click="openCreateModal"
            class="btn btn-primary btn-sm"
          >
            <PlusIcon class="h-4 w-4" />
            Add Rule
          </button>
        </div>
      </div>
      <div class="pnl-b">
        <div
          style="font-size:12.5px;color:var(--fg-3);margin-bottom:18px;line-height:1.5"
        >
          Privycs claims priority range
          <code style="font-family:var(--mono);color:var(--teal)">1..32765</code>.
          Slots 0, 32766, 32767 are kernel-managed and never touched.
        </div>

        <div
          v-if="lastSync && !lastSync.success"
          style="font-size:12.5px;color:var(--danger-fg);margin-bottom:18px;line-height:1.5"
        >
          The site could not apply the rules: {{ lastSync.error || 'no reason given' }}
        </div>

        <!-- Loading -->
        <div v-if="loading && rules.length === 0" style="text-align:center;padding:40px 20px">
          <div class="animate-spin" style="display:inline-block;width:32px;height:32px;border:2px solid var(--teal);border-top-color:transparent;border-radius:50%"></div>
          <p style="margin-top:12px;font-size:13px;color:var(--fg-3)">Loading IP rules...</p>
        </div>

        <!-- Empty state -->
        <div v-else-if="rules.length === 0" class="empty2">
          <div class="ei">
            <ShieldCheckIcon style="width:26px;height:26px" />
          </div>
          <h3>No IP rules configured</h3>
          <p>
            The kernel will use only its default routing tables. Add a rule when you
            need source-based routing, fwmark diversion, or selective traffic blackholing.
          </p>
          <button
            type="button"
            @click="openCreateModal"
            class="btn btn-primary btn-sm"
          >
            <PlusIcon class="h-4 w-4" />
            Add Your First Rule
          </button>
        </div>

        <!-- Rules table -->
        <div v-else class="overflow-x-auto"><table class="tbl">
          <thead>
            <tr>
              <th>Priority</th>
              <th>Name</th>
              <th>Selectors</th>
              <th>Action</th>
              <th style="text-align:center">Enabled</th>
              <th style="text-align:right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="rule in sortedRules"
              :key="rule.id"
              :style="!rule.enabled ? 'opacity:.55' : ''"
            >
              <td class="ip" style="white-space:nowrap">{{ rule.priority }}</td>
              <td>
                <div style="font-weight:600;color:var(--fg)">{{ rule.rule_name }}</div>
                <div v-if="rule.description" style="font-size:11.5px;color:var(--fg-4);margin-top:2px">{{ rule.description }}</div>
              </td>
              <td>
                <div style="display:flex;flex-wrap:wrap;gap:6px">
                  <span v-if="rule.from_cidr" class="pill off">
                    <span style="color:var(--fg-4)">from</span> {{ rule.from_cidr }}
                  </span>
                  <span v-if="rule.to_cidr" class="pill off">
                    <span style="color:var(--fg-4)">to</span> {{ rule.to_cidr }}
                  </span>
                  <span v-if="rule.fwmark !== undefined && rule.fwmark !== null" class="pill off">
                    <span style="color:var(--fg-4)">fwmark</span> {{ formatFwmark(rule.fwmark, rule.fwmask) }}
                  </span>
                </div>
              </td>
              <td>
                <span class="pill" :class="actionPillClass(rule.action)">
                  {{ rule.action }}
                  <template v-if="rule.action === 'lookup' && rule.table_id !== undefined && rule.table_id !== null">
                    &nbsp;{{ rule.table_id }}
                  </template>
                </span>
              </td>
              <td style="text-align:center">
                <AppSwitch
                  :model-value="rule.enabled"
                  size="md"
                  @update:model-value="toggleEnabled(rule)"
                />
              </td>
              <td style="text-align:right;white-space:nowrap">
                <AppTooltip text="Edit">
                  <button
                    type="button"
                    @click="openEditModal(rule)"
                    class="btn btn-ghost btn-sm"
                    style="padding:6px"
                  >
                    <PencilIcon class="h-4 w-4" />
                  </button>
                </AppTooltip>
                <AppTooltip text="Delete">
                  <button
                    type="button"
                    @click="confirmDelete(rule)"
                    class="btn btn-ghost btn-sm"
                    style="padding:6px;color:var(--danger-fg)"
                  >
                    <TrashIcon class="h-4 w-4" />
                  </button>
                </AppTooltip>
              </td>
            </tr>
          </tbody>
        </table></div>
      </div>
    </div>

    <!-- ============================================================ -->
    <!-- Create / edit modal                                          -->
    <!-- ============================================================ -->
    <TransitionRoot as="template" :show="modalOpen">
      <Dialog as="div" class="relative z-50" @close="modalOpen = false">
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
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi">
                    <ArrowsRightLeftIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> ROUTING · IP RULE <span class="br">]</span></span>
                    <DialogTitle as="h3">{{ editingRule ? 'Edit IP Rule' : 'Add IP Rule' }}</DialogTitle>
                    <p class="sub">Source-based routing, fwmark diversion, or blackholing of specific traffic.</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="modalOpen = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <form @submit.prevent="submitForm">
                  <div class="dlg-body">
                    <!-- Name -->
                    <div>
                      <label class="flabel">Name <span class="req">*</span></label>
                      <input
                        v-model="form.rule_name"
                        type="text"
                        required
                        maxlength="100"
                        placeholder="e.g. route-marketing-to-secondary-isp"
                        class="inp"
                      />
                    </div>

                    <!-- Description -->
                    <div style="margin-top:18px">
                      <label class="flabel">Description <span class="opt">(optional)</span></label>
                      <textarea
                        v-model="form.description"
                        rows="2"
                        placeholder="Why does this rule exist? (helps your future self)"
                        class="inp"
                        style="resize:vertical"
                      ></textarea>
                    </div>

                    <!-- Selectors -->
                    <div
                      style="margin-top:18px;border:1px solid var(--line);background:var(--surface-2);border-radius:11px;padding:14px"
                    >
                      <div class="flabel" style="margin-bottom:11px">
                        Selectors <span class="opt">— at least one required</span>
                      </div>
                      <div class="f2">
                        <div>
                          <label class="flabel">From CIDR <span class="opt">(optional)</span></label>
                          <input
                            v-model="form.from_cidr"
                            type="text"
                            placeholder="10.0.0.0/24"
                            class="inp mono"
                          />
                        </div>
                        <div>
                          <label class="flabel">To CIDR <span class="opt">(optional)</span></label>
                          <input
                            v-model="form.to_cidr"
                            type="text"
                            placeholder="192.168.5.0/24"
                            class="inp mono"
                          />
                        </div>
                        <div>
                          <label class="flabel">fwmark <span class="opt">(decimal or 0x-hex)</span></label>
                          <input
                            v-model="form.fwmark"
                            type="text"
                            placeholder="0x1 or 1"
                            class="inp mono"
                          />
                        </div>
                        <div>
                          <label class="flabel">fwmask <span class="opt">(optional)</span></label>
                          <input
                            v-model="form.fwmask"
                            type="text"
                            placeholder="0xffffffff"
                            class="inp mono"
                          />
                        </div>
                      </div>
                    </div>

                    <!-- Priority + action -->
                    <div class="f2" style="margin-top:18px">
                      <div>
                        <label class="flabel">
                          Priority <span class="req">*</span>
                          <span class="opt">(1–32765, lower = higher precedence)</span>
                        </label>
                        <NumberInput
                          v-model="form.priority"
                          :min="1"
                          :max="32765"
                          input-class="font-mono"
                        />
                      </div>
                      <div>
                        <label class="flabel">Action <span class="req">*</span></label>
                        <AppListbox
                          v-model="form.action"
                          :options="actionListboxOptions"
                          placeholder="Select action"
                        />
                      </div>
                    </div>

                    <!-- Table ID (lookup only) -->
                    <div v-if="form.action === 'lookup'" style="margin-top:18px">
                      <label class="flabel">
                        Routing Table ID <span class="req">*</span>
                        <span class="opt">(0–252)</span>
                      </label>
                      <NumberInput
                        v-model="form.table_id"
                        :min="0"
                        :max="252"
                        input-class="font-mono"
                      />
                    </div>

                    <!-- Enabled -->
                    <div style="margin-top:18px">
                      <AppSwitch
                        v-model="form.enabled"
                        size="md"
                        label="Enabled"
                        description="Disabled rules stay in the database but are not pushed to the kernel."
                      />
                    </div>

                    <!-- Error banner -->
                    <p
                      v-if="formError"
                      class="fhint fhint-err"
                      style="margin-top:14px;font-size:13px"
                    >
                      {{ formError }}
                    </p>
                  </div>

                  <!-- ================= FOOTER ================= -->
                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button
                        type="button"
                        @click="modalOpen = false"
                        class="btn btn-ghost"
                      >
                        Cancel
                      </button>
                      <button
                        type="submit"
                        :disabled="submitting"
                        class="btn btn-primary"
                        :class="submitting ? 'btn-disabled' : ''"
                      >
                        {{ submitting ? 'Saving…' : (editingRule ? 'Save Changes' : 'Create Rule') }}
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

    <!-- ============================================================ -->
    <!-- Delete confirm                                               -->
    <!-- ============================================================ -->
    <TransitionRoot as="template" :show="deleteOpen">
      <Dialog as="div" class="relative z-50" @close="deleteOpen = false">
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
              <DialogPanel class="dlg dlg--sm">
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi">
                    <TrashIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> ROUTING · IP RULE <span class="br">]</span></span>
                    <DialogTitle as="h3">Delete IP rule?</DialogTitle>
                    <p class="sub">This cannot be undone.</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="deleteOpen = false">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <p class="fhint" style="margin-top:0;font-size:13px;color:var(--fg-2)">
                    Rule <span class="mono" style="font-weight:600;color:var(--fg)">{{ deleteTarget?.rule_name }}</span>
                    (priority <span class="mono" style="color:var(--fg-2)">{{ deleteTarget?.priority }}</span>) will be removed
                    from the database and the agent's kernel.
                  </p>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button type="button" @click="deleteOpen = false" class="btn btn-ghost">Cancel</button>
                    <button type="button" @click="executeDelete" class="btn btn-danger">Delete</button>
                  </div>
                </div>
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
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import {
  Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot,
} from '@headlessui/vue'
import {
  PlusIcon, PencilIcon, TrashIcon,
  ArrowPathIcon, CloudArrowUpIcon, ShieldCheckIcon,
  ArrowsRightLeftIcon, XMarkIcon,
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import NumberInput from '@/components/ui/NumberInput.vue'

const props = defineProps<{
  serverId: string
}>()

// ----------------------------------------------------------------------
// Types
// ----------------------------------------------------------------------
interface IPRule {
  id: string
  agent_id: string
  rule_name: string
  description?: string
  from_cidr?: string
  to_cidr?: string
  fwmark?: number
  fwmask?: number
  priority: number
  action: 'lookup' | 'blackhole' | 'unreachable' | 'prohibit'
  table_id?: number
  enabled: boolean
  created_at: string
  updated_at: string
}

interface RuleForm {
  rule_name: string
  description: string
  from_cidr: string
  to_cidr: string
  fwmark: string  // string so the form can hold "0x1"
  fwmask: string
  priority: number
  action: IPRule['action']
  table_id: number | null
  enabled: boolean
}

const actionOptions: IPRule['action'][] = ['lookup', 'blackhole', 'unreachable', 'prohibit']

// AppListbox expects {value,label} objects.
const actionListboxOptions = actionOptions.map(a => ({ value: a, label: a }))

// ----------------------------------------------------------------------
// State
// ----------------------------------------------------------------------
const rules = ref<IPRule[]>([])
const lastSync = ref<{ success: boolean; error?: string } | null>(null)
const loading = ref(false)
const syncing = ref(false)
const submitting = ref(false)
const modalOpen = ref(false)
const deleteOpen = ref(false)
const deleteTarget = ref<IPRule | null>(null)
const editingRule = ref<IPRule | null>(null)
const formError = ref<string>('')
const { showToast } = useToast()

const form = ref<RuleForm>(emptyForm())

function emptyForm(): RuleForm {
  return {
    rule_name: '',
    description: '',
    from_cidr: '',
    to_cidr: '',
    fwmark: '',
    fwmask: '',
    priority: 1000,
    action: 'lookup',
    table_id: 100,
    enabled: true,
  }
}

const sortedRules = computed(() =>
  [...rules.value].sort((a, b) => a.priority - b.priority),
)

// When action flips away from `lookup`, clear table_id so the backend
// validation doesn't complain.
watch(() => form.value.action, (a) => {
  if (a !== 'lookup') {
    form.value.table_id = null
  } else if (form.value.table_id === null) {
    form.value.table_id = 100
  }
})

// ----------------------------------------------------------------------
// API helpers
// ----------------------------------------------------------------------
const apiBase = computed(() => `/api/v1/routing/agents/${encodeURIComponent(props.serverId)}/rules`)

async function refreshRules(quiet = false) {
  if (!quiet) loading.value = true
  try {
    const res: any = await apiRequest(apiBase.value, { method: 'GET' })
    rules.value = (res?.data ?? []) as IPRule[]
    lastSync.value = res?.sync ?? null
  } catch (e: any) {
    if (!quiet) showToast(tr('Failed to load IP rules: {0}', [e?.message ?? e]), 'error')
  } finally {
    loading.value = false
  }
}

// The site answers after the change was saved, so look again shortly after.
let recheckTimer: ReturnType<typeof setTimeout> | undefined
function recheckSoon() {
  clearTimeout(recheckTimer)
  recheckTimer = setTimeout(() => refreshRules(true), 2500)
}
onUnmounted(() => clearTimeout(recheckTimer))

async function triggerSync() {
  syncing.value = true
  try {
    await apiRequest(`${apiBase.value}/sync`, { method: 'POST' })
    showToast(tr('IP rules sync triggered'), 'success')
    recheckSoon()
  } catch (e: any) {
    showToast(tr('Sync failed: {0}', [e?.message ?? e]), 'error')
  } finally {
    syncing.value = false
  }
}

async function toggleEnabled(rule: IPRule) {
  const verb = rule.enabled ? 'disable' : 'enable'
  try {
    await apiRequest(`${apiBase.value}/${rule.id}/${verb}`, { method: 'POST' })
    rule.enabled = !rule.enabled
    showToast(rule.enabled ? tr('Rule enabled') : tr('Rule disabled'), 'success')
    recheckSoon()
  } catch (e: any) {
    showToast(tr('Toggle failed: {0}', [e?.message ?? e]), 'error')
  }
}

function openCreateModal() {
  editingRule.value = null
  form.value = emptyForm()
  formError.value = ''
  modalOpen.value = true
}

function openEditModal(rule: IPRule) {
  editingRule.value = rule
  form.value = {
    rule_name: rule.rule_name,
    description: rule.description ?? '',
    from_cidr: rule.from_cidr ?? '',
    to_cidr: rule.to_cidr ?? '',
    fwmark: rule.fwmark !== undefined && rule.fwmark !== null ? String(rule.fwmark) : '',
    fwmask: rule.fwmask !== undefined && rule.fwmask !== null ? String(rule.fwmask) : '',
    priority: rule.priority,
    action: rule.action,
    table_id: rule.table_id ?? null,
    enabled: rule.enabled,
  }
  formError.value = ''
  modalOpen.value = true
}

function confirmDelete(rule: IPRule) {
  deleteTarget.value = rule
  deleteOpen.value = true
}

async function executeDelete() {
  const target = deleteTarget.value
  if (!target) return
  try {
    await apiRequest(`${apiBase.value}/${target.id}`, { method: 'DELETE' })
    rules.value = rules.value.filter(r => r.id !== target.id)
    showToast(tr('Rule "{0}" deleted', [target.rule_name]), 'success')
    recheckSoon()
  } catch (e: any) {
    showToast(tr('Delete failed: {0}', [e?.message ?? e]), 'error')
  } finally {
    deleteOpen.value = false
    deleteTarget.value = null
  }
}

// parseFwmark accepts decimal or 0x-prefixed hex; empty -> null.
function parseFwmark(input: string): number | null {
  const s = input.trim()
  if (!s) return null
  const v = s.toLowerCase().startsWith('0x')
    ? parseInt(s.slice(2), 16)
    : parseInt(s, 10)
  if (Number.isNaN(v) || v < 0 || v > 0xFFFFFFFF) return NaN as unknown as number
  return v
}

async function submitForm() {
  formError.value = ''

  // Build the wire payload from the form, applying parse + validate locally
  // so the user gets feedback before the round-trip.
  const fwmarkParsed = parseFwmark(form.value.fwmark)
  if (Number.isNaN(fwmarkParsed as number)) {
    formError.value = tr('fwmark must be a number 0–4294967295 (decimal or 0x-hex)')
    return
  }
  const fwmaskParsed = parseFwmark(form.value.fwmask)
  if (Number.isNaN(fwmaskParsed as number)) {
    formError.value = tr('fwmask must be a number 0–4294967295 (decimal or 0x-hex)')
    return
  }
  if (fwmaskParsed !== null && fwmarkParsed === null) {
    formError.value = tr('fwmask requires fwmark')
    return
  }
  if (!form.value.from_cidr && !form.value.to_cidr && fwmarkParsed === null) {
    formError.value = tr('At least one selector (from, to, or fwmark) is required')
    return
  }
  if (form.value.action === 'lookup' && (form.value.table_id === null || form.value.table_id === undefined)) {
    formError.value = tr('action=lookup requires a routing table ID')
    return
  }

  const payload: any = {
    rule_name: form.value.rule_name.trim(),
    description: form.value.description.trim() || undefined,
    from_cidr: form.value.from_cidr.trim() || undefined,
    to_cidr: form.value.to_cidr.trim() || undefined,
    fwmark: fwmarkParsed,
    fwmask: fwmaskParsed,
    priority: form.value.priority,
    action: form.value.action,
    table_id: form.value.action === 'lookup' ? form.value.table_id : null,
    enabled: form.value.enabled,
  }

  submitting.value = true
  try {
    if (editingRule.value) {
      const res: any = await apiRequest(`${apiBase.value}/${editingRule.value.id}`, {
        method: 'PUT',
        body: JSON.stringify(payload),
      })
      // Replace in-place
      const idx = rules.value.findIndex(r => r.id === editingRule.value!.id)
      if (idx >= 0 && res?.data) rules.value[idx] = res.data
      showToast(tr('Rule updated'), 'success')
    } else {
      const res: any = await apiRequest(apiBase.value, {
        method: 'POST',
        body: JSON.stringify(payload),
      })
      if (res?.data) rules.value.push(res.data)
      showToast(tr('Rule created'), 'success')
    }
    modalOpen.value = false
    recheckSoon()
  } catch (e: any) {
    formError.value = e?.message ?? String(e)
  } finally {
    submitting.value = false
  }
}

// ----------------------------------------------------------------------
// View helpers
// ----------------------------------------------------------------------
function formatFwmark(mark: number | null | undefined, mask: number | null | undefined): string {
  if (mark === null || mark === undefined) return ''
  const m = '0x' + mark.toString(16)
  if (mask === null || mask === undefined) return m
  return `${m}/0x${mask.toString(16)}`
}

// actionPillClass maps a rule action to a console-kit `.pill` variant.
function actionPillClass(action: IPRule['action']): string {
  switch (action) {
    case 'lookup':      return 'on'
    case 'blackhole':   return 'off'
    case 'unreachable': return 'warn'
    case 'prohibit':    return 'err'
  }
}

// ----------------------------------------------------------------------
// Bootstrap
// ----------------------------------------------------------------------
onMounted(() => refreshRules())
</script>
