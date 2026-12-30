<script lang="ts">
  import type { Snippet } from 'svelte'
  import { put } from '../lib/api'
  import { percent, upload } from '../lib/download'
  import { loadBooks } from '../lib/app.svelte'
  import Sheet from './Sheet.svelte'
  import { oops, say } from '../lib/toast.svelte'
  import type { Book } from '../lib/types'

  let { done, children }: { done: (b: Book) => void; children: Snippet<[() => void, boolean, string]> } = $props()
  let input: HTMLInputElement
  let busy = $state(false)
  let status = $state('')
  let match = $state<{ audio: number; id: number; title: string } | null>(null)

  async function join() {
    if (!match) return
    await put(`/books/${match.id}/recording`, { audio: match.audio }).catch(oops)
    match = null
    await loadBooks().catch(oops)
  }

  async function add() {
    const files = [...(input.files ?? [])]
    input.value = ''
    let last: Book | undefined
    busy = true
    for (const file of files) {
      if (!/\.(epub|pdf|mp3|m4a|m4b|zip)$/i.test(file.name)) {
        say('Atrilo reads EPUB and PDF books, and MP3 or M4B audiobooks.')
        continue
      }
      try {
        status = 'Uploading…'
        const added = await upload<Book & { match?: { id: number; title: string } }>('/books?name=' + encodeURIComponent(file.name), file, (a) => {
          status = a.done < a.total ? `Uploading ${percent(a)}` : 'Adding…'
        })
        last = added
        if (added.match) match = { audio: added.id, ...added.match }
      } catch (e) {
        oops(e)
      }
    }
    busy = false
    if (last) done(last)
  }
</script>

<input bind:this={input} type="file" accept=".epub,.pdf,.mp3,.m4a,.m4b,.zip,application/epub+zip,application/pdf,audio/mpeg,audio/mp4" multiple hidden onchange={add} />
{@render children(() => input.click(), busy, status)}

{#if match}
  <Sheet close={() => (match = null)} title="This is the audiobook of {match.title}" kind="form">
    <p class="mut" style="margin-bottom:18px">Put them together to find the recording with the book.</p>
    <button class="btn" style="width:100%" onclick={join}>Put them together</button>
    <button class="btn g" style="width:100%;margin-top:10px" onclick={() => (match = null)}>Keep them separate</button>
  </Sheet>
{/if}
