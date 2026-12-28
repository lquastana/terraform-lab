import '@xterm/xterm/css/xterm.css'
import './style.css'
import { $, $$, h, pose, api, dors, quand, dis, reglages, gardeReglages } from './util.js'
import * as son from './son.js'
import * as bureau from './bureau.js'
import * as atelier from './atelier.js'
import * as nav from './navigateur.js'
import * as clavier from './clavier.js'

let etat = null, vues = ['messages'], duo = innerWidth > 1700, enJeu = false, filtre = 'tout', choisi = null, verif = false, appel = null, panneau = null, services = [], missionPliee = false
window.__jeu = { get etat() { return etat }, bureau }

// ---- état du serveur ----
async function charge() {
  const avant = etat; etat = await api('etat'); services = etat.services; bureau.services(services)
  if (enJeu) { bureau.meteo(etat.chapitres[(etat.chapitre || 1) - 1].meteo, etat.heure); son.meteo(etat.chapitres[(etat.chapitre || 1) - 1].meteo) }
  if (etat.mission) atelier.versDossier(etat.mission.dossier)
  dessine(); if (!avant) return
  if (etat.mission && avant.mission && etat.mission.titre !== avant.mission.titre && enJeu) annonce(avant.mission.titre)
}
let enCharge = false, encore = false
const recharge = async () => { if (enCharge) { encore = true; return } enCharge = true; do { encore = false; try { await charge() } catch {} } while (encore); enCharge = false }
quand('etat', recharge); quand('but', () => { son.but(); recharge() }); quand('verif', v => { verif = v; $('#mission')?.classList.toggle('verif', v) })
quand('services', l => { services = l; bureau.services(l); barre() })
quand('evt', e => { if (!enJeu) return recharge(); recharge(); if (e.genre === 'mail' || e.genre === 'tchat') { son.message(); toast(e) } })
quand('navigue', u => nav.va(u)); quand('montre', v => montre(v)); quand('bandeau', t => bandeau(t))
quand('preparation', v => { if (v) voile(h`<div class="attente"><p>Setting up…</p><small>The real Terraform is building what existed before you arrived. A few seconds.</small></div>`, 'prep'); else if (panneau === 'prep') voile(null) })
quand('chapitre', () => { atelier.repart(); nav.chargeCatalogue(); choisi = null })
quand('posture', p => setTimeout(() => atelier.ajuste(), p ? 950 : 0)); quand('chapitre-fini', n => finChapitre(n)); quand('epilogue', () => {})

function flux() {
  const s = new EventSource('/api/flux'); let coupe = false
  s.onmessage = m => { const { genre, v } = JSON.parse(m.data); dis(genre, v) }
  s.onerror = () => { coupe = true; bandeau('The game stopped responding. Your progress is saved: close this window and start Jouer.cmd again.', true) }
  s.onopen = () => { if (coupe) { coupe = false; bandeau(null); location.reload() } }
}

// ---- écran du poste ----
const genres = { mail: 'Mail', tchat: 'Chat', appel: 'Call', visite: 'Visit' }
const nonLus = () => (etat?.evts || []).filter(e => !e.lu && (e.genre === 'mail' || e.genre === 'tchat'))
const attend = () => (etat?.evts || []).filter(e => !e.lu && (e.genre === 'appel' || e.genre === 'visite'))
const icones = {
  messages: 'M3 6h18v12H3zM3 7l9 6 9-6', atelier: 'M8 7l-5 5 5 5M16 7l5 5-5 5M13.500 5l-3 14', navigateur: 'M12 3a9 9 0 100 18 9 9 0 000-18zM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18'
}
const icone = k => h`<svg viewBox="0 0 24 24" aria-hidden="true"><path d="${icones[k]}"/></svg>`
const noms = { messages: 'Messages', atelier: 'Workshop', navigateur: 'Browser' }

