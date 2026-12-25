/**
 * Translates what the server says: messages of the API, notifications, stored
 * errors. The server speaks English and formats its messages itself, so a
 * finished message is recognized by its pattern. The server has the same texts
 * for its e-mails, and internal/texts/texts.go must read them the same way:
 * both are tested with internal/texts/testdata/cases.json.
 */

const files = import.meta.glob('../../../internal/texts/locales/*.json')
const PLACE = /\{(\d+)(?:\|([^|{}]*)\|([^|{}]*))?\}/g
const MAX_DEPTH = 4 // a message in a message

const quote = (text) => text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

/** Makes the translating function of a language from its texts. */
export function serverTranslator(texts, french = false) {
  const patterns = []
  for (const [key, meaning] of Object.entries(texts)) {
    const found = [...key.matchAll(PLACE)]
    if (!found.length) continue
    const literals = key.split(/\{\d+\}/)
    patterns.push({
      re: new RegExp(`^${literals.map(quote).join('(.*?)')}$`, 's'),
      start: literals[0], end: literals.at(-1), size: literals.join('').length,
      places: found.map((m) => m[1]), key, meaning
    })
  }
  // The most specific one first.
  patterns.sort((a, b) => b.size - a.size || (a.key < b.key ? -1 : 1))

  const one = french ? /^(0|1|y|)$/ : /^(1|y|)$/
  const fill = (meaning, values) =>
    meaning.replace(PLACE, (_, n, single, several) => (single === undefined ? values[n] ?? '' : one.test(values[n] ?? '') ? single : several))

  // The translation, or undefined for a text that is not known.
  function translate(text, depth) {
    if (Object.hasOwn(texts, text)) return texts[text]
    if (depth === MAX_DEPTH || !text.includes(' ')) return undefined
    for (const p of patterns) {
      if (!text.startsWith(p.start) || !text.endsWith(p.end)) continue
      const m = p.re.exec(text)
      if (m) return fill(p.meaning, Object.fromEntries(p.places.map((n, i) => [n, translate(m[i + 1], depth + 1) ?? m[i + 1]])))
    }
    // Several sentences, or a reason after what failed.
    for (const between of ['\n', '. ', '; ']) {
      const at = text.indexOf(between)
      if (at < 0) continue
      const sentence = between === '. '
      const first = text.slice(0, sentence ? at + 1 : at), rest = text.slice(at + between.length)
      const a = translate(first, depth + 1), b = translate(rest, depth + 1)
      if (a !== undefined || b !== undefined) return (a ?? first) + (sentence ? ' ' : between) + (b ?? rest)
    }
    const at = text.indexOf(': ')
    if (at >= 0 && Object.hasOwn(texts, text.slice(0, at))) {
      const rest = text.slice(at + 2)
      return `${texts[text.slice(0, at)]}: ${translate(rest, depth + 1) ?? rest}`
    }
    return undefined
  }
  return (text) => translate(text, 0) ?? text
}

let translator = null
const known = new Map() // pages show the same texts again and again
const originals = new Map() // the words of the server, by what is shown

export async function loadServerTexts(language) {
  const file = files[`../../../internal/texts/locales/${language}.json`]
  if (file) translator = serverTranslator((await file()).default, language === 'fr')
}

/** A text of the server in the language of the user. */
export function serverText(text) {
  if (!translator || typeof text !== 'string' || !text) return text
  let translated = known.get(text)
  if (translated === undefined) {
    if (known.size > 2000) [known, originals].forEach((m) => m.clear())
    known.set(text, (translated = translator(text)))
    originals.set(translated, text)
  }
  return translated
}

/** Translates the message of an answer in place. */
export function translateAnswer(answer) {
  for (const field of ['message', 'error', 'warning']) {
    if (typeof answer?.[field] === 'string') answer[field] = serverText(answer[field])
  }
  return answer
}

/** What the server said, for code that decides by the words of an error or a text. */
export function originalMessage(error) {
  const text = String((typeof error === 'string' ? error : error?.message) ?? '').replace(/^HTTP \d+: /, '')
  return originals.get(text) ?? text
}
