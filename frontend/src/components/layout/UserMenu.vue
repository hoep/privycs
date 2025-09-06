<template>
  <Menu as="div" class="relative">
    <MenuButton
      class="flex items-center gap-2 p-2 rounded-md hover:bg-surface-secondary transition-colors"
    >
      <div class="h-8 w-8 rounded-full bg-primary-500 flex items-center justify-center">
        <span class="text-sm font-medium text-white">
          {{ userInitials }}
        </span>
      </div>
      <ChevronDownIcon class="h-4 w-4 text-text-secondary" />
    </MenuButton>
    
    <Transition
      enter-active-class="transition duration-100 ease-out"
      enter-from-class="transform scale-95 opacity-0"
      enter-to-class="transform scale-100 opacity-100"
      leave-active-class="transition duration-75 ease-in"
      leave-from-class="transform scale-100 opacity-100"
      leave-to-class="transform scale-95 opacity-0"
    >
      <MenuItems
        class="absolute right-0 mt-2 w-56 origin-top-right rounded-md bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none z-50"
      >
        <div class="px-4 py-3 border-b border-border">
          <p class="text-sm font-medium text-text">{{ userName }}</p>
          <p class="text-xs text-text-secondary truncate">{{ userEmail }}</p>
        </div>
        
        <div class="py-1">
          <MenuItem v-slot="{ active }">
            <router-link
              to="/profile"
              :class="[
                active ? 'bg-surface-secondary' : '',
                'flex items-center px-4 py-2 text-sm text-text'
              ]"
            >
              <UserIcon class="mr-3 h-4 w-4 text-text-secondary" />
              Your Profile
            </router-link>
          </MenuItem>
          
          <MenuItem v-slot="{ active }">
            <router-link
              to="/settings"
              :class="[
                active ? 'bg-surface-secondary' : '',
                'flex items-center px-4 py-2 text-sm text-text'
              ]"
            >
              <Cog6ToothIcon class="mr-3 h-4 w-4 text-text-secondary" />
              Settings
            </router-link>
          </MenuItem>
          
          <MenuItem v-slot="{ active }">
            <button
              @click="toggleTheme"
              :class="[
                active ? 'bg-surface-secondary' : '',
                'flex items-center w-full px-4 py-2 text-sm text-text text-left'
              ]"
            >
              <MoonIcon v-if="!isDark" class="mr-3 h-4 w-4 text-text-secondary" />
              <SunIcon v-else class="mr-3 h-4 w-4 text-text-secondary" />
              {{ isDark ? 'Light Mode' : 'Dark Mode' }}
            </button>
          </MenuItem>
        </div>
        
        <div class="border-t border-border py-1">
          <MenuItem v-slot="{ active }">
            <button
              @click="handleLogout"
              :class="[
                active ? 'bg-surface-secondary' : '',
                'flex items-center w-full px-4 py-2 text-sm text-danger-600 text-left'
              ]"
            >
              <ArrowLeftOnRectangleIcon class="mr-3 h-4 w-4" />
              Sign out
            </button>
          </MenuItem>
        </div>
      </MenuItems>
    </Transition>
  </Menu>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'
import {
  ChevronDownIcon,
  UserIcon,
  Cog6ToothIcon,
  SwatchIcon,
  ArrowLeftOnRectangleIcon,
  MoonIcon,
  SunIcon
} from '@heroicons/vue/24/outline'

const router = useRouter()
const authStore = useAuthStore()
const { isDark, toggleTheme } = useTheme()

// User info from auth store
const user = authStore.user
const userName = computed(() => {
  if (!user) return 'Guest'
  return `${user.firstName} ${user.lastName}`
})
const userEmail = computed(() => user?.email || 'guest@example.com')
const userInitials = computed(() => {
  if (!user) return 'G'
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