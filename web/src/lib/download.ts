// Long transfers, with how far they have got.
import { ApiError, get, post } from './api'
import { at } from './base'
import { signedOut } from './app.svelte'

export type Amount = { done: number; total: number }

export const percent = (a: Amount) => (a.total ? `${Math.min(99, Math.floor((100 * a.done) / a.total))}%` : '')

let coming: Promise<void> | undefined
/** Settles once the voice being fetched, if there is one, is here or has failed. */
export const fetched = () => coming ?? Promise.resolve()

/** Fetches a built-in voice onto the server, saying how far it is. */
export async function downloadVoice(voice: string, progress: (a: Amount) => void) {
  const timer = setInterval(() => get<Amount>('/voices/download').then(progress, () => {}), 500)
  const getting = post<void>('/voices/download', { voice })
  const over = (coming = getting.catch(() => {}))
  try {
    await getting
  } finally {
    clearInterval(timer)
    if (coming === over) coming = undefined
  }
}

/** Sends a file, saying how much of it has gone. */
export function upload<T>(path: string, file: Blob, progress: (a: Amount) => void) {
  return new Promise<T>((resolve, reject) => {
    const x = new XMLHttpRequest()
    x.open('POST', at('/api') + path)
    x.upload.onprogress = (e) => e.lengthComputable && progress({ done: e.loaded, total: e.total })
    x.onerror = () => reject(new ApiError(0, 'Atrilo cannot be reached.'))
    x.onload = () => {
      let body: any
      try {
        body = JSON.parse(x.responseText)
      } catch {}
      if (x.status >= 200 && x.status < 300) return resolve(body as T)
      if (x.status === 401) signedOut()
      reject(new ApiError(x.status, body?.error ?? `That did not work (${x.status}).`))
    }
    x.send(file)
  })
}
