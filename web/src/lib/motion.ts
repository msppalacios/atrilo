// How Atrilo moves. One idea: things travel, they are not swapped. A cover opens
// into its page and closes back onto the shelf, words fly to where they are going,
// a menu grows out of its button. Only transform, opacity and clip-path move, and
// nothing here takes a picture of a canvas (WebKit can freeze for 15 s doing so).
import { cubicOut } from 'svelte/easing'
import type { TransitionConfig } from 'svelte/transition'

export const OUT = 'cubic-bezier(.23,1,.32,1)'
export const MOVE = 'cubic-bezier(.5,0,.1,1)'
export const DRAWER = 'cubic-bezier(.32,.72,0,1)'
export const calm = () => matchMedia('(prefers-reduced-motion: reduce)').matches

export const clamp = (v: number) => Math.max(0, Math.min(1, v))
export const mix = (a: number, b: number, k: number) => a + (b - a) * k
// A CSS curve, for what is worked out in code.
function bezier(x1: number, y1: number, x2: number, y2: number) {
  const at = (a: number, b: number, t: number) => 3 * a * t * (1 - t) ** 2 + 3 * b * t * t * (1 - t) + t ** 3
  return (x: number) => {
    let lo = 0
    let hi = 1
    for (let i = 0; i < 22; i++) {
      const m = (lo + hi) / 2
      if (at(x1, x2, m) < x) lo = m
      else hi = m
    }
    return at(y1, y2, (lo + hi) / 2)
  }
}
export const move = bezier(0.5, 0, 0.1, 1)

type Box = { left: number; top: number; width: number; height: number }
const box = (el: Element): Box => {
  const r = el.getBoundingClientRect()
  return { left: r.left, top: r.top, width: r.width, height: r.height }
}
const inView = (r: Box) => r.width > 0 && r.top < innerHeight - 20 && r.top + r.height > 20

// ---- Between screens -------------------------------------------------------

const TABS = ['/', '/chats', '/kept', '/sounds']
type Way = 'left' | 'right' | 'open' | 'close' | 'fade'
let way: Way = 'fade'
let bars = false // the tabs stay for the next screen
let scrolled = 0
let coming = 0 // where the next screen is scrolled to
let cover: { id: string; from: Box; el: HTMLElement; radius: string } | null = null
const places = new Map<string, number>()

const bookIn = (path: string) => /^\/book\/(\d+)/.exec(path)?.[1] ?? /^\/kept\/(\d+)$/.exec(path)?.[1]
const depth = (path: string) => (TABS.includes(path) ? 0 : path.split('/').length)
const layer = () => {
  let el = document.getElementById('flights')
  if (!el) {
    el = document.createElement('div')
    el.id = 'flights'
    el.style.cssText = 'position:fixed;inset:0;pointer-events:none;z-index:40'
    document.body.append(el)
  }
  return el
}
const coverOf = (id: string, root: ParentNode = document) =>
  [...root.querySelectorAll<HTMLElement>(`[data-cover="${id}"]`)].filter((e) => !e.closest('#flights') && inView(box(e))).sort((a, b) => box(b).width - box(a).width)[0]

/** Called just before the screen changes, with where it goes. */
export function leaving(from: string, to: string, back = false) {
  scrolled = scrollY
  places.set(from, scrollY)
  bars = TABS.includes(to) && TABS.includes(from)
  const a = TABS.indexOf(from)
  const b = TABS.indexOf(to)
  way = a >= 0 && b >= 0 ? (b > a ? 'left' : 'right') : back || depth(to) < depth(from) ? 'right' : 'left'
  cover?.el.remove()
  cover = null
  const id = bookIn(to) ?? bookIn(from)
  const reading = (p: string) => /^\/book\/\d+$/.test(p) || (/^\/book\/\d+\/chat$/.test(p) && innerWidth >= 1100)
  if (id && reading(from) && !to.startsWith('/book/' + id + '/k')) way = 'close'
  else if (id) {
    const el = coverOf(id)
    if (el) {
      way = reading(to) ? 'open' : 'fade'
      cover = lift(el, id)
    }
  }
  return (coming = back ? (places.get(to) ?? 0) : 0)
}

