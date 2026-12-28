// Le navigateur du poste : documentation et consoles des plateformes.
import { $, h, pose, api, quand, dis, ansi } from './util.js'
let ici = 'doc', page = {}, monde = null, hcp = null, cat = null, formulaire = {}, jetonNeuf = null, menace = null
const sites = [['doc', 'Documentation', 'docs.ormelis.example'], ['rempart', 'Rempart firewall', 'rempart.ormelis.example'], ['nova', 'Nova hypervisor', 'nova.ormelis.example'], ['azure', 'Azure', 'portal.azure.example'], ['vault', 'Vault', 'vault.ormelis.example:8200'], ['hcp', 'HCP Terraform', 'app.terraform.io/app/ormelis']]

export async function va(cible) {
  if (/^doc:/.test(cible)) { ici = 'doc'; page.doc = cible.slice(4) } else
  if (/^hcp:/.test(cible)) { ici = 'hcp'; page.hcp = { p: cible.slice(4) } }
  else if (/^https?:/.test(cible)) { ici = 'hcp'; const m = cible.match(/runs\/(run-\w+)/); page.hcp = m ? { p: 'run', run: m[1] } : { p: 'espaces' } }
  else if (sites.some(s => s[0] === cible)) ici = cible
  else { ici = 'doc'; page.doc = cible }
  dis('montre', 'navigateur'); dessine(); $('#page').scrollTop = 0
}
export const chargeMonde = async () => { monde = await api('monde'); dis('services', monde.services); dessine() }
let hcpEnAttente = false, hcpEncore = false
export async function chargeHCP() { if (hcpEnAttente) { hcpEncore = true; return } hcpEnAttente = true; do { hcpEncore = false; try { const r = await api('hcp'); for (const k of ['projets', 'espaces', 'ensembles', 'politiques', 'equipes', 'pools']) r[k] ||= []; hcp = r } catch {} dessine() } while (hcpEncore); hcpEnAttente = false }
export const chargeCatalogue = async () => { cat = await api('catalogue'); dessine() }
quand('monde', chargeMonde); quand('hcp', chargeHCP)

const bouton = (action, texte, q = {}, cl = '') => h`<button class="${cl}" data-act="${action}" data-q="${JSON.stringify(q)}">${texte}</button>`
const lien = (site, q, texte) => h`<a href="#" data-page="${site}" data-q="${JSON.stringify(q)}">${texte}</a>`
const tableau = (tetes, lignes, vide) => lignes.length ? h`<div class="deborde"><table><thead><tr>${tetes.map(t => h`<th>${t}</th>`)}</tr></thead><tbody>${lignes}</tbody></table></div>` : h`<p class="vide">${vide}</p>`
const puce = (t, c) => h`<span class="puce ${c}">${t}</span>`

