import { chromium } from 'playwright-core'
import { lance } from './banc.mjs'
export async function ouvre(port, nom, { l = 1536, h = 776, tete = false, garde = false, clavier = 'windows' } = {}) {
  const p = await lance(port, nom, { garde })
  const nav = await chromium.launch({ channel: 'msedge', headless: !tete, args: ['--use-angle=d3d11', '--ignore-gpu-blocklist', '--enable-gpu', '--autoplay-policy=no-user-gesture-required'] })
  const cx = await nav.newContext({ viewport: { width: l, height: h }, locale: 'en-US', permissions: ['clipboard-read', 'clipboard-write'] }), page = await cx.newPage(), erreurs = []
  if (clavier) await page.addInitScript(c => localStorage.getItem('vigilance-reglages') || localStorage.setItem('vigilance-reglages', JSON.stringify({ clavier: c })), clavier)
  page.on('pageerror', e => erreurs.push('page : ' + e.message + '\n' + (e.stack || '').slice(0, 400))); page.on('console', m => m.type() === 'error' && erreurs.push('console : ' + m.text()))
  await page.goto(`http://localhost:${port}/?jeton=essai`); await page.waitForSelector('body.pret', { timeout: 30000 }).catch(e => { console.log(erreurs.join('\n')); throw e })
  // Rien de cassé ni de français ne doit s'afficher (hors éditeur et terminal).
  const louche = async ou => { const t = await page.evaluate(() => [...document.querySelectorAll('#voile,#mission,#v-messages,#v-navigateur,#pied,#dialogue,#toasts')].filter(e => e.offsetParent !== null || !e.hidden).map(e => e.innerText).join('\n')); for (const m of t.matchAll(/.{0,30}(\$\{|undefined|\[object|NaN|toLowerCase|[«»]|\b(le|la|les|une|des|est|pas|dans|pour|avec|cette|aucune?|puis|règle|réseau|clinique|portail|recette)\b).{0,30}/gi)) erreurs.push(ou + ' : ' + m[0]) }
  return { louche, p, nav, page, erreurs, async ferme() { await nav.close(); await p.ferme() } }
}
