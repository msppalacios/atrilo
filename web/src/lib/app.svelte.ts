import { get, put } from './api'
import { at } from './base'
import { clear } from './offline.svelte'
import type { Book, Settings, State, User } from './types'

export const app = $state({
  ready: false,
  setup: false,
  version: '',
  user: null as User | null,
  settings: {} as Settings,
  books: null as Book[] | null,
  /** Covers changed since the app was opened, so their pictures are asked for again. */
  covers: {} as Record<number, number>,
})

export const coverURL = (id: number) => at(`/api/books/${id}/cover`) + (app.covers[id] ? `?v=${app.covers[id]}` : '')

export async function boot() {
  const s = await get<State>('/state')
  app.setup = s.setup
  app.version = s.version
  app.user = s.user ?? null
  if (app.user) app.settings = await get<Settings>('/settings')
  app.ready = true
}

export function signedOut() {
  clear().catch(() => {})
  app.user = null
  app.books = null
  app.settings = {}
}

export async function loadBooks() {
  app.books = await get<Book[]>('/books')
  return app.books
}

export async function set(values: Settings) {
  Object.assign(app.settings, values)
  await put('/settings', values)
}

/** What the person wants: listening, chat, both or neither. */
export const wants = {
  get voice() {
    return !['chat', 'neither'].includes(app.settings.talking ?? '')
  },
  get chat() {
    return !['voice', 'neither'].includes(app.settings.talking ?? '')
  },
}
