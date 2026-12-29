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

// Pictures arrive as you reach them.
const seen = new IntersectionObserver((all) => all.forEach((e) => e.isIntersecting && (e.target.classList.add('seen'), seen.unobserve(e.target))), { rootMargin: '0px 0px -8% 0px' })
$$('.reveal').forEach((el) => seen.observe(el))

const follow = $('.follow')
const said = follow.textContent.trim().split(/\s+/).map((word) => {
  const span = document.createElement('span')
  span.className = 'w'
  span.textContent = word
  return span
})
follow.replaceChildren(...said.flatMap((s) => [s, ' ']))
// The paragraph is read at a speaking pace for as long as it is on screen.
let at = 0, reading = 0
const mark = () => said.forEach((w, i) => (w.classList.toggle('now', i === at), w.classList.toggle('later', i > at)))
if (!still) {
  mark()
  new IntersectionObserver(
    ([entry]) => {
      clearInterval(reading)
      if (entry.isIntersecting) reading = setInterval(() => (at < said.length ? (at++, mark()) : clearInterval(reading)), 420)
    },
    { rootMargin: '0px 0px -25% 0px' },
  ).observe(follow)
}

// The story: how far down it you are picks the screen and moves it along.
const story = $('.story'), words_ = $$('.words article'), screens = $$('.scr'), people = $$('.cast li')
const answer = $('.ask .a'), keep = $('.keep')
const spoken = answer.textContent.split(' ').map((word) => {
  const span = document.createElement('span')
  span.textContent = word + ' '
  return span
})
answer.replaceChildren(...spoken)
// The answer arrives at reading pace, not at the pace of the scroll.
let shown = 0, answering = 0
function speak(step) {
  if (step !== 1) {
    clearInterval(answering)
    answering = 0
    shown = step > 1 ? spoken.length : 0
  } else if (!answering) answering = setInterval(() => spoken[shown++]?.classList.add('on'), 260)
  spoken.forEach((el, i) => el.classList.toggle('on', still || i < shown))
}
let told = false
function tell() {
  told = false
  const box = story.getBoundingClientRect()
  const p = Math.max(0, Math.min(0.999, -box.top / (box.height - innerHeight))) * words_.length
  const step = Math.floor(p), in_ = still ? 1 : p - step
  words_.forEach((el, i) => el.classList.toggle('on', i === step))
  screens.forEach((el, i) => el.classList.toggle('on', i === step))
  people.forEach((el, i) => el.classList.toggle('on', step > 0 || still || in_ * 5 >= i))
  speak(step)
  keep.classList.toggle('lined', step === 2 && in_ > 0.12)
  keep.classList.toggle('sent', step === 2 && in_ > 0.45)
}
addEventListener('scroll', () => told || ((told = true), requestAnimationFrame(tell)), { passive: true })
addEventListener('resize', tell)
tell()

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

async function toggle() {
  if (!audio) await loaded
  if (!audio.paused) return audio.pause()
  await audio.play()
}
button.onclick = toggle
$('a[href="#listen"]').onclick = () => audio?.paused !== false && audio?.play()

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
