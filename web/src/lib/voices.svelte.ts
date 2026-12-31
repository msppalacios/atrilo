// A sentence of each voice to hear, and getting the built-in ones.
import { app } from './app.svelte'
import { at } from './base'
import { downloadVoice, type Amount } from './download'
import { pause, player } from './player.svelte'
import { oops } from './toast.svelte'
import type { Voices } from './types'

const clips = import.meta.glob<string>('../assets/voices/*.mp3', { eager: true, query: '?url', import: 'default' })
const sample = new Audio()

/** A name as people write it: services send "luna", or "aura-2-luna-en". */
export const title = (name: string) => (name === name.toLowerCase() ? name.replace(/(^|[\s_-])\p{L}/gu, (c) => c.toUpperCase()) : name)

/** Voices put out of sight: left out of every list, and never given to a character. */
export function hidden(set: Record<string, string | undefined>): string[] {
  try {
    return JSON.parse(set.hiddenVoices ?? '[]')
  } catch {
    return []
  }
}

/** The voice these settings choose, and whether it is one of the service's. */
export function chosenVoice(set: Record<string, string | undefined>, data?: Voices | null) {
  const service = set.useService === 'yes' && !!set.serviceVoice && (!data || !!data.service)
  const id = service ? set.serviceVoice! : (set.voice ?? 'af_heart')
  const name = service ? title(data?.serviceVoices?.find((v) => v.id === id)?.name ?? id) : id.slice(3, 4).toUpperCase() + id.slice(4)
  return { id, service, name }
}

export const voices = $state({
  /** The voice whose sentence is heard, and the one still on its way. */
  heard: '',
  waiting: '',
  /** The voice being downloaded, and how far it is. */
  getting: '',
  amount: { done: 0, total: 0 } as Amount,
})

export function hush() {
  sample.pause()
  voices.heard = voices.waiting = ''
}
sample.addEventListener('ended', hush)
/** How long the sentence being heard takes, in seconds. */
export const lasts = () => (sample.duration || 5) / (sample.playbackRate || 1)
/** What the built-in voices say. */
export const SENTENCE = 'Call me Ishmael. Some years ago, never mind how long precisely.'

/** Plays a voice's sentence. The built-in ones come with Atrilo, so nothing is
 * downloaded; a service makes its own once. quietly leaves a book that is being
 * read alone: the new voice is about to be heard there. */
export function hear(id: string, service = false, quietly = false) {
  const clip = service ? at(`/api/voices/hear?voice=${encodeURIComponent(id)}`) : clips[`../assets/voices/${id}.mp3`]
  if (!clip || (quietly && (player.playing || player.loading))) return
  pause()
  hush()
  voices.waiting = id
  sample.src = clip
  sample.playbackRate = Number(app.settings.speed ?? '1')
  sample.play().then(
    () => voices.waiting === id && ((voices.waiting = ''), (voices.heard = id)),
    (e) => {
      if (voices.waiting !== id) return
      hush()
      // The library says what the service answered; the page only sees no sound.
      if (service && e.name !== 'AbortError') fetch(clip).then(async (r) => oops(r.ok ? 'That voice cannot be played here.' : ((await r.json()).error ?? 'That voice did not answer.'))).catch(oops)
    },
  )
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
