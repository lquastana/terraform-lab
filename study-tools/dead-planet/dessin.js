'use strict';
// Tous les dessins animés. `g` est le contexte en cours, l'origine d'un personnage est entre ses pieds.
let g = null;
const TAU = Math.PI * 2, sin = Math.sin, cos = Math.cos, borne = (v, a, b) => Math.max(a, Math.min(b, v)), mix = (a, b, t) => a + (b - a) * t;
const doux = t => { t = borne(t, 0, 1); return t * t * (3 - 2 * t) };
function ell(x, y, a, b = a, w = 0, c) { if (c) g.fillStyle = c; g.beginPath(); g.ellipse(x, y, Math.max(0, a), Math.max(0, b), w, 0, 7); g.fill() }
function rr(x, y, w, h, r, c) { if (c) g.fillStyle = c; g.beginPath(); g.roundRect(x, y, w, h, r); g.fill() }
function poly(p, c) { if (c) g.fillStyle = c; g.beginPath(); p.forEach(([x, y], i) => i ? g.lineTo(x, y) : g.moveTo(x, y)); g.closePath(); g.fill() }
function trait(p, w, c) { g.strokeStyle = c; g.lineWidth = w; g.lineCap = g.lineJoin = 'round'; g.beginPath(); p.forEach(([x, y], i) => i ? g.lineTo(x, y) : g.moveTo(x, y)); g.stroke() }
const ombre = (x, y, a) => ell(x, y, a, a * .4, 0, 'rgba(24,14,22,.28)');
function en(x, y, f, s = 1, sy = s) { g.save(); g.translate(x, y); g.scale(s, sy); f(); g.restore() }
const lueurs = {};
function lueur(x, y, r, c, a = 1) { let s = lueurs[c]; if (!s) { s = lueurs[c] = document.createElement('canvas'); s.width = s.height = 128; const k = s.getContext('2d'), d = k.createRadialGradient(64, 64, 0, 64, 64, 64); d.addColorStop(0, c); d.addColorStop(.3, c + '88'); d.addColorStop(1, c + '00'); k.fillStyle = d; k.fillRect(0, 0, 128, 128) }
  const p = g.globalAlpha; g.globalAlpha = p * a; g.drawImage(s, x - r, y - r, r * 2, r * 2); g.globalAlpha = p }
function etoile(x, y, r, w, c) { g.fillStyle = c; g.beginPath(); for (let i = 0; i < 10; i++) { const q = i % 2 ? r * .48 : r, a = w + i * TAU / 10 - TAU / 4; g.lineTo(x + cos(a) * q, y + sin(a) * q) } g.closePath(); g.lineJoin = 'round'; g.fill() }