function lift(el: HTMLElement, id: string) {
  const from = box(el)
  const copy = el.cloneNode(true) as HTMLElement
  copy.removeAttribute('data-cover')
  const radius = getComputedStyle(el).borderRadius
  copy.style.cssText += `;position:absolute;margin:0;left:0;top:0;width:${from.width}px;height:${from.height}px;max-width:none;max-height:none;animation:none;transform-origin:0 0;will-change:transform;box-shadow:0 30px 60px -18px rgba(0,0,0,.7)`
  copy.style.transform = `translate(${from.left}px,${from.top}px)`
  layer().append(copy)
  el.style.visibility = 'hidden'
  return { id, from, el: copy, radius }
}

const D = { tab: 340, open: 860, close: 780, fly: 520 }

function pin(node: HTMLElement) {
  // It stays where it was on the glass while the next screen lies in the page.
  Object.assign(node.style, { position: 'fixed', inset: '0', overflow: 'hidden', pointerEvents: 'none' })
  const first = node.firstElementChild as HTMLElement | null
  if (first && scrolled) first.style.marginTop = -scrolled + 'px'
}

/** Put on a screen as `in:enter|global`. */
export function enter(node: HTMLElement): TransitionConfig {
  if (calm()) return { duration: 200, css: (t) => `opacity:${t}` }
  const book = node.classList.contains('book')
  if (way === 'open' && book && node.querySelector('article')) return opened(node)
  if (cover) land(node)
  if (way === 'close') return { duration: 520, easing: cubicOut, css: (t) => `opacity:${mix(0.3, 1, t)}` }
  if (way === 'fade' || book) return { delay: 90, duration: 300, easing: cubicOut, css: (t) => `opacity:${t}` }
  const x = way === 'left' ? 1 : -1
  // The title is the lead: it comes from farther away than what stands under it.
  node.querySelector('h1.title, h1')?.animate({ transform: [`translateX(${x * 34}px)`, 'none'] }, { duration: D.tab + 80, easing: OUT })
  return { duration: D.tab, easing: (t) => 1 - (1 - t) ** 4, css: (t, u) => `opacity:${clamp(t * 1.4)};transform:translateX(${x * 30 * u}px)` }
}

/** Put on a screen as `out:leave|global`. */
export function leave(node: HTMLElement): TransitionConfig | (() => TransitionConfig) {
  pin(node)
  if (calm()) return { duration: 120, css: (t) => `opacity:${t}` }
  if (way === 'close' && node.classList.contains('book')) return () => closed(node)
  if (way === 'open') return { duration: D.open, css: (_t, u) => `opacity:${1 - 0.7 * move(u)}` }
  if (way === 'fade' || node.classList.contains('book')) return { duration: 130, css: (t) => `opacity:${t}` }
  const x = way === 'left' ? -1 : 1
  return { duration: 170, easing: cubicOut, css: (t, u) => `opacity:${t};transform:translateX(${x * 26 * u}px)` }
}

/** The tabs belong to every tab's screen: only one set is ever seen. */
export function tabsOut(node: HTMLElement): TransitionConfig {
  if (bars || calm()) return { duration: 1, css: () => 'visibility:hidden' }
  const y = innerWidth < 900 ? 90 : -70
  return { duration: 260, css: (_t, u) => `opacity:${1 - u};transform:translateY(${y * u * u}px)` }
}
export function tabsIn(_node: HTMLElement): TransitionConfig {
  if (bars || calm()) return { duration: 0 }
  const y = innerWidth < 900 ? 90 : -70
  return { delay: 160, duration: 420, easing: (t) => 1 - (1 - t) ** 4, css: (t, u) => `opacity:${t};transform:translateY(${y * u}px)` }
}

// A book as an object: the page itself gets smaller, words and all, until it is the
// size of its cover, while the cover and a few leaves come round on the spine.
type Bound = { r: Box; c: Box; radius: number; at: (k: number) => { R: Box; C: Box; sx: number; sy: number } }

