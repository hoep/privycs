<template>
  <div class="bg-surface rounded-xl shadow-sm border border-border p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-text">Digital Twin Autosync</h2>
      <p class="mt-2 text-sm text-text-secondary">
        Tune how a managed clone interface stays converged with its source. Event-driven sync is primary;
        the backstop is a periodic stale-only safety-net. Changes apply within a few seconds (hot-tunable).
      </p>
    </div>

    <div v-if="message" :class="[
      'mb-6 rounded-lg px-4 py-3 text-sm',
      messageType === 'success' ? 'bg-success-50 text-success-800 dark:bg-success-900/20 dark:text-success-300' :
      messageType === 'error' ? 'bg-error-50 text-error-800 dark:bg-error-900/20 dark:text-error-300' :
      'bg-warning-50 text-warning-800 dark:bg-warning-900/20 dark:text-warning-300'
    ]">
      {{ message }}
    </div>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <ArrowPathIcon class="h-8 w-8 animate-spin text-text-tertiary" />
    </div>

    <div v-else class="space-y-8">
      <!-- Event Engine -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <BoltIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Event Engine</h3>
              <p class="text-sm text-text-secondary">Add/update changes propagate source to clone, debounced</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-5">
          <div class="flex items-center justify-between">
            <div>
              <label class="block text-sm font-medium text-text">Enable Event Autosync</label>
              <p class="mt-1 text-sm text-text-secondary">Master switch. Off = no source to clone event propagation</p>
            </div>
            <button @click="config.autosync_enabled = !config.autosync_enabled" type="button"
              :class="[config.autosync_enabled ? 'bg-primary-600' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
              <span :class="[config.autosync_enabled ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
            </button>
          </div>

          <div v-if="config.autosync_enabled">
            <label class="block text-sm font-medium text-text mb-2">Debounce Window</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.event_debounce_s }} s
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-36 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="opt in [2, 5, 10, 15, 30, 60]" :key="opt" v-slot="{ active }">
                      <button @click="config.event_debounce_s = opt"
                        :class="[active ? 'bg-surface-hover' : '', config.event_debounce_s === opt ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ opt }} s
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">Coalesces mutation bursts (e.g. a bulk import) into one reconcile. Minimum 2 s</p>
          </div>
        </div>
      </section>

      <!-- Backstop Worker -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <ArrowPathRoundedSquareIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Backstop Worker</h3>
              <p class="text-sm text-text-secondary">Periodic safety-net for twins the event path missed (add/update + flag only)</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-5">
          <div class="flex items-center justify-between">
            <div>
              <label class="block text-sm font-medium text-text">Enable Backstop</label>
              <p class="mt-1 text-sm text-text-secondary">Re-reconciles stale autosync twins on a timer</p>
            </div>
            <button @click="config.backstop_enabled = !config.backstop_enabled" type="button"
              :class="[config.backstop_enabled ? 'bg-primary-600' : 'bg-surface-secondary', 'relative inline-flex h-6 w-11 items-center rounded-full transition-colors']">
              <span :class="[config.backstop_enabled ? 'translate-x-5' : 'translate-x-0', 'inline-block h-5 w-5 transform rounded-full bg-white shadow transition-transform']" />
            </button>
          </div>

          <div v-if="config.backstop_enabled">
            <label class="block text-sm font-medium text-text mb-2">Reconcile Interval</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.backstop_interval_min }} min
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-36 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="opt in [5, 10, 15, 30, 60]" :key="opt" v-slot="{ active }">
                      <button @click="config.backstop_interval_min = opt"
                        :class="[active ? 'bg-surface-hover' : '', config.backstop_interval_min === opt ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ opt }} min
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">Twins reconciled by the event engine within this window are treated as fresh and skipped. Minimum 5 min</p>
          </div>

          <div v-if="config.backstop_enabled">
            <label class="block text-sm font-medium text-text mb-2">Max Twins Per Tick</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.max_per_tick }}
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-36 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="opt in [1, 5, 10, 25, 50, 100]" :key="opt" v-slot="{ active }">
                      <button @click="config.max_per_tick = opt"
                        :class="[active ? 'bg-surface-hover' : '', config.max_per_tick === opt ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ opt }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">Bounds load: at most this many stale twins reconciled per tick</p>
          </div>
        </div>
      </section>

      <!-- Delete Propagation (provisioned) -->
      <section class="bg-surface shadow rounded-lg">
        <div class="px-6 py-5 border-b border-border">
          <div class="flex items-center space-x-3">
            <div class="flex-shrink-0 w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <ShieldExclamationIcon class="h-5 w-5 text-white" />
            </div>
            <div>
              <h3 class="text-lg font-medium text-text">Delete Propagation</h3>
              <p class="text-sm text-text-secondary">Provisioned setting for a future increment</p>
            </div>
          </div>
        </div>
        <div class="px-6 py-5 space-y-5">
          <div class="rounded-lg px-4 py-3 text-sm bg-warning-50 text-warning-800 dark:bg-warning-900/20 dark:text-warning-300">
            Source deletions are not yet propagated. Clone-only entities are detected and flagged as drift,
            never auto-removed. This setting is stored for the upcoming, test-backed delete-propagation increment.
          </div>
          <div>
            <label class="block text-sm font-medium text-text mb-2">Delete Confirm Passes</label>
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
                {{ config.delete_confirm_passes }}
                <ChevronDownIcon class="-mr-1 h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
                <MenuItems class="absolute left-0 z-10 mt-1 w-36 origin-top-left rounded-md bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-for="opt in [1, 2, 3]" :key="opt" v-slot="{ active }">
                      <button @click="config.delete_confirm_passes = opt"
                        :class="[active ? 'bg-surface-hover' : '', config.delete_confirm_passes === opt ? 'text-primary-600 font-medium' : 'text-text', 'block px-3 py-2 text-sm w-full text-left']">
                        {{ opt }}
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>
            <p class="mt-1 text-xs text-text-tertiary">How many consecutive ticks must agree before a clone-only entity is deleted (once delete propagation ships)</p>
          </div>
        </div>
      </section>

      <div class="flex items-center justify-end space-x-4 pt-4">
        <button
          @click="saveSettings"
          :disabled="saving"
          class="inline-flex items-center px-4 py-2 border border-transparent rounded-lg shadow-sm text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <span v-if="saving">Saving...</span>
          <span v-else>Save Settings</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import {
  BoltIcon,
  ArrowPathRoundedSquareIcon,
  ShieldExclamationIcon,
  ArrowPathIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'

const loading = ref(true)
const saving = ref(false)
const message = ref('')
const messageType = ref('success')

const config = ref({
  autosync_enabled: true,
  backstop_enabled: true,
  backstop_interval_min: 15,
  event_debounce_s: 10,
  max_per_tick: 25,
  delete_confirm_passes: 2
})

function showMessage(text, type = 'success', duration = 5000) {
  message.value = text
  messageType.value = type
  if (duration > 0) {
    setTimeout(() => { message.value = '' }, duration)
  }
}

async function loadConfig() {
  loading.value = true
  try {
    const response = await apiRequest('/api/v1/interfaces/twin/settings', { method: 'GET' })
    if (response.success) {
      config.value = { ...config.value, ...response.settings }
    } else {
      showMessage('Failed to load digital twin settings', 'error')
    }
  } catch (error) {
    showMessage(error.message || 'Failed to load settings', 'error')
  } finally {
    loading.value = false
  }
}

async function saveSettings() {
  saving.value = true
  try {
    const response = await apiRequest('/api/v1/interfaces/twin/settings', {
      method: 'PUT',
      data: {
        autosync_enabled: config.value.autosync_enabled,
        backstop_enabled: config.value.backstop_enabled,
        backstop_interval_min: config.value.backstop_interval_min,
        event_debounce_s: config.value.event_debounce_s,
        max_per_tick: config.value.max_per_tick,
        delete_confirm_passes: config.value.delete_confirm_passes
      }
    })
    if (response.success) {
      // Echo back the effective (clamped + env-applied) values so the UI
      // shows exactly what the engine and worker act on.
      config.value = { ...config.value, ...response.settings }
      showMessage('Digital twin settings saved')
    } else {
      showMessage(response.message || 'Failed to save settings', 'error')
    }
  } catch (error) {
    showMessage(error.message || 'Failed to save settings', 'error')
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  loadConfig()
})
</script>