// ---------- Nova ----------
const CB = '#f3ede1', CO = '#cfc5b6', OR = '#f2643d', BO = '#3b4157', PE = '#b9774f', PE2 = '#9c5f3d', CH1 = '#2d2338';
/** dir : 0 face, 1 dos, 2 droite, 3 gauche. m : phase de marche. o : {casque, tir, dort, blesse} */
function nova(dir, m, bouge, t, o = {}) {
  g.save(); if (dir === 3) g.scale(-1, 1); const cote = dir > 1, s = bouge ? sin(m) : 0, saut = bouge ? Math.abs(cos(m)) * 2.5 : sin(t * 2.4) * .7;
  // jambes
  if (cote) { rr(-5 - s * 7, -15 + Math.max(0, -s) * -3, 9, 15, 4, CO); rr(-6 - s * 7, -6 + Math.max(0, -s) * -3, 12, 6, 3, BO); rr(-4 + s * 7, -15 - Math.max(0, s) * 3, 9, 15, 4, CB); rr(-5 + s * 7, -6 - Math.max(0, s) * 3, 12, 6, 3, BO) }
  else for (const k of [-1, 1]) { const l = Math.max(0, s * k) * 5; rr(k * 6 - 4.5, -15 - l, 9, 13, 4, k < 0 ? CO : CB); rr(k * 6 - 5.5, -6 - l, 11, 6, 3, BO) }
  g.translate(0, -saut);
  if (dir === 0 || cote) { rr(cote ? -17 : -14, -36, cote ? 11 : 28, 21, 5, '#7b8296'); if (cote) rr(-17, -31, 11, 4, 1, OR) }
  if (cote) trait([[-2, -29], [-4 - s * 7, -22], [-3 - s * 9, -16]], 7, CO);
  rr(-11, -36, 22, 24, 8, CB); rr(cote ? -11 : 3, -36, 8, 24, 7, CO); rr(-11, -20, 22, 4, 1, OR);
  if (dir === 0) { rr(-6, -31, 9, 7, 2, BO); ell(-3, -27.5, 1.6, 1.6, 0, sin(t * 5) > 0 ? '#7ff0d2' : '#2f8f7c') }
  if (dir === 1) { rr(-9, -37, 18, 19, 5, '#7b8296'); rr(-6, -33, 5, 11, 2, OR); rr(1, -33, 5, 11, 2, '#a7adbd') }
  // bras
  if (cote) { if (o.tir > 0) { trait([[1, -29], [16, -28]], 7, CB); ell(18, -28, 4.5, 4.5, 0, OR) } else { trait([[1, -29], [2 + s * 7, -22], [4 + s * 9, -16]], 7, CB); ell(4 + s * 9, -15, 4, 4, 0, OR) } }
  else for (const k of [-1, 1]) { const u = o.tir > 0 && k > 0; trait([[k * 11, -30], [k * 15, -23 + (u ? -4 : s * k * 3)], [k * (u ? 11 : 14), (u ? -34 : -16 + s * k * 4)]], 6.5, k > 0 ? CO : CB); ell(k * (u ? 11 : 14), u ? -35 : -15 + s * k * 4, 4, 4, 0, OR) }
  // tête
  g.translate(0, -48); const cl = o.dort || (t % 3.7) < .13;
  ell(0, 0, 13, 12.5, 0, PE);
  if (dir === 1) { ell(0, -1, 14, 13.5, 0, CH1); for (let i = -2; i < 3; i++) ell(i * 5, -11 + Math.abs(i) * 2, 5.5, 5.5, 0, CH1) }
  else { const dx = cote ? 5 : 0; g.fillStyle = CH1; g.beginPath(); g.arc(0, -1, 14, Math.PI * (cote ? .72 : 1.02), Math.PI * (cote ? 1.86 : 1.98)); g.quadraticCurveTo(5, -8, -2, -7); g.closePath(); g.fill();
    for (let i = -2; i < 3; i++) ell(i * 5 - (cote ? 3 : 0), -11 + Math.abs(i) * 2 + sin(t * 3 + i) * (o.casque ? 0 : .6), 5.4, 5.2, 0, CH1); if (cote) ell(-10, 0, 5, 8, 0, CH1);
    g.fillStyle = '#241a22'; for (const k of cote ? [.5] : [-1, 1]) { if (cl) rr(dx + k * 5 - 2.4, 2.4, 5, 1.6, 1); else { ell(dx + k * 5, 2, 2.1, 2.9); ell(dx + k * 5 + .7, 1, .8, .8, 0, '#fff'); g.fillStyle = '#241a22' } }
    ell(dx + (cote ? -2 : -8), 6, 2.4, 1.4, 0, '#d98a67'); if (!cote) ell(8, 6, 2.4, 1.4, 0, '#d98a67');
    g.strokeStyle = PE2; g.lineWidth = 1.6; g.beginPath(); g.arc(dx + (cote ? 3 : 0), 5.5, 2.6, .3, 2.8); g.stroke() }
  if (o.casque) { g.fillStyle = 'rgba(180,232,240,.26)'; g.strokeStyle = 'rgba(240,252,255,.85)'; g.lineWidth = 2; g.beginPath(); g.arc(0, 0, 17.5, 0, 7); g.fill(); g.stroke(); trait([[-10, -8], [-7, -12]], 3.4, 'rgba(255,255,255,.85)'); rr(-12, 13, 24, 5, 2.5, '#7b8296') }
  g.restore();
}
/** L'écharpe : une chaîne de points qui suit le cou, simulée dans le monde. */
class Echarpe { constructor() { this.p = [] } 
  pas(x, y, dt, vent) { if (!this.p.length || Math.hypot(this.p[0][0] - x, this.p[0][1] - y) > 120) this.p = Array.from({ length: 8 }, (_, i) => [x - i * 5, y + i * 3, x - i * 5, y + i * 3]);
    this.p.forEach((q, i) => { if (!i) { q[0] = x; q[1] = y; return } const vx = (q[0] - q[2]) * .9, vy = (q[1] - q[3]) * .9; q[2] = q[0]; q[3] = q[1]; q[0] += vx + (vent + sin(tps * 5 - i * .9) * 60) * dt * dt * 6; q[1] += vy + (60 + cos(tps * 6 - i) * 90) * dt * dt * 6 });
    for (let n = 0; n < 4; n++) for (let i = 1; i < this.p.length; i++) { const a = this.p[i - 1], b = this.p[i], dx = b[0] - a[0], dy = b[1] - a[1], d = Math.hypot(dx, dy) || 1, k = (d - 6) / d; if (i > 1) { a[0] += dx * k / 2; a[1] += dy * k / 2; b[0] -= dx * k / 2; b[1] -= dy * k / 2 } else { b[0] -= dx * k; b[1] -= dy * k } } }
  dessine() { const p = this.p; if (!p.length) return; trait(p, 9, '#c9452b'); trait(p.slice(0, 7), 6, OR); trait([[p[0][0] - 9, p[0][1]], [p[0][0], p[0][1] + 3], [p[0][0] + 9, p[0][1]]], 8, OR) } }

