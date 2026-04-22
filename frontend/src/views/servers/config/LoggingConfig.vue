<template>
  <div>
    <div class="card">
      <div class="px-6 py-5 border-b border-border">
        <div class="flex items-center gap-3">
          <div class="p-2 rounded-lg bg-surface-secondary">
            <CommandLineIcon class="h-5 w-5 text-text-secondary" />
          </div>
          <div>
            <h3 class="text-base font-semibold text-text">Agent Logging</h3>
            <p class="text-sm text-text-secondary">Configure log level for agent <span class="font-medium text-text">{{ serverId }}</span></p>
          </div>
        </div>
      </div>

      <div class="px-6 py-6 space-y-6">
        <!-- Log Level -->
        <div>
          <label class="block text-sm font-medium text-text mb-2">Log Level</label>
          <Menu as="div" class="relative">
            <MenuButton class="inline-flex w-full justify-between items-center rounded-lg bg-surface px-4 py-2.5 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover">
              <div class="flex items-center gap-2">
                <span class="inline-flex items-center justify-center w-2 h-2 rounded-full" :class="levelDotClass"></span>
                {{ selectedLevelLabel }}
              </div>
              <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
            </MenuButton>
            <transition
              enter-active-class="transition ease-out duration-100"
              enter-from-class="transform opacity-0 scale-95"
              enter-to-class="transform opacity-100 scale-100"
              leave-active-class="transition ease-in duration-75"
              leave-from-class="transform opacity-100 scale-100"
              leave-to-class="transform opacity-0 scale-95"
            >
              <MenuItems class="absolute z-10 mt-1 w-full origin-top rounded-lg bg-surface border border-border shadow-lg ring-1 ring-black/5 focus:outline-none">
                <div class="py-1">
                  <MenuItem v-for="opt in logLevels" :key="opt.value" v-slot="{ active }">
                    <button
                      @click="config.level = opt.value"
                      :class="[
                        active ? 'bg-surface-hover' : '',
                        config.level === opt.value ? 'text-primary-600 dark:text-primary-400' : 'text-text',
                        'group flex w-full items-center gap-3 px-4 py-2.5 text-sm'
                      ]"
                    >
                      <span class="inline-flex items-center justify-center w-2 h-2 rounded-full" :class="opt.dot"></span>
                      <div class="text-left">
                        <div class="font-medium">{{ opt.label }}</div>
                        <div class="text-xs text-text-tertiary">{{ opt.desc }}</div>
                      </div>
                      <CheckIcon v-if="config.level === opt.value" class="ml-auto h-4 w-4 text-primary-600" />
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>

        <!-- Remote Logging -->
        <div>
          <SwitchGroup>
            <div class="flex items-center justify-between">
              <div>
                <SwitchLabel class="text-sm font-medium text-text">Remote Logging</SwitchLabel>
                <p class="text-sm text-text-secondary">Stream agent logs to gateway in real-time (visible under Logs tab)</p>
              </div>
              <Switch
                v-model="config.enableRemote"
                :class="config.enableRemote ? 'bg-primary-600' : 'bg-surface-tertiary'"
                class="relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 focus:ring-offset-background"
              >
                <span
                  :class="config.enableRemote ? 'translate-x-5' : 'translate-x-0'"
                  class="pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out"
                />
              </Switch>
            </div>
          </SwitchGroup>
        </div>
      </div>

      <!-- Save -->
      <div class="flex items-center justify-end gap-3 border-t border-border px-6 py-4">
        <Transition
          enter-active-class="transition ease-out duration-200"
          enter-from-class="opacity-0"
          enter-to-class="opacity-100"
          leave-active-class="transition ease-in duration-150"
          leave-from-class="opacity-100"
          leave-to-class="opacity-0"
        >
          <span v-if="saved" class="text-sm text-success-600 dark:text-success-400">Applied to agent</span>
        </Transition>
        <button
          @click="save"
          :disabled="saving"
          class="inline-flex items-center gap-2 rounded-lg bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50 transition-colors"
        >
          <ArrowPathIcon v-if="saving" class="h-4 w-4 animate-spin" />
          Apply to Agent
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Menu, MenuButton, MenuItems, MenuItem, Switch, SwitchGroup, SwitchLabel } from '@headlessui/vue'
import { ChevronUpDownIcon, CheckIcon, CommandLineIcon, ArrowPathIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

const props = defineProps({
  serverId: { type: String, required: true }
})

const config = ref({
  level: 'info',
  enableRemote: true
})
const saving = ref(false)
const saved = ref(false)
const loading = ref(true)

onMounted(async () => {
  try {
    const data = await apiRequest(`/api/v1/admin/agent/log-config?agent_id=${props.serverId}`)
    if (data) {
      config.value.level = data.global_level || 'info'
      config.value.enableRemote = data.enable_remote_logging !== false
    }
  } catch (e) {
    console.error('Failed to load log config:', e)
  } finally {
    loading.value = false
  }
})

const logLevels = [
  { value: 'debug', label: 'Debug', desc: 'All messages including verbose diagnostics', dot: 'bg-text-tertiary' },
  { value: 'info', label: 'Info', desc: 'Normal operations and status changes', dot: 'bg-info-500' },
  { value: 'warning', label: 'Warning', desc: 'Potential issues that need attention', dot: 'bg-warning-500' },
  { value: 'error', label: 'Error', desc: 'Failures and critical errors only', dot: 'bg-error-500' },
]

const selectedLevelLabel = computed(() => {
  const opt = logLevels.find(l => l.value === config.value.level)
  return opt ? opt.label : 'Debug'
})

const levelDotClass = computed(() => {
  const opt = logLevels.find(l => l.value === config.value.level)
  return opt ? opt.dot : 'bg-info-500'
})

async function save() {
  saving.value = true
  saved.value = false
  try {
    await apiRequest('/api/v1/admin/agent/log-config', {
      method: 'POST',
      body: JSON.stringify({
        agent_id: props.serverId,
        global_level: config.value.level,
        enable_remote_logging: config.value.enableRemote
      })
    })
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
  } catch (e) {
    console.error('Failed to apply log config:', e)
  } finally {
    saving.value = false
  }
}
</script>
