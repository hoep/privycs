/**
 * UI Theme Store
 *
 * Manages UI background colors and appearance settings.
 * Separate from chart color themes - controls layout element backgrounds.
 * Supports both light and dark mode presets with custom overrides.
 */

import { applyLanguage, tr } from '@/i18n'
import { defineStore } from 'pinia'
import { ref, computed, watch } from 'vue'
import { applyDateTimeSettings } from '@/utils/dateTime'
import { apiRequest } from '@/config/api'

// UI Theme Presets - organized by mode
// Tailwind CSS Standard Gray Palette Reference:
// https://tailwindcss.com/docs/colors
// gray-50:  #f9fafb | gray-100: #f3f4f6 | gray-200: #e5e7eb | gray-300: #d1d5db
// gray-400: #9ca3af | gray-500: #6b7280 | gray-600: #4b5563 | gray-700: #374151
// gray-800: #1f2937 | gray-900: #111827 | gray-950: #030712

export const UI_THEMES = {
  // ============================================================================
  // Dark Mode Themes
  // ============================================================================
  // Privycs (default) -- the teal "command-console" CI shared with the
  // marketing site (.pcx). Deep teal-tinted near-black surfaces; the teal
  // accent comes from the primary-* scale in default.css (already #00cdab).
  'privycs-dark': {
    id: 'privycs-dark',
    name: 'Privycs Dark',
    mode: 'dark',
    description: tr('Default dark theme -- teal command-console CI'),
    colors: {
      sidebar: '#0A1117',       // Console spec
      sidebarHover: '#121C24',  // --surface-2
      sidebarActive: '#17242E', // --surface-3
      content: '#070B0E',       // --ink (deepest page background)
      header: '#0A1014',        // Console spec
      card: '#0E161C',          // --surface
      cardHover: '#17242E',     // Console spec (raised)
      statCard: '#121C24',      // --surface-2
      subcard: '#0B141A',       // Console spec
      modal: '#0E161C',         // --surface
      modalOverlay: 'rgba(0, 0, 0, 0.78)',
      input: '#121C24',         // --surface-2
      inputFocus: '#17242E',    // --surface-3
      border: 'rgba(255,255,255,.08)', // Console hairline
      borderLight: 'rgba(255,255,255,.05)',
      dropdown: '#0E161C',
      tooltip: '#17242E',       // --surface-3
      skeleton: '#17242E',
      // Text colors -- web design --fg / --fg-2 / --fg-3
      textPrimary: '#EAF1F3',
      textSecondary: '#9DB2BD',
      textTertiary: '#71848A',
      textInverse: '#070B0E'
    }
  },
  // "Techy" -- the previous default (balanced Tailwind gray). Renamed so the
  // Privycs name now carries the teal command-console CI.
  'tailwind-dark': {
    id: 'tailwind-dark',
    name: 'Techy Dark',
    mode: 'dark',
    description: tr('Balanced gray tones (formerly the default)'),
    colors: {
      sidebar: '#1f2937',      // gray-800
      sidebarHover: '#374151', // gray-700
      sidebarActive: '#4b5563', // gray-600
      content: '#111827',       // gray-900
      header: '#1f2937',        // gray-800
      card: '#1f2937',          // gray-800
      cardHover: '#374151',     // gray-700
      statCard: '#374151',      // gray-700
      subcard: '#111827',       // gray-900 (CSS handles visibility via color-mix)
      modal: '#1f2937',         // gray-800
      modalOverlay: 'rgba(0, 0, 0, 0.75)',
      input: '#374151',         // gray-700
      inputFocus: '#4b5563',    // gray-600
      border: '#4b5563',        // gray-600
      borderLight: '#374151',   // gray-700
      dropdown: '#1f2937',      // gray-800
      tooltip: '#374151',       // gray-700
      skeleton: '#374151',      // gray-700
      // Text colors - Gray palette
      textPrimary: '#f3f4f6',   // gray-100
      textSecondary: '#d1d5db', // gray-300
      textTertiary: '#9ca3af',  // gray-400
      textInverse: '#111827'    // gray-900
    }
  },
  'dark-slate': {
    id: 'dark-slate',
    name: 'Slate Dark',
    mode: 'dark',
    description: tr('Blue-gray tones for a cooler look'),
    colors: {
      sidebar: '#1e293b',
      sidebarHover: '#334155',
      sidebarActive: '#475569',
      content: '#0f172a',
      header: '#1e293b',
      card: '#1e293b',
      cardHover: '#334155',
      statCard: '#334155',
      subcard: '#0f172a',
      modal: '#1e293b',
      modalOverlay: 'rgba(0, 0, 0, 0.75)',
      input: '#334155',
      inputFocus: '#475569',
      border: '#475569',
      borderLight: '#334155',
      dropdown: '#1e293b',
      tooltip: '#334155',
      skeleton: '#334155',
      // Text colors - Slate palette (blue-gray)
      textPrimary: '#f1f5f9',   // slate-100
      textSecondary: '#cbd5e1', // slate-300
      textTertiary: '#94a3b8',  // slate-400
      textInverse: '#0f172a'    // slate-900
    }
  },
  'dark-charcoal': {
    id: 'dark-charcoal',
    name: 'Charcoal Dark',
    mode: 'dark',
    description: tr('Deep charcoal tones for reduced eye strain'),
    colors: {
      sidebar: '#18181b',
      sidebarHover: '#27272a',
      sidebarActive: '#3f3f46',
      content: '#09090b',
      header: '#18181b',
      card: '#18181b',
      cardHover: '#27272a',
      statCard: '#27272a',
      subcard: '#09090b',
      modal: '#18181b',
      modalOverlay: 'rgba(0, 0, 0, 0.8)',
      input: '#27272a',
      inputFocus: '#3f3f46',
      border: '#3f3f46',
      borderLight: '#27272a',
      dropdown: '#18181b',
      tooltip: '#27272a',
      skeleton: '#27272a',
      // Text colors - Zinc palette (pure neutral)
      textPrimary: '#f4f4f5',   // zinc-100
      textSecondary: '#d4d4d8', // zinc-300
      textTertiary: '#a1a1aa',  // zinc-400
      textInverse: '#09090b'    // zinc-950
    }
  },
  'dark-navy': {
    id: 'dark-navy',
    name: 'Navy Dark',
    mode: 'dark',
    description: tr('Deep navy blue accents'),
    colors: {
      sidebar: '#1e1b4b',
      sidebarHover: '#312e81',
      sidebarActive: '#3730a3',
      content: '#0c0a1d',
      header: '#1e1b4b',
      card: '#1e1b4b',
      cardHover: '#312e81',
      statCard: '#312e81',
      subcard: '#0c0a1d',
      modal: '#1e1b4b',
      modalOverlay: 'rgba(0, 0, 0, 0.75)',
      input: '#312e81',
      inputFocus: '#3730a3',
      border: '#3730a3',
      borderLight: '#312e81',
      dropdown: '#1e1b4b',
      tooltip: '#312e81',
      skeleton: '#312e81',
      // Text colors - Indigo palette
      textPrimary: '#e0e7ff',   // indigo-100
      textSecondary: '#c7d2fe', // indigo-200
      textTertiary: '#a5b4fc',  // indigo-300
      textInverse: '#1e1b4b'    // indigo-950
    }
  },
  'dark-forest': {
    id: 'dark-forest',
    name: 'Forest Dark',
    mode: 'dark',
    description: tr('Deep green forest tones'),
    colors: {
      sidebar: '#14532d',
      sidebarHover: '#166534',
      sidebarActive: '#15803d',
      content: '#052e16',
      header: '#14532d',
      card: '#14532d',
      cardHover: '#166534',
      statCard: '#166534',
      subcard: '#052e16',
      modal: '#14532d',
      modalOverlay: 'rgba(0, 0, 0, 0.75)',
      input: '#166534',
      inputFocus: '#15803d',
      border: '#15803d',
      borderLight: '#166534',
      dropdown: '#14532d',
      tooltip: '#166534',
      skeleton: '#166534',
      // Text colors - Green palette
      textPrimary: '#dcfce7',   // green-100
      textSecondary: '#bbf7d0', // green-200
      textTertiary: '#86efac',  // green-300
      textInverse: '#052e16'    // green-950
    }
  },
  'dark-midnight': {
    id: 'dark-midnight',
    name: 'Midnight',
    mode: 'dark',
    description: tr('Deep blue with purple accents'),
    colors: {
      sidebar: '#1e1b4b',
      sidebarHover: '#2e2a5a',
      sidebarActive: '#3e3a6a',
      content: '#0f0d24',
      header: '#1e1b4b',
      card: '#1e1b4b',
      cardHover: '#2e2a5a',
      statCard: '#252248',
      subcard: '#15132e',
      modal: '#1e1b4b',
      modalOverlay: 'rgba(15, 13, 36, 0.85)',
      input: '#2e2a5a',
      inputFocus: '#3e3a6a',
      border: '#3e3a6a',
      borderLight: '#2e2a5a',
      dropdown: '#1e1b4b',
      tooltip: '#2e2a5a',
      skeleton: '#2e2a5a',
      // Text colors - Violet/Indigo blend
      textPrimary: '#ede9fe',   // violet-100
      textSecondary: '#ddd6fe', // violet-200
      textTertiary: '#c4b5fd',  // violet-300
      textInverse: '#0f0d24'    // custom dark
    }
  },
  'dark-obsidian': {
    id: 'dark-obsidian',
    name: 'Obsidian',
    mode: 'dark',
    description: tr('Pure black with subtle highlights'),
    colors: {
      sidebar: '#0a0a0a',
      sidebarHover: '#171717',
      sidebarActive: '#262626',
      content: '#000000',
      header: '#0a0a0a',
      card: '#0a0a0a',
      cardHover: '#171717',
      statCard: '#141414',
      subcard: '#050505',
      modal: '#0a0a0a',
      modalOverlay: 'rgba(0, 0, 0, 0.9)',
      input: '#171717',
      inputFocus: '#262626',
      border: '#2a2a2a',
      borderLight: '#1a1a1a',
      dropdown: '#0a0a0a',
      tooltip: '#171717',
      skeleton: '#171717',
      // Text colors - Neutral palette (pure gray)
      textPrimary: '#fafafa',   // neutral-50
      textSecondary: '#d4d4d4', // neutral-300
      textTertiary: '#a3a3a3',  // neutral-400
      textInverse: '#0a0a0a'    // neutral-950
    }
  },
  'dark-aurora': {
    id: 'dark-aurora',
    name: 'Aurora',
    mode: 'dark',
    description: tr('Dark with teal/cyan accents'),
    colors: {
      sidebar: '#0f2027',
      sidebarHover: '#1a3a44',
      sidebarActive: '#255461',
      content: '#070f12',
      header: '#0f2027',
      card: '#0f2027',
      cardHover: '#1a3a44',
      statCard: '#153035',
      subcard: '#0a181c',
      modal: '#0f2027',
      modalOverlay: 'rgba(7, 15, 18, 0.85)',
      input: '#1a3a44',
      inputFocus: '#255461',
      border: '#2a5a68',
      borderLight: '#1f4a55',
      dropdown: '#0f2027',
      tooltip: '#1a3a44',
      skeleton: '#1a3a44',
      // Text colors - Teal/Cyan palette
      textPrimary: '#ccfbf1',   // teal-100
      textSecondary: '#99f6e4', // teal-200
      textTertiary: '#5eead4',  // teal-300
      textInverse: '#042f2e'    // teal-950
    }
  },
  'dark-mocha': {
    id: 'dark-mocha',
    name: 'Mocha',
    mode: 'dark',
    description: tr('Warm coffee and chocolate tones'),
    colors: {
      sidebar: '#1c1410',
      sidebarHover: '#2d221a',
      sidebarActive: '#3e3024',
      content: '#0e0a08',
      header: '#1c1410',
      card: '#1c1410',
      cardHover: '#2d221a',
      statCard: '#241a14',
      subcard: '#13100c',
      modal: '#1c1410',
      modalOverlay: 'rgba(14, 10, 8, 0.85)',
      input: '#2d221a',
      inputFocus: '#3e3024',
      border: '#4a3a2e',
      borderLight: '#3a2a20',
      dropdown: '#1c1410',
      tooltip: '#2d221a',
      skeleton: '#2d221a',
      // Text colors - Stone/Warm palette
      textPrimary: '#fafaf9',   // stone-50
      textSecondary: '#e7e5e4', // stone-200
      textTertiary: '#d6d3d1',  // stone-300
      textInverse: '#0c0a09'    // stone-950
    }
  },
  'dark-dracula': {
    id: 'dark-dracula',
    name: 'Dracula',
    mode: 'dark',
    description: tr('Popular purple-tinted dark theme'),
    colors: {
      sidebar: '#282a36',
      sidebarHover: '#343746',
      sidebarActive: '#44475a',
      content: '#1e1f29',
      header: '#282a36',
      card: '#282a36',
      cardHover: '#343746',
      statCard: '#30323e',
      subcard: '#21222c',
      modal: '#282a36',
      modalOverlay: 'rgba(30, 31, 41, 0.85)',
      input: '#343746',
      inputFocus: '#44475a',
      border: '#44475a',
      borderLight: '#383a4a',
      dropdown: '#282a36',
      tooltip: '#343746',
      skeleton: '#343746',
      // Text colors - Dracula standard palette
      textPrimary: '#f8f8f2',   // Dracula foreground
      textSecondary: '#e0e0e0', // lighter gray
      textTertiary: '#b0b0b0',  // medium gray
      textInverse: '#1e1f29'    // Dracula background
    }
  },
  'dark-nord': {
    id: 'dark-nord',
    name: 'Nord',
    mode: 'dark',
    description: tr('Arctic inspired blue-gray palette'),
    colors: {
      sidebar: '#2e3440',
      sidebarHover: '#3b4252',
      sidebarActive: '#434c5e',
      content: '#242933',
      header: '#2e3440',
      card: '#2e3440',
      cardHover: '#3b4252',
      statCard: '#353c4a',
      subcard: '#272c36',
      modal: '#2e3440',
      modalOverlay: 'rgba(36, 41, 51, 0.85)',
      input: '#3b4252',
      inputFocus: '#434c5e',
      border: '#4c566a',
      borderLight: '#404958',
      dropdown: '#2e3440',
      tooltip: '#3b4252',
      skeleton: '#3b4252',
      // Text colors - Nord snow storm palette
      textPrimary: '#eceff4',   // nord6
      textSecondary: '#e5e9f0', // nord5
      textTertiary: '#d8dee9',  // nord4
      textInverse: '#2e3440'    // nord0
    }
  },

  // ============================================================================
  // Light Mode Themes - Using Tailwind CSS Standard Gray Palette
  // ============================================================================
  // Privycs (default light) -- clean white/teal-tint, matching the marketing
  // site's .pcx.light. Teal accent again comes from the primary-* scale.
  'privycs-light': {
    id: 'privycs-light',
    name: 'Privycs Light',
    mode: 'light',
    description: tr('Default light theme -- clean white/teal CI'),
    colors: {
      sidebar: '#f2f7f6',       // --surface-2
      sidebarHover: '#e7eeed',  // --surface-3
      sidebarActive: '#dbe7e4',
      content: '#EDF3F2',       // Console light page
      header: '#ffffff',
      card: '#ffffff',
      cardHover: '#f2f7f6',
      statCard: '#f2f7f6',
      subcard: '#e7eeed',       // --surface-3
      modal: '#ffffff',
      modalOverlay: 'rgba(8, 25, 28, 0.45)',
      input: '#ffffff',
      inputFocus: '#f2f7f6',
      border: 'rgba(12,38,36,.10)', // Console light hairline
      borderLight: 'rgba(12,38,36,.06)',
      dropdown: '#ffffff',
      tooltip: '#ffffff',
      skeleton: '#e7eeed',
      // Text colors -- web design light --fg / --fg-2 / --fg-3
      textPrimary: '#08191C',
      textSecondary: '#44585E',
      textTertiary: '#5C7280',
      textInverse: '#ffffff'
    }
  },
  // "Techy" -- the previous light default (clean Tailwind white/gray).
  'tailwind-light': {
    id: 'tailwind-light',
    name: 'Techy Light',
    mode: 'light',
    description: tr('Clean white/gray tones (formerly the default)'),
    colors: {
      sidebar: '#f3f4f6',      // gray-100
      sidebarHover: '#e5e7eb', // gray-200
      sidebarActive: '#d1d5db', // gray-300
      content: '#ffffff',       // white
      header: '#ffffff',        // white
      card: '#ffffff',          // white
      cardHover: '#f9fafb',     // gray-50
      statCard: '#f9fafb',      // gray-50
      subcard: '#f3f4f6',       // gray-100
      modal: '#ffffff',         // white
      modalOverlay: 'rgba(0, 0, 0, 0.5)',
      input: '#f3f4f6',         // gray-100
      inputFocus: '#e5e7eb',    // gray-200
      border: '#e5e7eb',        // gray-200
      borderLight: '#f3f4f6',   // gray-100
      dropdown: '#ffffff',      // white
      tooltip: '#ffffff',       // white (light mode tooltip)
      skeleton: '#e5e7eb',      // gray-200
      // Text colors - Gray palette (light mode)
      textPrimary: '#111827',   // gray-900
      textSecondary: '#374151', // gray-700
      textTertiary: '#6b7280',  // gray-500
      textInverse: '#f3f4f6'    // gray-100
    }
  },
  'light-warm': {
    id: 'light-warm',
    name: 'Warm Light',
    mode: 'light',
    description: tr('Creamy warm white tones'),
    colors: {
      sidebar: '#fef3c7',
      sidebarHover: '#fde68a',
      sidebarActive: '#fcd34d',
      content: '#fffbeb',
      header: '#fffbeb',
      card: '#fffbeb',
      cardHover: '#fef3c7',
      statCard: '#fef3c7',
      subcard: '#fef3c7',
      modal: '#fffbeb',
      modalOverlay: 'rgba(0, 0, 0, 0.5)',
      input: '#fef3c7',
      inputFocus: '#fde68a',
      border: '#fde68a',
      borderLight: '#fef3c7',
      dropdown: '#fffbeb',
      tooltip: '#fffbeb',       // cream (light mode tooltip)
      skeleton: '#fde68a',
      // Text colors - Amber/Warm palette (light mode)
      textPrimary: '#78350f',   // amber-800
      textSecondary: '#92400e', // amber-700
      textTertiary: '#b45309',  // amber-600
      textInverse: '#fef3c7'    // amber-100
    }
  },
  'light-cool': {
    id: 'light-cool',
    name: 'Cool Light',
    mode: 'light',
    description: tr('Cool blue-tinted whites'),
    colors: {
      sidebar: '#e0f2fe',
      sidebarHover: '#bae6fd',
      sidebarActive: '#7dd3fc',
      content: '#f0f9ff',
      header: '#f0f9ff',
      card: '#f0f9ff',
      cardHover: '#e0f2fe',
      statCard: '#e0f2fe',
      subcard: '#e0f2fe',
      modal: '#f0f9ff',
      modalOverlay: 'rgba(0, 0, 0, 0.5)',
      input: '#e0f2fe',
      inputFocus: '#bae6fd',
      border: '#bae6fd',
      borderLight: '#e0f2fe',
      dropdown: '#f0f9ff',
      tooltip: '#f0f9ff',       // sky-50 (light mode tooltip)
      skeleton: '#bae6fd',
      // Text colors - Sky/Blue palette (light mode)
      textPrimary: '#0c4a6e',   // sky-900
      textSecondary: '#075985', // sky-800
      textTertiary: '#0369a1',  // sky-700
      textInverse: '#e0f2fe'    // sky-100
    }
  },
  'light-clean': {
    id: 'light-clean',
    name: 'Clean Light',
    mode: 'light',
    description: tr('Pure white, high contrast'),
    colors: {
      sidebar: '#ffffff',
      sidebarHover: '#f9fafb',
      sidebarActive: '#f3f4f6',
      content: '#ffffff',
      header: '#ffffff',
      card: '#ffffff',
      cardHover: '#f9fafb',
      statCard: '#f9fafb',
      subcard: '#ffffff',
      modal: '#ffffff',
      modalOverlay: 'rgba(0, 0, 0, 0.5)',
      input: '#ffffff',
      inputFocus: '#f9fafb',
      border: '#d1d5db',
      borderLight: '#e5e7eb',
      dropdown: '#ffffff',
      tooltip: '#ffffff',       // white (light mode tooltip)
      skeleton: '#e5e7eb',
      // Text colors - Gray palette (high contrast)
      textPrimary: '#030712',   // gray-950
      textSecondary: '#1f2937', // gray-800
      textTertiary: '#4b5563',  // gray-600
      textInverse: '#ffffff'    // white
    }
  },
  'light-mint': {
    id: 'light-mint',
    name: 'Mint Light',
    mode: 'light',
    description: tr('Fresh mint green tones'),
    colors: {
      sidebar: '#d1fae5',
      sidebarHover: '#a7f3d0',
      sidebarActive: '#6ee7b7',
      content: '#ecfdf5',
      header: '#ecfdf5',
      card: '#ecfdf5',
      cardHover: '#d1fae5',
      statCard: '#d1fae5',
      subcard: '#d1fae5',
      modal: '#ecfdf5',
      modalOverlay: 'rgba(0, 0, 0, 0.5)',
      input: '#d1fae5',
      inputFocus: '#a7f3d0',
      border: '#a7f3d0',
      borderLight: '#d1fae5',
      dropdown: '#ecfdf5',
      tooltip: '#ecfdf5',       // emerald-50 (light mode tooltip)
      skeleton: '#a7f3d0',
      // Text colors - Emerald/Green palette
      textPrimary: '#064e3b',   // emerald-900
      textSecondary: '#065f46', // emerald-800
      textTertiary: '#047857',  // emerald-700
      textInverse: '#d1fae5'    // emerald-100
    }
  },
  'light-pearl': {
    id: 'light-pearl',
    name: 'Pearl',
    mode: 'light',
    description: tr('Elegant off-white with soft grays'),
    colors: {
      sidebar: '#fafafa',
      sidebarHover: '#f0f0f0',
      sidebarActive: '#e5e5e5',
      content: '#fefefe',
      header: '#fefefe',
      card: '#ffffff',
      cardHover: '#fafafa',
      statCard: '#fafafa',
      subcard: '#f5f5f5',
      modal: '#ffffff',
      modalOverlay: 'rgba(0, 0, 0, 0.4)',
      input: '#fafafa',
      inputFocus: '#f0f0f0',
      border: '#e5e5e5',
      borderLight: '#f0f0f0',
      dropdown: '#ffffff',
      tooltip: '#ffffff',       // white (light mode tooltip)
      skeleton: '#e5e5e5',
      // Text colors - Neutral palette
      textPrimary: '#171717',   // neutral-900
      textSecondary: '#404040', // neutral-700
      textTertiary: '#737373',  // neutral-500
      textInverse: '#fafafa'    // neutral-50
    }
  },
  'light-rose': {
    id: 'light-rose',
    name: 'Rose',
    mode: 'light',
    description: tr('Soft pink and rose tones'),
    colors: {
      sidebar: '#fce7f3',
      sidebarHover: '#fbcfe8',
      sidebarActive: '#f9a8d4',
      content: '#fdf2f8',
      header: '#fdf2f8',
      card: '#fdf2f8',
      cardHover: '#fce7f3',
      statCard: '#fce7f3',
      subcard: '#fce7f3',
      modal: '#fdf2f8',
      modalOverlay: 'rgba(0, 0, 0, 0.5)',
      input: '#fce7f3',
      inputFocus: '#fbcfe8',
      border: '#fbcfe8',
      borderLight: '#fce7f3',
      dropdown: '#fdf2f8',
      tooltip: '#fdf2f8',       // pink-50 (light mode tooltip)
      skeleton: '#fbcfe8',
      // Text colors - Pink palette
      textPrimary: '#831843',   // pink-800
      textSecondary: '#9d174d', // pink-700
      textTertiary: '#be185d',  // pink-600
      textInverse: '#fce7f3'    // pink-100
    }
  },
  'light-lavender': {
    id: 'light-lavender',
    name: 'Lavender',
    mode: 'light',
    description: tr('Soft purple and violet tones'),
    colors: {
      sidebar: '#ede9fe',
      sidebarHover: '#ddd6fe',
      sidebarActive: '#c4b5fd',
      content: '#f5f3ff',
      header: '#f5f3ff',
      card: '#f5f3ff',
      cardHover: '#ede9fe',
      statCard: '#ede9fe',
      subcard: '#ede9fe',
      modal: '#f5f3ff',
      modalOverlay: 'rgba(0, 0, 0, 0.5)',
      input: '#ede9fe',
      inputFocus: '#ddd6fe',
      border: '#ddd6fe',
      borderLight: '#ede9fe',
      dropdown: '#f5f3ff',
      tooltip: '#f5f3ff',       // violet-50 (light mode tooltip)
      skeleton: '#ddd6fe',
      // Text colors - Violet palette
      textPrimary: '#4c1d95',   // violet-900
      textSecondary: '#5b21b6', // violet-800
      textTertiary: '#6d28d9',  // violet-700
      textInverse: '#ede9fe'    // violet-100
    }
  },
  'light-sand': {
    id: 'light-sand',
    name: 'Sand',
    mode: 'light',
    description: tr('Warm beige and sand tones'),
    colors: {
      sidebar: '#fef3e2',
      sidebarHover: '#fde6c4',
      sidebarActive: '#fcd9a6',
      content: '#fefaf4',
      header: '#fefaf4',
      card: '#fefaf4',
      cardHover: '#fef3e2',
      statCard: '#fef3e2',
      subcard: '#fef3e2',
      modal: '#fefaf4',
      modalOverlay: 'rgba(0, 0, 0, 0.5)',
      input: '#fef3e2',
      inputFocus: '#fde6c4',
      border: '#e8d5b5',
      borderLight: '#f0e0c8',
      dropdown: '#fefaf4',
      tooltip: '#fefaf4',       // sand (light mode tooltip)
      skeleton: '#fde6c4',
      // Text colors - Orange/Amber palette
      textPrimary: '#7c2d12',   // orange-900
      textSecondary: '#9a3412', // orange-800
      textTertiary: '#c2410c',  // orange-700
      textInverse: '#fef3e2'    // orange-100
    }
  },
  'light-arctic': {
    id: 'light-arctic',
    name: 'Arctic',
    mode: 'light',
    description: tr('Cool icy blue-white palette'),
    colors: {
      sidebar: '#e0f2fe',
      sidebarHover: '#bae6fd',
      sidebarActive: '#7dd3fc',
      content: '#f0f9ff',
      header: '#f0f9ff',
      card: '#f8fbff',
      cardHover: '#e8f4fc',
      statCard: '#e0f2fe',
      subcard: '#e8f4fc',
      modal: '#f8fbff',
      modalOverlay: 'rgba(0, 0, 0, 0.4)',
      input: '#e0f2fe',
      inputFocus: '#bae6fd',
      border: '#a5d8f8',
      borderLight: '#c8e8fc',
      dropdown: '#f8fbff',
      tooltip: '#f8fbff',       // arctic white (light mode tooltip)
      skeleton: '#bae6fd',
      // Text colors - Sky palette
      textPrimary: '#0c4a6e',   // sky-900
      textSecondary: '#075985', // sky-800
      textTertiary: '#0369a1',  // sky-700
      textInverse: '#e0f2fe'    // sky-100
    }
  },
  'light-paper': {
    id: 'light-paper',
    name: 'Paper',
    mode: 'light',
    description: tr('Classic paper-like warm white'),
    colors: {
      sidebar: '#fafaf9',
      sidebarHover: '#f5f5f4',
      sidebarActive: '#e7e5e4',
      content: '#fefdfb',
      header: '#fefdfb',
      card: '#fefefe',
      cardHover: '#fafaf9',
      statCard: '#fafaf9',
      subcard: '#f5f5f4',
      modal: '#fefefe',
      modalOverlay: 'rgba(0, 0, 0, 0.4)',
      input: '#fafaf9',
      inputFocus: '#f5f5f4',
      border: '#d6d3d1',
      borderLight: '#e7e5e4',
      dropdown: '#fefefe',
      tooltip: '#fefefe',       // paper white (light mode tooltip)
      skeleton: '#e7e5e4',
      // Text colors - Stone palette
      textPrimary: '#1c1917',   // stone-900
      textSecondary: '#44403c', // stone-700
      textTertiary: '#78716c',  // stone-500
      textInverse: '#fafaf9'    // stone-50
    }
  }
}

