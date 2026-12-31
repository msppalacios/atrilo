// How panels move: a menu grows out of its button and closes back into it, a sheet
// comes up from the edge of a phone and follows the finger down. Only transform,
// opacity and clip-path move.
import { cubicOut } from 'svelte/easing'
import type { TransitionConfig } from 'svelte/transition'

export const OUT = 'cubic-bezier(.23,1,.32,1)'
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
type Box = { left: number; top: number; width: number; height: number }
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
