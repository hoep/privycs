import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import { translateTemplate } from './i18n-templates.mjs'

/** All texts of the interface with the files they are used in: Map(text => Set(file)). */
export function collectTexts(root) {
  const texts = new Map()
  const add = (text, file) => texts.set(text, (texts.get(text) || new Set()).add(file.slice(root.length + 1)))
  const scan = (code, file) => {
    const visit = (n) => {
      if (ts.isCallExpression(n) && n.expression.getText() === 'tr' && n.arguments[0] && ts.isStringLiteralLike(n.arguments[0])) add(n.arguments[0].text, file)
      ts.forEachChild(n, visit)
    }
    visit(ts.createSourceFile('x.ts', code, ts.ScriptTarget.Latest, true))
  }
  const literals = (code, file) => [...code.matchAll(/'([^'\n]+)'/g)].forEach((m) => add(m[1], file))
  const walk = (dir) => readdirSync(dir, { withFileTypes: true }).forEach((e) => {
    const file = join(dir, e.name)
    if (e.isDirectory()) return walk(file)
    if (!/\.(vue|js|ts)$/.test(e.name) || /\.spec\./.test(e.name)) return
    const code = readFileSync(file, 'utf8')
    if (file.endsWith('i18n/words.js')) return literals(code, file)
    if (!e.name.endsWith('.vue')) return scan(code, file)
    translateTemplate(code, file)?.texts.forEach((t) => add(t, file))
    const { script, scriptSetup } = parse(code, { filename: file }).descriptor
    for (const block of [script, scriptSetup]) if (block) scan(block.content, file)
  })
  walk(root)
  return texts
}
