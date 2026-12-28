// Le bureau en première personne : la pièce, la fenêtre, le téléphone, et l'écran où se pose le poste.
import * as T from 'three'
import { RoundedBoxGeometry } from 'three/addons/geometries/RoundedBoxGeometry.js'
import { reglages, dis } from './util.js'
import { tonnerre } from './son.js'

const FOV = 46, HM = 0.40 // hauteur utile du moniteur, en mètres
const EC = new T.Vector3(0, 1.17, 0) // centre de l'écran
let rendu, scene, cam, moniteur, poste, largeur, rect = { x: 0, y: 0, w: 1, h: 1 }
let pose = 0, but = 0, vise = null, cibleRegard = new T.Vector3(), souris = { x: 0, y: 0 }, titre = true
let meteoN = 1, meteoVue = 1, heureVue = 8, nuit = 0, telephone, lampeTel, sonne = false, ciel, gouttes, pluieDehors, riviere, soleil, ambiance, lampe, plafond, supervision, visiteur = {}, visite = null, eclair = 0
const mat = (c, o = {}) => new T.MeshStandardMaterial({ color: c, roughness: 0.8, ...o })
const boite = (l, h, p, m, r = 0.006) => { const x = new T.Mesh(new RoundedBoxGeometry(l, h, p, 3, Math.min(r, l / 2.1, h / 2.1, p / 2.1)), m); x.castShadow = x.receiveShadow = true; return x }
const cyl = (a, b, h, m, n = 28) => { const x = new T.Mesh(new T.CylinderGeometry(a, b, h, n), m); x.castShadow = x.receiveShadow = true; return x }
const mets = (o, x, y, z, ry = 0, parent = scene) => { o.position.set(x, y, z); o.rotation.y = ry; parent.add(o); return o }
function toile(l, h, dessin) { const c = document.createElement('canvas'); c.width = l; c.height = h; const x = c.getContext('2d'); dessin(x, l, h); const t = new T.CanvasTexture(c); t.colorSpace = T.SRGBColorSpace; t.anisotropy = 8; t.userData = { x, c, redessine: f => { f(x, l, h); t.needsUpdate = true } }; return t }
const alea = (g => () => (g = (g * 16807) % 2147483647) / 2147483647)(4242)

function bois(x, l, h) {
  x.fillStyle = '#b98a5c'; x.fillRect(0, 0, l, h)
  for (let i = 0; i < 260; i++) { const y = alea() * h, a = 2 + alea() * 9; x.strokeStyle = `rgba(${alea() > 0.5 ? '96,60,30' : '214,170,122'},${0.05 + alea() * 0.13})`; x.lineWidth = 0.6 + alea() * 2; x.beginPath(); for (let u = 0; u <= l; u += 32) x.lineTo(u, y + Math.sin(u * 0.006 + i) * a); x.stroke() }
}
function papier(x, l, h, lignes, fond = '#ffe07a', police = 30) {
  x.fillStyle = fond; x.fillRect(0, 0, l, h); x.fillStyle = '#2b3942'; x.font = `600 ${police}px "Segoe Print","Ink Free",cursive`; x.textAlign = 'center'; x.textBaseline = 'middle'
  lignes.forEach((t, i) => x.fillText(t, l / 2, h / 2 + (i - (lignes.length - 1) / 2) * police * 1.35))
}

