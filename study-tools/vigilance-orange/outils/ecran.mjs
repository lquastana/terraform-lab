// Assemble l'écran du jeu dans serveur/ecran, que le serveur embarque ensuite.
import { build } from 'esbuild'
import fs from 'node:fs'
fs.mkdirSync('serveur/ecran', { recursive: true })
await build({ entryPoints: { jeu: 'src/main.js' }, bundle: true, minify: true, format: 'esm', target: 'es2022', outdir: 'serveur/ecran', logLevel: 'warning', legalComments: 'eof' })
fs.copyFileSync('src/index.html', 'serveur/ecran/index.html')
