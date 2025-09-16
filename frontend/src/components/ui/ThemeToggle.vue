<template>
  <button
    @click="toggleTheme"
    :class="[
      'flex items-center justify-center p-2 rounded-md transition-colors duration-200',
      collapsed ? 'w-10 h-10' : 'w-full px-3 py-2',
      isDark 
        ? 'text-gray-300 hover:text-white hover:bg-gray-700 focus:bg-gray-700' 
        : 'text-gray-600 hover:text-gray-900 hover:bg-gray-100 focus:bg-gray-100'
    ]"
    :title="isDark ? 'Switch to Light Mode' : 'Switch to Dark Mode'"
  >
    <SunIcon v-if="isDark" :class="['flex-shrink-0', collapsed ? 'h-5 w-5' : 'h-5 w-5']" />
    <MoonIcon v-else :class="['flex-shrink-0', collapsed ? 'h-5 w-5' : 'h-5 w-5']" />
    
    <Transition name="fade">
      <span v-if="!collapsed" class="ml-3 text-sm font-medium">
        {{ isDark ? 'Light Mode' : 'Dark Mode' }}
      </span>
    </Transition>
  </button>
</template>

<script setup>
import { SunIcon, MoonIcon } from '@heroicons/vue/24/outline'
import { useTheme } from '@/composables/useTheme'

defineProps({
  collapsed: {
    type: Boolean,
    default: false
  }
})

const { isDark, toggleTheme } = useTheme()
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease-in-out;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>