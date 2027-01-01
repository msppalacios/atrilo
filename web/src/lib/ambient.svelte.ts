// A soundscape on its own. The library sends it as one long recording that
// never comes to a join, so nothing here has to keep it going.
// Under a narrator the server mixes it into the voice instead.
import { at } from './base'

const deck = new Audio()
let id = ''
/** The soundscape heard on its own, or ''. And whether it was paused: then the
 * choice stands, and neither the voice nor the player bring it back unasked. */
export const alone = $state({ id: '', off: false })
let turn = 0
let ramping: ReturnType<typeof setInterval> | undefined
// An iPhone does not let a page set the volume. There the library sends the
// recording as loud as it was asked for.
deck.volume = 0.5
const fixed = deck.volume !== 0.5
// How loud it is on its own. The usual level is 70 of 100.
let wanted = 70
const full = () => Math.pow(wanted / 100, 1.5)
const source = () => at(`/api/sounds/${id}`) + (fixed ? `?level=${wanted}` : '')

/** Sets how loud it is. While it is still being dragged, `done` is false. */
export function level(of100: number, done = true) {
  wanted = Math.min(100, Math.max(0, Math.round(of100)))
  if (!id) return
  if (!fixed) {
    clearInterval(ramping)
    deck.volume = full()
  } else if (done && !deck.src.endsWith(source())) {
    const place = deck.currentTime
    deck.src = source()
    deck.currentTime = place
    deck.play().catch(() => quiet())
  }
}

function ramp(to: number, seconds: number) {
  clearInterval(ramping)
  const from = deck.volume
  const start = performance.now()
  ramping = setInterval(() => {
    const k = Math.min(1, (performance.now() - start) / (seconds * 1000))
    deck.volume = from + (to - from) * Math.sin((k * Math.PI) / 2)
    if (k < 1) return
    clearInterval(ramping)
    if (!to) deck.pause()
  }, 50)
}

/** Starts a soundscape. Call it from a tap: phones allow sound no other way. */
export async function ambient(sound: string) {
  alone.off = false
  if (sound === id) return
  const mine = ++turn
  id = alone.id = sound
  clearInterval(ramping)
  deck.src = source()
  if (!fixed) deck.volume = 0
  try {
    await deck.play()
    if (mine === turn && !fixed) ramp(full(), 1.5)
  } catch {
    // Another was chosen, or it was stopped, before this one was heard.
    if (mine !== turn) return
    quiet()
    throw new Error('This soundscape did not start. Try again.')
  }
}

// The system can take a sound away. Then it is off, and one press brings it back.
deck.addEventListener('error', () => id && quiet())
deck.addEventListener('ended', () => quiet())

/** Stops it: at once, or over some seconds to let a voice take its place. */
export function quiet(over = 0) {
  if (!id) return
  turn++
  id = alone.id = ''
  if (over && !deck.paused && !fixed) ramp(0, over)
  else {
    clearInterval(ramping)
    deck.pause()
  }
}
