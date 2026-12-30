import { light, mix } from './light.js'
import { strings } from './strings.js'

const $ = (s, el = document) => el.querySelector(s)
const $$ = (s, el = document) => [...el.querySelectorAll(s)]
const still = matchMedia('(prefers-reduced-motion: reduce)').matches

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

// Pictures arrive as you reach them.
const seen = new IntersectionObserver((all) => all.forEach((e) => e.isIntersecting && (e.target.classList.add('seen'), seen.unobserve(e.target))), { rootMargin: '0px 0px -8% 0px' })
$$('.reveal').forEach((el) => seen.observe(el))

// The app's soundscape lines, in the sound card. Each sound takes its turn, in its own color.
const waves = $('.t-sound canvas'), names = $$('.t-sound .names span')
const SOUNDS = [['#163c53', '#fe8a60', '#ffbe9e'], ['#1d3461', '#6f9ceb', '#cfe0ff'], ['#46245f', '#d9628f', '#ffb3b0'], ['#173f35', '#5fb59a', '#d4f0e4'], ['#4a2c12', '#e8a24c', '#ffe2b0']]
const lap = (seconds) => {
  const at = still ? 0 : Math.floor(seconds / 3.5) % SOUNDS.length
  names.forEach((n, i) => n.classList.toggle('on', i === at))
  strings(waves, ['', ...SOUNDS[at]], seconds * 2.6, { rows: 22, swell: 2, ground: '#0e0c0b', deep: true })
}
whileSeen(waves, lap)
addEventListener('resize', () => lap(performance.now() / 1000))

// The hero: the light of the app's setup screens behind four things Atrilo does.
const hero = $('.hero'), sky = $('.hero .sky'), end = $('footer .sky'), says = $$('.says button'), heads = $$('.head'), scenes = $$('.sc')
const MOBY = ['#032234', '#163c53', '#fe8a60', '#ffbe9e'], ROSE = ['#1b1036', '#46245f', '#d9628f', '#ffb3b0']
const LONG = [8, 7, 7, 6]
const split = (el) => {
  const parts = el.textContent.trim().split(/\s+/).map((word) => {
    const span = document.createElement('span')
    span.className = 'w'
    span.textContent = word
    return span
  })
  el.replaceChildren(...parts.flatMap((part) => [part, ' ']))
  return parts
}
const answered = split($('.sc .a'))
const words = split($('#read'))

function paintSky(sky, seconds) {
  const w = sky.parentElement.clientWidth, h = sky.clientHeight, wide = Math.max(w, h * 1.6)
  const scale = Math.min(1, 1440 / wide)
  const cw = Math.round(wide * scale), ch = Math.round(h * scale)
  if (sky.width !== cw || sky.height !== ch) (sky.width = cw), (sky.height = ch)
  sky.style.width = wide + 'px'
  sky.style.left = Math.min(0, (w - wide) * 0.58) + 'px'
  const turn = (2 * Math.PI * seconds) / 16, m = 0.85 * (0.5 - 0.5 * Math.cos(turn))
  const drawn = light(sky, {
    pal: MOBY.map((c, i) => mix(c, ROSE[i], m)), seed: 1, t: 2 + 4.5 * Math.sin(turn), live: still ? 0 : 1,
    mv: [1.3 * Math.cos(turn), 1.3 * Math.sin(turn)], shp: [-0.05, 0.9, 1, 0.26], dim: 0.66, px: 1.6,
  })
  if (drawn) sky.classList.add('drawn')
}

let scene = 0, clock = 0, before = 0

function go(n) {
  scene = n
  clock = 0
  scenes.forEach((el, i) => el.classList.toggle('on', i === n))
  says.forEach((b, i) => (b.setAttribute('aria-pressed', i === n), b.style.removeProperty('--read')))
  // The headline says what the screen is showing.
  heads.forEach((el, i) => {
    el.classList.toggle('gone', el.classList.contains('on') && i !== n)
    el.classList.toggle('on', i === n)
    el.setAttribute('aria-hidden', i !== n)
  })
  if (still) show(LONG[n])
  else show(0)
}

