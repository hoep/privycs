import { language } from '@/i18n'
import { ref } from 'vue'

/**
 * Dates and times as the user has set them (User Settings > General). Every
 * date or time on a page goes through here. "auto" means the format of the
 * browser.
 */

const CACHE_KEY = 'privycs:date-time'
/** The time zone without a choice of the user, as in the column of the database. */
export const DEFAULT_TIME_ZONE = 'Europe/Vienna'
export const AUTO = 'auto'
export const DATE_FORMATS = ['YYYY-MM-DD', 'DD.MM.YYYY', 'DD/MM/YYYY', 'MM/DD/YYYY']
export const TIME_FORMATS = ['24h', '12h']

const validZone = (zone) => {
  try {
    new Intl.DateTimeFormat('en-US', { timeZone: zone })
    return true
  } catch {
    return false
  }
}

const clean = (s) => ({
  dateFormat: DATE_FORMATS.includes(s?.dateFormat) ? s.dateFormat : AUTO,
  timeFormat: TIME_FORMATS.includes(s?.timeFormat) ? s.timeFormat : AUTO,
  timeZone: s?.timeZone && validZone(s.timeZone) ? s.timeZone : DEFAULT_TIME_ZONE
})

const stored = () => {
  try { return JSON.parse(localStorage.getItem(CACHE_KEY)) } catch { return null }
}

// A ref, so that open pages follow a change. The copy in the browser is for the
// time until the settings have been loaded.
const current = ref(clean(stored()))

/** Takes the settings of the user as the API sends them; missing ones stay. */
export function applyDateTimeSettings(settings) {
  if (!settings) return
  current.value = clean({
    dateFormat: settings.date_format ?? current.value.dateFormat,
    timeFormat: settings.time_format ?? current.value.timeFormat,
    timeZone: settings.timezone ?? current.value.timeZone
  })
  try { localStorage.setItem(CACHE_KEY, JSON.stringify(current.value)) } catch { /* not kept */ }
}

const formatters = new Map()
const formatter = (locale, options) => {
  const key = `${locale}|${JSON.stringify(options)}`
  if (!formatters.has(key)) formatters.set(key, new Intl.DateTimeFormat(locale, options))
  return formatters.get(key)
}

const toDate = (value) => {
  if (value === null || value === undefined || value === '') return null
  const date = value instanceof Date ? value : new Date(value)
  return Number.isNaN(date.getTime()) ? null : date
}

const zone = () => ({ timeZone: current.value.timeZone })
const clock = () => (current.value.timeFormat === AUTO
  ? {}
  : current.value.timeFormat === '24h' ? { hourCycle: 'h23' } : { hour12: true })

const parts = (date, options) => Object.fromEntries(
  formatter('en-US', { ...options, ...zone() }).formatToParts(date).map((p) => [p.type, p.value]))

const dateText = (date, year) => {
  const format = current.value.dateFormat
  if (format === AUTO) {
    return formatter(undefined, { ...(year ? { year: 'numeric' } : {}), month: '2-digit', day: '2-digit', ...zone() }).format(date)
  }
  const p = parts(date, { year: 'numeric', month: '2-digit', day: '2-digit' })
  const pattern = year ? format : format.replace(/^YYYY-|\/YYYY$|YYYY$/, '')
  return pattern.replace('YYYY', p.year).replace('MM', p.month).replace('DD', p.day)
}
const timeText = (date, seconds) => formatter(undefined, {
  hour: '2-digit', minute: '2-digit', ...(seconds ? { second: '2-digit' } : {}), ...clock(), ...zone()
}).format(date)

/** What stands for a missing or unreadable time. */
const NONE = '-'
const shown = (value, text) => {
  const date = toDate(value)
  return date ? text(date) : NONE
}

export const showDate = (value) => shown(value, (d) => dateText(d, true))
export const showTime = (value, { seconds = true } = {}) => shown(value, (d) => timeText(d, seconds))
export const showDateTime = (value, { seconds = true, year = true } = {}) =>
  shown(value, (d) => `${dateText(d, year)} ${timeText(d, seconds)}`)
/** Day and month, for the axis of a chart. */
export const showDayMonth = (value) => shown(value, (d) => dateText(d, false))
// Names of days and months are texts, so they follow the language.
const names = () => (language() === 'en' ? 'en-GB' : language())

export const showWeekday = (value) =>
  shown(value, (d) => formatter(names(), { weekday: 'short', day: 'numeric', ...zone() }).format(d))
export const showMonth = (value) =>
  shown(value, (d) => formatter(names(), { month: 'short', year: '2-digit', ...zone() }).format(d))

const AGO = [['year', 31536000], ['month', 2592000], ['week', 604800], ['day', 86400], ['hour', 3600], ['minute', 60], ['second', 1]]
/** "3 hours ago", in the language of the user. */
export const showAgo = (value) => shown(value, (date) => {
  const seconds = Math.round((date.getTime() - Date.now()) / 1000)
  const [unit, size] = AGO.find(([, size]) => Math.abs(seconds) >= size) || AGO[AGO.length - 1]
  return new Intl.RelativeTimeFormat(names(), { numeric: 'auto' }).format(Math.trunc(seconds / size), unit)
})

const WALL_CLOCK = { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }

/** A time as <input type="datetime-local"> takes it, in the zone of the user. */
export function toInputValue(value) {
  const date = toDate(value)
  if (!date) return ''
  const p = parts(date, WALL_CLOCK)
  return `${p.year}-${p.month}-${p.day}T${p.hour}:${p.minute}`
}

/** The moment meant by the value of such an input, or null. */
export function fromInputValue(text) {
  if (!text) return null
  const wanted = Date.parse(`${text.slice(0, 16)}Z`)
  if (Number.isNaN(wanted)) return null
  // The offset of the zone depends on the moment that is looked for; the
  // second round settles it around a change of daylight saving time.
  let moment = wanted
  for (let round = 0; round < 2; round++) {
    moment += wanted - Date.parse(`${toInputValue(moment)}Z`)
  }
  return new Date(moment)
}