function ville() {
  // Dehors : un ciel, une rivière, des immeubles et l'hôpital en face.
  ciel = new T.Mesh(new T.PlaneGeometry(60, 30), new T.ShaderMaterial({ depthWrite: false, uniforms: { haut: { value: new T.Color() }, bas: { value: new T.Color() }, nuage: { value: 0 }, t: { value: 0 }, eclair: { value: 0 } },
    vertexShader: 'varying vec2 u; void main(){ u=uv; gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.); }',
    fragmentShader: `varying vec2 u; uniform vec3 haut,bas; uniform float nuage,t,eclair;
      float g(vec2 p){ return fract(sin(dot(p,vec2(127.1,311.7)))*43758.5453); }
      float b(vec2 p){ vec2 i=floor(p),f=fract(p); f=f*f*(3.-2.*f); return mix(mix(g(i),g(i+vec2(1,0)),f.x),mix(g(i+vec2(0,1)),g(i+vec2(1,1)),f.x),f.y); }
      void main(){ vec3 c=mix(bas,haut,smoothstep(.25,.95,u.y)); vec2 p=vec2(u.x*9.+t*.02,u.y*7.); float n=b(p)*.5+b(p*2.1+t*.01)*.3+b(p*4.3)*.2;
      c=mix(c,mix(vec3(.93,.95,.96),vec3(.25,.28,.32),nuage),smoothstep(.72-nuage*.5,.95-nuage*.25,n)*(.55+nuage*.4)); gl_FragColor=vec4(c+eclair*vec3(.6,.65,.8),1.);
      #include <colorspace_fragment>
      }` }))
  mets(ciel, -6, 6, -26)
  const g = new T.Group(); mets(g, 0, 0, 0)
  const tons = [0xc9b9a4, 0xb7a793, 0xa8b0b2, 0xd3c6b4, 0x9aa7ab]
  for (let i = 0; i < 46; i++) {
    const l = 0.9 + alea() * 1.6, h = 1.2 + alea() * 3.4, m = mat(tons[i % 5], { roughness: 1 }), b = new T.Mesh(new T.BoxGeometry(l, h, 1.2), m)
    b.position.set(-22 + i * 0.75 + alea(), h / 2 - 3.4, -15 - alea() * 7); g.add(b)
    const f = new T.InstancedMesh(new T.PlaneGeometry(0.12, 0.2), fenetres, 40); let k = 0; const mm = new T.Matrix4()
    for (let a = 0; a < 5; a++) for (let c = 0; c < 8 && k < 40; c++) if (alea() > 0.35) { mm.setPosition(b.position.x - l / 2 + 0.18 + a * (l - 0.3) / 5, b.position.y - h / 2 + 0.4 + c * 0.4, b.position.z + 0.61); if (0.4 + c * 0.4 < h - 0.15) f.setMatrixAt(k++, mm) }
    f.count = k; g.add(f)
  }
  const ho = new T.Group(); mets(ho, -5.2, -3.4, -12.5, 0.12, g)
  const bl = mat(0xf1efe9), hb = (l, h, p, x, y, z) => { const b = new T.Mesh(new T.BoxGeometry(l, h, p), bl); b.position.set(x, y, z); ho.add(b) }
  hb(5.2, 3.2, 1.4, 0, 1.6, 0); hb(1.8, 4.7, 1.5, -1.4, 2.35, 0)
  for (let e = 0; e < 5; e++) for (let i = 0; i < 9; i++) { const f = new T.Mesh(new T.PlaneGeometry(0.36, 0.3), fenetres); f.position.set(-2.3 + i * 0.57, 0.5 + e * 0.6, 0.76); ho.add(f) }
  const croix = toile(128, 128, x => { x.fillStyle = '#d8232a'; x.fillRect(0, 0, 128, 128); x.fillStyle = '#fff'; x.fillRect(26, 18, 22, 92); x.fillRect(80, 18, 22, 92); x.fillRect(26, 53, 76, 22) })
  const enseigne = new T.Mesh(new T.PlaneGeometry(0.75, 0.75), new T.MeshBasicMaterial({ map: croix })); enseigne.position.set(-1.4, 4.1, 0.77); ho.add(enseigne)
  riviere = new T.Mesh(new T.PlaneGeometry(50, 9), mat(0x6f8791, { roughness: 0.25, metalness: 0.2 })); riviere.rotation.x = -Math.PI / 2; mets(riviere, -6, -3.32, -8.5).rotation.x = -Math.PI / 2
  const quai = new T.Mesh(new T.BoxGeometry(50, 0.5, 0.5), mat(0x9c958a)); mets(quai, -6, -3.05, -11.6)
  const n = 700, p = new Float32Array(n * 6); for (let i = 0; i < n; i++) { const x = -9 + alea() * 14, y = -3 + alea() * 9, z = -2.2 - alea() * 6; p.set([x, y, z, x + 0.02, y + 0.26, z], i * 6) }
  pluieDehors = new T.LineSegments(new T.BufferGeometry().setAttribute('position', new T.BufferAttribute(p, 3)), new T.LineBasicMaterial({ color: 0xdfe9ee, transparent: true, opacity: 0.4 })); scene.add(pluieDehors)
}
const fenetres = new T.MeshStandardMaterial({ color: 0x6d8794, roughness: 0.3, emissive: 0xffc874, emissiveIntensity: 0 })

