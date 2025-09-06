// Theme Type Definitions - Privycs 2.0
// ULTRATHINK: Type-safe theme management

export interface ColorShade {
  50: string
  100: string
  200: string
  300: string
  400: string
  500: string
  600: string
  700: string
  800: string
  900: string
  950: string
}

export interface ThemeColors {
  primary: ColorShade
  secondary: ColorShade
  warning: ColorShade
  danger: ColorShade
  background: {
    default: string
    secondary: string
    tertiary: string
  }
  surface: {
    default: string
    secondary: string
    tertiary: string
  }
  text: {
    default: string
    secondary: string
    tertiary: string
    inverse: string
  }
  border: {
    default: string
    secondary: string
  }
}

export interface ThemeTypography {
  fontFamily: {
    sans: string
    mono: string
  }
  fontSize: {
    xs: string
    sm: string
    base: string
    lg: string
    xl: string
    '2xl': string
    '3xl': string
    '4xl': string
    '5xl': string
  }
}

export interface Theme {
  name: string
  colors: ThemeColors
  typography: ThemeTypography
}

export interface UserTheme {
  id: string
  userId: string
  lightTheme: Theme
  darkTheme: Theme
  currentMode: 'light' | 'dark'
  createdAt: Date
  updatedAt: Date
}

export interface UserThemeSettings {
  themeId: string
  mode: 'light' | 'dark'
  customColors?: Partial<ThemeColors>
  customTypography?: Partial<ThemeTypography>
}

// Default theme values
export const DEFAULT_PRIMARY_COLOR = '#00cdab'
export const DEFAULT_SECONDARY_COLOR = '#1f8efa'
export const DEFAULT_WARNING_COLOR = '#ffc107'
export const DEFAULT_DANGER_COLOR = '#ee423d'

// Helper function to convert hex to RGB
export function hexToRgb(hex: string): string {
  const result = /^#?([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i.exec(hex)
  return result
    ? `${parseInt(result[1], 16)} ${parseInt(result[2], 16)} ${parseInt(result[3], 16)}`
    : '0 0 0'
}

// Helper function to generate color shades from base color
export function generateColorShades(baseColor: string): ColorShade {
  // This is a simplified version - in production, use a proper color library
  const rgb = hexToRgb(baseColor)
  const [r, g, b] = rgb.split(' ').map(Number)
  
  return {
    50: `${Math.min(255, r + 100)} ${Math.min(255, g + 100)} ${Math.min(255, b + 100)}`,
    100: `${Math.min(255, r + 80)} ${Math.min(255, g + 80)} ${Math.min(255, b + 80)}`,
    200: `${Math.min(255, r + 60)} ${Math.min(255, g + 60)} ${Math.min(255, b + 60)}`,
    300: `${Math.min(255, r + 40)} ${Math.min(255, g + 40)} ${Math.min(255, b + 40)}`,
    400: `${Math.min(255, r + 20)} ${Math.min(255, g + 20)} ${Math.min(255, b + 20)}`,
    500: rgb, // Base color
    600: `${Math.max(0, r - 20)} ${Math.max(0, g - 20)} ${Math.max(0, b - 20)}`,
    700: `${Math.max(0, r - 40)} ${Math.max(0, g - 40)} ${Math.max(0, b - 40)}`,
    800: `${Math.max(0, r - 60)} ${Math.max(0, g - 60)} ${Math.max(0, b - 60)}`,
    900: `${Math.max(0, r - 80)} ${Math.max(0, g - 80)} ${Math.max(0, b - 80)}`,
    950: `${Math.max(0, r - 100)} ${Math.max(0, g - 100)} ${Math.max(0, b - 100)}`,
  }
}