function bind(node: HTMLElement, r: Box, radius: number): Bound {
  const W = innerWidth
  const H = innerHeight
  const col = node.querySelector('article')?.getBoundingClientRect()
  const wide = col ? col.left + col.width / 2 : W / 2
  // The part of the glass that becomes the page: as tall and as narrow as the cover.
  let w = Math.min(W, Math.max((H * r.width) / r.height, (col?.width ?? W) + 40))
  let h = H
  if (W < 700) (w = W), (h = Math.min(H, (W * r.height) / r.width))
  const c = { left: Math.max(0, Math.min(W - w, wide - w / 2)), top: (H - h) * 0.4, width: w, height: h }
  const all = { left: 0, top: 0, width: W, height: H }
  const between = (a: Box, b: Box, k: number) => ({ left: mix(a.left, b.left, k), top: mix(a.top, b.top, k), width: mix(a.width, b.width, k), height: mix(a.height, b.height, k) })
  return {
    r,
    c,
    radius,
    at: (k) => {
      const R = between(r, all, k)
      const C = between(c, all, k)
      return { R, C, sx: R.width / C.width, sy: R.height / C.height }
    },
  }
}

// --seat is where the page starts on the glass, so one that is scrolled, or that
// grows while it opens, still lies where its book is.
const page = (b: Bound, k: number): Keyframe => {
  const { R, C, sx, sy } = b.at(k)
  const round = mix(b.radius, 0, k) / sx
  return {
    transformOrigin: '0 0',
    transform: `translate(${R.left - C.left * sx}px,calc(${R.top - C.top * sy}px - var(--seat) * ${1 - sy})) scale(${sx},${sy})`,
    clipPath: `inset(calc(${C.top}px - var(--seat)) ${innerWidth - C.left - C.width}px calc(100% - ${C.top + C.height}px + var(--seat)) ${C.left}px round ${round}px)`,
  }
}
const seat = (node: HTMLElement) => node.style.setProperty('--seat', node.offsetTop - (node.style.position === 'fixed' ? 0 : scrollY) + 'px')
const groundOf = (node: HTMLElement) => {
  const c = getComputedStyle(node).backgroundColor
  return c === 'rgba(0, 0, 0, 0)' ? '#000' : c
}

// The cover, the leaves behind it and the edges of the paper. Worked out
// beforehand, so it runs whatever the page is busy with.
function boards(node: HTMLElement, front: HTMLElement, b: Bound, ground: string, duration: number, at: (t: number) => { k: number; swing: (i: number) => number }) {
  const { r } = b
  const all = `position:absolute;left:0;top:0;width:${r.width}px;height:${r.height}px;border-radius:${b.radius}px;`
  const paper = `color-mix(in srgb,${ground} 87%,#d8c3ae)`
  const make = (css: string, inside?: HTMLElement) => {
    const el = document.createElement('div')
    el.style.cssText = css
    if (inside) el.append(inside)
    return el
  }
  const root = make(`${all}transform-origin:0 0;will-change:transform;perspective:${r.width * 5}px;perspective-origin:0 50%`)
  // Where the leaves meet the spine it is darker, and their edges show on the right.
  const edges = make(
    `${all}box-shadow:0 26px 50px -14px rgba(0,0,0,.75);background:linear-gradient(90deg,rgba(0,0,0,.5),rgba(0,0,0,.12) 7%,transparent 18%,transparent 96%,rgba(0,0,0,.22)),color-mix(in srgb,transparent 90%,#d8c3ae)`,
  )
  const spine = make(`${all}transform-style:preserve-3d`)
  const turning = 'transform-origin:0 50%;'
  const leaves = [0, 1, 2].map(() => make(`${all}${turning}background:linear-gradient(90deg,rgba(0,0,0,.42),transparent 22%),${paper}`))
  front.style.cssText += `;left:0;top:0;transform:none;box-shadow:none;backface-visibility:hidden;-webkit-backface-visibility:hidden`
  const inside = make(`${all}transform:rotateY(180deg);backface-visibility:hidden;-webkit-backface-visibility:hidden;background:linear-gradient(270deg,rgba(0,0,0,.45),transparent 20%),color-mix(in srgb,${ground} 74%,#b89c84)`)
  const board = make(`${all}${turning}transform-style:preserve-3d`, front)
  board.append(inside)
  spine.append(...leaves.toReversed(), board)
  root.append(edges, spine)
  layer().append(root)
  const steps = Array.from({ length: 61 }, (_, i) => at(i / 60))
  const how = { duration, fill: 'both' } as const
  // The page and its cover are moved by the same clock, or one runs ahead of the other.
  const sheet = node.animate(steps.map(({ k }) => page(b, k)), how)
  edges.animate(steps.map(({ k }) => ({ opacity: 1 - clamp((k - 0.35) / 0.5) })), how)
  ;[board, ...leaves].forEach((el, i) => el.animate(steps.map((s) => ({ transform: `rotateY(${-s.swing(i)}deg)` })), how))
  const done = root.animate(
    steps.map(({ k }) => {
      const { R } = b.at(k)
      return { transform: `translate(${R.left}px,${R.top}px) scale(${R.width / r.width},${R.height / r.height})` }
    }),
    how,
  ).finished
  return { root, sheet, done }
}

