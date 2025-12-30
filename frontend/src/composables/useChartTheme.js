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

  // Tooltip colors - reads from CSS variables for theme consistency
  // Uses getComputedStyle to get actual theme colors at runtime
  const tooltipColors = computed(() => {
    // Trigger reactivity on dark mode and theme changes
    const isCurrentlyDark = isDarkMode.value
    const _themeId = activeThemeId.value

    // Read CSS variables from document root
    const root = typeof document !== 'undefined' ? document.documentElement : null
    const getVar = (varName, fallback) => {
      if (!root) return fallback
      const value = getComputedStyle(root).getPropertyValue(varName).trim()
      return value || fallback
    }

    // Get colors from CSS variables - use HEX format variables (--ui-*) for ECharts
    // These are set by uiTheme.js applyUIColors() with theme-specific values
    const tooltipBg = getVar('--ui-tooltip', '#374151')
    const borderColor = getVar('--ui-border', '#4b5563')

    // Text colors: Tooltip background now matches theme mode
    // - Light mode: light tooltip bg + dark text (textPrimary)
    // - Dark mode: dark tooltip bg + light text (textPrimary)
    // Both modes use their primary text color since tooltip bg matches mode
    const textColor = getVar('--ui-text-primary', isCurrentlyDark ? '#f3f4f6' : '#111827')
    const textSecondary = getVar('--ui-text-secondary', isCurrentlyDark ? '#d1d5db' : '#374151')
    const textTertiary = getVar('--ui-text-tertiary', isCurrentlyDark ? '#9ca3af' : '#6b7280')

    return {
      // Tooltip background with transparency
      backgroundColor: tooltipBg.startsWith('rgb') ? tooltipBg : `${tooltipBg}f2`,
      // Tooltip border
      borderColor: borderColor,
      // Tooltip text color (light on dark tooltip)
      textColor: textColor,
      // Secondary text (labels, timestamps)
      textSecondary: textSecondary,
      // Grid/axis line colors
      axisLineColor: borderColor,
      // Split line colors (dashed grid lines)
      splitLineColor: borderColor,
      // Axis label text color
      axisLabelColor: textTertiary
    }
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
    tooltipColors,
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
