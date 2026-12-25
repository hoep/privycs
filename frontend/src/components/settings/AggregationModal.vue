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
        <div class="fixed inset-0 bg-overlay transition-opacity" />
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
            <DialogPanel class="dlg dlg--sm">
              <div class="dlg-head">
                <span class="gi">
                  <ArchiveBoxIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> DATA RETENTION <span class="br">]</span></span>
                  <DialogTitle as="h3">Trigger Data Aggregation</DialogTitle>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon />
                </button>
              </div>

              <div class="dlg-body">
                <!-- Tier Selection -->
                <div class="flabel" style="margin-bottom:12px">Aggregation Tier</div>
                <div class="opt-col">
                  <div
                    v-for="tier in tiers"
                    :key="tier.value"
                    :class="['ocard', selectedTier === tier.value ? 'sel' : '']"
                    @click="selectedTier = tier.value"
                  >
                    <span class="radio"></span>
                    <h4>{{ tier.label }}</h4>
                    <p>{{ tier.description }}</p>
                  </div>
                </div>

                <!-- Dry Run Option -->
                <div style="margin-top:16px;display:flex;align-items:center;justify-content:space-between;gap:16px;padding:14px 16px;border:1px solid var(--line-2);border-radius:13px;background:var(--surface-2)">
                  <div>
                    <div class="flabel" style="margin-bottom:4px">Dry run (simulate only)</div>
                    <div class="fhint" style="margin-top:0">Test the aggregation without actually modifying data</div>
                  </div>
                  <button
                    type="button"
                    role="switch"
                    :aria-checked="dryRun"
                    :class="['tg', dryRun ? 'on' : '']"
                    @click="dryRun = !dryRun"
                  ></button>
                </div>

                <!-- Warning Box -->
                <div style="margin-top:16px;display:flex;gap:12px;padding:14px 16px;border-radius:13px;border:1px solid rgba(245,158,11,.3);background:rgba(245,158,11,.08)">
                  <ExclamationTriangleIcon style="flex-shrink:0;width:20px;height:20px;color:var(--warn-fg)" />
                  <div style="min-width:0;font-size:12.5px;color:var(--fg-2)">
                    <div class="sec-t" style="font-size:13px;margin:0 0 6px">Important</div>
                    <ul style="margin:0;padding-left:18px;list-style:disc;display:flex;flex-direction:column;gap:4px">
                      <li>Aggregation may take several minutes for large datasets</li>
                      <li>Only one aggregation per tier can run at a time</li>
                      <li v-if="!dryRun">This will permanently aggregate raw data</li>
                    </ul>
                  </div>
                </div>

                <!-- Error Display -->
                <div v-if="error" style="margin-top:16px;display:flex;gap:12px;padding:14px 16px;border-radius:13px;border:1px solid rgba(244,63,94,.28);background:rgba(244,63,94,.08)">
                  <ExclamationTriangleIcon style="flex-shrink:0;width:20px;height:20px;color:var(--danger-fg)" />
                  <div style="min-width:0">
                    <p class="fhint" style="margin-top:0;color:var(--danger-fg)">{{ error }}</p>
                  </div>
                </div>

                <!-- Success Display -->
                <div v-if="success" style="margin-top:16px;display:flex;gap:12px;padding:14px 16px;border-radius:13px;border:1px solid rgba(34,197,94,.28);background:rgba(34,197,94,.08)">
                  <CheckCircleIcon style="flex-shrink:0;width:20px;height:20px;color:var(--ok-fg)" />
                  <div style="min-width:0;font-size:12.5px;color:var(--fg-2)">
                    <div class="sec-t" style="font-size:13px;margin:0 0 6px">Aggregation Started</div>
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

              <!-- Actions -->
              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button
                    @click="$emit('close')"
                    type="button"
                    class="btn btn-ghost"
                  >
                    {{ success ? 'Close' : 'Cancel' }}
                  </button>
                  <button
                    v-if="!success"
                    @click="triggerAggregation"
                    :disabled="loading || !selectedTier"
                    :class="['btn', 'btn-primary', (loading || !selectedTier) ? 'btn-disabled' : '']"
                  >
                    <span v-if="loading" class="inline-flex items-center">
                      <svg class="animate-spin -ml-1 mr-2 h-4 w-4" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                      </svg>
                      Running...
                    </span>
                    <span v-else>Start Aggregation</span>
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
import { tr } from '@/i18n'
import { ref } from 'vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { ArchiveBoxIcon, ExclamationTriangleIcon, CheckCircleIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { triggerAggregation as triggerAggregationApi, formatDuration } from '../../services/dataRetentionApi'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()

const emit = defineEmits(['close', 'triggered'])

const tiers = [
  {
    value: 'raw',
    label: tr('Raw → 1-Minute'),
    description: tr('Aggregate raw data to 1-minute intervals')
  },
  {
    value: '1min',
    label: tr('Raw → 1-Minute'),
    description: tr('Same as raw tier (backwards compatibility)')
  },
  {
    value: '5min',
    label: tr('1-Minute → 5-Minute'),
    description: tr('Aggregate 1-minute data to 5-minute intervals')
  },
  {
    value: 'hourly',
    label: tr('5-Minute → Hourly'),
    description: tr('Aggregate 5-minute data to hourly intervals')
  },
  {
    value: 'all',
    label: tr('All Tiers'),
    description: tr('Run all aggregation tiers in sequence')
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
    error.value = err.response?.data?.error || err.message || tr('Failed to trigger aggregation')
  } finally {
    loading.value = false
  }
}
</script>