const AROUND = 'header, .docked, .topfade, .quiet'

function opened(node: HTMLElement): TransitionConfig {
  const c = cover!
  cover = null
  const b = bind(node, c.from, parseFloat(c.radius) || 4)
  const ground = groundOf(node)
  const k = (t: number) => move(clamp((t - 0.1) / 0.9))
  const around = [...node.querySelectorAll<HTMLElement>(AROUND)]
  for (const el of around) el.style.visibility = 'hidden'
  // What lies beside the page is uncovered as the page grows, and comes up with it.
  const beside = node.querySelector<HTMLElement>('aside')
  beside?.animate({ opacity: [0, 1] }, { duration: D.open * 0.62, delay: D.open * 0.38, easing: 'ease-out', fill: 'backwards' })
  for (const el of beside?.children ?? []) el.animate({ transform: ['translateX(70px)', 'none'] }, { duration: D.open * 0.75, delay: D.open * 0.4, easing: OUT, fill: 'backwards' })
  seat(node)
  const { root, sheet, done } = boards(node, c.el, b, ground, D.open, (t) => ({ k: k(t), swing: (i) => (176 - i * 3) * move(clamp((t - i * 0.055) / 0.66)) }))
  node.querySelector('article')?.classList.remove('in')
  const again = () => seat(node)
  addEventListener('scroll', again)
  Object.assign(node.style, { position: 'relative', zIndex: '20', minHeight: '100vh', background: ground })
  done.finally(() => {
    root.remove()
    sheet.cancel()
    Object.assign(node.style, { position: '', zIndex: '', minHeight: '', background: '' })
    removeEventListener('scroll', again)
    for (const el of around) {
      el.style.visibility = ''
      const y = el.matches('header') ? -12 : el.matches('.docked') ? 30 : 0
      // The bar is centered by its own transform, so it is moved apart from it.
      el.animate({ opacity: [0, 1], translate: [`0 ${y}px`, '0 0'] }, { duration: 420, easing: OUT, fill: 'backwards' })
    }
  })
  return { duration: D.open }
}

