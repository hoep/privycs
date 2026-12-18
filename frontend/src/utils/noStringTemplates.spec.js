import { describe, it, expect } from 'vitest'

// The production build of Vue has no template compiler: a component defined
// with a string `template:` option renders nothing there. The unit tests use
// the full build, so such a component passes every test and is blank in the
// app (the VPN Software status pills were, until v0.9.6.3). This guard fails
// on any string template in app code; use a render function (h) or an SFC.
const sources = import.meta.glob(['../**/*.{vue,js,ts}', '!../**/*.spec.*', '!../**/__tests__/**', '!../**/node_modules/**'], {
  query: '?raw',
  import: 'default',
  eager: true
})

describe('app code has no runtime-compiled string templates', () => {
  it('finds sources to check', () => {
    expect(Object.keys(sources).length).toBeGreaterThan(100)
  })

  it('defines no component with a string template option', () => {
    const offenders = Object.entries(sources)
      // `template:` as an object key at the start of a line, followed by a
      // string -- not text such as 'Failed to save template:'.
      .filter(([, text]) => /^\s*template:\s*[`'"]/m.test(text))
      .map(([path]) => path)
    expect(offenders).toEqual([])
  })
})
