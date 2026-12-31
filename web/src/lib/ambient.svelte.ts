// A soundscape on its own: the recording's end crossfades into its own start.
// Under a narrator the server mixes it into the voice instead.
import { at } from './base'

const FADE: Record<string, number> = { shore: 10, rain: 10, drift: 15, hush: 15, lamp: 15 }
const decks = [new Audio(), new Audio()]
let on = 0
let id = ''
/** The soundscape heard on its own, or ''. */
export const alone = $state({ id: '' })
let turn = 0
let timer: ReturnType<typeof setInterval> | undefined
// How loud it is on its own. The usual level is 70 of 100.
let full = 0.6
export function level(of100: number) {
  full = Math.pow(Math.min(100, Math.max(0, of100)) / 100, 1.5)
  if (!id) return
  clearInterval(Number(decks[on].dataset.ramp))
  decks[on].volume = full
}

function ramp(a: HTMLAudioElement, to: number, seconds: number) {
  clearInterval(Number(a.dataset.ramp))
  const from = a.volume
  const start = performance.now()
  a.dataset.ramp = String(
    setInterval(() => {
      const k = Math.min(1, (performance.now() - start) / (seconds * 1000))
      a.volume = from + (to - from) * Math.sin((k * Math.PI) / 2)
      if (k < 1) return
      clearInterval(Number(a.dataset.ramp))
      if (!to) a.pause()
    }, 100),
  )
}

function begin(deck: HTMLAudioElement, fade: number) {
  deck.src = at(`/api/sounds/${id}`)
  deck.volume = 0
  return deck.play().then(() => ramp(deck, full, fade))
}

/** Starts a soundscape. Call it from a tap: phones allow sound no other way. */
export async function ambient(sound: string) {
  if (sound === id) return
  quiet()
  id = sound
  const mine = ++turn
  on = 1 - on
  alone.id = id
  timer = setInterval(() => {
    const deck = decks[on]
    if (deck.duration - deck.currentTime > FADE[id]) return
    ramp(deck, 0, FADE[id])
    on = 1 - on
    begin(decks[on], FADE[id]).catch(() => quiet())
  }, 500)
  await begin(decks[on], 1.5).catch((e) => {
    if (mine !== turn || !id) return
    quiet()
    throw new Error('This soundscape cannot be played here.')
  })
}

// The system can take a sound away. Then it is off, and one press brings it back.
for (const deck of decks) deck.addEventListener('error', () => id && deck === decks[on] && quiet())

/** Stops it: at once, or over some seconds to let a voice take its place. */
export function quiet(over = 0) {
  if (!id) return
  clearInterval(timer)
  for (const deck of decks) {
    clearInterval(Number(deck.dataset.ramp))
    if (over && !deck.paused) ramp(deck, 0, over)
    else deck.pause()
  }
  id = ''
  alone.id = ''
}