export function montre(v) {
  if (!duo) vues = [v]
  else if (!vues.includes(v)) vues = v === 'atelier' ? ['atelier', vues.at(-1) === 'atelier' ? vues[0] : vues.at(-1)] : vues.includes('atelier') || vues.length < 2 ? [vues.includes('atelier') ? 'atelier' : vues[0], v] : [v]
  if (vues.length === 2 && vues[0] === vues[1]) vues = [v]
  dispose(); dessine(); if (v === 'navigateur') nav.redessine()
}
function dispose() { $$('.vue').forEach(x => { const i = vues.indexOf(x.id.slice(2)); x.hidden = i < 0; x.style.order = i }); $('#vues').classList.toggle('duo', vues.length > 1); atelier.ajuste(); if (vues.includes('navigateur')) nav.redessine() }
function dessine() { if (!etat) return; barre(); dock(); messages(); mission(); pied(); if (!appel) presente() }
function barre() {
  const ko = services.filter(s => !s.ok)
  pose($('#barre'), h`<button data-ui="menu" class="menu-bouton">Menu</button><b class="marque">Ormélis</b><span class="services">${ko.length ? ko.map(s => h`<span class="ko">${s.nom} down</span>`) : services.length ? h`<span class="oksvc">All services up</span>` : ''}</span><span class="droite"><button data-ui="duo" class="${duo ? 'actif' : ''}" title="Show two applications side by side">Side by side</button><time>${etat.heure}</time></span>`)
}
function dock() { const n = nonLus().length; pose($('#dock'), h`${Object.keys(noms).map(k => h`<button data-vue="${k}" class="${vues.includes(k) ? 'actif' : ''}">${icone(k)}<span>${noms[k]}</span>${k === 'messages' && n ? h`<em>${n}</em>` : ''}</button>`)}`) }

const cle = e => e.chapitre + '/' + e.id
const extrait = e => e.objet || (e.texte || (e.repliques || []).map(r => r.texte).join(' ')).slice(0, 90)
function messages() {
  const tous = [...etat.evts].reverse(), l = filtre === 'tout' ? tous : tous.filter(e => filtre === 'appel' ? e.genre === 'appel' || e.genre === 'visite' : e.genre === filtre)
  if (!choisi || !etat.evts.some(e => cle(e) === choisi)) choisi = null
  const c = etat.evts.find(e => cle(e) === choisi)
  if (c && !c.lu && c.genre !== 'appel' && c.genre !== 'visite' && vues.includes('messages') && enJeu && bureau.penchee()) lu(c)
  const change = pose($('#v-messages'), h`<div class="liste"><div class="filtres">${[['tout', 'All'], ['mail', 'Mail'], ['tchat', 'Chat'], ['appel', 'Calls']].map(([k, t]) => h`<button data-filtre="${k}" class="${filtre === k ? 'actif' : ''}">${t}</button>`)}</div><div class="defile">${l.map(e => h`<button class="ligne ${cle(e) === choisi ? 'actif' : ''} ${e.lu ? '' : 'neuf'}" data-lire="${cle(e)}"><b>${e.de}</b><time>${e.heure}</time><small>${genres[e.genre]}</small><span>${extrait(e)}</span></button>`)}${l.length ? '' : h`<p class="vide">Nothing here yet.</p>`}</div></div><div class="lecture">${c ? lecture(c) : h`<p class="vide">Pick a message on the left.</p>`}</div>`)
  if (change && c?.genre === 'tchat') { const z = $('.lecture'); z.scrollTop = z.scrollHeight }
}
function lecture(e) {
  const tete = h`<header><h2>${e.objet || e.de}</h2><p>${e.objet ? 'From ' + e.de + ', ' : genres[e.genre] + ', '}${e.heure}</p></header>`
  if (e.genre === 'mail') return h`${tete}<div class="corps">${e.texte.split(/\n\n+/).map(p => /^ {2,}\S/.test(p) ? h`<pre>${p.replace(/^ {2}/gm, '')}</pre>` : h`<p>${p.replace(/^\n+/, '')}</p>`)}</div>`
  if (e.genre === 'tchat') return h`<header><h2>${e.de}</h2><p>Chat</p></header><div class="bulles">${etat.evts.filter(x => x.genre === 'tchat' && x.de === e.de).map(x => h`<div class="${cle(x) === cle(e) ? 'ici' : ''}"><time>${x.heure}</time>${x.texte}</div>`)}</div>`
  return h`${tete}${e.lu ? '' : h`<p><button class="fort" data-decroche="${cle(e)}">${e.genre === 'appel' ? 'Answer now' : 'Listen'}</button></p>`}${e.lu ? h`<dl class="echange">${e.repliques.map(r => h`<dt>${r.qui === 'toi' ? 'You' : r.qui.split(' ')[0]}</dt><dd>${r.texte}</dd>`)}</dl>` : ''}`
}
const lu = e => { e.lu = true; return api('histoire', { action: 'lu', id: e.id, chapitre: e.chapitre }).catch(() => {}) }

