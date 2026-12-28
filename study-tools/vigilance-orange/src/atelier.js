// L'atelier : fichiers, éditeur, terminal.
import { EditorState, Compartment } from '@codemirror/state'
import { EditorView, keymap, lineNumbers, highlightActiveLine, highlightActiveLineGutter, drawSelection } from '@codemirror/view'
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands'
import { bracketMatching, indentOnInput } from '@codemirror/language'
import { closeBrackets, closeBracketsKeymap } from '@codemirror/autocomplete'
import { searchKeymap, highlightSelectionMatches } from '@codemirror/search'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { $, h, pose, api, quand, dis, reglages } from './util.js'
import { langue } from './hcl.js'
import { branche } from './clavier.js'

let fichiers = [], ouverts = [], actif = null, vue, plie = new Set(), dossier = '', saisie = null, aEffacer = null
const etats = new Map() // chemin -> { etat, sale, date, minuterie }
const taille = new Compartment()
const theme = () => EditorView.theme({
  '&': { height: '100%', fontSize: reglages.texte + 'px', background: '#1a232a', color: '#e4ebea' }, '.cm-scroller': { fontFamily: 'var(--mono)', lineHeight: '1.5' },
  '.cm-gutters': { background: '#151d23', color: '#8a9ba3', border: 'none' }, '.cm-activeLine': { background: '#ffffff0b' }, '.cm-activeLineGutter': { background: '#2b3943', color: '#ffc88f' },
  '.cm-content': { caretColor: '#ff9d42' }, '&.cm-focused': { outline: 'none' }, '.cm-cursor': { borderLeftWidth: '3px', borderLeftColor: '#ff9d42' }, '.cm-selectionBackground, &.cm-focused .cm-selectionBackground': { background: '#7a4a1a !important' }, '&.cm-focused .cm-matchingBracket': { background: '#3f5866', outline: '1px solid #7fa3b5' }, '.cm-selectionMatch': { background: '#3a4a3a' }, '.cm-searchMatch': { background: '#6b5a1a' }
}, { dark: true })
const base = chemin => [
  lineNumbers(), highlightActiveLineGutter(), history(), drawSelection(), indentOnInput(), bracketMatching(), closeBrackets(), highlightActiveLine(), highlightSelectionMatches(),
  keymap.of([{ key: 'Mod-s', run: () => { enregistre(actif); return true }, preventDefault: true }, ...closeBracketsKeymap, ...defaultKeymap, ...searchKeymap, ...historyKeymap, indentWithTab]),
  EditorState.tabSize.of(2), taille.of(theme()), /\.(tf|tfvars|tfbackend|hcl)$/.test(chemin) ? langue : [],
 
  EditorView.updateListener.of(u => { if (u.docChanged && !u.transactions.some(t => t.annotation(venuDuDisque))) { const e = etats.get(chemin); if (e) { e.sale = true; clearTimeout(e.minuterie); e.minuterie = setTimeout(() => enregistre(chemin), 450) } onglets() } })
]
import { Annotation } from '@codemirror/state'
const venuDuDisque = Annotation.define()

async function enregistre(chemin) {
  const e = etats.get(chemin); if (!e || !e.sale) return
  clearTimeout(e.minuterie)
  if (chemin === actif) e.etat = vue.state
  const texte = e.etat.doc.toString()
  e.sale = false; e.envoi = true
  try { await api('ecrire', { chemin, texte }); e.erreur = '' } catch (x) { e.sale = true; e.erreur = x.message }
  e.envoi = false; onglets(); if (!fichiers.some(f => f.chemin === chemin)) liste()
}
export const enregistreTout = () => Promise.all([...etats.keys()].map(enregistre))

