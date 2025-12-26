/**
 * useTheme Composable (Legacy Compatibility Layer)
 *
 * This composable now delegates to the uiTheme.js store for unified theme management.
 * Kept for backward compatibility with components that still import from useTheme.
 *
 * For new code, use useUITheme from @/composables/useUITheme instead.
 */

import { computed } from 'vue'
import { useUIThemeStore } from '@/stores/uiTheme'

export function useTheme() {
  const store = useUIThemeStore()

  // Computed: is dark mode active
  const isDark = computed(() => store.effectiveMode === 'dark')

  // Current theme as string ('dark' or 'light')
  const currentTheme = computed(() => store.effectiveMode)

  // Toggle between dark and light mode
  const toggleTheme = () => {
    const newMode = store.effectiveMode === 'dark' ? 'light' : 'dark'
    store.setMode(newMode)
  }

  // Set theme explicitly ('dark' or 'light')
  const setTheme = (theme) => {
    if (theme === 'dark' || theme === 'light') {
      store.setMode(theme)
    }
  }

  // Initialize theme (now a no-op since uiTheme.js handles initialization)
  const initializeTheme = () => {
    // uiTheme.js store initializes itself on creation
    // This function is kept for backward compatibility but does nothing
    store.updateDocumentClass()
    store.applyUIColors()
  }

  return {
    isDark,
    currentTheme,
    toggleTheme,
    setTheme,
    initializeTheme
  }
}

export default useTheme
