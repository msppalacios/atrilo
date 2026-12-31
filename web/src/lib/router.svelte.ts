import { tick } from 'svelte'
import { base } from './base'
import { leaving } from './motion'

const here = () => (location.pathname.startsWith(base) ? location.pathname.slice(base.length) : location.pathname) || '/'

export const route = $state({ path: here(), hash: location.hash })

const sync = () => {
  route.path = here()
  route.hash = location.hash
}
// Between two parts of Settings only the part beside the list changes.
const PART = '.settings > main'
const inSettings = () => route.path.startsWith('/settings')
// The reading, the chat and what is kept of one book are one screen.
const place = (path: string) => /^\/book\/\d+(?!.*\/finished)/.exec(path)?.[0] ?? path


// The old screen fades out, then the new one in. Not with the browser's view
// transitions: they take a picture of the page, and WebKit can stand still for
// 15 seconds taking one of a canvas drawn with WebGL.
// Screens that carry their own way in and out (see motion.ts). The two overlap,
// and both are the real thing: no picture of the page is taken.
async function change(move: () => void, back = false) {
  const from = route.path
  if (place(from) === place(here())) return move()
  const within = inSettings() && here().startsWith('/settings') && document.querySelector(PART)
  if (!within) {
    const at = leaving(from, here(), back)
    move()
    await tick()
    scrollTo(0, at)
    return
  }
  const deeper = here().split('/').length >= from.split('/').length
  const slide = innerWidth < 900 && !matchMedia('(prefers-reduced-motion: reduce)').matches ? (deeper ? 1 : -1) * 28 : 0
  const part = document.querySelector<HTMLElement>(PART)!
  const gone = part.animate({ opacity: [1, 0], transform: ['none', `translateX(${-slide}px)`] }, { duration: 110, easing: 'ease-out', fill: 'forwards' })
  await new Promise((done) => setTimeout(done, 110))
  move()
  await tick()
  gone.cancel()
  document.querySelector(PART)?.animate({ opacity: [0, 1], transform: [`translateX(${slide}px)`, 'none'] }, { duration: 320, easing: 'cubic-bezier(.23,1,.32,1)' })
}

const fade = (which: string, from: number, to: number, ms: number) =>
  [...document.querySelectorAll(which)].map((el) => el.animate({ opacity: [from, to] }, { duration: ms, easing: 'ease-out', fill: 'forwards' }))

/** Fades part of the page out, changes it, and fades it in. The last change asked for wins. */
export async function swap(which: string, move: () => void, moved?: () => void) {
  const gone = fade(which, 1, 0, 90)
  // A page out of sight does not animate, so this does not wait for the animation.
  await new Promise((done) => setTimeout(done, 90))
  move()
  await tick()
  moved?.()
  gone.forEach((a) => a.cancel())
  fade(which, 0, 1, 220)
}

// A swipe back that the browser has already animated is not animated again.
addEventListener('popstate', (e) => (e.hasUAVisualTransition ? sync() : change(sync, true)))

const TABBED = ['/chats', '/kept', '/sounds']

export function go(to: string, replace = false) {
  if (to === here() + location.hash) return
  // The entry is made while the click is still being handled: browsers may skip
  // over entries a page adds later on its own.
  history[replace ? 'replaceState' : 'pushState']({ inApp: true }, '', base + to)
  change(sync, to === '/' || TABBED.includes(to))
}

export function back(fallback = '/') {
  if (!history.state?.inApp) return go(fallback, true)
  const from = location.href
  history.back()
  // Where going back through history does nothing, go there directly.
  setTimeout(() => location.href === from && go(fallback, true), 350)
}
