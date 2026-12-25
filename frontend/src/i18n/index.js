import { Comment, Text } from 'vue'
import { WORDS } from './words.js'
import { loadServerTexts, serverText } from './server.js'

export { originalMessage, serverText, translateAnswer } from './server.js'

/**
 * The languages of the interface. A text is its own key: the source has the
 * English text, locales/<language>.json the translations of it. A text without
 * a translation is shown in English.
 *
 * Templates need nothing: plugins/i18n-templates.mjs translates their texts
 * while building. In scripts, a text for the user goes through tr().
 */

export const LANGUAGES = [
  { value: 'en', label: 'English' },
  { value: 'de', label: 'Deutsch' },
  { value: 'es', label: 'Español' },
  { value: 'fr', label: 'Français' },
  { value: 'it', label: 'Italiano' },
  { value: 'pt', label: 'Português' }
]

const CACHE_KEY = 'privycs:language'
const files = import.meta.glob('./locales/*.json')
let current = 'en'
let texts = {}

const known = (value) => LANGUAGES.some((l) => l.value === value)

export const language = () => current

/** Before the app is loaded: texts are looked up as early as in constants. */
export async function loadLanguage() {
  let wanted = 'en'
  try { wanted = localStorage.getItem(CACHE_KEY) || 'en' } catch { /* English */ }
  if (wanted === 'en' || !known(wanted)) return
  try {
    const [file] = await Promise.all([files[`./locales/${wanted}.json`](), loadServerTexts(wanted)])
    texts = file.default
    current = wanted
    document.documentElement.lang = wanted
  } catch (error) {
    console.error('Failed to load the language:', error)
  }
}

/** Takes the language of the user; a different one starts the app anew. */
export function applyLanguage(value) {
  if (!known(value) || value === current) return
  try {
    // Already asked for, so its texts could not be loaded: do not try forever.
    if ((localStorage.getItem(CACHE_KEY) || 'en') === value) return
    localStorage.setItem(CACHE_KEY, value)
    if (localStorage.getItem(CACHE_KEY) !== value) return
  } catch {
    return
  }
  window.location.reload()
}

// The one of "{0|peer|peers}" that fits the value. English plural endings are
// values too: "peer{1}" with "" or "s". French has the singular for 0 as well.
const plural = (value, one, other) => ((current === 'fr' ? /^(0|1|y|)$/ : /^(1|y|)$/).test(String(value ?? '')) ? one : other)
const PLACE = /\{(\d+)(?:\|([^|{}]*)\|([^|{}]*))?\}/g

/**
 * Translates a text. {0}, {1}, ... stand for the values; a translation can
 * also choose a word by a value: "{0} {0|Client|Clients}".
 */
export function tr(text, values) {
  const found = texts[text] ?? text
  if (!values) return found
  return found.replace(PLACE, (_, n, one, other) => (one === undefined ? values[n] ?? '' : plural(values[n], one, other)))
}

/** A state or kind that the server names, in the language of the user. */
export const word = (value) => (WORDS.has(value) ? tr(value) : value)

const capital = (text) => text.charAt(0).toUpperCase() + text.slice(1)
/** The same with a capital letter; also for a word that is not known. */
export const wordTitle = (value) => capital(String(word(value)))

// The text in a slot. An icon has none: it is no value to choose a word by,
// so it counts as one that asks for the plural.
const slotText = (nodes) => (nodes || []).map((n) => {
  if (n.type === Comment) return ''
  if (Array.isArray(n.children)) return slotText(n.children)
  return typeof n.children === 'string' ? n.children.trim() : n.type === Text ? '' : '*'
}).join('')

/** A sentence with elements in it: slot s0 is shown at {0}, and so on. */
export const TrText = (props, { slots }) => {
  const parts = [], text = tr(props.m)
  let at = 0
  for (const { 0: found, 1: n, 2: one, 3: other, index } of text.matchAll(PLACE)) {
    const nodes = slots[`s${n}`]?.()
    parts.push(text.slice(at, index), one === undefined ? nodes : plural(slotText(nodes), one, other))
    at = index + found.length
  }
  return [...parts, text.slice(at)]
}
// "u" changes with every rendering of the page, so that the slots follow it.
TrText.props = ['m', 'u']

let rendering = 0

export const i18n = {
  install(app) {
    app.config.globalProperties.$t = tr
    app.config.globalProperties.$word = word
    app.config.globalProperties.$server = serverText
    app.config.globalProperties.$u = () => ++rendering
    app.component('TrText', TrText)
  }
}
