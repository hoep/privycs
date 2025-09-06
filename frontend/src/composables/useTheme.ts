// Theme Composable - Privycs 2.0
// ULTRATHINK: Dynamic theme management without hardcoded CSS

import { ref, computed, watch } from 'vue'
import type { UserTheme, Theme, ColorShade } from '@/types/theme'

// Theme state
const currentTheme = ref<UserTheme | null>(null)
const isDark = ref(false)

// Apply theme to CSS custom properties
function applyTheme(theme: Theme, mode: 'light' | 'dark') {
  const root = document.documentElement
  
  // Apply color shades
  Object.entries(theme.colors).forEach(([colorName, colorValue]) => {
    if (typeof colorValue === 'object' && 'default' in colorValue) {
      // Handle semantic colors (background, surface, text, border)
      Object.entries(colorValue).forEach(([shade, rgb]) => {
        const varName = shade === 'default' 
          ? `--color-${colorName}`
          : `--color-${colorName}-${shade}`
        root.style.setProperty(varName, rgb)
      })
    } else if (typeof colorValue === 'object') {
      // Handle color shades (primary, secondary, warning, danger)
      Object.entries(colorValue as ColorShade).forEach(([shade, rgb]) => {
        root.style.setProperty(`--color-${colorName}-${shade}`, rgb)
      })
    }
  })
  
  // Apply typography
  if (theme.typography) {
    // Font families
    Object.entries(theme.typography.fontFamily).forEach(([type, font]) => {
      root.style.setProperty(`--font-${type}`, font)
    })
    
    // Font sizes
    Object.entries(theme.typography.fontSize).forEach(([size, value]) => {
      root.style.setProperty(`--text-${size}`, value)
    })
  }
  
  // Apply dark/light mode class
  if (mode === 'dark') {
    document.documentElement.classList.add('dark')
  } else {
    document.documentElement.classList.remove('dark')
  }
}

// Load theme from localStorage or use default
function loadStoredTheme(): UserTheme | null {
  const stored = localStorage.getItem('privycs-theme')
  if (stored) {
    try {
      return JSON.parse(stored)
    } catch {
      return null
    }
  }
  return null
}

// Save theme to localStorage
function saveTheme(theme: UserTheme) {
  localStorage.setItem('privycs-theme', JSON.stringify(theme))
}

// Toggle between light and dark mode
function toggleTheme() {
  isDark.value = !isDark.value
  
  if (currentTheme.value) {
    currentTheme.value.currentMode = isDark.value ? 'dark' : 'light'
    const activeTheme = isDark.value 
      ? currentTheme.value.darkTheme 
      : currentTheme.value.lightTheme
    
    applyTheme(activeTheme, currentTheme.value.currentMode)
    saveTheme(currentTheme.value)
  }
}

// Set a specific theme
function setTheme(theme: UserTheme) {
  currentTheme.value = theme
  isDark.value = theme.currentMode === 'dark'
  
  const activeTheme = isDark.value 
    ? theme.darkTheme 
    : theme.lightTheme
  
  applyTheme(activeTheme, theme.currentMode)
  saveTheme(theme)
}

