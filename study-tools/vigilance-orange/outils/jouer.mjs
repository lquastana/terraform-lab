// Joue la partie dans un vrai navigateur (Edge), au clavier et à la souris :
//   node outils/jouer.mjs [chapitres…] [--port=] [--tete] [--captures=dossier]
import { ouvre } from './page.mjs'
import { dors } from './banc.mjs'
import { solutions } from './parties.mjs'
const opt = Object.fromEntries(process.argv.slice(2).filter(a => a.startsWith('--')).map(a => a.slice(2).split('=')))
const ch = process.argv.slice(2).filter(a => !a.startsWith('--')).map(Number)
const liste = ch.length ? ch : [1, 2, 3, 4, 5, 6, 7, 8, 9], port = +(opt.port || 8860)
const o = await ouvre(port, 'jouer' + port, { tete: 'tete' in opt, l: +(opt.l || 1536), h: +(opt.h || 776) }), { page, p } = o
const cap = async n => opt.captures && page.screenshot({ path: `${opt.captures}/${n}.png` })
const vue = v => page.click(`#dock [data-vue="${v}"]`)

// La même partie que le banc d'essai, mais les gestes passent par l'écran.
Object.assign(p, {
  async frappe(t) {
    await vue('atelier')
    if (!await page.evaluate(() => document.activeElement?.closest('#terminal'))) await page.click('#terminal .xterm-screen')
    for (const [i, m] of t.split('\r').entries()) { if (i) await page.keyboard.press('Enter'); if (m) await page.keyboard.type(m) }
  },
  async ecrit(f, t) {
    await vue('atelier')
    if (!(await this.api('fichiers')).some(x => x.chemin === f)) {
      await page.click('#arbre .tete [data-neuf]'); await page.fill('#arbre .saisie input', f); await page.keyboard.press('Enter')
    } else {
      for (let i = 0; i < 40 && !await page.$(`#arbre [data-ouvre="${f}"]`); i++) {
        for (const d of await page.$$('#arbre .dos')) if ((await d.innerText()).startsWith('▸') && f.startsWith(await d.getAttribute('data-plie') + '/')) { await d.click(); break }
        await dors(150)
      }
      await page.click(`#arbre [data-ouvre="${f}"] span`)
    }
    await page.waitForSelector(`#onglets .onglet.actif[data-ouvre="${f}"]`); await page.click('#editeur .cm-content'); await page.keyboard.press('Control+a')
    await page.evaluate(x => navigator.clipboard.writeText(x), t); await page.keyboard.press('Control+v')
    await this.jusqua(async () => (await this.lit(f)).trim() === t.trim(), 'enregistrement de ' + f, 8000)
  },
  async hcp(a, q = {}) {
    await vue('navigateur'); await page.click('#signets [data-site="hcp"]')
    const menu = t => page.click(`#page .menu >> text="${t}"`), f = (c, v) => page.fill(`#page [data-champ="${c}"]`, v)
    const esp = async (n, ong) => { await menu('Workspaces'); await page.click(`#page td a >> text="${n}"`); await page.click(`#page article .sous >> text="${ong}"`) }
    if (a === 'jeton/creer') { await menu('Tokens'); await f('descjeton', q.description || 'workstation'); await page.click('text=Create a token'); return { jeton: await page.innerText('.jeton') } }
    if (a === 'var/poser') { await esp(q.espace, 'Variables'); await page.selectOption('#page [data-champ="cat"]', q.categorie); await f('cle', q.cle); await f('valeur', q.valeur); await page.click('text=Add variable'); return page.waitForSelector(`#page td code >> text="${q.cle}"`) }
    if (a === 'run/confirmer') { const e = (await this.api('hcp')).espaces.find(e => e.runs?.some(r => r.id === q.run)); await esp(e.nom, 'Runs'); await page.click(`#page td a >> text="${q.run}"`); return page.click('text=Confirm and apply') }
    if (a === 'equipe/droit') { await menu('Teams'); return page.click(`#page .droits [data-q*='"${q.projet}"'][data-q*='"${q.niveau}"']`) }
    if (a === 'espace/source') { await esp(q.espace, 'Settings'); if (q.retire) return page.click(`#page tr:has-text("${q.source}") >> text=Remove`); await page.selectOption('#page [data-champ="source"]', q.source); return page.click('#page [data-act="source"]') }
    if (a === 'espace/sante') { await esp(q.espace, 'Health'); await page.click('text=Turn on assessments'); return page.waitForSelector('text=Run an assessment') }
    if (a === 'espace/evaluer') { await esp(q.espace, 'Health'); return page.click('text=Run an assessment') }
    if (a === 'espace/mode') { await esp(q.espace, 'Settings'); return page.click(`#page .choixmode [data-q*='"mode":"${q.mode}"']`) }
    throw new Error('geste HCP inconnu : ' + a)
  },
  async console(a, q) {
    await vue('navigateur'); await page.click('#signets [data-site="rempart"]'); await page.click("#page .sous >> text=/Admin sessions/")
    await page.click(`#page tr:has-text("${q.id}") >> text=Close`); await page.click('#page .menace >> text="Yes"')
  }
})
// Quelqu'un appelle : on répond, comme un joueur, sans arrêter le reste.
let vivant = true, appels = 0
const repond = (async () => {
  while (vivant) {
    const r = await page.evaluate(() => { const s = document.querySelector('#dialogue [data-suite]'); if (s) { s.click(); return 1 } const b = document.querySelector('#pied .sonne'); if (b) { b.click(); return 2 } return 0 }).catch(() => 0)
    if (r === 2) appels++
    await dors(350)
  }
})()
let rates = 0
try {
  await cap('00-titre')
  for (const [i, n] of liste.entries()) {
    const t0 = Date.now()
    if (i) await page.click(`#voile.fin .fort[data-chapitre="${n}"]`, { timeout: 40000 })
    else if (n === 1) await page.click("text=Sit down")
    else { await page.click('text=Choose an hour'); await page.click(`.heures [data-chapitre="${n}"]`) }
    await p.jusqua(async () => { const e = await p.etat(); return e.chapitre === n && e.etape === 0 && e.mission }, 'chapitre ' + n)
    await page.waitForSelector('#voile', { state: 'hidden', timeout: 30000 }); await dors(1200)
    await cap(`${n}0-debut`); await solutions[n](p); await cap(`${n}9-fin`); if (n < 9) { await page.waitForSelector('#voile.fin', { timeout: 40000 }); await o.louche('fin de l’heure ' + n) }
    console.log(`✓ heure ${n} au clavier (${((Date.now() - t0) / 1000).toFixed(0)} s)`)
  }
  if (liste.at(-1) === 9) { await page.waitForSelector('#voile.epilogue', { timeout: 60000 }); await dors(1800); await cap('99-epilogue'); console.log('épilogue : ' + (await page.innerText('#voile')).replace(/\n+/g, ' / ')) }
} catch (e) { rates = 1; console.log('✗ ' + e.message + '\n   ' + p.journal.slice(-4).join('\n   ')); if (opt.captures) await cap('echec') }
vivant = false; await repond
console.log(`${appels} appels et visites ; erreurs de page : ${o.erreurs.join('\n') || 'aucune'}`)
await o.ferme(); process.exit(rates)
