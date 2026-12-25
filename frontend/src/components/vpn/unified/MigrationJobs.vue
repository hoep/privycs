<template>
  <div>
    <!-- Toolbar -->
    <div class="mb-6 flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-lg font-semibold text-text">Migration Jobs</h2>
        <p class="text-sm text-text-secondary">
          Interface migrations and digital-twin clone jobs across all agents
        </p>
      </div>
      <div class="flex items-center gap-3">
        <span class="dx-live"><span class="pdot" /> Auto-refresh</span>
        <button type="button" @click="load" class="btn btn-ghost btn-sm">
          <ArrowPathIcon :class="['h-4 w-4', loading ? 'animate-spin' : '']" />
          Refresh
        </button>
      </div>
    </div>

    <!-- Stats Cards -->
    <div class="if-kpis mb-8">
      <div v-for="card in statCards" :key="card.key" class="if-kpi">
        <div class="top">
          <span class="l">{{ card.label }}</span>
          <div class="mk" :style="{ background: card.iconBg }">
            <component :is="card.icon" :style="{ width: '20px', height: '20px', color: card.iconFg }" />
          </div>
        </div>
        <div class="v">{{ card.value }}</div>
        <div class="accent" :style="{ background: card.accent }" />
      </div>
    </div>

    <!-- Filter + bulk actions -->
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <Listbox v-model="statusFilter">
        <div class="relative">
          <ListboxButton class="if-sel">
            <span>{{ filterLabel }}</span>
            <ChevronUpDownIcon aria-hidden="true" />
          </ListboxButton>
          <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
            <ListboxOptions
              class="absolute left-0 z-10 mt-2 max-h-60 w-56 overflow-auto rounded-md bg-surface border border-border py-1 text-sm shadow-lg focus:outline-none"
            >
              <ListboxOption
                v-for="opt in filterOptions" :key="opt.value" :value="opt.value" v-slot="{ active, selected }"
              >
                <li :class="[active ? 'bg-[rgba(0,205,171,0.12)] text-[var(--teal)]' : 'text-text', 'relative cursor-pointer select-none py-2 pl-9 pr-4']">
                  <span :class="['block truncate', selected ? 'font-semibold' : 'font-normal']">{{ opt.label }}</span>
                  <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-primary-600">
                    <CheckIcon class="h-4 w-4" />
                  </span>
                </li>
              </ListboxOption>
            </ListboxOptions>
          </transition>
        </div>
      </Listbox>
      <div class="flex items-center gap-3">
        <button
          v-if="selectedIds.length > 0"
          type="button" @click="askBulkDelete"
          class="btn btn-danger btn-sm"
        >
          <TrashIcon class="h-4 w-4" />
          Delete selected ({{ selectedIds.length }})
        </button>
        <p class="text-sm text-text-secondary">{{ filteredJobs.length }} of {{ jobs.length }} job(s)</p>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading && jobs.length === 0" class="panel">
      <div class="empty">
        <div class="ic"><ArrowPathIcon class="animate-spin" /></div>
        <p>Loading migration jobs…</p>
      </div>
    </div>

    <!-- Empty -->
    <div v-else-if="filteredJobs.length === 0" class="panel">
      <div class="empty">
        <div class="ic"><ArrowsRightLeftIcon /></div>
        <h3>No migration jobs</h3>
        <p>
          {{ jobs.length === 0 ? 'Migrations and digital-twin clones will appear here.' : 'No jobs match the selected filter.' }}
        </p>
      </div>
    </div>

    <!-- Table -->
    <div v-else class="panel" style="margin:0">
      <div class="ph">
        <span class="hl"><span class="gi"><ArrowsRightLeftIcon /></span> Migration Jobs</span>
      </div>
      <div class="overflow-x-auto">
        <table class="tbl">
          <thead>
            <tr>
              <th style="width:30px">
                <AppCheckbox
                  :model-value="allVisibleSelected" size="sm" @update:model-value="toggleSelectAll"
                  aria-label="Select all jobs"
                />
              </th>
              <th>Protocol</th>
              <th>Mode</th>
              <th>Migration</th>
              <th>Status</th>
              <th>Progress</th>
              <th>Created</th>
              <th style="text-align:right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="job in filteredJobs" :key="job.id"
              :class="isSelected(job.id) ? 'bg-primary-50 dark:bg-primary-900/20' : ''"
            >
              <td>
                <AppCheckbox
                  :model-value="isSelected(job.id)" size="sm" @update:model-value="toggleSelect(job.id)"
                  :aria-label="`Select job ${job.id}`"
                />
              </td>
              <td>
                <span class="dx-pc">
                  <span class="pm"><ProtocolLogo :protocol="job.protocol" size="sm" /></span>
                  <b>{{ protocolLabel(job.protocol) }}</b>
                </span>
              </td>
              <td class="capitalize">
                {{ job.migration_mode || '—' }}
              </td>
              <td>
                <div class="flex items-center gap-2 ip">
                  <span class="max-w-[9rem] truncate" :title="job.source_agent_id">{{ job.source_agent_id }}</span>
                  <ArrowsRightLeftIcon class="h-3.5 w-3.5 flex-shrink-0 text-text-secondary" />
                  <span class="max-w-[9rem] truncate" :title="job.target_agent_id">{{ job.target_agent_id }}</span>
                </div>
              </td>
              <td>
                <span class="pill" :class="statusPillClass(job.status)">
                  <component :is="statusIcon(job.status)" :class="['h-3 w-3', statusKind(job.status) === 'running' ? 'animate-spin' : '']" />
                  {{ statusLabel(job.status) }}
                </span>
              </td>
              <td class="pr-5 align-top" style="width:200px;padding-bottom:14px">
                <div class="flex items-center gap-2">
                  <div class="h-2 w-32 flex-none rounded-full bg-surface-tertiary overflow-hidden">
                    <div
                      :class="['h-full rounded-full transition-all', progressFillClass(job.status)]"
                      :style="{ width: clampPct(job.progress) + '%' }"
                    />
                  </div>
                  <span class="text-xs tabular-nums text-text-secondary w-9 text-right">{{ clampPct(job.progress) }}%</span>
                </div>
                <p class="mt-1 text-xs truncate max-w-[11rem]" :class="statusKind(job.status) === 'failed' ? 'text-error-600 dark:text-error-400' : 'text-text-secondary'"
                   :title="jobDetail(job)">
                  {{ jobDetail(job) }}
                </p>
              </td>
              <td>
                <p class="text-sm text-text" :title="job.created_at">{{ timeAgo(job.created_at) }}</p>
                <p class="text-xs text-text-secondary truncate max-w-[10rem]">by {{ job.created_by || 'unknown' }}</p>
              </td>
              <td style="text-align:right">
                <Menu as="div" class="relative inline-block text-left">
                  <MenuButton class="p-1 rounded-md text-text-secondary hover:bg-surface-tertiary hover:text-text transition-colors">
                    <EllipsisVerticalIcon class="h-5 w-5" />
                  </MenuButton>
                  <Teleport to="body"><transition
                    enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100"
                    leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95"
                  >
                    <MenuItems v-float-menu="'right'" class="w-52 origin-top-right divide-y divide-border rounded-md bg-surface border border-border shadow-lg focus:outline-none">
                      <div class="py-1">
                        <MenuItem v-if="canRollback(job)" v-slot="{ active }">
                          <button
                            type="button" @click="askRollback(job)"
                            :class="[active ? 'bg-surface-tertiary' : '', 'flex w-full items-center px-3 py-2 text-sm text-text']"
                          >
                            <ArrowUturnLeftIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-4']" />
                            Roll back migration
                          </button>
                        </MenuItem>
                        <div v-if="!canRollback(job)" class="px-3 py-2 text-xs text-text-secondary">
                          {{ noRollbackHint(job) }}
                        </div>
                      </div>
                      <div class="py-1">
                        <MenuItem v-slot="{ active }">
                          <button
                            type="button" @click="askDelete(job)"
                            :class="[active ? 'bg-error-50 dark:bg-error-900/20' : '', 'flex w-full items-center px-3 py-2 text-sm text-error-700 dark:text-error-300']"
                          >
                            <TrashIcon class="mr-3 size-4" />
                            Delete job record
                          </button>
                        </MenuItem>
                      </div>
                    </MenuItems>
                  </transition></Teleport>
                </Menu>
              </td>
            </tr>
            <!-- Bottom spacer: keeps the last row's progress bar + detail
                 from being clipped by the panel's overflow:hidden. -->
            <tr aria-hidden="true">
              <td colspan="8" style="height:8px;padding:0;border:0"></td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Confirm Dialog -->
    <TransitionRoot :show="confirmOpen" as="template">
      <Dialog as="div" class="relative z-50" @close="closeConfirm">
        <TransitionChild
          as="template" enter="duration-150 ease-out" enter-from="opacity-0" enter-to="opacity-100"
          leave="duration-100 ease-in" leave-from="opacity-100" leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay" />
        </TransitionChild>
        <div class="fixed inset-0 flex items-center justify-center p-4">
          <TransitionChild
            as="template" enter="duration-150 ease-out" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100"
            leave="duration-100 ease-in" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="dlg dlg--sm">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <ExclamationTriangleIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> {{ pending && pending.kind === 'rollback' ? 'MIGRATION · ROLLBACK' : 'MIGRATION · DELETE' }} <span class="br">]</span></span>
                  <DialogTitle as="h2">{{ dialogTitle }}</DialogTitle>
                </div>
                <button type="button" class="x" aria-label="Close" :disabled="acting" @click="closeConfirm">
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <!-- ================= BODY ================= -->
              <div class="dlg-body">
                <p class="text-sm" style="color:var(--fg-2)">{{ dialogBody }}</p>
              </div>

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot dlg-foot--end">
                <button
                  type="button" :disabled="acting" @click="closeConfirm"
                  class="btn btn-ghost disabled:opacity-50"
                >
                  Cancel
                </button>
                <button
                  type="button" :disabled="acting" @click="confirmAction"
                  class="btn disabled:opacity-50"
                  :class="pending && pending.kind === 'rollback' ? '' : 'btn-danger'"
                  :style="pending && pending.kind === 'rollback' ? 'background:rgba(245,158,11,.14);color:var(--warn-fg);border:1px solid rgba(245,158,11,.32)' : ''"
                >
                  <ArrowPathIcon v-if="acting" class="h-4 w-4 mr-2 animate-spin" />
                  {{ pending && pending.kind === 'rollback' ? 'Roll back' : 'Delete' }}
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { showDate } from '@/utils/dateTime'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  Menu, MenuButton, MenuItems, MenuItem,
  Listbox, ListboxButton, ListboxOptions, ListboxOption,
  Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild,
} from '@headlessui/vue'
import {
  ArrowsRightLeftIcon, ArrowPathIcon, CheckCircleIcon, XCircleIcon, ClockIcon,
  EllipsisVerticalIcon, TrashIcon, ArrowUturnLeftIcon, ChevronUpDownIcon, CheckIcon,
  ExclamationTriangleIcon, XMarkIcon,
} from '@heroicons/vue/24/outline'
import { getMigrationJobs, rollbackMigration, cancelMigration } from '@/services/migrationApi'
import { useToast } from '@/composables/useToast'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'

