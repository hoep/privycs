import { describe, it, expect, beforeAll } from 'vitest'
import { applyDateTimeSettings } from './dateTime'
import {
  formatChartTime,
  formatChartTimes,
  getTimezoneString,
  utcToLocal
} from './timezone'

// Use a fixed local Date so the formatted output is deterministic regardless
// of the host timezone: build the Date from local components, then format.
const d = new Date(2024, 2, 5, 7, 9) // 2024-03-05 07:09 local

describe('timezone', () => {
  beforeAll(() => applyDateTimeSettings({ date_format: 'DD.MM.YYYY', time_format: '24h', timezone: Intl.DateTimeFormat().resolvedOptions().timeZone }))

  describe('formatChartTime', () => {
    it('formats time (HH:mm) by default', () => {
      expect(formatChartTime(d)).toBe('07:09')
      expect(formatChartTime(d, 'time')).toBe('07:09')
    })

    it('formats datetime (DD.MM. HH:mm)', () => {
      expect(formatChartTime(d, 'datetime')).toBe('05.03. 07:09')
    })

    it('formats date (DD.MM.YYYY)', () => {
      expect(formatChartTime(d, 'date')).toBe('05.03.2024')
    })

    it('formats full (DD.MM.YYYY HH:mm)', () => {
      expect(formatChartTime(d, 'full')).toBe('05.03.2024 07:09')
    })

    it('falls back to time format for unknown format', () => {
      expect(formatChartTime(d, 'bogus')).toBe('07:09')
    })

    it('zero-pads single-digit components', () => {
      const early = new Date(2024, 0, 1, 1, 2)
      expect(formatChartTime(early, 'full')).toBe('01.01.2024 01:02')
    })

    it('returns empty string for falsy input', () => {
      expect(formatChartTime(null)).toBe('')
      expect(formatChartTime(undefined)).toBe('')
      expect(formatChartTime('')).toBe('')
    })

    it('returns empty string for invalid date', () => {
      expect(formatChartTime('not-a-date')).toBe('')
    })
  })

  describe('formatChartTimes', () => {
    it('maps an array of timestamps', () => {
      expect(formatChartTimes([d, d], 'time')).toEqual(['07:09', '07:09'])
    })

    it('returns empty array for non-array input', () => {
      expect(formatChartTimes(null)).toEqual([])
      expect(formatChartTimes('x')).toEqual([])
    })
  })

  describe('getTimezoneString', () => {
    it('returns a UTC offset string', () => {
      expect(getTimezoneString()).toMatch(/^UTC[+-]\d+(\.\d+)?$/)
    })
  })

  describe('utcToLocal', () => {
    it('returns a Date instance', () => {
      const out = utcToLocal('2024-03-05T07:09:00Z')
      expect(out).toBeInstanceOf(Date)
      expect(out.getTime()).toBe(Date.parse('2024-03-05T07:09:00Z'))
    })
  })
})