// Draws the current scene as it stands `t` seconds in.
function show(t) {
  says[scene].style.setProperty('--read', Math.min(1, t / (LONG[scene] - 1.5)))
  if (scene === 0) {
    const at = still ? -1 : Math.floor(Math.max(0, t - 0.6) * 2.7)
    words.forEach((w, i) => (w.classList.toggle('now', i === at), w.classList.toggle('later', at >= 0 && i > at)))
  }
  if (scene === 1) {
    const at = still ? 3 : Math.floor(Math.max(0, t - 0.4) / 1.6)
    $$('.ln').forEach((el, i) => (el.classList.toggle('said', i <= at), el.classList.toggle('now', i === Math.min(at, 3) && !still)))
  }
  if (scene === 2) {
    const upto = still ? answered.length : Math.floor(Math.max(0, t - 1.2) * 6)
    answered.forEach((w, i) => w.classList.toggle('later', i >= upto))
    $('.asking .from').classList.toggle('in', still || t > 5)
  }
  if (scene === 3) {
    // First the line is marked, then it turns into the card. Never both at once.
    $('.keeping mark').classList.toggle('lined', t > 0.6)
    $('.turn').classList.toggle('carded', still || t > 2.8)
  }
}

whileSeen(hero, (seconds) => {
  paintSky(sky, seconds)
  const step = Math.min(0.1, seconds - before)
  before = seconds
  if (still) return
  clock += step
  if (clock >= LONG[scene]) go((scene + 1) % LONG.length)
  else show(clock)
})
addEventListener('resize', () => (paintSky(sky, before), paintSky(end, before)))
// The same light closes the page, rising from the bottom.
whileSeen(end, (seconds) => paintSky(end, seconds))
says.forEach((b, i) => (b.onclick = () => go(i)))
go(0)

// The share cards carry the same light as the setup screens.
for (const card of $$('.turn .sky, .t-keep .sky')) whileSeen(card, (seconds) => paintSky(card, seconds))
// The audiobook card carries Moby-Dick's cover gradient, drawn as the app draws it.
const wash = $('.t-audio .cover')
new ResizeObserver(() => {
  const r = Math.min(devicePixelRatio, 2)
  wash.width = Math.round(wash.clientWidth * r)
  wash.height = Math.round(wash.clientHeight * r)
  if (wash.width && wash.height) light(wash, { pal: ['#080665', '#2842c8', '#e1dacb', '#ded7c8'], seed: 1, cov: 1, shp: [1.4, 1.6, 1, 0.4], dim: 0.95, t: 2 })
}).observe(wash)

// The ask card: a question, a moment's thought, the answer word by word.
const ask = $('.t-ask'), reply = split($('.t-ask .lit'))
let asked
whileSeen(ask, (seconds) => {
  asked ??= seconds || undefined
  const t = still ? 6 : (seconds - (asked ?? seconds)) % 9
  ask.classList.toggle('asked', t > 0.5)
  ask.classList.toggle('thinking', t > 1.1 && t < 2.3)
  const upto = still ? reply.length : Math.floor(Math.max(0, t - 2.3) * 7)
  reply.forEach((w, i) => w.classList.toggle('later', i >= upto))
})

// The offline card saves three chapters, as the app's sheet does.
const save = $('.t-offline .save'), state = $('.state span', save)
let saving
whileSeen(save, (seconds) => {
  saving ??= seconds || undefined
  const t = still ? 8 : (seconds - (saving ?? seconds)) % 9
  const busy = t > 1.8 && t < 5.4
  save.classList.toggle('picked', t > 1.4)
  save.classList.toggle('busy', busy)
  save.classList.toggle('done', t >= 5.4)
  state.textContent = busy ? `Saving ${1 + Math.floor((t - 1.8) / 1.2)} of 3…` : 'Saved to this device'
})

// The bar is bare over the hero and turns to glass once you move on.
const nav = $('.top nav')
const bare = () => nav.classList.toggle('gl', scrollY > 24)
addEventListener('scroll', bare, { passive: true })
bare()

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
