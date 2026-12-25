// @vitest-environment jsdom
import { describe, it, expect, beforeEach } from 'vitest'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { applyDateTimeSettings, fromInputValue, showDate, showDateTime, showDayMonth, showTime, toInputValue } from './dateTime'

const winter = '2026-12-24T22:05:09Z'
const set = (date_format, time_format, timezone) => applyDateTimeSettings({ date_format, time_format, timezone })

describe('dateTime', () => {
  beforeEach(() => set('auto', 'auto', 'UTC'))

  it('shows the format and the zone of the user', () => {
    set('DD.MM.YYYY', '24h', 'Europe/Vienna')
    expect(showDateTime(winter)).toBe('24.12.2026 23:05:09')
    expect(showDayMonth(winter)).toBe('24.12.')
    set('YYYY-MM-DD', '24h', 'Asia/Tokyo')
    expect(showDateTime(winter, { seconds: false })).toBe('2026-12-25 07:05')
    expect(showDayMonth(winter)).toBe('12-25')
    set('MM/DD/YYYY', '12h', 'America/New_York')
    expect(showDate(winter)).toBe('12/24/2026')
    expect(showTime(winter)).toMatch(/^0?5:05:09\sPM$/i)
    expect(showDayMonth(winter)).toBe('12/24')
  })

  it('writes midnight as 00', () => {
    set('auto', '24h', 'UTC')
    expect(showTime('2026-01-01T00:07:00Z', { seconds: false })).toBe('00:07')
  })

  it('falls back to Vienna and the browser for settings that make no sense', () => {
    set('nonsense', '25h', 'Mars/Base')
    expect(showDateTime(winter)).toContain('2026')
    expect(toInputValue(winter)).toBe('2026-12-24T23:05')
  })

  it('shows a dash for a missing time', () => {
    for (const value of [null, undefined, '', 'x']) expect(showDateTime(value)).toBe('-')
    expect(showDate(0)).toContain('1970')
  })

  it('keeps the settings that are not part of a change', () => {
    set('YYYY-MM-DD', '24h', 'Asia/Tokyo')
    applyDateTimeSettings({ date_format: 'DD/MM/YYYY' })
    expect(showDateTime(winter, { seconds: false })).toBe('25/12/2026 07:05')
  })

  it('reads an input in the zone of the user', () => {
    for (const zone of ['Europe/Vienna', 'America/New_York', 'Asia/Kolkata', 'UTC']) {
      set('auto', 'auto', zone)
      // Also right before and after both changes of daylight saving time.
      for (const t of ['2026-12-24T22:05:00.000Z', '2026-03-29T00:59:00.000Z', '2026-03-29T01:01:00.000Z', '2026-10-25T03:00:00.000Z']) {
        expect(fromInputValue(toInputValue(t)).toISOString()).toBe(t)
      }
    }
    expect(fromInputValue('')).toBeNull()
    expect(toInputValue(null)).toBe('')
  })

  it('is the only place that formats dates', () => {
    const found = []
    const walk = (dir) => readdirSync(dir, { withFileTypes: true }).forEach((e) => {
      const path = join(dir, e.name)
      if (e.isDirectory()) return walk(path)
      if (!/\.(vue|js|ts)$/.test(e.name) || /\.spec\./.test(e.name)) return
      if (/\.toLocale(Date|Time)String\(|new Date\([^)]*\)\.toLocaleString\(/.test(readFileSync(path, 'utf8'))) found.push(path)
    })
    walk(join(__dirname, '..'))
    expect(found).toEqual([])
  })
})
