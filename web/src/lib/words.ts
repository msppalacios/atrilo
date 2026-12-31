// Words and sentences of a paragraph, counted as the voice counts them.
export const words = (text: string) => text.split(/\s+/).filter(Boolean)

const SHORT = new Set(['mr.', 'mrs.', 'ms.', 'dr.', 'st.', 'prof.', 'vs.', 'etc.', 'e.g.', 'i.e.', 'fig.', 'no.', 'capt.', 'gen.'])

/** Whether a sentence ends with word i. */
function ends(list: string[], i: number) {
  const w = list[i]
  if (!/[.!?…]["'”’)\]]*$/.test(w) || SHORT.has(w.toLowerCase()) || /^\w\.$/.test(w)) return false
  const next = (list[i + 1] ?? '').replace(/^["'“‘([]+/, '')
  return !/^\p{Ll}/u.test(next)
}

/** The sentence a word is in, as the words it runs from and to. */
export function sentence(list: string[], word: number) {
  let from = Math.max(0, Math.min(word, list.length - 1))
  let to = from
  while (from > 0 && !ends(list, from - 1)) from--
  while (to < list.length - 1 && !ends(list, to)) to++
  return { from, to: to + 1 }
}

/** Which word of a paragraph is under a point of the screen, or -1. */
export function wordAt(paragraph: HTMLElement, x: number, y: number) {
  const doc = document as Document & { caretPositionFromPoint?: (x: number, y: number) => { offsetNode: Node; offset: number } | null; caretRangeFromPoint?: (x: number, y: number) => Range | null }
  const at = doc.caretPositionFromPoint?.(x, y)
  const caret = at ? null : doc.caretRangeFromPoint?.(x, y)
  const node = at?.offsetNode ?? caret?.startContainer
  if (!node || !paragraph.contains(node)) return -1
  const before = document.createRange()
  before.setStart(paragraph, 0)
  before.setEnd(node, at?.offset ?? caret!.startOffset)
  const text = before.toString()
  return Math.max(0, words(text).length - (/\S$/.test(text) ? 1 : 0))
}