const { showToast } = useToast()

const jobs = ref([])
const loading = ref(true)
const statusFilter = ref('all')
const selectedIds = ref([])
let pollTimer = null

// status -> coarse kind. The migration service emits several in-flight
// strings (pending/running/deploying/...); anything not done/failed/
// rolled-back is treated as still running.
const statusKind = (s) => {
  const v = String(s || '').toLowerCase()
  if (v.includes('complet') || v === 'done' || v === 'success') return 'done'
  if (v.includes('fail') || v.includes('error')) return 'failed'
  if (v.includes('rollback') || v.includes('rolled')) return 'rolledback'
  return 'running'
}

const load = async () => {
  try {
    const res = await getMigrationJobs()
    jobs.value = (Array.isArray(res?.jobs) ? res.jobs : []).filter(Boolean)
    // Drop selections for jobs that no longer exist.
    const live = new Set(jobs.value.map((j) => j.id))
    selectedIds.value = selectedIds.value.filter((id) => live.has(id))
  } catch (e) {
    showToast(e?.message || tr('Failed to load migration jobs'), 'error')
  } finally {
    loading.value = false
  }
}

const filterOptions = [
  { value: 'all', label: tr('All jobs') },
  { value: 'running', label: tr('Running') },
  { value: 'done', label: tr('Completed') },
  { value: 'failed', label: tr('Failed') },
  { value: 'rolledback', label: tr('Rolled back') },
]
const filterLabel = computed(() => filterOptions.find((o) => o.value === statusFilter.value)?.label || tr('All jobs'))

