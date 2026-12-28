// Le clavier, dans tous les sens : touches AZERTY ou QWERTY, Windows réglé pareil ou à l'envers.
//   node outils/clavier.mjs [port]
import { ouvre } from './page.mjs'
import { dors } from './banc.mjs'
import { build } from 'esbuild'
const { outputFiles: [f] } = await build({ stdin: { contents: "export { dispositions } from './src/clavier.js'", resolveDir: '.' }, bundle: true, write: false, format: 'esm' }); globalThis.localStorage = { getItem() {} }
const { dispositions } = await import('data:text/javascript;base64,' + Buffer.from(f.contents).toString('base64'))
const o = await ouvre(+(process.argv[2] || 8874), 'clavier', { clavier: null }), { page, p } = o, cdp = await page.context().newCDPSession(page)
const ok = (n, v, vu) => { console.log((v ? '✓ ' : '✗ ') + n + (v ? '' : ' : ' + JSON.stringify(vu))); if (!v) process.exitCode = 1 }
const vk = { Backquote: 222, Minus: 219, Equal: 187, BracketLeft: 221, BracketRight: 186, Backslash: 220, Semicolon: 77, Quote: 192, IntlBackslash: 226, Comma: 188, Period: 190, Slash: 191, Space: 32, Enter: 13 }
const ou = (nom, c) => { for (const [code, t] of Object.entries(dispositions[nom])) { const i = t.indexOf(c); if (i >= 0) return [code, i] } if (c === ' ') return ['Space', 0]; throw new Error(nom + ' ne sait pas écrire ' + c) }
// Frappe la touche physique que le joueur viserait ; Windows (fen) y met son propre caractère.
async function touche(fen, code, i, ctrl) {
  let k = code === 'Space' ? ' ' : dispositions[fen][code]?.[i] ?? ''; const mort = k[0] === '†'; if (mort) k = 'Dead'
  const modifiers = i === 1 ? 8 : i === 2 ? (fen === 'azerty' ? 3 : 1) : ctrl ? 2 : 0
  const v = vk[code] || (code.startsWith('Digit') ? code.charCodeAt(5) : (/^[a-z]$/i.test(k) ? k.toUpperCase().charCodeAt(0) : 0))
  if (i === 2) await cdp.send('Input.dispatchKeyEvent', { type: 'rawKeyDown', key: fen === 'azerty' ? 'AltGraph' : 'Alt', code: 'AltRight', location: 2, windowsVirtualKeyCode: 18, modifiers })
  // Sous Windows américain, AltGr n'est qu'un Alt : la touche arrive avec son caractère simple.
  if (i === 2 && fen === 'qwerty') k = dispositions[fen][code]?.[0] || ''
  const texte = mort || ctrl || !k || (i === 2 && fen === 'qwerty') ? undefined : k
  await cdp.send('Input.dispatchKeyEvent', { type: texte ? 'keyDown' : 'rawKeyDown', modifiers, key: k || 'Unidentified', code, windowsVirtualKeyCode: v, text: texte })
  await cdp.send('Input.dispatchKeyEvent', { type: 'keyUp', modifiers, key: k || 'Unidentified', code, windowsVirtualKeyCode: v })
  if (i === 2) await cdp.send('Input.dispatchKeyEvent', { type: 'keyUp', key: 'AltGraph', code: 'AltRight', windowsVirtualKeyCode: 18 })
}
const tape = async (tou, fen, t) => { for (const c of t) await touche(fen, ...ou(tou, c)) }
const ligne = { azerty: `echo "azqwm AZQWM 0123456789 {}[]#|@ éèàç &'(-_)=;:! ,?./%*+<>$"`, qwerty: `echo "azqwm AZQWM 0123456789 {}[]#|@ ~^&'(-_)=;:! ,?./%*+<>$"` }
await page.waitForSelector('#voile.question'); await page.screenshot({ path: 'captures/k-question.png' })
for (const [tou, fen] of [['azerty', 'qwerty'], ['qwerty', 'azerty'], ['azerty', 'azerty'], ['qwerty', 'qwerty']]) {
  const nom = `touches ${tou}, Windows ${fen}`, premier = tou === 'azerty' && fen === 'qwerty'
  if (!premier) { await page.click('[data-ui=menu]'); await page.click('.pile >> text=Settings'); await page.click('[data-ui=touche]') }
  await touche(fen, tou === 'azerty' ? 'KeyQ' : 'KeyA', 0); await dors(200)
  const r = await page.evaluate(() => JSON.parse(localStorage.getItem('vigilance-reglages')).clavier); ok(nom + ' : détecté', r === tou, r)
  if (premier) { await page.click('text=Sit down'); await page.waitForSelector('#voile', { state: 'hidden', timeout: 30000 }); await dors(1200); await page.click('[data-vue=atelier]'); await page.click('[data-ouvre="portal/variables.tf"] span'); await dors(400) }
  else {
    await page.click('#voile .essai'); await tape(tou, fen, 'azqwm {}[]#|'); const v = await page.inputValue('#voile .essai'); ok(nom + ' : champ de saisie', v === 'azqwm {}[]#|', v)
    if (tou === 'qwerty' && fen === 'azerty') await page.screenshot({ path: 'captures/k-reglages.png' })
    await page.click('text=Close'); await dors(200)
  }
  await page.click('#terminal .xterm-screen'); await tape(tou, fen, 'clear'); await page.keyboard.press('Enter'); await dors(300)
  await tape(tou, fen, ligne[tou]); await page.keyboard.press('Enter'); await dors(500)
  const e = (await p.ecran()).split('\n').filter(l => l.trim()), att = ligne[tou].slice(6, -1); ok(nom + ' : terminal', e.some(l => l === att), e.slice(-3))
  // Ctrl+A puis écrire devant ; Ctrl+W efface un mot.
  await tape(tou, fen, 'fin'); await touche(fen, ou(tou, 'a')[0], 0, true); await tape(tou, fen, 'echo de'); await page.keyboard.press('Enter'); await dors(400); ok(nom + ' : Ctrl+A', (await p.ecran()).split('\n').some(l => l === 'defin'), (await p.ecran()).slice(-120))
  await tape(tou, fen, 'echo un deux'); await touche(fen, ou(tou, 'w')[0], 0, true); await tape(tou, fen, 'trois'); await page.keyboard.press('Enter'); await dors(400); ok(nom + ' : Ctrl+W', (await p.ecran()).split('\n').some(l => l === 'un trois'), (await p.ecran()).slice(-120))
  await page.click('#editeur .cm-content'); await touche(fen, ou(tou, 'a')[0], 0, true); await tape(tou, fen, 'variable "zq" { default = [1, "a"] }'); await dors(1100)
  const c = (await p.lit('portal/variables.tf')).trim(); ok(nom + ' : éditeur (Ctrl+A, accolades fermées une fois)', c === 'variable "zq" { default = [1, "a"] }', c)
  await touche(fen, ou(tou, 'z')[0], 0, true); await dors(900); const z = (await p.lit('portal/variables.tf')).trim(); ok(nom + ' : Ctrl+Z', z !== c, z)
}
console.log('erreurs : ' + (o.erreurs.join('\n') || 'aucune')); await o.ferme(); process.exit()
