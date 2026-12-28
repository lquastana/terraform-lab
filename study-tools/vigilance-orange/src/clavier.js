// Le clavier. Windows peut donner à la fenêtre du jeu une autre disposition que celle des touches
// (deux dispositions installées, une par fenêtre). On retient ce qui est imprimé sur les touches ;
// si Windows envoie autre chose, on traduit d'après la position de la touche (e.code).
import { reglages, gardeReglages, dis } from './util.js'

const rangee = (codes, t) => Object.fromEntries(codes.split(' ').map((c, i) => [c, t[i]]))
const lettres = (haut, milieu, bas) => {
  const o = {}, pose = (codes, s) => codes.forEach((c, i) => { if (s[i] && s[i] !== ' ') o[c] = [s[i], s[i].toUpperCase()] })
  pose([...'QWERTYUIOP'].map(x => 'Key' + x), haut); pose([...'ASDFGHJKL'].map(x => 'Key' + x), milieu); pose([...'ZXCVBNM'].map(x => 'Key' + x), bas)
  return o
}
const DIGITS = 'Backquote Digit1 Digit2 Digit3 Digit4 Digit5 Digit6 Digit7 Digit8 Digit9 Digit0 Minus Equal'
const SIGNES = 'BracketLeft BracketRight Backslash Semicolon Quote IntlBackslash Comma Period Slash'
// [seule, avec Maj, avec AltGr] ; un accent mort s'écrit « †^ ».
export const dispositions = {
  azerty: {
    ...lettres('azertyuiop', 'qsdfghjkl', 'wxcvbn'), KeyE: ['e', 'E', '€'], KeyM: [',', '?'],
    ...rangee(DIGITS, [['²', ''], ['&', '1'], ['é', '2', '†~'], ['"', '3', '#'], ["'", '4', '{'], ['(', '5', '['], ['-', '6', '|'], ['è', '7', '†`'], ['_', '8', '\\'], ['ç', '9', '^'], ['à', '0', '@'], [')', '°', ']'], ['=', '+', '}']]),
    ...rangee(SIGNES, [['†^', '†¨'], ['$', '£', '¤'], ['*', 'µ'], ['m', 'M'], ['ù', '%'], ['<', '>'], [';', '.'], [':', '/'], ['!', '§']])
  },
  qwerty: {
    ...lettres('qwertyuiop', 'asdfghjkl', 'zxcvbnm'),
    ...rangee(DIGITS, [['`', '~'], ['1', '!'], ['2', '@'], ['3', '#'], ['4', '$'], ['5', '%'], ['6', '^'], ['7', '&'], ['8', '*'], ['9', '('], ['0', ')'], ['-', '_'], ['=', '+']]),
    ...rangee(SIGNES, [['[', '{'], [']', '}'], ['\\', '|'], [';', ':'], ["'", '"'], ['\\', '|'], [',', '<'], ['.', '>'], ['/', '?']])
  }
}
const accents = { '^': 'aâeêiîoôuûAÂEÊIÎOÔUÛ', '¨': 'aäeëiïoöuüyÿAÄEËIÏOÖUÜ', '~': 'nñaãoõNÑAÃOÕ', '`': 'aàeèiìoòuùAÀEÈIÌOÒUÙ' }
const compose = (mort, c) => { if (c === ' ') return mort; const t = accents[mort], i = t.indexOf(c); return i >= 0 && i % 2 === 0 ? t[i + 1] : mort + c }

let windows = null, altDroit = false, mort = null, cibles = {}
export const branche = c => Object.assign(cibles, c) // le terminal et l'éditeur disent comment écrire chez eux
export const etat = () => ({ touches: reglages.clavier, windows, traduit: !!traduit() })
const traduit = () => dispositions[reglages.clavier] && windows && windows !== reglages.clavier

