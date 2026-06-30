<template>
  <TransitionRoot appear :show="true" as="template">
    <Dialog as="div" @close="$emit('close')" class="relative z-50">
      <TransitionChild
        as="template"
        enter="duration-300 ease-out"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="duration-200 ease-in"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay" />
      </TransitionChild>

      <div class="fixed inset-0 overflow-y-auto">
        <div class="flex min-h-full items-center justify-center p-4">
          <TransitionChild
            as="template"
            enter="duration-300 ease-out"
            enter-from="opacity-0 scale-95"
            enter-to="opacity-100 scale-100"
            leave="duration-200 ease-in"
            leave-from="opacity-100 scale-100"
            leave-to="opacity-0 scale-95"
          >
            <DialogPanel class="set-scope ag-panel w-full max-w-md transform transition-all">
              <div class="ag-head">
                <span class="kick">Data Retention</span>
                <DialogTitle as="h3" class="ttl">
                  Trigger Data Aggregation
                </DialogTitle>
              </div>

              <div class="ag-body">
                <!-- Tier Selection -->
                <div class="ag-field">
                  <AppRadioGroup
                    v-model="selectedTier"
                    label="Aggregation Tier"
                    :options="tiers.map(t => ({ value: t.value, label: t.label, description: t.description }))"
                  />
                </div>

                <!-- Dry Run Option -->
                <div class="setrow">
                  <div>
                    <div class="t">Dry run (simulate only)</div>
                    <div class="d">Test the aggregation without actually modifying data</div>
                  </div>
                  <AppSwitch v-model="dryRun" size="md" />
                </div>

                <!-- Warning Box -->
                <div class="ag-note ag-note--warn">
                  <ExclamationTriangleIcon class="ag-note-icon" />
                  <div class="ag-note-body">
                    <div class="ttl">Important</div>
                    <ul class="ag-note-list txt">
                      <li>Aggregation may take several minutes for large datasets</li>
                      <li>Only one aggregation per tier can run at a time</li>
                      <li v-if="!dryRun">This will permanently aggregate raw data</li>
                    </ul>
                  </div>
                </div>

                <!-- Error Display -->
                <div v-if="error" class="ag-note ag-note--danger">
                  <ExclamationTriangleIcon class="ag-note-icon" />
                  <div class="ag-note-body">
                    <p class="txt">{{ error }}</p>
                  </div>
                </div>

                <!-- Success Display -->
                <div v-if="success" class="ag-note ag-note--ok">
                  <CheckCircleIcon class="ag-note-icon" />
                  <div class="ag-note-body">
                    <div class="ttl">Aggregation Started</div>
                    <div class="ag-note-meta txt">
                      <p>Job ID: {{ jobResult?.job_log?.id }}</p>
                      <p v-if="jobResult?.rows_processed">
                        Processed: {{ jobResult.rows_processed.toLocaleString() }} rows
                      </p>
                      <p v-if="jobResult?.duration_ms">
                        Duration: {{ formatDuration(jobResult.duration_ms) }}
                      </p>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Actions -->
              <div class="ag-btnbar">
                <button
                  @click="$emit('close')"
                  type="button"
                  class="btn btn-ghost btn-sm"
                >
                  {{ success ? 'Close' : 'Cancel' }}
                </button>
                <button
                  v-if="!success"
                  @click="triggerAggregation"
                  :disabled="loading || !selectedTier"
                  class="btn btn-primary btn-sm"
                >
                  <span v-if="loading" class="ag-loading">
                    <svg class="ag-spin" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                    </svg>
                    Running...
                  </span>
                  <span v-else>Start Aggregation</span>
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref } from 'vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import AppRadioGroup from '@/components/ui/AppRadioGroup.vue'
import { ExclamationTriangleIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import { triggerAggregation as triggerAggregationApi, formatDuration } from '../../services/dataRetentionApi'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()

const emit = defineEmits(['close', 'triggered'])

const tiers = [
  {
    value: 'raw',
    label: 'Raw → 1-Minute',
    description: 'Aggregate raw data to 1-minute intervals'
  },
  {
    value: '1min',
    label: 'Raw → 1-Minute',
    description: 'Same as raw tier (backwards compatibility)'
  },
  {
    value: '5min',
    label: '1-Minute → 5-Minute',
    description: 'Aggregate 1-minute data to 5-minute intervals'
  },
  {
    value: 'hourly',
    label: '5-Minute → Hourly',
    description: 'Aggregate 5-minute data to hourly intervals'
  },
  {
    value: 'all',
    label: 'All Tiers',
    description: 'Run all aggregation tiers in sequence'
  }
]

const selectedTier = ref('all')
const dryRun = ref(false)
const loading = ref(false)
const error = ref('')
const success = ref(false)
const jobResult = ref(null)

async function triggerAggregation() {
  if (!selectedTier.value) return

  loading.value = true
  error.value = ''
  success.value = false
  jobResult.value = null

  try {
    const payload = {
      tier: selectedTier.value,
      triggered_by_user: authStore.user?.email || '',
      dry_run: dryRun.value
    }
    const result = await triggerAggregationApi(payload)

    jobResult.value = result
    success.value = true

    // Emit triggered event after 2 seconds to allow user to see result
    setTimeout(() => {
      emit('triggered')
    }, 2000)
  } catch (err) {
    error.value = err.response?.data?.error || err.message || 'Failed to trigger aggregation'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.ag-panel {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 22px;
  box-shadow: 0 18px 50px -12px rgba(0, 0, 0, 0.45);
}

.ag-head {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.ag-body {
  margin-top: 18px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.ag-note {
  display: flex;
  gap: 12px;
  padding: 14px;
  border-radius: 12px;
  border: 1px solid var(--line);
  background: var(--surface-2);
}

.ag-note-icon {
  flex-shrink: 0;
  width: 20px;
  height: 20px;
}

.ag-note-body {
  min-width: 0;
}

.ag-note--warn {
  border-color: rgba(245, 158, 11, 0.3);
  background: rgba(245, 158, 11, 0.08);
}

.ag-note--warn .ag-note-icon {
  color: var(--warn-fg);
}

.ag-note--danger {
  border-color: rgba(244, 63, 94, 0.28);
  background: rgba(244, 63, 94, 0.08);
}

.ag-note--danger .ag-note-icon {
  color: var(--danger-fg);
}

.ag-note--ok {
  border-color: rgba(34, 197, 94, 0.28);
  background: rgba(34, 197, 94, 0.08);
}

.ag-note--ok .ag-note-icon {
  color: var(--ok-fg);
}

.ag-note-list {
  margin-top: 6px;
  padding-left: 18px;
  list-style: disc;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.ag-note-meta {
  margin-top: 6px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.ag-btnbar {
  margin-top: 22px;
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.ag-loading {
  display: inline-flex;
  align-items: center;
}

.ag-spin {
  width: 16px;
  height: 16px;
  margin-right: 8px;
  margin-left: -2px;
  animation: ag-spin 1s linear infinite;
}

@keyframes ag-spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