function closed(node: HTMLElement): TransitionConfig {
  // The cover is met where it will lie, not where the book was scrolled to.
  scrollTo(0, coming)
  const id = bookIn(location.pathname) ?? node.dataset.book ?? ''
  const target = coverOf(node.dataset.book ?? id, document.querySelector('#app') ?? document)
  if (!target || node.contains(target)) return { duration: 260, easing: cubicOut, css: (t, u) => `opacity:${t};transform:scale(${1 - 0.06 * u})` }
  const c = lift(target, id)
  const b = bind(node, c.from, parseFloat(c.radius) || 4)
  const ground = groundOf(node)
  Object.assign(node.style, { zIndex: '30', background: ground })
  for (const el of node.querySelectorAll<HTMLElement>(AROUND)) el.style.visibility = 'hidden'
  const beside = node.querySelector<HTMLElement>('aside')
  if (beside) {
    // It no longer sticks to the window, so it is held where it was.
    beside.style.translate = `0 ${-beside.getBoundingClientRect().top}px`
    beside.animate({ opacity: [1, 0] }, { duration: 200, easing: OUT, fill: 'forwards' })
  }
  seat(node)
  const k = (t: number) => 1 - move(clamp(t / 0.86))
  const { root, done } = boards(node, c.el, b, ground, D.close, (t) => ({ k: k(t), swing: (i) => (176 - i * 3) * (1 - move(clamp((t - 0.36 + i * 0.05) / 0.64))) }))
  done.finally(() => {
    // The page goes first, or it would show for a moment without its cover.
    node.style.visibility = 'hidden'
    target.style.visibility = ''
    root.remove()
  })
  return { duration: D.close + 40 }
}

// A cover that is on both screens flies from one place to the other.
function land(node: HTMLElement) {
  const c = cover!
  cover = null
  const target = coverOf(c.id, node)
  if (!target) return void c.el.animate({ opacity: [1, 0] }, { duration: 160, fill: 'forwards' }).finished.then(() => c.el.remove())
  const to = box(target)
  target.style.visibility = 'hidden'
  const s = to.width / c.from.width
  c.el.animate({ transform: [`translate(${c.from.left}px,${c.from.top}px) scale(1)`, `translate(${to.left}px,${to.top}px) scale(${s})`] }, { duration: D.fly, easing: MOVE, fill: 'forwards' }).finished.then(() => {
    target.style.visibility = ''
    c.el.remove()
  })
}

/** Words come into the light from the top down, as a page does when a lamp is brought near. */
export function arrive(el: HTMLElement, delay = 0) {
  if (calm()) return
  const h = innerHeight
  const mask = 'linear-gradient(175deg,#000 33%,rgba(0,0,0,.08) 60%,transparent 70%)'
  Object.assign(el.style, { maskImage: mask, maskSize: `100% ${h * 3}px`, maskRepeat: 'no-repeat' })
  const a = el.animate({ maskPosition: [`0 ${-h * 2.1}px`, `0 0px`], transform: ['translateY(22px)', 'none'] }, { duration: 1100, delay, easing: OUT, fill: 'backwards' })
  const clear = () => Object.assign(el.style, { maskImage: '', maskSize: '', maskRepeat: '' })
  a.finished.then(clear, clear)
}

// ---- Words -----------------------------------------------------------------

export type Word = { text: string; box: Box; size: number; color: string }

/** Where each word of `el` stands on the screen. */
export function wordsIn(els: Iterable<Element>): Word[] {
  const out: Word[] = []
  for (const el of els) {
    const walk = document.createTreeWalker(el, NodeFilter.SHOW_TEXT)
    const style = getComputedStyle(el)
    for (let n = walk.nextNode(); n; n = walk.nextNode())
      for (const m of (n.textContent ?? '').matchAll(/\S+/g)) {
        const range = document.createRange()
        range.setStart(n, m.index)
        range.setEnd(n, m.index + m[0].length)
        out.push({ text: m[0], box: box(range as unknown as Element), size: parseFloat(style.fontSize), color: style.color })
      }
  }
  return out
}

/** The words a selection covers. */
export function wordsAt(range: Range): Word[] {
  const top = range.commonAncestorContainer
  const out: Word[] = []
  const walk = document.createTreeWalker(top.nodeType === 3 ? top.parentNode! : top, NodeFilter.SHOW_TEXT)
  for (let n = walk.nextNode(); n; n = walk.nextNode()) {
    if (!range.intersectsNode(n)) continue
    const style = getComputedStyle(n.parentElement!)
    for (const m of (n.textContent ?? '').matchAll(/\S+/g)) {
      const word = document.createRange()
      word.setStart(n, m.index)
      word.setEnd(n, m.index + m[0].length)
      const before = word.compareBoundaryPoints(Range.START_TO_END, range) <= 0
      const after = word.compareBoundaryPoints(Range.END_TO_START, range) >= 0
      if (!before && !after) out.push({ text: m[0], box: box(word as unknown as Element), size: parseFloat(style.fontSize), color: style.color })
    }
  }
  return out
}

