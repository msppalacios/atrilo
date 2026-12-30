import { tick } from 'svelte'
import { base } from './base'

const here = () => (location.pathname.startsWith(base) ? location.pathname.slice(base.length) : location.pathname) || '/'

export const route = $state({ path: here(), hash: location.hash })

const sync = () => {
  route.path = here()
  route.hash = location.hash
}
// The old screen fades into the new one, where the browser can do that.
function change(move: () => void) {
  if (!document.startViewTransition) return move()
  document.startViewTransition(async () => {
    move()
    await tick()
  })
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