function fenetre() {
  const mur = mat(0xe9e2d6, { roughness: 1 }), cadre = mat(0xf7f5f0), X0 = -1.95, X1 = 0.55, Y0 = 0.98, Y1 = 2.25, Z = -0.95
  const pan = (x0, x1, y0, y1) => { const m = new T.Mesh(new T.BoxGeometry(x1 - x0, y1 - y0, 0.16), mur); m.position.set((x0 + x1) / 2, (y0 + y1) / 2, Z); m.receiveShadow = true; scene.add(m) }
  pan(-3.4, X0, 0, 3); pan(X1, 3.4, 0, 3); pan(X0, X1, 0, Y0); pan(X0, X1, Y1, 3)
  for (const x of [X0, (X0 + X1) / 2, X1]) mets(boite(0.05, Y1 - Y0 + 0.05, 0.07, cadre), x, (Y0 + Y1) / 2, Z + 0.03)
  for (const y of [Y0, Y1]) mets(boite(X1 - X0 + 0.05, 0.05, 0.07, cadre), (X0 + X1) / 2, y, Z + 0.03)
  mets(boite(X1 - X0 + 0.2, 0.03, 0.2, cadre), (X0 + X1) / 2, Y0 - 0.02, Z + 0.14)
  gouttes = toile(1024, 512, (x, l, h) => x.clearRect(0, 0, l, h))
  const v = new T.Mesh(new T.PlaneGeometry(X1 - X0, Y1 - Y0), new T.MeshBasicMaterial({ map: gouttes, transparent: true, opacity: 0.8 })); mets(v, (X0 + X1) / 2, (Y0 + Y1) / 2, Z + 0.02)
  for (const s of [-1, 1]) { const c = new T.Mesh(new T.BoxGeometry(0.12, 3, 7), mur); mets(c, s * 3.4, 1.5, 2) }
  const sol = new T.Mesh(new T.PlaneGeometry(8, 8), mat(0x7e878a, { roughness: 1 })); sol.rotation.x = -Math.PI / 2; sol.receiveShadow = true; sol.position.set(0, 0, 2.5); scene.add(sol)
  const plafondM = new T.Mesh(new T.PlaneGeometry(8, 8), mat(0xf3f0ea)); plafondM.rotation.x = Math.PI / 2; plafondM.position.set(0, 2.9, 2.5); scene.add(plafondM)
  // Radiateur, tableau de liège, note d'Octave.
  for (let i = 0; i < 14; i++) mets(boite(0.05, 0.5, 0.06, cadre, 0.02), -1.6 + i * 0.075, 0.45, Z + 0.14)
  const liege = toile(1024, 768, (x, l, h) => {
    x.fillStyle = '#c59a66'; x.fillRect(0, 0, l, h); for (let i = 0; i < 9000; i++) { x.fillStyle = alea() > 0.5 ? '#ad8250' : '#d6ae7c'; x.fillRect(alea() * l, alea() * h, 3, 3) }
    const f = (a, b, w, hh, r, d) => { x.save(); x.translate(a, b); x.rotate(r); x.shadowColor = '#0005'; x.shadowBlur = 12; x.shadowOffsetY = 5; x.fillStyle = '#fdfcf7'; x.fillRect(0, 0, w, hh); x.shadowColor = 'transparent'; d(w, hh); x.restore() }
    f(60, 60, 380, 300, -0.04, (w, hh) => { x.fillStyle = '#33454f'; x.fillRect(18, 18, w - 36, 200); x.fillStyle = '#7fa3ad'; x.fillRect(18, 150, w - 36, 68); for (let i = 0; i < 4; i++) { x.fillStyle = '#141d22'; x.fillRect(50 + i * 72, 40, 52, 128); x.fillStyle = '#6fd08c'; for (let k = 0; k < 6; k++) x.fillRect(58 + i * 72, 50 + k * 18, 6, 4) } x.fillStyle = '#e8b23a'; x.fillRect(296, 140, 46, 46); x.fillStyle = '#222'; x.font = '600 27px "Segoe Print",cursive'; x.fillText('basement, March', 90, 265) })
    f(520, 50, 430, 250, 0.03, () => { x.fillStyle = '#b3261e'; x.font = '700 34px "Segoe UI"'; x.fillText('ON CALL', 30, 55); x.fillStyle = '#2b3942'; x.font = '26px "Segoe UI"'; ['Mon  S. Drouard', 'Tue  I. Vasseur', 'Wed  O. Anselme', 'Thu  S. Drouard'].forEach((t, i) => x.fillText(t, 30, 100 + i * 38)); x.strokeStyle = '#b3261e'; x.lineWidth = 4; x.beginPath(); x.moveTo(26, 168); x.lineTo(260, 168); x.stroke() })
    f(120, 440, 300, 240, 0.05, () => { x.fillStyle = '#2b3942'; x.font = '600 31px "Segoe Print",cursive'; ['If it is not', 'in the code,', 'it is not real.', '            oa'].forEach((t, i) => x.fillText(t, 26, 56 + i * 48)) })
    f(540, 390, 360, 300, -0.03, (w, hh) => { x.strokeStyle = '#1f5f8b'; x.lineWidth = 5; x.beginPath(); [[30, 230], [90, 215], [150, 190], [210, 150], [270, 95], [330, 40]].forEach(p => x.lineTo(...p)); x.stroke(); x.fillStyle = '#2b3942'; x.font = '24px "Segoe UI"'; x.fillText('river level (cm)', 40, 275) })
  })
  const t = new T.Mesh(new T.PlaneGeometry(1.0, 0.75), mat(0xffffff, { map: liege, roughness: 1 })); mets(t, 1.35, 1.72, Z + 0.09)
  mets(boite(1.05, 0.03, 0.03, mat(0x8a6238)), 1.35, 2.1, Z + 0.1); mets(boite(1.05, 0.03, 0.03, mat(0x8a6238)), 1.35, 1.34, Z + 0.1)
}

