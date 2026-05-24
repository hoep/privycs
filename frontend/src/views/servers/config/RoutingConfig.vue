<template>
  <div class="space-y-6">
    <!-- ============================================================ -->
    <!-- Header                                                       -->
    <!-- ============================================================ -->
    <div class="card p-6">
      <div class="flex items-start justify-between gap-4">
        <div>
          <h2 class="text-2xl font-bold text-text">IP Rules (Policy Routing)</h2>
          <p class="mt-2 text-sm text-text-secondary">
            Per-agent <code class="font-mono text-xs bg-surface-secondary px-1.5 py-0.5 rounded">ip rule</code>
            entries control which routing table the kernel consults for a packet.
            Use them for source-based routing, fwmark-based diversion, or to blackhole
            specific traffic without touching the main route table.
          </p>
          <p class="mt-2 text-xs text-text-tertiary">
            Privycs claims priority range <span class="font-mono">1..32765</span>.
            Slots <span class="font-mono">0</span>, <span class="font-mono">32766</span>,
            <span class="font-mono">32767</span> are kernel-managed and never touched.
          </p>
        </div>
        <div class="flex items-center gap-2 shrink-0">
          <button
            type="button"
            @click="refreshRules"
            :disabled="loading"
            class="inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface px-3 py-2 text-sm font-medium text-text hover:bg-surface-hover disabled:opacity-50"
          >
            <ArrowPathIcon :class="['h-4 w-4', loading && 'animate-spin']" />
            Refresh
          </button>
          <AppTooltip text="Push all enabled rules to the agent now">
          <button
            type="button"
            @click="triggerSync"
            :disabled="syncing"
            class="inline-flex items-center gap-1.5 rounded-lg border border-border bg-surface px-3 py-2 text-sm font-medium text-text hover:bg-surface-hover disabled:opacity-50"
           
          >
            <CloudArrowUpIcon :class="['h-4 w-4', syncing && 'animate-pulse']" />
            Sync Now
          </button>
          </AppTooltip>
          <button
            type="button"
            @click="openCreateModal"
            class="inline-flex items-center gap-1.5 rounded-lg bg-primary-600 px-3 py-2 text-sm font-medium text-white hover:bg-primary-700"
          >
            <PlusIcon class="h-4 w-4" />
            Add Rule
          </button>
        </div>
      </div>
    </div>

    <!-- ============================================================ -->
    <!-- Rules table / empty state                                    -->
    <!-- ============================================================ -->
    <div class="card overflow-hidden">
      <div v-if="loading && rules.length === 0" class="p-12 text-center">
        <div class="inline-block animate-spin rounded-full h-8 w-8 border-2 border-primary-500 border-t-transparent"></div>
        <p class="mt-3 text-sm text-text-secondary">Loading IP rules...</p>
      </div>

      <div v-else-if="rules.length === 0" class="p-12 text-center">
        <ShieldCheckIcon class="mx-auto h-12 w-12 text-text-tertiary" />
        <h3 class="mt-3 text-base font-medium text-text">No IP rules configured</h3>
        <p class="mt-1 text-sm text-text-secondary max-w-md mx-auto">
          The kernel will use only its default routing tables. Add a rule when you
          need source-based routing, fwmark diversion, or selective traffic blackholing.
        </p>
        <button
          type="button"
          @click="openCreateModal"
          class="mt-4 inline-flex items-center gap-1.5 rounded-lg bg-primary-600 px-3 py-2 text-sm font-medium text-white hover:bg-primary-700"
        >
          <PlusIcon class="h-4 w-4" />
          Add Your First Rule
        </button>
      </div>

      <table v-else class="min-w-full divide-y divide-border">
        <thead class="bg-surface-secondary">
          <tr>
            <th class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-text-secondary">Priority</th>
            <th class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-text-secondary">Name</th>
            <th class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-text-secondary">Selectors</th>
            <th class="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-text-secondary">Action</th>
            <th class="px-4 py-3 text-center text-xs font-semibold uppercase tracking-wide text-text-secondary">Enabled</th>
            <th class="px-4 py-3 text-right text-xs font-semibold uppercase tracking-wide text-text-secondary">Actions</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-border">
          <tr
            v-for="rule in sortedRules"
            :key="rule.id"
            :class="!rule.enabled && 'opacity-60'"
          >
            <td class="px-4 py-3 text-sm font-mono text-text whitespace-nowrap">{{ rule.priority }}</td>
            <td class="px-4 py-3 text-sm">
              <div class="font-medium text-text">{{ rule.rule_name }}</div>
              <div v-if="rule.description" class="text-xs text-text-tertiary mt-0.5">{{ rule.description }}</div>
            </td>
            <td class="px-4 py-3 text-sm">
              <div class="flex flex-wrap gap-1.5">
                <span v-if="rule.from_cidr" class="inline-flex items-center gap-1 rounded bg-surface-secondary px-2 py-0.5 text-xs font-mono text-text">
                  <span class="text-text-tertiary">from</span> {{ rule.from_cidr }}
                </span>
                <span v-if="rule.to_cidr" class="inline-flex items-center gap-1 rounded bg-surface-secondary px-2 py-0.5 text-xs font-mono text-text">
                  <span class="text-text-tertiary">to</span> {{ rule.to_cidr }}
                </span>
                <span v-if="rule.fwmark !== undefined && rule.fwmark !== null" class="inline-flex items-center gap-1 rounded bg-surface-secondary px-2 py-0.5 text-xs font-mono text-text">
                  <span class="text-text-tertiary">fwmark</span> {{ formatFwmark(rule.fwmark, rule.fwmask) }}
                </span>
              </div>
            </td>
            <td class="px-4 py-3 text-sm">
              <span :class="['inline-flex items-center rounded px-2 py-0.5 text-xs font-medium font-mono', actionBadgeClass(rule.action)]">
                {{ rule.action }}
                <template v-if="rule.action === 'lookup' && rule.table_id !== undefined && rule.table_id !== null">
                  &nbsp;{{ rule.table_id }}
                </template>
              </span>
            </td>
            <td class="px-4 py-3 text-center">
              <Switch
                :model-value="rule.enabled"
                @update:model-value="toggleEnabled(rule)"
                :class="[
                  rule.enabled ? 'bg-primary-600' : 'bg-surface-tertiary',
                  'relative inline-flex h-5 w-9 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500/40'
                ]"
              >
                <span
                  :class="[
                    rule.enabled ? 'translate-x-4' : 'translate-x-0',
                    'pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition'
                  ]"
                />
              </Switch>
            </td>
            <td class="px-4 py-3 text-right space-x-1">
              <AppTooltip text="Edit">
              <button
                type="button"
                @click="openEditModal(rule)"
                class="inline-flex items-center rounded p-1.5 text-text-secondary hover:bg-surface-hover hover:text-text"
               
              >
                <PencilIcon class="h-4 w-4" />
              </button>
              </AppTooltip>
              <AppTooltip text="Delete">
              <button
                type="button"
                @click="confirmDelete(rule)"
                class="inline-flex items-center rounded p-1.5 text-text-secondary hover:bg-surface-hover hover:text-error-600"
               
              >
                <TrashIcon class="h-4 w-4" />
              </button>
              </AppTooltip>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- ============================================================ -->
    <!-- Create / edit modal                                          -->
    <!-- ============================================================ -->
    <TransitionRoot as="template" :show="modalOpen">
      <Dialog as="div" class="relative z-30" @close="modalOpen = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-200"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-150"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black/40 backdrop-blur-sm" />
        </TransitionChild>

        <div class="fixed inset-0 z-30 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              as="template"
              enter="ease-out duration-200"
              enter-from="opacity-0 scale-95"
              enter-to="opacity-100 scale-100"
              leave="ease-in duration-150"
              leave-from="opacity-100 scale-100"
              leave-to="opacity-0 scale-95"
            >
              <DialogPanel class="w-full max-w-2xl rounded-xl bg-surface shadow-xl ring-1 ring-border">
                <form @submit.prevent="submitForm">
                  <div class="px-6 py-4 border-b border-border">
                    <DialogTitle class="text-lg font-semibold text-text">
                      {{ editingRule ? 'Edit IP Rule' : 'Add IP Rule' }}
                    </DialogTitle>
                  </div>

                  <div class="px-6 py-4 space-y-5">
                    <!-- Name + Description -->
                    <div>
                      <label class="block text-sm font-medium text-text-secondary mb-1.5">
                        Name <span class="text-error-500">*</span>
                      </label>
                      <input
                        v-model="form.rule_name"
                        type="text"
                        required
                        maxlength="100"
                        placeholder="e.g. route-marketing-to-secondary-isp"
                        class="w-full rounded-lg border border-border bg-surface px-3 py-2 text-sm text-text focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-500"
                      />
                    </div>

                    <div>
                      <label class="block text-sm font-medium text-text-secondary mb-1.5">
                        Description
                      </label>
                      <textarea
                        v-model="form.description"
                        rows="2"
                        placeholder="Why does this rule exist? (helps your future self)"
                        class="w-full rounded-lg border border-border bg-surface px-3 py-2 text-sm text-text focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-500"
                      ></textarea>
                    </div>

                    <!-- Selectors -->
                    <div class="rounded-lg border border-border bg-surface-secondary/40 p-4 space-y-3">
                      <div class="text-xs font-semibold uppercase tracking-wide text-text-secondary">
                        Selectors <span class="text-text-tertiary normal-case font-normal">— at least one required</span>
                      </div>
                      <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                        <div>
                          <label class="block text-xs text-text-secondary mb-1">From CIDR</label>
                          <input
                            v-model="form.from_cidr"
                            type="text"
                            placeholder="10.0.0.0/24"
                            class="w-full rounded-lg border border-border bg-surface px-3 py-2 text-sm text-text font-mono focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-500"
                          />
                        </div>
                        <div>
                          <label class="block text-xs text-text-secondary mb-1">To CIDR</label>
                          <input
                            v-model="form.to_cidr"
                            type="text"
                            placeholder="192.168.5.0/24"
                            class="w-full rounded-lg border border-border bg-surface px-3 py-2 text-sm text-text font-mono focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-500"
                          />
                        </div>
                        <div>
                          <label class="block text-xs text-text-secondary mb-1">fwmark (decimal or 0x-hex)</label>
                          <input
                            v-model="form.fwmark"
                            type="text"
                            placeholder="0x1 or 1"
                            class="w-full rounded-lg border border-border bg-surface px-3 py-2 text-sm text-text font-mono focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-500"
                          />
                        </div>
                        <div>
                          <label class="block text-xs text-text-secondary mb-1">fwmask (optional)</label>
                          <input
                            v-model="form.fwmask"
                            type="text"
                            placeholder="0xffffffff"
                            class="w-full rounded-lg border border-border bg-surface px-3 py-2 text-sm text-text font-mono focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-500"
                          />
                        </div>
                      </div>
                    </div>

                    <!-- Priority + action -->
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
                      <div>
                        <label class="block text-sm font-medium text-text-secondary mb-1.5">
                          Priority <span class="text-error-500">*</span>
                          <span class="text-xs text-text-tertiary font-normal ml-1">(1–32765, lower = higher precedence)</span>
                        </label>
                        <input
                          v-model.number="form.priority"
                          type="number"
                          min="1"
                          max="32765"
                          required
                          class="w-full rounded-lg border border-border bg-surface px-3 py-2 text-sm text-text font-mono focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-500"
                        />
                      </div>
                      <div>
                        <label class="block text-sm font-medium text-text-secondary mb-1.5">
                          Action <span class="text-error-500">*</span>
                        </label>
                        <Listbox v-model="form.action">
                          <div class="relative">
                            <ListboxButton class="w-full inline-flex justify-between items-center rounded-lg border border-border bg-surface px-3 py-2 text-sm text-text focus:outline-none focus:ring-2 focus:ring-primary-500/30">
                              <span class="font-mono">{{ form.action }}</span>
                              <ChevronUpDownIcon class="h-4 w-4 text-text-tertiary" />
                            </ListboxButton>
                            <transition leave-active-class="transition ease-in duration-100" leave-from-class="opacity-100" leave-to-class="opacity-0">
                              <ListboxOptions class="absolute z-10 mt-1 w-full overflow-auto rounded-lg bg-surface py-1 text-sm shadow-lg ring-1 ring-border">
                                <ListboxOption v-for="opt in actionOptions" :key="opt" v-slot="{ active, selected }" :value="opt" as="template">
                                  <li :class="[active ? 'bg-surface-hover' : '', 'cursor-pointer select-none px-3 py-1.5 font-mono text-text']">
                                    <span :class="selected && 'font-semibold'">{{ opt }}</span>
                                  </li>
                                </ListboxOption>
                              </ListboxOptions>
                            </transition>
                          </div>
                        </Listbox>
                      </div>
                    </div>

                    <!-- Table ID (lookup only) -->
                    <div v-if="form.action === 'lookup'">
                      <label class="block text-sm font-medium text-text-secondary mb-1.5">
                        Routing Table ID <span class="text-error-500">*</span>
                        <span class="text-xs text-text-tertiary font-normal ml-1">(0–252)</span>
                      </label>
                      <input
                        v-model.number="form.table_id"
                        type="number"
                        min="0"
                        max="252"
                        required
                        class="w-full rounded-lg border border-border bg-surface px-3 py-2 text-sm text-text font-mono focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:border-primary-500"
                      />
                    </div>

                    <!-- Enabled -->
                    <div class="flex items-center gap-3 pt-1">
                      <Switch
                        v-model="form.enabled"
                        :class="[
                          form.enabled ? 'bg-primary-600' : 'bg-surface-tertiary',
                          'relative inline-flex h-5 w-9 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors focus:outline-none focus:ring-2 focus:ring-primary-500/40'
                        ]"
                      >
                        <span
                          :class="[
                            form.enabled ? 'translate-x-4' : 'translate-x-0',
                            'pointer-events-none inline-block h-4 w-4 transform rounded-full bg-white shadow ring-0 transition'
                          ]"
                        />
                      </Switch>
                      <label class="text-sm text-text">
                        Enabled
                        <span class="block text-xs text-text-tertiary">Disabled rules stay in the database but are not pushed to the kernel.</span>
                      </label>
                    </div>

                    <!-- Error banner -->
                    <div v-if="formError" class="rounded-lg border border-error-500/40 bg-error-500/10 px-3 py-2 text-sm text-error-600 dark:text-error-400">
                      {{ formError }}
                    </div>
                  </div>

                  <div class="px-6 py-4 border-t border-border flex justify-end gap-2 bg-surface-secondary/40">
                    <button
                      type="button"
                      @click="modalOpen = false"
                      class="rounded-lg border border-border bg-surface px-3 py-2 text-sm font-medium text-text hover:bg-surface-hover"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="submitting"
                      class="rounded-lg bg-primary-600 px-3 py-2 text-sm font-medium text-white hover:bg-primary-700 disabled:opacity-50"
                    >
                      {{ submitting ? 'Saving…' : (editingRule ? 'Save Changes' : 'Create Rule') }}
                    </button>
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
      <Dialog as="div" class="relative z-30" @close="deleteOpen = false">
        <TransitionChild as="template" enter="ease-out duration-200" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-150" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-black/40 backdrop-blur-sm" />
        </TransitionChild>
        <div class="fixed inset-0 z-30 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild as="template" enter="ease-out duration-200" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100" leave="ease-in duration-150" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95">
              <DialogPanel class="w-full max-w-md rounded-xl bg-surface shadow-xl ring-1 ring-border">
                <div class="px-6 py-4 border-b border-border">
                  <DialogTitle class="text-lg font-semibold text-text">Delete IP rule?</DialogTitle>
                </div>
                <div class="px-6 py-4">
                  <p class="text-sm text-text-secondary">
                    Rule <span class="font-mono font-semibold text-text">{{ deleteTarget?.rule_name }}</span>
                    (priority <span class="font-mono">{{ deleteTarget?.priority }}</span>) will be removed
                    from the database and the agent's kernel. This cannot be undone.
                  </p>
                </div>
                <div class="px-6 py-4 border-t border-border flex justify-end gap-2 bg-surface-secondary/40">
                  <button type="button" @click="deleteOpen = false" class="rounded-lg border border-border bg-surface px-3 py-2 text-sm font-medium text-text hover:bg-surface-hover">Cancel</button>
                  <button type="button" @click="executeDelete" class="rounded-lg bg-error-600 px-3 py-2 text-sm font-medium text-white hover:bg-error-700">Delete</button>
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
import { ref, computed, onMounted, watch } from 'vue'
import {
  Switch,
  Listbox, ListboxButton, ListboxOption, ListboxOptions,
  Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot,
} from '@headlessui/vue'
import {
  PlusIcon, PencilIcon, TrashIcon,
  ArrowPathIcon, CloudArrowUpIcon, ChevronUpDownIcon, ShieldCheckIcon,
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import AppTooltip from '@/components/ui/AppTooltip.vue'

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

// ----------------------------------------------------------------------
// State
// ----------------------------------------------------------------------
const rules = ref<IPRule[]>([])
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

async function refreshRules() {
  loading.value = true
  try {
    const res: any = await apiRequest(apiBase.value, { method: 'GET' })
    rules.value = (res?.data ?? []) as IPRule[]
  } catch (e: any) {
    showToast(`Failed to load IP rules: ${e?.message ?? e}`, 'error')
  } finally {
    loading.value = false
  }
}

async function triggerSync() {
  syncing.value = true
  try {
    await apiRequest(`${apiBase.value}/sync`, { method: 'POST' })
    showToast('IP rules sync triggered', 'success')
  } catch (e: any) {
    showToast(`Sync failed: ${e?.message ?? e}`, 'error')
  } finally {
    syncing.value = false
  }
}

async function toggleEnabled(rule: IPRule) {
  const verb = rule.enabled ? 'disable' : 'enable'
  try {
    await apiRequest(`${apiBase.value}/${rule.id}/${verb}`, { method: 'POST' })
    rule.enabled = !rule.enabled
    showToast(`Rule ${verb}d`, 'success')
  } catch (e: any) {
    showToast(`Toggle failed: ${e?.message ?? e}`, 'error')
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
    showToast(`Rule "${target.rule_name}" deleted`, 'success')
  } catch (e: any) {
    showToast(`Delete failed: ${e?.message ?? e}`, 'error')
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
    formError.value = 'fwmark must be a number 0–4294967295 (decimal or 0x-hex)'
    return
  }
  const fwmaskParsed = parseFwmark(form.value.fwmask)
  if (Number.isNaN(fwmaskParsed as number)) {
    formError.value = 'fwmask must be a number 0–4294967295 (decimal or 0x-hex)'
    return
  }
  if (fwmaskParsed !== null && fwmarkParsed === null) {
    formError.value = 'fwmask requires fwmark'
    return
  }
  if (!form.value.from_cidr && !form.value.to_cidr && fwmarkParsed === null) {
    formError.value = 'At least one selector (from, to, or fwmark) is required'
    return
  }
  if (form.value.action === 'lookup' && (form.value.table_id === null || form.value.table_id === undefined)) {
    formError.value = 'action=lookup requires a routing table ID'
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
      showToast('Rule updated', 'success')
    } else {
      const res: any = await apiRequest(apiBase.value, {
        method: 'POST',
        body: JSON.stringify(payload),
      })
      if (res?.data) rules.value.push(res.data)
      showToast('Rule created', 'success')
    }
    modalOpen.value = false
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

function actionBadgeClass(action: IPRule['action']): string {
  switch (action) {
    case 'lookup':      return 'bg-info-100 text-info-800 dark:bg-info-900/40 dark:text-info-200'
    case 'blackhole':   return 'bg-surface-tertiary text-text'
    case 'unreachable': return 'bg-warning-100 text-warning-800 dark:bg-warning-900/40 dark:text-warning-200'
    case 'prohibit':    return 'bg-error-100 text-error-800 dark:bg-error-900/40 dark:text-error-200'
  }
}

// ----------------------------------------------------------------------
// Bootstrap
// ----------------------------------------------------------------------
onMounted(refreshRules)
</script>
