// Sauvegarde et reprise : coupe le serveur net (kill -9) au milieu d'une étape, le relance sur le même dossier, puis rejoue l'heure.
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { lance, dors } from './banc.mjs'
import { solutions } from './parties.mjs'
const tue = p => { const l = execFileSync('wsl.exe', ['-e', 'pgrep', '-f', 'dedans.*-port=' + p.port]).toString().trim().split('\n'); execFileSync('wsl.exe', ['-e', 'kill', '-9', ...l]) }
const etale = e => ({ chapitre: e.chapitre, etape: e.etape, heure: e.heure, evts: e.evts.map(x => x.id + (x.lu ? '+' : '')), buts: e.mission.buts.map(b => b.fait), indices: e.mission.indices.length, services: e.services })
let p = await lance(8890, 'reprise'), d = p.donnees
await p.chapitre(1); await p.ok('terraform init -upgrade; terraform version >/dev/null'); await p.fait('histoire', { action: 'indice' }); await p.ecrit('portal/notes.tf', '# à moi\n')
await dors(5500); const a = etale(await p.etat()); tue(p); await dors(600)
p = await lance(8890, 'reprise', { garde: d }); await dors(1500); const b = etale(await p.etat())
assert.deepEqual(b, a); assert.equal(await p.lit('portal/notes.tf'), '# à moi\n'); console.log('✓ coupure nette puis reprise : même étape, mêmes buts, mêmes messages, mêmes fichiers')
// Coupure pendant un apply.
await p.chapitre(4); await p.frappe('terraform init; terraform apply -auto-approve\r'); await dors(1800); tue(p); await dors(600)
p = await lance(8890, 'reprise', { garde: d }); await p.chapitre(4); await solutions[4](p); console.log('✓ coupure pendant une commande, heure recommencée et finie')
await p.chapitre(1); assert(!(await p.api('fichiers')).some(f => f.chemin === 'portal/notes.tf'), 'fichier resté'); await solutions[1](p); console.log('✓ retour en arrière : heure 1 rejouée après la 4')
await p.fait('histoire', { action: 'effacer' }); await dors(1500); const e = await p.etat(); assert.equal(e.commencee, false); await p.chapitre(9); await solutions[9](p); console.log('✓ nouvelle partie, saut direct à la dernière heure, fin')
await p.ferme(); process.exit()
