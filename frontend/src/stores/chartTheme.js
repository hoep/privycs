/**
 * Chart Theme Store
 *
 * Manages ECharts theme selection with persistence to:
 * - Server (user profile) for cross-device sync
 * - localStorage as fallback/cache
 * Supports multiple themes and automatic dark mode adaptation.
 * Provides semantic color mappings for global UI theming.
 */

import { tr } from '@/i18n'
import { defineStore } from 'pinia'
import { ref, computed, watch } from 'vue'
import { generatePalette, applyPaletteToCssVars } from '@/utils/colorPalette'
import { apiRequest } from '@/config/api'
import { registerDynamicTheme } from '@/utils/echarts-theme'

// Available chart themes with semantic color mappings
// Each theme defines which of its 6 colors maps to semantic roles
export const CHART_THEMES = {
  // Privycs (default) -- teal command-console accent scheme matching the
  // marketing site CI. Teal-forward (no blue): primary drives the global
  // --color-primary-* scale via applyPaletteToCssVars.
  privycs: {
    id: 'privycs',
    name: 'Privycs',
    description: tr('Teal command-console brand colors'),
    colors: ['#00cdab', '#16e0be', '#00a389', '#ffc107', '#ee423d', '#0f766e'],
    semantic: {
      primary: 0,    // #00cdab - Teal (--teal, main brand)
      secondary: 1,  // #16e0be - Bright teal (--teal-2)
      success: 2,    // #00a389 - Teal-green for success
      error: 4,      // #ee423d - Red for errors
      warning: 3,    // #ffc107 - Amber for warnings
      info: 5        // #0f766e - Deep teal (--teal-deep) for info
    }
  },
  // "Techy" -- the previous default (teal + blue accent mix). Renamed so the
  // Privycs name now carries the all-teal command-console scheme.
  techy: {
    id: 'techy',
    name: 'Techy',
    description: tr('Teal + blue accent mix (formerly Privycs)'),
    colors: ['#00cdab', '#1f8efa', '#00a389', '#ffc107', '#ee423d', '#7bd9a5'],
    semantic: {
      primary: 0,    // #00cdab - Teal
      secondary: 1,  // #1f8efa - Blue (secondary accent)
      success: 2,    // #00a389 - Darker teal for success
      error: 4,      // #ee423d - Red for errors
      warning: 3,    // #ffc107 - Amber for warnings
      info: 1        // #1f8efa - Blue for info
    }
  },
  // Custom user-defined theme (populated from localStorage)
  custom: {
    id: 'custom',
    name: 'Custom',
    description: tr('Your custom color scheme'),
    colors: ['#6366f1', '#8b5cf6', '#22c55e', '#ef4444', '#f59e0b', '#3b82f6'],
    semantic: {
      primary: 0,
      secondary: 1,
      success: 2,
      error: 3,
      warning: 4,
      info: 5
    },
    isCustom: true
  },
  wonderland: {
    id: 'wonderland',
    name: 'Wonderland',
    description: tr('Soft teal and pink tones'),
    colors: ['#4ea397', '#22c3aa', '#7bd9a5', '#d0648a', '#f58db2', '#f2b3c9'],
    semantic: {
      primary: 0,    // #4ea397 - teal (main accent)
      secondary: 1,  // #22c3aa - bright teal
      success: 2,    // #7bd9a5 - green-teal
      error: 3,      // #d0648a - pink-red
      warning: 4,    // #f58db2 - pink (warm tone)
      info: 0        // #4ea397 - teal
    }
  },
  macarons: {
    id: 'macarons',
    name: 'Macarons',
    description: tr('Vibrant pastel colors'),
    colors: ['#2ec7c9', '#b6a2de', '#5ab1ef', '#ffb980', '#d87a80', '#8d98b3'],
    semantic: {
      primary: 0,
      secondary: 1,
      success: 0,
      error: 4,
      warning: 3,
      info: 2
    }
  },
  roma: {
    id: 'roma',
    name: 'Roma',
    description: tr('Classic warm palette'),
    colors: ['#e01f54', '#001852', '#f5e8c8', '#b8d2c7', '#c6b38e', '#a4d8c2'],
    semantic: {
      primary: 1,
      secondary: 0,
      success: 5,
      error: 0,
      warning: 4,
      info: 1
    }
  },
  shine: {
    id: 'shine',
    name: 'Shine',
    description: tr('Bold primary colors'),
    colors: ['#c12e34', '#e6b600', '#0098d9', '#2b821d', '#005eaa', '#339ca8'],
    semantic: {
      primary: 2,
      secondary: 5,
      success: 3,
      error: 0,
      warning: 1,
      info: 4
    }
  },
  vintage: {
    id: 'vintage',
    name: 'Vintage',
    description: tr('Muted retro tones'),
    colors: ['#d87c7c', '#919e8b', '#d7ab82', '#6e7074', '#61a0a8', '#efa18d'],
    semantic: {
      primary: 4,
      secondary: 0,
      success: 1,
      error: 0,
      warning: 2,
      info: 4
    }
  },
  walden: {
    id: 'walden',
    name: 'Walden',
    description: tr('Nature-inspired greens'),
    colors: ['#3fb1e3', '#6be6c1', '#626c91', '#a0a7e6', '#c4ebad', '#96dee8'],
    semantic: {
      primary: 0,
      secondary: 1,
      success: 4,
      error: 2,
      warning: 3,
      info: 0
    }
  },
  chalk: {
    id: 'chalk',
    name: 'Chalk',
    description: tr('Soft chalk pastels'),
    colors: ['#fc97af', '#87f7cf', '#f7f494', '#72ccff', '#f7c5a0', '#d4a4eb'],
    semantic: {
      primary: 3,
      secondary: 0,
      success: 1,
      error: 0,
      warning: 2,
      info: 3
    }
  },
  infographic: {
    id: 'infographic',
    name: 'Infographic',
    description: tr('Professional business colors'),
    colors: ['#c1232b', '#27727b', '#fcce10', '#e87c25', '#b5c334', '#fe8463'],
    semantic: {
      primary: 1,
      secondary: 0,
      success: 4,
      error: 0,
      warning: 2,
      info: 1
    }
  },
  // New themes
  essos: {
    id: 'essos',
    name: 'Essos',
    description: tr('Warm earth tones'),
    colors: ['#893448', '#d95850', '#eb8146', '#ffb248', '#f2d643', '#ebdba4'],
    semantic: {
      primary: 2,
      secondary: 0,
      success: 4,
      error: 1,
      warning: 3,
      info: 2
    }
  },
  westeros: {
    id: 'westeros',
    name: 'Westeros',
    description: tr('Cool blue tones'),
    colors: ['#516b91', '#59c4e6', '#edafda', '#93b7e3', '#a5e7f0', '#cbb0e3'],
    semantic: {
      primary: 0,
      secondary: 2,
      success: 4,
      error: 2,
      warning: 5,
      info: 1
    }
  },
  purplePassion: {
    id: 'purplePassion',
    name: 'Purple Passion',
    description: tr('Rich purple gradients'),
    colors: ['#9b8bba', '#e098c7', '#8fd3e8', '#71669e', '#cc70af', '#7cb4cc'],
    semantic: {
      primary: 3,
      secondary: 1,
      success: 2,
      error: 4,
      warning: 1,
      info: 5
    }
  },
  techBlue: {
    id: 'techBlue',
    name: 'Tech Blue',
    description: tr('Modern tech aesthetic'),
    colors: ['#4992ff', '#7cffb2', '#fddd60', '#ff6e76', '#58d9f9', '#05c091'],
    semantic: {
      primary: 0,
      secondary: 4,
      success: 5,
      error: 3,
      warning: 2,
      info: 0
    }
  },
  monochrome: {
    id: 'monochrome',
    name: 'Monochrome',
    description: tr('Clean grayscale'),
    colors: ['#212121', '#424242', '#616161', '#757575', '#9E9E9E', '#BDBDBD'],
    semantic: {
      primary: 0,
      secondary: 2,
      success: 4,
      error: 0,
      warning: 3,
      info: 1
    }
  },
}

