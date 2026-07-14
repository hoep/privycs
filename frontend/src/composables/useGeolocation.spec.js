// @vitest-environment jsdom
import { describe, it, expect } from 'vitest'
import { useGeolocation } from './useGeolocation'

// useGeolocation's network methods need apiRequest; we only exercise its two
// PURE formatting helpers (getCountryFlag / getCountryWithFlag), which depend
// on no store, router, or fetch.

const WHITE_FLAG = '\u{1F3F3}\u{FE0F}'

describe('getCountryFlag', () => {
  const { getCountryFlag } = useGeolocation()

  it('converts a two-letter code into its regional-indicator flag', () => {
    // AT -> regional indicator A (1F1E6) + T (1F1F9)
    expect(getCountryFlag('AT')).toBe('\u{1F1E6}\u{1F1F9}')
    expect(getCountryFlag('US')).toBe('\u{1F1FA}\u{1F1F8}')
  })

  it('lowercases input is upcased before conversion', () => {
    expect(getCountryFlag('de')).toBe('\u{1F1E9}\u{1F1EA}')
  })

  it('returns the white flag for unknown / malformed codes', () => {
    expect(getCountryFlag('XX')).toBe(WHITE_FLAG)
    expect(getCountryFlag(undefined)).toBe(WHITE_FLAG)
    expect(getCountryFlag('')).toBe(WHITE_FLAG)
    expect(getCountryFlag('A')).toBe(WHITE_FLAG)
    expect(getCountryFlag('USA')).toBe(WHITE_FLAG)
  })
})

describe('getCountryWithFlag', () => {
  const { getCountryWithFlag } = useGeolocation()

  it('combines flag and country name', () => {
    const result = getCountryWithFlag({ country: 'Austria', country_code: 'AT' })
    expect(result).toBe('\u{1F1E6}\u{1F1F9} Austria')
  })

  it('returns the unknown sentinel for null input', () => {
    expect(getCountryWithFlag(null)).toBe(`${WHITE_FLAG} Unknown`)
  })

  it('uses the white flag when the country code is unusable', () => {
    const result = getCountryWithFlag({ country: 'Nowhere', country_code: 'XX' })
    expect(result).toBe(`${WHITE_FLAG} Nowhere`)
  })
})