// Sépare la prose et le code dans un indice.
const estCode = p => /^( {2,}\S|terraform |resource |variable |module "|moved|removed|import \{|output |provider |locals|data "|ephemeral |check |git |grep |rm |TF_|lifecycle|address |vault =|\}|nova_vm\.|cloud |administrator_)/.test(p) && !/[.:]$/.test(p.trim()) && !/[a-z]\. [A-Z]/.test(p.split('\n')[0])
function indice(t) {
  const blocs = []
  for (const p of t.split(/\n\n+/)) { const c = estCode(p), d = blocs.at(-1); if (c && d?.c) d.t += '\n\n' + p; else blocs.push({ c, t: p }) }
  return blocs.map(b => b.c ? h`<pre>${b.t}</pre>` : h`<p>${b.t}</p>`)
}
const nomDoc = d => d.startsWith('guide:') ? { 'guide:versions': 'Versions', 'guide:flows': 'Core workflow', 'guide:variables': 'Variables', 'guide:etat': 'State and backends', 'guide:repeter': 'count, for_each, dynamic', 'guide:deplacer': 'Moving, importing', 'guide:expressions': 'Expressions', 'guide:conditions': 'Conditions', 'guide:dependances': 'Dependencies', 'guide:secrets': 'Secrets', 'guide:modules': 'Modules', 'guide:logs': 'Logs', 'guide:hcp': 'HCP Terraform' }[d] : d.startsWith('module:') ? 'Module ' + d.split('/')[1] : 'Provider ' + d
function mission() {
  const m = etat.mission, ch = etat.chapitres[(etat.chapitre || 1) - 1], el = $('#mission'); el.classList.toggle('plie', missionPliee)
  if (missionPliee) return pose(el, h`<button data-ui="mission" title="Show the task">◂ Task</button>`)
  if (!m) return pose(el, h`<div class="haut"><small>${ch.titre}</small><h2>Done.</h2></div><p>This hour of the day is over.</p><button class="fort" data-ui="suite">Continue</button>`)
  const n = m.indices?.length || 0
  pose(el, h`<div class="haut"><small>${etat.heure} · ${ch.titre} (${etat.etape + 1} of ${ch.etapes})</small><button data-ui="mission" title="Fold">▸</button><h2>${m.titre}</h2></div>
  <p class="consigne">${m.consigne}</p><p class="ou">Working folder: <code>cd ~/infra/${m.dossier}</code></p>
  <h3>What has to be true</h3><ul class="buts">${m.buts.map(b => h`<li class="${b.fait ? 'fait' : ''}"><i>${b.fait ? '✓' : ''}</i><div>${b.texte}${!b.fait && b.manque ? h`<small>${b.manque}</small>` : ''}</div></li>`)}</ul><p class="enverif">Checking…</p>
  <h3>To read in the browser</h3><p class="docs">${m.docs.map(d => h`<button data-va="doc:${d}">${nomDoc(d)}</button>`)}</p>
  <h3>Need a hand?</h3>${(m.indices || []).map((t, i) => h`<details class="indice" ${i === n - 1 ? 'open' : ''}><summary>${i === m.indices_total - 1 ? 'A complete solution' : 'Hint ' + (i + 1)}</summary>${indice(t)}</details>`)}${n < m.indices_total ? h`<button data-ui="indice">${n === 0 ? 'Point me in the right direction' : n === m.indices_total - 1 ? 'Show a complete solution' : 'One more hint'}</button><small class="reste">${m.indices_total - n} left, no penalty</small>` : ''}`)
}
function pied() {
  if (!enJeu) return pose($('#pied'), '')
  const p = bureau.penchee(), a = attend()[0]
  pose($('#pied'), h`${a && !appel ? h`<button class="sonne" data-decroche="${cle(a)}">${a.genre === 'appel' ? h`<b>${a.de}</b> is calling: pick up` : h`<b>${a.de}</b> is at your desk: look up`}</button>` : ''}<button data-ui="posture">${p ? 'Lean back' : 'Back to the screen'}</button>`)
}
function toast(e) {
  const d = document.createElement('button'); d.className = 'toast'; d.dataset.lire = cle(e); d.innerHTML = h`<b>${e.de}</b><span>${extrait(e)}</span>`
  $('#toasts').append(d); while ($('#toasts').children.length > 3) $('#toasts').firstChild.remove(); setTimeout(() => d.remove(), 9000)
}
let effaceB
function bandeau(t, reste) { clearTimeout(effaceB); const b = $('#bandeau'); b.hidden = !t; b.textContent = t || ''; if (t && !reste) effaceB = setTimeout(() => b.hidden = true, 7000) }
function annonce(t) { son.but(); const d = document.createElement('div'); d.className = 'toast ok'; d.innerHTML = h`<b>Done: ${t}</b><span>What comes next is on the right.</span>`; $('#toasts').append(d); setTimeout(() => d.remove(), 6000) }