const STORAGE_KEY_DARK = 'privycs-ui-theme-dark'
const STORAGE_KEY_LIGHT = 'privycs-ui-theme-light'
const CUSTOM_COLORS_KEY = 'privycs-ui-custom-colors'
const USER_UI_THEMES_KEY = 'privycs-user-ui-themes'
const ACTIVE_MODE_KEY = 'privycs-ui-mode'
const FONT_SANS_KEY = 'privycs-font-sans'
const FONT_MONO_KEY = 'privycs-font-mono'

// Available font families
export const FONT_OPTIONS = {
  sans: [
    { id: 'inter', name: 'Inter', value: "'Inter', system-ui, sans-serif", description: tr('Modern, clean sans-serif (Default)') },
    { id: 'system', name: 'System UI', value: "system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif", description: tr('Native system font') },
    { id: 'roboto', name: 'Roboto', value: "'Roboto', 'Helvetica Neue', Arial, sans-serif", description: tr('Google Material Design font') },
    { id: 'opensans', name: 'Open Sans', value: "'Open Sans', 'Helvetica Neue', Arial, sans-serif", description: tr('Friendly and readable') },
    { id: 'lato', name: 'Lato', value: "'Lato', 'Helvetica Neue', Arial, sans-serif", description: tr('Elegant humanist font') },
    { id: 'poppins', name: 'Poppins', value: "'Poppins', system-ui, sans-serif", description: tr('Geometric sans-serif') },
    { id: 'nunito', name: 'Nunito', value: "'Nunito', system-ui, sans-serif", description: tr('Rounded sans-serif') },
    { id: 'sourcesans', name: 'Source Sans Pro', value: "'Source Sans Pro', 'Helvetica Neue', sans-serif", description: tr('Adobe open source font') },
    { id: 'ubuntu', name: 'Ubuntu', value: "'Ubuntu', system-ui, sans-serif", description: tr('Ubuntu Linux font') },
    { id: 'montserrat', name: 'Montserrat', value: "'Montserrat', system-ui, sans-serif", description: tr('Urban typography style') }
  ],
  mono: [
    { id: 'firacode', name: 'Fira Code', value: "'Fira Code', 'Cascadia Code', Consolas, monospace", description: tr('Ligatures support (Default)') },
    { id: 'jetbrains', name: 'JetBrains Mono', value: "'JetBrains Mono', 'Fira Code', Consolas, monospace", description: tr('Designed for developers') },
    { id: 'cascadia', name: 'Cascadia Code', value: "'Cascadia Code', 'Fira Code', Consolas, monospace", description: tr('Microsoft Terminal font') },
    { id: 'sourcecodepro', name: 'Source Code Pro', value: "'Source Code Pro', Consolas, Monaco, monospace", description: tr('Adobe monospace font') },
    { id: 'robomono', name: 'Roboto Mono', value: "'Roboto Mono', 'Courier New', monospace", description: tr('Google monospace font') },
    { id: 'ubuntumono', name: 'Ubuntu Mono', value: "'Ubuntu Mono', 'Courier New', monospace", description: tr('Ubuntu terminal font') },
    { id: 'consolas', name: 'Consolas', value: "Consolas, 'Courier New', monospace", description: tr('Windows developer font') },
    { id: 'monaco', name: 'Monaco', value: "Monaco, 'Courier New', monospace", description: tr('macOS developer font') }
  ]
}