// ---- documentation ----
const types = { string: 'string', number: 'number', bool: 'bool', list: 'list of strings', set: 'set of strings', map: 'map of strings', bloc: 'block' }
const modes = { R: 'required', O: 'optional', C: 'computed', OC: 'optional, computed if omitted' }
function doc() {
  if (!cat) return h`<p>Loading…</p>`
  const p = page.doc || 'guide:flows', menu = h`<nav class="menu"><b>Terraform guide</b>${cat.guide.map(g => h`<a href="#" data-doc="guide:${g.id}" class="${p === 'guide:' + g.id ? 'actif' : ''}">${g.titre}</a>`)}${cat.fournisseurs.map(f => h`<b><a href="#" data-doc="${f.nom}" class="${p === f.nom ? 'actif' : ''}">${f.source}</a></b>${f.types.map(t => h`<a href="#" data-doc="${t.nom}" class="${p === t.nom ? 'actif' : ''}">${t.nom}</a>`)}`)}<b>Public modules</b>${cat.modules.map(m => h`<a href="#" data-doc="module:${m.source}" class="${p === 'module:' + m.source ? 'actif' : ''}">${m.source}</a>`)}</nav>`
  let c = h`<p>Page not found.</p>`
  const g = p.startsWith('guide:') && cat.guide.find(g => 'guide:' + g.id === p), f = cat.fournisseurs.find(f => f.nom === p), t = cat.fournisseurs.flatMap(f => f.types).find(t => t.nom === p), m = cat.modules.find(m => 'module:' + m.source === p)
  if (g) c = h`<h1>${g.titre}</h1><pre>${g.texte}</pre>`
  if (f) c = h`<h1>${f.source}</h1><p>${f.desc}</p><p>Published versions: ${f.versions.join(', ')}</p><pre>${f.exemple}</pre><h2>Provider block settings</h2>${args(f.config || [])}<h2>Pages</h2><ul>${f.types.map(t => h`<li><a href="#" data-doc="${t.nom}">${t.nom}</a>: ${t.desc}</li>`)}</ul>`
  if (t) { const gen = t.genres || []
    c = h`<h1>${t.nom}</h1><p>${t.desc}</p><p class="genres">${gen.map(g => puce(g, 'gris'))}</p><h2>Example</h2><pre>${t.exemple}</pre>${gen.includes('data') ? h`<h2>Read only (data)</h2><p>Arguments to provide: ${(t.cles_data || []).join(', ')}. Every other attribute can then be read.</p>` : ''}<h2>Arguments and attributes</h2>${args(t.champs)}` }
  if (m) c = h`<h1>${m.source}</h1><p>${m.desc}</p><p>Published versions: ${m.versions.join(', ')}</p><pre>${m.lisezmoi}</pre>`
  return h`<div class="doc">${menu}<article>${c}</article></div>`
}
const args = l => h`<dl class="args">${l.map(c => h`<dt><code>${c.nom}</code> <small>${types[c.type] || c.type}${c.mode ? ', ' + modes[c.mode] : ''}${c.defaut != null ? ', ' + c.defaut + ' by default' : ''}${c.force ? ', changing it forces a replacement' : ''}${c.wo ? ', write-only' : ''}${c.sensible ? ', sensitive' : ''}${c.v ? `, provider ${c.v}.x only` : ''}</small></dt><dd>${c.desc || ''}${c.sous ? args(c.sous) : ''}</dd>`)}</dl>`

