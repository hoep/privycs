import { parse } from '@vue/compiler-sfc'
import MagicString from 'magic-string'
import ts from 'typescript'

/**
 * Translates the texts of the templates while building, see src/i18n/index.js.
 *
 *   <p>Last sync: <b>{{ at }}</b> ago</p>
 *
 * becomes one text "Last sync: {0} ago", so that a language can order its words
 * in its own way.
 */

const ELEMENT = 1, TEXT = 2, COMMENT = 3, INTERPOLATION = 5, ATTRIBUTE = 6, DIRECTIVE = 7

const TEXT_ATTRIBUTES = new Set(['title', 'placeholder', 'aria-label', 'alt', 'label', 'description', 'message',
  'hint', 'subtitle', 'confirm-text', 'cancel-text', 'confirm-label', 'cancel-label', 'text', 'sub', 'heading', 'help',
  'empty-text', 'tooltip', 'caption', 'detail', 'details', 'note', 'warning', 'action-label', 'button-text', 'search-placeholder', 'server-label', 'server-help-text', 'peer-label', 'peer-help-text', 'help-text',
  'throughput-label', 'latency-label', 'active-text', 'inactive-text', 'crumb', 'suffix'])
const isTextAttribute = (name) => TEXT_ATTRIBUTES.has(name?.replace(/[A-Z]/g, (c) => `-${c.toLowerCase()}`))
// Fields with a state or a kind from the server, see src/i18n/words.js.
const WORD_FIELD = /(^|_|[a-z](?=[A-Z]))(status|state|role|type|mode|severity|priority|level|action|category|origin)$/i
// Fields with a message from the server, see src/i18n/server.js. Not those of a log.
const MESSAGE_FIELD = /(^|_|[a-z](?=[A-Z]))(error|warning|message|detail|reason)$/i
const INLINE = new Set(['b', 'strong', 'em', 'i', 'a', 'span', 'code', 'kbd', 'small', 'u', 'br', 'router-link', 'RouterLink'])
const SKIP = new Set(['pre', 'script', 'style', 'textarea', 'code', 'kbd'])
const UNITS = new Set(['ms', 'px', 'MB', 'GB', 'KB', 'TB', 'MiB', 'GiB', 'KiB', 'Mbps', 'Kbps', 'Gbps', 'bytes', 'MHz', 'GHz', 'MTU', 'IPv4', 'IPv6'])

/** An address, a path, a name in a configuration. */
const technical = (s) => /^\S+$/.test(s) && /[@=]|:\/\/|^[./]|\.\S*\.|\w:\d|[a-z0-9]_[a-z]|^[a-z]+\d*-?\d|::|^\w+\.[a-z]+(\/|$)/.test(s)

/** Has words that somebody would have to translate. */
export const isText = (s) => !technical(s.trim()) && (s.replace(/\{\d+\}/g, ' ').match(/\p{L}{2,}\d*/gu) || []).some((w) => !UNITS.has(w))
const condense = (s) => s.replace(/[ \t\r\n\f]+/g, ' ')

/** A string for an expression inside of a template, without anything the HTML parser would read. */
const quote = (s) => `'${[...s].map((c) => (/[\\'"&<>{}`\n]/.test(c) ? `\\u${c.charCodeAt(0).toString(16).padStart(4, '0')}` : c)).join('')}'`

/** The text of a literal, a template literal or a "+" chain, with the expressions in it. */
export function textOf(node, source) {
  if (ts.isParenthesizedExpression(node)) return textOf(node.expression, source)
  if (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node)) return { text: node.text, values: [] }
  if (ts.isTemplateExpression(node)) {
    let text = node.head.text
    const values = []
    for (const span of node.templateSpans) {
      text += `{${values.length}}${span.literal.text}`
      values.push(span.expression)
    }
    return { text, values }
  }
  if (ts.isBinaryExpression(node) && node.operatorToken.kind === ts.SyntaxKind.PlusToken) {
    const left = textOf(node.left, source), right = textOf(node.right, source)
    if (!left && !right) return null
    const l = left || { text: '{0}', values: [node.left] }, r = right || { text: '{0}', values: [node.right] }
    return { text: l.text + r.text.replace(/\{(\d+)\}/g, (_, n) => `{${Number(n) + l.values.length}}`), values: [...l.values, ...r.values] }
  }
  return null
}