export async function ouvre(chemin) {
  dis('montre', 'atelier')
  if (!etats.has(chemin)) {
    let texte; try { texte = (await api('lire', { chemin })).texte } catch (x) { return dis('bandeau', x.message) }
    etats.set(chemin, { etat: EditorState.create({ doc: texte, extensions: base(chemin) }), sale: false })
    ouverts.push(chemin)
  }
  if (actif && etats.has(actif)) etats.get(actif).etat = vue.state
  actif = chemin; vue.setState(etats.get(chemin).etat); vue.dispatch({ effects: taille.reconfigure(theme()) })
  $('#editeur').hidden = false; $('#rien').hidden = true; onglets(); arbre(); vue.focus()
}
function ferme(chemin) {
  enregistre(chemin); etats.delete(chemin); const i = ouverts.indexOf(chemin); ouverts = ouverts.filter(x => x !== chemin)
  if (actif === chemin) { actif = null; const n = ouverts[Math.max(0, i - 1)]; if (n) ouvre(n); else { $('#editeur').hidden = true; $('#rien').hidden = false } }
  onglets(); arbre()
}
// Relit un fichier ouvert que Terraform ou le terminal vient de changer.
async function recharge(chemin) {
  const e = etats.get(chemin); if (!e || e.sale || e.envoi) return
  let texte; try { texte = (await api('lire', { chemin })).texte } catch { return ferme(chemin) }
  if (e.sale || e.envoi) return
  const st = chemin === actif ? vue.state : e.etat, avant = st.doc.toString()
  if (texte === avant) return
  let a = 0, z = 0; while (a < avant.length && a < texte.length && avant[a] === texte[a]) a++
  while (z < avant.length - a && z < texte.length - a && avant.at(-1 - z) === texte.at(-1 - z)) z++
  const tr = { changes: { from: a, to: avant.length - z, insert: texte.slice(a, texte.length - z) }, annotations: venuDuDisque.of(true) }
  if (chemin === actif) vue.dispatch(tr); else e.etat = st.update(tr).state
}
let enListe = false
export async function liste() {
  if (enListe) return; enListe = true
  try {
    const avant = new Map(fichiers.map(f => [f.chemin, f.date])); fichiers = await api('fichiers')
    const ici = new Set(fichiers.map(f => f.chemin))
    for (const c of [...ouverts]) if (!ici.has(c)) { if (!etats.get(c)?.sale && !etats.get(c)?.envoi) { etats.delete(c); ferme(c) } } else if (avant.get(c) !== fichiers.find(f => f.chemin === c).date) recharge(c)
    arbre()
  } catch {} enListe = false
}
function arbre() {
  const l = []
  for (const f of fichiers) {
    const p = f.chemin.split('/'); if (p.slice(0, -1).some((_, i) => plie.has(p.slice(0, i + 1).join('/')))) continue
    const nom = p.at(-1), marge = 8 + (p.length - 1) * 14
    if (f.dossier) l.push(h`<div class="noeud dos" style="padding-left:${marge}px" data-plie="${f.chemin}"><i>${plie.has(f.chemin) ? '▸' : '▾'}</i><span>${nom}</span><button data-neuf="${f.chemin}/" title="New file in ${nom}">+</button></div>`)
    else l.push(aEffacer === f.chemin
      ? h`<div class="noeud sup" style="padding-left:${marge}px">Delete ${nom}? <button data-oui="${f.chemin}">Yes</button><button data-nonsup>No</button></div>`
      : h`<div class="noeud ${actif === f.chemin ? 'actif' : ''} ${/tfstate|\.hcl$|tfplan/.test(nom) ? 'pale' : ''}" style="padding-left:${marge + 14}px" data-ouvre="${f.chemin}"><span>${nom}</span><button data-sup="${f.chemin}" title="Delete">×</button></div>`)
  }
  const neuf = saisie !== null ? h`<form class="saisie"><input spellcheck="false" autocomplete="off" aria-label="Path of the new file"><small>Enter to create, Esc to cancel</small></form>` : ''
  if (pose($('#arbre'), h`<div class="tete">Files <button data-neuf="${dossier ? dossier + '/' : ''}">+ file</button></div>${neuf}${l}`) && saisie !== null) { const i = $('#arbre input'); i.value = saisie; i.focus(); i.setSelectionRange(saisie.length, saisie.length) }
}
function onglets() {
  pose($('#onglets'), h`${ouverts.map(c => { const e = etats.get(c) || {}, memes = ouverts.filter(x => x.split('/').at(-1) === c.split('/').at(-1)).length > 1
    return h`<div class="onglet ${c === actif ? 'actif' : ''}" data-ouvre="${c}" title="~/infra/${c}">${memes ? c : c.split('/').at(-1)}<i class="${e.sale ? 'sale' : ''}"></i><button data-ferme="${c}" title="Close">×</button></div>` })}<span class="etat-fichier">${etats.get(actif)?.erreur || (actif ? (etats.get(actif)?.sale ? 'saving…' : 'saved') : '')}</span>`)
}