// ---------- Provi, le robot ----------
function provi(t, humeur = 0, fx = 1) {
  g.save(); g.scale(fx, 1); const y = sin(t * 3) * 3; g.translate(0, y - 30); lueur(0, 14, 22, '#7ff0d2', .5);
  g.strokeStyle = '#d8dee8'; g.lineWidth = 2.4; g.beginPath(); g.ellipse(0, -17, 13 * Math.abs(cos(t * 22)) + 2, 2.4, 0, 0, 7); g.stroke(); trait([[0, -17], [0, -10]], 2.6, '#7b8296');
  ell(0, 0, 13, 12, 0, '#4d93a8'); ell(-1.5, -1.5, 11.5, 10.5, 0, '#73c3d3'); rr(-9, -6, 19, 12, 5.5, '#17242e');
  g.fillStyle = humeur < 0 ? '#ffb35c' : '#7ff0d2'; if ((t % 4.3) < .14) { rr(-5, -.6, 4, 1.4, 1); rr(3, -.6, 4, 1.4, 1) } else if (humeur > 0) { g.strokeStyle = '#7ff0d2'; g.lineWidth = 2; for (const k of [-3, 5]) { g.beginPath(); g.arc(k, 1.5, 2.6, Math.PI, TAU); g.stroke() } } else { ell(-3, 0, 2.1, 3); ell(5, 0, 2.1, 3) }
  ell(-14, 2, 3, 4, 0, '#4d93a8'); ell(14, 2, 3, 4, 0, '#4d93a8'); g.restore();
}
// ---------- Les Moussus ----------
function moussu(t, n) { const h = Math.abs(sin(t * 2.6 + n * 2)) * 5, e = 1 - h * .012, c = ['#8fbf6a', '#c5b06a', '#7fb8a0'][n]; ombre(0, 0, 15 - h * .5);
  g.save(); g.translate(0, -h); g.scale(1 / e, e); ell(-6, -2, 4, 3, 0, '#5a4a3c'); ell(6, -2, 4, 3, 0, '#5a4a3c'); for (let i = 0; i < 13; i++) { const a = i / 13 * TAU; ell(cos(a) * 12, -15 + sin(a) * 10, 6, 5.5, a, i > 1 && i < 6 ? '#5f8a52' : c) } ell(0, -15, 13, 11, 0, c);
  const f = ((t + n) % 3.1) < .12; for (const k of [-5, 5]) f ? rr(k - 2.5, -15, 5, 1.6, 1, '#2a2430') : (ell(k, -15, 3, 3.8, 0, '#2a2430'), ell(k + 1, -16.4, 1.1, 1.1, 0, '#fff')); ell(-9, -11, 2.4, 1.5, 0, '#eaa58c'); ell(9, -11, 2.4, 1.5, 0, '#eaa58c');
  trait([[0, -25], [2 + sin(t * 2 + n) * 2, -33]], 2, '#4f7a48'); ell(3 + sin(t * 2 + n) * 2, -35, 4, 3, .5, '#f7c948'); g.restore() }

