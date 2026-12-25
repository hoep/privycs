import { describe, expect, it } from 'vitest'
import cases from '../../../internal/texts/testdata/cases.json'
import { loadServerTexts, originalMessage, serverText, serverTranslator, translateAnswer } from './server.js'

describe('texts of the server', () => {
  it('reads a message like the server does', () => {
    const translate = serverTranslator(cases.texts)
    const french = serverTranslator(cases.texts, true)
    for (const c of cases.cases) {
      expect(translate(c.text)).toBe(c.want)
      if (c.french) expect(french(c.text)).toBe(c.french)
    }
  })

  it('translates an answer and still knows the words of the server', async () => {
    const answer = { message: 'User not found', error: 'xyz abc', data: { message: 'User not found' } }
    expect(translateAnswer({ ...answer })).toEqual(answer)
    await loadServerTexts('de')
    expect(translateAnswer(answer).message).not.toBe('User not found')
    expect(answer.data.message).toBe('User not found')
    expect(answer.error).toBe('xyz abc')
    expect(originalMessage(new Error(`HTTP 404: ${answer.message}`))).toBe('User not found')
    expect(originalMessage(answer.message)).toBe('User not found')
    expect(originalMessage(null)).toBe('')
    expect(serverText(undefined)).toBe(undefined)
    expect(translateAnswer(null)).toBe(null)
    expect(translateAnswer([1])).toEqual([1])
  })
})
