<template>
  <div class="card overflow-hidden">
    <!-- Header -->
    <div class="px-6 py-4 border-b border-border bg-surface-secondary">
      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <div class="p-2 rounded-lg" :class="iconBgClass">
            <component :is="icon" class="h-6 w-6" :class="iconClass" />
          </div>
          <div>
            <h3 class="text-lg font-semibold text-text">{{ title }}</h3>
            <p class="text-sm text-text-tertiary">{{ description }}</p>
          </div>
        </div>
        <div class="flex items-center space-x-3">
          <!-- Status Badge -->
          <span
            :class="[
              config.enabled
                ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300'
                : 'bg-surface-tertiary text-text-tertiary',
              'inline-flex items-center px-3 py-1 rounded-full text-sm font-medium'
            ]"
          >
            <span
              class="w-2 h-2 mr-2 rounded-full"
              :class="config.enabled ? 'bg-success-500' : 'bg-gray-400'"
            ></span>
            {{ config.enabled ? 'Enabled' : 'Disabled' }}
          </span>
          <!-- Enable/Disable Toggle -->
          <Switch
            v-model="config.enabled"
            :class="[
              config.enabled ? 'bg-success-600' : 'bg-surface-tertiary',
              'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-info-500 focus:ring-offset-2'
            ]"
          >
            <span
              :class="[
                config.enabled ? 'translate-x-5' : 'translate-x-0',
                'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
              ]"
            />
          </Switch>
        </div>
      </div>
    </div>

    <!-- Configuration Form -->
    <div class="p-6 space-y-6" :class="{ 'opacity-50 pointer-events-none': !config.enabled }">
      <!-- Rotation Schedule -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
        <!-- Frequency Dropdown -->
        <div>
          <label class="block text-sm font-medium text-text mb-2">
            Rotation Frequency
          </label>
          <Menu as="div" class="relative">
            <MenuButton class="relative w-full cursor-pointer rounded-lg bg-surface py-2.5 pl-3 pr-10 text-left text-text ring-1 ring-inset ring-border hover:ring-info-500 focus:outline-none focus:ring-2 focus:ring-info-500 transition-all">
              <span class="flex items-center">
                <CalendarDaysIcon class="h-5 w-5 flex-shrink-0 text-text-secondary mr-2" />
                <span class="block truncate capitalize">{{ config.frequency }}</span>
              </span>
              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" aria-hidden="true" />
              </span>
            </MenuButton>
            <transition
              enter-active-class="transition ease-out duration-100"
              enter-from-class="transform opacity-0 scale-95"
              enter-to-class="transform opacity-100 scale-100"
              leave-active-class="transition ease-in duration-75"
              leave-from-class="transform opacity-100 scale-100"
              leave-to-class="transform opacity-0 scale-95"
            >
              <MenuItems class="absolute z-10 mt-1 w-full origin-top-right rounded-lg bg-surface border border-border shadow-lg focus:outline-none">
                <div class="py-1">
                  <MenuItem v-for="freq in frequencyOptions" :key="freq.value" v-slot="{ active }">
                    <button
                      @click="config.frequency = freq.value"
                      :class="[
                        active ? 'bg-surface-secondary text-text' : 'text-text',
                        config.frequency === freq.value ? 'bg-info-50 dark:bg-info-900/20' : '',
                        'flex items-center w-full px-4 py-2 text-sm'
                      ]"
                    >
                      <component :is="freq.icon" class="h-5 w-5 mr-3 text-text-secondary" />
                      {{ freq.label }}
                      <CheckIcon v-if="config.frequency === freq.value" class="ml-auto h-5 w-5 text-info-600" />
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>

        <!-- Retention Days -->
        <div>
          <label class="block text-sm font-medium text-text mb-2">
            Retention (Days)
          </label>
          <div class="relative flex items-center">
            <input
              v-model.number="config.retention_days"
              type="number"
              min="1"
              max="365"
              class="w-full px-3 py-2.5 pr-20 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-info-500 focus:border-info-500 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
            />
            <div class="absolute right-1 flex flex-col">
              <button
                type="button"
                @click="config.retention_days = Math.min(365, (config.retention_days || 0) + 1)"
                class="p-1 hover:bg-surface-secondary rounded transition-colors"
              >
                <ChevronUpIcon class="h-4 w-4 text-text-secondary" />
              </button>
              <button
                type="button"
                @click="config.retention_days = Math.max(1, (config.retention_days || 0) - 1)"
                class="p-1 hover:bg-surface-secondary rounded transition-colors"
              >
                <ChevronDownIcon class="h-4 w-4 text-text-secondary" />
              </button>
            </div>
          </div>
        </div>

        <!-- Max Size -->
        <div>
          <label class="block text-sm font-medium text-text mb-2">
            Max Size (MB)
          </label>
          <div class="relative flex items-center">
            <input
              v-model.number="config.max_size_mb"
              type="number"
              min="1"
              max="10240"
              class="w-full px-3 py-2.5 pr-20 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-info-500 focus:border-info-500 [appearance:textfield] [&::-webkit-outer-spin-button]:appearance-none [&::-webkit-inner-spin-button]:appearance-none"
            />
            <div class="absolute right-1 flex flex-col">
              <button
                type="button"
                @click="config.max_size_mb = Math.min(10240, (config.max_size_mb || 0) + 10)"
                class="p-1 hover:bg-surface-secondary rounded transition-colors"
              >
                <ChevronUpIcon class="h-4 w-4 text-text-secondary" />
              </button>
              <button
                type="button"
                @click="config.max_size_mb = Math.max(1, (config.max_size_mb || 0) - 10)"
                class="p-1 hover:bg-surface-secondary rounded transition-colors"
              >
                <ChevronDownIcon class="h-4 w-4 text-text-secondary" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Compression Options -->
      <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
        <label class="flex items-center space-x-2 cursor-pointer">
          <input
            v-model="config.compress"
            type="checkbox"
            class="w-4 h-4 text-info-600 border-border rounded focus:ring-info-500"
          />
          <span class="text-sm text-text">Compress</span>
        </label>
        <label class="flex items-center space-x-2 cursor-pointer">
          <input
            v-model="config.delay_compress"
            type="checkbox"
            class="w-4 h-4 text-info-600 border-border rounded focus:ring-info-500"
          />
          <span class="text-sm text-text">Delay Compress</span>
        </label>
        <label class="flex items-center space-x-2 cursor-pointer">
          <input
            v-model="config.missingok"
            type="checkbox"
            class="w-4 h-4 text-info-600 border-border rounded focus:ring-info-500"
          />
          <span class="text-sm text-text">Missing OK</span>
        </label>
        <label class="flex items-center space-x-2 cursor-pointer">
          <input
            v-model="config.notifempty"
            type="checkbox"
            class="w-4 h-4 text-info-600 border-border rounded focus:ring-info-500"
          />
          <span class="text-sm text-text">Not If Empty</span>
        </label>
      </div>

      <!-- File Creation Settings -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div>
          <label class="block text-sm font-medium text-text mb-2">
            File Mode
          </label>
          <input
            v-model="config.create_mode"
            type="text"
            placeholder="0640"
            class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-info-500 focus:border-info-500"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-text mb-2">
            Owner
          </label>
          <input
            v-model="config.create_owner"
            type="text"
            placeholder="root"
            class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-info-500 focus:border-info-500"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-text mb-2">
            Group
          </label>
          <input
            v-model="config.create_group"
            type="text"
            placeholder="adm"
            class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-info-500 focus:border-info-500"
          />
        </div>
      </div>

      <!-- Log Paths -->
      <div>
        <label class="block text-sm font-medium text-text mb-2">
          Log Paths
        </label>
        <div class="space-y-2">
          <div
            v-for="(path, index) in config.log_paths"
            :key="index"
            class="flex items-center space-x-2"
          >
            <input
              v-model="config.log_paths[index]"
              type="text"
              class="flex-1 px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-info-500 focus:border-info-500 font-mono text-sm"
            />
            <button
              @click="removePath(index)"
              class="p-2 text-error-500 hover:bg-error-100 dark:hover:bg-error-900/30 rounded-lg transition-colors"
            >
              <TrashIcon class="h-5 w-5" />
            </button>
          </div>
          <button
            @click="addPath"
            class="inline-flex items-center px-3 py-1.5 text-sm font-medium text-info-600 hover:bg-info-50 dark:hover:bg-info-900/30 rounded-lg transition-colors"
          >
            <PlusIcon class="h-4 w-4 mr-1" />
            Add Path
          </button>
        </div>
      </div>

      <!-- Postrotate Command -->
      <div>
        <label class="block text-sm font-medium text-text mb-2">
          Postrotate Command
        </label>
        <input
          v-model="config.postrotate_command"
          type="text"
          placeholder="systemctl reload service 2>/dev/null || true"
          class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text focus:ring-2 focus:ring-info-500 focus:border-info-500 font-mono text-sm"
        />
        <p class="mt-1 text-xs text-text-tertiary">
          Command to run after log rotation (e.g., reload service to release file handles)
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { Switch, Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  TrashIcon,
  PlusIcon,
  ChevronUpDownIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  CheckIcon,
  CalendarDaysIcon,
  CalendarIcon,
  ClockIcon
} from '@heroicons/vue/24/outline'

const props = defineProps({
  modelValue: {
    type: Object,
    required: true
  },
  title: {
    type: String,
    required: true
  },
  description: {
    type: String,
    default: ''
  },
  icon: {
    type: Object,
    required: true
  },
  iconClass: {
    type: String,
    default: 'text-info-600 dark:text-info-400'
  },
  iconBgClass: {
    type: String,
    default: 'bg-info-50 dark:bg-info-900/30'
  }
})

const emit = defineEmits(['update:modelValue'])

// Frequency options for dropdown
const frequencyOptions = [
  { value: 'daily', label: 'Daily', icon: CalendarDaysIcon },
  { value: 'weekly', label: 'Weekly', icon: CalendarIcon },
  { value: 'monthly', label: 'Monthly', icon: ClockIcon }
]

// Two-way binding for config
const config = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

// Path management
const addPath = () => {
  if (!config.value.log_paths) {
    config.value.log_paths = []
  }
  config.value.log_paths.push('')
}

const removePath = (index) => {
  config.value.log_paths.splice(index, 1)
}
</script>
