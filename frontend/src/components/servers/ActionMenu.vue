<template>
  <Menu as="div" class="relative inline-block text-left">
    <MenuButton class="inline-flex items-center px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 transition-colors">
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
      <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-white dark:bg-gray-800 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
        <div class="py-1">
          <MenuItem v-slot="{ active }">
            <button
              @click="$router.push(`/servers/${serverId}/config`)"
              :class="[
                active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-200',
                'group flex items-center px-4 py-2 text-sm w-full'
              ]"
            >
              <Cog6ToothIcon class="mr-3 h-5 w-5 text-gray-400 group-hover:text-gray-500" />
              Configure Server
            </button>
          </MenuItem>

          <MenuItem v-slot="{ active }">
            <button
              @click="restartServer"
              :class="[
                active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-200',
                'group flex items-center px-4 py-2 text-sm w-full'
              ]"
            >
              <ArrowPathIcon class="mr-3 h-5 w-5 text-gray-400 group-hover:text-gray-500" />
              Restart Services
            </button>
          </MenuItem>

          <MenuItem v-slot="{ active }">
            <button
              @click="viewLogs"
              :class="[
                active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-200',
                'group flex items-center px-4 py-2 text-sm w-full'
              ]"
            >
              <DocumentTextIcon class="mr-3 h-5 w-5 text-gray-400 group-hover:text-gray-500" />
              View Logs
            </button>
          </MenuItem>

          <MenuItem v-slot="{ active }">
            <button
              @click="exportConfig"
              :class="[
                active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-200',
                'group flex items-center px-4 py-2 text-sm w-full'
              ]"
            >
              <ArrowDownTrayIcon class="mr-3 h-5 w-5 text-gray-400 group-hover:text-gray-500" />
              Export Config
            </button>
          </MenuItem>

          <div class="border-t border-gray-100 dark:border-gray-700"></div>

          <MenuItem v-slot="{ active }">
            <button
              @click="deleteServer"
              :class="[
                active ? 'bg-red-50 dark:bg-red-900/20 text-red-700 dark:text-red-400' : 'text-red-600 dark:text-red-400',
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

const props = defineProps<{
  serverId: string
}>()

const router = useRouter()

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

const deleteServer = () => {
  if (confirm(`Are you sure you want to delete server ${props.serverId}?`)) {
    console.log('Delete server:', props.serverId)
    // TODO: Implement delete functionality
  }
}
</script>
