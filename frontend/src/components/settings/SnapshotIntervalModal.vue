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
            <DialogPanel class="set-scope si-panel relative transform text-left transition-all sm:my-8 sm:w-full sm:max-w-lg">
              <div class="si-head">
                <div class="si-icon">
                  <ClockIcon class="h-5 w-5" aria-hidden="true" />
                </div>
                <div class="si-headtext">
                  <span class="kick">Storage Snapshots</span>
                  <DialogTitle as="h3" class="ttl si-title">
                    Configure Snapshot Interval
                  </DialogTitle>
                </div>
              </div>

              <p class="txt si-lead">
                Set how often storage snapshots should be recorded. The worker will automatically adjust without restart.
              </p>

              <!-- Interval Input -->
              <div class="si-field">
                <label for="interval-minutes" class="fl">
                  Snapshot Interval (minutes)
                </label>
                <NumberInput
                  v-model="intervalMinutes"
                  :min="5"
                  :max="1440"
                  :step="5"
                  placeholder="Enter minutes (5-1440)"
                  size="md"
                  :input-class="validationError ? 'si-inp-error' : ''"
                />

                <!-- Validation Error -->
                <p v-if="validationError" class="fh si-error">
                  {{ validationError }}
                </p>

                <!-- Human-Readable Description -->
                <p v-else-if="intervalMinutes >= 5 && intervalMinutes <= 1440" class="fh">
                  {{ formatIntervalDescription(intervalMinutes) }}
                </p>
              </div>

              <!-- Quick Suggestions -->
              <div class="si-field">
                <label class="fl">
                  Quick Suggestions
                </label>
                <div class="si-presets">
                  <button
                    v-for="preset in quickPresets"
                    :key="preset.minutes"
                    @click="intervalMinutes = preset.minutes"
                    type="button"
                    class="si-preset"
                    :class="{ on: intervalMinutes === preset.minutes }"
                  >
                    {{ preset.label }}
                  </button>
                </div>
              </div>

              <!-- Change Reason (Optional) -->
              <div class="si-field">
                <label for="change-reason" class="fl">
                  Change Reason <span class="opt">(Optional)</span>
                </label>
                <textarea
                  id="change-reason"
                  v-model="changeReason"
                  rows="2"
                  class="inp si-textarea"
                  placeholder="e.g., Adjusting for production load patterns"
                ></textarea>
              </div>

              <div class="si-btnbar">
                <button
                  type="button"
                  @click="$emit('close')"
                  :disabled="applying"
                  class="btn btn-ghost btn-sm"
                >
                  Cancel
                </button>
                <button
                  type="button"
                  @click="applyInterval"
                  :disabled="!!validationError || applying"
                  class="btn btn-primary btn-sm"
                >
                  <ArrowPathIcon v-if="applying" class="animate-spin -ml-1 mr-2 h-5 w-5" />
                  {{ applying ? 'Applying...' : 'Apply Configuration' }}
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
import { ref, computed } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { ClockIcon, ArrowPathIcon } from '@heroicons/vue/24/outline'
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
  { minutes: 5, label: '5 min' },
  { minutes: 15, label: '15 min' },
  { minutes: 30, label: '30 min' },
  { minutes: 60, label: '1 hour' },
  { minutes: 120, label: '2 hours' },
  { minutes: 360, label: '6 hours' }
]

const validationError = computed(() => {
  if (!intervalMinutes.value) {
    return 'Interval is required'
  }
  if (intervalMinutes.value < 5) {
    return 'Minimum interval is 5 minutes'
  }
  if (intervalMinutes.value > 1440) {
    return 'Maximum interval is 1440 minutes (24 hours)'
  }
  return null
})

function formatIntervalDescription(minutes) {
  if (minutes < 60) {
    return `Snapshot recorded every ${minutes} minutes`
  } else if (minutes === 60) {
    return 'Snapshot recorded every hour'
  } else if (minutes < 1440) {
    const hours = Math.floor(minutes / 60)
    const remainingMinutes = minutes % 60
    if (remainingMinutes === 0) {
      return `Snapshot recorded every ${hours} hours`
    } else {
      return `Snapshot recorded every ${hours}h ${remainingMinutes}m`
    }
  } else {
    return 'Snapshot recorded once per day'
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

    showToast(`Snapshot interval updated to ${intervalMinutes.value} minutes`, 'success')
    emit('applied', result)
    emit('close')
  } catch (error) {
    console.error('Failed to update snapshot interval:', error)
    showToast('Failed to update snapshot interval', 'error')
  } finally {
    applying.value = false
  }
}
</script>

<style scoped>
.si-panel {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 22px;
  box-shadow: 0 18px 50px -12px rgba(0, 0, 0, 0.45);
}

.si-head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.si-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  color: var(--teal);
  background: rgba(0, 205, 171, 0.10);
  border: 1px solid var(--line-teal);
}

.si-headtext {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.si-title {
  color: var(--fg);
}

.si-lead {
  margin-top: 14px;
  line-height: 1.5;
}

.si-field {
  margin-top: 18px;
}

:deep(.si-inp-error) {
  border-color: var(--danger-fg) !important;
}

.si-error {
  color: var(--danger-fg);
}

.si-textarea {
  resize: vertical;
  min-height: 64px;
}

/* preset tiles */
.si-presets {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
}

.si-preset {
  font-family: var(--sans);
  font-size: 13px;
  font-weight: 600;
  color: var(--fg-2);
  background: var(--surface-2);
  border: 1px solid var(--line-2);
  border-radius: 10px;
  padding: 9px 12px;
  cursor: pointer;
  transition: .18s;
}

.si-preset:hover {
  border-color: var(--line-teal);
  color: var(--fg);
}

.si-preset.on {
  background: rgba(0, 205, 171, .14);
  border-color: var(--line-teal);
  color: var(--teal);
}

.si-btnbar {
  margin-top: 22px;
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
