// Banc d'essai : lance un serveur du jeu à part (autre port, autre dossier) et y joue par l'API,
// en tapant les commandes dans le vrai terminal du jeu.
import { spawn, execFileSync } from 'node:child_process'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
export const racine = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
export const wsl = p => '/mnt/' + p[0].toLowerCase() + p.slice(2).replaceAll('\\', '/')
export const dors = ms => new Promise(r => setTimeout(r, ms))

export async function lance(port, nom, { garde = false } = {}) {
  // Un dossier neuf à chaque essai : le banc n'efface jamais rien. garde = nom d'un dossier à reprendre.
  const donnees = garde || `/tmp/vigilance-essais/${nom}-${Date.now().toString(36)}`
  execFileSync('wsl.exe', ['-e', 'mkdir', '-p', donnees])
  const p = spawn('wsl.exe', ['-e', wsl(racine) + '/bin/vigilance', '-port', String(port), '-donnees', donnees, '-jeton', 'essai'], { stdio: ['pipe', 'pipe', 'pipe'] })
  let sortie = ''
  p.stdout.on('data', b => sortie += b); p.stderr.on('data', b => sortie += b)
  for (let i = 0; i < 100 && !sortie.includes('PRET'); i++) { if (p.exitCode !== null) break; await dors(100) }
  if (!sortie.includes('PRET')) throw new Error('serveur muet : ' + sortie)
  const q = new Partie(port, p, donnees, () => sortie)
  // Windows met parfois un instant à relayer un nouveau port de WSL.
  for (let i = 0; ; i++) { try { await q.etat(); break } catch (e) { if (i > 50) throw new Error('port injoignable : ' + e.message + (e.cause || '') + sortie); await dors(200) } }
  return q
}

export class Partie {
  constructor(port, p, donnees, sortie) { Object.assign(this, { port, p, donnees, sortie, journal: [] }) }
  async api(route, corps) {
    const r = await fetch(`http://127.0.0.1:${this.port}/api/${route}`, { method: corps ? 'POST' : 'GET', headers: { cookie: 'vigilance=essai', 'content-type': 'application/json' }, body: corps && JSON.stringify(corps) })
    const t = await r.text()
    try { return JSON.parse(t) } catch { throw new Error(route + ' : ' + r.status + ' ' + t.slice(0, 200)) }
  }
  async fait(route, corps) { const r = await this.api(route, corps); if (r.erreur) throw new Error(`${route} ${JSON.stringify(corps).slice(0, 200)} : ${r.erreur}`); return r }
  etat() { return this.api('etat') }
  async ecran() { return Buffer.from((await this.api('terminal/ouvrir', { id: '1', cols: 160, rows: 45 })).passe, 'base64').toString().replace(/\x1b\[[0-9;?]*[a-zA-Z]|\x1b\][^\x07]*\x07/g, '').replace(/\r/g, '') }
  async frappe(t) { await this.fait('terminal/frappe', { id: '1', texte: t }) }
  // Une commande, avec d'éventuelles réponses tapées quand leur question apparaît.
  async sh(cmd, { reponses = [], delai = 90000 } = {}) {
    const avant = (await this.ecran()).length
    await this.frappe(cmd + '; echo "<<""FIN:$?>>"\r')
    const t0 = Date.now(); let reste = [...reponses], vu = 0
    for (;;) {
      await dors(60)
      const s = (await this.ecran()).slice(avant)
      const m = s.match(/<<FIN:(\d+)>>/)
      if (m) { const r = { code: +m[1], s: s.slice(0, m.index) }; this.journal.push(`$ ${cmd} → ${r.code}`); this.dernier = r; return r }
      if (reste.length) { const i = s.indexOf(reste[0][0], vu); if (i >= 0) { vu = i + reste[0][0].length; await dors(80); await this.frappe(reste.shift()[1]) } }
      if (Date.now() - t0 > delai) throw new Error('commande trop longue : ' + cmd + '\n' + s.slice(-1500))
    }
  }
  async ok(cmd, o) { const r = await this.sh(cmd, o); if (r.code) throw new Error(`« ${cmd} » a échoué (${r.code})\n${r.s.slice(-2500)}`); return r.s }
  async non(cmd, motif, o) { const r = await this.sh(cmd, o); if (!r.code) throw new Error(`« ${cmd} » aurait dû échouer\n${r.s.slice(-1200)}`); if (motif && !r.s.replace(/\s*\n[│ ]*/g, ' ').match(motif)) throw new Error(`« ${cmd} » : ${motif} absent\n${r.s.slice(-2500)}`); return r.s }
  async lit(f) { return (await this.fait('lire', { chemin: f })).texte }
  async ecrit(f, t) { await this.fait('ecrire', { chemin: f, texte: t }) }
  async change(f, ...r) { let t = await this.lit(f); for (const [a, b] of r) { if (typeof a === 'string' ? !t.includes(a) : !a.test(t)) throw new Error(`${f} : « ${a} » introuvable\n${t}`); t = t.replace(a, typeof b === 'string' ? () => b : b) } await this.ecrit(f, t) }
  async ajoute(f, t) { await this.ecrit(f, (await this.lit(f)) + '\n' + t + '\n') }
  // Dernier indice de l'étape en cours, coupé entre deux repères.
  async indice(de, a) {
    let m = (await this.etat()).mission
    while ((m.indices?.length || 0) < m.indices_total) { await this.fait('histoire', { action: 'indice' }); m = (await this.etat()).mission }
    const t = m.indices.at(-1), i = de ? t.indexOf(de) : 0
    if (i < 0) throw new Error('repère absent : ' + de)
    const d = i + (de?.length || 0), f = a ? t.indexOf(a, d) : t.length
    if (f < 0) throw new Error('repère absent : ' + a)
    return t.slice(d, f).replace(/^\n+/, '') + '\n'
  }
  hcp(action, q = {}) { return this.fait('hcp/action', { action, ...q }) }
  console(action, q = {}) { return this.fait('console', { action, ...q }) }
  chapitre(n) { return this.fait('histoire', { action: 'chapitre', n }) }
  async jusqua(f, quoi, delai = 45000) {
    const t0 = Date.now()
    for (;;) { const v = await f(); if (v) return v; if (Date.now() - t0 > delai) { const e = await this.etat(); throw new Error(`attendu : ${quoi}\nchapitre ${e.chapitre} étape ${e.etape}\n${(e.mission?.buts || []).map(b => (b.fait ? '  ✓ ' : '  ✗ ') + b.texte + (b.manque ? ' — ' + b.manque : '')).join('\n')}\ndernière sortie : ${this.dernier?.s.slice(-1500)}`) } await dors(150) }
  }
  async etape(n) { await this.jusqua(async () => (await this.etat()).etape >= n, 'étape ' + n); await dors(500) }
  manque(motif) { return this.jusqua(async () => (await this.etat()).mission?.buts.some(b => b.manque?.match(motif)), 'manque ' + motif, 20000) }
  message(id) { return this.jusqua(async () => (await this.etat()).evts.find(e => e.id === id), 'message ' + id, 20000) }
  run(espace, statut) { return this.jusqua(async () => { const h = await this.api('hcp'); return h.espaces.find(e => e.nom === espace)?.runs?.slice().sort((a, b) => 0).find(r => statut.test(r.statut)) }, `run ${statut} dans ${espace}`) }
  async ferme() { this.p.kill(); try { execFileSync('wsl.exe', ['-e', 'pkill', '-f', `^/home/ops/outils/vigilance .*-port=${this.port}`]) } catch {} await dors(300) }
}