// ---- appels et visites ----
let sonneRe = null
function presente() {
  const a = enJeu && !panneau ? attend()[0] : null, qui = a?.genre === 'appel' ? cle(a) : null
  if (qui !== sonneRe) { sonneRe = qui; son.sonne(!!qui); bureau.appelle(qui ? a.de : null) }
  const v = a?.genre === 'visite' ? a.de : null; bureau.recoit(v ? (v.startsWith('Théo') ? 'theo' : 'solene') : null)
}
const visages = { 'Solène Drouard': ['SD', '#8c3f52'], 'Idriss Vasseur': ['IV', '#1f5f8b'], 'Théo Lambrecht': ['TL', '#3f7f9b'], 'Edwige Tessier': ['ET', '#1f7a4d'], 'Noémie Ostrowski': ['NO', '#5b4a8a'] }
async function decroche(k) {
  const e = etat.evts.find(e => cle(e) === k); if (!e || appel) return
  appel = e; son.sonne(false); sonneRe = null; bureau.appelle(null); if (e.genre === 'appel') bureau.ecranTel(e.de)
  const etait = bureau.penchee(); if (e.genre === 'visite') { bureau.recoit(e.de.startsWith('Théo') ? 'theo' : 'solene'); bureau.seplace(false) }
  pied(); const d = $('#dialogue'); d.hidden = false
  for (const [i, r] of e.repliques.entries()) {
    const moi = r.qui === 'toi', [ini, coul] = visages[r.qui] || ['?', '#51626d']
    const suivante = e.repliques[i + 1], bout = !suivante ? (e.genre === 'appel' ? 'Hang up' : 'Back to work') : suivante.qui === 'toi' ? suivante.texte : 'Go on'
    if (moi) continue
    d.innerHTML = h`<div class="boite"><i class="visage" style="background:${coul}">${ini}</i><div><b>${r.qui}</b><p>${r.texte}</p><button class="${suivante?.qui === 'toi' ? 'replique' : ''}" data-suite>${bout}</button></div></div>`
    const b = $('[data-suite]', d); if (!document.activeElement?.closest('#terminal,#editeur')) b.focus({ preventScroll: true })
    let passe; const clic = new Promise(f => passe = f); b.onclick = () => passe('clic')
    bureau.parle(true); const v = await Promise.race([son.parle(r.qui, r.texte), clic])
    if (v?.fin) { v.fin.then(ok => ok && (bureau.parle(false), suivante && suivante.qui !== 'toi' && setTimeout(passe, 450))) } else setTimeout(() => bureau.parle(false), Math.min(6000, r.texte.length * 45))
    await clic; son.tais(); bureau.parle(false)
  }
  d.hidden = true; d.innerHTML = ''; bureau.ecranTel(''); await lu(e); appel = null; if (e.genre === 'visite') { bureau.recoit(null); if (etait && enJeu) bureau.seplace(true) }
  dessine()
}