// ---------- Les Dérives ----------
const V1 = '#c3f53c', V2 = '#7cc21f', V3 = '#24331a';
function derive(e, t) { const f = e.choc > 0; ombre(0, 0, e.r * 1.05);
  g.save(); if (sin(t * 9 + e.id * 3) > .93) g.translate(5 * sin(t * 50), 0); const A = f ? '#fff' : V1, B = f ? '#fff' : V2;
  if (e.k === 'glu' || e.k === 'gros') { const s = e.r / 15, q = sin(e.m * 2), sq = 1 + q * .14; g.scale(s * sq, s * (2 - sq)); g.fillStyle = B; g.beginPath(); g.moveTo(-17, 0); g.bezierCurveTo(-19, -26, -8, -31, 0, -31); g.bezierCurveTo(9, -31, 19, -26, 17, 0); for (let i = 0; i < 4; i++) g.quadraticCurveTo(17 - i * 8.5 - 4.2, 5 + sin(t * 8 + i) * 3, 17 - (i + 1) * 8.5, 0); g.fill(); ell(-3, -17, 12, 12, 0, A);
    for (const k of [-5, 6]) { ell(k + e.fx * 2, -16, 4, 5, 0, '#fff'); ell(k + e.fx * 3.4, -15, 2, 3, 0, V3) } trait([[-9 + e.fx * 2, -24], [-2 + e.fx * 2, -21]], 2.6, V3); trait([[11 + e.fx * 2, -24], [4 + e.fx * 2, -21]], 2.6, V3); if (e.k === 'gros') { g.fillStyle = V3; g.beginPath(); g.ellipse(e.fx * 2, -7, 8, 4 + sin(t * 6) * 1.5, 0, 0, 7); g.fill(); poly([[-6, -10], [-3, -10], [-4.5, -5]], '#fff'); poly([[6, -10], [3, -10], [4.5, -5]], '#fff') } }
  else if (e.k === 'crac') { const o = e.vise > 0 ? 1.18 : 1 + sin(t * 3) * .03; for (let i = 0; i < 6; i++) { const a = i / 6 * TAU + sin(t + i) * .1; g.save(); g.translate(0, -7); g.rotate(a); ell(15, 0, 11, 6, 0, i % 2 ? B : '#5f9a18'); g.restore() } g.scale(o, o); ell(0, -16, 15, 14, 0, B); ell(-2, -18, 11, 10, 0, A); ell(e.fx * 4, -16, 7, 7, 0, V3); ell(e.fx * 4, -16, 4, 4, 0, e.vise > 0 ? '#ff5a3c' : '#4c6b2a') }
  else { const c = e.elan > 0, p = e.vise > 0 ? sin(t * 60) * 2 : 0; g.translate(p, 0); g.scale(e.fx < 0 ? -1 : 1, 1); for (const k of [-10, -3, 5, 11]) trait([[k, -9], [k + sin(e.m * 3 + k) * 6, 0]], 4, V3); g.fillStyle = B; g.beginPath(); g.moveTo(-20, -9); g.quadraticCurveTo(-16, -27, 4, -25); g.lineTo(24, -12); g.quadraticCurveTo(10, -3, -20, -9); g.fill(); for (let i = 0; i < 3; i++) poly([[-13 + i * 8, -20 - i], [-7 + i * 8, -23], [-13 + i * 8 - (c ? 8 : 2), -34]], A); ell(9, -16, 4, 4.4, 0, '#fff'); ell(11, -16, 2, 2.6, 0, e.vise > 0 ? '#ff5a3c' : V3) }
  g.restore(); if (e.pv < e.max) { rr(-15, 6, 30, 5, 2.5, '#0008'); rr(-15, 6, 30 * e.pv / e.max, 5, 2.5, V1) } }

// ---------- Le Verrou (boss) ----------
function verrou(b, t) { const o = b.ouvert, f = b.choc > 0; ombre(0, 4, 66);
  for (const p of b.poings) { ombre(p.x - b.x, p.y - b.y + 2, 26 - p.h * .08); en(p.x - b.x, p.y - b.y - p.h, () => { rr(-24, -40, 48, 40, 13, '#5d5563'); rr(-24, -40, 48, 30, 13, '#8d8391'); for (let i = 0; i < 3; i++) rr(-19 + i * 14, -14, 10, 14, 5, '#6f6675'); rr(-13, -34, 26, 5, 2.5, '#b6acb9') }) }
  g.save(); g.translate(0, sin(t * 2) * 4 - 12); g.strokeStyle = '#77808f'; g.lineWidth = 17; g.beginPath(); g.arc(0, -96, 34, Math.PI, TAU); g.lineTo(34, -78); g.moveTo(-34, -96); g.lineTo(-34, -78); g.stroke(); g.strokeStyle = '#b9c2cf'; g.lineWidth = 6; g.beginPath(); g.arc(-3, -98, 34, Math.PI * 1.05, TAU * .87); g.stroke();
  rr(-58, -86, 116, 86, 22, f ? '#fff' : '#a8762c'); rr(-58, -86, 116, 72, 22, f ? '#fff' : '#d9a441'); rr(-46, -77, 92, 7, 3.5, '#f3cf7a'); for (const [x, y] of [[-46, -22], [46, -22], [-46, -62], [46, -62]]) ell(x, y, 4, 4, 0, '#8a5d20');
  trait([[-52, -40], [-38, -34], [-42, -20]], 3, '#8a5d20'); trait([[44, -70], [36, -58], [47, -50]], 3, '#8a5d20');
  ell(0, -44, 25, 25, 0, '#3a2417'); if (o > .02) { lueur(0, -44, 60 * o, '#ff6a3c', .8); ell(0, -44, 19, 19 * o, 0, '#ff6a3c'); ell(b.vx * 6, -44 + b.vy * 4, 8, 10 * o, 0, '#fff3d0'); ell(b.vx * 8, -44 + b.vy * 5, 3.6, 6 * o, 0, '#2a1410') } else { ell(0, -49, 6, 6, 0, '#0f0a0c'); poly([[-4, -48], [4, -48], [7, -31], [-7, -31]], '#0f0a0c') }
  g.restore() }