// ---- consoles ----
const objets = t => monde?.objets?.[t] || []
const traces = s => tableau(['Time', 'Who', 'Action', 'Object'], (monde?.traces || []).filter(t => t.systeme === s).slice(-14).reverse().map(t => h`<tr><td>${t.heure}</td><td>${t.qui}</td><td>${t.quoi}</td><td>${t.objet}</td></tr>`), 'Nothing yet.')
const confirme = (cle, texte, question, action, q) => menace === cle ? h`<span class="menace">${question} ${bouton(action, 'Yes', q, 'danger')} <button data-menace="">No</button></span>` : h`<button data-menace="${cle}">${texte}</button>`
function rempart() {
  const p = page.rempart?.p || 'north', nb = monde.sessions.length
  const nav = h`<nav class="sous">${[['north', 'North appliance'], ['south', 'South appliance'], ['journal', 'Traffic log'], ['sessions', `Admin sessions (${nb})`], ['audit', 'Changes']].map(([k, t]) => h`<a href="#" data-page="rempart" data-q='${JSON.stringify({ p: k })}' class="${p === k ? 'actif' : ''}">${t}</a>`)}</nav>`
  let c
  if (p === 'journal') c = h`<h2>Traffic seen by the North appliance</h2>${tableau(['Time', 'Source', 'Device', 'Destination', 'Port', 'Decision', 'Rule'], monde.journal_fw.map(l => h`<tr><td>${l.heure}</td><td>${l.source}</td><td>${l.nom}</td><td>${l.dest}</td><td>${l.port}</td><td>${puce(l.action, l.action === 'accept' ? 'vert' : 'rouge')}</td><td>${l.regle}</td></tr>`), '')}`
  else if (p === 'sessions') c = h`<h2>Open admin sessions</h2>${tableau(['Session', 'Appliance', 'Account', 'Since', 'Locks the configuration', ''], monde.sessions.map(s => h`<tr><td>${s.id}</td><td>${s.site}</td><td>${s.user}</td><td>${s.depuis}</td><td>${s.verrou}</td><td>${confirme('s' + s.id, 'Close', 'Close this session?', 'c:rempart/session', { id: s.id })}</td></tr>`), 'No open session.')}`
  else if (p === 'audit') c = h`<h2>Latest changes</h2>${traces('rempart')}`
  else c = h`<h2>Rules on the ${p === 'north' ? 'North' : 'South'} appliance</h2>${tableau(['ID', 'Name', 'Source', 'Destination', 'Port', 'Action', 'Comment', 'Hits', 'Created by', ''], objets('rempart_policy').filter(o => o.site === p).map(o => h`<tr><td><code>${o.id}</code></td><td>${o.name}</td><td>${(o.source || []).join(', ')}</td><td>${o.destination}</td><td>${o.port ?? (o.ports || []).join(', ')}</td><td>${o.action}</td><td>${o.comment}</td><td>${o._hits ?? ''}</td><td>${o._par}</td><td>${confirme('r' + o.id, 'Delete', 'Delete for good?', 'c:rempart/supprimer', { id: o.id })}</td></tr>`), 'No rule on this appliance.')}`
  return h`<header class="bandeau rempart"><b>Rempart</b> firmware 9.1</header>${nav}<section>${c}</section>`
}
function nova() {
  const vm = objets('nova_vm')
  return h`<header class="bandeau nova"><b>Nova</b> virtualization</header><section><h2>Hosts</h2><div class="cartes">${Object.entries(monde.hotes).sort().map(([n, s]) => h`<div class="carte ${s === 'ok' ? '' : 'mort'}"><b>${n}</b><span>${s === 'ok' ? 'up' : s}</span></div>`)}</div><h2>Virtual machines (${vm.length})</h2>${tableau(['Name', 'Cluster', 'Host', 'IP', 'Network', 'vCPU', 'Memory', 'Notes', 'Created by'], vm.map(o => h`<tr><td>${o.name}</td><td>${o.cluster}</td><td>${o.host}</td><td>${o.ip}</td><td>${o.network}</td><td>${o.vcpus}</td><td>${o.memory_gb} GB</td><td>${o.notes}</td><td>${o._par}</td></tr>`), 'No machine.')}<h2>Events</h2>${traces('nova')}</section>`
}
const nomsAz = { azurerm_resource_group: 'Resource group', azurerm_virtual_network: 'Virtual network', azurerm_subnet: 'Subnet', azurerm_network_security_group: 'Network security group', azurerm_service_plan: 'App Service plan', azurerm_linux_web_app: 'Web app', azurerm_storage_account: 'Storage account', azurerm_postgresql_flexible_server: 'PostgreSQL server' }
const detailAz = o => [o.address_space && 'ranges ' + o.address_space.join(', '), o.address_prefixes && 'prefixes ' + o.address_prefixes.join(', '), o.virtual_network_name && 'network ' + o.virtual_network_name, o.sku_name && 'size ' + o.sku_name, o.https_only != null && (o.https_only ? 'HTTPS only' : 'HTTP accepted'), o.min_tls_version && 'minimum TLS ' + o.min_tls_version.replace('TLS', '').replace('_', '.'), o.security_rule && o.security_rule.length + ' rule(s)', o.tags && Object.keys(o.tags).length && 'tags ' + Object.entries(o.tags).map(([k, v]) => k + '=' + v).join(', ')].filter(Boolean).join('; ')
function azure() {
  const rg = page.azure?.rg, groupes = objets('azurerm_resource_group'), tout = Object.keys(nomsAz).slice(1).flatMap(t => objets(t).map(o => ({ ...o, t })))
  const l = rg ? tout.filter(o => o.resource_group_name === rg) : []
  return h`<header class="bandeau azure"><b>Azure</b> Ormélis production subscription</header><section>${rg ? h`<p>${lien('azure', {}, 'Resource groups')} / ${rg}</p><h2>${rg}</h2>${tableau(['Name', 'Type', 'Details', 'Created by', ''], l.map(o => h`<tr><td>${o.name}</td><td>${nomsAz[o.t]}</td><td>${detailAz(o)}${(o.security_rule || []).map(r => h`<br><small>${r.priority} ${r.name}: ${r.access} ${r.source_address_prefix} to port ${r.destination_port_range}</small>`)}</td><td>${o._par}</td><td>${o.t === 'azurerm_linux_web_app' ? bouton('c:azure/https', o.https_only ? 'Allow HTTP' : 'Require HTTPS', { id: o.id }) : ''}</td></tr>`), 'This group is empty.')}`
    : h`<h2>Resource groups</h2>${tableau(['Name', 'Region', 'Resources', 'Created by'], groupes.map(g => h`<tr><td>${lien('azure', { rg: g.name }, g.name)}</td><td>${g.location}</td><td>${tout.filter(o => o.resource_group_name === g.name).length}</td><td>${g._par}</td></tr>`), 'No group.')}`}<h2>Activity log</h2>${traces('azure')}</section>`
}
const vault = () => h`<header class="bandeau vault"><b>Vault</b> signed in with the workstation token</header><section><h2>secret/ (kv version 2)</h2>${tableau(['Path', 'Version', 'Keys'], Object.entries(monde.secrets).map(([k, s]) => h`<tr><td><code>${k}</code></td><td>${s.version}</td><td>${s.cles.join(', ')}</td></tr>`), 'No secret.')}<p class="note">Values are not shown here. Terraform reads them with vault_kv_secret_v2: mount = "secret", name = the path.</p></section>`

