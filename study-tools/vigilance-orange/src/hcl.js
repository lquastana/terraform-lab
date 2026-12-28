import { StreamLanguage, HighlightStyle, syntaxHighlighting, indentUnit } from '@codemirror/language'
import { tags as t } from '@lezer/highlight'
const blocs = /^(terraform|provider|resource|data|ephemeral|variable|output|locals|module|moved|removed|import|check|backend|cloud|workspaces|required_providers|lifecycle|dynamic|content|validation|precondition|postcondition|assert|features|site_config|security_rule)\b/
export const hcl = StreamLanguage.define({
  name: 'hcl',
  startState: () => ({ pile: [], doc: null, prof: 0 }),
  copyState: s => ({ pile: [...s.pile], doc: s.doc, prof: s.prof }),
  token(f, e) {
    if (e.doc) { if (f.sol() && f.match(new RegExp('^\\s*' + e.doc + '\\s*$'))) { e.doc = null; return 'string' } f.skipToEnd(); return 'string' }
    const haut = e.pile.at(-1)
    if (haut === '/*') { if (f.skipTo('*/')) { f.match('*/'); e.pile.pop() } else f.skipToEnd(); return 'comment' }
    if (haut === '"') {
      if (f.match(/^[$%]\{/)) { e.pile.push('{'); return 'brace' }
      if (f.match(/^"/)) { e.pile.pop(); return 'string' }
      if (!f.match(/^(\\.|[$%](?!\{)|[^"\\$%])+/)) f.next()
      return 'string'
    }
    if (f.eatSpace()) return null
    if (f.match(/^(#|\/\/).*/)) return 'comment'
    if (f.match('/*')) { e.pile.push('/*'); return 'comment' }
    const d = f.match(/^<<-?([A-Za-z_]\w*)/); if (d) { e.doc = d[1]; return 'string' }
    if (f.match('"')) { e.pile.push('"'); return 'string' }
    if (f.match('{')) { if (haut) e.pile.push('('); e.prof++; return 'brace' }
    if (f.match('}')) { if (haut === '{') { e.pile.pop(); return 'brace' } if (haut === '(') e.pile.pop(); e.prof = Math.max(0, e.prof - 1); return 'brace' }
    if (f.match(/^[[\]()]/)) return 'bracket'
    if (f.match(/^\d+(\.\d+)?/)) return 'number'
    if (f.match(/^(true|false|null)\b/)) return 'atom'
    if (f.match(/^(for|in|if)\b/)) return 'keyword'
    if (f.match(/^(var|local|module|data|each|count|self|path|ephemeral)(?=\.)/)) return 'variableName.special'
    if (f.match(/^[A-Za-z_][\w-]*(?=\s*=[^=>])/)) return 'propertyName'
    if (f.match(/^[A-Za-z_]\w*(?=\()/)) return 'function'
    if (f.match(/^[A-Za-z_][\w-]*(?=(\s+"[^"]*")*\s*\{)/)) return 'keyword'
    if (f.match(blocs)) return 'keyword'
    if (f.match(/^[A-Za-z_][\w-]*/)) return 'variableName'
    f.next(); return 'operator'
  },
  indent(e, apres, cx) { return Math.max(0, e.prof - (/^\s*[}\])]/.test(apres) ? 1 : 0)) * cx.unit },
  languageData: { commentTokens: { line: '#' }, closeBrackets: { brackets: ['(', '[', '{', '"'] }, indentOnInput: /^\s*[}\])]$/ },
  tokenTable: { function: t.function(t.variableName) }
})
const style = HighlightStyle.define([
  { tag: t.keyword, color: '#dba6ee', fontWeight: '600' }, { tag: t.string, color: '#9bdcae' }, { tag: t.comment, color: '#93a5ac', fontStyle: 'italic' },
  { tag: t.propertyName, color: '#94c8f7' }, { tag: [t.number, t.atom], color: '#ffb880' }, { tag: t.special(t.variableName), color: '#7fd8e6', fontWeight: '600' },
  { tag: t.function(t.variableName), color: '#f2cd7a' }, { tag: t.variableName, color: '#e4ebea' }, { tag: [t.operator, t.bracket, t.brace], color: '#b0bfc4' }
])
export const langue = [hcl, syntaxHighlighting(style), indentUnit.of('  ')]
