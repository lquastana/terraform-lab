import { reglages, quand } from './util.js'
let ctx, maitre, pluie, gainPluie, sonnerie

export function reveille() {
  if (ctx) { if (ctx.state === 'suspended') ctx.resume(); return }
  ctx = new AudioContext(); maitre = ctx.createGain(); maitre.gain.value = reglages.volume; maitre.connect(ctx.destination)
  const b = ctx.createBuffer(1, ctx.sampleRate * 3, ctx.sampleRate), d = b.getChannelData(0)
  let v = 0; for (let i = 0; i < d.length; i++) { v = v * 0.86 + (Math.random() * 2 - 1) * 0.14; d[i] = v }
  pluie = ctx.createBufferSource(); pluie.buffer = b; pluie.loop = true
  const f = ctx.createBiquadFilter(); f.type = 'lowpass'; f.frequency.value = 1500
  gainPluie = ctx.createGain(); gainPluie.gain.value = 0; pluie.connect(f).connect(gainPluie).connect(maitre); pluie.start()
  meteo(derniere)
}
quand('reglages', () => maitre && maitre.gain.setTargetAtTime(reglages.volume, ctx.currentTime, 0.05))
let derniere = 0
export function meteo(n) { derniere = n; gainPluie?.gain.setTargetAtTime([0, 0, 0.1, 0.22, 0.42][n] || 0, ctx.currentTime, 2) }

function note(f, t, duree, vol = 0.1, type = 'sine') {
  if (!ctx) return
  const o = ctx.createOscillator(), g = ctx.createGain(), d = ctx.currentTime + t
  o.type = type; o.frequency.value = f; g.gain.setValueAtTime(0, d); g.gain.linearRampToValueAtTime(vol, d + 0.012); g.gain.exponentialRampToValueAtTime(0.0001, d + duree)
  o.connect(g).connect(maitre); o.start(d); o.stop(d + duree + 0.05)
}
export const message = () => { note(660, 0, 0.22, 0.07); note(880, 0.09, 0.3, 0.06) }
export const but = () => { note(523, 0, 0.3, 0.07); note(784, 0.1, 0.45, 0.07) }
export const fini = () => [392, 523, 659, 784].forEach((f, i) => note(f, i * 0.13, 0.7, 0.07))
export function sonne(oui) {
  clearInterval(sonnerie); sonnerie = null
  if (!oui) return
  const coup = () => { for (let i = 0; i < 9; i++) note(i % 2 ? 1180 : 940, i * 0.07, 0.09, 0.055, 'triangle') }
  coup(); sonnerie = setInterval(coup, 2600)
}
export function tonnerre() {
  if (!ctx) return
  const n = ctx.createBufferSource(), f = ctx.createBiquadFilter(), g = ctx.createGain(), t = ctx.currentTime
  n.buffer = pluie.buffer; n.loop = true; n.playbackRate.value = 0.35; f.type = 'lowpass'; f.frequency.value = 160
  g.gain.setValueAtTime(0, t); g.gain.linearRampToValueAtTime(1.6, t + 0.15); g.gain.exponentialRampToValueAtTime(0.001, t + 3.6)
  n.connect(f).connect(g).connect(maitre); n.start(); n.stop(t + 3.8)
}
// Les voix sont celles du navigateur. Edge propose des voix naturelles en ligne ; sans réseau, celles de Windows prennent le relais.
const distribution = {
  'Solène Drouard': { noms: ['Emma', 'Jenny', 'Aria'], femme: true }, 'Noémie Ostrowski': { noms: ['Ava', 'Michelle', 'Aria'], femme: true },
  'Edwige Tessier': { noms: ['Sonia', 'Libby', 'Jenny'], femme: true }, 'Idriss Vasseur': { noms: ['Andrew', 'Guy', 'Christopher'] },
  'Théo Lambrecht': { noms: ['Brian', 'Eric', 'Steffan'] }, 'Unknown number': { noms: ['Ryan', 'Thomas', 'Roger'], vitesse: 0.92 }
}
const synthese = window.speechSynthesis
let liste = [], muettes = false
const relit = () => { liste = (synthese?.getVoices() || []).filter(v => /^en[-_]/i.test(v.lang)) }
relit(); synthese?.addEventListener?.('voiceschanged', relit)
export function voix(qui) {
  const d = distribution[qui] || { noms: [] }, enLigne = muettes ? [] : liste.filter(v => /Natural/i.test(v.name))
  for (const n of d.noms) for (const v of enLigne) if (v.name.startsWith('Microsoft ' + n) && !/Multilingual/.test(v.name) === !['Emma', 'Ava', 'Andrew', 'Brian'].includes(n)) return v
  for (const n of d.noms) for (const v of enLigne) if (v.name.startsWith('Microsoft ' + n)) return v
  const ici = liste.filter(v => v.localService), genre = ici.filter(v => d.femme ? /Zira|Hazel|Susan|Female/i.test(v.name) : /David|Mark|George|Male/i.test(v.name))
  return genre[0] || ici[0] || null
}
let enCours = null
export function tais() { const e = enCours; enCours = null; if (e) { synthese.cancel(); e(false) } }
function lance(texte, v, vitesse) {
  return new Promise(demarre => {
    const u = new SpeechSynthesisUtterance(texte); u.voice = v; u.lang = v.lang; u.rate = vitesse || 1; u.volume = Math.min(1, reglages.volume * 1.15)
    let finir; const fin = new Promise(f => finir = f), garde = setTimeout(() => { if (enCours === finir) { enCours = null; synthese.cancel() } demarre(null) }, v.localService ? 2500 : 4000)
    u.onstart = () => { clearTimeout(garde); demarre({ fin, voix: v.name }) }
    u.onend = () => { if (enCours === finir) enCours = null; finir(true) }
    u.onerror = () => { clearTimeout(garde); const annulee = enCours !== finir; if (!annulee) enCours = null; finir(false); demarre(annulee ? { fin } : null) }
    enCours = finir; synthese.speak(u); parle.u = u // gardé en vie : sinon la fin peut ne jamais arriver
  })
}
// Dit une réplique ; rend une promesse tenue à la fin, ou null s'il n'y a pas de voix.
export async function parle(qui, texte) {
  tais(); if (!synthese || !reglages.voix || reglages.volume < 0.01) return null
  const vitesse = distribution[qui]?.vitesse, v = voix(qui); if (!v) return null
  const r = await lance(texte, v, vitesse); if (r || v.localService) return r
  muettes = true; setTimeout(() => muettes = false, 60000); const s = voix(qui); return s ? lance(texte, s, vitesse) : null
}
