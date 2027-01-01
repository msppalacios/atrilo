import { get, put } from './api'
import { at } from './base'
import { clear } from './offline.svelte'
import { say } from './toast.svelte'
import type { Book, Settings, State, Usage, User } from './types'

export const app = $state({
  ready: false,
  setup: false,
  version: '',
  /** What holds the library: a desktop app on a Mac or a Linux computer, or '' for a server. */
  host: '' as State['host'],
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
  app.host = s.host
  app.user = s.user ?? null
  if (app.user) app.settings = await get<Settings>('/settings')
  app.ready = true
  if (app.user && app.settings.warnNear !== 'no') warnNear().catch(() => {})
}

// Says so once, on opening, when a key has little left.
async function warnNear() {
  const { plans } = await get<Usage>('/usage')
  const near = plans.find((p) => p.used >= p.limit * 0.8)
  if (near) say(`${near.used >= near.limit ? 'A service has used up its limit' : 'A service has used 80% of its limit'}. See Settings, Models.`, 6000)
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