function personne(peau, cheveux, haut, style) {
  const g = new T.Group(), mp = mat(peau, { roughness: 0.65 }), mc = mat(cheveux, { roughness: 0.95 }), mh = mat(haut, { roughness: 0.95 })
  const cap = (r, l, m, x, y, z, rx = 0, rz = 0) => { const c = new T.Mesh(new T.CapsuleGeometry(r, l, 8, 20), m); c.position.set(x, y, z); c.rotation.set(rx, 0, rz); c.castShadow = true; g.add(c); return c }
  const tronc = cap(0.165, 0.3, mh, 0, 1.12, 0); tronc.scale.set(1.12, 1, 0.72)
  cap(0.05, 0.4, mh, -0.225, 1.12, 0.02, 0.1, -0.12); cap(0.05, 0.4, mh, 0.225, 1.12, 0.02, 0.1, 0.12); cap(0.042, 0.02, mp, -0.255, 0.85, 0.05); cap(0.042, 0.02, mp, 0.255, 0.85, 0.05)
  cap(0.075, 0.6, mat(0x33414b), -0.09, 0.45, 0); cap(0.075, 0.6, mat(0x33414b), 0.09, 0.45, 0); cap(0.045, 0.06, mp, 0, 1.43, 0)
  const tete = new T.Group(); tete.position.set(0, 1.57, 0.01); g.add(tete)
  const cr = new T.Mesh(new T.SphereGeometry(0.105, 32, 24), mp); cr.scale.set(0.92, 1.12, 0.98); cr.castShadow = true; tete.add(cr)
  const ch = new T.Mesh(new T.SphereGeometry(0.113, 32, 20, 0, 6.3, 0, style === 'long' ? 1.75 : 1.4), mc); ch.position.set(0, 0.018, -0.014); ch.rotation.x = -0.32; ch.scale.set(0.98, 1.1, 1.02); tete.add(ch)
  if (style === 'long') { const d = new T.Mesh(new T.CapsuleGeometry(0.095, 0.1, 8, 18), mc); d.position.set(0, -0.05, -0.05); d.scale.z = 0.6; tete.add(d) }
  if (style === 'boucle') for (let i = 0; i < 16; i++) { const b = new T.Mesh(new T.SphereGeometry(0.036, 12, 10), mc), a = i / 16 * 6.28; b.position.set(Math.cos(a) * 0.085, 0.085 + Math.sin(i * 3) * 0.022, Math.sin(a) * 0.08 - 0.015); tete.add(b) }
  const oeil = mat(0x1c252b, { roughness: 0.2 }), yeux = []
  for (const s of [-1, 1]) { const o = new T.Mesh(new T.SphereGeometry(0.0105, 12, 10), oeil); o.position.set(s * 0.036, 0.012, 0.099); tete.add(o); yeux.push(o); const q = new T.Mesh(new T.CapsuleGeometry(0.0035, 0.024, 4, 8), mc); q.position.set(s * 0.037, 0.043, 0.098); q.rotation.z = Math.PI / 2 + s * 0.12; tete.add(q); const or = new T.Mesh(new T.SphereGeometry(0.02, 12, 10), mp); or.position.set(s * 0.096, 0, 0); tete.add(or) }
  const nez = new T.Mesh(new T.SphereGeometry(0.0135, 12, 10), mp); nez.position.set(0, -0.012, 0.107); tete.add(nez)
  const bouche = new T.Mesh(new T.TorusGeometry(0.021, 0.0033, 8, 16, Math.PI), mat(0x8c3f38)); bouche.position.set(0, -0.042, 0.093); bouche.rotation.z = Math.PI; tete.add(bouche)
  g.userData = { tete, bouche, yeux }; g.visible = false; scene.add(g); return g
}

