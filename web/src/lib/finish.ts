import { patch } from './api'
import { go } from './router.svelte'
import { oops } from './toast.svelte'

/** The end of a book: put it on the finished shelf and say so. */
export function finish(id: number) {
  patch(`/books/${id}`, { shelf: 'finished' }).then(() => go(`/book/${id}/finished`), oops)
}