/** Calls found(node, text, values) for the parts of an expression that are its result. */
export function resultTexts(node, source, found, other = () => {}) {
  if (ts.isParenthesizedExpression(node) || ts.isAsExpression(node) || ts.isNonNullExpression(node)) return resultTexts(node.expression, source, found, other)
  if (ts.isConditionalExpression(node)) {
    resultTexts(node.whenTrue, source, found, other)
    return resultTexts(node.whenFalse, source, found, other)
  }
  if (ts.isBinaryExpression(node) && [ts.SyntaxKind.BarBarToken, ts.SyntaxKind.QuestionQuestionToken, ts.SyntaxKind.AmpersandAmpersandToken].includes(node.operatorToken.kind)) {
    if (node.operatorToken.kind !== ts.SyntaxKind.AmpersandAmpersandToken) resultTexts(node.left, source, found, other)
    return resultTexts(node.right, source, found, other)
  }
  const t = textOf(node, source)
  if (t) found(node, t.text, t.values)
  else other(node)
}

/** Rewrites an expression of a template. */
function expression(code, use, words = false) {
  const source = ts.createSourceFile('x.ts', `(${code})`, ts.ScriptTarget.Latest, true)
  const statement = source.statements[0]
  if (source.parseDiagnostics.length || source.statements.length !== 1 || !ts.isExpressionStatement(statement)) return code
  const rewrite = (root) => {
    const edits = []
    resultTexts(root, source, (node, text, values) => {
      if (!isText(text)) return
      const all = values.map((v) => rewrite(v))
      edits.push([node.getStart(), node.end, `$t(${quote(use(text))}${all.length ? `, [${all.join(', ')}]` : ''})`])
    }, (node) => {
      const name = ts.isPropertyAccessExpression(node) ? node.name.text : ts.isIdentifier(node) ? node.text : ''
      if (words && WORD_FIELD.test(name)) edits.push([node.getStart(), node.end, `$word(${node.getText()})`])
      else if (words && MESSAGE_FIELD.test(name) && !/^log\b/.test(node.getText())) edits.push([node.getStart(), node.end, `$server(${node.getText()})`])
    })
    let out = source.text.slice(root.getStart(), root.end)
    for (const [from, to, text] of edits.reverse()) out = out.slice(0, from - root.getStart()) + text + out.slice(to - root.getStart())
    return out
  }
  return rewrite(statement.expression.expression)
}

/** The labels in a list written into a template: :options="[{ value: 1, label: 'One' }]". */
function labels(code, use) {
  const source = ts.createSourceFile('x.ts', `(${code})`, ts.ScriptTarget.Latest, true)
  const edits = []
  const visit = (n) => {
    if (ts.isPropertyAssignment(n) && /^(label|title|description|hint)$/.test(n.name.getText())) {
      const now = expression(n.initializer.getText(), use)
      if (now !== n.initializer.getText()) edits.push([n.initializer.getStart(), n.initializer.end, now])
    } else ts.forEachChild(n, visit)
  }
  if (!source.parseDiagnostics.length) visit(source)
  let out = source.text
  for (const [from, to, text] of edits.reverse()) out = out.slice(0, from) + text + out.slice(to)
  return edits.length ? out.slice(1, -1) : code
}

