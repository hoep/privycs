<template>
  <div class="space-y-2">
    <label v-if="label" class="block text-[12.5px] font-medium text-[var(--fg-2)] mb-1.5">
      {{ label }}
    </label>

    <Menu as="div" class="relative" @click.stop>
      <MenuButton class="inline-flex w-full justify-between items-center gap-x-1.5 rounded-[10px] border border-[var(--line-2)] bg-[var(--surface-2)] px-3.5 py-2.5 text-sm text-text hover:border-[var(--line-teal)] focus:outline-none focus:border-[var(--teal)] focus:ring-2 focus:ring-[rgba(0,205,171,0.16)]" @click.stop>
        <span class="flex items-center space-x-2">
          <component :is="selectedType.icon" class="h-5 w-5" :class="`text-${selectedType.color}-600 dark:text-${selectedType.color}-400`" />
          <span>{{ selectedType.label }}</span>
        </span>
        <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
      </MenuButton>

      <transition
        enter-active-class="transition ease-out duration-100"
        enter-from-class="transform opacity-0 scale-95"
        enter-to-class="transform opacity-100 scale-100"
        leave-active-class="transition ease-in duration-75"
        leave-from-class="transform opacity-100 scale-100"
        leave-to-class="transform opacity-0 scale-95"
      >
        <MenuItems class="absolute left-0 z-[9999] mt-2 w-full origin-top-left divide-y divide-border rounded-md bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none" @click.stop>
          <div class="py-1" @click.stop>
            <MenuItem v-for="type in peerTypes" :key="type.value" v-slot="{ active, close }">
              <button
                type="button"
                @click.stop="handleSelect(type.value, close)"
                @mousedown.stop
                @mouseup.stop
                :class="[
                  active ? 'bg-surface-secondary text-text' : 'text-text',
                  modelValue === type.value ? 'bg-[rgba(0,205,171,0.08)]' : '',
                  'flex items-center px-4 py-2 text-sm w-full text-left space-x-3'
                ]"
              >
                <component :is="type.icon" class="h-5 w-5 flex-shrink-0" :class="`text-${type.color}-600 dark:text-${type.color}-400`" />
                <div class="flex-1 min-w-0">
                  <p class="font-medium">{{ type.label }}</p>
                  <p class="text-xs text-text-secondary truncate">{{ type.description }}</p>
                </div>
                <CheckIcon v-if="modelValue === type.value" class="h-5 w-5 text-[var(--teal)] flex-shrink-0" />
              </button>
            </MenuItem>
          </div>
        </MenuItems>
      </transition>
    </Menu>

    <!-- Visual Preview -->
    <div v-if="showPreview" class="flex items-center space-x-3 p-3 bg-surface-secondary rounded-lg">
      <PeerAvatar :peer-type="modelValue" size="md" />
      <div>
        <p class="text-sm font-medium text-text">
          {{ selectedType.label }}
        </p>
        <p class="text-xs text-text-secondary">
          {{ selectedType.description }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { computed } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { ChevronDownIcon, CheckIcon } from '@heroicons/vue/24/outline'
import { getSelectablePeerTypes, getPeerType } from '@/utils/peerTypeIcons.js'
import PeerAvatar from './PeerAvatar.vue'

const props = defineProps({
  modelValue: {
    type: String,
    default: 'other'
  },
  label: {
    type: String,
    default: tr('Device Type')
  },
  showPreview: {
    type: Boolean,
    default: true
  }
})

const emit = defineEmits(['update:modelValue'])

const peerTypes = computed(() => getSelectablePeerTypes())

const selectedType = computed(() => getPeerType(props.modelValue))

const handleSelect = (value, close) => {
  emit('update:modelValue', value)
  close()
}
</script>
