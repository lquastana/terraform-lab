// node outils/epreuves.mjs [solutions|variantes|tout] [chapitres…] : joue les chapitres en parallèle.
import { lance } from './banc.mjs'
import { solutions, variantes } from './parties.mjs'
const [quoi = 'tout', ...ch] = process.argv.slice(2)
const lot = []
for (const [nom, l, base] of [['solutions', solutions, 8800], ['variantes', variantes, 8820]]) if (quoi === 'tout' || quoi === nom) for (const n of Object.keys(l)) if (!ch.length || ch.includes(n)) lot.push([nom, +n, l[n], base + +n])
let rates = 0
const file = [...lot]
await Promise.all(Array.from({ length: Math.min(5, lot.length) }, async () => {
  for (let x; (x = file.shift());) {
    const [nom, n, f, port] = x, t0 = Date.now()
    let p
    try { p = await lance(port, `${nom}-${n}`); await p.chapitre(n); await f(p); console.log(`✓ ${nom} ${n} (${((Date.now() - t0) / 1000).toFixed(0)} s, ${p.journal.length} commandes)`) }
    catch (e) { rates++; console.log(`✗ ${nom} ${n} : ${e.message}\n   ${p?.journal.slice(-4).join('\n   ')}\n   ${(e.stack || '').split('\n').find(l => l.includes('parties.mjs')) || ''}\n`) }
    finally { await p?.ferme() }
  }
}))
console.log(rates ? `${rates} raté(s) sur ${lot.length}` : `tout passe (${lot.length})`); process.exit(rates ? 1 : 0)