const STORAGE_KEY = 'privycs-chart-theme'
const CUSTOM_COLORS_KEY = 'privycs-custom-colors'
const USER_THEMES_KEY = 'privycs-user-themes'

// Load user-created themes from localStorage
function loadUserThemes() {
  try {
    const saved = localStorage.getItem(USER_THEMES_KEY)
    if (saved) {
      const userThemes = JSON.parse(saved)
      // Merge user themes into CHART_THEMES and register with ECharts
      Object.entries(userThemes).forEach(([id, theme]) => {
        CHART_THEMES[id] = theme
        // Register with ECharts so charts can use this theme
        if (theme.colors) {
          registerDynamicTheme(id, theme.colors)
        }
      })
      return userThemes
    }
  } catch (e) {
    console.warn('Failed to load user themes:', e)
  }
  return {}
}

// Save user themes to localStorage
function saveUserThemes(userThemes) {
  try {
    localStorage.setItem(USER_THEMES_KEY, JSON.stringify(userThemes))
  } catch (e) {
    console.warn('Failed to save user themes:', e)
  }
}

// Save theme settings to server (user profile)
async function saveThemeToServer(themeId, userThemes) {
  try {
    await apiRequest('/api/v1/user/settings', {
      method: 'PATCH',
      body: JSON.stringify({
        color_theme: themeId,
        user_color_themes: userThemes
      })
    })
  } catch (e) {
    console.warn('[ChartTheme] Failed to save to server (using localStorage):', e)
  }
}