function bureau() {
  const mb = mat(0xffffff, { map: toile(1024, 512, bois), roughness: 0.55 }), noir = mat(0x23292d, { roughness: 0.5 }), gris = mat(0xb9c0c2, { roughness: 0.4, metalness: 0.3 })
  mets(boite(2.5, 0.045, 1.0, mb, 0.012), 0, 0.72, 0.2); for (const x of [-1.15, 1.15]) mets(boite(0.05, 0.7, 0.85, gris), x, 0.35, 0.2)
  // Moniteur : la façade s'adapte aux proportions de la fenêtre.
  moniteur = new T.Group(); mets(moniteur, EC.x, EC.y, EC.z)
  mets(cyl(0.13, 0.14, 0.012, gris), 0, 0.75, -0.08); mets(boite(0.05, 0.3, 0.025, gris), 0, 0.88, -0.09)
  // Second écran : la supervision.
  const s2 = new T.Group(); mets(s2, 0.76, 1.09, 0.13, -0.62); s2.add(boite(0.36, 0.5, 0.025, noir))
  supervision = toile(512, 720, x => { x.fillStyle = '#f3f7f5'; x.fillRect(0, 0, 512, 720) })
  const e2 = new T.Mesh(new T.PlaneGeometry(0.335, 0.471), new T.MeshBasicMaterial({ map: supervision, toneMapped: false })); e2.position.z = 0.0135; s2.add(e2)
  mets(cyl(0.09, 0.1, 0.01, noir), 0.75, 0.748, 0.1); mets(cyl(0.012, 0.012, 0.14, noir), 0.75, 0.81, 0.1)
  // Clavier et souris.
  const cl = new T.Group(); mets(cl, -0.02, 0.752, 0.4); cl.add(boite(0.44, 0.014, 0.14, mat(0x3a444a)))
  const tg = new RoundedBoxGeometry(0.0235, 0.008, 0.022, 2, 0.003), im = new T.InstancedMesh(tg, mat(0xe8ecea), 85), m4 = new T.Matrix4(); let k = 0
  for (let r = 0; r < 5; r++) for (let c = 0; c < 16; c++) { m4.setPosition(-0.2 + c * 0.0267, 0.01, -0.052 + r * 0.026); im.setMatrixAt(k++, m4) } im.count = k; cl.add(im)
  mets(boite(0.24, 0.003, 0.2, mat(0x3e5a66), 0.001), 0.38, 0.745, 0.41); const so = new T.Mesh(new T.CapsuleGeometry(0.03, 0.04, 8, 18), mat(0xe8ecea)); so.rotation.x = Math.PI / 2; so.scale.set(1, 1, 0.55); so.castShadow = true; so.position.set(0.38, 0.758, 0.41); scene.add(so)
  // Téléphone.
  telephone = new T.Group(); mets(telephone, -0.72, 0.745, 0.33, 0.42)
  const so2 = boite(0.2, 0.035, 0.2, noir, 0.012); so2.position.y = 0.022; so2.rotation.x = 0.16; telephone.add(so2)
  const comb = new T.Group(); comb.position.set(-0.062, 0.058, 0); telephone.add(comb); comb.add(boite(0.045, 0.02, 0.2, noir, 0.01)); for (const z of [-0.08, 0.08]) { const b = boite(0.05, 0.03, 0.05, noir, 0.012); b.position.set(0, -0.008, z); comb.add(b) } telephone.userData.comb = comb
  const et = toile(256, 128, (x, l, h) => { x.fillStyle = '#cfe3d6'; x.fillRect(0, 0, l, h) }), ecT = new T.Mesh(new T.PlaneGeometry(0.095, 0.048), new T.MeshBasicMaterial({ map: et })); ecT.rotation.x = -Math.PI / 2 + 0.16; ecT.position.set(0.034, 0.052, -0.055); telephone.add(ecT); telephone.userData.et = et
  for (let i = 0; i < 12; i++) { const b = boite(0.02, 0.006, 0.014, gris, 0.002); b.position.set(0.008 + (i % 3) * 0.027, 0.043 - Math.floor(i / 3) * 0.0035, -0.012 + Math.floor(i / 3) * 0.021); b.rotation.x = 0.16; telephone.add(b) }
  lampeTel = new T.Mesh(new T.SphereGeometry(0.008, 12, 10), new T.MeshStandardMaterial({ color: 0x6b2a18, emissive: 0xff6a1a, emissiveIntensity: 0 })); lampeTel.position.set(0.082, 0.056, -0.075); telephone.add(lampeTel)
  // Tasse, carnet, post-its, plante, lampe.
  const ta = new T.Group(); mets(ta, 0.6, 0.745, 0.42); const c1 = cyl(0.04, 0.034, 0.09, mat(0xd2601a, { roughness: 0.35 })); c1.position.y = 0.045; ta.add(c1); const caf = cyl(0.036, 0.036, 0.002, mat(0x3a2114, { roughness: 0.15 })); caf.position.y = 0.0895; ta.add(caf); const an = new T.Mesh(new T.TorusGeometry(0.025, 0.006, 10, 24), c1.material); an.position.set(0.045, 0.046, 0); ta.add(an)
  mets(boite(0.17, 0.014, 0.23, mat(0x2f5d73)), -0.44, 0.75, 0.48, 0.16); mets(boite(0.155, 0.003, 0.215, mat(0xfbf8ef), 0.001), -0.44, 0.7585, 0.48, 0.16); const st = cyl(0.004, 0.004, 0.15, mat(0xd2601a)); mets(st, -0.4, 0.765, 0.47); st.rotation.set(Math.PI / 2, 0, 0.5)
  const pi = (l, x, y, z, ry, rx, fond) => { const m = new T.Mesh(new T.PlaneGeometry(0.075, 0.075), mat(0xffffff, { map: toile(256, 256, (c, w, hh) => papier(c, w, hh, l, fond)), side: T.DoubleSide })); mets(m, x, y, z, ry); m.rotation.x = rx; m.castShadow = true; return m }
  pi(['chair:', 'left', 'screw?'], -0.6, 0.746, 0.56, 0, -Math.PI / 2, '#ffd98a'); const p2 = pi(['read the plan', 'BEFORE', 'typing yes'], 0.76, 1.4, 0.14, -0.62, 0.05, '#ffe98f'); p2.position.set(0.73, 1.377, 0.16)
  const pl = new T.Group(); mets(pl, 1.55, 0, -0.35); const pot = cyl(0.17, 0.13, 0.34, mat(0xb55f3a)); pot.position.y = 0.17; pl.add(pot)
  const feu = new T.Shape(); feu.moveTo(0, 0); feu.bezierCurveTo(0.09, 0.14, 0.08, 0.34, 0, 0.5); feu.bezierCurveTo(-0.08, 0.34, -0.09, 0.14, 0, 0); const gf = new T.ShapeGeometry(feu, 10), vert = mat(0x3f7d4b, { side: T.DoubleSide }), vert2 = mat(0x5b9a58, { side: T.DoubleSide })
  for (let i = 0; i < 26; i++) { const f = new T.Mesh(gf, i % 2 ? vert : vert2), a = i * 2.4; f.position.set(Math.cos(a) * 0.05, 0.36 + (i / 26) * 0.5, Math.sin(a) * 0.05); f.rotation.set(0.35 + (1 - i / 26) * 0.75, a, 0, 'YXZ'); f.scale.setScalar(0.75 + alea() * 0.5); f.castShadow = true; pl.add(f) }
  const la = new T.Group(); mets(la, -1.02, 0.745, -0.02); const ml = mat(0xe07a1f, { roughness: 0.4, side: T.DoubleSide }); const pied = cyl(0.075, 0.08, 0.015, ml); la.add(pied); const br = cyl(0.007, 0.007, 0.42, gris); br.position.set(0.05, 0.21, 0); br.rotation.z = -0.24; la.add(br)
  const ab = new T.Mesh(new T.ConeGeometry(0.085, 0.12, 32, 1, true), ml); ab.position.set(0.13, 0.42, 0.02); ab.rotation.z = 0.5; ab.castShadow = true; la.add(ab)
  lampe = new T.PointLight(0xffc27a, 0, 2.6, 1.7); lampe.position.set(-0.86, 1.09, 0.08); scene.add(lampe)
  visiteur.theo = personne(0xe2b48f, 0x4a2f1d, 0x3f7f9b, 'boucle'); visiteur.solene = personne(0xd9a27c, 0x2a2220, 0x8c3f52, 'long')
}