// ---------- Machines : p = construction de 0 à 1 ----------
function machine(k, t, on) { const a = on ? t : 0; rr(-27, -9, 54, 13, 6, '#4b4857'); rr(-27, -13, 54, 12, 6, '#77748a'); rr(-20, -16, 40, 6, 3, '#9a97ab');
  const L = on ? '#7ff0d2' : '#5b6470';
  if (k === 'gen') { rr(-17, -46, 34, 32, 8, '#cf5a38'); rr(-17, -46, 34, 22, 8, OR); ell(0, -30, 9, 9, 0, '#17242e'); g.save(); g.translate(0, -30); g.rotate(a * 5); for (let i = 0; i < 3; i++) { g.rotate(TAU / 3); rr(-1.5, -8, 3, 8, 1.5, L) } g.restore(); for (const x of [-10, 10]) { rr(x - 3, -58, 6, 14, 3, '#77748a'); if (on) ell(x + sin(t * 2 + x) * 3, -64 - (t * 20 + x) % 18, 3, 3, 0, 'rgba(255,255,255,.35)') } }
  if (k === 'fil' || k === 'sel') { const c = k === 'fil' ? ['#3f7f94', '#5aa9bf'] : ['#8a7f6c', '#d6c7a5']; rr(-20, -58, 40, 44, 12, c[0]); rr(-20, -58, 31, 44, 12, c[1]); for (let i = 0; i < 4; i++) rr(-14, -51 + i * 9, 28, 4.5, 2, '#17242e'); if (on) for (let i = 0; i < 4; i++) rr(-14 + ((t * 26 + i * 8) % 24), -51 + i * 9, 5, 4.5, 2, L) }
  if (k === 'tur') { trait([[-7, -14], [0, -92], [7, -14]], 5, '#b9b6c6'); trait([[-4, -45], [4, -45]], 3, '#77748a'); g.save(); g.translate(0, -94); g.rotate(a * 2.6); for (let i = 0; i < 3; i++) { g.rotate(TAU / 3); g.fillStyle = CB; g.beginPath(); g.moveTo(-3, 0); g.quadraticCurveTo(-12, -24, 0, -48); g.quadraticCurveTo(6, -20, 3, 0); g.fill() } ell(0, 0, 6, 6, 0, OR); g.restore() }
  if (k === 'for') { trait([[-18, -14], [0, -78], [18, -14]], 5, '#b9b6c6'); trait([[-12, -34], [12, -34]], 4, '#77748a'); trait([[-7, -54], [7, -54]], 4, '#77748a'); const d = on ? sin(t * 7) * 6 : 0; rr(-4, -58 + d, 8, 42, 3, OR); poly([[-6, -18 + d], [6, -18 + d], [0, -6 + d]], '#4b4857') }
  if (k === 'pom') { const d = on ? sin(t * 4) * 8 : 0; rr(-19, -40, 26, 26, 9, '#2c7f96'); rr(-19, -40, 19, 26, 9, '#43a9c0'); trait([[13, -14], [13, -52]], 5, '#b9b6c6'); g.save(); g.translate(13, -54); g.rotate(d * .03); trait([[-26, 0], [14, 0]], 6, OR); rr(-30, -4, 9, 14, 3, '#4b4857'); g.restore() }
  if (k === 'van') { rr(-24, -34, 48, 20, 8, '#43a9c0'); rr(-24, -24, 48, 10, 6, '#2c7f96'); trait([[0, -34], [0, -50]], 6, '#77748a'); g.save(); g.translate(0, -54); g.scale(1, .55); g.rotate(a); g.strokeStyle = OR; g.lineWidth = 6; g.beginPath(); g.arc(0, 0, 18, 0, 7); g.stroke(); for (let i = 0; i < 4; i++) { g.rotate(TAU / 4); rr(-2, 0, 4, 18, 1, OR) } g.restore() }
  if (k === 'ter') { rr(-24, -28, 48, 16, 5, '#7a5540'); ell(0, -28, 22, 7, 0, '#4a3328'); for (let i = -2; i < 3; i++) { const h = on ? 12 + sin(t * 2 + i) * 2 : 3; trait([[i * 8, -29], [i * 8 + sin(t * 1.6 + i) * 2, -29 - h]], 3, '#7fbb58'); if (on) ell(i * 8 + 3, -29 - h, 4, 2.6, -.5, '#9bd36b') } }
  if (k === 'irr') { trait([[0, -14], [0, -44]], 6, '#b9b6c6'); rr(-15, -50, 30, 8, 4, '#43a9c0'); if (on) for (let i = 0; i < 10; i++) { const u = (t * 1.1 + i / 10) % 1, s = i % 2 ? 1 : -1; ell(s * (14 + u * 26), -48 - sin(u * 3.1) * 18 + u * 44, 2.2, 3, 0, '#9fe5f2') } }
  if (k === 'lum') { trait([[0, -14], [0, -74]], 6, '#77748a'); if (on) lueur(0, -84, 54, '#ffe08a', .8); ell(0, -84, 15, 15, 0, '#8a7f6c'); ell(0, -84, 12, 12, 0, on ? '#ffe9a8' : '#5b6470'); for (let i = 0; i < 8; i++) { const w = i / 8 * TAU + a * .5; trait([[cos(w) * 18, -84 + sin(w) * 18], [cos(w) * 24, -84 + sin(w) * 24]], 3, on ? '#ffd45e' : '#5b6470') } }
  if (k === 'sem') { g.fillStyle = 'rgba(190,238,240,.4)'; g.strokeStyle = CB; g.lineWidth = 4; g.beginPath(); g.moveTo(-24, -14); g.lineTo(-24, -38); g.quadraticCurveTo(0, -68, 24, -38); g.lineTo(24, -14); g.closePath(); g.fill(); g.stroke(); for (const x of [-12, 0, 12]) { trait([[x, -15], [x, on ? -32 : -20]], 3, '#5d9441'); if (on) ell(x, -34 + sin(t * 2 + x), 6, 5, 0, x ? '#f7a8b8' : '#ffd45e') } trait([[0, -54], [0, -14]], 2.4, CB) }
  if (k === 'can') { trait([[0, -14], [0, -54]], 11, '#7a5540'); const r = on ? 1 + sin(t * 1.4) * .02 : .45; for (const [x, y, q, c] of [[-17, -58, 19, '#3f7a46'], [17, -58, 19, '#3f7a46'], [0, -66, 25, '#4f8f50'], [-6, -76, 15, '#7fbb58'], [9, -70, 9, '#9bd36b']]) ell(x * r, -14 + (y + 14) * (on ? 1 : .8), q * r, q * r, 0, c) } }

