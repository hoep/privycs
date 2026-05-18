<template>
  <Menu as="span" class="relative inline-block ml-2 align-middle">
    <MenuButton
      :title="iface.twin_role === 'clone' ? 'Managed twin clone' : 'Twin source'"
      class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium bg-primary-50 text-primary-700 ring-1 ring-inset ring-primary-600/20 dark:bg-primary-900/20 dark:text-primary-300 hover:bg-primary-100 dark:hover:bg-primary-900/40 transition-colors">
      <ArrowsRightLeftIcon class="h-3 w-3 mr-1" />twin {{ iface.twin_role }}
      <span
        :class="[
          'ml-1 inline-block h-1.5 w-1.5 rounded-full',
          iface.twin_autosync ? 'bg-success-500' : 'bg-text-tertiary/40'
        ]"
        :title="iface.twin_autosync ? 'autosync on' : 'autosync off'"
      />
    </MenuButton>
    <transition
      enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100"
      leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
      <MenuItems class="absolute left-0 z-20 mt-1 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg focus:outline-none">
        <div class="py-1">
          <MenuItem v-slot="{ active }">
            <button type="button" @click="$emit('open', iface)"
              :class="[active ? 'bg-surface-tertiary' : '', 'flex w-full items-center px-3 py-2 text-sm text-text']">
              <ArrowsRightLeftIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-4']" />
              Open Gap Analyzer
            </button>
          </MenuItem>
        </div>
        <div class="py-1">
          <MenuItem v-slot="{ active }">
            <button type="button" @click="$emit('toggle-autosync', iface)"
              :class="[active ? 'bg-surface-tertiary' : '', 'flex w-full items-center px-3 py-2 text-sm text-text']">
              <BoltIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-4']" />
              {{ iface.twin_autosync ? 'Disable autosync' : 'Enable autosync' }}
            </button>
          </MenuItem>
        </div>
        <div class="py-1">
          <MenuItem v-slot="{ active }">
            <button type="button" @click="$emit('unlink', iface)"
              :class="[active ? 'bg-error-50 dark:bg-error-900/20' : '', 'flex w-full items-center px-3 py-2 text-sm text-error-700 dark:text-error-300']">
              <LinkSlashIcon class="mr-3 size-4" />
              Unlink twin (keep clone)
            </button>
          </MenuItem>
        </div>
      </MenuItems>
    </transition>
  </Menu>
</template>

<script setup>
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { ArrowsRightLeftIcon, BoltIcon, LinkSlashIcon } from '@heroicons/vue/24/outline'

defineProps({ iface: { type: Object, required: true } })
defineEmits(['open', 'toggle-autosync', 'unlink'])
</script>