// Load theme settings from server
async function loadThemeFromServer() {
  // Skip the server fetch on the logged-out login page: the user-settings endpoint
  // requires auth and would only 401. The csrf-token cookie is NOT a session signal
  // (set for every visitor), so we gate on the route instead. On authenticated pages
  // the httpOnly auth-token cookie carries auth via apiRequest.
  if (typeof window !== 'undefined' && window.location.pathname.startsWith('/login')) {
    return { themeId: null, userThemes: null }
  }
  try {
    const data = await apiRequest('/api/v1/user/settings')
    if (data.success && data.settings) {
      return {
        themeId: data.settings.color_theme || null,
        userThemes: data.settings.user_color_themes || null
      }
    }
  } catch (e) {
    console.warn('[ChartTheme] Failed to load from server (using localStorage):', e)
  }
  return { themeId: null, userThemes: null }
}

// Get all user-created theme IDs
function getUserThemeIds() {
  try {
    const saved = localStorage.getItem(USER_THEMES_KEY)
    if (saved) {
      return Object.keys(JSON.parse(saved))
    }
  } catch (e) {
    // ignore
  }
  return []
}

// Load custom colors from localStorage
function loadCustomColors() {
  try {
    const saved = localStorage.getItem(CUSTOM_COLORS_KEY)
    if (saved) {
      const parsed = JSON.parse(saved)
      // Update the custom theme with saved colors
      CHART_THEMES.custom.colors = [
        parsed.primary || '#6366f1',
        parsed.secondary || '#8b5cf6',
        parsed.success || '#22c55e',
        parsed.error || '#ef4444',
        parsed.warning || '#f59e0b',
        parsed.info || '#3b82f6'
      ]
      return parsed
    }
  } catch (e) {
    console.warn('Failed to load custom colors:', e)
  }
  return null
}

// Initialize custom colors and user themes on module load
loadCustomColors()
loadUserThemes()

