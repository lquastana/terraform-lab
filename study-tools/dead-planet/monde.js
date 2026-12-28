'use strict';
// Le monde : la carte (en cases), ce qui bloque, et le dessin du sol pour chaque étape de la planète.
const T = 40, MW = 100, MH = 80;
const SOL = 0, MUR = 1, LIT = 2, LAVE = 3, GOUFFRE = 4;
const carte = new Uint8Array(MW * MH).fill(MUR), chemin = new Uint8Array(MW * MH), pont = new Uint8Array(MW * MH), nenu = new Uint8Array(MW * MH);
const I = (x, y) => y * MW + x;
const alea = (x, y, s = 0) => { let n = Math.imul(x + 374, 668265263) ^ Math.imul(y + 91, 374761393) ^ Math.imul(s + 7, 1274126177); n = Math.imul(n ^ n >>> 13, 1103515245); return ((n ^ n >>> 16) >>> 0) / 4294967296 };
const bruit = (x, y, s = 0) => { const a = Math.floor(x), b = Math.floor(y), u = x - a, v = y - b, f = u * u * (3 - 2 * u), h = v * v * (3 - 2 * v); return (alea(a, b, s) * (1 - f) + alea(a + 1, b, s) * f) * (1 - h) + (alea(a, b + 1, s) * (1 - f) + alea(a + 1, b + 1, s) * f) * h };
const type = (x, y) => x < 0 || y < 0 || x >= MW || y >= MH ? MUR : carte[I(x, y)];
const pourCases = f => { for (let y = 2; y < MH - 2; y++) for (let x = 2; x < MW - 2; x++) f(x, y) };

function zone(cx, cy, rx, ry, t = SOL, k = .3) { pourCases((x, y) => { if (Math.hypot((x + .5 - cx) / rx, (y + .5 - cy) / ry) + (bruit(x * .4, y * .4, 3) - .5) * k < 1) carte[I(x, y)] = t }) }
function piste(pts, l, t = SOL, couche) {
  for (let i = 1; i < pts.length; i++) { const [ax, ay] = pts[i - 1], [bx, by] = pts[i], dx = bx - ax, dy = by - ay, n = dx * dx + dy * dy;
    pourCases((x, y) => { const u = Math.max(0, Math.min(1, ((x + .5 - ax) * dx + (y + .5 - ay) * dy) / n)); if (Math.hypot(x + .5 - ax - dx * u, y + .5 - ay - dy * u) + (bruit(x * .5, y * .5, 9) - .5) * .8 < l / 2) (couche || carte)[I(x, y)] = couche ? 1 : t }) }
}
// Lieux
zone(50, 62, 9, 7); zone(50, 42, 13, 8); zone(18, 24, 12, 9); zone(81, 41, 14, 12); zone(80, 24, 10, 6); zone(20, 62, 13, 10); zone(50, 12, 11, 8, SOL, .15); zone(66, 58, 7, 5);
zone(5.5, 13, 3, 3); zone(7, 74, 3.4, 3);
// Passages
const PISTES = [[[50, 62], [50, 42]], [[50, 42], [31, 37], [20, 27]], [[50, 42], [70, 37]], [[50, 42], [50, 14]], [[50, 62], [66, 58]], [[50, 62], [22, 62]], [[80, 24], [80, 34]], [[66, 58], [74, 50]]];
for (const p of PISTES) piste(p, 5);
piste([[12, 20], [5.5, 13]], 3); piste([[13, 68], [7, 74]], 3);
// Le lit de la rivière et le lac, à sec au début
const RIVIERE = [[76, 43], [62, 48], [50, 51], [42, 54], [36, 59]];
piste(RIVIERE, 6.5); piste(RIVIERE, 3, LIT); zone(82, 42, 8.5, 6.5, LIT, .25); zone(82, 42, 2.6, 2.2, SOL, 0);
pourCases((x, y) => { const i = I(x, y);
  if (carte[i] !== MUR && y > 50 && y < 72 && Math.abs(x + .5 - 36 + (bruit(y * .5, 1) - .5) * 2) < 2.8) carte[i] = LAVE;
  if (carte[i] !== MUR && y >= 25 && y <= 28 && x > 40 && x < 60) carte[i] = GOUFFRE;
  if (carte[i] === LIT && x >= 49 && x <= 50) pont[i] = 2;
  if (carte[i] === GOUFFRE && x >= 49 && x <= 50) pont[i] = 1;
  if (carte[i] === LIT && x === 82 && y > 42) nenu[i] = 1 });