function cadreMoniteur() {
  moniteur.clear(); const l = largeur, noir = mat(0x23292d, { roughness: 0.45 }), b = 0.014
  const d = boite(l + b * 2, HM + b * 2 + 0.012, 0.022, noir, 0.01); d.position.set(0, -0.006, -0.0125); moniteur.add(d)
  const e = new T.Mesh(new T.PlaneGeometry(l, HM), new T.MeshBasicMaterial({ color: 0x131a20 })); e.position.z = 0; moniteur.add(e)
}

export function mesure() {
  const vw = innerWidth, vh = innerHeight; if (!rendu || !vw || !vh) return
  const mx = reglages.marge ? Math.max(18, vw * 0.028) : 0, haut = reglages.marge ? Math.max(10, vh * 0.02) : 0, bas = Math.max(46, reglages.marge ? vh * 0.075 : 46)
  rect = { x: Math.round(mx), y: Math.round(haut), w: Math.round(vw - 2 * mx), h: Math.round(vh - haut - bas) }
  largeur = HM * rect.w / rect.h; cadreMoniteur()
  poste.style.width = rect.w + 'px'; poste.style.height = rect.h + 'px'
  rendu.setPixelRatio(Math.min(devicePixelRatio, 1.5)); rendu.setSize(vw, vh, false); cam.aspect = vw / vh; cam.updateProjectionMatrix(); dernierTr = ''
}
let dernierTr = ''
const penche = new T.Vector3(), assis = new T.Vector3(), qp = new T.Quaternion(), qa = new T.Quaternion(), tmp = new T.Matrix4(), v = new T.Vector3()
function place(t, dt) {
  const vh = innerHeight, vw = innerWidth, tanf = Math.tan(FOV * Math.PI / 360)
  const d = HM * vh / (2 * rect.h * tanf), ppm = rect.h / HM // pixels par mètre dans le plan de l'écran
  penche.set(EC.x - (rect.x + rect.w / 2 - vw / 2) / ppm, EC.y + (rect.y + rect.h / 2 - vh / 2) / ppm, EC.z + d)
  const etroit = Math.max(0, 1.6 - vw / vh)
  if (titre) assis.set(0.42 + Math.sin(t * 0.09) * 0.05, 1.42 + Math.sin(t * 0.13) * 0.015, 1.28 + etroit * 0.5); else assis.set(-0.03 + Math.sin(t * 0.5) * 0.002, 1.31 + Math.sin(t * 0.8) * 0.003, 1.18 + etroit * 0.5)
  cibleRegard.lerp(vise === 'visite' ? v.set(0.62, 1.36, -0.2) : titre ? v.set(-0.3, 1.3, -0.6) : v.set(-0.1 + souris.x * 0.55, 1.13 - souris.y * 0.16, -0.1), Math.min(1, dt * 3))
  tmp.lookAt(assis, cibleRegard, cam.up); qa.setFromRotationMatrix(tmp); qp.identity()
  const vitesse = reglages.anime ? dt / 0.9 : 1; pose += Math.sign(but - pose) * Math.min(Math.abs(but - pose), vitesse)
  const e = pose * pose * (3 - 2 * pose); cam.position.lerpVectors(assis, penche, e); cam.quaternion.slerpQuaternions(qa, qp, e); cam.updateMatrixWorld()
  // Pose l'écran (du HTML) sur le moniteur : exact et net quand on est penché, projeté sinon.
  let tr
  if (pose >= 1) tr = `translate(${rect.x}px,${rect.y}px)`
  else {
    const c = [[-1, 1], [1, 1], [-1, -1], [1, -1]].map(([x, y]) => { v.set(EC.x + x * largeur / 2, EC.y + y * HM / 2, EC.z).project(cam); return [(v.x + 1) / 2 * vw, (1 - v.y) / 2 * vh] })
    tr = homographie(rect.w, rect.h, c)
  }
  if (tr !== dernierTr) { dernierTr = tr; poste.style.transform = tr }
}
function homographie(w, h, [a, b, c, d]) {
  const dx1 = b[0] - d[0], dx2 = c[0] - d[0], dx3 = a[0] - b[0] + d[0] - c[0], dy1 = b[1] - d[1], dy2 = c[1] - d[1], dy3 = a[1] - b[1] + d[1] - c[1]
  const det = dx1 * dy2 - dx2 * dy1, g = (dx3 * dy2 - dx2 * dy3) / det, k = (dx1 * dy3 - dx3 * dy1) / det
  const m = [(b[0] - a[0] + g * b[0]) / w, (b[1] - a[1] + g * b[1]) / w, 0, g / w, (c[0] - a[0] + k * c[0]) / h, (c[1] - a[1] + k * c[1]) / h, 0, k / h, 0, 0, 1, 0, a[0], a[1], 0, 1]
  return `matrix3d(${m.map(x => +x.toFixed(9)).join(',')})`
}

