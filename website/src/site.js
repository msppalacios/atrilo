import { light } from './light.js'

const $ = (s, el = document) => el.querySelector(s)
const $$ = (s, el = document) => [...el.querySelectorAll(s)]
const still = matchMedia('(prefers-reduced-motion: reduce)').matches
const press = (group, one) => group.forEach((b) => b.setAttribute('aria-pressed', b === one))

// Calls draw(seconds) about twenty times a second while el is on screen.
function whileSeen(el, draw) {
  draw(0)
  if (still) return
  let frame = 0, last = 0
  const loop = (now) => {
    frame = requestAnimationFrame(loop)
    if (now - last < 50) return
    last = now
    draw(now / 1000)
  }
  new IntersectionObserver(([e]) => {
    cancelAnimationFrame(frame)
    if (e.isIntersecting) frame = requestAnimationFrame(loop)
  }).observe(el)
}

// The app's own light.
for (const canvas of $$('canvas.light')) {
  let pal
  const paint = (t) => {
    pal = canvas.dataset.pal.split(',')
    const w = Math.min(900, canvas.clientWidth), h = Math.round((w * canvas.clientHeight) / canvas.clientWidth)
    if (canvas.width !== w || canvas.height !== h) (canvas.width = w), (canvas.height = h)
    const shp = canvas.dataset.shp?.split(',').map(Number) ?? ('full' in canvas.dataset ? [0.9, 1.5, 0, 0] : [0.3, 0.98, 1, 0])
    if (light(canvas, { pal, t: t * 0.7, cov: 1, seed: 1, shp, dim: Number(canvas.dataset.dim ?? 1) })) canvas.classList.add('drawn')
  }
  canvas.paint = () => paint(performance.now() / 1000)
  whileSeen(canvas, paint)
}

// Each book brings its own light.
const covers = $$('.covers button'), shelf = $('.shelf .light'), now = $('.now')
covers.forEach((b) => (b.onclick = () => {
  if (b.getAttribute('aria-pressed') === 'true') return
  press(covers, b)
  shelf.style.opacity = now.style.opacity = 0
  setTimeout(() => {
    shelf.dataset.pal = b.dataset.pal
    $('.t', now).textContent = b.dataset.title
    $('.by', now).textContent = b.dataset.by
    shelf.paint()
    shelf.style.opacity = now.style.opacity = 1
  }, still ? 0 : 320)
}))

// The page is read as you scroll it.
const follow = $('.follow')
const said = follow.textContent.trim().split(/\s+/).map((word) => {
  const span = document.createElement('span')
  span.className = 'w'
  span.textContent = word
  return span
})
follow.replaceChildren(...said.flatMap((s) => [s, ' ']))
let queued = false
function sweep() {
  queued = false
  const box = follow.getBoundingClientRect()
  const done = Math.max(0, Math.min(1, (innerHeight * 0.82 - box.top) / (box.height + innerHeight * 0.3)))
  const at = Math.floor(done * said.length)
  said.forEach((w, i) => (w.classList.toggle('now', i === at), w.classList.toggle('later', i > at)))
}
if (!still) {
  addEventListener('scroll', () => queued || ((queued = true), requestAnimationFrame(sweep)), { passive: true })
  sweep()
}

// Ways to listen.
const tabs = $$('.tabs button'), shots = $$('.swap img')
tabs.forEach((b) => (b.onclick = () => {
  press(tabs, b)
  shots.forEach((i) => i.classList.toggle('on', i.dataset.shot === b.dataset.shot))
}))

// Sections arrive as you reach them.
const seen = new IntersectionObserver((all) => all.forEach((e) => e.isIntersecting && (e.target.classList.add('seen'), seen.unobserve(e.target))), { rootMargin: '0px 0px -8% 0px' })
$$('.reveal').forEach((el) => seen.observe(el))

// Read along with the real voice.
const demo = $('.demo'), page = $('.page', demo), text = $('#read'), bar = $('.track i', demo), button = $('.play', demo)
let audio, marks = [], words = [], frame = 0

async function load() {
  audio = new Audio()
  audio.src = 'assets/audio/moby.mp3'
  const data = await (await fetch('assets/audio/moby.json')).json()
  marks = data.marks
  text.replaceChildren()
  words = data.words.map((w) => {
    const span = document.createElement('span')
    span.className = 'w'
    span.textContent = w
    text.append(span, ' ')
    return span
  })
  audio.onplay = () => (demo.classList.add('playing'), button.setAttribute('aria-label', 'Pause'), track())
  audio.onpause = () => (demo.classList.remove('playing'), button.setAttribute('aria-label', 'Play the sample'), cancelAnimationFrame(frame))
  audio.onended = () => ((audio.currentTime = 0), words.forEach((w) => w.classList.remove('now', 'later')), (page.style.transform = ''), (bar.style.transform = 'scaleX(0)'))
}
const loaded = load()

function track() {
  frame = requestAnimationFrame(track)
  const mark = marks.findLast((m) => m[0] <= audio.currentTime)
  bar.style.transform = `scaleX(${audio.currentTime / audio.duration || 0})`
  if (!mark) return
  words.forEach((w, i) => {
    w.classList.toggle('now', i >= mark[1] && i < mark[2])
    w.classList.toggle('later', i >= mark[2])
  })
  const down = words[mark[1]].offsetTop - $('.screen', demo).clientHeight * 0.45
  page.style.transform = `translateY(${-Math.max(0, down)}px)`
}