export const useChartThemeStore = defineStore('chartTheme', () => {
  // Load saved theme from localStorage, default to privycs
  const savedTheme = localStorage.getItem(STORAGE_KEY)
  const activeThemeId = ref(savedTheme && CHART_THEMES[savedTheme] ? savedTheme : 'privycs')

  // Custom color definitions (for the custom theme)
  const customColors = ref(loadCustomColors() || {
    primary: '#6366f1',
    secondary: '#8b5cf6',
    success: '#22c55e',
    error: '#ef4444',
    warning: '#f59e0b',
    info: '#3b82f6'
  })

  // Dark mode detection
  const isDarkMode = ref(document.documentElement.classList.contains('dark'))

  // Active theme object
  const activeTheme = computed(() => CHART_THEMES[activeThemeId.value])

  // Get current theme name for ECharts (with dark mode suffix)
  const currentThemeName = computed(() => {
    return isDarkMode.value ? `${activeThemeId.value}-dark` : activeThemeId.value
  })

  // Get theme colors
  const colors = computed(() => activeTheme.value?.colors || CHART_THEMES.wonderland.colors)

  // Get semantic colors based on theme mappings
  const semanticColors = computed(() => {
    const theme = activeTheme.value
    if (!theme?.semantic) {
      // Fallback to wonderland theme
      const fallback = CHART_THEMES.wonderland
      return {
        primary: fallback.colors[fallback.semantic.primary],
        secondary: fallback.colors[fallback.semantic.secondary],
        success: fallback.colors[fallback.semantic.success],
        error: fallback.colors[fallback.semantic.error],
        warning: fallback.colors[fallback.semantic.warning],
        info: fallback.colors[fallback.semantic.info]
      }
    }

    return {
      primary: theme.colors[theme.semantic.primary],
      secondary: theme.colors[theme.semantic.secondary],
      success: theme.colors[theme.semantic.success],
      error: theme.colors[theme.semantic.error],
      warning: theme.colors[theme.semantic.warning],
      info: theme.colors[theme.semantic.info]
    }
  })

  // Apply theme colors to CSS custom properties
  function applyThemeColors() {
    if (typeof document === 'undefined') return

    const semantic = semanticColors.value
    if (!semantic) return

    // Apply all semantic color palettes to CSS variables
    const colorNames = ['primary', 'secondary', 'success', 'error', 'warning', 'info']

    colorNames.forEach(name => {
      const hexColor = semantic[name]
      if (hexColor) {
        applyPaletteToCssVars(name, hexColor)
      }
    })
  }

  // Set active theme
  function setTheme(themeId, skipServerSync = false) {
    if (CHART_THEMES[themeId]) {
      activeThemeId.value = themeId
      localStorage.setItem(STORAGE_KEY, themeId)
      // Force apply colors immediately
      applyThemeColors()

      // Sync to server (unless skipServerSync is true, used during initial load)
      if (!skipServerSync) {
        const userThemes = getUserThemesObject()
        saveThemeToServer(themeId, userThemes)
      }
    }
  }

  // Get user themes as object for server sync
  function getUserThemesObject() {
    try {
      const saved = localStorage.getItem(USER_THEMES_KEY)
      if (saved) {
        return JSON.parse(saved)
      }
    } catch (e) {
      // ignore
    }
    return {}
  }

  // Toggle to next theme
  function nextTheme() {
    const themeIds = Object.keys(CHART_THEMES)
    const currentIndex = themeIds.indexOf(activeThemeId.value)
    const nextIndex = (currentIndex + 1) % themeIds.length
    setTheme(themeIds[nextIndex])
  }

  // Get all available themes
  function getAllThemes() {
    return Object.values(CHART_THEMES)
  }

  // Get a single semantic color by name
  function getSemanticColor(name) {
    return semanticColors.value?.[name] || '#6366f1'
  }

  // Set a single custom color
  function setCustomColor(colorName, hexValue) {
    if (!['primary', 'secondary', 'success', 'error', 'warning', 'info'].includes(colorName)) {
      console.warn('Invalid color name:', colorName)
      return
    }

    // Update the reactive custom colors
    customColors.value[colorName] = hexValue

    // Update the CHART_THEMES.custom colors array
    const colorIndex = { primary: 0, secondary: 1, success: 2, error: 3, warning: 4, info: 5 }
    CHART_THEMES.custom.colors[colorIndex[colorName]] = hexValue

    // Persist to localStorage
    localStorage.setItem(CUSTOM_COLORS_KEY, JSON.stringify(customColors.value))

    // If custom theme is active, reapply colors
    if (activeThemeId.value === 'custom') {
      applyThemeColors()
    }
  }

  // Set all custom colors at once
  function setCustomColors(colors) {
    const validColors = ['primary', 'secondary', 'success', 'error', 'warning', 'info']

    validColors.forEach((name, index) => {
      if (colors[name]) {
        customColors.value[name] = colors[name]
        CHART_THEMES.custom.colors[index] = colors[name]
      }
    })

    // Persist to localStorage
    localStorage.setItem(CUSTOM_COLORS_KEY, JSON.stringify(customColors.value))

    // If custom theme is active, reapply colors
    if (activeThemeId.value === 'custom') {
      applyThemeColors()
    }
  }

  // Get current custom colors
  function getCustomColors() {
    return { ...customColors.value }
  }

  // Reset custom colors to defaults
  function resetCustomColors() {
    const defaults = {
      primary: '#6366f1',
      secondary: '#8b5cf6',
      success: '#22c55e',
      error: '#ef4444',
      warning: '#f59e0b',
      info: '#3b82f6'
    }
    setCustomColors(defaults)
  }

  // Create a new user theme
  function createTheme(name, colors, description = '') {
    // Generate a unique ID from the name
    const id = 'user_' + name.toLowerCase().replace(/[^a-z0-9]/g, '_') + '_' + Date.now()

    const themeColors = [
      colors.primary || '#6366f1',
      colors.secondary || '#8b5cf6',
      colors.success || '#22c55e',
      colors.error || '#ef4444',
      colors.warning || '#f59e0b',
      colors.info || '#3b82f6'
    ]

    const newTheme = {
      id,
      name,
      description: description || tr('Custom theme: {0}', [name]),
      colors: themeColors,
      semantic: {
        primary: 0,
        secondary: 1,
        success: 2,
        error: 3,
        warning: 4,
        info: 5
      },
      isUserCreated: true
    }

    // Add to CHART_THEMES
    CHART_THEMES[id] = newTheme

    // Register with ECharts so charts can use this theme immediately
    registerDynamicTheme(id, themeColors)

    // Get existing user themes and add the new one
    const userThemes = {}
    try {
      const saved = localStorage.getItem(USER_THEMES_KEY)
      if (saved) {
        Object.assign(userThemes, JSON.parse(saved))
      }
    } catch (e) {
      // ignore
    }
    userThemes[id] = newTheme
    saveUserThemes(userThemes)

    // Activate the new theme (this also syncs to server)
    setTheme(id)

    // Force apply colors immediately (CHART_THEMES is not reactive)
    setTimeout(() => {
      applyThemeColors()
    }, 0)

    return newTheme
  }

  // Update an existing user theme
  function updateUserTheme(themeId, updates) {
    if (!CHART_THEMES[themeId]?.isUserCreated) {
      console.warn('Cannot update built-in theme:', themeId)
      return false
    }

    const theme = CHART_THEMES[themeId]

    // Update name if provided
    if (updates.name) {
      theme.name = updates.name
    }

    // Update description if provided
    if (updates.description !== undefined) {
      theme.description = updates.description
    }

    // Update colors if provided
    if (updates.colors) {
      theme.colors = [
        updates.colors.primary || theme.colors[0],
        updates.colors.secondary || theme.colors[1],
        updates.colors.success || theme.colors[2],
        updates.colors.error || theme.colors[3],
        updates.colors.warning || theme.colors[4],
        updates.colors.info || theme.colors[5]
      ]
      // Re-register with ECharts to update chart colors
      registerDynamicTheme(themeId, theme.colors)
    }

    // Save to localStorage
    const userThemes = {}
    try {
      const saved = localStorage.getItem(USER_THEMES_KEY)
      if (saved) {
        Object.assign(userThemes, JSON.parse(saved))
      }
    } catch (e) {
      // ignore
    }
    userThemes[themeId] = theme
    saveUserThemes(userThemes)

    // Sync to server
    saveThemeToServer(activeThemeId.value, userThemes)

    // Reapply if this theme is active
    if (activeThemeId.value === themeId) {
      applyThemeColors()
    }

    return true
  }

  // Delete a user-created theme
  function deleteUserTheme(themeId) {
    if (!CHART_THEMES[themeId]?.isUserCreated) {
      console.warn('Cannot delete built-in theme:', themeId)
      return false
    }

    // Remove from CHART_THEMES
    delete CHART_THEMES[themeId]

    // Remove from localStorage
    const userThemes = {}
    try {
      const saved = localStorage.getItem(USER_THEMES_KEY)
      if (saved) {
        Object.assign(userThemes, JSON.parse(saved))
      }
    } catch (e) {
      // ignore
    }
    delete userThemes[themeId]
    saveUserThemes(userThemes)

    // If this was the active theme, switch to default (this also syncs to server)
    if (activeThemeId.value === themeId) {
      setTheme('privycs')
    } else {
      // Sync deletion to server
      saveThemeToServer(activeThemeId.value, userThemes)
    }

    return true
  }

  // Check if a theme is user-created
  function isUserTheme(themeId) {
    return CHART_THEMES[themeId]?.isUserCreated === true
  }

  // Get all user-created themes
  function getUserThemes() {
    return Object.values(CHART_THEMES).filter(t => t.isUserCreated)
  }

  // Update dark mode state
  function updateDarkMode() {
    isDarkMode.value = document.documentElement.classList.contains('dark')
  }

  // Setup dark mode observer
  let darkModeObserver = null

  function setupDarkModeObserver() {
    if (typeof window !== 'undefined' && !darkModeObserver) {
      darkModeObserver = new MutationObserver(() => {
        updateDarkMode()
      })

      darkModeObserver.observe(document.documentElement, {
        attributes: true,
        attributeFilter: ['class']
      })
    }
  }

  function cleanupDarkModeObserver() {
    if (darkModeObserver) {
      darkModeObserver.disconnect()
      darkModeObserver = null
    }
  }

  // Initialize dark mode observer
  setupDarkModeObserver()

  // Persist theme changes and apply CSS variables
  watch(activeThemeId, (newTheme) => {
    localStorage.setItem(STORAGE_KEY, newTheme)
    // Apply theme colors to CSS variables when theme changes
    applyThemeColors()
  })

  // Apply theme colors immediately on store initialization
  if (typeof document !== 'undefined') {
    // Use setTimeout to ensure DOM is ready
    setTimeout(applyThemeColors, 0)
  }

  // Sync themes from server (call this after user login)
  async function syncFromServer() {
    try {
      const { themeId, userThemes } = await loadThemeFromServer()

      // If server has user themes, merge them and register with ECharts
      if (userThemes && Object.keys(userThemes).length > 0) {
        Object.entries(userThemes).forEach(([id, theme]) => {
          CHART_THEMES[id] = theme
          // Register with ECharts so charts can use this theme
          if (theme.colors) {
            registerDynamicTheme(id, theme.colors)
          }
        })
        // Also save to localStorage for offline access
        saveUserThemes(userThemes)
      }

      // If server has a theme preference, apply it
      if (themeId && CHART_THEMES[themeId]) {
        setTheme(themeId, true) // skipServerSync = true to avoid loop
      }
    } catch (e) {
      console.warn('[ChartTheme] Failed to sync from server:', e)
    }
  }

  return {
    activeThemeId,
    activeTheme,
    currentThemeName,
    colors,
    semanticColors,
    customColors,
    isDarkMode,
    setTheme,
    nextTheme,
    getAllThemes,
    getSemanticColor,
    setCustomColor,
    setCustomColors,
    getCustomColors,
    resetCustomColors,
    createTheme,
    updateUserTheme,
    deleteUserTheme,
    isUserTheme,
    getUserThemes,
    updateDarkMode,
    setupDarkModeObserver,
    cleanupDarkModeObserver,
    applyThemeColors,
    syncFromServer,
    CHART_THEMES
  }
})