// ---- voiles : titre, menu, heures, objectifs, réglages, fins ----
function voile(html, nom) { panneau = html ? nom : null; const v = $('#voile'); v.hidden = !html; v.className = nom || ''; if (html) { v._s = ''; pose(v, html) } if (etat && !appel) presente() }
const duree = c => `about ${c.duree} min`
function titre() {
  enJeu = false; bureau.modeTitre(true); bureau.seplace(false); $('#poste').classList.add('loin'); $('#poste').classList.remove('eteint'); bureau.eteins(false); son.sonne(false); pied()
  const c = etat.chapitres[(etat.chapitre || 1) - 1]
  voile(h`<div class="affiche"><h1>Vigilance orange</h1><p>Your first day as an ops engineer at Ormélis Health Group. The desk belonged to Octave Anselme, who left on Friday. The code is his, the phone is ringing for you, and it is going to rain.</p>
  <div class="boutons">${etat.commencee ? h`<button class="fort" data-ui="${etat.fini || !etat.mission ? 'suite' : 'reprendre'}">Resume at ${etat.heure}</button><small>${c.titre}${etat.mission ? ': ' + etat.mission.titre : ''}</small>` : h`<button class="fort" data-chapitre="1">Sit down</button>`}<button data-ui="heures">Choose an hour of the day</button><button data-ui="objectifs">What you practise</button><button data-ui="reglages">Settings</button></div><p class="fin">Terraform ${etat.version_tf}, the real one. The platforms, the company and the people are made up.</p></div>`, 'titre')
}
const fermer = h`<button class="fermer" data-ui="${''}retour">Close</button>`
function heures() {
  voile(h`<div class="feuille large">${fermer}<h2>Choose an hour of the day</h2><p>Each hour stands on its own: everything it needs is set up again. Starting one over only clears the files of that hour.</p><div class="heures">${etat.chapitres.map(c => h`<button data-chapitre="${c.n}" class="${etat.chapitre === c.n ? 'ici' : ''} ${c.fini ? 'fait' : ''}"><time>${c.heure}</time><div><b>${c.titre}</b><p>${c.resume}</p><small>${duree(c)}, objectives ${c.objectifs.join(' ')}${c.fini ? ', already done' : ''}</small></div></button>`)}</div></div>`, 'heures')
}
function commence(n) {
  const c = etat.chapitres[n - 1], entame = etat.evts.some(e => e.chapitre === n)
  if (entame && panneau !== 'confirme' + n) return voile(h`<div class="feuille"><h2>Start "${c.titre}" over?</h2><p>You have already played this hour. Its files and resources will go back to their starting state. The other hours stay as they are.</p><p class="boutons"><button class="fort" data-chapitre="${n}">Start this hour over</button><button data-ui="retour">Keep it as it is</button></p></div>`, 'confirme' + n)
  lanceChapitre(n)
}
async function lanceChapitre(n) {
  const c = etat.chapitres[n - 1]; await atelier.enregistreTout()
  voile(h`<div class="attente"><time>${c.heure}</time><p>${c.titre}</p><small>${c.resume}</small></div>`, 'prep')
  const mini = dors(2600); let err
  try { await api('histoire', { action: 'chapitre', n }) } catch (x) { err = x.message }
  await mini; await recharge()
  if (err) return voile(h`<div class="feuille"><h2>The setup failed</h2><pre>${err}</pre><p class="boutons"><button class="fort" data-chapitre="${n}">Try again</button><button data-ui="titre">Back to the title</button></p></div>`, 'confirme' + n)
  vues = duo ? ['atelier', 'messages'] : ['messages']; choisi = null; entre()
  const m = etat.evts.find(e => e.genre === 'mail' && !e.lu); if (m) { choisi = cle(m); messages() }
}
function entre() { enJeu = true; voile(null); $('#poste').classList.remove('loin', 'eteint'); bureau.modeTitre(false); bureau.eteins(false); bureau.seplace(true); recharge(); dispose(); setTimeout(() => { dispose(); dessine() }, 1000) }
function suite() { if (etat.fini) return epilogue(); const n = etat.chapitre + (etat.mission ? 0 : 1); etat.mission ? entre() : lanceChapitre(Math.min(n, etat.chapitres.length)) }
function menu() { voile(h`<div class="feuille"><h2>Paused</h2><p>Everything is saved as you go. You can close the window whenever you like.</p><div class="pile"><button class="fort" data-ui="retour">Resume</button><button data-ui="heures">Choose an hour of the day</button><button data-ui="objectifs">What you practise</button><button data-ui="reglages">Settings</button><button data-chapitre="${etat.chapitre}">Start this hour over</button><button data-ui="titre">Back to the title</button></div></div>`, 'menu') }
function objectifs() {
  const ou = o => etat.chapitres.filter(c => c.objectifs.includes(o))
  voile(h`<div class="feuille large">${fermer}<h2>What you practise</h2><p>The ${etat.objectifs.length} official objectives of the Terraform Associate 004 exam, and the hour where you practise each one. The exam covers Terraform 1.12; this workstation runs ${etat.version_tf}.</p><table class="objectifs"><tbody>${etat.objectifs.map(([o, t]) => { const l = ou(o), f = l.some(c => c.fini); return h`<tr class="${f ? 'fait' : ''}"><td>${o}</td><td>${t}</td><td>${l.map(c => h`<button data-chapitre="${c.n}">${c.heure}</button>`)}</td><td>${f ? 'practised' : ''}</td></tr>` })}</tbody></table></div>`, 'objectifs')
}
const clavierR = () => h`<h3>Keyboard</h3><p class="note">${{ azerty: 'The game reads your keys as AZERTY.', qwerty: 'The game reads your keys as QWERTY.', windows: 'The game takes the characters exactly as Windows sends them.' }[reglages.clavier] || 'Not set yet.'}${clavier.etat().traduit ? ' Windows is sending another layout to this window, so the game corrects it.' : ''}</p><div class="segments">${[['azerty', 'AZERTY'], ['qwerty', 'QWERTY'], ['windows', 'Other: follow Windows']].map(([k, t]) => h`<button data-clavier="${k}" class="${reglages.clavier === k ? 'actif' : ''}">${t}</button>`)}<button data-ui="touche">Detect it again</button></div><input class="essai" placeholder="Try it here: { } [ ] # | @ = _" spellcheck="false" autocomplete="off" aria-label="Keyboard test">`
quand('clavier', () => panneau === 'reglages' && reglagesP())
// La touche marquée A est à deux endroits différents sur un AZERTY et un QWERTY : sa position suffit.
async function touche(apres) {
  voile(h`<div class="feuille"><h2>Your keyboard</h2><p>Press the key marked</p><div class="touche">A</div><p class="note">AZERTY or QWERTY, the game adapts to the keys in front of you. You can change this later in the settings.</p><p class="boutons"><button data-ui="passer">Skip</button></p></div>`, 'question')
  document.activeElement?.blur(); const n = await clavier.demandeA(); clavier.choisit(n || 'windows'); apres()
}
function reglagesP() {
  const b = (k, t) => h`<label class="coche"><input type="checkbox" data-reglage="${k}" ${reglages[k] ? 'checked' : ''}> ${t}</label>`
  voile(h`<div class="feuille">${fermer}<h2>Settings</h2>${clavierR()}<label>Text size <input type="range" min="12" max="20" step="1" value="${reglages.texte}" data-reglage="texte"><output>${reglages.texte}</output></label><label>Volume <input type="range" min="0" max="1" step="0.05" value="${reglages.volume}" data-reglage="volume"></label>${b('voix', 'Voices during calls (subtitles stay on)')}${b('marge', 'Keep the desk visible around the screen')}${b('anime', 'Animated head movements')}<p><button data-ui="plein">Full screen</button></p><p class="note">New game: the old one is set aside, not deleted. <button data-ui="effacer">Start everything over</button></p></div>`, 'reglages')
}
async function finChapitre(n) {
  await recharge(); const c = etat.chapitres[n - 1], s = etat.chapitres[n]
  while (appel) await dors(200); son.fini(); await dors(900)
  if (n === etat.chapitres.length) return finVisite()
  voile(h`<div class="feuille"><h2>${c.titre}: done</h2><p>Objectives practised:</p><ul>${etat.objectifs.filter(([o]) => c.objectifs.includes(o)).map(([o, t]) => h`<li>${o} ${t}</li>`)}</ul>${attend().length ? h`<p>${attend()[0].de} wants to talk to you. You can answer before you go on.</p>` : ''}<p>Next, at ${s.heure}: <b>${s.titre}</b>, ${duree(s)}. ${s.resume}</p><p class="boutons"><button class="fort" data-chapitre="${s.n}">Continue</button><button data-ui="retour">Stay here for a while</button><button data-ui="titre">Stop for now</button></p></div>`, 'fin')
}
async function finVisite() {
  for (let a; appel || (a = attend().find(a => a.chapitre === etat.chapitres.length));) { if (appel) await dors(200); else await decroche(cle(a)) }
  epilogue()
}
function epilogue() {
  enJeu = false; son.sonne(false); bureau.modeTitre(false); bureau.seplace(false); bureau.eteins(true); $('#poste').classList.add('loin', 'eteint'); pied()
  const b = { faits: etat.bilan?.faits || [], coupures: etat.bilan?.coupures || [] }
  voile(h`<div class="affiche"><h1>You turn off the screen.</h1><p>The basement is lost, and there was almost nothing left in it. Across the river, the hospital is lit on every floor.</p>${b.faits.length ? h`<ul>${b.faits.map(f => h`<li>${f}</li>`)}</ul>` : ''}${b.coupures?.length ? h`<p>Tonight, monitoring recorded: ${b.coupures.join('; ')}.</p>` : h`<p>Tonight, monitoring recorded nothing.</p>`}<p>On the desk, you leave a note for tomorrow: "The chair: it's the left screw."</p><p>The corridor light stays on.</p><div class="boutons"><button class="fort" data-ui="heures">Replay an hour</button><button data-ui="objectifs">What you practised</button><button data-ui="titre">Back to the title</button></div></div>`, 'epilogue')
}

