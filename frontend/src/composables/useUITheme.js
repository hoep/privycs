/**
 * useUITheme Composable
 *
 * Provides reactive UI theme integration for Vue components.
 * Manages background colors for layout elements (sidebar, cards, etc.)
 *
 * Usage:
 *   const { activeTheme, setMode, setTheme } = useUITheme()
 */

import { computed, onMounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useUIThemeStore } from '@/stores/uiTheme'

export function useUITheme() {
  const store = useUIThemeStore()

  const {
    activeThemeId,
    activeTheme,
    activeMode,
    effectiveMode,
    currentMode,
    effectiveColors,
    customColors,
    darkThemeId,
    lightThemeId,
    darkThemes,
    lightThemes,
    fontSansId,
    fontMonoId,
    fontSansValue,
    fontMonoValue
  } = storeToRefs(store)

  // Setup on mount
  onMounted(() => {
    store.applyUIColors()
    store.updateDocumentClass()
  })

  return {
    // Reactive state
    activeThemeId,
    activeTheme,
    activeMode,
    effectiveMode,
    currentMode,
    effectiveColors,
    customColors,
    darkThemeId,
    lightThemeId,
    darkThemes,
    lightThemes,

    // Mode actions
    setMode: store.setMode,

    // Theme actions
    setTheme: store.setTheme,
    setDarkTheme: store.setDarkTheme,
    setLightTheme: store.setLightTheme,
    setCustomColor: store.setCustomColor,
    setCustomColors: store.setCustomColors,
    resetCustomColors: store.resetCustomColors,
    applyUIColors: store.applyUIColors,
    updateDocumentClass: store.updateDocumentClass,

    // User theme management
    createUITheme: store.createUITheme,
    updateUITheme: store.updateUITheme,
    deleteUITheme: store.deleteUITheme,
    isUserUITheme: store.isUserUITheme,
    getUserUIThemes: store.getUserUIThemes,

    // Font management
    fontSansId,
    fontMonoId,
    fontSansValue,
    fontMonoValue,
    setFontSans: store.setFontSans,
    setFontMono: store.setFontMono,
    resetFonts: store.resetFonts,

    // Helpers
    getThemesByMode: store.getThemesByMode,

    // Server sync
    syncFromServer: store.syncFromServer,

    // Constants
    UI_THEMES: store.UI_THEMES,
    FONT_OPTIONS: store.FONT_OPTIONS
  }
}

export default useUITheme
