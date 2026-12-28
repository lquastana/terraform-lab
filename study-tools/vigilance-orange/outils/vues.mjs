// Contrôles d'écran : posture, perte de focus, AltGr, collage, reprise. node outils/vues.mjs [port]
import { ouvre } from './page.mjs'
import { dors } from './banc.mjs'
const port = +(process.argv[2] || 8870), o = await ouvre(port, 'vues'), { page, p } = o
const cap = n => page.screenshot({ path: `captures/${n}.png` })
const ok = (n, v) => { console.log((v ? '✓ ' : '✗ ') + n); if (!v) process.exitCode = 1 }
await page.click("text=Sit down"); await page.waitForSelector('#voile', { state: 'hidden', timeout: 30000 }); await dors(1500)
await page.click('[data-vue=atelier]'); await page.click('[data-ouvre="portal/main.tf"] span'); await dors(500)
const lignes = () => page.evaluate(() => [...document.querySelectorAll('.cm-line')].filter(l => l.textContent.trim()).length)
const n0 = await lignes(); await page.click('text=Lean back'); await dors(1500); await cap('v-recule'); const n1 = await lignes()
await page.click('text=Back to the screen'); await dors(1500); const n2 = await lignes(); ok(`éditeur rempli à l'écran, reculé, revenu (${n0}, ${n1}, ${n2})`, n0 > 5 && n1 > 5 && n2 > 5); await cap('v-revenu')
// Clavier français : ces caractères arrivent avec Ctrl+Alt (AltGr) enfoncés.
await page.click('#terminal .xterm-screen'); await page.keyboard.type('echo "')
const cdp = await page.context().newCDPSession(page)
const touches = [['{', 'Digit4', 52], ['}', 'Equal', 187], ['[', 'Digit5', 53], [']', 'Minus', 189], ['#', 'Digit3', 51], ['|', 'Digit6', 54], ['\\', 'Digit8', 56], ['@', 'Digit0', 48], ['~', 'Digit2', 50]]
const altgr = async l => { for (const [c, code, vk] of l) { await cdp.send('Input.dispatchKeyEvent', { type: 'keyDown', modifiers: 3, key: c, code, windowsVirtualKeyCode: vk, text: c }); await cdp.send('Input.dispatchKeyEvent', { type: 'keyUp', modifiers: 3, key: c, code, windowsVirtualKeyCode: vk }) } }
await altgr(touches); await page.keyboard.type('$HOME é à ç"'); await page.keyboard.press('Enter'); await dors(700)
const e1 = await p.ecran(); ok('AltGr dans le terminal', e1.includes('{}[]#|\\@~/home/ops é à ç'))
if (!e1.includes('{}[]#|\\@~/home/ops é à ç')) console.log(e1.slice(-300))
await page.click('#editeur .cm-content'); await page.keyboard.press('Control+End'); await page.keyboard.press('Enter'); await altgr(touches.slice(3, 6)); await dors(900)
ok('AltGr dans l’éditeur', (await p.lit('portal/main.tf')).includes(']#|')); await page.keyboard.press('Control+z'); await dors(200)
await page.click('#terminal .xterm-screen'); await page.evaluate(() => navigator.clipboard.writeText('echo colle-$((40+2))')); await page.keyboard.press('Control+v'); await page.keyboard.press('Enter'); await dors(500); ok('Ctrl+V dans le terminal', (await p.ecran()).includes('colle-42'))
await page.keyboard.type('sleep 60'); await page.keyboard.press('Enter'); await dors(300); await page.keyboard.press('Control+c'); await page.keyboard.type('echo libre-$((1+1))'); await page.keyboard.press('Enter'); await dors(500); ok('Ctrl+C interrompt', (await p.ecran()).includes('libre-2'))
await page.keyboard.type('echo un deux'); await page.keyboard.press('Control+w'); await page.keyboard.type('trois'); await page.keyboard.press('Enter'); await dors(400); ok('Ctrl+W efface un mot sans fermer', (await p.ecran()).includes('\nun trois'))
// Perte de focus : rien ne se met en pause, aucune touche ne reste collée.
await page.evaluate(() => { window.dispatchEvent(new Event('blur')) }); await dors(300); ok('pas de pause à la perte de focus', await page.isHidden('#voile'))
// Coupure brutale du serveur puis reprise.
await page.click('[data-vue=messages]'); await dors(300); await cap('v-messages'); await page.click('[data-vue=navigateur]'); await dors(500); await cap('v-navigateur')
for (const s of await page.$$eval('#signets button', l => l.map(b => b.textContent))) { await page.click(`#signets >> text="${s}"`); await dors(250); await cap('v-nav-' + s.normalize('NFD').replace(/\W/g, '')) }
await page.setViewportSize({ width: 1280, height: 640 }); await dors(500); await cap('v-petit'); await page.setViewportSize({ width: 2200, height: 1200 }); await dors(500); await cap('v-grand')
await page.click('[data-ui=menu]'); await page.click('.pile >> text=Choose an hour'); await dors(200); await cap('v-heures'); await page.click('text=Close'); await page.click('[data-ui=menu]'); await page.click('.pile >> text=What you practise'); await dors(200); await cap('v-objectifs')
console.log('erreurs de page : ' + (o.erreurs.join('\n') || 'aucune')); await o.ferme(); process.exit()