const ui = {
  menu, heures, objectifs, reglages: reglagesP, titre, suite, reprendre: entre, retour: () => enJeu ? voile(null) : etat.fini && panneau !== 'titre' && etat.chapitre === 9 && !etat.mission ? titre() : titre(),
  duo: () => { duo = !duo; vues = duo ? (vues[0] === 'atelier' ? ['atelier', 'navigateur'] : ['atelier', vues[0]]) : [vues[0]]; dispose(); dessine() },
  touche: () => touche(reglagesP), passer: () => clavier.annuleA(),
  mission: () => { missionPliee = !missionPliee; mission(); atelier.ajuste() }, indice: () => api('histoire', { action: 'indice' }),
  posture: () => { bureau.seplace(!bureau.penchee()); $('#poste').classList.toggle('loin', !bureau.penchee()); dessine() },
  plein: () => document.fullscreenElement ? document.exitFullscreen() : document.documentElement.requestFullscreen().then(() => navigator.keyboard?.lock?.(['KeyW', 'KeyT', 'KeyN'])).catch(() => {}),
  effacer: () => voile(h`<div class="feuille"><h2>Start everything over?</h2><p>A new game begins. The old one is kept in the <code>.parties</code> folder in WSL.</p><p class="boutons"><button data-ui="efface-oui" class="fort">New game</button><button data-ui="reglages">Cancel</button></p></div>`, 'effacer'),
  'efface-oui': async () => { await api('histoire', { action: 'effacer' }); location.reload() }
}
document.addEventListener('click', e => {
  son.reveille(); const b = e.target.closest('button,a,#poste.loin'); if (!b) return; const d = b.dataset
  if (b.id === 'poste') { if (enJeu && !panneau && !appel) ui.posture(); return }
  if (d.ui) ui[d.ui]?.(); else if (d.vue) montre(d.vue); else if (d.filtre) { filtre = d.filtre; messages() } else if (d.va) nav.va(d.va)
  else if (d.lire) { choisi = d.lire; const e = etat.evts.find(e => cle(e) === choisi); if (filtre !== 'tout' && e && filtre !== e.genre) filtre = 'tout'; if (b.classList.contains('toast')) b.remove(); montre('messages'); messages(); dock() }
  else if (d.clavier) clavier.choisit(d.clavier); else if (d.decroche) { if (!enJeu) return; decroche(d.decroche) } else if (d.chapitre) commence(+d.chapitre)
})
document.addEventListener('input', e => { const k = e.target.dataset?.reglage; if (!k) return; reglages[k] = e.target.type === 'checkbox' ? e.target.checked : +e.target.value; if (k === 'texte') e.target.nextElementSibling.textContent = reglages.texte; applique(); gardeReglages() })
// En fenêtre d'application, ces raccourcis arrivent d'abord ici : Ctrl+W efface un mot dans le terminal, il ne ferme pas le jeu.
document.addEventListener('keydown', e => { if (e.ctrlKey && !e.altKey && ['w', 't', 'n', 's', 'p'].includes(e.key.toLowerCase())) e.preventDefault(); if (e.key === 'Escape' && panneau && ['menu', 'heures', 'objectifs', 'reglages'].includes(panneau)) ui.retour() }, true)
function applique() { document.documentElement.style.setProperty('--texte', reglages.texte + 'px'); bureau.mesure(); atelier.ajuste() }
addEventListener('beforeunload', () => { atelier.enregistreTout() })

async function demarre() {
  try { bureau.monte($('#scene'), $('#poste')) } catch (x) { document.body.classList.add('sans3d'); bandeau('3D is not available here (' + x.message + '). Turn on graphics acceleration in the browser.', true); return }
  await clavier.monte(); nav.monte($('#v-navigateur')); $('#v-atelier').hidden = false; applique()
  flux(); await atelier.monte($('#v-atelier')); await charge(); dispose(); await Promise.all([nav.chargeCatalogue(), nav.chargeMonde(), nav.chargeHCP()]); titre(); if (!reglages.clavier) touche(titre); document.body.classList.add('pret')
}
demarre().catch(x => bandeau('The game does not start: ' + x.message + '. Start it again with Jouer.cmd.', true))