// Load user-created UI themes from localStorage
function loadUserUIThemes() {
  try {
    const saved = localStorage.getItem(USER_UI_THEMES_KEY)
    if (saved) {
      const userThemes = JSON.parse(saved)
      Object.entries(userThemes).forEach(([id, theme]) => {
        UI_THEMES[id] = theme
      })
      return userThemes
    }
  } catch (e) {
    console.warn('[UITheme] Failed to load user themes:', e)
  }
  return {}
}

// Save user UI themes to localStorage
function saveUserUIThemes(userThemes) {
  try {
    localStorage.setItem(USER_UI_THEMES_KEY, JSON.stringify(userThemes))
  } catch (e) {
    console.warn('[UITheme] Failed to save user themes:', e)
  }
}

// Save UI theme settings to server
async function saveUIThemeToServer(darkTheme, lightTheme, activeMode, customColors, userThemes) {
  try {
    await apiRequest('/api/v1/user/settings', {
      method: 'PATCH',
      body: JSON.stringify({
        ui_theme_dark: darkTheme,
        ui_theme_light: lightTheme,
        ui_mode: activeMode,
        ui_custom_colors: customColors,
        user_ui_themes: userThemes
      })
    })
  } catch (e) {
    console.warn('[UITheme] Failed to save to server:', e)
  }
}

