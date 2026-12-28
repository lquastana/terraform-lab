// Vérifie que COUVERTURE.md dit la même chose que le code : mêmes objectifs, mêmes heures.
import fs from 'node:fs'
const go = ['a', 'b'].map(x => fs.readFileSync(`serveur/chapitres_${x}.go`, 'utf8')).join('\n'), off = [...fs.readFileSync('serveur/contenu.go', 'utf8').matchAll(/\{"(\d[a-h])", "/g)].map(m => m[1])
const jeu = {}; for (const m of go.matchAll(/Heure: "(\d\d:\d\d)", Dossier: "[^"]+", Objectifs: \[\]string\{([^}]*)\}/g)) for (const o of m[2].match(/\d[a-h]/g)) (jeu[o] ||= []).push(m[1])
const doc = {}; for (const m of fs.readFileSync('COUVERTURE.md', 'utf8').matchAll(/^\| \*\*(\d[a-h])\*\*[^|]*\| ([^|]*) \|/gm)) doc[m[1]] = m[2].split(', ')
let mal = 0; for (const o of new Set([...off, ...Object.keys(jeu), ...Object.keys(doc)])) if (!off.includes(o) || String(jeu[o]?.sort()) !== String(doc[o]?.sort())) { mal++; console.log(o, 'jeu', jeu[o], 'doc', doc[o]) }
console.log(`${off.length} objectifs officiels, ${mal} écart(s)`); process.exit(mal ? 1 : 0)
