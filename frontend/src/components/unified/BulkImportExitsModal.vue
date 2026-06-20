<template>
  <TransitionRoot as="template" :show="open">
    <Dialog as="div" class="relative z-50" @close="handleDialogClose">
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
            <DialogPanel class="set-scope relative w-full sm:max-w-xl rounded-2xl bg-surface border border-border shadow-2xl text-left transition-all sm:my-8 max-h-[88vh] overflow-y-auto scrollbar-hide p-6">

              <!-- Header -->
              <div class="flex items-start justify-between mb-6">
                <div class="flex items-center space-x-3">
                  <div class="flex-shrink-0">
                    <div class="w-10 h-10 rounded-xl flex items-center justify-center" style="background:rgba(0,205,171,.1);color:var(--teal)">
                      <ArrowUpTrayIcon class="w-5 h-5" />
                    </div>
                  </div>
                  <div>
                    <div class="kick" style="margin-bottom:4px">[ BULK IMPORT ]</div>
                    <DialogTitle as="h3" class="text-[17px] font-semibold text-text">
                      Import Exit Points from ZIP
                    </DialogTitle>
                  </div>
                </div>
                <button
                  type="button"
                  class="rounded-md text-text-tertiary hover:text-text-secondary focus:outline-none"
                  aria-label="Close dialog"
                  @click="handleDialogClose"
                >
                  <XMarkIcon class="h-6 w-6" />
                </button>
              </div>

              <!-- === FORM VIEW === -->
              <div v-if="phase === 'form'" class="space-y-5">

                <!-- Provider Interface Select -->
                <div>
                  <label class="fl">
                    Provider Interface <span style="color:var(--danger-fg)">*</span>
                  </label>
                  <AppListbox
                    :model-value="selectedInterfaceId"
                    :options="sortedInterfaces.map(i => ({ value: i.id, label: `${i.interface_name} · ${i.agent_id || 'unknown agent'} (${protocolLabel(i.protocol || i.interface_protocol)})` }))"
                    placeholder="Select provider interface"
                    @update:model-value="selectedInterfaceId = $event"
                  />
                  <p v-if="interfaces.length === 0" class="fh mt-1" style="color:var(--warn-fg)">
                    No provider interfaces found. Create one first.
                  </p>
                </div>

                <!-- ZIP Drop Zone -->
                <div>
                  <label class="fl">
                    ZIP Archive <span style="color:var(--danger-fg)">*</span>
                  </label>
                  <div
                    class="relative rounded-2xl cursor-pointer outline-none transition-colors"
                    :class="isDragging
                      ? 'border-2 border-dashed border-[color:var(--teal)]'
                      : 'border-2 border-dashed border-border hover:border-[color:var(--teal)]'"
                    :style="isDragging ? 'background:rgba(0,205,171,.08)' : ''"
                    style="padding:22px 18px"
                    @dragover.prevent="isDragging = true"
                    @dragleave.prevent="isDragging = false"
                    @drop.prevent="handleDrop"
                    role="button"
                    tabindex="0"
                    aria-label="Drop ZIP file here or click to browse"
                    @keydown.enter.prevent="triggerFilePicker"
                    @keydown.space.prevent="triggerFilePicker"
                    @click="triggerFilePicker"
                  >
                    <div class="text-center pointer-events-none">
                      <DocumentArrowUpIcon class="w-10 h-10 mx-auto text-text-tertiary" />
                      <div class="mt-3 flex justify-center items-center gap-1 text-sm text-text-secondary">
                        <span class="font-semibold" style="color:var(--teal)">Choose ZIP file</span>
                        <span>or drag and drop</span>
                      </div>
                      <p class="fh mt-1">.zip archive containing WireGuard .conf, OpenVPN .ovpn, or IPSec .sswan files</p>
                    </div>
                    <input
                      ref="fileInputRef"
                      type="file"
                      accept=".zip"
                      class="sr-only"
                      tabindex="-1"
                      @change="handleFileSelect"
                    />
                  </div>

                  <!-- Selected File Chip -->
                  <div
                    v-if="selectedFile"
                    class="flex items-center gap-3 mt-3 px-4 py-3 rounded-xl"
                    style="background:var(--surface-2);border:1px solid var(--line)"
                  >
                    <CheckCircleIcon class="h-5 w-5 flex-none" style="color:var(--ok-fg)" />
                    <div class="flex-1 min-w-0">
                      <p class="ttl truncate" style="font-size:13px">{{ selectedFile.name }}</p>
                      <p class="fh">{{ formatFileSize(selectedFile.size) }}</p>
                    </div>
                    <button
                      type="button"
                      class="flex-none inline-flex p-1.5 rounded-lg text-text-tertiary hover:text-text transition-colors"
                      style="background:transparent;border:0"
                      aria-label="Remove file"
                      @click.stop="clearFile"
                    >
                      <XMarkIcon class="h-5 w-5" />
                    </button>
                  </div>
                </div>

                <!-- Inline Error Banner -->
                <div
                  v-if="formError"
                  class="flex items-start gap-3 rounded-xl px-4 py-3"
                  style="background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.3)"
                  role="alert"
                >
                  <ExclamationCircleIcon class="h-5 w-5 flex-none mt-0.5" style="color:var(--danger-fg)" />
                  <p class="txt" style="color:var(--danger-fg);margin:0">{{ formError }}</p>
                </div>

                <!-- Actions -->
                <div class="flex items-center justify-end gap-3 pt-5 mt-1 border-t border-border">
                  <button
                    type="button"
                    class="btn btn-ghost btn-sm"
                    @click="handleDialogClose"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    class="btn btn-primary btn-sm"
                    :disabled="!canSubmit || submitting"
                    @click="handleSubmit"
                  >
                    <svg v-if="submitting" class="animate-spin h-4 w-4 flex-shrink-0" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                    </svg>
                    <span>{{ submitting ? 'Uploading...' : 'Import' }}</span>
                  </button>
                </div>
              </div>

              <!-- === PROGRESS VIEW === -->
              <div v-else-if="phase === 'progress'" class="space-y-5">

                <!-- Job Header -->
                <div
                  class="flex items-center justify-between gap-3 rounded-xl px-4 py-3"
                  style="background:var(--surface-2);border:1px solid var(--line)"
                >
                  <div class="flex items-center gap-3 min-w-0">
                    <!-- Protocol badge -->
                    <span
                      class="flex-none font-mono text-[11px] font-bold tracking-widest uppercase rounded-md px-2 py-0.5"
                      style="color:var(--teal);background:rgba(0,205,171,.1);border:1px solid rgba(0,205,171,.28)"
                    >{{ jobData.protocol || '?' }}</span>
                    <!-- Counts -->
                    <span class="font-mono text-xs flex items-center gap-0.5">
                      <span style="color:var(--ok-fg)">{{ jobData.succeeded ?? 0 }}</span>
                      <span style="color:var(--fg-4)"> / </span>
                      <span :style="jobData.failed > 0 ? 'color:var(--danger-fg)' : 'color:var(--fg-3)'">{{ jobData.failed ?? 0 }}</span>
                      <span style="color:var(--fg-4)"> / {{ jobData.total ?? 0 }}</span>
                      <span class="fh ml-1.5">done / failed / total</span>
                    </span>
                  </div>

                  <!-- Overall job status pill -->
                  <span class="pill" :class="jobStatusPillClass">
                    <span class="pdot"></span>
                    {{ jobStatusLabel }}
                  </span>
                </div>

                <!-- Job-level error (status="error") -->
                <div
                  v-if="jobData.status === 'error' && jobData.error"
                  class="flex items-start gap-3 rounded-xl px-4 py-3"
                  style="background:rgba(238,66,61,.1);border:1px solid rgba(238,66,61,.3)"
                  role="alert"
                >
                  <ExclamationCircleIcon class="h-5 w-5 flex-none mt-0.5" style="color:var(--danger-fg)" />
                  <p class="txt" style="color:var(--danger-fg);margin:0">{{ jobData.error }}</p>
                </div>

                <!-- Per-file progress list -->
                <div
                  class="flex flex-col gap-1.5 max-h-72 overflow-y-auto"
                  style="scrollbar-width:thin;scrollbar-color:var(--line-2) transparent"
                  role="list"
                  aria-label="Import progress per file"
                >
                  <div
                    v-for="item in jobData.items || []"
                    :key="item.id"
                    class="flex items-start gap-2.5 rounded-xl px-3 py-2"
                    style="background:var(--surface-2);border:1px solid var(--line)"
                    role="listitem"
                  >
                    <!-- Status chip -->
                    <span
                      class="pill flex-none mt-0.5"
                      :class="itemPillClass(item.status)"
                      :aria-label="item.status"
                    >
                      <span
                        class="pdot"
                        :class="{ 'animate-pulse': item.status === 'running' }"
                      ></span>
                    </span>

                    <!-- File & exit info -->
                    <div class="flex-1 min-w-0 flex flex-col gap-0.5">
                      <span class="font-mono text-xs font-medium truncate" style="color:var(--fg)">{{ item.file_name }}</span>
                      <span v-if="item.exit_name" class="font-mono text-[11px] truncate" style="color:var(--fg-3)">
                        <span style="color:var(--fg-4);margin-right:3px">&#8594;</span>{{ item.exit_name }}
                      </span>
                    </div>

                    <!-- Per-item error -->
                    <span
                      v-if="item.status === 'failed' && item.error"
                      class="flex-none self-center font-mono text-[11px] max-w-[180px] truncate"
                      style="color:var(--danger-fg)"
                      :title="item.error"
                    >{{ item.error }}</span>
                  </div>

                  <!-- Empty state while job hasn't produced items yet -->
                  <div
                    v-if="!jobData.items || jobData.items.length === 0"
                    class="flex items-center justify-center gap-2 py-6 text-sm text-text-tertiary"
                  >
                    <svg class="animate-spin h-4 w-4 flex-shrink-0" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                    </svg>
                    Waiting for job to start...
                  </div>
                </div>

                <!-- Actions -->
                <div class="flex items-center justify-end gap-3 pt-5 border-t border-border">
                  <button
                    v-if="jobDone && (jobData.failed ?? 0) > 0"
                    type="button"
                    class="btn btn-secondary btn-sm"
                    :disabled="retrying"
                    @click="retryFailed"
                  >
                    {{ retrying ? 'Retrying…' : 'Retry failed' }}
                  </button>
                  <button
                    v-if="jobDone"
                    type="button"
                    class="btn btn-primary btn-sm"
                    @click="handleClose"
                  >
                    Close
                  </button>
                  <button
                    v-else
                    type="button"
                    class="btn btn-ghost btn-sm"
                    @click="handleDialogClose"
                  >
                    Close (running in background)
                  </button>
                </div>
              </div>

            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, onUnmounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import {
  XMarkIcon,
  ArrowUpTrayIcon,
  DocumentArrowUpIcon,
  CheckCircleIcon,
  ExclamationCircleIcon
} from '@heroicons/vue/24/outline'
import AppListbox from '@/components/ui/AppListbox.vue'
import { apiRequest, buildApiUrl } from '@/config/api'
import { useToast } from '@/composables/useToast'

