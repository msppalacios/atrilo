export const route = $state({ path: location.pathname, hash: location.hash })

const sync = () => {
  route.path = location.pathname
  route.hash = location.hash
}
addEventListener('popstate', sync)

export function go(to: string, replace = false) {
  if (to === location.pathname + location.hash) return
  const move = () => {
    history[replace ? 'replaceState' : 'pushState']({ inApp: true }, '', to)
    sync()
    scrollTo(0, 0)
  }
  move()
}

export function back(fallback = '/') {
  if (history.state?.inApp) history.back()
  else go(fallback, true)
}
