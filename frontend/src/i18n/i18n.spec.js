/**
 * The texts of the interface: every one has a translation in every language,
 * with the same values in it, and every page can be built with them.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { h } from 'vue'
import { resolve } from 'node:path'
import { collectTexts } from '../../plugins/i18n-texts.mjs'
import { translateTemplate } from '../../plugins/i18n-templates.mjs'

const files = import.meta.glob('./locales/*.json', { eager: true, import: 'default' })
const languages = Object.entries(files).map(([file, texts]) => [/(\w+)\.json$/.exec(file)[1], texts])
const texts = collectTexts(resolve(__dirname, '..'))
const places = (text) => [...new Set([...text.matchAll(/\{(\d+)(?:\|[^|{}]*\|[^|{}]*)?\}/g)].map((m) => m[1]))]

const start = async (language) => {
  vi.resetModules()
  localStorage.setItem('privycs:language', language)
  const i18n = await import('./index.js')
  await i18n.loadLanguage()
  return i18n
}
afterEach(() => localStorage.removeItem('privycs:language'))

describe('translations', () => {
  it('has a file for every language to choose', async () => {
    const { LANGUAGES } = await import('./index.js')
    expect(languages.map(([l]) => l).sort()).toEqual(LANGUAGES.map((l) => l.value).filter((l) => l !== 'en').sort())
  })

  it.each(languages)('%s has all texts and no old ones', (_, translated) => {
    expect([...texts.keys()].filter((t) => !translated[t])).toEqual([])
    expect(Object.keys(translated).filter((t) => !texts.has(t))).toEqual([])
  })

  it.each(languages)('%s uses only the values that a text has', (_, translated) => {
    const wrong = Object.entries(translated).filter(([text, t]) => places(t).some((n) => !places(text).includes(n)))
    expect(wrong).toEqual([])
  })
})

describe('tr', () => {
  it('shows the English text without a translation', async () => {
    const { tr, language } = await start('en')
    expect(tr('Nobody translated {0} of {1}', [1, 'x'])).toBe('Nobody translated 1 of x')
    expect(language()).toBe('en')
  })

  it('translates and chooses a word by a value', async () => {
    const { tr } = await start('de')
    expect(tr('Cancel')).toBe('Abbrechen')
    expect(tr('{0} peer{1} selected', [1, ''])).toBe('1 Peer ausgewählt')
    expect(tr('{0} peer{1} selected', [3, 's'])).toBe('3 Peers ausgewählt')
  })

  it('has the singular for 0 in French only', async () => {
    const zero = async (l) => (await start(l)).tr('{0} peer{1} selected', [0, 's'])
    const one = async (l) => (await start(l)).tr('{0} peer{1} selected', [1, '']).replace('1', '0')
    expect(await zero('fr')).toBe(await one('fr'))
    expect(await zero('es')).not.toBe(await one('es'))
  })

  it('puts elements into a sentence', async () => {
    const { TrText } = await start('en')
    const wrapper = mount(TrText, { props: { m: 'Run {0} on the server' }, slots: { s0: () => h('code', 'top') } })
    expect(wrapper.html().replace(/\s+/g, ' ')).toBe('Run <code>top</code> on the server')
  })

  it('chooses a word by the value in an element, and the plural next to an icon', async () => {
    const { TrText } = await start('de')
    const text = (s0) => mount(TrText, { props: { m: '{0} Connected Clients' }, slots: { s0 }, attachTo: document.createElement('div') }).element.parentElement.textContent.trim()
    expect(text(() => h('b', '1'))).toBe('1 verbundener Client')
    expect(text(() => h('b', '2'))).toBe('2 verbundene Clients')
    expect(text(() => h('svg'))).toBe('verbundene Clients')
  })
})

describe('templates', () => {
  it('keeps a sentence with values and elements together', () => {
    const { code, texts: found } = translateTemplate('<template><p title="Name">Used by <b>{{ n }}</b> of {{ all }} sites</p></template>', 'x.vue')
    expect(found).toEqual(expect.arrayContaining(['Name', 'Used by {0} of {1} sites']))
    expect(code).toContain('<TrText')
  })
})