// ---------- Décor ----------
// Les dessins fixes répétés (arbres, buissons, rochers) sont peints une fois, puis recopiés.
const tampons = {};
function tampon(k, w, h, f) { let c = tampons[k]; if (!c) { c = tampons[k] = document.createElement('canvas'); c.width = w * 2; c.height = h * 2; const p = g; g = c.getContext('2d'); g.scale(2, 2); g.translate(w / 2, h - 16); f(); g = p } g.drawImage(c, -w / 2, 16 - h, w, h) }
function arbre(o, e, t) { g.rotate(e > 2 ? sin(t * 1.1 + o.x * .02) * .022 : 0); tampon('a' + (e > 2 ? 3 : Math.min(e, 1)) + o.v, 96, 110, () => arbre1({ x: 0, v: o.v }, e, 0)) }
function arbre1(o, e, t) { const b = sin(t * 1.1 + o.x * .02) * 2; ombre(3, 1, e > 2 ? 27 : 12);
  if (e < 3) { const c = e ? '#7b5648' : '#5d5659'; trait([[0, 0], [2, -24], [-2, -48]], 9, c); trait([[1, -24], [16, -44], [18, -56]], 5, c); trait([[0, -32], [-15, -48], [-22, -50]], 5, c); trait([[-2, -46], [5, -62]], 4, c) }
  else { trait([[0, 0], [1, -26]], 11, '#7a5540'); const v = o.v; for (const [x, y, r, c] of [[-16, -36, 18, 0], [16, -38, 18, 0], [0, -34, 20, 0], [b, -54, 23, 1], [-9 + b, -58, 14, 2], [7 + b, -64, 9, 3]]) ell(x, y, r, r * .9, 0, [['#37704a', '#4c8f52', '#6fb05a', '#92cc68'], ['#8f4f6a', '#c77490', '#e59ab0', '#f7c0cc']][v][c]) } }
