// A soundscape on its own: the recording's end crossfades into its own start.
// Under a narrator the server mixes it into the voice instead.
import { at } from './base'

const FADE: Record<string, number> = { shore: 10, rain: 10, drift: 15, hush: 15, lamp: 15 }
const decks = [new Audio(), new Audio()]
let on = 0
let id = ''
let changed: (id: string) => void = () => {}
let timer: ReturnType<typeof setInterval> | undefined
// How loud it is on its own. The usual level is 70 of 100.
let full = 0.6
export function level(of100: number) {
  full = Math.pow(Math.min(100, Math.max(0, of100)) / 100, 1.5)
  if (!id) return
  clearInterval(Number(decks[on].dataset.ramp))
  decks[on].volume = full
}

/** Told which soundscape is heard on its own, or ''. */
export const onAmbient = (f: (id: string) => void) => {
  changed = f
  f(id)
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
  on = 1 - on
  changed(id)
  timer = setInterval(() => {
    const deck = decks[on]
    if (deck.duration - deck.currentTime > FADE[id]) return
    ramp(deck, 0, FADE[id])
    on = 1 - on
    begin(decks[on], FADE[id]).catch(quiet)
  }, 500)
  await begin(decks[on], 1.5).catch((e) => {
    if (e.name === 'AbortError' || id !== sound) return
    quiet()
    throw new Error('This soundscape cannot be played here.')
  })
}

export function quiet() {
  clearInterval(timer)
  for (const deck of decks) {
    clearInterval(Number(deck.dataset.ramp))
    deck.pause()
  }
  id = ''
  changed(id)
}