// ---------------------------------------------------------------------------
// Props / emits
// ---------------------------------------------------------------------------

const props = defineProps({
  open: {
    type: Boolean,
    default: false
  },
  // Array of provider interfaces, pre-filtered to overlay_providers by parent.
  // Each entry must have at minimum: id, interface_name, and one of
  // protocol / interface_protocol.
  interfaces: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['close', 'imported'])

// ---------------------------------------------------------------------------
// Composables
// ---------------------------------------------------------------------------

const { showToast } = useToast()

// ---------------------------------------------------------------------------
// UI state
// ---------------------------------------------------------------------------

/** 'form' | 'progress' */
const phase = ref('form')

// -- Form phase --
const selectedInterfaceId = ref(null)
const selectedFile = ref(null)
const isDragging = ref(false)
const formError = ref('')
const submitting = ref(false)
const fileInputRef = ref(null)

// -- Progress phase --
const jobData = ref({})
const retrying = ref(false)
let pollTimer = null

// ---------------------------------------------------------------------------
// Computed helpers
// ---------------------------------------------------------------------------

const sortedInterfaces = computed(() =>
  [...(props.interfaces ?? [])].sort((a, b) =>
    String(a.interface_name).localeCompare(
      String(b.interface_name),
      undefined,
      { sensitivity: 'base', numeric: true }
    )
  )
)

const canSubmit = computed(
  () => selectedInterfaceId.value !== null && selectedFile.value !== null
)

const jobDone = computed(
  () => jobData.value.status === 'done' || jobData.value.status === 'error'
)

const jobStatusPillClass = computed(() => {
  switch (jobData.value.status) {
    case 'done': return 'on'
    case 'error': return 'err'
    case 'running': return 'warn'
    default: return 'off'
  }
})

const jobStatusLabel = computed(() => {
  switch (jobData.value.status) {
    case 'pending': return 'Pending'
    case 'running': return 'Running'
    case 'done': return 'Done'
    case 'error': return 'Error'
    default: return jobData.value.status || 'Unknown'
  }
})

// ---------------------------------------------------------------------------
// Protocol display
// ---------------------------------------------------------------------------

function protocolLabel(proto) {
  switch ((proto || '').toLowerCase()) {
    case 'wireguard': return 'WireGuard'
    case 'openvpn': return 'OpenVPN'
    case 'ipsec': return 'IPSec'
    default: return proto || 'Unknown'
  }
}

// ---------------------------------------------------------------------------
// File handling
// ---------------------------------------------------------------------------

function triggerFilePicker() {
  fileInputRef.value?.click()
}

function handleFileSelect(event) {
  const file = event.target.files?.[0]
  if (file) acceptFile(file)
  // Reset input so the same file can be re-selected if the user clears and
  // re-picks.
  event.target.value = ''
}

function handleDrop(event) {
  isDragging.value = false
  const file = event.dataTransfer?.files?.[0]
  if (!file) return
  if (!file.name.toLowerCase().endsWith('.zip')) {
    formError.value = 'Only .zip archives are accepted.'
    return
  }
  acceptFile(file)
}

function acceptFile(file) {
  formError.value = ''
  selectedFile.value = file
}

function clearFile() {
  selectedFile.value = null
  formError.value = ''
}

function formatFileSize(bytes) {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return (bytes / Math.pow(1024, i)).toFixed(i === 0 ? 0 : 1) + ' ' + units[i]
}

// ---------------------------------------------------------------------------
// Submit (multipart POST)
//
// apiRequest always injects Content-Type: application/json which would corrupt
// FormData. We use raw fetch here, exactly the same auth strategy as BackupTab
// (csrf-token cookie double-submit + credentials: 'include').
// ---------------------------------------------------------------------------

async function handleSubmit() {
  if (!canSubmit.value || submitting.value) return

  formError.value = ''
  submitting.value = true

  try {
    const fd = new FormData()
    fd.append('zip', selectedFile.value)
    fd.append('provider_interface_id', String(selectedInterfaceId.value))

    // Auth: mirror apiRequest cookie strategy.
    const csrfToken = document.cookie
      .split('; ')
      .find(row => row.startsWith('csrf-token='))
      ?.split('=')[1] || ''

    const headers = {
      'X-Requested-With': 'XMLHttpRequest'
    }
    if (csrfToken) {
      headers['X-CSRF-Token'] = csrfToken
    } else {
      // Legacy Bearer fallback for pre-cookie sessions.
      const token = localStorage.getItem('auth-token')
      if (token) headers['Authorization'] = `Bearer ${token}`
    }
    // NOTE: Do NOT set Content-Type — the browser sets it including the
    // multipart boundary when the body is a FormData instance.

    const response = await fetch(buildApiUrl('/api/v1/overlay/exits/bulk-import'), {
      method: 'POST',
      headers,
      credentials: 'include',
      body: fd
    })

    if (!response.ok) {
      let msg = response.statusText
      try {
        const body = await response.json()
        msg = body.error || body.message || msg
      } catch (_) { /* ignore parse error */ }
      formError.value = msg
      showToast(msg, 'error')
      return
    }

    const job = await response.json()
    jobData.value = job
    phase.value = 'progress'
    startPolling(job.job_id)

  } catch (err) {
    const msg = err.message || 'Upload failed'
    formError.value = msg
    showToast(msg, 'error')
  } finally {
    submitting.value = false
  }
}

// ---------------------------------------------------------------------------
// Progress polling
// ---------------------------------------------------------------------------

function startPolling(jobId) {
  stopPolling()
  pollTimer = setInterval(() => pollJob(jobId), 1500)
}

function stopPolling() {
  if (pollTimer !== null) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

// Re-activate the failed items (those that already have an exit row). The
// backend flips the job back to 'running'; we resume polling to watch it.
async function retryFailed() {
  const jobId = jobData.value.id
  if (!jobId || retrying.value) return
  retrying.value = true
  try {
    await apiRequest(`/api/v1/overlay/exits/bulk-import/${jobId}/retry`, { method: 'POST' })
    jobData.value = { ...jobData.value, status: 'running' }
    startPolling(jobId)
  } catch (e) {
    showToast(e?.message || 'Retry failed', 'error')
  } finally {
    retrying.value = false
  }
}

async function pollJob(jobId) {
  try {
    const data = await apiRequest(`/api/v1/overlay/exits/bulk-import/${jobId}`)
    jobData.value = data

    if (data.status === 'done' || data.status === 'error') {
      stopPolling()
      if (data.status === 'done') {
        const succeeded = data.succeeded ?? 0
        const failed = data.failed ?? 0
        showToast(
          `Import complete: ${succeeded} succeeded, ${failed} failed`,
          failed > 0 ? 'warning' : 'success'
        )
        emit('imported')
      } else {
        showToast(data.error || 'Bulk import job failed', 'error')
      }
    }
  } catch (err) {
    // Network hiccup — keep polling; don't surface transient errors.
    console.error('Bulk import poll error:', err)
  }
}

// ---------------------------------------------------------------------------
// Item status pill class
// ---------------------------------------------------------------------------

function itemPillClass(status) {
  switch (status) {
    case 'done': return 'on'
    case 'running': return 'warn'
    case 'failed': return 'err'
    default: return 'off' // pending
  }
}

// ---------------------------------------------------------------------------
// Close / reset
// ---------------------------------------------------------------------------

function resetForm() {
  selectedInterfaceId.value = null
  selectedFile.value = null
  isDragging.value = false
  formError.value = ''
  submitting.value = false
  jobData.value = {}
  phase.value = 'form'
}

function handleDialogClose() {
  // Allow closing even while job is running — polling continues in background
  // until onUnmounted cleans it up.
  stopPolling()
  resetForm()
  emit('close')
}

function handleClose() {
  stopPolling()
  resetForm()
  emit('close')
}

// Guard: always clear the interval even if the parent removes the component
// without calling close.
onUnmounted(() => {
  stopPolling()
})
</script>