function buisson(o, t) { g.rotate(sin(t * 1.5 + o.x) * .03); tampon('b' + o.v, 60, 50, () => buisson1({ x: 0, v: o.v }, 0)) }
function buisson1(o, t) { ombre(0, 0, 15); const b = sin(t * 1.5 + o.x); ell(-8, -8, 10, 9, 0, '#41804c'); ell(8, -8, 10, 9, 0, '#41804c'); ell(b * .5, -13, 12, 10, 0, '#62a653'); if (o.v) for (const [x, y] of [[-7, -10], [5, -15], [9, -7]]) ell(x, y, 2.6, 2.6, 0, '#f7c948') }
function rocher(o, e) { tampon('r' + e, 60, 50, () => rocher1(o, e)) }
function rocher1(o, e) { const P = PAL[e]; ombre(3, 1, 19); poly([[-18, 0], [-15, -15], [-3, -23], [11, -19], [18, -6], [15, 2]], P.face); poly([[-15, -15], [-3, -23], [11, -19], [5, -9], [-9, -7]], P.bord); if (e > 2) ell(-3, -19, 8, 4, 0, '#6fb05a') }
function cristal(o, t) { ombre(0, 1, 17); const c = o.choc > 0; lueur(0, -14, 32, '#6fe3e8', .35 + sin(t * 3 + o.x) * .12); for (const [x, h, w, a] of [[-9, 22, 6, -.3], [9, 26, 6, .3], [0, 38, 8, 0]]) { g.save(); g.translate(x, 0); g.rotate(a); poly([[-w, 0], [-w, -h * .65], [0, -h], [0, 0]], c ? '#fff' : '#a9f4f2'); poly([[0, 0], [0, -h], [w, -h * .65], [w, 0]], c ? '#fff' : '#3fb3c4'); g.restore() } }
function eclat(t) { const s = Math.abs(cos(t * 3)); ombre(0, 0, 7); g.translate(0, -10 + sin(t * 4) * 3); lueur(0, 0, 18, '#6fe3e8', .7); poly([[0, -9], [6 * s + 1, 0], [0, 9], [-6 * s - 1, 0]], '#d6fffb') }
function borneAir(t, on, e) { ombre(0, 0, 16); if (e < 1 || on === 2) { g.strokeStyle = `rgba(160,240,235,${.34 + sin(t * 2) * .08})`; g.lineWidth = 2.5; g.setLineDash([10, 9]); g.lineDashOffset = -t * 10; g.beginPath(); g.ellipse(0, 0, 118, 76, 0, 0, 7); g.stroke(); g.setLineDash([]) } rr(-11, -8, 22, 10, 4, '#4b4857'); trait([[0, -6], [0, -36]], 7, '#b9b6c6'); lueur(0, -42, 30, on ? '#7ff0d2' : '#8a93a3', .7); ell(0, -42, 10, 10, 0, '#17242e'); ell(0, -42, 7, 7, 0, on ? '#7ff0d2' : '#8a93a3'); trait([[-3, -45], [-1, -47]], 2.4, '#fff') }
function journal(t, lu) { ombre(0, 0, 15); rr(-13, -26, 26, 24, 4, '#3b4157'); rr(-10, -23, 20, 14, 2, lu ? '#2f5f68' : '#7ff0d2'); if (!lu) lueur(0, -16, 30, '#7ff0d2', .4 + sin(t * 4) * .2); for (let i = 0; i < 3; i++) rr(-7, -20 + i * 4, 14 - i * 4, 1.8, 1, '#17242e'); trait([[8, -26], [12, -38]], 2, '#7b8296') }
function epave(t) { ombre(0, 6, 98); poly([[-120, 6], [-40, -14], [90, 10], [20, 22]], 'rgba(30,20,28,.35)'); g.save(); g.rotate(-.13); poly([[-60, -10], [-104, -58], [-78, -60], [-26, -30]], '#c94b2c'); rr(-86, -56, 158, 56, 27, CO); rr(-86, -56, 158, 40, 24, CB); poly([[60, -54], [112, -26], [66, -3]], OR); rr(-90, -46, 16, 34, 5, '#4b4857'); rr(-46, -20, 76, 6, 2, OR); ell(30, -36, 15, 13, 0, '#17242e'); ell(27, -39, 8, 6, 0, '#5aa9bf'); ell(-6, -37, 8, 8, 0, '#17242e'); ell(-32, -37, 8, 8, 0, '#17242e'); trait([[-60, -50], [-50, -34], [-62, -22], [-52, -8]], 3, '#4b4857'); poly([[-30, -4], [16, -4], [-6, 26]], '#c94b2c'); g.restore();
  for (let i = 0; i < 5; i++) { const u = (t * .22 + i / 5) % 1; ell(-88 - u * 40 + sin(t + i * 2) * 6, -34 - u * 96, 8 + u * 20, 8 + u * 17, 0, `rgba(70,62,70,${.42 * (1 - u)})`) } }
function dome(o) { ombre(4, 4, 58); g.fillStyle = CO; g.beginPath(); g.ellipse(0, 0, 54, 14, 0, 0, Math.PI); g.arc(0, 0, 54, Math.PI, 0); g.fill(); g.fillStyle = CB; g.beginPath(); g.ellipse(-8, -2, 42, 46, 0, Math.PI, TAU); g.fill(); rr(-15, -32, 30, 40, 12, '#3b4157'); trait([[-40, -36], [-14, -51]], 4, OR); trait([[20, -50], [30, -34], [24, -20], [38, -8]], 3, '#8d8584'); if (o.v) { trait([[44, -32], [52, -86]], 4, '#7b8296'); poly([[52, -86], [84, -80 + sin(tps * 3) * 3], [56, -66]], OR) } }
/** Le Cœur : le grand cristal du Registre. n = machines inscrites. */
function coeur(t, n, ouvert) { ombre(0, 8, 70); rr(-62, -12, 124, 24, 11, '#4b4857'); rr(-62, -20, 124, 22, 11, '#77748a'); for (let i = 0; i < 12; i++) ell(-50 + i * 9.1, -9, 3, 3, 0, i < n ? '#7ff0d2' : '#3b3a48'); const y = sin(t * 1.5) * 5 - 34, c = ouvert ? ['#c9fff1', '#5fd9bd', '#2f9d8c'] : ['#b9b3bd', '#8b8492', '#645d6b']; lueur(0, y - 48, 130, ouvert ? '#7ff0d2' : '#8a93a3', .5); poly([[0, y - 108], [-32, y - 62], [0, y - 46]], c[0]); poly([[0, y - 108], [32, y - 62], [0, y - 46]], c[1]); poly([[-32, y - 62], [0, y - 46], [0, y]], c[1]); poly([[32, y - 62], [0, y - 46], [0, y]], c[2]);
  g.strokeStyle = ouvert ? '#c9fff1aa' : '#8b849288'; g.lineWidth = 3; for (const k of [0, 1]) { g.beginPath(); g.ellipse(0, y - 52, 56, 17, (k ? .35 : -.35) + sin(t * .7) * .1, 0, 7); g.stroke() } }

