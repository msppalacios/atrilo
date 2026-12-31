// Books on their way in: a queue that goes on whichever screen is open.
import { ApiError, put } from './api'
import { app, loadBooks } from './app.svelte'
import { percent, upload } from './download'
import { oops } from './toast.svelte'
import type { Book } from './types'

type Match = { id: number; title: string }
export type Item = {
  key: number
  file: File
  state: 'waiting' | 'sending' | 'adding' | 'done' | 'had' | 'failed'
  how: string // how much has been sent, or why it failed
  book?: Book
  /** The book this is the recording of, until someone says whether they belong together. */
  match?: Match
}

export const queue = $state({ items: [] as Item[] })
const over = (i: Item) => ['done', 'had', 'failed'].includes(i.state)

// The server takes in one book at a time. While it does, the next is sent.
const AT_ONCE = 2
let keys = 0
let working = 0
let refreshed = 0
let later: ReturnType<typeof setTimeout> | undefined

// New books show up as they come, without asking for the list after each.
function refresh() {
  clearTimeout(later)
  later = setTimeout(() => ((refreshed = Date.now()), loadBooks().catch(() => {})), Math.max(0, 1500 - (Date.now() - refreshed)))
}

/** Adds files to the queue. `each` is told about every book that comes of them. */
export function add(files: File[], each?: (b: Book, match?: Match) => void) {
  // One round is over: the next starts its own list.
  if (queue.items.every(over)) queue.items = []
  for (const file of files.toSorted((a, b) => a.name.localeCompare(b.name, undefined, { numeric: true }))) {
    const fits = /\.(epub|pdf|mp3|m4a|m4b|zip)$/i.test(file.name)
    queue.items.push({ key: ++keys, file, state: fits ? 'waiting' : 'failed', how: fits ? '' : 'Not an EPUB, PDF, MP3 or M4B' })
  }
  told.push({ from: keys - files.length, to: keys, each })
  work()
}
const told: { from: number; to: number; each?: (b: Book, match?: Match) => void }[] = []

function work() {
  while (working < AT_ONCE) {
    const next = queue.items.find((i) => i.state === 'waiting')
    if (!next) return
    working++
    send(next).finally(() => {
      working--
      work()
    })
  }
}

async function send(item: Item) {
  item.state = 'sending'
  item.how = ''
  const had = new Set((app.books ?? []).map((b) => b.id))
  try {
    const got = await upload<Book & { match?: Match }>('/books?name=' + encodeURIComponent(item.file.name), item.file, (a) => {
      if (a.done < a.total) item.how = percent(a)
      else item.state = 'adding'
    })
    item.book = got
    item.match = got.match
    item.state = had.has(got.id) ? 'had' : 'done'
    refresh()
    told.find((t) => item.key > t.from && item.key <= t.to)?.each?.(got, got.match)
  } catch (e) {
    item.state = 'failed'
    item.how = e instanceof ApiError || e instanceof Error ? e.message : String(e)
  }
}

export function again(item: Item) {
  item.state = 'waiting'
  work()
}

/** Puts a recording together with its book. */
export async function join(item: Item) {
  await put(`/books/${item.match!.id}/recording`, { audio: item.book!.id }).then(() => (item.match = undefined), oops)
  refresh()
}

/** Leaves out what has not been sent yet, and closes the list. */
export function clear() {
  queue.items = queue.items.filter((i) => i.state === 'sending' || i.state === 'adding')
}

addEventListener('beforeunload', (e) => queue.items.some((i) => !over(i)) && e.preventDefault())
