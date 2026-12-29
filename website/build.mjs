// Builds the website into dist/: the pages in src/, the guides in ../docs/wiki.
import { cpSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { stripTypeScriptTypes } from 'node:module'
import { marked } from 'marked'

const here = new URL('.', import.meta.url)
const path = (p) => new URL(p, here)
const read = (p) => readFileSync(path(p), 'utf8')

rmSync(path('dist'), { recursive: true, force: true })
mkdirSync(path('dist/wiki'), { recursive: true })
mkdirSync(path('dist/fonts'), { recursive: true })
cpSync(path('assets'), path('dist/assets'), { recursive: true })
// Icons come from their sets as published: brand marks from Simple Icons and Lobe Icons, the rest from Lucide.
const sets = { si: 'simple-icons/icons', ai: '@lobehub/icons-static-svg/icons', lu: 'lucide-static/icons' }
const icon = (set, name) => {
  const svg = read(`node_modules/${sets[set]}/${name}.svg`).replace(/<!--.*?-->|<title>.*?<\/title>/gs, '').trim()
  const attrs = set === 'si' ? ' fill="currentColor"' : ''
  return svg.replace(/<svg([^>]*)>/, (all, a) => `<svg class="ico ${set}"${a.replace(/\s(class|style|width|height|role)="[^"]*"/g, '')}${attrs} aria-hidden="true">`)
}
const icons = (html) => html.replace(/\{\{(si|ai|lu):([a-z0-9-]+)\}\}/g, (all, set, name) => icon(set, name))
writeFileSync(path('dist/index.html'), icons(read('src/index.html')))
for (const f of ['site.css', 'site.js']) cpSync(path('src/' + f), path('dist/' + f))
cpSync(path('../web/public/icon.svg'), path('dist/icon.svg'))
for (const f of ['light', 'strings']) writeFileSync(path(`dist/${f}.js`), stripTypeScriptTypes(read(`../web/src/lib/${f}.ts`)))
for (const [font, axis] of [['bricolage-grotesque', 'opsz'], ['inter', 'wght'], ['literata', 'wght']])
  cpSync(path(`node_modules/@fontsource-variable/${font}/files/${font}-latin-${axis}-normal.woff2`), path(`dist/fonts/${font}.woff2`))

// The guides, grouped and ordered as the wiki's home page lists them.
const home = read('../docs/wiki/Home.md')
const groups = home.split(/^## /m).slice(1).map((part) => ({ name: part.split('\n')[0], pages: [...part.matchAll(/^- \[.+?\]\((.+?)\)/gm)].map((m) => m[1]) }))
const names = ['Home', ...groups.flatMap((g) => g.pages)]
const found = readdirSync(path('../docs/wiki')).filter((f) => f.endsWith('.md')).map((f) => f.slice(0, -3))
for (const f of found) if (!names.includes(f)) throw new Error(`${f}.md is missing from docs/wiki/Home.md`)

const title = (name) => read(`../docs/wiki/${name}.md`).match(/^# (.+)$/m)[1]
const file = (name) => (name === 'Home' ? 'index.html' : name.toLowerCase() + '.html')
const template = icons(read('src/wiki.html'))
// The services in the models guide get their marks.
const marks = { 'Ollama on your computer': 'ollama', 'Google AI Studio': 'aistudio', 'Cloudflare Workers AI': 'cloudflare', Groq: 'groq', OpenRouter: 'openrouter', ElevenLabs: 'elevenlabs', OpenAI: 'openai', Anthropic: 'anthropic' }
const withMarks = (html) => html.replace(/<td>([^<]+)<\/td>/g, (all, name) => (Object.hasOwn(marks, name) ? `<td><span class="svc">${icon('ai', marks[name])}${name}</span></td>` : all))
const slug = (html) => html.replace(/<[^>]+>|&[^;]+;/g, '').toLowerCase().replace(/[^a-z0-9 -]/g, '').replace(/ /g, '-')

for (const name of names) {
  // The repository wiki links pages by name; the site links files.
  const md = read(`../docs/wiki/${name}.md`).replace(/\]\(([A-Z][A-Za-z-]+)(#[a-z0-9-]+)?\)/g, (all, to, at = '') => (names.includes(to) ? `](${file(to)}${at})` : all))
  const link = (n, text) => `<a href="${file(n)}"${n === name ? ' aria-current="page"' : ''}>${text}</a>`
  const nav = link('Home', 'Overview') + groups.map((g) => `<p>${g.name}</p>` + g.pages.map((n) => link(n, title(n))).join('')).join('')
  const body = marked.parse(md)
    // Headings get the same anchors the repository wiki gives them.
    .replace(/<h([23])>(.*?)<\/h\1>/g, (all, level, text) => `<h${level} id="${slug(text)}">${text}</h${level}>`).replace(/<table>/g, '<div class="scroll"><table>').replace(/<\/table>/g, '</table></div>')
  writeFileSync(path('dist/wiki/' + file(name)), template.replace('{{title}}', title(name)).replace('{{nav}}', nav).replace('{{body}}', () => (name === 'Models' ? withMarks(body) : body)))
}
console.log(`built dist/: ${names.length} guides`)
