// Chapters kept on this device, to listen without a connection. Browsers allow
// this only over HTTPS or on the computer itself.
import { get, post } from './api'
import { at } from './base'
import type { Chapter, FullBook, Mark, Settings } from './types'

export const canSave = window.isSecureContext && 'serviceWorker' in navigator && 'caches' in window && 'indexedDB' in window

export type Saved = { key: string; book: number; n: number; first: number; count: number; sig: string; marks: Mark[]; blob: Blob }

type Entry = Omit<Saved, 'blob' | 'marks'> & { bytes: number }

/** What is on this device, without the audio itself. */
export const saved = $state({ list: [] as Entry[] })

/** The choices that change how a chapter sounds. */
export const signature = (s: Settings & Record<string, string | undefined>) =>
  [s.useService === 'yes' ? s.serviceVoice : (s.voice ?? 'af_heart'), s.expressiveness, s.cast, s.sound, s.sound ? s.soundLevel : ''].map((v) => v ?? '').join('|')

const done = <T>(r: IDBRequest<T>) =>
  new Promise<T>((ok, no) => {
    r.onsuccess = () => ok(r.result)
    r.onerror = () => no(r.error)
  })

async function store(mode: IDBTransactionMode) {
  const open = indexedDB.open('atrilo', 1)
  open.onupgradeneeded = () => open.result.createObjectStore('chapters', { keyPath: 'key' })
  return (await done(open)).transaction('chapters', mode).objectStore('chapters')
}

async function reload() {
  const all: Saved[] = await done((await store('readonly')).getAll())
  saved.list = all.map(({ blob, marks, ...rest }) => ({ ...rest, bytes: blob.size }))
}

export function start() {
  if (!canSave) return
  navigator.serviceWorker.register(at('/sw.js'), { scope: at('/') }).catch(() => {})
  reload().catch(() => {})
}

/** The saved chapter holding a block, if there is one. */
export const holding = (book: number, block: number) => saved.list.find((s) => s.book === book && block >= s.first && block < s.first + s.count)

export const load = async (key: string): Promise<Saved | undefined> => done((await store('readonly')).get(key))

/** Forgets everything, for signing out. */
export async function clear() {
  if (!canSave) return
  saved.list = []
  await caches.delete('atrilo')
  await done((await store('readwrite')).clear())
}

export async function remove(book: number) {
  const s = await store('readwrite')
  await Promise.all(saved.list.filter((c) => c.book === book).map((c) => done(s.delete(c.key))))
  await reload()
}

const pause = (ms: number) => new Promise((ok) => setTimeout(ok, ms))

/** Makes and keeps chapters one at a time. */
export async function save(book: FullBook, chapters: Chapter[], settings: Settings & Record<string, string | undefined>, progress: (done: number) => void) {
  await keep(book, chapters)
  const sig = signature(settings)
  for (const [i, c] of chapters.entries()) {
    progress(i)
    const key = `${book.id}/${c.n}`
    if (saved.list.some((s) => s.key === key && s.sig === sig)) continue
    const { id } = await post<{ id: string }>(`/books/${book.id}/chapters/${c.n}/save`, { sound: settings.sound ?? '' })
    const marks: Mark[] = []
    for (;;) {
      const res = await get<{ marks: Mark[] | null; done: boolean; error?: string }>(`/play/${id}/marks?from=${marks.length}`)
      marks.push(...(res.marks ?? []))
      if (res.error) throw new Error(res.error)
      if (res.done) break
      await pause(1500)
    }
    const audio = await fetch(at(`/api/play/${id}/save.m4a`))
    if (!audio.ok) throw new Error('That chapter did not arrive. Try again.')
    const entry: Saved = { key, book: book.id, n: c.n, first: c.first, count: c.count, sig, marks, blob: await audio.blob() }
    await done((await store('readwrite')).put(entry))
    await reload()
  }
}

/** Keeps the app itself and the pages of these chapters. */
async function keep(book: FullBook, chapters: Chapter[]) {
  // Ask the browser not to drop it all when space runs short.
  navigator.storage?.persist?.().catch(() => {})
  await navigator.serviceWorker.ready
  const cache = await caches.open('atrilo')
  const loaded = performance.getEntriesByType('resource').map((r) => new URL(r.name)).filter((u) => u.origin === location.origin && u.pathname.includes('/assets/'))
  const paths = ['/state', '/settings', '/books', '/kept', '/days', `/books/${book.id}`, `/books/${book.id}/reading`, ...chapters.map((c) => `/books/${book.id}/chapters/${c.n}`)]
  if (book.cover) paths.push(`/books/${book.id}/cover`, `/books/${book.id}/cover/tiny`)
  await cache.addAll([at('/'), ...new Set(loaded.map((u) => u.pathname)), ...paths.map((p) => at('/api' + p))])
}