for (const p of PISTES) piste(p, 1.7, 0, chemin);

// Ce qui bloque dépend de l'étape : 0 morte, 1 air, 2 eau, 3 forêt
function solide(x, y, e) { const t = type(x, y), i = I(x, y);
  return t === MUR || t === LAVE && e < 2 || t === GOUFFRE && !(e > 2 && pont[i]) || t === LIT && e > 1 && !pont[i] && !(e > 2 && nenu[i]) }

const PAL = [
  { sol: '#8f8882', sol2: '#827b76', chem: '#a39b92', rive: '#79726d', lit: '#69625f', haut: '#6c6566', bord: '#8d8584', face: '#433d42', face2: '#544c50', grain: '#6f6864' },
  { sol: '#cf9866', sol2: '#c08856', chem: '#e3b684', rive: '#b57b4e', lit: '#a06a45', haut: '#a8614a', bord: '#d28a66', face: '#6d3a36', face2: '#854a40', grain: '#a87048' },
  { sol: '#c9a368', sol2: '#adA05c', chem: '#e2bd84', rive: '#e6cf98', lit: '#3aa7bd', prof: '#2789a8', haut: '#97694c', bord: '#c7946a', face: '#66413a', face2: '#7d5244', grain: '#8c9a52' },
  { sol: '#86b65a', sol2: '#76a84f', chem: '#e0bf86', rive: '#ecd79f', lit: '#38b0c6', prof: '#2592b1', haut: '#4f8f50', bord: '#82bd62', face: '#7a5540', face2: '#8f674c', grain: '#5f9443' }];
const FLEURS = ['#fff4d6', '#f7a8b8', '#ffd45e', '#f2643d'];

const CH = 400, dalles = new Map(); let qual = 1;
function dalle(cx, cy, e) { const k = e * 1e4 + cy * 100 + cx; let d = dalles.get(k); if (d) { dalles.delete(k); dalles.set(k, d); return d }
  d = document.createElement('canvas'); d.width = d.height = Math.ceil(CH * qual); peins(d.getContext('2d'), cx, cy, e); dalles.set(k, d);
  if (dalles.size > 64) dalles.delete(dalles.keys().next().value); return d }