const sortedJobs = computed(() =>
  [...jobs.value].sort((a, b) => String(b.created_at || '').localeCompare(String(a.created_at || '')))
)
const filteredJobs = computed(() =>
  statusFilter.value === 'all'
    ? sortedJobs.value
    : sortedJobs.value.filter((j) => statusKind(j.status) === statusFilter.value)
)

const countOf = (kind) => jobs.value.filter((j) => statusKind(j.status) === kind).length
const statCards = computed(() => [
  { key: 'total', label: tr('Total Jobs'), value: jobs.value.length, icon: ArrowsRightLeftIcon,
    iconBg: 'rgba(0,205,171,.1)', iconFg: 'var(--teal)', accent: 'linear-gradient(90deg,var(--teal),transparent)' },
  { key: 'running', label: tr('Running'), value: countOf('running'), icon: ClockIcon,
    iconBg: 'rgba(37,99,235,.14)', iconFg: 'rgb(var(--color-info-500))', accent: 'linear-gradient(90deg,rgb(var(--color-info-500)),transparent)' },
  { key: 'done', label: tr('Completed'), value: countOf('done'), icon: CheckCircleIcon,
    iconBg: 'rgba(34,197,94,.12)', iconFg: 'var(--ok-fg)', accent: 'linear-gradient(90deg,var(--ok-fg),transparent)' },
  { key: 'failed', label: tr('Failed'), value: countOf('failed'), icon: XCircleIcon,
    iconBg: 'rgba(238,66,61,.12)', iconFg: 'var(--danger-fg)', accent: 'linear-gradient(90deg,var(--danger-fg),transparent)' },
])