/** Which line each word is on, counted from the first. */
const lines = (tops: number[]) => {
  let line = 0
  return tops.map((t, i) => (i && Math.abs(t - tops[i - 1]) > 4 ? ++line : line))
}

/**
 * Moves words standing at their new place from where they were, or back there. So that they never
 * run over each other, a quote spreads along its line before it drops into it, and gathers only
 * after it has left. With `still`, a word that changes line fades across instead.
 */
export function fly(words: HTMLElement[], from: Word[], { duration = 680, back = false, still = false } = {}) {
  const at = words.map((el) => box(el))
  const was = lines(words.map((_, i) => (from[i] ?? from[from.length - 1]).box.top))
  const now = lines(at.map((b) => b.top))
  const N = 24
  return Promise.all(
    words.map((el, i) => {
      const f = from[i] ?? from[from.length - 1]
      const to = at[i]
      // By width: letters are drawn a little wider when small, and a word must fit its own gap.
      const s = f.text === el.textContent?.trim() ? f.box.width / to.width : f.box.height / to.height
      const x = f.box.left - to.left
      const y = f.box.top + f.box.height / 2 - to.top - (to.height * s) / 2
      const color = getComputedStyle(el).color
      const hops = still && was[i] !== now[i]
      const frames: Keyframe[] = []
      for (let n = 0; n <= N; n++) {
        // How far along the way to the far place, whichever way the word is going.
        const t = back ? n / N : 1 - n / N
        const across = still ? 1 - move(1 - t) : move(clamp(t / 0.72))
        const down = still ? across : move(clamp((t - 0.28) / 0.72))
        frames.push({
          transform: `translate(${x * across}px,${y * down}px) scale(${mix(1, s, across)})`,
          color: `color-mix(in srgb, ${f.color} ${across * 100}%, ${color})`,
          ...(hops ? { opacity: clamp(Math.abs(t - 0.5) * 5 - 1) } : {}),
        })
      }
      if (hops) for (const [n, k] of frames.entries()) k.transform = n / N < 0.5 ? `translate(${x}px,${y}px) scale(${s})` : 'none'
      return el.animate(frames, { duration, fill: 'both' }).finished
    }),
  )
}

/** Copies of words stream into a button: what was kept went there. */
export function keepInto(words: Word[], button: HTMLElement | null | undefined) {
  if (!button || calm()) return
  const to = box(button)
  const x = to.left + to.width / 2
  const y = to.top + to.height / 2
  const last = Math.min(150, words.length * 14)
  const time = 520
  words.forEach((w, i) => {
    // One moves across and one up, each at its own pace, which bends the path.
    const across = document.createElement('span')
    const up = document.createElement('span')
    up.className = 'lit'
    up.textContent = w.text
    across.style.cssText = `position:absolute;left:${w.box.left}px;top:${w.box.top}px;width:${w.box.width}px;will-change:transform`
    up.style.cssText = `display:block;font-size:${w.size}px;line-height:${w.box.height}px;color:#fff1e8;white-space:nowrap;transform-origin:50% 50%;will-change:transform,opacity`
    across.append(up)
    layer().append(across)
    const dx = x - w.box.left - w.box.width / 2
    const dy = y - w.box.top - w.box.height / 2
    const how = { duration: time, delay: words.length > 1 ? (i / (words.length - 1)) * last : 0, fill: 'both' } as const
    across.animate({ transform: ['none', `translateX(${dx}px)`] }, { ...how, easing: 'cubic-bezier(.6,.02,.7,.6)' })
    up.animate({ opacity: [1, 1, 0], offset: [0, 0.8, 1] }, how)
    up.animate({ scale: ['1', '.18'] }, { ...how, easing: 'cubic-bezier(.5,0,.8,.7)' })
    up.animate({ translate: ['0 0', `0 ${dy}px`] }, { ...how, easing: 'cubic-bezier(.3,.1,.3,1)' }).finished.then(() => across.remove())
  })
  // It takes the first of them in, and settles once the last is there.
  button.animate([{ transform: 'none' }, { transform: 'scale(1.14)', color: '#ffbe9e', offset: 0.3 }, { transform: 'none' }], { duration: 380 + last, delay: time * 0.82, easing: 'cubic-bezier(.3,.7,.3,1)' })
}

