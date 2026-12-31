import { tick } from 'svelte'
import { base } from './base'

const here = () => (location.pathname.startsWith(base) ? location.pathname.slice(base.length) : location.pathname) || '/'

export const route = $state({ path: here(), hash: location.hash })

const sync = () => {
  route.path = here()
  route.hash = location.hash
}
// What fades when the screen changes: all of it but the tabs, or, between two
// parts of Settings, only the part beside the list.
const SCREEN = '#app > :not(nav, .fade, [role=status], dialog)'
const PART = '.settings > main'
const inSettings = () => route.path.startsWith('/settings')
// The reading, the chat and what is kept of one book are one screen.
const place = (path: string) => /^\/book\/\d+(?!.*\/finished)/.exec(path)?.[0] ?? path

function fade(which: string, from: number, to: number, ms: number) {
  return [...document.querySelectorAll(which)].map((el) => el.animate({ opacity: [from, to] }, { duration: ms, easing: 'cubic-bezier(.23,1,.32,1)', fill: to ? 'none' : 'forwards' }))
}

// The old screen fades out, then the new one in. Not with the browser's view
// transitions: they take a picture of the page, and WebKit can stand still for
// 15 seconds taking one of a canvas drawn with WebGL.
async function change(move: () => void) {
  if (place(route.path) === place(here())) return move()
  const within = inSettings() && here().startsWith('/settings') && document.querySelector(PART)
  return swap(within ? PART : SCREEN, move)
}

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
addEventListener('popstate', (e) => (e.hasUAVisualTransition ? sync() : change(sync)))

export function go(to: string, replace = false) {
  if (to === here() + location.hash) return
  // The entry is made while the click is still being handled: browsers may skip
  // over entries a page adds later on its own.
  history[replace ? 'replaceState' : 'pushState']({ inApp: true }, '', base + to)
  change(() => {
    sync()
    scrollTo(0, 0)
  })
}

export function back(fallback = '/') {
  if (!history.state?.inApp) return go(fallback, true)
  const from = location.href
  history.back()
  // Where going back through history does nothing, go there directly.
  setTimeout(() => location.href === from && go(fallback, true), 350)
}