const clampPct = (p) => Math.max(0, Math.min(100, Math.round(Number(p) || 0)))

const statusLabel = (s) => {
  switch (statusKind(s)) {
    case 'done': return tr('Completed')
    case 'failed': return tr('Failed')
    case 'rolledback': return tr('Rolled back')
    default: return s ? String(s).replace(/_/g, ' ') : tr('Running')
  }
}
const statusIcon = (s) => {
  switch (statusKind(s)) {
    case 'done': return CheckCircleIcon
    case 'failed': return XCircleIcon
    case 'rolledback': return ArrowUturnLeftIcon
    default: return ArrowPathIcon
  }
}
const statusBadgeClass = (s) => {
  switch (statusKind(s)) {
    case 'done': return 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-300'
    case 'failed': return 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-300'
    case 'rolledback': return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300'
    default: return 'bg-info-100 text-info-700 dark:bg-info-900/30 dark:text-info-300'
  }
}
// Console-kit .pill modifier per coarse status kind (done -> on, failed -> err,
// rolled-back -> warn, running -> neutral off).
const statusPillClass = (s) => {
  switch (statusKind(s)) {
    case 'done': return 'on'
    case 'failed': return 'err'
    case 'rolledback': return 'warn'
    default: return 'off'
  }
}
const progressFillClass = (s) => {
  switch (statusKind(s)) {
    case 'done': return 'bg-success-500'
    case 'failed': return 'bg-error-500'
    case 'rolledback': return 'bg-warning-500'
    default: return 'bg-primary-500'
  }
}

const protocolLabel = (p) => {
  switch (String(p || '').toLowerCase()) {
    case 'wireguard': return tr('WireGuard')
    case 'openvpn': return tr('OpenVPN')
    case 'ipsec': return tr('IPSec')
    default: return p || tr('Unknown')
  }
}
const protocolBadgeClass = (p) => {
  switch (String(p || '').toLowerCase()) {
    case 'wireguard': return 'bg-primary-50 text-primary-700 ring-primary-600/20 dark:bg-primary-900/20 dark:text-primary-300'
    case 'openvpn': return 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-300'
    case 'ipsec': return 'bg-info-50 text-info-700 ring-info-600/20 dark:bg-info-900/20 dark:text-info-300'
    default: return 'bg-surface-tertiary text-text-secondary ring-border'
  }
}

const jobDetail = (job) => {
  if (statusKind(job.status) === 'failed' && job.error_message) return job.error_message
  if (job.progress_detail) return job.progress_detail
  const total = Number(job.items_total) || 0
  if (total > 0) return tr('{0} of {1} items', [Number(job.items_completed) || 0, total])
  return ''
}

