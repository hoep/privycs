<template>
  <Menu as="div" class="relative" v-slot="{ close }">
    <MenuButton
      class="flex items-center gap-2 p-2 rounded-md hover:bg-surface-secondary/80 dark:hover:bg-white/10 transition-colors"
    >
      <UserAvatar 
        :first-name="authStore.user?.firstName || authStore.user?.first_name || ''"
        :last-name="authStore.user?.lastName || authStore.user?.last_name || ''"
        :avatar="authStore.user?.avatar || null"
        size="sm"
      />
      <ChevronDownIcon class="h-4 w-4 text-text-secondary" />
    </MenuButton>
    
    <Transition
      enter-active-class="transition ease-out duration-100"
      enter-from-class="transform opacity-0 scale-95"
      enter-to-class="transform opacity-100 scale-100"
      leave-active-class="transition ease-in duration-75"
      leave-from-class="transform opacity-100 scale-100"
      leave-to-class="transform opacity-0 scale-95"
    >
      <MenuItems
        class="absolute right-0 z-50 mt-2 w-56 origin-top-right divide-y divide-border rounded-md bg-surface shadow-lg ring-1 ring-border dark:ring-white/10 focus:outline-none"
      >
        <div class="px-4 py-3">
          <p class="text-sm font-medium text-text">{{ userName }}</p>
          <p class="text-xs text-text-secondary truncate">{{ userEmail }}</p>
        </div>
        
        <div class="py-1">
          <MenuItem v-slot="{ active }">
            <button
              @click="() => { close(); $router.push('/user-settings'); }"
              :class="[
                active ? 'bg-surface-secondary/80 dark:bg-white/5 text-text' : 'text-text-secondary',
                'flex items-center w-full px-4 py-2 text-sm text-left'
              ]"
            >
              <Cog6ToothIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 h-4 w-4']" />
              User Settings
            </button>
          </MenuItem>
          
          <MenuItem v-slot="{ active }">
            <button
              @click="() => { toggleTheme(); close(); }"
              :class="[
                active ? 'bg-surface-secondary/80 dark:bg-white/5 text-text' : 'text-text-secondary',
                'flex items-center w-full px-4 py-2 text-sm text-left'
              ]"
            >
              <MoonIcon v-if="!isDark" :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 h-4 w-4']" />
              <SunIcon v-else :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 h-4 w-4']" />
              {{ isDark ? 'Light Mode' : 'Dark Mode' }}
            </button>
          </MenuItem>
        </div>
        
        <div class="py-1">
          <MenuItem v-slot="{ active }">
            <button
              @click="() => { handleLogout(); close(); }"
              :class="[
                active ? 'bg-red-50 dark:bg-red-900/20 text-red-700 dark:text-red-300' : 'text-red-600 dark:text-red-400',
                'flex items-center w-full px-4 py-2 text-sm text-left'
              ]"
            >
              <ArrowLeftOnRectangleIcon :class="[active ? 'text-red-700 dark:text-red-300' : 'text-red-600 dark:text-red-400', 'mr-3 h-4 w-4']" />
              Sign out
            </button>
          </MenuItem>
        </div>
      </MenuItems>
    </Transition>
  </Menu>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'
import UserAvatar from '@/components/ui/UserAvatar.vue'
import {
  ChevronDownIcon,
  UserIcon,
  Cog6ToothIcon,
  ArrowLeftOnRectangleIcon,
  MoonIcon,
  SunIcon
} from '@heroicons/vue/24/outline'

const router = useRouter()
const authStore = useAuthStore()
const { isDark, toggleTheme } = useTheme()

// User info from auth store with reactive access
const userName = computed(() => {
  const user = authStore.user
  if (!user) return 'User'
  
  // Try different naming conventions (camelCase and snake_case)
  const firstName = user.firstName || user.first_name || ''
  const lastName = user.lastName || user.last_name || ''
  
  if (firstName && lastName) {
    return `${firstName} ${lastName}`
  } else if (firstName) {
    return firstName
  } else if (user.name) {
    return user.name
  } else if (user.username) {
    return user.username
  } else {
    return 'User'
  }
})
const userEmail = computed(() => authStore.user?.email || 'user@example.com')
const userInitials = computed(() => {
  if (!authStore.user) return 'U'
  const names = userName.value.split(' ')
  return names.map(n => n[0]).join('').toUpperCase()
})

// Handle logout using auth store
const handleLogout = async () => {
  try {
    await authStore.logout()
  } catch (error) {
    console.error('Logout failed:', error)
    // Force redirect even if logout API fails
    router.push('/login')
  }
}
</script>