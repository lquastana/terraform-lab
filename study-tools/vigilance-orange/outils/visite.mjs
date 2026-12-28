// Ouvre chaque heure directement et passe sur toutes les pages : aucune ne doit lever d'erreur ni rester vide.
//   node outils/visite.mjs [port] [heures…]
import { ouvre } from './page.mjs'
import { dors } from './banc.mjs'
const [port = 8876, ...hs] = process.argv.slice(2).map(Number)
const o = await ouvre(port, 'visite' + port), { page, p } = o, vides = []
let pages = 0
for (const n of hs.length ? hs : [1, 2, 3, 4, 5, 6, 7, 8, 9]) {
  if (await page.isVisible('#voile.titre')) await page.click('#voile >> text=Choose an hour')
  else { await page.click('[data-ui=menu]'); await page.click('.pile >> text=Choose an hour') }
  await page.click(`.heures [data-chapitre="${n}"]`)
  await p.jusqua(async () => { const e = await p.etat(); return e.chapitre === n && e.mission }, 'heure ' + n)
  await page.waitForSelector('#voile', { state: 'hidden', timeout: 30000 }); await dors(1000)
  for (const k of await page.$$eval('.docs button', l => l.map(b => b.dataset.va))) {
    await page.click(`.docs [data-va="${k}"]`); await dors(60); pages++; await o.louche(k)
    if ((await page.innerText('#page article')).length < 60) vides.push(n + ' ' + k)
  }
  for (const s of await page.$$eval('#signets button', l => l.map(b => b.textContent))) {
    await page.click(`#signets >> text="${s}"`); await dors(80)
    const nb = s !== 'Documentation' || n === 1 ? await page.$$eval('#page .sous a, #page .menu a', l => l.length) : 0
    for (let i = 0; i < nb; i++) {
      const l = await page.$$('#page .sous a, #page .menu a'); if (!l[i]) break
      await l[i].click(); await dors(40); pages++; await o.louche(s)
      if ((await page.innerText('#page')).length < 40) vides.push(n + ' ' + s + ' ' + i)
    }
  }
}
console.log(`${pages} pages ouvertes, vides : ${vides.join(', ') || 'aucune'}, erreurs : ${o.erreurs.join('\n') || 'aucune'}`)
await o.ferme(); process.exit(o.erreurs.length || vides.length ? 1 : 0)
