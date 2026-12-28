export const $ = (s, r = document) => r.querySelector(s)
export const $$ = (s, r = document) => [...r.querySelectorAll(s)]
const code = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }
class Html extends String {}
const sur = v => v == null || v === false || v === true ? '' : v instanceof Html ? String(v) : Array.isArray(v) ? v.map(sur).join('') : String(v).replace(/[&<>"']/g, c => code[c])
// Gabarit qui échappe tout ce qui n'est pas déjà passé par h``.
export const h = (t, ...v) => new Html(t.reduce((a, x, i) => a + x + (i < v.length ? sur(v[i]) : ''), ''))
export const pose = (el, html) => { const s = String(html); if (el._s !== s) { el._s = s; el.innerHTML = s; return true } return false }

export async function api(route, corps) {
  const r = await fetch('/api/' + route, corps ? { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify(corps) } : undefined)
  const j = await r.json()
  if (j && j.erreur) throw new Error(j.erreur)
  return j
}
export const dors = ms => new Promise(r => setTimeout(r, ms))

// Petit bus d'événements, nourri par le flux du serveur et par l'écran lui-même.
const abonnes = {}
export const quand = (e, f) => (abonnes[e] ||= []).push(f)
export const dis = (e, v) => (abonnes[e] || []).forEach(f => f(v))

export const reglages = Object.assign({ texte: 15, volume: 0.7, voix: true, anime: true, marge: true, clavier: null }, JSON.parse(localStorage.getItem('vigilance-reglages') || '{}'))
export const gardeReglages = () => { localStorage.setItem('vigilance-reglages', JSON.stringify(reglages)); dis('reglages') }

// Les couleurs ANSI des journaux de runs, en HTML.
export function ansi(t) {
  let ouvert = false, out = ''
  for (const m of t.split(/(\x1b\[[0-9;]*m)/)) {
    const c = m.match(/^\x1b\[([0-9;]*)m$/)
    if (!c) { out += sur(m.replace(/\x1b\[[0-9;?]*[A-Za-z]/g, '')); continue }
    if (ouvert) { out += '</span>'; ouvert = false }
    const n = c[1].split(';').filter(x => x && x !== '0')
    if (n.length) { out += `<span class="${n.map(x => 'a' + x).join(' ')}">`; ouvert = true }
  }
  return new Html(out + (ouvert ? '</span>' : ''))
}