/** Ink runs under words just highlighted, one after the other. */
export function ink(els: HTMLElement[]) {
  if (calm()) return
  els.forEach((el, i) => el.animate({ textDecorationColor: ['transparent', getComputedStyle(el).textDecorationColor] }, { duration: 160, delay: i * 17, fill: 'backwards', easing: 'linear' }))
}

// ---- Menus -----------------------------------------------------------------

// A spring that passes its end by a hair, as an easing.
export const spring = (t: number) => 1 - Math.exp(-6.4 * t) * (Math.cos(7.2 * t) + 0.89 * Math.sin(7.2 * t))

type Course = { direction?: string }
/** Opens one way and closes the other: Svelte tells which only to a function that the transition returns. */
export const bothWays =
  <P>(f: (node: HTMLElement, params: P, way?: Course) => TransitionConfig) =>
  (node: HTMLElement, params?: P) =>
    ((way?: Course) => f(node, params as P, way)) as () => TransitionConfig

/** A panel grows out of `from` and closes back into it. */
export function grow(node: HTMLElement, { from }: { from: Box }, { direction }: Course = {}): TransitionConfig {
  if (calm()) return { duration: 140, css: (t) => `opacity:${t}` }
  const w = node.offsetWidth
  const h = node.offsetHeight
  const left = node.offsetLeft
  const top = node.offsetTop
  const a = { l: Math.max(0, from.left - left), t: Math.max(0, from.top - top), r: Math.max(0, left + w - from.left - from.width), b: Math.max(0, top + h - from.top - from.height) }
  const round = Math.min(from.width, from.height) / 2
  const end = parseFloat(getComputedStyle(node).borderRadius)
  const out = direction === 'out'
  const inner = [...node.children] as HTMLElement[]
  for (const el of inner)
    el.animate(out ? { opacity: [1, 0] } : { opacity: [0, 1], transform: ['translateY(-8px) scale(.97)', 'none'] }, { duration: out ? 110 : 280, delay: out ? 0 : 90, easing: OUT, fill: 'both' })
  const ox = ((from.left + from.width / 2 - left) / w) * 100
  const oy = ((from.top + from.height / 2 - top) / h) * 100
  return {
    duration: out ? 240 : 460,
    css: (t) => {
      const k = out ? cubicOut(t) : spring(t)
      const c = clamp(k)
      return `transform-origin:${ox}% ${oy}%;transform:scale(${1 + (k - c) * 0.5});opacity:${clamp(t * 6)};clip-path:inset(${mix(a.t, 0, c)}px ${mix(a.r, 0, c)}px ${mix(a.b, 0, c)}px ${mix(a.l, 0, c)}px round ${mix(round, end, c)}px)`
    },
  }
}

/** A panel at the bottom of a phone follows the finger down and goes, or comes back. */
export function drag(node: HTMLElement, close: () => void) {
  let y0 = 0
  let t0 = 0
  let by = 0
  let on = false
  const start = (e: TouchEvent) => {
    const at = e.target as Element
    // Not for a list opened from here, which lies over it.
    on = node.scrollTop <= 0 && !at.closest('input, textarea') && at.closest('dialog') === node.closest('dialog')
    y0 = e.touches[0].clientY
    t0 = e.timeStamp
    by = 0
  }
  const moved = (e: TouchEvent) => {
    if (!on) return
    by = e.touches[0].clientY - y0
    // Up, it gives a little, as a held sheet of paper would.
    if (by < 0) by = -Math.sqrt(-by) * 1.5
    if (by > 0 && e.cancelable) e.preventDefault()
    node.style.transform = `translateY(${by}px)`
  }
  const end = (e: TouchEvent) => {
    if (!on || !by) return
    on = false
    const speed = by / Math.max(1, e.timeStamp - t0)
    if (by > node.offsetHeight * 0.4 || (speed > 0.5 && by > 24)) return close()
    node.style.transform = ''
    node.animate({ transform: [`translateY(${by}px)`, 'none'] }, { duration: 420, easing: DRAWER })
  }
  node.addEventListener('touchstart', start, { passive: true })
  node.addEventListener('touchmove', moved, { passive: false })
  node.addEventListener('touchend', end)
}