// ---------- La planète vue de l'espace (titre, prologue, fin) : v = part de vie, de 0 à 1 ----------
const CRAT = Array.from({ length: 26 }, (_, i) => [alea(i, 1) * 2 - 1, alea(i, 2) * 2 - 1, .03 + alea(i, 3) * .1]), ASTRES = Array.from({ length: 150 }, (_, i) => [alea(i, 11), alea(i, 12), alea(i, 13)]);
function espace(W, H, t) { const d = g.createLinearGradient(0, 0, W * .3, H); d.addColorStop(0, '#0c1a1f'); d.addColorStop(1, '#2a2a30'); g.fillStyle = d; g.fillRect(0, 0, W, H); for (const [x, y, s] of ASTRES) { g.globalAlpha = .35 + .5 * Math.abs(sin(t * (.4 + s) + s * 40)); ell(((x + t * .002) % 1) * W, y * H, .8 + s * 1.6, .8 + s * 1.6, 0, '#f6ead2') } g.globalAlpha = 1 }
function planete(x, y, r, t, v) { g.save(); lueur(x, y, r * 1.32, v > .3 ? '#8fdccf' : '#b9aca0', .4); g.beginPath(); g.arc(x, y, r, 0, 7); g.clip(); g.fillStyle = v > .05 ? `rgb(${mix(150, 58, v)},${mix(140, 160, v)},${mix(132, 182, v)})` : '#968c84'; g.fillRect(x - r, y - r, 2 * r, 2 * r); const der = t * .025;
  for (const [cx, cy, q] of CRAT) { let u = ((cx + der + 1.3) % 2.6 + 2.6) % 2.6 - 1.3; const X = x + sin(u * 1.2) * r, Y = y + cy * r * .95, s = q * r * (1 + v * 1.6), e = Math.max(.15, cos(u * 1.2)); ell(X, Y, s * e, s * .8, 0, v > .05 ? `rgba(${mix(116, 118, v)},${mix(107, 178, v)},${mix(102, 88, v)},1)` : '#7a716c'); if (v < .5) { g.globalAlpha = 1 - v * 2; ell(X + s * .15, Y + s * .15, s * .72 * e, s * .55, 0, '#867c76'); g.globalAlpha = 1 } }
  if (v > .3) for (let i = 0; i < 9; i++) { const u = ((alea(i, 30) * 2.6 + t * .06) % 2.6) - 1.3; g.globalAlpha = (v - .3) * .9; ell(x + sin(u * 1.2) * r, y + (alea(i, 31) * 2 - 1) * r * .8, r * .26 * Math.max(.2, cos(u)), r * .035, 0, '#fff'); g.globalAlpha = 1 }
  for (const [a, b, q, o] of [[.22, .16, 1.08, .28], [.36, .27, 1.1, .3], [.52, .4, 1.13, .34]]) { g.beginPath(); g.rect(x - 2 * r, y - 2 * r, 4 * r, 4 * r); g.arc(x - r * a, y - r * b, r * q, 0, 7); g.fillStyle = `rgba(16,14,24,${o})`; g.fill('evenodd') } g.restore() }
function vaisseau(x, y, a, s, t) { g.save(); g.translate(x, y); g.rotate(a); g.scale(s, s); for (let i = 0; i < 12; i++) ell(-60 - i * 24, sin(t * 9 + i) * (3 + i * 1.6), 13 - i * .5, 11 - i * .4, 0, i < 3 ? (i ? '#ff8a3c' : '#ffe08a') : `rgba(120,110,116,${.5 - i * .035})`); poly([[-34, -18], [-64, -46], [-44, -46], [0, -18]], '#c94b2c'); poly([[-34, 18], [-64, 46], [-44, 46], [0, 18]], '#c94b2c'); rr(-56, -22, 104, 44, 21, CO); rr(-56, -22, 104, 31, 19, CB); poly([[40, -20], [76, 0], [40, 20]], OR); ell(24, -4, 11, 9, 0, '#17242e'); ell(22, -6, 6, 4, 0, '#5aa9bf'); g.restore() }