let sound // the soundscape playing, if any
async function toggle() {
  if (!audio) await loaded
  if (!audio.paused) return audio.pause()
  await audio.play()
}
button.onclick = toggle
$('a[href="#listen"]').onclick = () => audio?.paused !== false && audio?.play()

// Ask the book.
const chips = $$('.chips button'), q = $('.talk .q'), a = $('.talk .a')
let typing = []
function ask(chip) {
  press(chips, chip)
  typing.forEach(clearTimeout)
  q.textContent = chip.textContent
  a.replaceChildren()
  typing = chip.dataset.a.split(' ').map((word, i) => {
    const span = document.createElement('span')
    span.textContent = word + ' '
    a.append(span)
    return setTimeout(() => span.classList.add('on'), still ? 0 : 250 + i * 45)
  })
}
chips.forEach((c) => (c.onclick = () => ask(c)))
ask(chips[0])

// Cards.
const quotes = $$('.pick button'), shapes = $$('.shapes button'), card = $('.card'), quote = $('blockquote', card)
quotes.forEach((b) => (b.onclick = () => {
  press(quotes, b)
  quote.style.opacity = 0
  setTimeout(() => ((quote.textContent = b.dataset.q), (quote.style.opacity = 1)), still ? 0 : 200)
}))
shapes.forEach((b) => (b.onclick = () => (press(shapes, b), (card.className = 'card reveal seen ' + b.dataset.shape))))

// Soundscapes: one loop each, drawn as the app draws them (web/src/ui/Strings.svelte).
const sounds = $$('.sounds button'), line = $('.now-playing'), idle = line.textContent
sounds.forEach((b) => (b.onclick = () => {
  const off = b.getAttribute('aria-pressed') === 'true'
  sound?.pause()
  sound = null
  press(sounds, off ? null : b)
  line.textContent = off ? idle : b.dataset.line
  if (off) return
  sound = new Audio(`assets/audio/${b.dataset.sound}.mp3`)
  sound.loop = true
  sound.play()
}))

const strings = $('.strings'), x = strings.getContext('2d')
const [c0, c1, c2] = ['30,59,213', '98,150,255', '242,234,216']
whileSeen(strings, (seconds) => {
  const k = Math.min(1.5, devicePixelRatio)
  const W = (strings.width = strings.clientWidth * k), H = (strings.height = strings.clientHeight * k)
  const t = seconds / 18, rows = 70, TAU = Math.PI * 2
  for (let r = 0; r < rows; r++) {
    const q = r / (rows - 1), y0 = H * (0.26 + 0.46 * q ** 1.35), am = (14 + 106 * q) * (H / 2000)
    x.beginPath()
    for (let i = 0; i <= 120; i++) {
      const u = i / 120
      const wave = Math.sin(TAU * (u * 1.5 + q * 2.1 - t)) * 0.5 + Math.sin(TAU * (u * 2.7 - q * 3.4 + t)) * 0.28 + Math.sin(TAU * (u * 0.7 + q * 1.3 - t)) * 0.5
      const y = y0 - am * ((wave + 1.28) / 2.56) ** 3.2 * 2.3 + am * 0.2 * wave
      i ? x.lineTo(u * W, y) : x.moveTo(-4, y)
    }
    x.lineTo(W + 4, y0)
    x.lineTo(W + 4, H + 4)
    x.lineTo(-4, H + 4)
    x.fillStyle = '#000'
    x.fill()
    const g = x.createLinearGradient(0, 0, W, 0), a = 0.55 + 0.45 * q, m = 0.5 + 0.32 * Math.sin(TAU * (q * 0.8 - t))
    const stop = (at, c, alpha) => g.addColorStop(Math.max(0, Math.min(1, at)), `rgba(${c},${alpha})`)
    stop(0, c0, a * 0.8), stop(m - 0.24, c1, a), stop(m, c2, a), stop(m + 0.24, c1, a), stop(1, c0, a * 0.8)
    x.strokeStyle = g
    x.lineWidth = 0.9 + q
    x.stroke()
  }
})

// Mark this machine's download and link the files of the latest release.
const ua = navigator.userAgent
const os = /Mac OS X/.test(ua) && !/iPhone|iPad/.test(ua) && navigator.maxTouchPoints < 2 ? 'mac' : /Linux/.test(ua) && !/Android/.test(ua) ? 'linux' : null
if (os) $(`[data-os=${os}]`).classList.add('mine')
new IntersectionObserver(async ([e], observer) => {
  if (!e.isIntersecting) return
  observer.disconnect()
  const release = await fetch('https://api.github.com/repos/msppalacios/atrilo/releases/latest').then((r) => (r.ok ? r.json() : null), () => null)
  for (const link of $$('a[data-file]')) {
    const asset = release?.assets.find((f) => f.name.endsWith(link.dataset.file))
    if (asset) link.href = asset.browser_download_url
  }
}).observe($('#download'))