// ---- HCP Terraform ----
const statuts = { planning: ['Planning', 'bleu'], planned: ['Needs confirmation', 'orange'], policy_checked: ['Needs confirmation', 'orange'], policy_override: ['Override needed', 'orange'], planned_and_finished: ['Plan finished, nothing to apply', 'gris'], planned_and_saved: ['Plan saved', 'orange'], applying: ['Applying', 'bleu'], applied: ['Applied', 'vert'], errored: ['Errored', 'rouge'], discarded: ['Discarded', 'gris'], canceled: ['Canceled', 'gris'] }
const sources = { 'tfe-cli': 'terminal (CLI)', 'tfe-configuration-version': 'Git repository', 'tfe-run-trigger': 'run trigger', 'tfe-ui': 'this console' }
const nomProjet = id => hcp.projets.find(p => p.id === id)?.nom || id
const champ = (cle, attrs = '', def = '') => h`<input data-champ="${cle}" value="${formulaire[cle] ?? def}" spellcheck="false" autocomplete="off" ${attrs}>`
const choix = (cle, l, def) => { const v = formulaire[cle] ?? def; return h`<select data-champ="${cle}">${l.map(([k, t]) => k === v ? h`<option value="${k}" selected>${t}</option>` : h`<option value="${k}">${t}</option>`)}</select>` }
const coche = (cle, texte) => h`<label class="coche"><input type="checkbox" data-champ="${cle}" ${formulaire[cle] ? 'checked' : ''}> ${texte}</label>`
const variables = (vars, cible) => h`${tableau(['Key', 'Value', 'Category', ''], (vars || []).map(v => h`<tr><td><code>${v.cle}</code></td><td>${v.sensible ? puce('sensitive, write only', 'gris') : h`<code>${v.valeur}</code>`}${v.hcl ? puce('HCL', 'gris') : ''}</td><td>${v.categorie}</td><td>${bouton('h:var/retirer', 'Remove', { ...cible, id: v.id })}</td></tr>`), 'No variable.')}<div class="formu"><label>Category ${choix('cat', [['terraform', 'terraform (variable in the code)'], ['env', 'env (environment of the run)']], 'terraform')}</label><label>Key ${champ('cle')}</label><label>Value ${champ('valeur')}</label>${coche('hcl', 'HCL')}${coche('sensible', 'Sensitive')}${bouton('var', 'Add variable', cible, 'fort')}</div>`
function run(e, r) {
  const [st, c] = statuts[r.statut] || [r.statut, 'gris'], conf = ['planned', 'policy_checked', 'planned_and_saved'].includes(r.statut) && r.change && !r.plan_seul
  return h`<p>${lien('hcp', { p: 'espace', e: e.nom, o: 'runs' }, e.nom + ' / Runs')} / ${r.id}</p><h2>${r.message} ${puce(st, c)}</h2><p>Started at ${r.quand} from: ${sources[r.source] || r.source}. ${r.plan_fini ? `Plan: ${r.n[0]} to add, ${r.n[1]} to change, ${r.n[2]} to destroy.` : ''}${r.plan_seul ? ' Speculative plan: it cannot be applied.' : ''}</p>
  ${conf ? h`<div class="decision">Review the plan below, then decide. ${bouton('h:run/confirmer', 'Confirm and apply', { run: r.id }, 'fort')} ${bouton('h:run/abandonner', 'Discard', { run: r.id })}</div>` : ''}${r.statut === 'policy_override' ? h`<div class="decision">A soft-mandatory policy failed. ${bouton('h:run/outre', 'Override', { run: r.id }, 'fort')} ${bouton('h:run/abandonner', 'Discard', { run: r.id })}</div>` : ''}
  <h3>Plan</h3><pre class="journal">${ansi(r.log_plan)}</pre>${(r.controles || []).length ? h`<h3>Policies</h3>${r.controles.map(k => h`<p>${puce(k.statut === 'passed' ? 'passed' : k.statut === 'overridden' ? 'overridden' : 'failed', k.statut === 'passed' ? 'vert' : k.statut === 'overridden' ? 'orange' : 'rouge')} <b>${k.nom}</b> (${k.niveau})</p><pre class="journal">${ansi(k.sortie || '')}</pre>`)}` : ''}${r.log_apply ? h`<h3>Apply</h3><pre class="journal">${ansi(r.log_apply)}</pre>` : ''}`
}
function espace(e, o) {
  const ong = [['runs', 'Runs'], ['variables', 'Variables'], ['etats', 'States'], ['sante', 'Health'], ['reglages', 'Settings']]
  let c
  if (o === 'runs') c = h`${e.depot ? h`<p class="note">Connected to the Git repository <code>${e.depot}</code>, branch main. A push starts a run; an apply from the terminal is refused.</p>` : ''}${tableau(['Run', 'Message', 'Source', 'Time', 'Status'], [...(e.runs || [])].reverse().map(r => { const [s, k] = statuts[r.statut] || [r.statut, 'gris']; return h`<tr><td>${lien('hcp', { p: 'run', run: r.id }, r.id)}</td><td>${r.message}</td><td>${sources[r.source] || r.source}</td><td>${r.quand}</td><td>${puce(s, k)}</td></tr>` }), 'No run yet.')}<div class="formu">${bouton('h:run/creer', 'Start a run', { espace: e.nom }, 'fort')}${bouton('h:run/creer', 'Plan only', { espace: e.nom, type: 'plan' })}</div>`
  if (o === 'variables') { const l = hcp.ensembles.filter(s => ['global', e.projet, e.id].includes(s.portee)); c = h`<h3>Workspace variables</h3>${variables(e.vars, { espace: e.nom })}<h3>From variable sets</h3>${tableau(['Set', 'Key', 'Value', 'Category'], l.flatMap(s => (s.vars || []).map(v => h`<tr><td>${s.nom}</td><td><code>${v.cle}</code></td><td>${v.sensible ? '•••' : v.valeur}</td><td>${v.categorie}</td></tr>`)), 'No variable set covers this workspace.')}` }
  if (o === 'etats') c = tableau(['Version', 'Serial', 'Time'], [...(e.etats || [])].reverse().map(s => h`<tr><td>${s.id}</td><td>${s.serial}</td><td>${s.quand}</td></tr>`), 'No state recorded.')
  if (o === 'sante') c = h`<p>A health assessment compares the real infrastructure with the state, like a -refresh-only plan. It reports drift.</p><div class="formu">${e.sante.actif ? bouton('h:espace/sante', 'Turn off', { espace: e.nom, actif: false }) : bouton('h:espace/sante', 'Turn on assessments', { espace: e.nom, actif: true }, 'fort')}${e.sante.actif ? bouton('h:espace/evaluer', e.sante.statut === 'en cours' ? 'Assessment running…' : 'Run an assessment', { espace: e.nom }, 'fort') : ''}</div>${e.sante.statut && e.sante.statut !== 'en cours' ? h`<p>${puce({ sain: 'no drift', derive: 'drift detected', erreur: 'failed' }[e.sante.statut], { sain: 'vert', derive: 'orange', erreur: 'rouge' }[e.sante.statut])}</p><pre class="journal">${ansi(e.sante.detail)}</pre>` : ''}`
  if (o === 'reglages') c = h`<h3>Execution mode</h3><div class="choixmode">${[['remote', 'Remote', 'Plans and applies run on HCP Terraform machines.'], ['local', 'Local', 'Everything runs on your machine. HCP only keeps the state; workspace variables are not passed.'], ['agent', 'Agent', `An agent installed on your side executes the runs. Pool: ${hcp.pools.join(', ')}.`]].map(([k, t, d]) => h`<button class="${e.mode === k ? 'actif' : ''}" data-act="h:espace/mode" data-q="${JSON.stringify({ espace: e.nom, mode: k, pool: k === 'agent' ? hcp.pools[0] : '' })}"><b>${t}</b><span>${d}</span></button>`)}</div>
  <h3>Run triggers</h3><p>A successful apply in a source workspace starts a run <b>here</b>, in ${e.nom}.</p>${tableau(['Source workspace', ''], (e.sources || []).map(id => { const s = hcp.espaces.find(x => x.id === id); return h`<tr><td>${s?.nom}</td><td>${bouton('h:espace/source', 'Remove', { espace: e.nom, source: s?.nom, retire: true })}</td></tr>` }), 'No source.')}<div class="formu"><label>Add a source ${choix('source', [['', 'choose a workspace'], ...hcp.espaces.filter(x => x !== e).map(x => [x.nom, x.nom])], '')}</label>${bouton('source', 'Add', { espace: e.nom }, 'fort')}</div>
  <h3>Project</h3><div class="formu"><label>Project ${choix('projet-' + e.nom, hcp.projets.map(p => [p.id, p.nom]), e.projet)}</label>${bouton('projet', 'Move', { espace: e.nom }, 'fort')}</div>`
  return h`<p>${lien('hcp', { p: 'espaces' }, 'Workspaces')} / ${e.nom}</p><h2>${e.nom}</h2><p>Project ${nomProjet(e.projet)}, execution ${({ remote: 'Remote', local: 'Local', agent: 'Agent' })[e.mode]}${e.verrou ? ', locked' : ''}</p><nav class="sous">${ong.map(([k, t]) => h`<a href="#" data-page="hcp" data-q='${JSON.stringify({ p: 'espace', e: e.nom, o: k })}' class="${o === k ? 'actif' : ''}">${t}</a>`)}</nav>${c}`
}
function hcpPage() {
  if (!hcp) return h`<p>Loading…</p>`
  const q = page.hcp || { p: 'espaces' }, nav = h`<nav class="menu hcp">${[['espaces', 'Workspaces'], ['projets', 'Projects'], ['equipes', 'Teams'], ['ensembles', 'Variable sets'], ['politiques', 'Policies'], ['jetons', 'Tokens']].map(([k, t]) => h`<a href="#" data-page="hcp" data-q='${JSON.stringify({ p: k })}' class="${q.p === k ? 'actif' : ''}">${t}</a>`)}</nav>`
  let c = ''
  if (q.p === 'espaces') c = h`<h2>Workspaces</h2>${tableau(['Name', 'Project', 'Execution', 'Latest run', 'Health'], hcp.espaces.map(e => { const r = (e.runs || []).at(-1), s = r && (statuts[r.statut] || [r.statut, 'gris']); return h`<tr><td>${lien('hcp', { p: 'espace', e: e.nom, o: 'runs' }, e.nom)}</td><td>${nomProjet(e.projet)}</td><td>${e.mode}</td><td>${s ? puce(...s) : ''}</td><td>${e.sante.statut === 'derive' ? puce('drift', 'orange') : e.sante.statut === 'sain' ? puce('healthy', 'vert') : ''}</td></tr>` }), 'No workspace. terraform init creates one when a cloud block targets a new name.')}<div class="formu"><label>New workspace ${champ('nomespace')}</label><label>Project ${choix('projespace', hcp.projets.map(p => [p.id, p.nom]), hcp.projets[0]?.id)}</label>${bouton('espace', 'Create', {}, 'fort')}</div>`
  if (q.p === 'espace') { const e = hcp.espaces.find(e => e.nom === q.e); c = e ? espace(e, q.o || 'runs') : h`<p>This workspace does not exist.</p>` }
  if (q.p === 'run') { const e = hcp.espaces.find(e => (e.runs || []).some(r => r.id === q.run)); c = e ? run(e, e.runs.find(r => r.id === q.run)) : h`<p>This run no longer exists.</p>` }
  if (q.p === 'projets') c = h`<h2>Projects</h2><p>A project groups workspaces. Team permissions and variable sets can apply to all of them at once.</p>${tableau(['Project', 'Workspaces'], hcp.projets.map(p => h`<tr><td>${p.nom}</td><td>${hcp.espaces.filter(e => e.projet === p.id).map(e => e.nom).join(', ')}</td></tr>`), '')}<div class="formu"><label>New project ${champ('nomprojet')}</label>${bouton('projetneuf', 'Create', {}, 'fort')}</div>`
  if (q.p === 'equipes') c = h`<h2>Teams</h2>${hcp.equipes.map(t => h`<h3>${t.nom}</h3><p>${(t.membres || []).join(', ')}</p>${t.nom === 'owners' ? h`<p class="note">Every right on the organization.</p>` : tableau(['Project', 'Permission'], hcp.projets.map(p => h`<tr><td>${p.nom}</td><td class="droits">${[['', 'none'], ['read', 'Read'], ['write', 'Write'], ['maintain', 'Maintain'], ['admin', 'Admin']].map(([k, n]) => h`<button class="${(t.droits?.[p.id] || '') === k ? 'actif' : ''}" data-act="h:equipe/droit" data-q="${JSON.stringify({ equipe: t.nom, projet: p.id, niveau: k })}">${n}</button>`)}</td></tr>`), '')}`)}`
  if (q.p === 'ensembles') c = h`<h2>Variable sets</h2><p>The same variables for several workspaces: the whole organization, a project or one workspace.</p>${(hcp.ensembles || []).map(s => h`<h3>${s.nom}</h3><div class="formu"><label>Applies to ${choix('portee-' + s.id, [['', 'nothing yet'], ['global', 'the whole organization'], ...hcp.projets.map(p => [p.id, 'project ' + p.nom]), ...hcp.espaces.map(e => [e.id, 'workspace ' + e.nom])], s.portee)}</label>${bouton('portee', 'Save', { ensemble: s.id }, 'fort')}</div>${variables(s.vars, { ensemble: s.id })}`)}<div class="formu"><label>New variable set ${champ('nomensemble')}</label>${bouton('ensemble', 'Create', {}, 'fort')}</div>`
  if (q.p === 'politiques') c = h`<h2>Policies</h2><p>They are evaluated after the plan and before the apply.</p>${tableau(['Policy', 'Level', 'Rule', 'Scope'], hcp.politiques.map(p => h`<tr><td>${p.nom}</td><td>${p.niveau}</td><td>${p.texte}</td><td>${p.projet ? 'project ' + nomProjet(p.projet) : 'organization'}</td></tr>`), 'No policy.')}<p class="note">advisory warns, soft-mandatory can be overridden, hard-mandatory cannot.</p>`
  if (q.p === 'jetons') c = h`<h2>Access tokens</h2><p>A token stands in for your password in the terminal. It is only shown once.</p>${jetonNeuf ? h`<div class="decision">Your new token: <code class="jeton">${jetonNeuf}</code> <button data-copie="${jetonNeuf}">Copy</button><br>Paste it in the terminal with Ctrl+V, at the "Enter a value" prompt. Nothing will show, and that is normal.</div>` : ''}${tableau(['Token', 'Description'], Object.entries(hcp.jetons).map(([k, d]) => h`<tr><td><code>${k}</code></td><td>${d}</td></tr>`), 'No token.')}<div class="formu"><label>Description ${champ('descjeton', '', 'terraform login')}</label>${bouton('jeton', 'Create a token', {}, 'fort')}</div>`
  return h`<header class="bandeau hcp"><b>HCP Terraform</b> organization ormelis</header><div class="doc">${nav}<article>${c}</article></div>`
}