// ---- terminal ----
let term, fit, attente = '', enEnvoi = false, recu = -1, file = null
const couleurs = { background: '#10171c', foreground: '#e4ebea', cursor: '#ff9d42', cursorAccent: '#10171c', selectionBackground: '#8a4f14', black: '#2b3943', red: '#ff8f84', green: '#7fdca3', yellow: '#f2cd7a', blue: '#86bff5', magenta: '#dba6ee', cyan: '#7fd8e6', white: '#d3dcdb', brightBlack: '#93a5ac', brightRed: '#ffaaa1', brightGreen: '#a3eec0', brightYellow: '#ffe09a', brightBlue: '#abd5ff', brightMagenta: '#eac3f7', brightCyan: '#a8ecf5', brightWhite: '#ffffff' }
async function envoie() {
  if (enEnvoi) return; enEnvoi = true
  // Une seule requête à la fois : les touches arrivent dans l'ordre.
  while (attente) { const t = attente; attente = ''; try { await api('terminal/frappe', { id: '1', texte: t }) } catch { break } }
  enEnvoi = false
}
const octets = b => Uint8Array.from(atob(b), c => c.charCodeAt(0))
// Une réouverture à la fois : deux en parallèle se marchaient dessus.
let suiteTerm = Promise.resolve()
const rebranche = () => suiteTerm = suiteTerm.catch(() => {}).then(rouvre)
async function rouvre() {
  file = []; term.reset()
  const r = await api('terminal/ouvrir', { id: '1', cols: term.cols, rows: term.rows })
  term.write(octets(r.passe)); recu = r.n
  for (const m of file) if (m.n > recu) { term.write(octets(m.b)); recu = m.n }
  file = null
}
let majListe
quand('terminal', m => { if (file) return file.push(m); if (m.n <= recu) return; recu = m.n; term.write(octets(m.b)); clearTimeout(majListe); majListe = setTimeout(liste, 500) })
quand('terminal-fin', () => setTimeout(rebranche, 300))
quand('fichiers', liste)
export function ajuste() {
  if (!term || !$('#terminal').offsetWidth) return
  const c = term.cols, r = term.rows; fit.fit()
  if (c !== term.cols || r !== term.rows) { clearTimeout(ajuste.t); ajuste.t = setTimeout(() => api('terminal/taille', { id: '1', cols: term.cols, rows: term.rows }).catch(() => {}), 120) }
}
export const focus = ou => ou === 'terminal' ? term.focus() : vue.focus()
export function versDossier(d) {
  if (d === dossier) return; dossier = d
  plie = new Set(fichiers.filter(f => f.dossier && !f.chemin.includes('/') && f.chemin !== d).map(f => f.chemin)); arbre()
}
export function repart() { for (const c of ouverts) clearTimeout(etats.get(c)?.minuterie); ouverts = []; etats.clear(); actif = null; $('#editeur').hidden = true; $('#rien').hidden = false; onglets(); dossier = ''; rebranche() }

