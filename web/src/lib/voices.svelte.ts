// The built-in voices: a sentence of each to hear, and getting one.
import times from '../assets/voices/times.json'
import { app } from './app.svelte'
import { downloadVoice, type Amount } from './download'
import { player } from './player.svelte'

const clips = import.meta.glob<string>('../assets/voices/*.mp3', { eager: true, query: '?url', import: 'default' })
const sample = new Audio()
let frame = 0

/** What the clips say. */
export const SENTENCE = 'Call me Ishmael. Some years ago, never mind how long precisely.'.split(' ')

export const voices = $state({
  /** The voice whose sentence is heard, and the word it is at. */
  heard: '',
  word: -1,
  /** The voice being downloaded, and how far it is. */
  getting: '',
  amount: { done: 0, total: 0 } as Amount,
})

export function hush() {
  sample.pause()
  cancelAnimationFrame(frame)
  voices.heard = ''
  voices.word = -1
}

/** Plays a voice's sentence, which comes with Atrilo: nothing is downloaded. */
export function hear(id: string) {
  const clip = clips[`../assets/voices/${id}.mp3`]
  if (!clip || player.playing || player.loading) return
  hush()
  sample.src = clip
  sample.playbackRate = Number(app.settings.speed ?? '1')
  const words = (times as Record<string, { s: number; e: number }[]>)[id]
  voices.heard = id
  const follow = () => {
    if (sample.paused) return hush()
    voices.word = words.findLastIndex((w) => w.s <= sample.currentTime)
    frame = requestAnimationFrame(follow)
  }
  sample.play().then(follow, () => voices.heard === id && hush())
}

/** Downloads a voice. Only ever from a button that says so. */
export async function fetchVoice(id: string) {
  if (voices.getting) return
  voices.getting = id
  voices.amount = { done: 0, total: 0 }
  try {
    await downloadVoice(id, (a) => (voices.amount = a))
  } finally {
    voices.getting = ''
  }
}
