import { light, mix } from './light.js'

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

// The hero: the light of the app's setup screens behind four things Atrilo does.
const hero = $('.hero'), sky = $('.sky'), says = $$('.says button'), scenes = $$('.sc'), hear = $('.hear'), playButtons = [hear, $('.player .play')]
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
let words = split($('#read'))

function paintSky(seconds) {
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

let scene = 0, clock = 0, before = 0, audio, marks = []
const playing = () => audio && !audio.paused

function go(n) {
  scene = n
  clock = 0
  scenes.forEach((el, i) => el.classList.toggle('on', i === n))
  says.forEach((b, i) => (b.setAttribute('aria-pressed', i === n), b.style.removeProperty('--read')))
  if (still) show(LONG[n])
  else show(0)
}

// Draws the current scene as it stands `t` seconds in.
function show(t) {
  says[scene].style.setProperty('--read', Math.min(1, t / (LONG[scene] - 1.5)))
  if (scene === 0 && !playing()) {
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
    $('.keeping mark').classList.toggle('lined', still || t > 0.6)
    $('.keeping figure').classList.toggle('in', still || t > 2)
  }
}

function follow_along() {
  const mark = marks.findLast((m) => m[0] <= audio.currentTime)
  if (!mark) return
  words.forEach((w, i) => (w.classList.toggle('now', i >= mark[1] && i < mark[2]), w.classList.toggle('later', i >= mark[2])))
  const box = $('#read'), down = words[mark[1]].offsetTop - words[0].offsetTop - box.clientHeight * 0.5
  box.scrollTop = Math.max(0, down)
}

whileSeen(hero, (seconds) => {
  paintSky(seconds)
  const step = Math.min(0.1, seconds - before)
  before = seconds
  if (playing()) return follow_along()
  if (still) return
  clock += step
  if (clock >= LONG[scene]) go((scene + 1) % LONG.length)
  else show(clock)
})
addEventListener('resize', () => paintSky(before))
says.forEach((b, i) => (b.onclick = () => (audio?.pause(), go(i))))
go(0)

// The sample: the real voice, following the real words.
async function load() {
  audio = new Audio()
  audio.src = 'assets/audio/moby.mp3'
  const data = await (await fetch('assets/audio/moby.json')).json()
  marks = data.marks
  const box = $('#read')
  box.textContent = data.words.join(' ')
  words = split(box)
  const state = (on) => {
    hero.classList.toggle('playing', on)
    $('.label', hear).textContent = on ? 'Pause' : 'Hear a sample'
    playButtons[1].setAttribute('aria-label', on ? 'Pause' : 'Play the sample')
  }
  audio.onplay = () => state(true)
  audio.onpause = () => (state(false), (clock = 0))
  audio.onended = () => ((audio.currentTime = 0), ($('#read').scrollTop = 0))
}
let loading
for (const button of playButtons)
  button.onclick = async () => {
    await (loading ??= load())
    if (playing()) return audio.pause()
    if (scene !== 0) go(0)
    await audio.play()
    if (still) {
      const tick = () => playing() && (follow_along(), requestAnimationFrame(tick))
      tick()
    }
  }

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
