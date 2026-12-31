// A number that runs to its value, on its own clock.
import { calm } from './motion'

export function run(to: number, from: number, set: (n: number) => void, duration = 900) {
  if (calm() || to === from) return set(to), () => {}
  let frame = 0
  const start = performance.now()
  const loop = (now: number) => {
    const t = Math.min(1, Math.max(0, (now - start) / duration))
    set(from + (to - from) * (1 - (1 - t) ** 4))
    if (t < 1) frame = requestAnimationFrame(loop)
  }
  frame = requestAnimationFrame(loop)
  return () => cancelAnimationFrame(frame)
}