function dessine() {
  const el = $('#page'); if (!el || !el.offsetParent) return // invisible : redessiné à l'ouverture
  const s = sites.find(s => s[0] === ici)
  pose($('#signets'), h`${sites.map(([k, t]) => h`<button data-site="${k}" class="${k === ici ? 'actif' : ''}">${t}</button>`)}`)
  $('#adresse').textContent = 'https://' + s[2]
  if (ici !== 'doc' && ici !== 'hcp' && !monde) return
  const focus = document.activeElement?.dataset?.champ, haut = el.scrollTop, ch = document.activeElement, pos = focus && ch.selectionStart
  if (pose(el, { doc, rempart, nova, azure, vault, hcp: hcpPage }[ici]()) && focus) { const n = el.querySelector(`[data-champ="${CSS.escape(focus)}"]`); if (n) { n.focus(); try { n.setSelectionRange(pos, pos) } catch {} } }
  el.scrollTop = haut; el.className = 'site-' + ici
}
export const redessine = dessine

async function agit(a, q) {
  const f = formulaire, raz = (...l) => l.forEach(k => delete f[k])
  if (a.startsWith('c:')) { menace = null; await api('console', { action: a.slice(2), ...q }); return }
  if (a.startsWith('h:')) return api('hcp/action', { action: a.slice(2), ...q })
  const act = (action, x) => api('hcp/action', { action, ...x })
  if (a === 'var') { await act('var/poser', { ...q, cle: (f.cle || '').trim(), valeur: f.valeur || '', categorie: f.cat || 'terraform', hcl: !!f.hcl, sensible: !!f.sensible }); raz('cle', 'valeur', 'hcl', 'sensible') }
  if (a === 'source') { await act('espace/source', { ...q, source: f.source || '' }); raz('source') }
  if (a === 'projet') { const e = hcp.espaces.find(e => e.nom === q.espace); await act('espace/projet', { ...q, projet: f['projet-' + q.espace] ?? e.projet }) }
  if (a === 'espace') { await act('espace/creer', { nom: f.nomespace || '', projet: f.projespace ?? hcp.projets[0].id }); raz('nomespace') }
  if (a === 'projetneuf') { await act('projet/creer', { nom: f.nomprojet || '' }); raz('nomprojet') }
  if (a === 'ensemble') { await act('ensemble/creer', { nom: f.nomensemble || '', portee: '' }); raz('nomensemble') }
  if (a === 'portee') await act('ensemble/portee', { ...q, portee: f['portee-' + q.ensemble] ?? hcp.ensembles.find(s => s.id === q.ensemble).portee })
  if (a === 'jeton') { jetonNeuf = (await act('jeton/creer', { description: f.descjeton || '' })).jeton; raz('descjeton') }
}
export function monte(el) {
  el.innerHTML = `<div id="signets"></div><div id="adresse"></div><div id="page"></div>`
  el.addEventListener('click', async e => {
    const b = e.target.closest('[data-site],[data-doc],[data-page],[data-act],[data-menace],[data-copie]'); if (!b) return
    e.preventDefault(); const d = b.dataset
    if (d.site) { ici = d.site; jetonNeuf = null; dessine(); $('#page').scrollTop = 0 }
    else if (d.doc) { page.doc = d.doc; dessine(); const a = $('#page article'); if (a) a.scrollTop = 0; $('#page').scrollTop = 0 }
    else if (d.page) { page[d.page] = JSON.parse(d.q); formulaire = {}; menace = null; if (page.hcp?.p !== 'jetons') jetonNeuf = null; dessine() }
    else if (d.act) { b.disabled = true; try { await agit(d.act, JSON.parse(d.q)); await (d.act.startsWith('c:') ? chargeMonde() : chargeHCP()) } catch (x) { dis('bandeau', x.message) } b.disabled = false; $('#page')._s = ''; dessine() }
    else if ('menace' in d) { menace = d.menace; dessine() }
    else if (d.copie) { navigator.clipboard.writeText(d.copie).then(() => b.textContent = 'Copied') }
  })
  const garde = e => { const c = e.target.dataset?.champ; if (c) formulaire[c] = e.target.type === 'checkbox' ? e.target.checked : e.target.value }
  el.addEventListener('input', garde); el.addEventListener('change', garde)
  el.addEventListener('keydown', e => { if (e.key === 'Enter' && e.target.matches('input[data-champ]')) e.target.closest('.formu')?.querySelector('button.fort')?.click() })
}
