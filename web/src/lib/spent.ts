// Seconds really spent reading or listening, sent along with each saved place.
let seconds = 0
let last = 0

/** Called again and again while sound is heard: counts the time between calls. */
export function heard() {
  const now = performance.now()
  // A longer gap was not listening: the computer slept, or the sound had stopped.
  if (now - last < 2000) seconds += (now - last) / 1000
  last = now
}

/** Another second on a page. */
export const read = () => void (seconds += 1)

/** The whole seconds not yet sent. */
export function take() {
  const whole = Math.floor(seconds)
  seconds -= whole
  return whole
}
/** Puts back what could not be sent. */
export const untake = (n: number) => void (seconds += n)
