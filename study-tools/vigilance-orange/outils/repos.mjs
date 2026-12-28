// Au repos, le jeu ne doit pas se relancer tout seul en boucle ; un fichier fait au terminal doit être vu.
import { lance, dors } from './banc.mjs'
const p = await lance(8891, 'repos'); await p.chapitre(5); await dors(4000)
const r = await fetch('http://127.0.0.1:8891/api/flux', { headers: { cookie: 'vigilance=essai' } }), l = []; (async () => { try { for await (const b of r.body) for (const m of Buffer.from(b).toString().matchAll(/"genre":"([\w-]+)"/g)) l.push(m[1]) } catch {} })()
await dors(8000); console.log('au repos, 8 s :', l.join(' ') || 'rien'); const avant = l.length
await p.ok('echo salut > evidence.txt'); await dors(2500); console.log((l.slice(avant).includes('fichiers') ? '✓' : '✗') + ' fichier du terminal vu :', [...new Set(l.slice(avant))].join(' '))
await p.ferme(); process.exit(avant > 3 || !l.slice(avant).includes('fichiers') ? 1 : 0)