// Load UI theme settings from server
async function loadUIThemeFromServer() {
  try {
    const data = await apiRequest('/api/v1/user/settings')
    if (data.success && data.settings) {
      applyDateTimeSettings(data.settings)
      applyLanguage(data.settings.language)
      return {
        darkTheme: data.settings.ui_theme_dark || null,
        lightTheme: data.settings.ui_theme_light || null,
        activeMode: data.settings.ui_mode || null,
        customColors: data.settings.ui_custom_colors || null,
        userThemes: data.settings.user_ui_themes || null
      }
    }
  } catch (e) {
    console.warn('[UITheme] Failed to load from server:', e)
  }
  return { darkTheme: null, lightTheme: null, activeMode: null, customColors: null, userThemes: null }
}

// Initialize user themes on module load
loadUserUIThemes()

export const useUIThemeStore = defineStore('uiTheme', () => {
  // Reactive trigger for user theme changes
  // This ref is incremented when themes are created/deleted to force computed recomputation
  const userThemesVersion = ref(0)

  // Load saved themes for each mode from localStorage
  const savedDarkTheme = localStorage.getItem(STORAGE_KEY_DARK)
  const savedLightTheme = localStorage.getItem(STORAGE_KEY_LIGHT)
  const savedMode = localStorage.getItem(ACTIVE_MODE_KEY)

  // Separate theme IDs for dark and light mode
  const darkThemeId = ref(savedDarkTheme && UI_THEMES[savedDarkTheme] ? savedDarkTheme : 'privycs-dark')
  const lightThemeId = ref(savedLightTheme && UI_THEMES[savedLightTheme] ? savedLightTheme : 'privycs-light')

  // Current active mode (dark/light/system)
  const activeMode = ref(savedMode || 'dark')

  // Computed: actual mode based on system preference if mode is 'system'
  const effectiveMode = computed(() => {
    if (activeMode.value === 'system') {
      return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
    }
    return activeMode.value
  })

  // Active theme ID based on current mode
  const activeThemeId = computed(() => {
    return effectiveMode.value === 'dark' ? darkThemeId.value : lightThemeId.value
  })

  // Custom color overrides
  const customColors = ref({})

  // Load custom colors from localStorage
  try {
    const savedCustom = localStorage.getItem(CUSTOM_COLORS_KEY)
    if (savedCustom) {
      customColors.value = JSON.parse(savedCustom)
    }
  } catch (e) {
    // ignore
  }

  // Font selections
  const savedFontSans = localStorage.getItem(FONT_SANS_KEY)
  const savedFontMono = localStorage.getItem(FONT_MONO_KEY)
  const fontSansId = ref(savedFontSans || 'inter')
  const fontMonoId = ref(savedFontMono || 'firacode')

  // Get font value by ID
  function getFontValue(type, id) {
    const options = FONT_OPTIONS[type]
    const font = options?.find(f => f.id === id)
    return font?.value || options?.[0]?.value
  }

  // Computed font values
  const fontSansValue = computed(() => getFontValue('sans', fontSansId.value))
  const fontMonoValue = computed(() => getFontValue('mono', fontMonoId.value))

  // Active theme object
  const activeTheme = computed(() => UI_THEMES[activeThemeId.value] || UI_THEMES['privycs-dark'])

  // Current mode (light/dark) - effective mode after system preference resolution
  const currentMode = computed(() => effectiveMode.value)

  // Effective colors (theme colors with custom overrides applied)
  const effectiveColors = computed(() => {
    const baseColors = activeTheme.value?.colors || UI_THEMES['privycs-dark'].colors
    return { ...baseColors, ...customColors.value }
  })

  // Get all themes for a specific mode
  function getThemesByMode(mode) {
    return Object.values(UI_THEMES).filter(t => t.mode === mode)
  }

  // Get all dark themes (depends on userThemesVersion for reactivity when user themes change)
  const darkThemes = computed(() => {
    // Access the reactive trigger to force recomputation when themes are added/deleted
    void userThemesVersion.value
    return getThemesByMode('dark')
  })

  // Get all light themes (depends on userThemesVersion for reactivity when user themes change)
  const lightThemes = computed(() => {
    // Access the reactive trigger to force recomputation when themes are added/deleted
    void userThemesVersion.value
    return getThemesByMode('light')
  })

  // Convert hex color to RGB space-separated values for Tailwind
  function hexToRgb(hex) {
    // Remove # if present
    hex = hex.replace(/^#/, '')

    // Parse hex values
    const r = parseInt(hex.substring(0, 2), 16)
    const g = parseInt(hex.substring(2, 4), 16)
    const b = parseInt(hex.substring(4, 6), 16)

    return `${r} ${g} ${b}`
  }

  // Resolve a theme colour to an "r g b" triplet for Tailwind's
  // rgba(var(--color-*) / <alpha>) tokens. A hex value passes through hexToRgb;
  // an rgb()/rgba() value is flattened over the given background hex so a
  // translucent theme colour (e.g. a "rgba(255,255,255,.08)" hairline border)
  // becomes a solid equivalent. This is required so switching to a theme whose
  // border is defined as rgba still UPDATES --color-border (previously such
  // values were skipped, leaving border-border stuck at the prior theme's
  // colour -- i.e. light borders lingering after a light->dark switch).
  function resolveColorRgb(value, bgHex) {
    if (typeof value !== 'string') return null
    const v = value.trim()
    if (v.startsWith('rgb')) {
      const m = v.match(/rgba?\(\s*(\d+)[\s,]+(\d+)[\s,]+(\d+)(?:[\s,/]+([\d.]+))?/i)
      if (!m) return null
      let r = Number(m[1]), g = Number(m[2]), b = Number(m[3])
      const a = m[4] !== undefined ? Number(m[4]) : 1
      const bh = (bgHex || '').replace(/^#/, '')
      if (a < 1 && /^[0-9a-f]{6}$/i.test(bh)) {
        const br = parseInt(bh.slice(0, 2), 16)
        const bg = parseInt(bh.slice(2, 4), 16)
        const bb = parseInt(bh.slice(4, 6), 16)
        r = Math.round(a * r + (1 - a) * br)
        g = Math.round(a * g + (1 - a) * bg)
        b = Math.round(a * b + (1 - a) * bb)
      }
      return `${r} ${g} ${b}`
    }
    return hexToRgb(v)
  }

  // Apply theme colors to CSS variables
  function applyUIColors() {
    if (typeof document === 'undefined') return

    const colors = effectiveColors.value
    const mode = effectiveMode.value
    const root = document.documentElement

    // Apply all UI color variables (hex format)
    Object.entries(colors).forEach(([key, value]) => {
      // Convert camelCase to kebab-case for CSS
      const cssKey = key.replace(/([A-Z])/g, '-$1').toLowerCase()
      root.style.setProperty(`--ui-${cssKey}`, value)
    })

    // Tailwind semantic color variables (RGB format)
    // These control bg-surface, bg-background, border-border, etc.
    const tailwindMappings = {
      // Surface colors
      '--color-surface': colors.card,
      '--color-surface-secondary': colors.statCard || colors.subcard,
      '--color-surface-tertiary': colors.subcard,
      '--color-surface-hover': colors.cardHover,
      // Background colors
      '--color-background': colors.content,
      '--color-background-secondary': colors.subcard,
      '--color-background-tertiary': colors.sidebarActive,
      // Border colors
      '--color-border': colors.border,
      '--color-border-secondary': colors.borderLight,
      // Muted color (for headers)
      '--color-muted': colors.subcard
    }

    Object.entries(tailwindMappings).forEach(([cssVar, hexValue]) => {
      // Resolve every mapping (including translucent rgba values, flattened over
      // the card background) so the property is ALWAYS refreshed on a theme
      // switch and never left stale from the previous theme.
      const rgbValue = resolveColorRgb(hexValue, colors.card)
      if (rgbValue) root.style.setProperty(cssVar, rgbValue)
    })

    // Text color defaults for themes that don't define them (user-created themes)
    const defaultDarkText = {
      textPrimary: '#f3f4f6',   // gray-100
      textSecondary: '#d1d5db', // gray-300
      textTertiary: '#9ca3af',  // gray-400
      textInverse: '#111827'    // gray-900
    }
    const defaultLightText = {
      textPrimary: '#111827',   // gray-900
      textSecondary: '#374151', // gray-700
      textTertiary: '#6b7280',  // gray-500
      textInverse: '#f3f4f6'    // gray-100
    }
    const defaults = mode === 'dark' ? defaultDarkText : defaultLightText

    // Use theme-defined text colors, fallback to defaults for user-created themes
    const textColors = {
      textPrimary: colors.textPrimary || defaults.textPrimary,
      textSecondary: colors.textSecondary || defaults.textSecondary,
      textTertiary: colors.textTertiary || defaults.textTertiary,
      textInverse: colors.textInverse || defaults.textInverse
    }

    // Set text colors in RGB format (for Tailwind CSS classes)
    root.style.setProperty('--color-text', hexToRgb(textColors.textPrimary))
    root.style.setProperty('--color-text-secondary', hexToRgb(textColors.textSecondary))
    root.style.setProperty('--color-text-tertiary', hexToRgb(textColors.textTertiary))
    root.style.setProperty('--color-text-inverse', hexToRgb(textColors.textInverse))

    // Also set text colors in HEX format (for ECharts and other JS-based components)
    root.style.setProperty('--ui-text-primary', textColors.textPrimary)
    root.style.setProperty('--ui-text-secondary', textColors.textSecondary)
    root.style.setProperty('--ui-text-tertiary', textColors.textTertiary)
    root.style.setProperty('--ui-text-inverse', textColors.textInverse)

    // Apply font families
    root.style.setProperty('--font-sans', fontSansValue.value)
    root.style.setProperty('--font-mono', fontMonoValue.value)

  }

  // Set mode (dark/light/system)
  function setMode(mode, skipServerSync = false) {
    if (['dark', 'light', 'system'].includes(mode)) {
      activeMode.value = mode
      localStorage.setItem(ACTIVE_MODE_KEY, mode)

      // The effectiveMode watcher will handle updateDocumentClass() and applyUIColors()

      if (!skipServerSync) {
        const userThemes = getUserUIThemesObject()
        saveUIThemeToServer(darkThemeId.value, lightThemeId.value, mode, customColors.value, userThemes)
      }
    }
  }

  // Update document class for Tailwind dark mode compatibility
  function updateDocumentClass() {
    if (effectiveMode.value === 'dark') {
      document.documentElement.classList.add('dark')
    } else {
      document.documentElement.classList.remove('dark')
    }
  }

  // Set theme for current mode (or specify mode explicitly)
  function setTheme(themeId, mode = null, skipServerSync = false) {
    if (!UI_THEMES[themeId]) return

    const theme = UI_THEMES[themeId]
    const targetMode = mode || theme.mode

    if (targetMode === 'dark') {
      darkThemeId.value = themeId
      localStorage.setItem(STORAGE_KEY_DARK, themeId)
    } else {
      lightThemeId.value = themeId
      localStorage.setItem(STORAGE_KEY_LIGHT, themeId)
    }

    // Clear custom colors when switching to a preset theme
    customColors.value = {}
    localStorage.removeItem(CUSTOM_COLORS_KEY)

    applyUIColors()

    if (!skipServerSync) {
      const userThemes = getUserUIThemesObject()
      saveUIThemeToServer(darkThemeId.value, lightThemeId.value, activeMode.value, {}, userThemes)
    }
  }

  // Set dark theme specifically
  function setDarkTheme(themeId, skipServerSync = false) {
    setTheme(themeId, 'dark', skipServerSync)
  }

  // Set light theme specifically
  function setLightTheme(themeId, skipServerSync = false) {
    setTheme(themeId, 'light', skipServerSync)
  }

  // Set a single custom color override
  function setCustomColor(colorKey, value) {
    customColors.value[colorKey] = value
    localStorage.setItem(CUSTOM_COLORS_KEY, JSON.stringify(customColors.value))
    applyUIColors()
  }

  // Set multiple custom colors at once
  function setCustomColors(colors, skipServerSync = false) {
    customColors.value = { ...customColors.value, ...colors }
    localStorage.setItem(CUSTOM_COLORS_KEY, JSON.stringify(customColors.value))
    applyUIColors()

    if (!skipServerSync) {
      const userThemes = getUserUIThemesObject()
      saveUIThemeToServer(darkThemeId.value, lightThemeId.value, activeMode.value, customColors.value, userThemes)
    }
  }

  // Reset custom colors to theme defaults
  function resetCustomColors() {
    customColors.value = {}
    localStorage.removeItem(CUSTOM_COLORS_KEY)
    applyUIColors()

    const userThemes = getUserUIThemesObject()
    saveUIThemeToServer(darkThemeId.value, lightThemeId.value, activeMode.value, {}, userThemes)
  }

  // Set sans-serif font
  function setFontSans(fontId) {
    const font = FONT_OPTIONS.sans.find(f => f.id === fontId)
    if (font) {
      fontSansId.value = fontId
      localStorage.setItem(FONT_SANS_KEY, fontId)
      applyUIColors()
    }
  }

  // Set monospace font
  function setFontMono(fontId) {
    const font = FONT_OPTIONS.mono.find(f => f.id === fontId)
    if (font) {
      fontMonoId.value = fontId
      localStorage.setItem(FONT_MONO_KEY, fontId)
      applyUIColors()
    }
  }

  // Reset fonts to defaults
  function resetFonts() {
    fontSansId.value = 'inter'
    fontMonoId.value = 'firacode'
    localStorage.removeItem(FONT_SANS_KEY)
    localStorage.removeItem(FONT_MONO_KEY)
    applyUIColors()
  }

  // Get user UI themes object for server sync
  function getUserUIThemesObject() {
    try {
      const saved = localStorage.getItem(USER_UI_THEMES_KEY)
      if (saved) {
        return JSON.parse(saved)
      }
    } catch (e) {
      // ignore
    }
    return {}
  }

  // Create a new user UI theme
  function createUITheme(name, mode, colors, description = '') {
    const id = 'user_ui_' + name.toLowerCase().replace(/[^a-z0-9]/g, '_') + '_' + Date.now()

    const newTheme = {
      id,
      name,
      mode,
      description: description || tr('Custom UI theme: {0}', [name]),
      colors: { ...UI_THEMES[mode === 'dark' ? 'tailwind-dark' : 'tailwind-light'].colors, ...colors },
      isUserCreated: true
    }

    UI_THEMES[id] = newTheme

    // Increment version to trigger reactive updates in computed properties
    userThemesVersion.value++

    const userThemes = getUserUIThemesObject()
    userThemes[id] = newTheme
    saveUserUIThemes(userThemes)

    // Activate the new theme
    setTheme(id)

    return newTheme
  }

  // Update an existing user UI theme
  function updateUITheme(themeId, updates) {
    if (!UI_THEMES[themeId]?.isUserCreated) {
      console.warn('[UITheme] Cannot update built-in theme:', themeId)
      return false
    }

    const theme = UI_THEMES[themeId]

    if (updates.name) theme.name = updates.name
    if (updates.description !== undefined) theme.description = updates.description
    if (updates.colors) theme.colors = { ...theme.colors, ...updates.colors }

    // Increment version to trigger reactive updates if theme name/mode changed
    userThemesVersion.value++

    const userThemes = getUserUIThemesObject()
    userThemes[themeId] = theme
    saveUserUIThemes(userThemes)

    saveUIThemeToServer(activeThemeId.value, customColors.value, userThemes)

    if (activeThemeId.value === themeId) {
      applyUIColors()
    }

    return true
  }

  // Delete a user-created UI theme
  function deleteUITheme(themeId) {
    if (!UI_THEMES[themeId]?.isUserCreated) {
      console.warn('[UITheme] Cannot delete built-in theme:', themeId)
      return false
    }

    delete UI_THEMES[themeId]

    // Increment version to trigger reactive updates in computed properties
    userThemesVersion.value++

    const userThemes = getUserUIThemesObject()
    delete userThemes[themeId]
    saveUserUIThemes(userThemes)

    if (activeThemeId.value === themeId) {
      setTheme('tailwind-dark')
    } else {
      saveUIThemeToServer(activeThemeId.value, customColors.value, userThemes)
    }

    return true
  }

  // Check if a theme is user-created
  function isUserUITheme(themeId) {
    return UI_THEMES[themeId]?.isUserCreated === true
  }

  // Get all user-created UI themes
  function getUserUIThemes() {
    return Object.values(UI_THEMES).filter(t => t.isUserCreated)
  }

  // Sync from server (call after login)
  async function syncFromServer() {
    try {
      const { darkTheme, lightTheme, activeMode: serverMode, customColors: serverCustomColors, userThemes } = await loadUIThemeFromServer()

      // Load user themes from server
      if (userThemes && Object.keys(userThemes).length > 0) {
        Object.entries(userThemes).forEach(([id, theme]) => {
          UI_THEMES[id] = theme
        })
        // Increment version to trigger reactive updates in computed properties
        userThemesVersion.value++
        saveUserUIThemes(userThemes)
      }

      // Apply custom colors from server
      if (serverCustomColors && Object.keys(serverCustomColors).length > 0) {
        customColors.value = serverCustomColors
        localStorage.setItem(CUSTOM_COLORS_KEY, JSON.stringify(serverCustomColors))
      }

      // Apply dark theme from server
      if (darkTheme && UI_THEMES[darkTheme]) {
        darkThemeId.value = darkTheme
        localStorage.setItem(STORAGE_KEY_DARK, darkTheme)
      }

      // Apply light theme from server
      if (lightTheme && UI_THEMES[lightTheme]) {
        lightThemeId.value = lightTheme
        localStorage.setItem(STORAGE_KEY_LIGHT, lightTheme)
      }

      // Apply mode from server
      if (serverMode && ['dark', 'light', 'system'].includes(serverMode)) {
        activeMode.value = serverMode
        localStorage.setItem(ACTIVE_MODE_KEY, serverMode)
        updateDocumentClass()
      }

      applyUIColors()
    } catch (e) {
      console.warn('[UITheme] Failed to sync from server:', e)
    }
  }

  // Watch for theme changes and apply
  watch(activeThemeId, () => {
    applyUIColors()
  })

  // Watch for mode changes explicitly
  watch(effectiveMode, () => {
    updateDocumentClass()
    applyUIColors()
  })

  // Watch for system preference changes when in system mode
  if (typeof window !== 'undefined') {
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
      if (activeMode.value === 'system') {
        updateDocumentClass()
        applyUIColors()
      }
    })
  }

  // Initialize on store creation - synchronous to avoid flash
  if (typeof document !== 'undefined') {
    updateDocumentClass()
    applyUIColors()
  }

  return {
    // State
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
    setMode,

    // Theme actions
    setTheme,
    setDarkTheme,
    setLightTheme,
    setCustomColor,
    setCustomColors,
    resetCustomColors,
    applyUIColors,
    updateDocumentClass,

    // User theme management
    createUITheme,
    updateUITheme,
    deleteUITheme,
    isUserUITheme,
    getUserUIThemes,

    // Font management
    fontSansId,
    fontMonoId,
    fontSansValue,
    fontMonoValue,
    setFontSans,
    setFontMono,
    resetFonts,

    // Helpers
    getThemesByMode,

    // Server sync
    syncFromServer,

    // Constants
    UI_THEMES,
    FONT_OPTIONS
  }
})