// Get default Privycs theme
function getDefaultTheme(): UserTheme {
  return {
    id: 'default-privycs',
    name: 'Privycs Default',
    currentMode: 'light',
    lightTheme: {
      colors: {
        primary: {
          50: '236 253 245',    // emerald-50
          100: '209 250 229',   // emerald-100  
          200: '167 243 208',   // emerald-200
          300: '110 231 183',   // emerald-300
          400: '52 211 153',    // emerald-400
          500: '0 205 171',     // #00cdab - Privycs primary
          600: '5 150 105',     // emerald-600
          700: '4 120 87',      // emerald-700
          800: '6 95 70',       // emerald-800
          900: '6 78 59',       // emerald-900
        },
        secondary: {
          500: '31 142 250',    // #1f8efa - Privycs secondary  
        },
        warning: {
          500: '255 193 7',     // #ffc107 - Privycs warning
        },
        danger: {
          500: '238 66 61',     // #ee423d - Privycs danger
        },
        background: {
          default: '255 255 255',
        },
        surface: {
          default: '249 250 251',
        },
        text: {
          default: '17 24 39',
          muted: '107 114 128',
        },
        border: {
          default: '229 231 235',
        }
      },
      typography: {
        fontFamily: {
          sans: 'Inter, system-ui, sans-serif',
          mono: 'JetBrains Mono, monospace',
        },
        fontSize: {
          xs: '0.75rem',
          sm: '0.875rem',
          base: '1rem',
          lg: '1.125rem',
          xl: '1.25rem',
        }
      }
    },
    darkTheme: {
      colors: {
        primary: {
          50: '236 253 245',    
          100: '209 250 229',   
          200: '167 243 208',   
          300: '110 231 183',   
          400: '52 211 153',    
          500: '0 205 171',     // #00cdab - Privycs primary (gleich in dark mode)
          600: '5 150 105',     
          700: '4 120 87',      
          800: '6 95 70',       
          900: '6 78 59',       
        },
        secondary: {
          50: '219 234 254',
          100: '191 219 254',
          200: '147 197 253',
          300: '96 165 250',
          400: '59 130 246',
          500: '31 142 250',    // #1f8efa - Privycs secondary (gleich in dark mode)
          600: '37 99 235',
          700: '29 78 216',
          800: '30 64 175',
          900: '30 58 138',
        },
        warning: {
          500: '255 193 7',     // #ffc107 - Privycs warning (gleich in dark mode)
        },
        danger: {
          500: '238 66 61',     // #ee423d - Privycs danger (gleich in dark mode)
        },
        background: {
          default: '15 23 42',      // slate-900 - sehr dunkles Blau für Haupthintergrund
          secondary: '30 41 59',    // slate-800 - etwas heller für Sidebar
        },
        surface: {
          default: '30 41 59',      // slate-800 - für Cards und Panels
          secondary: '51 65 85',    // slate-700 - für Hover states
          tertiary: '71 85 105',    // slate-600 - für Borders und Separatoren
        },
        text: {
          default: '248 250 252',   // slate-50 - heller Text
          secondary: '203 213 225', // slate-300 - sekundärer Text  
          muted: '148 163 184',     // slate-400 - gedämpfter Text
        },
        border: {
          default: '71 85 105',     // slate-600 - Borders
          secondary: '51 65 85',    // slate-700 - subtile Borders
        }
      },
      typography: {
        fontFamily: {
          sans: 'Inter, system-ui, sans-serif',
          mono: 'JetBrains Mono, monospace',
        },
        fontSize: {
          xs: '0.75rem',
          sm: '0.875rem', 
          base: '1rem',
          lg: '1.125rem',
          xl: '1.25rem',
        }
      }
    }
  }
}

// Initialize theme on app mount
function initTheme() {
  // Check for stored theme
  const storedTheme = loadStoredTheme()
  
  if (storedTheme) {
    setTheme(storedTheme)
  } else {
    // Create default theme
    const defaultTheme = getDefaultTheme()
    
    // Check system preference
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
    defaultTheme.currentMode = prefersDark ? 'dark' : 'light'
    
    // Apply default theme
    setTheme(defaultTheme)
  }
  
  // Listen for system theme changes
  window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', (e) => {
    if (!currentTheme.value) {
      isDark.value = e.matches
      if (e.matches) {
        document.documentElement.classList.add('dark')
      } else {
        document.documentElement.classList.remove('dark')
      }
    }
  })
}

// Update specific color
function updateColor(colorName: string, colorValue: string | ColorShade) {
  if (!currentTheme.value) return
  
  const theme = isDark.value 
    ? currentTheme.value.darkTheme 
    : currentTheme.value.lightTheme
  
  // Update the theme object
  if (typeof colorValue === 'string') {
    // Single color value
    (theme.colors as any)[colorName] = colorValue
  } else {
    // Color shade object
    (theme.colors as any)[colorName] = colorValue
  }
  
  // Apply the changes
  applyTheme(theme, currentTheme.value.currentMode)
  saveTheme(currentTheme.value)
}

// Update typography settings
function updateTypography(setting: 'fontFamily' | 'fontSize', type: string, value: string) {
  if (!currentTheme.value) return
  
  const theme = isDark.value 
    ? currentTheme.value.darkTheme 
    : currentTheme.value.lightTheme
  
  // Update the theme object
  (theme.typography[setting] as any)[type] = value
  
  // Apply the changes
  applyTheme(theme, currentTheme.value.currentMode)
  saveTheme(currentTheme.value)
}

// Export composable
export function useTheme() {
  return {
    currentTheme: computed(() => currentTheme.value),
    isDark: computed(() => isDark.value),
    initTheme,
    setTheme,
    toggleTheme,
    updateColor,
    updateTypography,
  }
}