/** The .vue file with its texts wrapped, and the texts. Null if there are none. */
export function translateTemplate(code, filename = 'x.vue') {
  if (!code.includes('<template')) return null
  const ast = parse(code, { filename, sourceMap: false, ignoreEmpty: false }).descriptor.template?.ast
  if (!ast) return null
  const out = new MagicString(code), texts = new Set()
  const use = (text) => { texts.add(text); return text }

  const attributes = (el) => {
    for (const p of el.props) {
      if (p.type === ATTRIBUTE && p.value && isTextAttribute(p.name) && isText(p.value.content)) {
        out.overwrite(p.loc.start.offset, p.loc.end.offset, `:${p.name}="$t(${quote(use(condense(p.value.content)))})"`)
      }
      if (p.type === DIRECTIVE && p.name === 'bind' && p.exp) {
        const now = isTextAttribute(p.arg?.content) ? expression(p.exp.content, use) : labels(p.exp.content, use)
        // An expression can hold the quotes of the attribute only as entities.
        if (now !== p.exp.content) out.overwrite(p.exp.loc.start.offset, p.exp.loc.end.offset, now.replace(/&/g, '&amp;').replace(/"/g, '&quot;'))
      }
    }
  }
  const interpolation = (n) => {
    const now = expression(n.content.content, use, true)
    if (now !== n.content.content) out.overwrite(n.loc.start.offset, n.loc.end.offset, `{{ ${now} }}`)
    return now
  }
  const has = (n, ...names) => n.props?.some((p) => p.type === DIRECTIVE && names.includes(p.name))
  const inline = (n) => n.type === INTERPOLATION || n.type === TEXT || n.type === COMMENT ||
    (n.type === ELEMENT && !has(n, 'slot') && (INLINE.has(n.tag) || (n.tag === 'template' && n.children.every(inline))))

  const children = (nodes) => {
    // A v-if and its v-else have to stay together.
    const joined = []
    for (const n of nodes) {
      if (n.type === ELEMENT && has(n, 'else', 'else-if')) {
        while (joined.length > 1 && joined[joined.length - 1].blank) joined.pop()
        joined[joined.length - 1].nodes.push(n)
      } else joined.push({ nodes: [n], blank: (n.type === TEXT && !n.content.trim()) || n.type === COMMENT })
    }
    let run = []
    const end = () => { sentence(run, joined[0], joined[joined.length - 1]); run = [] }
    for (const g of joined) {
      if (g.nodes.every(inline)) run.push(g)
      else { end(); g.nodes.forEach(node) }
    }
    end()
  }

  const sentence = (run, first, last) => {
    const opens = run[0] === first, closes = run[run.length - 1] === last
    while (run.length && run[0].blank) run.shift()
    while (run.length && run[run.length - 1].blank) run.pop()
    let text = ''
    const holes = []
    for (const g of run) {
      const n = g.nodes[0]
      if (n.type === TEXT) text += n.content
      else if (n.type !== COMMENT) { text += `{${holes.length}}`; holes.push(g) }
    }
    if (!isText(text) || !run.some((g) => g.nodes[0].type === TEXT && isText(g.nodes[0].content))) {
      run.forEach((g) => g.nodes.forEach(node))
      return
    }
    const from = run[0].nodes[0].loc.start.offset
    const lastNodes = run[run.length - 1].nodes
    const to = lastNodes[lastNodes.length - 1].loc.end.offset
    const flat = condense(text), message = flat.trim()
    // The space around the sentence stays where Vue would have kept it.
    const before = flat.startsWith(' ') && !opens ? "{{ ' ' }}" : '', after = flat.endsWith(' ') && !closes ? "{{ ' ' }}" : ''
    use(message)
    if (holes.every((g) => g.nodes[0].type === INTERPOLATION)) {
      const values = holes.map((g) => expression(g.nodes[0].content.content, use, true))
      out.overwrite(from, to, `${before}{{ $t(${quote(message)}${values.length ? `, [${values.join(', ')}]` : ''}) }}${after}`)
      return
    }
    holes.forEach((g) => g.nodes.forEach(node))
    // Everything between the holes goes away, the holes become slots.
    let at = from
    holes.forEach((g, i) => {
      const start = g.nodes[0].loc.start.offset, stop = g.nodes[g.nodes.length - 1].loc.end.offset
      if (start > at) out.remove(at, start)
      out.appendRight(start, `<template #s${i}>`)
      out.appendLeft(stop, '</template>')
      at = stop
    })
    if (to > at) out.remove(at, to)
    out.prependRight(from, `${before}<TrText :m="${quote(message)}" :u="$u()">`)
    out.appendLeft(to, `</TrText>${after}`)
  }

  const node = (n) => {
    if (n.type === INTERPOLATION) interpolation(n)
    if (n.type !== ELEMENT) return
    attributes(n)
    if (SKIP.has(n.tag) || n.props.some((p) => p.name === 'translate' && p.value?.content === 'no') || has(n, 'pre')) return
    children(n.children)
  }
  children(ast.children)
  if (!out.hasChanged()) return null
  return { code: out.toString(), map: out.generateMap({ source: filename, hires: true }), texts: [...texts] }
}

export default function i18nTemplates() {
  return {
    name: 'privycs:i18n-templates',
    enforce: 'pre',
    transform(code, id) {
      if (!id.endsWith('.vue') || id.includes('/node_modules/')) return null
      const result = translateTemplate(code, id)
      return result && { code: result.code, map: result.map }
    }
  }
}