export async function monte(el) {
  el.innerHTML = `<div id="arbre"></div><div class="colonne"><div id="onglets"></div><div id="zone"><div id="editeur" hidden></div><div id="rien">Open a file on the left, or create one with "+ file".<br>Everything is saved as you type.</div></div><div id="poignee" title="Drag to change the height"></div><div id="tete-term"><b>Terminal</b><span>Ctrl+C interrupts (or copies the selection), Ctrl+V pastes, Tab completes</span><button id="clavier-ici" data-ui="reglages" title="Which keyboard the game thinks you have"></button><button id="relance" title="Close this terminal and open a new one">New terminal</button></div><div id="terminal"></div></div>`
  vue = new EditorView({ parent: $('#editeur'), state: EditorState.create({ extensions: base('') }) })
  term = new Terminal({ fontFamily: '"Cascadia Mono","Cascadia Code",Consolas,monospace', fontSize: reglages.texte - 1, lineHeight: 1.15, theme: couleurs, cursorBlink: true, cursorStyle: 'block', cursorInactiveStyle: 'outline', scrollback: 8000, minimumContrastRatio: 4.5, allowProposedApi: true })
  fit = new FitAddon(); term.loadAddon(fit); term.open($('#terminal'))
  term.onData(d => { attente += d; envoie() })
  term.attachCustomKeyEventHandler(e => {
    if (e.type !== 'keydown' || !e.ctrlKey || e.altKey) return true
    if (e.key.toLowerCase() === 'c' && (term.hasSelection() || e.shiftKey)) { navigator.clipboard.writeText(term.getSelection()).catch(() => {}); term.clearSelection(); return false }
    return e.key.toLowerCase() !== 'v' // le collage du navigateur s'en charge
  })
  branche({
    terminal: t => term.input(t, true),
    editeur: t => { const { from, to } = vue.state.selection.main, pose = () => vue.state.update({ ...vue.state.replaceSelection(t), userEvent: 'input.type', scrollIntoView: true }); if (!vue.state.facet(EditorView.inputHandler).some(f => f(vue, from, to, t, pose))) vue.dispatch(pose()) }
  })
  const clav = () => { const n = reglages.clavier; pose($('#clavier-ici'), h`${n === 'azerty' ? 'AZERTY' : n === 'qwerty' ? 'QWERTY' : 'Keyboard'}`) }; clav(); quand('clavier', clav)
  new ResizeObserver(() => ajuste()).observe($('#terminal'))
  quand('reglages', () => { term.options.fontSize = reglages.texte - 1; vue.dispatch({ effects: taille.reconfigure(theme()) }); setTimeout(ajuste, 30) })
  el.addEventListener('click', async e => {
    const b = e.target.closest('[data-neuf],[data-sup],[data-oui],[data-nonsup],[data-ferme],[data-ouvre],[data-plie],#relance'); if (!b) return
    const d = b.dataset
    if (b.id === 'relance') { await api('terminal/relance', { id: '1' }); term.focus() }
    else if ('neuf' in d) { saisie = d.neuf; $('#arbre')._s = ''; arbre() }
    else if (d.sup) { aEffacer = d.sup; arbre() }
    else if (d.oui) { aEffacer = null; etats.delete(d.oui); if (ouverts.includes(d.oui)) ferme(d.oui); await api('supprimer', { chemin: d.oui }).catch(x => dis('bandeau', x.message)); liste() }
    else if ('nonsup' in d) { aEffacer = null; arbre() }
    else if (d.ferme) ferme(d.ferme)
    else if (d.ouvre) ouvre(d.ouvre)
    else if (d.plie) { plie.has(d.plie) ? plie.delete(d.plie) : plie.add(d.plie); arbre() }
  })
  el.addEventListener('keydown', e => { if (e.key === 'Escape' && e.target.closest('.saisie')) { saisie = null; arbre() } })
  el.addEventListener('submit', async e => {
    e.preventDefault(); const c = e.target.querySelector('input').value.trim(); if (!c || c.endsWith('/')) return
    try { if (!fichiers.some(f => f.chemin === c)) await api('ecrire', { chemin: c, texte: '' }); saisie = null; await liste(); arbre(); ouvre(c) } catch (x) { dis('bandeau', x.message) }
  })
  const p = $('#poignee')
  p.addEventListener('pointerdown', e => {
    p.setPointerCapture(e.pointerId); const z = $('#zone'), y0 = e.clientY, h0 = z.offsetHeight, tot = z.parentElement.offsetHeight
    p.onpointermove = m => { z.style.flex = `0 0 ${Math.max(90, Math.min(tot - 190, h0 + m.clientY - y0))}px`; ajuste() }
    p.onpointerup = p.onlostpointercapture = () => p.onpointermove = null
  })
  await liste(); ajuste(); await rebranche()
  setInterval(() => document.hidden || liste(), 4000)
}
