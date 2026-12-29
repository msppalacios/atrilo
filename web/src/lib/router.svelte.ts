import { base } from './base'

const here = () => (location.pathname.startsWith(base) ? location.pathname.slice(base.length) : location.pathname) || '/'

export const route = $state({ path: here(), hash: location.hash })

const sync = () => {
  route.path = here()
  route.hash = location.hash
}
addEventListener('popstate', sync)

export function go(to: string, replace = false) {
  if (to === here() + location.hash) return
  const move = () => {
    history[replace ? 'replaceState' : 'pushState']({ inApp: true }, '', base + to)
    sync()
    scrollTo(0, 0)
  }
  move()
}

export function back(fallback = '/') {
  if (history.state?.inApp) history.back()
  else go(fallback, true)
}