// Rollback removes what a failed job has left on the target site. The gateway
// refuses it for completed jobs: after a move the target is the only copy.
const canRollback = (job) => statusKind(job.status) === 'failed' && !!job.target_interface_id
const noRollbackHint = (job) => statusKind(job.status) === 'done'
  ? (job.migration_mode === 'move' ? tr('Completed. To undo it, move the interface back.') : tr('Completed. To undo it, delete the clone.'))
  : tr('No rollback available')

const timeAgo = (iso) => {
  if (!iso) return '—'
  const t = new Date(iso).getTime()
  if (Number.isNaN(t)) return '—'
  const diff = Math.floor((Date.now() - t) / 1000)
  if (diff < 60) return tr('just now')
  if (diff < 3600) return tr('{0}m ago', [Math.floor(diff / 60)])
  if (diff < 86400) return tr('{0}h ago', [Math.floor(diff / 3600)])
  if (diff < 604800) return tr('{0}d ago', [Math.floor(diff / 86400)])
  return showDate(iso)
}

// --- selection ---
const isSelected = (id) => selectedIds.value.includes(id)
const toggleSelect = (id) => {
  selectedIds.value = isSelected(id)
    ? selectedIds.value.filter((x) => x !== id)
    : [...selectedIds.value, id]
}
const allVisibleSelected = computed(() =>
  filteredJobs.value.length > 0 && filteredJobs.value.every((j) => isSelected(j.id))
)
const toggleSelectAll = () => {
  const visible = filteredJobs.value.map((j) => j.id)
  if (allVisibleSelected.value) {
    selectedIds.value = selectedIds.value.filter((id) => !visible.includes(id))
  } else {
    selectedIds.value = [...new Set([...selectedIds.value, ...visible])]
  }
}

// --- confirm dialog (rollback / delete / bulk-delete) ---
const confirmOpen = ref(false)
const pending = ref(null) // { kind: 'rollback'|'delete'|'bulk-delete', job?, ids? }
const acting = ref(false)

const askRollback = (job) => { pending.value = { kind: 'rollback', job }; confirmOpen.value = true }
const askDelete = (job) => { pending.value = { kind: 'delete', job }; confirmOpen.value = true }
const askBulkDelete = () => {
  if (selectedIds.value.length === 0) return
  pending.value = { kind: 'bulk-delete', ids: [...selectedIds.value] }
  confirmOpen.value = true
}
const closeConfirm = () => { if (!acting.value) { confirmOpen.value = false; pending.value = null } }

const dialogTitle = computed(() => {
  if (!pending.value) return ''
  if (pending.value.kind === 'rollback') return tr('Roll back migration?')
  if (pending.value.kind === 'bulk-delete') return tr('Delete {0} job record(s)?', [pending.value.ids.length])
  return tr('Delete job record?')
})
const dialogBody = computed(() => {
  if (!pending.value) return ''
  if (pending.value.kind === 'rollback') {
    return tr('This reverses the migration: the cloned interface and its entities on the target agent are removed. The source interface is untouched.')
  }
  return tr('This removes the job record(s) from the list. It does not undo a completed migration — use Roll back for that.')
})

const confirmAction = async () => {
  if (!pending.value) return
  acting.value = true
  try {
    if (pending.value.kind === 'rollback') {
      await rollbackMigration(pending.value.job.id)
      showToast(tr('Rollback started'), 'success')
    } else if (pending.value.kind === 'bulk-delete') {
      let ok = 0
      for (const id of pending.value.ids) {
        try { await cancelMigration(id); ok++ } catch { /* counted below */ }
      }
      selectedIds.value = []
      showToast(tr('Deleted {0} of {1} job record(s)', [ok, pending.value.ids.length]), ok > 0 ? 'success' : 'error')
    } else {
      await cancelMigration(pending.value.job.id)
      showToast(tr('Migration job record deleted'), 'success')
    }
    confirmOpen.value = false
    pending.value = null
    await load()
  } catch (e) {
    showToast(e?.message || tr('Action failed'), 'error')
  } finally {
    acting.value = false
  }
}

onMounted(() => {
  load()
  // Jobs in progress advance server-side — poll so the table stays live.
  pollTimer = setInterval(load, 5000)
})
onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>
