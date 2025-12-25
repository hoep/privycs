/**
 * Color Palette Generator for Global Theme System
 * Generates Tailwind-compatible color palettes (50-950) from a single hex color
 * Uses HSL manipulation for consistent, visually appealing shading
 */

/**
 * Convert hex color to HSL values
 * @param {string} hex - Hex color string (e.g., '#4ea397' or '4ea397')
 * @returns {{h: number, s: number, l: number}} HSL values
 */
export function hexToHSL(hex) {
  // Remove # if present
  const cleanHex = hex.replace(/^#/, '')

  // Parse RGB values
  const result = /^([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i.exec(cleanHex)
  if (!result) {
    console.warn(`Invalid hex color: ${hex}, using default gray`)
    return { h: 0, s: 0, l: 50 }
  }

  let r = parseInt(result[1], 16) / 255
  let g = parseInt(result[2], 16) / 255
  let b = parseInt(result[3], 16) / 255

  const max = Math.max(r, g, b)
  const min = Math.min(r, g, b)
  let h = 0
  let s = 0
  const l = (max + min) / 2

  if (max !== min) {
    const d = max - min
    s = l > 0.5 ? d / (2 - max - min) : d / (max + min)

    switch (max) {
      case r:
        h = ((g - b) / d + (g < b ? 6 : 0)) / 6
        break
      case g:
        h = ((b - r) / d + 2) / 6
        break
      case b:
        h = ((r - g) / d + 4) / 6
        break
    }
  }

  return {
    h: Math.round(h * 360),
    s: Math.round(s * 100),
    l: Math.round(l * 100)
  }
}

/**
 * Convert HSL values to RGB string in "R G B" format for CSS custom properties
 * @param {number} h - Hue (0-360)
 * @param {number} s - Saturation (0-100)
 * @param {number} l - Lightness (0-100)
 * @returns {string} RGB string in "R G B" format
 */
export function hslToRgbString(h, s, l) {
  // Normalize values
  h = ((h % 360) + 360) % 360
  s = Math.max(0, Math.min(100, s)) / 100
  l = Math.max(0, Math.min(100, l)) / 100

  const a = s * Math.min(l, 1 - l)

  const f = (n) => {
    const k = (n + h / 30) % 12
    return l - a * Math.max(Math.min(k - 3, 9 - k, 1), -1)
  }

  const r = Math.round(f(0) * 255)
  const g = Math.round(f(8) * 255)
  const b = Math.round(f(4) * 255)

  return `${r} ${g} ${b}`
}

/**
 * Convert HSL to hex color string
 * @param {number} h - Hue (0-360)
 * @param {number} s - Saturation (0-100)
 * @param {number} l - Lightness (0-100)
 * @returns {string} Hex color string
 */
export function hslToHex(h, s, l) {
  const rgb = hslToRgbString(h, s, l)
  const [r, g, b] = rgb.split(' ').map(Number)
  return `#${r.toString(16).padStart(2, '0')}${g.toString(16).padStart(2, '0')}${b.toString(16).padStart(2, '0')}`
}

/**
 * Generate a full Tailwind-compatible color palette (50-950) from a base hex color
 * @param {string} hexColor - Base hex color (will become the 500 shade)
 * @returns {Object} Palette object with shades 50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950
 */
export function generatePalette(hexColor) {
  const { h, s, l } = hexToHSL(hexColor)

  // Generate shades with varying lightness and slightly reduced saturation for lighter shades
  return {
    50:  hslToRgbString(h, Math.max(s * 0.15, 5), 97),
    100: hslToRgbString(h, Math.max(s * 0.25, 8), 94),
    200: hslToRgbString(h, Math.max(s * 0.40, 15), 86),
    300: hslToRgbString(h, Math.max(s * 0.60, 25), 74),
    400: hslToRgbString(h, Math.max(s * 0.80, 40), 58),
    500: hslToRgbString(h, s, l), // Original color
    600: hslToRgbString(h, Math.min(s * 1.05, 100), Math.max(l - 8, 25)),
    700: hslToRgbString(h, Math.min(s * 1.08, 100), Math.max(l - 16, 20)),
    800: hslToRgbString(h, Math.min(s * 1.10, 100), Math.max(l - 24, 15)),
    900: hslToRgbString(h, Math.min(s * 1.12, 100), Math.max(l - 32, 10)),
    950: hslToRgbString(h, Math.min(s * 1.15, 100), Math.max(l - 40, 5))
  }
}

/**
 * Generate a palette and return as hex colors (for preview/debugging)
 * @param {string} hexColor - Base hex color
 * @returns {Object} Palette object with hex color strings
 */
export function generatePaletteHex(hexColor) {
  const { h, s, l } = hexToHSL(hexColor)

  return {
    50:  hslToHex(h, Math.max(s * 0.15, 5), 97),
    100: hslToHex(h, Math.max(s * 0.25, 8), 94),
    200: hslToHex(h, Math.max(s * 0.40, 15), 86),
    300: hslToHex(h, Math.max(s * 0.60, 25), 74),
    400: hslToHex(h, Math.max(s * 0.80, 40), 58),
    500: hexColor, // Original color
    600: hslToHex(h, Math.min(s * 1.05, 100), Math.max(l - 8, 25)),
    700: hslToHex(h, Math.min(s * 1.08, 100), Math.max(l - 16, 20)),
    800: hslToHex(h, Math.min(s * 1.10, 100), Math.max(l - 24, 15)),
    900: hslToHex(h, Math.min(s * 1.12, 100), Math.max(l - 32, 10)),
    950: hslToHex(h, Math.min(s * 1.15, 100), Math.max(l - 40, 5))
  }
}

/**
 * Apply a color palette to CSS custom properties on the document root
 * @param {string} colorName - Name of the color (e.g., 'success', 'error')
 * @param {string} hexColor - Base hex color
 */
export function applyPaletteToCssVars(colorName, hexColor) {
  const root = document.documentElement
  const palette = generatePalette(hexColor)

  Object.entries(palette).forEach(([shade, rgb]) => {
    root.style.setProperty(`--color-${colorName}-${shade}`, rgb)
  })
}

/**
 * Apply multiple color palettes to CSS custom properties
 * @param {Object} colors - Object with color names as keys and hex values as values
 */
export function applyAllPalettesToCssVars(colors) {
  Object.entries(colors).forEach(([name, hex]) => {
    applyPaletteToCssVars(name, hex)
  })
}
