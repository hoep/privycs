/**
 * useChartTheme Composable
 *
 * Provides reactive chart theme integration for Vue components.
 * Automatically handles dark mode detection and theme switching.
 *
 * Usage:
 *   const { currentTheme, themeColors } = useChartTheme()
 *   <v-chart :theme="currentTheme" ... />
 */

import { computed, onMounted, onUnmounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useChartThemeStore } from '@/stores/chartTheme'
import { getThemeName, getThemeColors } from '@/utils/echarts-theme'

export function useChartTheme() {
  const store = useChartThemeStore()
  const { activeThemeId, isDarkMode, activeTheme, colors, semanticColors, customColors } = storeToRefs(store)

  // Current ECharts theme name (e.g., 'wonderland-dark')
  const currentTheme = computed(() => {
    return getThemeName(activeThemeId.value, isDarkMode.value)
  })

  // Current theme colors array
  const themeColors = computed(() => {
    return getThemeColors(activeThemeId.value)
  })

  // Setup dark mode observer on mount
  onMounted(() => {
    store.setupDarkModeObserver()
  })

  // Cleanup on unmount (optional, store handles this globally)
  onUnmounted(() => {
    // Store manages its own observer lifecycle
  })

  return {
    // Reactive state
    currentTheme,
    themeColors,
    isDarkMode,
    activeThemeId,
    activeTheme,

    // Store colors (reactive)
    colors,

    // Semantic colors (theme-driven success/error/warning/info)
    semanticColors,

    // Custom colors (for custom theme)
    customColors,

    // Actions
    setTheme: store.setTheme,
    nextTheme: store.nextTheme,
    getAllThemes: store.getAllThemes,
    applyThemeColors: store.applyThemeColors,

    // Custom color actions
    setCustomColor: store.setCustomColor,
    setCustomColors: store.setCustomColors,
    getCustomColors: store.getCustomColors,
    resetCustomColors: store.resetCustomColors,

    // User theme management
    createTheme: store.createTheme,
    updateUserTheme: store.updateUserTheme,
    deleteUserTheme: store.deleteUserTheme,
    isUserTheme: store.isUserTheme,
    getUserThemes: store.getUserThemes,

    // Server sync
    syncFromServer: store.syncFromServer,

    // Theme constants
    CHART_THEMES: store.CHART_THEMES
  }
}

export default useChartTheme