const ciels = [[0x5b9bd0, 0xf6d7a8, 0], [0x7fb0d2, 0xf4e0c0, 0.12], [0x8b9fab, 0xc9cfcd, 0.5], [0x5d6c77, 0xa3a9a8, 0.8], [0x2c3640, 0x5f6a70, 1]]
const cc = new T.Color()
function lumiere(dt, t) {
  meteoVue += (meteoN - meteoVue) * Math.min(1, dt * 0.6)
  const soir = Math.max(0, Math.min(1, (heureVue - 16.2) / 2.2)), i = Math.floor(meteoVue), f = meteoVue - i, a = ciels[i], b = ciels[Math.min(4, i + 1)], u = ciel.material.uniforms
  u.haut.value.set(a[0]).lerp(cc.set(b[0]), f).multiplyScalar(1 - soir * 0.6); u.bas.value.set(a[1]).lerp(cc.set(b[1]), f).multiplyScalar(1 - soir * 0.55); u.nuage.value = a[2] + (b[2] - a[2]) * f; u.t.value = t
  eclair = Math.max(0, eclair - dt * 3.2); u.eclair.value = eclair * (Math.sin(t * 60) > -0.2 ? 1 : 0.4)
  const jour = (1 - meteoVue * 0.17) * (1 - soir * 0.75), eteint = nuit
  soleil.intensity = 3.1 * jour + eclair * 3; ambiance.intensity = (1.35 + jour * 0.95) * (1 - eteint * 0.75) + eclair; plafond.intensity = (1.5 + soir * 0.8 + meteoVue * 0.12) * (1 - eteint); lampe.intensity = (soir * 1.1 + Math.max(0, meteoVue - 2) * 0.35) * (1 - eteint * 0.4)
  fenetres.emissiveIntensity = Math.min(1.6, soir * 1.6 + Math.max(0, meteoVue - 2.4) * 0.5); riviere.position.y = -3.32 + Math.max(0, meteoVue - 1) * 0.13
  if (meteoVue > 3.4 && !titre && Math.random() < dt / 38) { eclair = 1; setTimeout(tonnerre, 900 + Math.random() * 1800) }
}
const perles = Array.from({ length: 90 }, () => ({ x: Math.random() * 1024, y: Math.random() * 512, r: 1 + Math.random() * 2.6, v: 0 })); let tGoutte = 0
function pluie(dt) {
  const f = Math.max(0, meteoVue - 1.5) / 2.5; pluieDehors.visible = f > 0.02; pluieDehors.material.opacity = 0.45 * f
  if (pluieDehors.visible) { const p = pluieDehors.geometry.attributes.position, a = p.array; for (let i = 0; i < a.length; i += 6) { const d = dt * 9; a[i + 1] -= d; a[i + 4] -= d; if (a[i + 1] < -3.4) { a[i + 1] += 9; a[i + 4] += 9 } } p.needsUpdate = true }
  tGoutte += dt; if (tGoutte < 0.066) return; const d = tGoutte; tGoutte = 0
  if (f < 0.02 && !gouttes.userData.mouille) return; gouttes.userData.mouille = f >= 0.02
  gouttes.userData.redessine((x, l, h) => { x.clearRect(0, 0, l, h); perles.slice(0, perles.length * f).forEach(g => { if (Math.random() < d * 0.35) g.v = 60 + Math.random() * 120; g.y += g.v * d; g.v *= 0.94; if (g.y > h) { g.y = -5; g.x = Math.random() * l; g.v = 0 } if (g.v > 12) { x.strokeStyle = 'rgba(235,243,246,.28)'; x.lineWidth = g.r; x.beginPath(); x.moveTo(g.x, g.y - g.v * 0.45); x.lineTo(g.x, g.y); x.stroke() } x.fillStyle = 'rgba(238,246,248,.62)'; x.beginPath(); x.ellipse(g.x, g.y, g.r, g.r * 1.35, 0, 0, 7); x.fill() }) })
}
function gens(t) {
  for (const k in visiteur) { const g = visiteur[k], ici = visite === k, u = g.userData; g.userData.p = (u.p || 0) + ((ici ? 1 : 0) - (u.p || 0)) * 0.06; g.visible = u.p > 0.01
    if (!g.visible) continue
    g.position.set(0.72 + (1 - u.p) * 1.9, 0, -0.42); g.rotation.y = -0.42 * u.p - (1 - u.p) * 1.2; g.position.y = Math.abs(Math.sin(t * 7)) * 0.02 * (1 - u.p); u.tete.rotation.set(0.06 + Math.sin(t * 1.1) * 0.03, Math.sin(t * 0.6) * 0.08, 0)
    u.bouche.scale.set(1, u.parle ? 0.5 + Math.abs(Math.sin(t * 13)) * 1.3 : 1, 1); const cl = t % 4.1 < 0.12 ? 0.1 : 1; u.yeux.forEach(o => o.scale.y = cl) }
}
let avant = 0, compte = 0
function image(ms) {
  requestAnimationFrame(image)
  // Penché sur l'écran, seule la bordure est visible : quinze images par seconde suffisent.
  if (pose >= 1 && but === 1 && ms - avant < 64) return
  const dt = Math.min(0.1, (ms - avant) / 1000), t = ms / 1000; avant = ms; if (document.hidden) return
  place(t, dt); lumiere(dt, t); pluie(dt); gens(t)
  const s = sonne ? 1 : 0; lampeTel.material.emissiveIntensity = s * (Math.sin(t * 14) > 0 ? 3 : 0.4); telephone.userData.comb.position.x = -0.062 + s * Math.sin(t * 60) * 0.0012
  rendu.render(scene, cam); compte++
}
export const images = () => compte

