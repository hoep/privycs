/**
 * useTheme Composable (Legacy Compatibility Layer - TypeScript)
 *
 * This composable now delegates to the uiTheme.js store for unified theme management.
 * Kept for backward compatibility with components that still import from useTheme.
 *
 * For new code, use useUITheme from @/composables/useUITheme instead.
 */

import { computed, ref } from 'vue'
import { useUIThemeStore } from '@/stores/uiTheme'
import type { UserTheme, Theme, ColorShade } from '@/types/theme'

// Legacy theme state - kept for type compatibility
const currentTheme = ref<UserTheme | null>(null)

// Initialize theme - delegates to uiTheme store
function initTheme() {
  const store = useUIThemeStore()
  store.updateDocumentClass()
  store.applyUIColors()
}

// Toggle between light and dark mode - delegates to uiTheme store
function toggleTheme() {
  const store = useUIThemeStore()
  const newMode = store.effectiveMode === 'dark' ? 'light' : 'dark'
  store.setMode(newMode)
}

// Set a specific theme - for legacy compatibility
function setTheme(theme: UserTheme) {
  const store = useUIThemeStore()
  // Map legacy theme format to new mode
  store.setMode(theme.currentMode)
  currentTheme.value = theme
}

// Update specific color - delegated to uiTheme custom colors
function updateColor(colorName: string, colorValue: string | ColorShade) {
  const store = useUIThemeStore()
  if (typeof colorValue === 'string') {
    store.setCustomColor(colorName, colorValue)
  }
}

// Update typography settings - not directly supported, kept for compatibility
function updateTypography(setting: 'fontFamily' | 'fontSize', type: string, value: string) {
  // Typography updates are not directly supported in uiTheme
  // This function is kept for backward compatibility but is a no-op
  console.warn('[useTheme] updateTypography is deprecated and not supported')
}

// Export composable
export function useTheme() {
  const store = useUIThemeStore()

  return {
    currentTheme: computed(() => currentTheme.value),
    isDark: computed(() => store.effectiveMode === 'dark'),
    initTheme,
    setTheme,
    toggleTheme,
    updateColor,
    updateTypography,
  }
}
