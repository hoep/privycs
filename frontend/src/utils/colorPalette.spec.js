import { describe, it, expect, vi } from 'vitest'
import {
  hexToHSL,
  hslToRgbString,
  hslToHex,
  generatePalette,
  generatePaletteHex,
} from './colorPalette'

describe('hexToHSL', () => {
  it('converts pure red to HSL', () => {
    expect(hexToHSL('#ff0000')).toEqual({ h: 0, s: 100, l: 50 })
  })

  it('converts pure green and blue', () => {
    expect(hexToHSL('#00ff00')).toEqual({ h: 120, s: 100, l: 50 })
    expect(hexToHSL('#0000ff')).toEqual({ h: 240, s: 100, l: 50 })
  })

  it('treats white and black as zero saturation greys', () => {
    expect(hexToHSL('#ffffff')).toEqual({ h: 0, s: 0, l: 100 })
    expect(hexToHSL('#000000')).toEqual({ h: 0, s: 0, l: 0 })
  })

  it('accepts hex without leading hash', () => {
    expect(hexToHSL('ff0000')).toEqual({ h: 0, s: 100, l: 50 })
  })

  it('falls back to default grey on invalid input', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    expect(hexToHSL('nothex')).toEqual({ h: 0, s: 0, l: 50 })
    expect(hexToHSL('#fff')).toEqual({ h: 0, s: 0, l: 50 })
    warn.mockRestore()
  })
})

describe('hslToRgbString', () => {
  it('formats output as space separated R G B integers', () => {
    expect(hslToRgbString(0, 100, 50)).toBe('255 0 0')
    expect(hslToRgbString(120, 100, 50)).toBe('0 255 0')
    expect(hslToRgbString(240, 100, 50)).toBe('0 0 255')
  })

  it('produces grey for zero saturation', () => {
    expect(hslToRgbString(0, 0, 100)).toBe('255 255 255')
    expect(hslToRgbString(0, 0, 0)).toBe('0 0 0')
  })

  it('wraps and clamps out-of-range hue/saturation/lightness', () => {
    // hue 360 wraps to 0 (same as red)
    expect(hslToRgbString(360, 100, 50)).toBe('255 0 0')
    // saturation > 100 clamps, lightness > 100 clamps to white
    expect(hslToRgbString(0, 200, 200)).toBe('255 255 255')
  })
})

describe('hslToHex', () => {
  it('round-trips primaries to hex', () => {
    expect(hslToHex(0, 100, 50)).toBe('#ff0000')
    expect(hslToHex(120, 100, 50)).toBe('#00ff00')
    expect(hslToHex(240, 100, 50)).toBe('#0000ff')
  })

  it('zero-pads single-digit channels', () => {
    // black has all-zero channels which must each render as "00"
    expect(hslToHex(0, 0, 0)).toBe('#000000')
  })
})

describe('generatePalette', () => {
  it('returns all eleven Tailwind shades as RGB strings', () => {
    const palette = generatePalette('#4ea397')
    const keys = Object.keys(palette).map(Number).sort((a, b) => a - b)
    expect(keys).toEqual([50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950])
    for (const v of Object.values(palette)) {
      expect(v).toMatch(/^\d{1,3} \d{1,3} \d{1,3}$/)
    }
  })

  it('uses the original color exactly for the 500 shade', () => {
    const { h, s, l } = hexToHSL('#4ea397')
    expect(generatePalette('#4ea397')[500]).toBe(hslToRgbString(h, s, l))
  })
})

describe('generatePaletteHex', () => {
  it('returns the base color as the 500 shade and hex strings throughout', () => {
    const palette = generatePaletteHex('#4ea397')
    expect(palette[500]).toBe('#4ea397')
    for (const v of Object.values(palette)) {
      expect(v).toMatch(/^#[0-9a-f]{6}$/)
    }
  })
})
