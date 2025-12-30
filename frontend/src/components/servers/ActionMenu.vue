<template>
  <Menu as="div" class="relative inline-block text-left">
    <MenuButton class="inline-flex items-center px-4 py-2 border border-border-primary rounded-lg text-sm font-medium text-text-primary bg-surface-primary hover:bg-surface-secondary focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors">
      Actions
      <ChevronDownIcon class="ml-2 h-4 w-4" />
    </MenuButton>

    <transition
      enter-active-class="transition ease-out duration-100"
      enter-from-class="transform opacity-0 scale-95"
      enter-to-class="transform opacity-100 scale-100"
      leave-active-class="transition ease-in duration-75"
      leave-from-class="transform opacity-100 scale-100"
      leave-to-class="transform opacity-0 scale-95"
    >
      <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface-primary shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
        <div class="py-1">
          <MenuItem v-slot="{ active }">
            <button
              @click="$router.push(`/servers/${serverId}/config`)"
              :class="[
                active ? 'bg-surface-secondary text-text-primary' : 'text-text-primary',
                'group flex items-center px-4 py-2 text-sm w-full'
              ]"
            >
              <Cog6ToothIcon class="mr-3 h-5 w-5 text-text-secondary group-hover:text-text-primary" />
              Configure Server
            </button>
          </MenuItem>

          <MenuItem v-slot="{ active }">
            <button
              @click="restartServer"
              :class="[
                active ? 'bg-surface-secondary text-text-primary' : 'text-text-primary',
                'group flex items-center px-4 py-2 text-sm w-full'
              ]"
            >
              <ArrowPathIcon class="mr-3 h-5 w-5 text-text-secondary group-hover:text-text-primary" />
              Restart Services
            </button>
          </MenuItem>

          <MenuItem v-slot="{ active }">
            <button
              @click="viewLogs"
              :class="[
                active ? 'bg-surface-secondary text-text-primary' : 'text-text-primary',
                'group flex items-center px-4 py-2 text-sm w-full'
              ]"
            >
              <DocumentTextIcon class="mr-3 h-5 w-5 text-text-secondary group-hover:text-text-primary" />
              View Logs
            </button>
          </MenuItem>

          <MenuItem v-slot="{ active }">
            <button
              @click="exportConfig"
              :class="[
                active ? 'bg-surface-secondary text-text-primary' : 'text-text-primary',
                'group flex items-center px-4 py-2 text-sm w-full'
              ]"
            >
              <ArrowDownTrayIcon class="mr-3 h-5 w-5 text-text-secondary group-hover:text-text-primary" />
              Export Config
            </button>
          </MenuItem>

          <div class="border-t border-border-primary"></div>

          <MenuItem v-slot="{ active }">
            <button
              @click="deleteServer"
              :class="[
                active ? 'bg-primary-50 dark:bg-primary-900/20 text-error-700 dark:text-error-400' : 'text-primary-600 dark:text-primary-400',
                'group flex items-center px-4 py-2 text-sm w-full'
              ]"
            >
              <TrashIcon class="mr-3 h-5 w-5" />
              Delete Server
            </button>
          </MenuItem>
        </div>
      </MenuItems>
    </transition>
  </Menu>
</template>

<script setup lang="ts">
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  ChevronDownIcon,
  Cog6ToothIcon,
  ArrowPathIcon,
  DocumentTextIcon,
  ArrowDownTrayIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import { useRouter } from 'vue-router'
import { useDialog } from '@/composables/useDialog'

const props = defineProps<{
  serverId: string
}>()

const router = useRouter()
const { showConfirm } = useDialog()

const restartServer = () => {
  console.log('Restart server:', props.serverId)
  // TODO: Implement restart functionality
}

const viewLogs = () => {
  router.push(`/servers/${props.serverId}/logs`)
}

const exportConfig = () => {
  console.log('Export config:', props.serverId)
  // TODO: Implement export functionality
}

const deleteServer = async () => {
  const confirmed = await showConfirm({
    title: 'Delete Server',
    message: `Are you sure you want to delete server ${props.serverId}?`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return
  console.log('Delete server:', props.serverId)
  // TODO: Implement delete functionality
}
</script>
