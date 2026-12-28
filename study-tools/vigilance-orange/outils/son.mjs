// Les voix : ouvre une vraie fenêtre Edge hors de l'écran (les voix en ligne n'existent pas en mode caché)
// et fait dire une réplique à chaque personnage, volume presque nul.
import { chromium } from 'playwright-core'
import { lance, dors } from './banc.mjs'
const p = await lance(8872, 'son'), vus = {}; let dits = 0
for (let n = 1; n <= 9; n++) { await p.chapitre(n); for (const e of (await p.etat()).evts) for (const r of e.repliques || []) if (r.qui !== 'toi') { dits++; vus[r.qui] ||= r.texte } }
for (const q of ['Solène Drouard', 'Noémie Ostrowski', 'Théo Lambrecht', 'Unknown number']) vus[q] ||= 'The river is still rising, and the basement room will not hold much longer. Call me when it is done.'
await p.chapitre(2)
const nav = await chromium.launch({ channel: 'msedge', headless: false, args: ['--window-position=-3000,0', '--mute-audio', '--autoplay-policy=no-user-gesture-required'], ignoreDefaultArgs: ['--disable-component-extensions-with-background-pages', '--disable-background-networking', '--disable-extensions', '--disable-default-apps', '--disable-component-update'] })
const page = await (await nav.newContext({ viewport: { width: 1400, height: 760 } })).newPage(), erreurs = []; page.on('pageerror', e => erreurs.push(e.message))
await page.addInitScript(() => { localStorage.setItem('vigilance-reglages', JSON.stringify({ clavier: 'windows', volume: 0.02 })); const s = speechSynthesis.speak.bind(speechSynthesis); window.dits = []; speechSynthesis.speak = u => { const d = { voix: u.voice?.name, t: Date.now(), texte: u.text }; window.dits.push(d); u.addEventListener('start', () => d.debut = Date.now() - d.t); u.addEventListener('end', () => d.fin = Date.now() - d.t); u.addEventListener('error', e => d.erreur = e.error); s(u) } })
await page.goto('http://localhost:8872/?jeton=essai'); await page.waitForSelector('body.pret'); await dors(2500)
const { outputFiles: [f] } = await (await import('esbuild')).build({ entryPoints: ['src/son.js'], bundle: true, write: false, format: 'iife', globalName: 'son' })
await page.evaluate(f.text + ';window.son = son')
let mal = 0
for (const [qui, texte] of Object.entries(vus)) {
  const r = await page.evaluate(async ([q, t]) => { const v = await window.son.parle(q, t); const ok = v && await v.fin; await new Promise(f => setTimeout(f, 50)); return { ok, ...window.dits.at(-1) } }, [qui, texte.slice(0, 90)])
  const bien = r.ok && /Natural/.test(r.voix) && r.fin > texte.slice(0, 90).length * 25; if (!bien) mal++
  console.log(`${bien ? '✓' : '✗'} ${qui} : ${r.voix}, ${((r.fin || 0) / 1000).toFixed(1)} s pour ${Math.min(90, texte.length)} signes ${r.erreur || ''}`)
}
// Dans le jeu : décrocher fait parler, passer à la suite coupe la voix.
await page.click('text=Resume at'); await page.waitForSelector('#pied .sonne', { timeout: 25000 }); await page.click('#pied .sonne'); await dors(2500)
const n = await page.evaluate(() => [speechSynthesis.speaking, window.dits.at(-1)]); while (await page.isVisible('#dialogue')) { await page.click('#dialogue [data-suite]').catch(() => {}); await dors(250) }
await dors(300); const apres = await page.evaluate(() => speechSynthesis.speaking); if (!n[0] || apres) mal++
console.log(`${n[0] && !apres ? '✓' : '✗'} un appel parle (${n[1]?.voix}) et se tait quand on raccroche ; ${dits} répliques en tout ; erreurs : ${erreurs.join() || 'aucune'}`)
await nav.close(); await p.ferme(); process.exit(mal ? 1 : 0)