export function monte(canvas, el) {
  poste = el; rendu = new T.WebGLRenderer({ canvas, antialias: true, powerPreference: 'high-performance' }); rendu.shadowMap.enabled = true; rendu.shadowMap.type = T.PCFSoftShadowMap; rendu.toneMapping = T.NeutralToneMapping; rendu.toneMappingExposure = 1.0
  scene = new T.Scene(); scene.background = new T.Color(0xb9c6cb); cam = new T.PerspectiveCamera(FOV, 1, 0.05, 80)
  soleil = new T.DirectionalLight(0xffe3bd, 3); soleil.position.set(-3.2, 4.4, -3.4); soleil.target.position.set(0, 0.7, 0.4); soleil.castShadow = true; soleil.shadow.mapSize.set(1536, 1536); Object.assign(soleil.shadow.camera, { left: -2.4, right: 2.4, top: 2.4, bottom: -2.4, near: 0.5, far: 12 }); soleil.shadow.bias = -0.0006; soleil.shadow.normalBias = 0.02; soleil.shadow.radius = 5
  ambiance = new T.HemisphereLight(0xe8f1f6, 0xb59a7d, 1.4); plafond = new T.PointLight(0xfff0dc, 0.6, 9, 1.1); plafond.position.set(0.3, 2.6, 1.6); scene.add(soleil, soleil.target, ambiance, plafond)
  ville(); fenetre(); bureau(); mesure()
  addEventListener('resize', mesure); addEventListener('pointermove', e => { souris.x = e.clientX / innerWidth * 2 - 1; souris.y = e.clientY / innerHeight * 2 - 1 })
  requestAnimationFrame(image)
}
export const penchee = () => but === 1
export function seplace(p) { but = p ? 1 : 0; dis('posture', but) }
export function modeTitre(o) { titre = o }
export function meteo(n, heure) { meteoN = Math.min(4, Math.max(0, n)); if (heure) { const [h, m] = heure.split(':'); heureVue = +h + m / 60 } }
export function eteins(o) { nuit = o ? 1 : 0 }
export function appelle(nom) { sonne = !!nom; ecranTel(nom || '') }
export function ecranTel(nom) { telephone.userData.et.userData.redessine((x, l, h) => { x.fillStyle = nom ? '#ffd9a8' : '#cfe3d6'; x.fillRect(0, 0, l, h); x.fillStyle = '#22313b'; x.font = '600 30px "Segoe UI"'; x.textAlign = 'center'; const m = (nom || 'ext. 4102').split(' '); if (m.length > 1 && nom) { x.fillText(m[0], l / 2, 55); x.fillText(m.slice(1).join(' '), l / 2, 95) } else x.fillText(m.join(' '), l / 2, 74) }) }
export function recoit(k) { visite = k; vise = k ? 'visite' : null }
export function parle(o) { if (visite) visiteur[visite].userData.parle = o }
export function services(l) {
  supervision.userData.redessine((x, w, h) => {
    x.fillStyle = '#131a20'; x.fillRect(0, 0, w, h); x.fillStyle = '#0e1419'; x.fillRect(0, 0, w, 74); x.fillStyle = '#fff'; x.font = '600 32px "Segoe UI"'; x.textAlign = 'left'; x.fillText('Monitoring', 24, 49)
    if (!l.length) { x.fillStyle = '#a3b3b8'; x.font = '26px "Segoe UI"'; x.fillText('Nothing monitored yet', 24, 130) }
    l.forEach((s, i) => { const y = 96 + i * 92; x.fillStyle = s.ok ? '#1c3a2b' : '#5a2420'; x.fillRect(18, y, w - 36, 78); x.fillStyle = s.ok ? '#6fd89a' : '#ff8478'; x.beginPath(); x.arc(50, y + 39, 13, 0, 7); x.fill(); x.fillStyle = '#eef4f2'; x.font = '600 25px "Segoe UI"'; x.fillText(s.nom, 80, y + 34, w - 110); x.font = '22px "Segoe UI"'; x.fillText(s.ok ? 'up' : 'down', 80, y + 62) })
  })
}