/** Up from the bottom edge and back down through it, from wherever a finger left it. */
export function rise(node: HTMLElement, _p: unknown, { direction }: Course = {}): TransitionConfig {
  if (calm()) return { duration: 160, css: (t) => `opacity:${t}` }
  const at = new DOMMatrix(getComputedStyle(node).transform).m42
  const drawer = bezier(0.32, 0.72, 0, 1)
  return { duration: direction === 'out' ? 300 : 480, easing: drawer, css: (_t, u) => `transform:translateY(calc(${at}px + ${u * 104}%))` }
}

/** Sets words as large as the room around them allows, between --most and --least. */
export function fill(node: HTMLElement, _text: string) {
  const room = node.parentElement!
  const set = () => {
    const css = getComputedStyle(node)
    const tall = parseFloat(getComputedStyle(room).maxHeight)
    let low = Number(css.getPropertyValue('--least'))
    let high = Number(css.getPropertyValue('--most'))
    const fits = (px: number) => ((node.style.fontSize = `${px}px`), node.offsetHeight <= tall)
    Object.assign(node.style, { maxHeight: '', overflow: '', mask: '', webkitMask: '' })
    if (!fits(high)) while (high - low > 0.5) fits((low + high) / 2) ? (low = (low + high) / 2) : (high = (low + high) / 2)
    else low = high
    if (fits(low)) return
    // Too long even when small: whole lines, and the last one fades to say there is more.
    const line = parseFloat(getComputedStyle(node).lineHeight)
    const last = line + 4 // the tails of its letters
    const mask = `linear-gradient(#000 0 0) 0 0 / 100% calc(100% - ${last}px) no-repeat, linear-gradient(90deg, #000 55%, transparent) 0 100% / 100% ${last}px no-repeat`
    Object.assign(node.style, { maxHeight: `${Math.floor((tall - 4) / line) * line + 4}px`, overflow: 'hidden', mask, webkitMask: mask })
  }
  const seen = new ResizeObserver(set)
  seen.observe(room)
  document.fonts.ready.then(set)
  return { update: () => void Promise.resolve().then(set), destroy: () => seen.disconnect() }
}

/**
 * A panel beside the page comes in from the edge while the page moves over for it, and the
 * page moves back as it goes. One that takes the place of another only fades.
 */
export const aside = bothWays((node: HTMLElement, { alone }: { alone: () => boolean }, { direction }: Course = {}): TransitionConfig => {
  const out = direction === 'out'
  if (calm() || !alone()) return { duration: out ? 120 : 220, css: (t) => `opacity:${t}` }
  return { duration: out ? 300 : 460, easing: (t) => 1 - (1 - t) ** 4, css: (t, u) => `transform:translateX(${u * 100}%);opacity:${clamp(t * 2)}` }
})

/** Runs a change to the page and lets what is in `els` glide from where it was. */
export function glide(els: Iterable<HTMLElement>) {
  const was = [...els].map((el) => ({ el, left: el.getBoundingClientRect().left, width: el.getBoundingClientRect().width }))
  return () => {
    if (calm()) return
    for (const { el, left, width } of was) {
      const r = el.getBoundingClientRect()
      const x = left + width / 2 - r.left - r.width / 2
      if (Math.abs(x) > 1) el.animate({ translate: [`${x}px 0`, '0 0'] }, { duration: 460, easing: OUT })
    }
  }
}
