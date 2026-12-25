<template>
  <TransitionRoot as="template" :show="true">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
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
              <div class="dlg-head">
                <span class="gi">
                  <ClockIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> STORAGE SNAPSHOTS <span class="br">]</span></span>
                  <DialogTitle as="h3">Configure Snapshot Interval</DialogTitle>
                  <p class="sub">
                    Set how often storage snapshots should be recorded. The worker will automatically adjust without restart.
                  </p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon />
                </button>
              </div>

              <div class="dlg-body">
                <!-- Interval Input -->
                <div>
                  <label for="interval-minutes" class="flabel">
                    Snapshot Interval (minutes)
                  </label>
                  <NumberInput
                    v-model="intervalMinutes"
                    :min="5"
                    :max="1440"
                    :step="5"
                    placeholder="Enter minutes (5-1440)"
                    size="md"
                    :error="!!validationError"
                  />

                  <!-- Validation Error -->
                  <p v-if="validationError" class="fhint fhint-err">
                    {{ validationError }}
                  </p>

                  <!-- Human-Readable Description -->
                  <p v-else-if="intervalMinutes >= 5 && intervalMinutes <= 1440" class="fhint">
                    {{ formatIntervalDescription(intervalMinutes) }}
                  </p>
                </div>

                <!-- Quick Suggestions -->
                <div style="margin-top:18px">
                  <label class="flabel">
                    Quick Suggestions
                  </label>
                  <div style="display:grid;grid-template-columns:repeat(3, 1fr);gap:10px">
                    <button
                      v-for="preset in quickPresets"
                      :key="preset.minutes"
                      @click="intervalMinutes = preset.minutes"
                      type="button"
                      :style="presetStyle(preset.minutes)"
                    >
                      {{ preset.label }}
                    </button>
                  </div>
                </div>

                <!-- Change Reason (Optional) -->
                <div style="margin-top:18px">
                  <label for="change-reason" class="flabel">
                    Change Reason <span class="opt">(optional)</span>
                  </label>
                  <textarea
                    id="change-reason"
                    v-model="changeReason"
                    rows="2"
                    class="inp"
                    placeholder="e.g., Adjusting for production load patterns"
                  ></textarea>
                </div>
              </div>

              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button
                    type="button"
                    @click="$emit('close')"
                    :disabled="applying"
                    class="btn btn-ghost"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    @click="applyInterval"
                    :disabled="!!validationError || applying"
                    :class="['btn', 'btn-primary', (!!validationError || applying) ? 'btn-disabled' : '']"
                  >
                    <ArrowPathIcon v-if="applying" class="animate-spin -ml-1 mr-2 h-4 w-4" />
                    {{ applying ? 'Applying...' : 'Apply Configuration' }}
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
import { ref, computed } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { ClockIcon, ArrowPathIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'
import { updateSnapshotConfig } from '../../services/dataRetentionApi'
import { useToast } from '../../composables/useToast'

const props = defineProps({
  currentInterval: {
    type: Number,
    required: true
  }
})

const emit = defineEmits(['close', 'applied'])

const { showToast } = useToast()
const intervalMinutes = ref(props.currentInterval)
const changeReason = ref('')
const applying = ref(false)

const quickPresets = [
  { minutes: 5, label: tr('5 min') },
  { minutes: 15, label: tr('15 min') },
  { minutes: 30, label: tr('30 min') },
  { minutes: 60, label: tr('1 hour') },
  { minutes: 120, label: tr('2 hours') },
  { minutes: 360, label: tr('6 hours') }
]

// Pure presentation helper — inline style for the preset pills since the
// shared dlg-kit doesn't define a segmented-pill variant. Not business
// logic, just keeps the active/inactive visual in sync with intervalMinutes.
function presetStyle(minutes) {
  const base = 'font-family:var(--sans);font-size:13px;font-weight:600;border-radius:10px;padding:9px 12px;cursor:pointer;transition:.18s;'
  if (intervalMinutes.value === minutes) {
    return base + 'background:rgba(0,205,171,.14);border:1px solid var(--line-teal);color:var(--teal)'
  }
  return base + 'background:var(--surface-2);border:1px solid var(--line-2);color:var(--fg-2)'
}

const validationError = computed(() => {
  if (!intervalMinutes.value) {
    return tr('Interval is required')
  }
  if (intervalMinutes.value < 5) {
    return tr('Minimum interval is 5 minutes')
  }
  if (intervalMinutes.value > 1440) {
    return tr('Maximum interval is 1440 minutes (24 hours)')
  }
  return null
})

function formatIntervalDescription(minutes) {
  if (minutes < 60) {
    return tr('Snapshot recorded every {0} minutes', [minutes])
  } else if (minutes === 60) {
    return tr('Snapshot recorded every hour')
  } else if (minutes < 1440) {
    const hours = Math.floor(minutes / 60)
    const remainingMinutes = minutes % 60
    if (remainingMinutes === 0) {
      return tr('Snapshot recorded every {0} hours', [hours])
    } else {
      return tr('Snapshot recorded every {0}h {1}m', [hours, remainingMinutes])
    }
  } else {
    return tr('Snapshot recorded once per day')
  }
}

async function applyInterval() {
  if (validationError.value || applying.value) return

  applying.value = true
  try {
    const result = await updateSnapshotConfig({
      interval_minutes: intervalMinutes.value,
      updated_by: 'admin',
      change_reason: changeReason.value || `Manual interval change to ${intervalMinutes.value} minutes`
    })

    showToast(tr('Snapshot interval updated to {0} minutes', [intervalMinutes.value]), 'success')
    emit('applied', result)
    emit('close')
  } catch (error) {
    console.error('Failed to update snapshot interval:', error)
    showToast(tr('Failed to update snapshot interval'), 'error')
  } finally {
    applying.value = false
  }
}
</script>
