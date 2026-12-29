// Builds dist-shell/choose.html, the single file both apps ship.
import { readFileSync, rmSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import { build } from 'vite'

await build({
  configFile: false,
  publicDir: false,
  logLevel: 'warn',
  // One file: the components' styles travel inside the script.
  plugins: [svelte({ configFile: false, compilerOptions: { css: 'injected' } })],
  define: { 'process.env.NODE_ENV': '"production"' },
  build: {
    outDir: 'dist-shell',
    emptyOutDir: true,
    lib: { entry: 'src/shell/choose.ts', formats: ['iife'], name: 'choose', fileName: () => 'choose.js' },
  },
})

const require = createRequire(import.meta.url)
const face = (name, pkg, file) =>
  `@font-face{font-family:${name};font-weight:100 900;src:url(data:font/woff2;base64,${readFileSync(require.resolve(`${pkg}/files/${file}`)).toString('base64')}) format('woff2')}`
const fonts =
  face("'Literata Variable'", '@fontsource-variable/literata', 'literata-latin-wght-normal.woff2') +
  face("'Bricolage Grotesque Variable'", '@fontsource-variable/bricolage-grotesque', 'bricolage-grotesque-latin-wght-normal.woff2') +
  face('Inter', '@fontsource-variable/inter', 'inter-latin-wght-normal.woff2') +
  face('Bricolage', '@fontsource-variable/bricolage-grotesque', 'bricolage-grotesque-latin-wght-normal.woff2')
const script = readFileSync('dist-shell/choose.js', 'utf8').replaceAll('</script', '<\\/script')
const page = readFileSync('src/shell/choose.html', 'utf8')
  .replace('/*fonts*/', () => fonts)
  .replace('/*script*/', () => script)
writeFileSync('dist-shell/choose.html', page)
rmSync('dist-shell/choose.js')