function peins(k, cx, cy, e) {
  const P = PAL[e], n = CH / T, x0 = cx * n, y0 = cy * n;
  k.scale(qual, qual); k.translate(-cx * CH, -cy * CH); k.fillStyle = P.sol; k.fillRect(cx * CH, cy * CH, CH, CH);
  const cases = f => { for (let y = y0 - 2; y < y0 + n + 2; y++) for (let x = x0 - 2; x < x0 + n + 2; x++) f(x, y, x * T, y * T, type(x, y)) };
  // Une masse continue : on n'arrondit que les coins libres, on adoucit les coins rentrants et on bosselle les bords.
  const blob = (test, col, m, dy = 0, r = 17) => { const est = (x, y) => test(x, y, type(x, y)); const coins = new Path2D(); k.fillStyle = col; k.beginPath(); cases((x, y, X, Y, t) => { if (!test(x, y, t)) return;
    const h = est(x, y - 1), b = est(x, y + 1), g = est(x - 1, y), d = est(x + 1, y), R = Math.max(2, r + m), c = (u, v) => u || v ? 0 : R, l = X - (g ? 1 : m), a = Y - (h ? 1 : m) + dy, w = X + T + (d ? 1 : m) - l, q = Y + T + (b ? 1 : m) + dy - a;
    k.roundRect(l, a, w, q, [c(h, g), c(h, d), c(b, d), c(b, g)]);
    const bosse = (px, py, s) => { const e = 9 + alea(x, y, s) * 9; k.moveTo(px + e, py); k.arc(px, py, e, 0, 7) }, j = s => 8 + alea(x, y, s) * 24;
    if (!h) bosse(X + j(5), Y - m + dy + 7, 6); if (!b) bosse(X + j(7), Y + T + m + dy - 7, 8); if (!g) bosse(X - m + 7, Y + j(9) + dy, 10); if (!d) bosse(X + T + m - 7, Y + j(11) + dy, 12);
    for (const [u, v] of [[-1, -1], [1, -1], [1, 1], [-1, 1]]) if (est(x + u, y) && est(x, y + v) && !est(x + u, y + v)) { const px = X + (u > 0 ? T : 0), py = Y + (v > 0 ? T : 0) + dy, f = 13 + m; coins.moveTo(px - u * 2, py - v * 2); coins.lineTo(px + u * f, py - v * 2); coins.quadraticCurveTo(px + u * m, py + v * m, px - u * 2, py + v * f); coins.closePath() } }); k.fill(); k.fill(coins) };
  const rond = (x, y, a, b, c, w = 0) => { k.fillStyle = c; k.beginPath(); k.ellipse(x, y, a, b, w, 0, 7); k.fill() };
  k.globalAlpha = .55; cases((x, y, X, Y) => { if (alea(x, y, 1) < .5) rond(X + alea(x, y, 2) * T, Y + alea(x, y, 3) * T, 16 + alea(x, y, 4) * 34, 9 + alea(x, y, 5) * 18, P.sol2) }); k.globalAlpha = 1;
  k.globalAlpha = .75; blob((x, y) => x >= 0 && y >= 0 && x < MW && y < MH && chemin[I(x, y)], P.chem, 1); k.globalAlpha = 1;
  cases((x, y, X, Y, t) => { if (t !== SOL) return; const a = alea(x, y, 11), px = X + alea(x, y, 12) * T, py = Y + alea(x, y, 13) * T;
    if (a < .22) { rond(px, py + 2, 4, 2.4, P.grain); rond(px, py, 3.6, 2.4, P.chem) }
    else if (a < .3 && e < 2) { k.strokeStyle = P.grain; k.lineWidth = 1.6; k.beginPath(); k.moveTo(px - 12, py); k.lineTo(px - 3, py + 5); k.lineTo(px + 4, py - 1); k.lineTo(px + 13, py + 4); k.stroke() }
    if (e > 1 && a > (e > 2 ? .45 : .8)) { k.strokeStyle = e > 2 ? (a > .7 ? '#5d9441' : '#a3cf6d') : '#7f9a4a'; k.lineWidth = 2; k.lineCap = 'round'; k.beginPath(); for (let i = -1; i < 2; i++) { k.moveTo(px + i * 3, py); k.lineTo(px + i * 5, py - 7 - alea(x, y, 14 + i) * 4) } k.stroke() }
    if (e > 2 && a > .86) for (let i = 0; i < 5; i++) { const w = i * 1.26, c = FLEURS[Math.floor(alea(x, y, 20) * 4)]; rond(px + 9 + Math.cos(w) * 3.2, py + 5 + Math.sin(w) * 3.2, 2.4, 2.4, c); if (i === 4) rond(px + 9, py + 5, 1.8, 1.8, '#b5651d') } });
  const eau = (x, y, t) => t === LIT;
  blob(eau, P.rive, 9); blob(eau, P.lit, 1);
  if (e > 1) blob((x, y, t) => { if (t !== LIT) return false; for (let a = -1; a < 2; a++) for (let b = -1; b < 2; b++) if (type(x + a, y + b) !== LIT) return false; return true }, P.prof, 2);
  else cases((x, y, X, Y, t) => { if (t === LIT && alea(x, y, 31) < .5) { k.strokeStyle = P.rive; k.lineWidth = 2; k.beginPath(); k.moveTo(X + 4, Y + 20); k.lineTo(X + 18, Y + 14); k.lineTo(X + 30, Y + 24); k.moveTo(X + 18, Y + 14); k.lineTo(X + 22, Y + 2); k.stroke() } });
  const lave = (x, y, t) => t === LAVE;
  if (e < 2) { blob(lave, '#3b1f22', 6); blob(lave, '#e8502a', -3); cases((x, y, X, Y, t) => { if (t === LAVE) { rond(X + 20, Y + 20, 14 * alea(x, y, 41) + 4, 9 * alea(x, y, 42) + 3, '#ffb648'); if (alea(x, y, 43) < .4) rond(X + 30 * alea(x, y, 44), Y + 30 * alea(x, y, 45), 9, 6, '#3b1f22') } }) }
  else { blob(lave, '#5a5356', 5); blob(lave, '#6d6568', -1); cases((x, y, X, Y, t) => { if (t === LAVE) { k.strokeStyle = '#4a4447'; k.lineWidth = 2; k.beginPath(); k.moveTo(X, Y + 22); k.lineTo(X + 16, Y + 16); k.lineTo(X + 26, Y + 28); k.lineTo(X + 40, Y + 20); k.stroke() } }) }
  const vide = (x, y, t) => t === GOUFFRE;
  blob(vide, P.face, 5); blob(vide, '#15121c', 0, 12, 8);
  cases((x, y, X, Y, t) => { const i = I(x, y);
    if (t === LIT && pont[i]) { k.fillStyle = '#5b4a42'; k.fillRect(X - 1, Y, T + 2, T + 4); for (let j = 0; j < 3; j++) { k.fillStyle = j % 2 ? '#c9b294' : '#d8c3a5'; k.beginPath(); k.roundRect(X, Y + j * 13.4, T, 11.6, 3); k.fill() } }
    if (t === GOUFFRE && pont[i] && e > 2) { k.lineCap = 'round'; for (const [o, w, c] of [[6, 13, '#3c7340'], [20, 15, '#4f8f4a'], [34, 13, '#3c7340'], [13, 6, '#7fbb58'], [28, 6, '#7fbb58']]) { k.strokeStyle = c; k.lineWidth = w; k.beginPath(); k.moveTo(X + o, Y - 4); k.bezierCurveTo(X + o + 7, Y + 12, X + o - 7, Y + 28, X + o, Y + 45); k.stroke() } }
    if (t === LIT && nenu[i] && e > 2) { rond(X + 20, Y + 23, 22, 17, '#1f7f93'); k.fillStyle = '#5fae52'; k.beginPath(); k.moveTo(X + 20, Y + 20); k.ellipse(X + 20, Y + 20, 22, 17, 0, .4, 6.1); k.fill(); rond(X + 14, Y + 16, 9, 5, '#8bcf6c') } });
  // Falaises : ombre, face, dessus
  const mur = (x, y, t) => t === MUR;
  blob(mur, 'rgba(20,12,18,.2)', 5, 32); blob(mur, P.face, 2, 21); 
  cases((x, y, X, Y, t) => { if (t === MUR && type(x, y + 1) !== MUR) for (let j = 0; j < 3; j++) { k.fillStyle = P.face2; k.beginPath(); k.roundRect(X + 2 + j * 13, Y + 32 + alea(x, y, 50 + j) * 6, 8, 18 + alea(x, y, 53 + j) * 8, 4); k.fill() } });
  blob(mur, P.bord, 3, -9); blob(mur, P.haut, 0, -5);
  k.globalAlpha = .5; cases((x, y, X, Y, t) => { if (t === MUR && alea(x, y, 60) < .45) rond(X + alea(x, y, 61) * T, Y + alea(x, y, 62) * T - 6, 8 + alea(x, y, 63) * 15, 4 + alea(x, y, 64) * 8, e > 2 ? '#3f7a46' : P.face2) }); k.globalAlpha = 1;
}