const verrMaj = (nom, code, e) => e.getModifierState('CapsLock') && (/^[a-zé]$/i.test(dispositions[nom][code]?.[0] || '') && code.startsWith('Key') || code === 'Semicolon' && nom === 'azerty' || nom === 'azerty' && code.startsWith('Digit'))
function signe(nom, e, altgr) {
  const t = dispositions[nom][e.code]; if (!t) return undefined
  if (altgr) return t[2] || ''
  return t[e.shiftKey !== !!verrMaj(nom, e.code, e) ? 1 : 0]
}
// Que donne Windows ? Chaque touche qui diffère entre les deux dispositions répond.
function observe(e, altgr) {
  if (altgr || e.ctrlKey || e.altKey || e.metaKey) return
  const lu = n => { const s = signe(n, e, false); return s === e.key || (s?.[0] === '†' && e.key === 'Dead') }
  const a = lu('azerty'), q = lu('qwerty'); if (a !== q) windows = a ? 'azerty' : 'qwerty'
}
async function demandeWindows() {
  try { const m = await navigator.keyboard.getLayoutMap(); windows = { a: 'azerty', q: 'qwerty' }[m.get('KeyQ')] || null } catch {}
}

function ecrit(el, texte) {
  if (el.closest('#terminal')) return cibles.terminal(texte)
  if (el.closest('.cm-content')) return cibles.editeur(texte)
  document.execCommand('insertText', false, texte)
}
function raccourci(el, e, lettre) {
  if (el.closest('#terminal')) return cibles.terminal(String.fromCharCode(lettre.toUpperCase().charCodeAt(0) & 31))
  if (el.closest('.cm-content')) return el.dispatchEvent(new KeyboardEvent('keydown', { key: e.shiftKey ? lettre.toUpperCase() : lettre, code: 'Key' + lettre.toUpperCase(), keyCode: lettre.toUpperCase().charCodeAt(0), ctrlKey: true, shiftKey: e.shiftKey, bubbles: true, cancelable: true }))
  if (lettre === 'a') el.select?.(); else if (lettre === 'z') document.execCommand('undo')
}
const saisissable = el => el?.matches?.('textarea, input:not([type=checkbox]):not([type=range]), .cm-content') ? el : null

let attendA = null
// Au premier lancement : « appuie sur la touche marquée A ».
export const demandeA = () => new Promise(f => attendA = f)
export const annuleA = () => { attendA?.(null); attendA = null }
export function choisit(nom) { reglages.clavier = nom; mort = null; gardeReglages(); dis('clavier') }

function frappe(e) {
  if (!e.isTrusted) return
  if (e.code === 'AltRight') altDroit = true
  const altgr = e.getModifierState('AltGraph') || altDroit && e.altKey || e.ctrlKey && e.altKey
  observe(e, altgr)
  if (attendA && /^(Key|Semicolon|Quote|Digit)/.test(e.code)) {
    e.preventDefault(); e.stopImmediatePropagation(); const f = attendA; attendA = null
    return f({ KeyQ: 'azerty', KeyA: 'qwerty' }[e.code] || 'windows')
  }
  const el = saisissable(document.activeElement); if (!el || !traduit() || e.metaKey || e.isComposing) return
  if (e.code === 'AltRight') return e.preventDefault() // sinon Alt ouvre le menu de la fenêtre
  if (e.code === 'Space' && mort) { e.preventDefault(); e.stopImmediatePropagation(); ecrit(el, mort); mort = null; return }
  let c = signe(reglages.clavier, e, altgr)
  if (c === undefined) { if (!/Shift|Control|Alt|Caps/.test(e.key)) mort = null; return }
  if (e.altKey && !altgr) return
  if (e.ctrlKey && !altgr) {
    c = dispositions[reglages.clavier][e.code][0]
    if (!/^[a-z]$/.test(c) || c === e.key.toLowerCase()) return
    e.preventDefault(); e.stopImmediatePropagation(); return raccourci(el, e, c)
  }
  e.preventDefault(); e.stopImmediatePropagation(); if (!c) return
  if (c[0] === '†') { if (mort) { ecrit(el, mort + c[1]); mort = null } else mort = c[1]; return }
  if (mort) { c = compose(mort, c); mort = null }
  ecrit(el, c)
}
export function monte() {
  // Sur window et en capture : avant le terminal, l'éditeur et les raccourcis du jeu.
  addEventListener('keydown', frappe, true)
  addEventListener('keyup', e => { if (e.code === 'AltRight') { altDroit = false; if (traduit()) e.preventDefault() } }, true)
  addEventListener('blur', () => { altDroit = false; mort = null }); addEventListener('focus', demandeWindows)
  return demandeWindows()
}
